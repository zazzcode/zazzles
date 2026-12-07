package facts

import (
	"reflect"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// nextSteps runs addNextSteps for every affected copy as a remaining copy with the given reason.
func nextSteps(t *testing.T, graph Graph, project model.Project, evidence *candidateEvidence, reason string) map[string][]RecommendationStep {
	t.Helper()
	return nextStepsWithPolicy(t, graph, project, evidence, reason, fixturePolicy())
}

func nextStepsWithPolicy(t *testing.T, graph Graph, project model.Project, evidence *candidateEvidence, reason string, policy VersionPolicy) map[string][]RecommendationStep {
	t.Helper()
	copies := Assess(graph, project, "all", nil, candidateMatch)
	index := indexGraph(graph)
	packages, _ := indexFindings(graph, project.Libraries)
	search := &coordinatedSearch{candidateSearch: &candidateSearch{
		graph: index, reach: index.reachability(), scope: candidateScope("all"),
		source: evidence, match: candidateMatch, packages: packages, policy: &policy,
		snapshots: make(map[string]ReleaseSnapshot), archives: make(map[archiveKey]ArchiveSnapshot),
	}}
	var rec Recommendation
	for _, copy := range copies.Copies {
		if copy.Status == "affected" && copy.Record != nil {
			rec.Remaining = append(rec.Remaining, RecommendationCopy{Location: copy.Location, Record: copy.Record,
				Name: copy.Name, Version: copy.Version, Reason: reason})
		}
	}
	search.addNextSteps(&rec)
	steps := make(map[string][]RecommendationStep)
	for _, copy := range rec.Remaining {
		steps[copy.Location] = copy.NextSteps
	}
	return steps
}

func pinnedChildFixture() (Graph, model.Project, *candidateEvidence) {
	graph := Graph{Nodes: map[string]Node{
		"owner": {Location: "owner", Name: "owner", Version: "1.0.0", Public: true},
		"one":   {Location: "one", Name: "one", Version: "1.0.0", Public: true},
	}, Edges: []Edge{
		{Manifest: "package.json", To: "owner", Name: "owner", Range: "1.0.0", Kind: "prod"},
		{From: "owner", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"},
	}}
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"one": available(map[string]Release{"1.0.1": release(nil), "1.0.2": release(nil), "1.1.0": release(nil)}),
		"owner": available(map[string]Release{
			"1.0.1": release(map[string]string{"one": "1.0.0"}),
			"1.0.2": release(map[string]string{"one": "1.0.1"}),
			"1.1.0": release(map[string]string{"one": ">=1.0.2"}),
			"1.2.0": release(map[string]string{"one": ">=1.0.2"}),
		}),
	}}
	return graph, flaggedProject("one", "1.0.0", "<1.0.2"), evidence
}

