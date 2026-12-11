package facts

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestCandidateGapsAreLocal(t *testing.T) {
	for _, tc := range []struct {
		name, target, kind, reason string
		wantPartial                bool
	}{
		{"unknown subtree", "", "prod", "unresolved_dependency", true},
		{"unknown consumer", "", "prod", "unresolved_dependency", true},
		{"excluded optional", "", "optional", "platform_excluded", false},
		{"dev-only subtree", "", "dev", "unresolved_dependency", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			graph := directCandidateGraph(">=1.0.0")
			graph.Nodes["other"] = Node{Location: "other", Name: "other", Version: "1.0.0"}
			parent := Edge{Manifest: "package.json", To: "other", Name: "other", Kind: "prod", Range: "1.0.0"}
			gap := Edge{From: "other", To: tc.target, Name: "other-child", Kind: tc.kind, Reason: tc.reason}
			if tc.kind == "dev" {
				parent.Kind, gap.Kind = "dev", "prod"
			}
			if tc.name == "unknown consumer" {
				gap.Name = "example"
			}
			if tc.reason == "platform_excluded" {
				gap.ExcludedBy = "captured platform"
			}
			graph.Edges = append(graph.Edges, parent, gap)
			project := flaggedProject("example", "1.0.0", "<1.0.2")
			evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
				"example": available(map[string]Release{"1.0.2": release(nil)}),
			}}
			assessment := Assess(graph, project, "prod", nil, candidateMatch)
			result := EvaluateRecommendations(graph, project, assessment, "prod", evidence, fixturePolicy())
			if len(result.Assessments) != 1 || !slices.ContainsFunc(result.Assessments[0].Results, func(item CandidateResult) bool {
				return item.Target == "1.0.2" && item.Status == candidateFound
			}) {
				t.Fatalf("independent candidate was suppressed: %+v", result)
			}
			if got := len(result.Assessments[0].GapIDs) != 0; got != tc.wantPartial {
				t.Fatalf("gap applicability = %v, want %v: %+v", got, tc.wantPartial, result)
			}
		})
	}
}

func fixturePolicy() VersionPolicy {
	return VersionPolicy{NPM: true, Match: candidateMatch, Valid: model.IsVersion, Compare: model.CompareVersions,
		Stable: model.IsVersion, ChangeSize: model.VersionChange}
}

func TestSharedParentRecommendation(t *testing.T) {
	for _, refresh := range []bool{false, true} {
		graph, project, evidence := parentCandidateFixture()
		evidence.packages["owner"].Releases["1.0.1"] = release(map[string]string{"one": "1.1.0", "two": "1.0.0"})
		evidence.packages["owner"].Releases["1.0.2"] = release(map[string]string{"one": "1.1.0", "two": "1.1.0"})
		delete(evidence.packages["owner"].Releases, "1.1.0") // keep the minimum as the only compatible candidate
		if refresh {
			for i := 1; i < len(graph.Edges); i++ {
				graph.Edges[i].Range = ">=1.0.0"
			}
		}
		copies := Assess(graph, project, "all", nil, candidateMatch)
		result := EvaluateRecommendations(graph, project, copies, "all", evidence, fixturePolicy())
		if len(*result.Recommendations) != 1 {
			t.Fatalf("expected one controller recommendation: %+v", result.Recommendations)
		}
		got := (*result.Recommendations)[0]
		target := "1.0.2"
		if refresh {
			target = ""
		}
		if got.Status != candidateFound || got.Coverage != "complete" || !got.MinimumKnown ||
			len(got.Covered) != 2 || len(got.Actions) != 3 || got.Actions[0].Target != target ||
			got.Actions[0].ManifestEdit == refresh || got.Actions[1].Target != "1.1.0" ||
			got.Actions[2].Target != "1.1.0" || !got.RequiresResolution {
			t.Fatalf("refresh=%v: %+v", refresh, got)
		}
	}
}

