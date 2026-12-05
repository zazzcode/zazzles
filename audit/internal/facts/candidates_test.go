package facts

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type candidateEvidence struct {
	packages map[string]ReleaseSnapshot
	archives map[string]ArchiveSnapshot
	requests []string
}

func (e *candidateEvidence) Releases(node Node) ReleaseSnapshot {
	e.requests = append(e.requests, node.Name)
	return e.packages[node.Name]
}

func (e *candidateEvidence) Inspect(node Node, version string) ArchiveSnapshot {
	return e.archives[node.Name+"@"+version]
}

func release(dependencies map[string]string) Release {
	if dependencies == nil {
		dependencies = map[string]string{}
	}
	return Release{
		Dependencies: dependencies, OptionalDependencies: map[string]string{},
		PeerDependencies: map[string]string{}, Overrides: map[string]string{}, Bundled: []string{},
	}
}

func available(releases map[string]Release) ReleaseSnapshot {
	return ReleaseSnapshot{Releases: releases, Complete: true}
}

func candidateMatch(version, selector string) (bool, bool) {
	for _, operator := range []string{"<=", ">=", "<", ">", "="} {
		if target, found := strings.CutPrefix(selector, operator); found {
			if !model.IsVersion(target) || !model.IsVersion(version) {
				return false, false
			}
			comparison := model.CompareVersions(version, target)
			switch operator {
			case "<=":
				return comparison <= 0, true
			case ">=":
				return comparison >= 0, true
			case "<":
				return comparison < 0, true
			case ">":
				return comparison > 0, true
			default:
				return comparison == 0, true
			}
		}
	}
	return fixtureMatch(version, selector)
}

func directCandidateGraph(selector string) Graph {
	return Graph{
		Nodes: map[string]Node{"example": {Location: "example", Name: "example", Version: "1.0.0", Public: true}},
		Edges: []Edge{{Manifest: "package.json", To: "example", Name: "example", Kind: "prod", Range: selector}},
	}
}

func evaluateFixture(graph Graph, project model.Project, evidence *candidateEvidence) ProjectCandidates {
	copies := Assess(graph, project, "all", nil, candidateMatch)
	return EvaluateCandidates(graph, project, copies, "all", evidence, candidateMatch)
}

func TestCandidateLedger(t *testing.T) {
	graph := directCandidateGraph(">=1.0.0")
	project := flaggedProject("example", "1.0.0", "<1.0.2")
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"example": available(map[string]Release{"1.0.2": release(nil), "1.0.3": release(nil), "1.0.1": release(nil)}),
	}}
	assessment := evaluateFixture(graph, project, evidence)
	results := assessment.Assessments[0].Results
	first := results[0]
	if first.Action != rangeRefresh || first.Status != candidateFound || first.ChangeSize != "patch" ||
		first.Target != "1.0.2" || !first.MinimumKnown || first.ManifestEdit == nil || *first.ManifestEdit ||
		len(first.Ledger) != 2 || first.Ledger[0].Version != "1.0.1" ||
		first.Ledger[0].Result != rejected || first.Ledger[1].Result != clears || len(results) != 2 {
		t.Fatalf("unexpected ordered search or retained action: %+v", assessment)
	}
	project.Libraries[0].Advisories[0].Affected = "1.0.0"
	evidence.packages["example"].Releases["1.0.1"] = Release{}
	assessment = evaluateFixture(graph, project, evidence)
	first = assessment.Assessments[0].Results[0]
	if first.Target != "1.0.2" || first.MinimumKnown || first.Status != candidateFound ||
		first.Reason != "minimum_unknown" || first.Ledger[0].Result != unknown ||
		assessment.Status != "partial" || !slices.Contains(assessment.Reasons, "minimum_unknown") {
		t.Errorf("inconclusive earlier release was treated as a proven minimum: %+v", first)
	}
}

func TestNoCandidateOutcome(t *testing.T) {
	graph := directCandidateGraph(">=1.0.0")
	project := flaggedProject("example", "1.0.0", "<2.0.0")
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"example": available(map[string]Release{"1.0.1": release(nil), "1.9.0": release(nil)}),
	}}
	result := evaluateFixture(graph, project, evidence)
	assessment := result.Assessments[0]
	if assessment.Status != noneAvailable || assessment.Reason != "all_actions_exhausted" ||
		len(result.Groups) != 0 || assessment.Results[0].Target != "" {
		t.Errorf("unexpected complete exhaustion: %+v", result)
	}
}

