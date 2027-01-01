package scanplan

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// CodeSHA256 computes the whitespace-normalized SHA-256 of a weak operation's
// source text so a later scan can recognize the same code even if its line moved.
func CodeSHA256(text string) string {
	norm := strings.Join(strings.Fields(text), " ")
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:])
}

type draftFinding struct {
	plan       PlanFinding
	worst      scanmeaning.Outcome
	functionID string
	callers    []codescan.PlanCaller
	startByte  int
}

type draftItem struct {
	homeKind      string
	homeID        string
	entryID       string
	kind          string
	shared        bool
	registered    bool
	settingApp    bool
	settingScope  string
	partID        string
	folder        string
	side          string
	name          string
	idBase        string
	id            string
	file          string
	line          int
	startByte     int
	findings      []draftFinding
	alsoFor       []string
	covers        []string
	standsOn      []string
	sameFunction  []string
	phase         int
	rework        string
	repairFuncIDs map[string]bool
	repairCallers map[string]bool
}

type partContext struct {
	packageFolders   []string
	entriesByID      map[string]codescan.PlanEntry
	entryFolder      map[string]string
	entryPart        map[string]string
	folderHasServer  map[string]bool
	folderHasBrowser map[string]bool
}

// Build constructs a deterministic Plan from a validated codescan.PlanSource.
func Build(src codescan.PlanSource, application string) (Plan, error) {
	partsRecorded := src.PackageFolders != nil
	packageFolders := src.PackageFolders
	if !partsRecorded {
		packageFolders = []string{"."}
	}
	ctx := newPartContext(src.Entries, packageFolders)

	items, err := buildDraftItems(src.Homes, ctx)
	if err != nil {
		return Plan{}, err
	}
	items = movePoorPractice(items, ctx.entriesByID)
	sortItemFindings(items)
	assignItemIDs(items)
	populateRepairIndexes(items)

	standsOnSet := computeStandsOn(items)
	computeSameFunction(items, standsOnSet)
	items = append(items, buildProtectionOffers(items)...)

	for _, it := range items {
		it.phase = computeSuggestedPhase(it)
		it.rework = computeRework(it)
	}
	slices.SortFunc(items, compareDraftItems)

	parts := buildParts(src.Entries, ctx.entryFolder, ctx.entryPart, items)
	entryPoints := buildEntryPoints(src.Entries, ctx.entryPart, items)
	planItems, planFiles := assemblePlanItems(items, src.Files)

	return Plan{
		Schema:      PlanSchema,
		Algorithm:   PlanAlgorithm,
		Application: application,
		Scan: ScanInfo{
			FindingsSHA256: src.FindingsSHA256,
			Commit:         src.Commit,
			PartsRecorded:  partsRecorded,
		},
		Parts:       parts,
		EntryPoints: entryPoints,
		Items:       planItems,
		Files:       planFiles,
	}, nil
}

