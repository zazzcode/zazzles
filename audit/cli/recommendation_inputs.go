package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/composer"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	python "github.com/zazzcode/zazzles/audit/internal/parse/python"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

const recommendationEvaluator = 16
const pythonDeclarationName = "python-declarations.json"

type pythonDeclarations struct {
	PublicDefaults bool              `json:"public_defaults"`
	Workspaces     map[string][]byte `json:"workspaces,omitempty"`
	Manifest       []byte            `json:"pyproject,omitempty"`
}

func (b *bundle) captureRecommendationInputs(target string, detail enrichmentFlags, env Env) {
	if !detail.remediationFacts && !detail.publisher {
		return
	}
	root, err := os.OpenRoot(target)
	if err != nil {
		return
	}
	defer root.Close()
	publicPyPIDefaults := env.publicPyPIDefaults
	if publicPyPIDefaults == nil {
		publicPyPIDefaults = func(project string) bool { return freshness.PublicPyPIDefaults(env.vars, project) }
	}
	for i := range b.Manifest.Projects {
		pr := &b.Manifest.Projects[i]
		if len(pr.Python) == 0 {
			continue
		}
		projectDir := filepath.Join(target, pr.Project.Dir)
		data := pythonDeclarations{PublicDefaults: publicPyPIDefaults(projectDir) && publicPyproject(projectDir)}
		if content, err := readBoundDeclaration(root, path.Join(pr.Project.Dir, "pyproject.toml")); err == nil {
			data.Manifest, _ = python.SanitizeDeclarations(content)
		}
		workspaceBytes := 0
		for _, entry := range pr.Python {
			if entry.Source != "uv.lock" || entry.Snapshot == nil {
				continue
			}
			for _, declared := range python.WorkspaceDeclarations(b.Raw[entry.Snapshot.Path], data.Manifest) {
				content, readErr := readBoundDeclaration(root, path.Join(pr.Project.Dir, declared))
				if readErr != nil {
					continue
				}
				sanitized, ok := python.SanitizeDeclarations(content)
				if !ok || workspaceBytes+len(sanitized) > copyFileLimit/2 {
					continue
				}
				if data.Workspaces == nil {
					data.Workspaces = map[string][]byte{}
				}
				data.Workspaces[declared] = sanitized
				workspaceBytes += len(sanitized)
			}
		}
		encoded, err := json.Marshal(data)
		if err == nil && len(encoded) <= copyFileLimit {
			pr.PythonDeclarations = b.addRaw(i, pythonDeclarationName, "declarations", encoded)
		}
	}
}

func readBoundDeclaration(root *os.Root, name string) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > copyFileLimit {
		return nil, errors.New("declaration unavailable")
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		return nil, errors.New("declaration changed")
	}
	data, err := io.ReadAll(io.LimitReader(f, copyFileLimit+1))
	if len(data) > copyFileLimit {
		return nil, errors.New("declaration exceeds limit")
	}
	return data, err
}

func loadPythonDeclarations(data []byte) (pythonDeclarations, bool) {
	var declarations pythonDeclarations
	if len(data) > copyFileLimit || json.Unmarshal(data, &declarations) != nil {
		return declarations, false
	}
	if len(declarations.Manifest) > 0 {
		canonical, ok := python.SanitizeDeclarations(declarations.Manifest)
		if !ok || !bytes.Equal(canonical, declarations.Manifest) {
			return declarations, false
		}
	}
	if len(declarations.Workspaces) > 128 {
		return declarations, false
	}
	for name, data := range declarations.Workspaces {
		if !safeRelative(name) || name == "pyproject.toml" || path.Base(name) != "pyproject.toml" {
			return declarations, false
		}
		canonical, ok := python.SanitizeDeclarations(data)
		if !ok || !bytes.Equal(data, canonical) {
			return declarations, false
		}
	}
	canonical, err := json.Marshal(declarations)
	return declarations, err == nil && bytes.Equal(canonical, data)
}

