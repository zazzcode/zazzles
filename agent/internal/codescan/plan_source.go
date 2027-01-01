package codescan

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/reportversion"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// PlanSource is the validated, home-indexed projection of one saved Code Scan
// report for agent/internal/scanplan. It exposes the exact homes computed by
// newHomeIndex without exporting internal wire structs.
type PlanSource struct {
	FindingsSHA256 string
	Commit         string
	PackageFolders []string
	Entries        []PlanEntry
	Homes          []PlanHome
	Files          []PlanFile
}

// PlanEntry is one entry point or standalone function recorded by the scan.
type PlanEntry struct {
	ID                 string
	Kind               string
	BrowserCategory    string
	Name               string
	FunctionName       string
	FunctionRegistered bool
	File               string
	Line               int
	StartByte          int
	EndByte            int
}

// PlanHome is one home from newHomeIndex (setting, card, or route) with its
// problems and metadata.
type PlanHome struct {
	Kind           string // scanmeaning.HomeSetting, HomeCard, or HomeRoute
	ID             string
	SettingKind    string
	SettingAppID   string
	SettingAppRoot string
	SettingScope   string
	SettingEntries []string
	FunctionID     string
	FunctionName   string
	FunctionFile   string
	FunctionLine   int
	EntryID        string
	Problems       []PlanProblem
}

// PlanProblem is one deduplicated operation+type problem at one home.
type PlanProblem struct {
	Type         string
	Worst        scanmeaning.Outcome
	Status       string
	Strategy     string
	File         string
	Line         int
	StartByte    int
	EndByte      int
	SinkText     string
	FunctionID   string
	FunctionName string
	ScanIDs      []string
	Callers      []PlanCaller
}

// PlanCaller is one entry point that reaches a PlanProblem.
type PlanCaller struct {
	EntryID string
	Outcome scanmeaning.Outcome
	Status  string
}

// PlanFile is one source file digest recorded by the scan.
type PlanFile struct {
	Path   string
	SHA256 string
}

// ErrScanNeedsCards is returned when a saved scan lacks shared_code cards.
var ErrScanNeedsCards = errors.New("scan has no shared_code cards; a new scan is needed before making a plan")

