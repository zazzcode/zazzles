package facts

import (
	"reflect"
	"testing"
)

func planCopy(location string) RecommendationCopy {
	return RecommendationCopy{Location: location, Record: &RecordKey{}, Name: location}
}

func planRec(id string, covered []string, actions ...RecommendationAction) Recommendation {
	r := Recommendation{ID: id, Status: candidateFound, Actions: actions}
	for _, location := range covered {
		r.Covered = append(r.Covered, planCopy(location))
	}
	return r
}

func planRefresh(pkg, location, target string) RecommendationAction {
	return RecommendationAction{Action: rangeRefreshAction, Package: pkg, Location: location, Target: target}
}

func TestConsolidatePlanNilWithoutRecommendations(t *testing.T) {
	// Rule: no recommendations returns nil.
	if consolidatePlan(nil) != nil {
		t.Fatal("expected nil plan")
	}
}

func TestConsolidatePlanDedupesOverlappingActions(t *testing.T) {
	// Rule: identical actions from picked recommendations merge into one action listing both IDs.
	a := planRec("a", []string{"l1", "l2"}, planRefresh("p", "l1", "1.1"), planRefresh("q", "l2", "2.0"))
	b := planRec("b", []string{"l1", "l3"}, planRefresh("p", "l1", "1.1"), planRefresh("r", "l3", "3.0"))
	plan := consolidatePlan([]Recommendation{a, b})
	if len(plan.Actions) != 3 || !reflect.DeepEqual(plan.Actions[0].Recommendations, []string{"a", "b"}) {
		t.Fatalf("actions = %+v", plan.Actions)
	}
	if !reflect.DeepEqual(plan.Covered, []string{"l1", "l2", "l3"}) || len(plan.Conflicts) != 0 {
		t.Fatalf("plan = %+v", plan)
	}
}

func TestConsolidatePlanGreedyPicksWidestAndSkipsNoGain(t *testing.T) {
	// Rule: greedy cover picks the widest first and skips recommendations that add nothing.
	small := planRec("a-small", []string{"l1"}, planRefresh("p", "l1", "1.1"))
	wide := planRec("z-wide", []string{"l1", "l2", "l3"}, planRefresh("p", "l1", "1.1"))
	plan := consolidatePlan([]Recommendation{small, wide})
	if !reflect.DeepEqual(plan.Recommendations, []string{"z-wide"}) {
		t.Fatalf("recommendations = %v", plan.Recommendations)
	}
}

func TestConsolidatePlanConflictKeepsFirst(t *testing.T) {
	// Rule: differing targets at one package location record a conflict and keep the first action.
	a := planRec("a", []string{"l1", "l2"}, planRefresh("p", "l1", "1.1"))
	b := planRec("b", []string{"l1", "l3"}, planRefresh("p", "l1", "1.2"))
	plan := consolidatePlan([]Recommendation{a, b})
	want := []PlanConflict{{Package: "p", Location: "l1", Targets: []string{"1.1", "1.2"}, Recommendations: []string{"a", "b"}}}
	if !reflect.DeepEqual(plan.Conflicts, want) || len(plan.Actions) != 1 || plan.Actions[0].Target != "1.1" {
		t.Fatalf("plan = %+v", plan)
	}
}

func TestConsolidatePlanSkipsEmptyRangeRefresh(t *testing.T) {
	// Rule: an empty-target range-refresh is dropped when another action changes its location.
	a := planRec("a", []string{"l1"}, planRefresh("p", "l1", ""),
		RecommendationAction{Action: "direct-upgrade", Package: "p", Location: "l1", Target: "2.0"})
	plan := consolidatePlan([]Recommendation{a})
	if len(plan.Actions) != 1 || plan.Actions[0].Action != "direct-upgrade" {
		t.Fatalf("actions = %+v", plan.Actions)
	}
}

func TestConsolidatePlanRemainingPrefersActionableCopy(t *testing.T) {
	// Rule: remaining excludes covered locations and prefers non-separate_controller entries.
	a := planRec("a", []string{"l1"}, planRefresh("p", "l1", "1.1"))
	sep := planCopy("l9")
	sep.Reason = separateControllerReason
	a.Remaining = []RecommendationCopy{sep, planCopy("l1")}
	b := planRec("b", nil)
	other := planCopy("l9")
	other.Reason = "other"
	other.NextSteps = []RecommendationStep{{Action: "override"}}
	b.Remaining = []RecommendationCopy{other}
	plan := consolidatePlan([]Recommendation{a, b})
	if len(plan.Remaining) != 1 || plan.Remaining[0].Reason != "other" {
		t.Fatalf("remaining = %+v", plan.Remaining)
	}
}

func TestConsolidatePlanWithoutCandidatesKeepsAllRemaining(t *testing.T) {
	// Rule: no candidate-found recommendations yield empty lists and every copy remains.
	a := Recommendation{ID: "a", Status: unknown, Covered: []RecommendationCopy{planCopy("l1")}, Remaining: []RecommendationCopy{planCopy("l2")}}
	plan := consolidatePlan([]Recommendation{a})
	if plan.Recommendations == nil || plan.Actions == nil || plan.Covered == nil ||
		len(plan.Recommendations)+len(plan.Actions)+len(plan.Covered) != 0 || len(plan.Remaining) != 2 {
		t.Fatalf("plan = %+v", plan)
	}
}