// rangePolicy is versionPolicy for the readers that only hold a version against the ranges of an
// advisory: the comparison of the sources and the last affected versions. It also knows Maven, for
// which no release is evaluated or recommended yet.
func rangePolicy(ecosystem string) facts.VersionPolicy {
	if model.VersionsOf(ecosystem) == model.MavenVersions {
		return facts.VersionPolicy{Match: model.MavenMatchRange, Valid: model.MavenVersions.Valid, Compare: model.MavenVersions.Compare,
			Stable: func(version string) bool { return !model.MavenPreRelease(version) }, ChangeSize: model.MavenVersions.Change}
	}
	return versionPolicy(ecosystem)
}

// versionPolicy returns the recommendation policy of an ecosystem. An ecosystem without one gets an
// empty policy, which decides nothing. The list is explicit and not a column of the ecosystem
// table, because the policies use packages that import model.
func versionPolicy(ecosystem string) facts.VersionPolicy {
	switch {
	case ecosystem == "python":
		return facts.VersionPolicy{Match: model.MatchPythonSpecifier, Valid: model.IsPythonVersion,
			Stable: model.StablePythonVersion, ChangeSize: model.PythonChangeSize,
			Compare: func(a, b string) int { result, _ := model.ComparePythonVersions(a, b); return result }}
	case ecosystem == "php":
		return facts.VersionPolicy{Match: model.MatchComposerConstraint, Valid: model.IsComposerStable, Stable: model.IsComposerStable,
			Compare: model.CompareComposerVersions, ChangeSize: model.ComposerChangeSize}
	case model.NPMPackages(ecosystem):
		return facts.VersionPolicy{NPM: true, Match: npm.MatchRange, Valid: model.IsVersion,
			Stable: model.IsStableVersion, Compare: model.CompareVersions, ChangeSize: model.VersionChange}
	}
	return facts.VersionPolicy{}
}

func (b bundle) otherCandidateGraphs(index int, p model.Project, scope string) facts.ProjectCandidates {
	result := b.otherCandidateGraphsOnRuntime(index, p, scope)
	b.attachRuntime(index, p, &result)
	return result
}