func TestDirectCandidateRequiresManifestEdit(t *testing.T) {
	graph := directCandidateGraph("1.0.0")
	project := flaggedProject("example", "1.0.0", "1.0.0")
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"example": available(map[string]Release{"2.0.0": release(nil)}),
	}}
	result := evaluateFixture(graph, project, evidence)
	first := result.Assessments[0].Results[0]
	if first.Action != directUpgrade || first.Status != candidateFound || first.ChangeSize != "major" ||
		first.ManifestEdit == nil || !*first.ManifestEdit || len(result.Groups) != 1 {
		t.Errorf("direct update requiring a declaration change: %+v", result)
	}
}

func TestCandidateLimits(t *testing.T) {
	graph := directCandidateGraph(">=1.0.0")
	project := flaggedProject("example", "1.0.0", "<2.0.0")
	versions := make(map[string]Release)
	for i := range candidateLimit + 1 {
		versions[fmt.Sprintf("1.0.%d", i+1)] = release(nil)
	}
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": available(versions)}}
	result := evaluateFixture(graph, project, evidence)
	first := result.Assessments[0].Results[0]
	if first.Status != unknown || first.Reason != "release_limit" || len(first.Ledger) != candidateLimit {
		t.Errorf("release ceiling did not keep an incomplete search unknown: %+v", first)
	}
}

func parentCandidateFixture() (Graph, model.Project, *candidateEvidence) {
	graph := Graph{Nodes: map[string]Node{
		"owner": {Location: "owner", Name: "owner", Version: "1.0.0", Public: true},
		"one":   {Location: "one", Name: "one", Version: "1.0.0", Public: true},
		"two":   {Location: "two", Name: "two", Version: "1.0.0", Public: true},
	}, Edges: []Edge{
		{Manifest: "package.json", To: "owner", Name: "owner", Range: "1.0.0", Kind: "prod"},
		{From: "owner", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"},
		{From: "owner", To: "two", Name: "two", Range: "1.0.0", Kind: "prod"},
	}}
	project := flaggedProject("one", "1.0.0", "1.0.0")
	two := flaggedProject("two", "1.0.0", "1.0.0")
	project.Libraries = append(project.Libraries, two.Libraries...)
	childReleases := available(map[string]Release{"1.0.0": release(nil), "1.1.0": release(nil)})
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"owner": available(map[string]Release{
			"1.0.1": release(map[string]string{"one": "1.0.0", "two": "1.0.0"}),
			"1.1.0": release(map[string]string{"one": "1.1.0", "two": "1.1.0"}),
		}),
		"one": childReleases,
		"two": childReleases,
	}}
	return graph, project, evidence
}

func TestPreferDeclaredParentUpgrade(t *testing.T) {
	graph, project, evidence := parentCandidateFixture()
	result := evaluateFixture(graph, project, evidence)
	for _, assessment := range result.Assessments {
		first := assessment.Results[0]
		if first.Action != parentUpgrade || first.Status != candidateFound || !first.Declared ||
			first.ManifestEdit == nil || !*first.ManifestEdit || first.Package != "owner" || first.Target != "1.1.0" ||
			first.ChangeSize != "minor" || len(assessment.Results) != 2 {
			t.Fatalf("declared parent and retained refresh evidence: %+v", assessment)
		}
	}
	graph.Edges[1].Range = ">=1.0.0"
	result = evaluateFixture(graph, project, evidence)
	first := result.Assessments[0].Results[0]
	if first.Action != rangeRefresh || first.Status != candidateFound || first.Package != "one" ||
		result.Assessments[0].Results[1].Action != parentUpgrade {
		t.Errorf("retained path options are out of display order: %+v", result.Assessments[0])
	}
}