func buildDraftItems(homes []codescan.PlanHome, ctx partContext) ([]*draftItem, error) {
	var items []*draftItem
	for _, h := range homes {
		openProblems := openProblemsOf(h.Problems)
		if len(openProblems) == 0 {
			continue
		}
		it, err := makeDraftItem(h, openProblems, ctx)
		if err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, nil
}

func makeDraftItem(h codescan.PlanHome, problems []codescan.PlanProblem, ctx partContext) (*draftItem, error) {
	it := &draftItem{
		homeKind: h.Kind,
		homeID:   h.ID,
		entryID:  h.EntryID,
	}
	firstFile, firstLine, firstByte := firstProblemLocation(problems)
	switch h.Kind {
	case scanmeaning.HomeSetting:
		populateSettingItem(it, h, problems, firstFile, firstLine, firstByte, ctx)
	case scanmeaning.HomeCard:
		populateCardItem(it, h, firstFile, firstLine, firstByte, ctx)
	case scanmeaning.HomeRoute:
		populateRouteItem(it, h, firstFile, firstLine, firstByte, ctx)
	default:
		return nil, fmt.Errorf("unknown home kind %q for home %q", h.Kind, h.ID)
	}
	it.findings = buildDraftFindings(problems, ctx.entriesByID)
	return it, nil
}

func populateSettingItem(it *draftItem, h codescan.PlanHome, problems []codescan.PlanProblem, firstFile string, firstLine, firstByte int, ctx partContext) {
	it.kind = KindSetting
	it.settingApp = h.SettingKind == string(scanmeaning.SettingApplication)
	it.settingScope = h.SettingScope
	it.file, it.line, it.startByte = firstFile, firstLine, firstByte
	folder := nearestPackageFolder(firstFile, ctx.packageFolders)
	if h.SettingAppRoot != "" {
		folder = nearestPackageFolder(h.SettingAppRoot, ctx.packageFolders)
	}
	it.folder = folder
	it.side = fallbackSide(folder, ctx.folderHasServer, ctx.folderHasBrowser)
	it.partID = partIDOf(it.folder, it.side)
	it.idBase = fmt.Sprintf("setting:%s:%s", it.partID, settingIDKey(h))
	it.name = settingDisplayName(h, problems)
}

func populateCardItem(it *draftItem, h codescan.PlanHome, firstFile string, firstLine, firstByte int, ctx partContext) {
	it.kind = KindFunction
	it.shared = true
	it.file, it.line, it.startByte = firstFile, firstLine, firstByte
	if h.FunctionFile != "" {
		it.file = h.FunctionFile
		it.line = h.FunctionLine
	}
	it.folder = nearestPackageFolder(it.file, ctx.packageFolders)
	it.side = cardSide(h, ctx.entriesByID)
	it.partID = partIDOf(it.folder, it.side)
	it.idBase = fmt.Sprintf("function:%s:%s:%s", it.partID, it.file, h.FunctionName)
	if h.FunctionName != "" {
		it.name = h.FunctionName
	} else {
		it.name = fmt.Sprintf("code in %s:%d", it.file, it.line)
	}
}

func populateRouteItem(it *draftItem, h codescan.PlanHome, firstFile string, firstLine, firstByte int, ctx partContext) {
	e := ctx.entriesByID[h.EntryID]
	it.file, it.line, it.startByte = e.File, e.Line, e.StartByte
	if it.file == "" {
		it.file, it.line, it.startByte = firstFile, firstLine, firstByte
	}
	it.folder = nearestPackageFolder(it.file, ctx.packageFolders)
	if e.Kind == "function" {
		it.kind = KindFunction
		it.registered = e.FunctionRegistered
		it.side = fallbackSide(it.folder, ctx.folderHasServer, ctx.folderHasBrowser)
		it.partID = partIDOf(it.folder, it.side)
		it.idBase = fmt.Sprintf("function:%s:%s:%s", it.partID, it.file, e.FunctionName)
		if e.FunctionName != "" {
			it.name = e.FunctionName
		} else if e.Name != "" {
			it.name = e.Name
		} else {
			it.name = fmt.Sprintf("code in %s:%d", it.file, it.line)
		}
		return
	}
	it.kind = KindEntry
	if e.Kind == "browser" {
		it.side = SideBrowser
	} else {
		it.side = SideServer
	}
	it.partID = partIDOf(it.folder, it.side)
	it.idBase = fmt.Sprintf("entry:%s:%s", it.partID, e.Name)
	it.name = e.Name
}

func buildDraftFindings(problems []codescan.PlanProblem, entriesByID map[string]codescan.PlanEntry) []draftFinding {
	out := make([]draftFinding, 0, len(problems))
	for _, p := range problems {
		eps := make([]FindingEntryPoint, 0, len(p.Callers))
		var openCallers []codescan.PlanCaller
		for _, c := range p.Callers {
			if !isOpenOutcome(c.Outcome) {
				continue
			}
			openCallers = append(openCallers, c)
			epName := c.EntryID
			if e, ok := entriesByID[c.EntryID]; ok {
				if e.Kind == "function" {
					continue
				}
				epName = e.Name
			}
			eps = append(eps, FindingEntryPoint{Name: epName, Status: c.Status})
		}
		slices.SortFunc(eps, func(a, b FindingEntryPoint) int {
			return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.Status, b.Status))
		})
		out = append(out, draftFinding{
			plan: PlanFinding{
				ScanIDs:     slices.Clone(p.ScanIDs),
				Type:        p.Type,
				Status:      p.Status,
				Strategy:    p.Strategy,
				File:        p.File,
				Line:        p.Line,
				Function:    p.FunctionName,
				CodeSHA256:  CodeSHA256(p.SinkText),
				EntryPoints: eps,
			},
			worst:      p.Worst,
			functionID: p.FunctionID,
			callers:    openCallers,
			startByte:  p.StartByte,
		})
	}
	return out
}