func (b bundle) otherCandidateGraphsOnRuntime(index int, p model.Project, scope string) facts.ProjectCandidates {
	result := facts.ProjectCandidates{Dir: p.Dir, Ecosystem: p.Ecosystem, Status: "partial",
		Assessments: []facts.CandidateAssessment{}, Groups: []facts.CandidateGroup{},
		EdgeGaps: new([]facts.EdgeGap{}), Recommendations: new([]facts.Recommendation{}),
	}
	pr := b.Manifest.Projects[index]
	project := p
	policy := versionPolicy(p.Ecosystem)
	switch p.Ecosystem {
	case "php":
		if pr.Lock == nil || pr.Composer == nil {
			result.Reasons = []string{"declarations_unavailable"}
			return result
		}
		return b.evaluateOnRuntime(index, p, func() facts.ProjectCandidates {
			graph, err := composer.CopyGraphOn(b.Raw[pr.Composer.Path], b.Raw[pr.Lock.Path], evaluatedRelease(b.runtimeBaseline(index, "php")))
			if err != nil {
				result.Reasons = []string{"lockfile_graph_unavailable"}
				return result
			}
			assessment := b.recommendCandidateGraph(graph, project, scope, policy)
			assessment.Plan.NameTheRest("composer.lock", assessment, graph, project.Libraries, func(string) string { return "" })
			return assessment
		})
	case "python":
		var declarations pythonDeclarations
		if ref := pr.PythonDeclarations; ref != nil {
			declarations, _ = loadPythonDeclarations(b.Raw[ref.Path])
		}
		// A lockfile is assessed on the Python that the project has. Pins stay on the Python that pip-audit ran on.
		base := b.runtimeBaseline(index, "python")
		policy = lifecycle.ProjectedPolicy(policy)
		// Each lock or input keeps its own roots and copy locations.
		var passes []pythonPass
		for _, entry := range pr.Python {
			if entry.Snapshot == nil || entry.Pass == nil || entry.Pass.Reason != "" {
				continue
			}
			rows, err := b.parsePythonPass(p.Tool.Name, entry)
			if err != nil {
				continue
			}
			defaults := declarations.PublicDefaults
			if p.Tool.Name == run.PipAudit {
				defaults = defaults && b.pinsPublic(entry)
			}
			graph := python.CopyGraphForProjection(entry.Source, b.Raw[entry.Snapshot.Path], declarations.Manifest,
				declarations.Workspaces, defaults, p.Markers, entry.Scope)
			if run.PythonLock(entry.Source) {
				if env, moved := pythonOfProject(graph.Environment, base); moved {
					graph = python.CopyGraphIn(entry.Source, b.Raw[entry.Snapshot.Path], declarations.Manifest,
						declarations.Workspaces, defaults, env, entry.Scope)
				}
			}
			project.Libraries = pythonCandidateLibraries(rows, p.Libraries, graph)
			assessment := b.recommendCandidateGraph(graph.Graph, project, scope, policy)
			result.Reasons = append(result.Reasons, assessment.Reasons...)
			result.Assessments = append(result.Assessments, assessment.Assessments...)
			result.Groups = append(result.Groups, assessment.Groups...)
			*result.Recommendations = append(*result.Recommendations, *assessment.Recommendations...)
			*result.EdgeGaps = append(*result.EdgeGaps, *assessment.EdgeGaps...)
			result.Limits = append(result.Limits, assessment.Limits...)
			result.ProjectionLookups += assessment.ProjectionLookups
			result.Status = "computed"
			passes = append(passes, pythonPass{source: entry.Source, scope: entry.Scope, data: b.Raw[entry.Snapshot.Path],
				declarations: declarations, defaults: defaults, project: project, graph: graph, assessment: assessment})
		}
		b.projectPython(index, scope, passes, &result)
		if result.Status != "computed" {
			result.Reasons = append(result.Reasons, "lockfile_graph_unavailable")
		}
		slices.Sort(result.Reasons)
		result.Reasons = slices.Compact(result.Reasons)
		slices.Sort(result.Limits)
		result.Limits = slices.Compact(result.Limits)
		if len(result.Reasons) > 0 {
			result.Status = "partial"
		}
		return result
	default:
		result.Status, result.Reasons = "unsupported", []string{"ecosystem"}
		return result
	}
}

func pythonCandidateLibraries(rows, enriched []model.Library, input python.ProjectionGraph) []model.Library {
	for i := range rows {
		// Native Python advisory intervals are available in the parsed raw pass.
		// Enrichment is rejoined from its verified advisory identities.
		for n := range rows[i].Advisories {
			a := &rows[i].Advisories[n]
			a.Affected = model.PythonAdvisorySpecifier(*a)
			for _, observed := range enriched {
				if observed.Name != rows[i].Name {
					continue
				}
				for _, adv := range observed.Advisories {
					if slices.ContainsFunc(a.IDs, func(id string) bool { return slices.Contains(adv.IDs, id) }) {
						a.Enrichment = adv.Enrichment
					}
				}
			}
		}
	}
	// The saved pass lacks what only a publisher reports. The records are the project's; this pass
	// takes those of the packages its input lists, also a pin whose marker leaves it out of the graph.
	here := map[facts.RecordKey]bool{}
	for _, node := range input.Nodes {
		here[recordKey("python", node.Name, node.Version)] = true
	}
	for _, pin := range input.Flat {
		here[recordKey("python", pin.Name, pin.Version)] = true
	}
	for _, observed := range enriched {
		key := recordKey("python", observed.Name, observed.Version)
		if !here[key] {
			continue
		}
		own := slices.DeleteFunc(slices.Clone(observed.Advisories), func(a model.Advisory) bool { return a.Source != model.SourcePublisher })
		at := slices.IndexFunc(rows, func(l model.Library) bool {
			return recordKey("python", l.Name, l.Version) == key
		})
		if len(own) > 0 && at >= 0 {
			rows[at].Advisories = append(rows[at].Advisories, own...)
		} else if len(own) > 0 {
			observed.Advisories = own
			rows = append(rows, observed)
		}
	}
	return rows
}