func TestRecommendationCoverageAndMinimum(t *testing.T) {
	t.Run("coordinated intermediate", func(t *testing.T) {
		graph, project, evidence := parentCandidateFixture()
		graph.Nodes["middle"] = Node{Location: "middle", Name: "middle", Version: "1.0.0", Public: true}
		graph.Edges = append(graph.Edges, Edge{From: "owner", To: "middle", Name: "middle", Range: "1.0.0", Kind: "prod"},
			Edge{From: "middle", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"})
		evidence.packages["middle"] = available(map[string]Release{
			"1.0.0": release(map[string]string{"one": "1.0.0"}),
			"1.0.1": release(map[string]string{"one": ">=1.0.0"}),
		})
		evidence.packages["owner"].Releases["1.0.1"] = release(map[string]string{"one": ">=1.0.0", "two": "1.1.0", "middle": "1.0.1"})
		delete(evidence.packages["owner"].Releases, "1.1.0")
		result := recommendFixture(graph, project, evidence)
		if len(result.Covered) != 2 || len(result.Actions) != 4 || result.Actions[0].Target != "1.0.1" ||
			result.Actions[1].Action != "intermediate-refresh" || result.Actions[1].Target != "1.0.1" ||
			len(result.Covered[0].Selectors) != 2 || result.Covered[0].Target != "1.1.0" || result.ConditionalCopies != 2 {
			t.Fatalf("joint plan did not preserve both child selectors: %+v", result)
		}
	})
	t.Run("pinned intermediate needs explicit override removal", func(t *testing.T) {
		graph, project, evidence := parentCandidateFixture()
		graph.Nodes["middle"] = Node{Location: "middle", Name: "middle", Version: "1.0.0", Public: true,
			Override: &Override{Source: "package.json", Selector: "middle", Range: "1.0.0", Verified: true}}
		graph.Edges = append(graph.Edges, Edge{From: "owner", To: "middle", Name: "middle", Range: "1.0.0", Kind: "prod"},
			Edge{From: "middle", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"})
		evidence.packages["middle"] = available(map[string]Release{
			"1.0.1": release(map[string]string{"one": "1.1.0"}),
		})
		evidence.packages["owner"] = available(map[string]Release{
			"1.0.1": release(map[string]string{"one": "1.1.0", "two": "1.1.0", "middle": "1.0.1"}),
		})
		found := recommendFixture(graph, project, evidence)
		if found.Status == candidateFound || found.Coverage == "complete" || !found.RequiresResolution ||
			!slices.ContainsFunc(found.Actions, func(a RecommendationAction) bool { return a.Action == "remove-override" && a.Location == "middle" }) {
			t.Fatalf("intermediate pin was bypassed: %+v", found)
		}
	})
	t.Run("partial earlier result keeps minimum unknown", func(t *testing.T) {
		graph, project, evidence := parentCandidateFixture()
		evidence.packages["two"].Releases["1.0.1"] = Release{}
		evidence.packages["owner"].Releases["1.0.1"] = release(map[string]string{"one": "1.1.0", "two": "1.0.1"})
		found := recommendFixture(graph, project, evidence)
		// The minimum release is projected (Audit 13.06): its child's metadata is incomplete, so
		// the projected trial stays unknown and the minimum stays unknown.
		if found.Status != candidateFound || found.MinimumKnown || len(found.Evaluated) < 3 || !found.Evaluated[1].Projected ||
			!slices.Contains(found.Evaluated[1].Held, "projection_metadata_incomplete") {
			t.Fatalf("inconclusive earlier joint release was lost: %+v", found)
		}
	})
	t.Run("widened sibling cannot establish route removal", func(t *testing.T) {
		graph, project, evidence := parentCandidateFixture()
		graph.Nodes["sibling"] = Node{Location: "sibling", Name: "sibling", Version: "1.0.0", Public: true}
		graph.Edges = append(graph.Edges, Edge{From: "owner", To: "sibling", Name: "sibling", Range: "1.0.0", Kind: "prod"})
		evidence.packages["owner"] = available(map[string]Release{
			"1.0.1": release(map[string]string{"sibling": ">=1.0.0"}),
		})
		found := recommendFixture(graph, project, evidence)
		// Audit 13.06: the widened selector still admits the locked sibling, which the package
		// manager reuses with its locked subtree, so the projected tree evidences the removal.
		if found.Status != candidateFound || found.Projection == nil || !found.Evaluated[1].Projected ||
			slices.Contains(found.Evaluated[1].Held, "changed_dependency_route") ||
			slices.ContainsFunc(found.Covered, func(c RecommendationCopy) bool { return c.Reason != "removed_by_target" }) {
			t.Fatalf("reused sibling did not evidence the removal: %+v", found)
		}
		// A selector that excludes the locked sibling resolves it afresh; without its metadata
		// the route is unchecked and nothing is claimed removed.
		evidence.packages["owner"].Releases["1.0.1"] = release(map[string]string{"sibling": ">=2.0.0"})
		found = recommendFixture(graph, project, evidence)
		if found.Status == candidateFound || !slices.Contains(found.Evaluated[1].Held, "projection_metadata_incomplete") {
			t.Fatalf("widened selector dropped an unchecked route: %+v", found)
		}
	})
	t.Run("unmatched affected copy remains", func(t *testing.T) {
		graph := directCandidateGraph(">=1.0.0")
		graph.Nodes["other"] = Node{Location: "other", Name: "example", Version: "1.0.1", Public: true}
		graph.Edges = append(graph.Edges, Edge{Manifest: "other/package.json", To: "other", Name: "example", Kind: "prod", Range: "1.0.1"})
		project := flaggedProject("example", "1.0.0", "<1.0.2")
		evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
			"example": available(map[string]Release{"1.0.2": release(nil)}),
		}}
		result := recommendFixture(graph, project, evidence)
		if result.Coverage != "partial" || len(result.Remaining) != 1 || result.Remaining[0].Reason != "unmatched_record" ||
			result.Remaining[0].Record != nil || result.Remaining[0].Version != "1.0.1" {
			t.Fatalf("unmatched copy disappeared: %+v", result)
		}
	})
	t.Run("new affected intermediate disqualifies the plan", func(t *testing.T) {
		graph, project, evidence := parentCandidateFixture()
		graph.Nodes["middle"] = Node{Location: "middle", Name: "middle", Version: "1.0.0", Public: true}
		graph.Edges = append(graph.Edges, Edge{From: "owner", To: "middle", Name: "middle", Range: "1.0.0", Kind: "prod"},
			Edge{From: "middle", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"})
		evidence.packages["middle"] = available(map[string]Release{"1.0.1": release(nil)})
		evidence.packages["owner"] = available(map[string]Release{
			"1.0.1": release(map[string]string{"middle": "1.0.1", "two": "1.1.0"}),
		})
		project.Libraries[0].Advisories[0].Enrichment = &model.Enrichment{OSV: &model.OSVDetail{
			Affected: []model.OSVAffected{{Ecosystem: "npm", Package: "middle", Versions: []string{"1.0.1"}}},
		}}
		found := recommendFixture(graph, project, evidence)
		if found.Status == candidateFound {
			t.Fatalf("recommendation installed a captured affected release: %+v", found)
		}
	})

	t.Run("captured OSV range disqualifies another package's proposed release", func(t *testing.T) {
		graph, project, evidence := parentCandidateFixture()
		project.Libraries[0].Advisories[0].Enrichment = &model.Enrichment{OSV: &model.OSVDetail{
			Affected: []model.OSVAffected{{Ecosystem: "npm", Package: "two", Versions: []string{"1.1.0"}}},
		}}
		result := recommendFixture(graph, project, evidence)
		trial, ok := trialFor(result, "1.1.0")
		if !ok || trial.Status == candidateFound || !slices.Contains(trial.Held, introducesAffected) ||
			!slices.ContainsFunc(trial.Blockers, func(blocker string) bool { return strings.Contains(blocker, "two@1.1.0") }) {
			t.Fatalf("supplemental captured advisory was ignored: %+v", result)
		}
	})
	t.Run("earlier unknown and separate copy", func(t *testing.T) {
		graph, project, evidence := parentCandidateFixture()
		graph.Nodes["one-elsewhere"] = Node{Location: "one-elsewhere", Name: "one", Version: "1.0.0", Public: true}
		graph.Edges = append(graph.Edges, Edge{Manifest: "elsewhere/package.json", To: "one-elsewhere", Name: "one", Range: "1.0.0", Kind: "prod"})
		evidence.packages["owner"].Releases["1.0.1"] = Release{}
		copies := Assess(graph, project, "all", nil, candidateMatch)
		assessment := EvaluateRecommendations(graph, project, copies, "all", evidence, fixturePolicy())
		for _, found := range *assessment.Recommendations {
			if found.Controller.To != "owner" {
				continue
			}
			if found.MinimumKnown || len(found.Covered) != 2 || found.Coverage != "partial" ||
				len(found.Remaining) != 1 || found.Remaining[0].Location != "one-elsewhere" || found.Remaining[0].Reason != "separate_controller" {
				t.Fatalf("overstated minimum or copy coverage: %+v", found)
			}
			return
		}
		t.Fatal("controller absent")
	})
	t.Run("override stays resolver-gated", func(t *testing.T) {
		graph, project, evidence := parentCandidateFixture()
		child := graph.Nodes["one"]
		child.Override = &Override{Source: "package.json", Selector: "one", Range: "1.0.0", Verified: true}
		graph.Nodes["one"] = child
		found := recommendFixture(graph, project, evidence)
		if found.Coverage != "partial" || !found.RequiresResolution || len(found.Remaining) != 1 ||
			found.Remaining[0].Reason != "override_removal_requires_resolution" ||
			!slices.ContainsFunc(found.Actions, func(a RecommendationAction) bool { return a.Action == "remove-override" && a.ManifestEdit }) {
			t.Fatalf("override overstated clearance: %+v", found)
		}
	})
}

func TestRecommendationOrderingAndBounds(t *testing.T) {
	graph, project, evidence := parentCandidateFixture()
	assessment := recommendFixture(graph, project, evidence)
	slices.Reverse(graph.Edges)
	slices.Reverse(project.Libraries)
	reversed := recommendFixture(graph, project, evidence)
	if !reflect.DeepEqual(reversed, assessment) {
		t.Fatalf("recommendation changed with input order: %+v vs %+v", assessment, reversed)
	}
	graph.Nodes["direct"] = Node{Location: "direct", Name: "direct", Version: "1.0.0", Public: true}
	graph.Edges = append(graph.Edges, Edge{Manifest: "package.json", To: "direct", Name: "direct", Kind: "prod", Range: ">=1.0.0"})
	project.Libraries = append(project.Libraries, flaggedProject("direct", "1.0.0", "1.0.0").Libraries...)
	evidence.packages["direct"] = available(map[string]Release{"1.0.1": release(nil)})
	budget := recommendationBudget
	recommendationBudget = candidateLimit
	t.Cleanup(func() { recommendationBudget = budget })
	versions := map[string]Release{}
	for i := 1; i <= candidateLimit+1; i++ {
		versions[fmt.Sprintf("1.0.%d", i)] = release(map[string]string{"one": "1.0.0", "two": "1.0.0"})
	}
	evidence.packages["owner"] = available(versions)
	copies := Assess(graph, project, "all", nil, candidateMatch)
	result := EvaluateRecommendations(graph, project, copies, "all", evidence, fixturePolicy())
	if !slices.ContainsFunc(*result.Recommendations, func(r Recommendation) bool {
		return r.Controller.To == "owner" && r.Reason == "recommendation_limit" && r.Status == "unknown" && !r.MinimumKnown
	}) ||
		!slices.ContainsFunc(result.Assessments, func(a CandidateAssessment) bool { return a.Record.Name == "direct" && a.Status == candidateFound }) {
		t.Fatalf("bound hid direct evidence or implied exhaustion: %+v", result.Recommendations)
	}
}

func recommendFixture(graph Graph, project model.Project, evidence *candidateEvidence) Recommendation {
	copies := Assess(graph, project, "all", nil, candidateMatch)
	result := EvaluateRecommendations(graph, project, copies, "all", evidence, fixturePolicy())
	return (*result.Recommendations)[0]
}
