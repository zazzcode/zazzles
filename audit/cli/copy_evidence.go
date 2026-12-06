package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
)

const (
	companionName = "remediation.json"
	rawCompanion  = "raw/" + companionName
	copySource    = "declarations.json"
	copyRole      = "declarations"
	copyByteLimit = 64 << 20
	copyFileLimit = 1 << 20
)

type copyCompanion struct {
	Schema     string                    `json:"schema"`
	Projects   []facts.ProjectCopies     `json:"projects"`
	Candidates []facts.ProjectCandidates `json:"candidates,omitempty"`
}

type copyDeclarations struct {
	PublicRegistry bool              `json:"public_registry"`
	Overrides      map[string]string `json:"overrides,omitempty"`
	Reasons        []string          `json:"reasons,omitempty"`
}

func (b *bundle) captureCopyDeclarations(target string) {
	root, err := os.OpenRoot(target)
	if err != nil {
		return
	}
	defer root.Close()
	for i := range b.Manifest.Projects {
		pr := &b.Manifest.Projects[i]
		p := pr.Project
		if pr.Lock == nil || !nodeCopies(p.Ecosystem) {
			continue
		}
		declarations := copyDeclarations{PublicRegistry: freshness.PublicRegistryDefaults(filepath.Join(target, p.Dir))}
		if p.Ecosystem == "npm" {
			declarations.readOverrides(root, path.Join(p.Dir, "package.json"))
		}
		data, err := json.Marshal(declarations)
		if err == nil {
			pr.CopyDeclarations = b.addRaw(i, copySource, copyRole, data)
		}
	}
}

func (d *copyDeclarations) readOverrides(root *os.Root, name string) {
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > copyFileLimit {
		d.Reasons = []string{"declarations_unavailable"}
		return
	}
	f, err := root.Open(name)
	if err != nil {
		d.Reasons = []string{"declarations_unavailable"}
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, copyFileLimit+1))
	var manifest struct {
		Overrides map[string]json.RawMessage `json:"overrides"`
	}
	if err != nil || len(data) > copyFileLimit || json.Unmarshal(data, &manifest) != nil {
		d.Reasons = []string{"declarations_unavailable"}
		return
	}
	for name, raw := range manifest.Overrides {
		var selector string
		if !model.IsNPMPackageName(name) || json.Unmarshal(raw, &selector) != nil || !safeOverride(selector) {
			d.Reasons = []string{"overrides_incompletely_captured"}
			continue
		}
		if d.Overrides == nil {
			d.Overrides = map[string]string{}
		}
		d.Overrides[name] = selector
	}
}

func safeOverride(selector string) bool {
	if selector == "" || len(selector) > 256 || model.HasFilePath(selector) {
		return false
	}
	_, supported := npm.MatchRange("0.0.0", selector)
	return supported
}

func loadCopyDeclarations(data []byte) (copyDeclarations, bool) {
	var d copyDeclarations
	reader := json.NewDecoder(bytes.NewReader(data))
	reader.DisallowUnknownFields()
	if len(data) > copyFileLimit || reader.Decode(&d) != nil || reader.Decode(new(any)) != io.EOF {
		return d, false
	}
	for name, value := range d.Overrides {
		if !model.IsNPMPackageName(name) || !safeOverride(value) {
			return d, false
		}
	}
	return d, len(d.Reasons) == 0 || len(d.Reasons) == 1 &&
		(d.Reasons[0] == "declarations_unavailable" || d.Reasons[0] == "overrides_incompletely_captured")
}

func nodeCopies(ecosystem string) bool { return ecosystem == "npm" || ecosystem == "pnpm" }

func (b bundle) assessProjectCopies(i int, p model.Project, scope string) (facts.ProjectCopies, *facts.Graph) {
	empty := facts.ProjectCopies{Dir: p.Dir, Ecosystem: p.Ecosystem, Copies: []facts.Copy{}, Records: []facts.RecordCopies{}}
	switch {
	case p.Status == "excluded":
		empty.Status = "not_requested"
		return empty, nil
	case !nodeCopies(p.Ecosystem):
		empty.Status, empty.Reasons = "unsupported", []string{"ecosystem"}
		return empty, nil
	case b.Manifest.Projects[i].Lock == nil:
		empty.Status, empty.Reasons = "partial", []string{"lockfile_unavailable"}
		return empty, nil
	}
	pr := b.Manifest.Projects[i]
	data := b.Raw[pr.Lock.Path]
	readGraph := npm.CopyGraph
	if p.Ecosystem == "pnpm" {
		readGraph = pnpm.CopyGraph
	}
	graph, err := readGraph(data, p.Workspaces)
	if errors.Is(err, npm.ErrCopyLockVersion) {
		empty.Status, empty.Reasons = "unsupported", []string{"lockfile_v1"}
		return empty, nil
	}
	if errors.Is(err, pnpm.ErrCopyLockVersion) {
		empty.Status, empty.Reasons = "unsupported", []string{"lockfile_version"}
		return empty, nil
	}
	if err != nil {
		empty.Status, empty.Reasons = "partial", []string{"lockfile_graph_unavailable"}
		return empty, nil
	}
	declarations := copyDeclarations{}
	if input := pr.CopyDeclarations; input != nil {
		declarations, _ = loadCopyDeclarations(b.Raw[input.Path])
	}
	for location, node := range graph.Nodes {
		node.Public = node.Public && declarations.PublicRegistry
		if selector := declarations.Overrides[node.Name]; selector != "" {
			node.Override = &facts.Override{Source: "package.json", Selector: node.Name, Range: selector}
		}
		graph.Nodes[location] = node
	}
	var exact map[string][]string
	if p.Ecosystem == "npm" {
		passScope := "all"
		if scope == "prod" {
			passScope = "prod"
		}
		for _, pass := range pr.Passes {
			if pass.Scope == passScope && pass.Reason == "" {
				exact = npm.ExactCopyAdvisories(b.Raw[pass.Input.Path], graph)
				break
			}
		}
	}
	assessment := facts.Assess(graph, p, scope, exact, npm.MatchRange)
	if len(declarations.Reasons) != 0 {
		assessment.Status, assessment.Complete = "partial", false
		assessment.Reasons = append(assessment.Reasons, declarations.Reasons...)
		slices.Sort(assessment.Reasons)
		assessment.Reasons = slices.Compact(assessment.Reasons)
	}
	return assessment, &graph
}