// range_excludes under a parent: override to the lowest clearing release plus the lowest parent release admitting it.
func TestNextStepsOverrideAndParentUpgrade(t *testing.T) {
	graph, project, evidence := pinnedChildFixture()
	got := nextSteps(t, graph, project, evidence, "range_excludes")["one"]
	blocking := Edge{From: "owner", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"}
	root := Edge{Manifest: "package.json", To: "owner", Name: "owner", Range: "1.0.0", Kind: "prod"}
	want := []RecommendationStep{
		{Action: "parent-upgrade", Package: "owner", Location: "owner", Current: "1.0.0", Target: "1.1.0", Selectors: []Edge{root}, Reason: "admits_1.0.2"},
		{Action: "override", Package: "one", Location: "one", Target: "1.1.0", Selectors: []Edge{blocking}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("steps = %+v, want %+v", got, want)
	}
}

// Composer has no override: parent upgrades only, or upgrade-blocked naming the parent selector.
func TestNextStepsComposerHasNoOverride(t *testing.T) {
	for _, admits := range []bool{true, false} {
		graph, project, evidence := pinnedChildFixture()
		if !admits {
			delete(evidence.packages["owner"].Releases, "1.1.0")
			delete(evidence.packages["owner"].Releases, "1.2.0")
		}
		composer := fixturePolicy()
		composer.NPM = false
		got := nextStepsWithPolicy(t, graph, project, evidence, "range_excludes", composer)["one"]
		root := Edge{Manifest: "package.json", To: "owner", Name: "owner", Range: "1.0.0", Kind: "prod"}
		want := []RecommendationStep{{Action: "parent-upgrade", Package: "owner", Location: "owner", Current: "1.0.0", Target: "1.1.0", Selectors: []Edge{root}, Reason: "admits_1.0.2"}}
		if !admits {
			want = []RecommendationStep{{Action: "upgrade-blocked", Package: "one", Location: "one", Target: "1.1.0",
				Selectors: []Edge{{From: "owner", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"}}, Reason: "parent_selector_excludes:owner 1.0.0"}}
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("admits=%v: steps = %+v, want %+v", admits, got, want)
		}
	}
}

// A parent with no release admitting a clearing version yields the override alone.
func TestNextStepsNoAdmittingParent(t *testing.T) {
	graph, project, evidence := pinnedChildFixture()
	delete(evidence.packages["owner"].Releases, "1.1.0")
	delete(evidence.packages["owner"].Releases, "1.2.0")
	got := nextSteps(t, graph, project, evidence, "range_excludes")["one"]
	if len(got) != 1 || got[0].Action != "override" || got[0].Target != "1.1.0" {
		t.Fatalf("steps = %+v", got)
	}
}

// A root declaration excluding the fix yields manifest-edit; an admitting one yields refresh.
func TestNextStepsManifestEditAndRefresh(t *testing.T) {
	for _, tc := range []struct{ selector, action, reason string }{
		{"1.0.0", "manifest-edit", ""},
		{">=1.0.0", "refresh", "selectors_admit"},
	} {
		graph := directCandidateGraph(tc.selector)
		evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
			"example": available(map[string]Release{"1.0.1": release(nil), "1.0.2": release(nil)}),
		}}
		got := nextSteps(t, graph, flaggedProject("example", "1.0.0", "<1.0.2"), evidence, "range_excludes")["example"]
		if len(got) != 1 || got[0].Action != tc.action || got[0].Target != "1.0.2" || got[0].Reason != tc.reason {
			t.Fatalf("%s: steps = %+v", tc.selector, got)
		}
		if tc.action == "manifest-edit" && (len(got[0].Selectors) != 1 || got[0].Selectors[0].Range != "1.0.0") {
			t.Fatalf("manifest-edit lost its selector: %+v", got)
		}
	}
}

// A complete snapshot with no clearing release yields replace, flagged when the newest release is deprecated.
func TestNextStepsReplaceWhenNoClearingRelease(t *testing.T) {
	for _, deprecated := range []bool{false, true} {
		graph := directCandidateGraph("1.0.0")
		newest := release(nil)
		newest.Deprecated = &deprecated
		evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
			"example": available(map[string]Release{"1.0.1": newest}),
		}}
		got := nextSteps(t, graph, flaggedProject("example", "1.0.0", "<1.0.2"), evidence, "range_excludes")["example"]
		reason := "no_clearing_release"
		if deprecated {
			reason = "no_clearing_release_deprecated"
		}
		want := []RecommendationStep{{Action: "replace", Package: "example", Location: "example", Reason: reason}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("deprecated=%v: steps = %+v, want %+v", deprecated, got, want)
		}
	}
	// An incomplete snapshot cannot prove absence, so it names no step.
	graph := directCandidateGraph("1.0.0")
	snapshot := available(map[string]Release{"1.0.1": release(nil)})
	snapshot.Complete = false
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": snapshot}}
	if got := nextSteps(t, graph, flaggedProject("example", "1.0.0", "<1.0.2"), evidence, "range_excludes")["example"]; len(got) != 0 {
		t.Fatalf("incomplete snapshot produced steps: %+v", got)
	}
}

// A clearing release that needs an unbound runtime names the blocked upgrade, never replace.
func TestNextStepsBlockedUpgradeNamesRuntime(t *testing.T) {
	graph := directCandidateGraph("1.0.0")
	needs := release(nil)
	needs.Engines = map[string]string{"ext-xml": "*"}
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"example": available(map[string]Release{"1.0.2": needs}),
	}}
	got := nextSteps(t, graph, flaggedProject("example", "1.0.0", "<1.0.2"), evidence, "affected_release")["example"]
	want := []RecommendationStep{{Action: "upgrade-blocked", Package: "example", Location: "example", Target: "1.0.2", Reason: "runtime_unbound:ext-xml"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("steps = %+v, want %+v", got, want)
	}
	// A Composer conflict with a locked version names that package and the conflict constraint.
	conflicting := release(nil)
	conflicting.Conflicts = map[string]string{"example": "<2.0.0"}
	evidence.packages["example"] = available(map[string]Release{"1.0.2": conflicting})
	got = nextSteps(t, graph, flaggedProject("example", "1.0.0", "<1.0.2"), evidence, "affected_release")["example"]
	if len(got) != 1 || got[0].Reason != "conflicting_dependency:example 1.0.0 (<2.0.0)" {
		t.Fatalf("conflict steps = %+v", got)
	}
}

// separate_controller and other skipped reasons get no steps.
func TestNextStepsSkipSeparateController(t *testing.T) {
	graph, project, evidence := pinnedChildFixture()
	for _, reason := range nextStepSkipped {
		if got := nextSteps(t, graph, project, evidence, reason)["one"]; len(got) != 0 {
			t.Fatalf("%s produced steps: %+v", reason, got)
		}
	}
}