func (b bundle) recommendCandidateGraph(graph facts.Graph, project model.Project, scope string, policy facts.VersionPolicy) facts.ProjectCandidates {
	// Saved audit records supply positive evidence for matched locked identities.
	exact := make(map[string][]string)
	for location, node := range graph.Nodes {
		for _, library := range project.Libraries {
			if library.Name != node.Name || !policy.Valid(node.Version) || !policy.Valid(library.Version) ||
				policy.Compare(node.Version, library.Version) != 0 {
				continue
			}
			node.Version = library.Version
			graph.Nodes[location] = node
			for _, a := range library.Advisories {
				exact[location] = append(exact[location], a.IDs...)
			}
		}
	}
	copies := facts.Assess(graph, project, scope, exact, policy.Match)
	return facts.EvaluateRecommendations(graph, project, copies, scope, b.candidates, policy)
}

func (b bundle) recommendationNodeGraph(index int, project model.Project, base facts.Graph) facts.Graph {
	graph := facts.Graph{Nodes: maps.Clone(base.Nodes), Edges: slices.Clone(base.Edges)}
	var declarations copyDeclarations
	if ref := b.Manifest.Projects[index].CopyDeclarations; ref != nil {
		declarations, _ = loadCopyDeclarations(b.Raw[ref.Path])
	}
	if project.Ecosystem == "pnpm" && !declarations.PNPMOverridesChecked {
		reason := "declarations_unavailable"
		if ref := b.Manifest.Projects[index].Lock; ref != nil && hasPNPMOverrides(b.Raw[ref.Path]) {
			reason = "overrides_incompletely_captured"
		}
		declarations.Reasons = append(declarations.Reasons, reason)
	}
	overrides, incomplete := b.nodeOverrides(index, project, declarations)
	if incomplete {
		// A Yarn resolution Audit does not apply holds the candidates, as an npm override does (D-8).
		declarations.Reasons = append(declarations.Reasons, "overrides_incompletely_captured")
	}

	overridden := b.setsOverrides(index, project)
	baseline := b.runtimeBaseline(index, project.Ecosystem)
	for location, node := range graph.Nodes {
		node.Ecosystem = project.Ecosystem
		node.Environment = environmentOn(declarations.Environment, baseline)
		if model.IsVersion(project.Tool.Version) {
			node.Environment[project.Tool.Name] = project.Tool.Version
		}
		node.ReleaseAge = nil
		if age := effectiveReleaseAge(declarations.ReleaseAge, b.releaseAgeFloor()); age.Minutes > 0 {
			node.ReleaseAge = &facts.ReleaseAgePolicy{Minutes: age.Minutes, FloorMinutes: age.Floor, Exclude: age.Exclude, AssessedAt: b.assessedTime(),
				NewUnchecked: overridden}
		}
		if node.Override != nil && node.Override.Range != "" && len(declarations.Reasons) == 0 && node.Override.Range == overrides[node.Override.Selector] {
			override := *node.Override
			override.Verified, _ = npm.MatchRange(node.Version, override.Range)
			node.Override = &override
		}
		graph.Nodes[location] = node
	}
	for i := range graph.Edges {
		edge := &graph.Edges[i]
		if edge.Manifest != "" {
			edge.Workspace = path.Dir(edge.Manifest)
		}
		if project.Ecosystem == "pnpm" && edge.Range == "" && edge.To != "" && edge.From != "" {
			edge.Reason = "unavailable_range"
		}
	}
	for _, reason := range declarations.Reasons {
		graph.Edges = append(graph.Edges, facts.Edge{Manifest: "package.json", Reason: reason})
	}
	markNodePlatformExclusions(&graph)
	return graph
}
