package facts

import (
	"slices"
	"testing"
)

// inPlaceFixture is a declared controller whose child has an in-range clearing release that
// declares a dependency absent from the lock, and a later major of the controller that clears
// the child with no dependency of its own.
func inPlaceFixture(leaf bool) (Graph, *candidateEvidence) {
	graph := Graph{Nodes: map[string]Node{
		"owner": {Location: "owner", Name: "owner", Version: "1.0.0", Public: true},
		"one":   {Location: "one", Name: "one", Version: "1.0.0", Public: true},
	}, Edges: []Edge{
		{Manifest: "package.json", To: "owner", Name: "owner", Range: ">=1.0.0", Kind: "prod"},
		{From: "owner", To: "one", Name: "one", Range: "<=1.5.0", Kind: "prod"},
	}}
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"owner": available(map[string]Release{"2.0.0": release(map[string]string{"one": ">=2.0.0"})}),
		"one": available(map[string]Release{
			"1.0.1": release(map[string]string{"leaf": ">=1.0.0"}),
			"2.0.0": release(nil),
		}),
	}}
	if leaf {
		evidence.packages["leaf"] = available(map[string]Release{"1.0.0": release(nil)})
	}
	return graph, evidence
}

// When the in-range refresh of a child was held only because its own dependency had no lock
// route, the resolution pass verifies it, and a refresh that clears every copy the breaking
// release clears is the recommendation. The breaking release stays as an alternative.
func TestVerifiedInRangeRefreshBeatsABreakingRoute(t *testing.T) {
	graph, evidence := inPlaceFixture(true)
	found := recommendFixture(graph, flaggedProject("one", "1.0.0", "<=1.0.0"), evidence)
	if found.Status != candidateFound || len(found.Covered) != 1 || found.Covered[0].Location != "one" {
		t.Fatalf("recommendation: %+v", found)
	}
	for _, action := range found.Actions {
		if action.Target != "" && action.Action != "child-refresh" {
			t.Fatalf("the breaking release was chosen: %+v", found.Actions)
		}
	}
	refresh := slices.IndexFunc(found.Actions, func(a RecommendationAction) bool {
		return a.Action == "child-refresh" && a.Package == "one" && a.Target == "1.0.1"
	})
	full := slices.IndexFunc(found.Alternatives, func(a RecommendationAlternative) bool { return a.Kind == "full_coverage" && a.Target == "2.0.0" })
	if refresh < 0 || full < 0 || len(found.Evaluated) == 0 || found.Evaluated[0].Target != "" || found.Evaluated[0].Status != candidateFound {
		t.Fatalf("refresh %d, alternative %d, evaluated %+v, alternatives %+v", refresh, full, found.Evaluated, found.Alternatives)
	}
}

// Without the documents of the refreshed child's own dependency the verification cannot run, so
// the breaking route stays chosen and the in-place trial keeps its hold.
func TestUnverifiableInRangeRefreshKeepsTheBreakingRoute(t *testing.T) {
	graph, evidence := inPlaceFixture(false)
	found := recommendFixture(graph, flaggedProject("one", "1.0.0", "<=1.0.0"), evidence)
	if len(found.Actions) == 0 || found.Actions[0].Target != "2.0.0" || len(found.Evaluated) == 0 ||
		!slices.Contains(found.Evaluated[0].Held, "child_routes_unverified") {
		t.Fatalf("recommendation: %+v", found)
	}
}