// StrategyIDs returns the sorted strategy IDs embedded in strategies.json.
func StrategyIDs() []string {
	out := make([]string, 0, len(strategyCatalog))
	for id := range strategyCatalog {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// LoadPlanSource reads and validates a saved findings file (and any sibling
// scan-run.json when the file is named findings.json), runs newHomeIndex, and
// returns the typed records needed to build a Code Scan remediation plan.
func LoadPlanSource(findingsPath string) (PlanSource, error) {
	b := new(budget)
	rawFindings, rawManifest, err := readPlanFiles(findingsPath, b)
	if err != nil {
		return PlanSource{}, err
	}
	header := reportHeaderError(rawFindings)
	if reportversion.IsRescan(header) {
		return PlanSource{}, fmt.Errorf("invalid_schema: %w", header)
	}
	var c capture
	if rawManifest != nil {
		m, err := decodeManifest(rawManifest, b)
		if err != nil {
			return PlanSource{}, err
		}
		if m.Artifact.Bytes != int64(len(rawFindings)) || m.Artifact.Digest != digest(rawFindings) {
			return PlanSource{}, errors.New("digest_mismatch: fixed artifact bytes differ")
		}
		c.manifest = &m
		c.manifestDigest = digest(rawManifest)
		c.findingsDigest = m.Artifact.Digest
	} else {
		c.findingsDigest = digest(rawFindings)
	}
	c.report, err = decodeCheckedReport(rawFindings, header, b)
	if err != nil {
		return PlanSource{}, err
	}
	if c.report.SharedCode == nil || c.report.SharedCode.Cards == nil {
		return PlanSource{}, ErrScanNeedsCards
	}
	c.index, err = index(c.report)
	if err != nil {
		return PlanSource{}, err
	}
	if err := validateLoggingEvidence(c.manifest, c.report, c.index); err != nil {
		return PlanSource{}, err
	}
	c.items, c.counts, err = project(c.report, c.index, c.manifest, c.findingsDigest, b)
	if err != nil {
		return PlanSource{}, err
	}
	if c.manifest != nil {
		if err := validateManifest(*c.manifest, c.report, c.index, c.counts); err != nil {
			return PlanSource{}, err
		}
	}
	prose, err := decodePlanProse(rawFindings)
	if err != nil {
		return PlanSource{}, err
	}
	homes, err := newHomeIndex(c, prose)
	if err != nil {
		return PlanSource{}, err
	}
	return buildPlanSource(c, homes), nil
}

func readPlanFiles(findingsPath string, b *budget) ([]byte, []byte, error) {
	clean := filepath.Clean(findingsPath)
	dir, name := filepath.Dir(clean), filepath.Base(clean)
	root, _, err := openDirectory(dir)
	if err != nil {
		return nil, nil, err
	}
	defer root.Close()
	f, err := readSibling(root, name, maxFindings, b)
	if err != nil {
		return nil, nil, err
	}
	if err := checkSibling(root, name, f.info); err != nil {
		return nil, nil, err
	}
	var manifestBytes []byte
	if name == "findings.json" {
		m, err := readSibling(root, "scan-run.json", maxManifest, b)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, nil, err
		}
		if err == nil {
			if err := checkSibling(root, "scan-run.json", m.info); err != nil {
				return nil, nil, err
			}
			manifestBytes = m.data
		}
	}
	return f.data, manifestBytes, nil
}

func decodePlanProse(raw []byte) (map[string]packetProse, error) {
	var doc struct {
		Findings []struct {
			ID string `json:"id"`
			packetProse
		} `json:"findings"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, errors.New("invalid_schema: findings fields are malformed")
	}
	prose := make(map[string]packetProse, len(doc.Findings))
	for _, f := range doc.Findings {
		prose[f.ID] = f.packetProse
	}
	return prose, nil
}

func buildPlanSource(c capture, h *homeIndex) PlanSource {
	out := PlanSource{
		FindingsSHA256: c.findingsDigest,
		Commit:         manifestCommit(c.manifest),
		PackageFolders: slices.Clone(c.report.PackageFolders),
	}

	functions := make(map[string]savedEnclosingFunction, len(c.report.Functions))
	for _, f := range c.report.Functions {
		functions[f.ID] = f
	}
	appRoots := make(map[string]string, len(c.report.Applications))
	for _, a := range c.report.Applications {
		appRoots[a.ID] = a.Root
	}

	fileDigests := map[string]string{}
	for _, f := range c.report.Files {
		if f.Span.File != "" && fileDigests[f.Span.File] == "" {
			fileDigests[f.Span.File] = f.SHA256
		}
	}
	filePaths := make([]string, 0, len(fileDigests))
	for p := range fileDigests {
		filePaths = append(filePaths, p)
	}
	slices.Sort(filePaths)
	out.Files = make([]PlanFile, len(filePaths))
	for i, p := range filePaths {
		out.Files[i] = PlanFile{Path: p, SHA256: fileDigests[p]}
	}

	out.Entries = make([]PlanEntry, 0, len(c.report.Entries))
	for i := range c.report.Entries {
		e := c.report.Entries[i]
		pe := PlanEntry{
			ID:        e.ID,
			Kind:      e.Kind,
			Name:      e.Name,
			File:      e.Location.Span.File,
			Line:      e.Location.Span.StartLine,
			StartByte: e.Location.Span.StartByte,
			EndByte:   e.Location.Span.EndByte,
		}
		if e.Browser != nil {
			pe.BrowserCategory = e.Browser.Category
		}
		if e.Function != nil {
			if e.Function.Name != "" && e.Function.Name != noFunctionName {
				pe.FunctionName = e.Function.Name
			}
			pe.FunctionRegistered = isFunctionEntryRegistered(c.index.cards.registered, &e)
		}
		out.Entries = append(out.Entries, pe)
	}

	out.Homes = make([]PlanHome, 0, len(h.repair))
	for i := range h.repair {
		it := &h.repair[i]
		ph := PlanHome{
			Kind:           it.kind,
			ID:             it.id,
			FunctionID:     it.functionID,
			SettingEntries: slices.Clone(it.entries),
		}
		switch it.kind {
		case repairSetting:
			ph.SettingKind = string(it.setting.Kind)
			ph.SettingAppID = it.setting.ApplicationID
			ph.SettingAppRoot = appRoots[it.setting.ApplicationID]
			ph.SettingScope = it.setting.Qualifier
			if ph.SettingScope == "" && len(it.records) > 0 {
				if u := c.index.uses[c.items[it.records[0]].UseID]; u.Configuration != nil {
					ph.SettingScope = u.Configuration.Scope
				}
			}
		case repairCard:
			if fn, ok := functions[it.functionID]; ok {
				ph.FunctionName = stableEnclosingFunctionName(fn.Name)
				ph.FunctionFile = fn.Span.File
				ph.FunctionLine = fn.Span.StartLine
			}
		case repairRoute:
			ph.EntryID = it.id
		}
		for _, pIdx := range it.problems {
			p := &h.problems[pIdx]
			ph.Problems = append(ph.Problems, buildPlanProblem(c, p, functions))
		}
		out.Homes = append(out.Homes, ph)
	}
	return out
}

func buildPlanProblem(c capture, p *homeProblem, functions map[string]savedEnclosingFunction) PlanProblem {
	pp := PlanProblem{
		Type:      p.typ,
		Worst:     p.worst,
		File:      p.at.Span.File,
		Line:      p.at.Span.StartLine,
		StartByte: p.at.Span.StartByte,
		EndByte:   p.at.Span.EndByte,
		SinkText:  p.at.Text,
	}
	var worstStatus string
	worstPrio := -1
	callerStatus := map[string]string{}
	callerPrio := map[string]int{}
	scanIDs := make([]string, 0, len(p.records))
	var strategy string
	strategyPrio := -1
	for _, recIdx := range p.records {
		item := c.items[recIdx]
		f := c.index.findings[item.FindingID]
		u := c.index.uses[item.UseID]
		o := scanmeaning.OutcomeOf(f.RecordType, f.Status)
		if o != scanmeaning.OutcomeConfirmed &&
			o != scanmeaning.OutcomeExposed &&
			o != scanmeaning.OutcomePoorPractice &&
			o != scanmeaning.OutcomeReview {
			continue
		}
		scanIDs = append(scanIDs, f.ID)
		prio := o.Priority()
		if worstPrio < 0 || prio < worstPrio {
			worstPrio = prio
			worstStatus = f.Status
		}
		if prev, ok := callerPrio[item.EntryID]; !ok || prio < prev {
			callerPrio[item.EntryID] = prio
			callerStatus[item.EntryID] = f.Status
		}
		if f.Strategy != nil && f.Strategy.Primary != nil && *f.Strategy.Primary != "" {
			if strategyPrio < 0 || prio < strategyPrio {
				strategyPrio = prio
				strategy = *f.Strategy.Primary
			}
		}
		if pp.FunctionID == "" && u.FunctionID != nil && *u.FunctionID != "" {
			fnID := c.index.cards.blocks.block(*u.FunctionID)
			if fnID == "" {
				fnID = *u.FunctionID
			}
			pp.FunctionID = fnID
			if fn, ok := functions[fnID]; ok {
				pp.FunctionName = stableEnclosingFunctionName(fn.Name)
			}
		}
	}
	slices.Sort(scanIDs)
	pp.ScanIDs = slices.Compact(scanIDs)
	pp.Status = worstStatus
	pp.Strategy = strategy

	callerIDs := make([]string, 0, len(p.callers))
	for id := range p.callers {
		callerIDs = append(callerIDs, id)
	}
	slices.Sort(callerIDs)
	pp.Callers = make([]PlanCaller, 0, len(callerIDs))
	for _, id := range callerIDs {
		pp.Callers = append(pp.Callers, PlanCaller{
			EntryID: id,
			Outcome: p.callers[id],
			Status:  callerStatus[id],
		})
	}
	return pp
}

func stableEnclosingFunctionName(name string) string {
	if name == "" || name == noFunctionName || strings.HasPrefix(name, unnamedFunctionLabel) {
		return ""
	}
	return name
}

func isFunctionEntryRegistered(reg *registrationContext, e *entry) bool {
	if reg == nil || e == nil || e.Kind != "function" {
		return false
	}
	for i := range reg.definitions {
		d := &reg.definitions[i]
		if d.registers && holdsFunctionOf(d.at, d.sha, e) {
			return true
		}
	}
	return false
}

func manifestCommit(m *manifest) string {
	if m == nil || m.Target == nil {
		return ""
	}
	if m.Target.Revision != nil && *m.Target.Revision != "" {
		return *m.Target.Revision
	}
	if m.Target.After.Revision != nil && *m.Target.After.Revision != "" {
		return *m.Target.After.Revision
	}
	if m.Target.Before.Revision != nil && *m.Target.Before.Revision != "" {
		return *m.Target.Before.Revision
	}
	return ""
}