func TestCandidateGroups(t *testing.T) {
	graph, project, evidence := parentCandidateFixture()
	result := evaluateFixture(graph, project, evidence)
	if len(result.Groups) != 1 || len(result.Groups[0].Covered) != 2 || len(result.Groups[0].Uncovered) != 0 {
		t.Fatalf("unexpected group coverage: %+v", result.Groups)
	}
	firstID := result.Groups[0].ID
	evidence.packages["owner"].Releases["1.1.0"] = release(map[string]string{"one": "1.0.0", "two": "1.1.0"})
	evidence.packages["owner"].Releases["1.2.0"] = release(map[string]string{"one": "1.1.0", "two": "1.1.0"})
	result = evaluateFixture(graph, project, evidence)
	if len(result.Groups) != 2 || !slices.ContainsFunc(result.Groups, func(group CandidateGroup) bool {
		return group.ID == firstID && group.Target == "1.1.0" && len(group.Covered) == 1
	}) {
		t.Fatalf("different actions or targets merged: %+v", result.Groups)
	}
	graph.Edges = append(graph.Edges, Edge{Manifest: "apps/other/package.json", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"})
	result = evaluateFixture(graph, project, evidence)
	for _, group := range result.Groups {
		if group.Package == "owner" && slices.ContainsFunc(group.Covered, func(copy CandidateCopy) bool { return copy.Location == "one" }) {
			t.Errorf("alternate manifest still selects a copy in coverage: %+v", group)
		}
	}
	evidence.packages["owner"].Releases["1.1.0"] = release(map[string]string{"one": "1.1.0", "two": "1.1.0", "bridge": "1.0.0"})
	evidence.packages["owner"].Releases["1.2.0"] = release(map[string]string{"one": "1.1.0", "two": "1.1.0", "bridge": "1.0.0"})
	result = evaluateFixture(graph, project, evidence)
	if slices.ContainsFunc(result.Groups, func(group CandidateGroup) bool { return group.Package == "owner" }) {
		t.Errorf("unknown newly introduced path incorrectly cleared an ancestor action: %+v", result.Groups)
	}
}

func TestCandidateAlternateRouteIgnoresUnrelatedRoots(t *testing.T) {
	graph, project, evidence := parentCandidateFixture()
	for i := range candidateLimit + 10 {
		name := fmt.Sprintf("noise-%03d", i)
		graph.Nodes[name] = Node{Location: name, Name: name, Version: "1.0.0", Public: true}
		graph.Edges = append(graph.Edges, Edge{
			Manifest: "package.json", To: name, Name: name, Range: "1.0.0", Kind: "prod",
		})
	}
	result := evaluateFixture(graph, project, evidence)
	if len(result.Groups) != 1 || len(result.Groups[0].Covered) != 2 {
		t.Errorf("unrelated roots consumed alternate-route traversal budget: %+v", result)
	}
}

func TestDeclaredAncestorRemovesAffectedRoute(t *testing.T) {
	graph := Graph{Nodes: map[string]Node{
		"top":     {Location: "top", Name: "top", Version: "1.0.0", Public: true},
		"middle":  {Location: "middle", Name: "middle", Version: "1.0.0", Public: true},
		"example": {Location: "example", Name: "example", Version: "1.0.0", Public: true},
	}, Edges: []Edge{
		{Manifest: "package.json", To: "top", Name: "top", Range: "1.0.0", Kind: "prod"},
		{From: "top", To: "middle", Name: "middle", Range: "1.0.0", Kind: "prod"},
		{From: "middle", To: "example", Name: "example", Range: "1.0.0", Kind: "prod"},
	}}
	project := flaggedProject("example", "1.0.0", "1.0.0")
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"top": available(map[string]Release{
			"1.0.1": release(map[string]string{"middle": "1.0.0"}),
			"1.0.2": release(nil),
		}),
		"middle":  available(map[string]Release{"1.0.1": release(nil)}),
		"example": available(map[string]Release{"1.0.1": release(nil)}),
	}}
	result := evaluateFixture(graph, project, evidence)
	first := result.Assessments[0].Results[0]
	if first.Action != ancestorUpgrade || !first.Declared || first.Target != "1.0.2" ||
		first.Ledger[0].Reason != "retained_affected_route" || first.Ledger[1].Result != clears ||
		len(result.Groups) != 1 || result.Groups[0].Package != "top" {
		t.Errorf("declared ancestor route outcome: %+v", result)
	}
}

func TestParentCandidateChecksAdmittedChildRoutes(t *testing.T) {
	graph, project, evidence := parentCandidateFixture()
	evidence.packages["one"] = available(map[string]Release{
		"1.0.0": release(nil),
		"1.1.0": release(map[string]string{"one": "1.0.0"}),
	})
	result := evaluateFixture(graph, project, evidence)
	assessment := result.Assessments[0]
	parent := assessment.Results[1]
	if assessment.Status != unknown || parent.Action != parentUpgrade || parent.Status != unknown ||
		len(parent.Ledger) != 2 || parent.Ledger[1].Reason != "child_routes_unverified" ||
		slices.ContainsFunc(result.Groups, func(group CandidateGroup) bool {
			return slices.ContainsFunc(group.Covered, func(copy CandidateCopy) bool { return copy.Location == "one" })
		}) {
		t.Errorf("a fixed child version reintroduced by its own metadata was counted as covered: %+v", result)
	}
}