func sortItemFindings(items []*draftItem) {
	for _, it := range items {
		slices.SortFunc(it.findings, func(a, b draftFinding) int {
			return cmp.Or(
				strings.Compare(a.plan.File, b.plan.File),
				cmp.Compare(a.plan.Line, b.plan.Line),
				cmp.Compare(a.startByte, b.startByte),
				strings.Compare(a.plan.Type, b.plan.Type),
				strings.Compare(a.plan.Status, b.plan.Status),
			)
		})
	}
}

func assemblePlanItems(items []*draftItem, scanFiles []codescan.PlanFile) ([]PlanItem, []PlanFile) {
	fileDigests := make(map[string]string, len(scanFiles))
	for _, f := range scanFiles {
		fileDigests[f.Path] = f.SHA256
	}
	usedFiles := map[string]bool{}
	planItems := make([]PlanItem, len(items))
	fNum, rNum := 0, 0
	for i, it := range items {
		findings := make([]PlanFinding, len(it.findings))
		for j, df := range it.findings {
			pf := df.plan
			if isRepairOutcome(df.worst) {
				fNum++
				pf.ID = "F-" + strconv.Itoa(fNum)
			} else {
				rNum++
				pf.ID = "R-" + strconv.Itoa(rNum)
			}
			if pf.File != "" {
				usedFiles[pf.File] = true
			}
			findings[j] = pf
		}
		planItems[i] = PlanItem{
			ID:             it.id,
			Number:         i + 1,
			Kind:           it.kind,
			Shared:         it.shared,
			Part:           it.partID,
			Name:           it.name,
			Findings:       findings,
			AlsoFor:        nonNilSlice(it.alsoFor),
			Covers:         nonNilSlice(it.covers),
			StandsOn:       nonNilSlice(it.standsOn),
			SameFunction:   nonNilSlice(it.sameFunction),
			SuggestedPhase: it.phase,
			Rework:         it.rework,
		}
	}
	planFilePaths := sortedKeys(usedFiles)
	planFiles := make([]PlanFile, len(planFilePaths))
	for i, p := range planFilePaths {
		planFiles[i] = PlanFile{Path: p, SHA256: fileDigests[p]}
	}
	return planItems, planFiles
}

func firstProblemLocation(problems []codescan.PlanProblem) (string, int, int) {
	if len(problems) == 0 {
		return "", 0, 0
	}
	best := problems[0]
	for _, p := range problems[1:] {
		if cmp.Or(strings.Compare(p.File, best.File), cmp.Compare(p.Line, best.Line), cmp.Compare(p.StartByte, best.StartByte)) < 0 {
			best = p
		}
	}
	return best.File, best.Line, best.StartByte
}

func settingIDKey(h codescan.PlanHome) string {
	switch h.SettingKind {
	case string(scanmeaning.SettingApplication):
		return "application"
	case string(scanmeaning.SettingGroup):
		if h.SettingScope != "" {
			return "group:" + h.SettingScope
		}
		return "group"
	default:
		if h.SettingScope != "" {
			return "unknown:" + h.SettingScope
		}
		return "unknown"
	}
}

func settingDisplayName(h codescan.PlanHome, problems []codescan.PlanProblem) string {
	fileSet := map[string]bool{}
	for _, p := range problems {
		if p.File != "" {
			fileSet[p.File] = true
		}
	}
	files := sortedKeys(fileSet)
	prefix := "Application settings"
	if h.SettingKind == string(scanmeaning.SettingGroup) {
		if h.SettingScope != "" {
			prefix = "Settings (" + h.SettingScope + ")"
		} else {
			prefix = "Route group settings"
		}
	}
	if len(files) == 0 {
		return prefix
	}
	return prefix + " (" + strings.Join(files, ", ") + ")"
}

func compareDraftItems(a, b *draftItem) int {
	phaseOrder := func(p int) int {
		if p == 0 {
			return 5
		}
		return p
	}
	kindOrder := func(it *draftItem) int {
		switch {
		case it.kind == KindSetting:
			return 0
		case it.shared:
			return 1
		case it.kind == KindEntry:
			return 2
		case it.kind == KindFunction:
			return 3
		default:
			return 4
		}
	}
	return cmp.Or(
		cmp.Compare(phaseOrder(a.phase), phaseOrder(b.phase)),
		cmp.Compare(kindOrder(a), kindOrder(b)),
		strings.Compare(a.partID, b.partID),
		strings.Compare(a.file, b.file),
		cmp.Compare(a.line, b.line),
		cmp.Compare(a.startByte, b.startByte),
		strings.Compare(a.id, b.id),
	)
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func nonNilSlice(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