func (b bundle) deriveCopies(f *model.Findings) ([]byte, error) {
	reference := &model.Remediation{Projects: []model.RemediationProject{}}
	companion := copyCompanion{Schema: model.RemediationSchema, Projects: []facts.ProjectCopies{}}
	f.Remediation = reference
	f.CandidateReport = nil
	available := false
	for i, p := range f.Projects {
		assessment, graph := b.assessProjectCopies(i, p, f.Scope)
		available = available || graph != nil
		status := model.RemediationProject{
			Dir: p.Dir, Ecosystem: p.Ecosystem, Copies: assessment.Status, Reasons: assessment.Reasons,
		}
		if b.candidates != nil {
			status.Candidates = assessment.Status
			if graph != nil {
				candidates := facts.EvaluateCandidates(*graph, p, assessment, f.Scope, b.candidates, npm.MatchRange)
				status.Candidates = candidates.Status
				companion.Candidates = append(companion.Candidates, candidates)
			}
		}
		reference.Projects = append(reference.Projects, status)
		companion.Projects = append(companion.Projects, assessment)
		copyCounts := make(map[facts.RecordKey]int)
		for _, record := range assessment.Records {
			if record.Complete && record.Affected > 0 {
				copyCounts[record.Record] = record.Affected
			}
		}
		for i := range p.Libraries {
			l := &p.Libraries[i]
			l.AffectedCopies = nil
			if n := copyCounts[facts.RecordKey{Name: l.Name, Version: l.Version}]; n > 0 {
				l.AffectedCopies = &n
			}
		}
	}
	if !available {
		displayCandidates(f, nil)
		return nil, nil
	}
	data, err := json.MarshalIndent(companion, "", "  ")
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')
	if len(data) > copyByteLimit && len(companion.Candidates) > 0 {
		companion.Candidates = nil
		for i := range reference.Projects {
			p := &reference.Projects[i]
			if p.Candidates == "computed" || p.Candidates == "partial" {
				p.Candidates = "partial"
				p.Reasons = append(p.Reasons, "candidate_companion_limit")
			}
		}
		data, err = json.MarshalIndent(companion, "", "  ")
		if err != nil {
			return nil, err
		}
		data = append(data, '\n')
	}
	if len(data) > copyByteLimit {
		stripCopyCounts(f)
		for i := range reference.Projects {
			p := &reference.Projects[i]
			if p.Copies == "computed" || p.Copies == "partial" {
				p.Copies, p.Reasons = "partial", []string{"companion_limit"}
			}
		}
		return nil, nil
	}
	displayCandidates(f, companion.Candidates)
	reference.Path, reference.Schema, reference.SHA256 = companionName, model.RemediationSchema, digest(data)
	return data, nil
}

func stripCopyCounts(f *model.Findings) {
	for i := range f.Projects {
		for j := range f.Projects[i].Libraries {
			f.Projects[i].Libraries[j].AffectedCopies = nil
		}
	}
}

func (b bundle) restoreCopies(f model.Findings) (model.Findings, error) {
	if b.Manifest.Remediation == nil {
		if f.Remediation != nil {
			return model.Findings{}, errors.New("unexpected remediation evidence in the findings snapshot")
		}
		return f, nil
	}
	saved := f.Remediation
	data, err := b.deriveCopies(&f)
	if err != nil || !reflect.DeepEqual(f.Remediation, b.Manifest.Remediation) ||
		saved != nil && !reflect.DeepEqual(saved, f.Remediation) || !bytes.Equal(b.Raw[rawCompanion], data) {
		return model.Findings{}, errors.New("remediation evidence does not match the audit inputs")
	}
	computeTotals(&f)
	return f, nil
}

func checkCompanionForReport(out string, f *model.Findings) {
	record := f.Remediation
	if record == nil {
		return
	}
	if record.Path == "" {
		displayCandidates(f, nil)
		return
	}
	info, err := os.Lstat(filepath.Join(out, companionName))
	if err != nil || !info.Mode().IsRegular() || info.Size() > copyByteLimit {
		f.CopyDetailsUnavailable = true
		return
	}
	data, err := boundedRawFile(out, companionName, copyByteLimit)
	var companion copyCompanion
	if err != nil || len(data) > copyByteLimit || digest(data) != record.SHA256 ||
		json.Unmarshal(data, &companion) != nil || companion.Schema != model.RemediationSchema ||
		len(companion.Projects) != len(record.Projects) {
		f.CopyDetailsUnavailable = true
		return
	}
	for i, p := range companion.Projects {
		expected := record.Projects[i]
		reasons := slices.DeleteFunc(slices.Clone(expected.Reasons), func(r string) bool { return r == "candidate_companion_limit" })
		if p.Dir != expected.Dir || p.Ecosystem != expected.Ecosystem ||
			p.Status != expected.Copies || !slices.Equal(p.Reasons, reasons) {
			f.CopyDetailsUnavailable = true
			return
		}
	}
	displayCandidates(f, companion.Candidates)
}
