package facts

import (
	"reflect"
	"testing"
)

// overriddenChildFixture is pinnedChildFixture whose child carries a verified root override:
// the override, not the parent's pin, selects the child's version.
func overriddenChildFixture(overrideRange string) (Graph, *candidateEvidence) {
	graph, _, evidence := pinnedChildFixture()
	child := graph.Nodes["one"]
	child.Override = &Override{Source: "package.json", Selector: "one", Range: overrideRange, Verified: true}
	graph.Nodes["one"] = child
	evidence.packages["one"] = available(map[string]Release{
		"1.0.1": release(nil), "1.0.2": release(nil), "1.1.0": release(nil),
	})
	return graph, evidence
}

// A verified root override replaces the parents' ranges for the package it names: a refresh
// reaches a clearing release the parents' pin excludes, and no parent move is named.
func TestNextStepsOverrideIsTheSelector(t *testing.T) {
	graph, evidence := overriddenChildFixture(">=1.0.0")
	_, project, _ := pinnedChildFixture()
	got := nextSteps(t, graph, project, evidence, "range_excludes")["one"]
	want := []RecommendationStep{{Action: "refresh", Package: "one", Location: "one", Target: "1.1.0", Reason: "selectors_admit",
		ResolvesTo: "1.1.0", ResolvesStatus: "clears"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("steps = %+v, want %+v", got, want)
	}
}

// A release the override admits is admitted for every dependent, whatever their ranges say.
func TestCheckSelectorAdmitsWhatTheOverrideAdmits(t *testing.T) {
	graph, evidence := overriddenChildFixture(">=1.0.0")
	_, _, _ = pinnedChildFixture()
	index := indexGraph(graph)
	policy := fixturePolicy()
	s := &candidateSearch{graph: index, source: evidence, match: candidateMatch, policy: &policy,
		snapshots: map[string]ReleaseSnapshot{}, archives: map[archiveKey]ArchiveSnapshot{}}
	node := graph.Nodes["one"]
	node.Location = "one"
	edge := Edge{From: "owner", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"}
	if outcome, _ := s.checkSelector(node, "1.0.2", edge, false); outcome != clears {
		t.Fatalf("override >=1.0.0 admits 1.0.2, got %q", outcome)
	}
	node.Override.Range = "=1.0.1"
	if outcome, _ := s.checkSelector(node, "1.0.2", edge, false); outcome == clears {
		t.Fatal("neither the override nor the pin admits 1.0.2")
	}
}

// A parent release whose declaration still admits the locked child leaves the child where it
// is, because the package manager keeps a locked version that satisfies every selector. Such a
// release is not a step that clears the copy.
func TestParentStepNeedsTheLockedChildExcluded(t *testing.T) {
	graph, project, evidence := pinnedChildFixture()
	evidence.packages["owner"] = available(map[string]Release{
		"1.1.0": release(map[string]string{"one": ">=1.0.0"}),
		"1.2.0": release(map[string]string{"one": ">=1.0.2"}),
	})
	got := nextSteps(t, graph, project, evidence, "range_excludes")["one"]
	for _, step := range got {
		if step.Action == "parent-upgrade" && step.Target != "1.2.0" {
			t.Fatalf("1.1.0 keeps the locked affected child; steps = %+v", got)
		}
	}
	if len(got) == 0 || got[0].Action != "parent-upgrade" || got[0].Target != "1.2.0" {
		t.Fatalf("steps = %+v, want parent-upgrade to 1.2.0 first", got)
	}
}

// The override's range, not the dependents', bounds the release a refresh forecasts.
func TestRefreshForecastStopsAtTheOverrideRange(t *testing.T) {
	graph, evidence := overriddenChildFixture("<=1.0.2")
	_, project, _ := pinnedChildFixture()
	steps := nextSteps(t, graph, project, evidence, "range_excludes")["one"]
	if len(steps) == 0 || steps[0].Action != "refresh" || steps[0].ResolvesTo != "1.0.2" || steps[0].Target != "1.0.2" {
		t.Fatalf("steps = %+v, want a refresh forecast to 1.0.2", steps)
	}
}