func TestBundledCandidateEvidence(t *testing.T) {
	const ownerLocation = "node_modules/owner"
	const childLocation = ownerLocation + "/node_modules/example"
	bundled := true
	graph := Graph{Nodes: map[string]Node{
		ownerLocation: {Location: ownerLocation, Name: "owner", Version: "1.0.0", Public: true},
		childLocation: {Location: childLocation, Name: "example", Version: "1.0.0", Bundled: &bundled, BundleOwner: ownerLocation},
	}, Edges: []Edge{
		{Manifest: "package.json", To: ownerLocation, Name: "owner", Range: ">=1.0.0", Kind: "prod"},
		{From: ownerLocation, To: childLocation, Name: "example", Range: "1.0.0", Kind: "prod"},
	}}
	project := flaggedProject("example", "1.0.0", "1.0.0")
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"owner": available(map[string]Release{
			"1.0.1": release(map[string]string{"example": "1.0.0"}),
			"1.0.2": release(map[string]string{"example": "1.0.1"}),
		}),
	}}
	result := evaluateFixture(graph, project, evidence)
	candidate := result.Assessments[0].Results[0]
	if candidate.Status != unknown || candidate.Ledger[0].Reason != "bundle_unverified" || len(result.Groups) != 0 {
		t.Fatalf("metadata cleared an uninspected bundle: %+v", result)
	}
	evidence.archives = map[string]ArchiveSnapshot{
		"owner@1.0.1": {
			Complete: true, Integrity: "verified-old",
			Packages: []ArchivePackage{{Path: "package/node_modules/example", Name: "example", Version: "1.0.0"}},
		},
		"owner@1.0.2": {
			Complete: true, RootVerified: true, Integrity: "verified-fixed",
			Packages: []ArchivePackage{{Path: "package/node_modules/example", Name: "example", Version: "1.0.1", Terminal: true}},
		},
	}
	result = evaluateFixture(graph, project, evidence)
	candidate = result.Assessments[0].Results[0]
	if candidate.Status != candidateFound || candidate.Action != bundleUpgrade || candidate.Target != "1.0.2" ||
		candidate.Ledger[0].Result != rejected || candidate.Ledger[1].Integrity != "verified-fixed" || len(result.Groups) != 1 {
		t.Fatalf("expected verified bundle evidence: %+v", result)
	}
	fixedArchive := evidence.archives["owner@1.0.2"]
	fixedArchive.Packages[0].Terminal = false
	evidence.archives["owner@1.0.2"] = fixedArchive
	result = evaluateFixture(graph, project, evidence)
	candidate = result.Assessments[0].Results[0]
	if candidate.Status != unknown || candidate.Ledger[0].Result != rejected ||
		candidate.Ledger[1].Reason != "bundle_routes_unverified" || len(result.Groups) != 0 {
		t.Errorf("a nonterminal bundled manifest provided false coverage: %+v", result)
	}
	fixedArchive.Packages[0].Terminal = true
	fixedArchive.RootVerified = false
	evidence.archives["owner@1.0.2"] = fixedArchive
	result = evaluateFixture(graph, project, evidence)
	candidate = result.Assessments[0].Results[0]
	if candidate.Status != unknown || candidate.Ledger[0].Result != rejected ||
		candidate.Ledger[1].Reason != "bundle_root_unverified" || len(result.Groups) != 0 {
		t.Errorf("an unverified root manifest provided false coverage: %+v", result)
	}
}

func TestPrivateCandidateDoesNotUsePublicEvidence(t *testing.T) {
	graph := directCandidateGraph(">=1.0.0")
	graph.Nodes["private"] = Node{Location: "private", Name: "example", Version: "1.0.0"}
	graph.Edges = append(graph.Edges, Edge{Manifest: "private/package.json", To: "private", Name: "example", Kind: "prod", Range: ">=1.0.0"})
	project := flaggedProject("example", "1.0.0", "1.0.0")
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"example": available(map[string]Release{"1.0.1": release(nil)}),
	}}
	result := evaluateFixture(graph, project, evidence)
	if len(evidence.requests) != 1 || len(result.Groups) != 1 || result.Assessments[1].Status != unknown ||
		len(result.Groups[0].Uncovered) != 1 || result.Groups[0].Uncovered[0].Location != "private" ||
		result.Assessments[1].Results[0].Reason != "registry_ineligible" {
		t.Fatalf("private variant relied on the public copy: %+v, requests %v", result, evidence.requests)
	}
}

func TestCandidateLeavesUnverifiedOverrideUnknown(t *testing.T) {
	graph := directCandidateGraph(">=1.0.0")
	node := graph.Nodes["example"]
	node.Override = &Override{Source: "package.json", Selector: "example", Range: ">=1.0.0"}
	graph.Nodes["example"] = node
	project := flaggedProject("example", "1.0.0", "1.0.0")
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"example": available(map[string]Release{"1.0.1": release(nil)}),
	}}
	result := evaluateFixture(graph, project, evidence)
	if len(evidence.requests) != 0 || len(result.Groups) != 0 ||
		result.Assessments[0].Results[0].Reason != "override_unverified" {
		t.Errorf("unverified override was used as a package-manager selection guarantee: %+v", result)
	}
}
