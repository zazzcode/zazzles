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
	return RecommendationAction{Action: rangeRefresh, Package: pkg, Location: location, Target: target}
}

func TestConsolidatePlanNilWithoutRecommendations(t *testing.T) {
	// Rule: no recommendations returns nil.
	if consolidatePlan(nil, nil) != nil {
		t.Fatal("expected nil plan")
	}
}

func TestConsolidatePlan(t *testing.T) {
	sep := planCopy("l9")
	sep.Reason = separateControllerReason
	other := planCopy("l9")
	other.Reason = "other"
	other.NextSteps = []RecommendationStep{{Action: "override"}}
	withRemaining := func(r Recommendation, copies ...RecommendationCopy) Recommendation {
		r.Remaining = copies
		return r
	}
	type want struct {
		recommendations []string
		actions         int
		firstActionIDs  []string
		covered         []string
		conflicts       []PlanConflict
		remaining       []string
	}
	for _, tc := range []struct {
		name string
		recs []Recommendation
		want want
	}{
		{
			// Rule: identical actions from picked recommendations merge into one action listing both IDs.
			name: "dedupes overlapping actions",
			recs: []Recommendation{
				planRec("a", []string{"l1", "l2"}, planRefresh("p", "l1", "1.1"), planRefresh("q", "l2", "2.0")),
				planRec("b", []string{"l1", "l3"}, planRefresh("p", "l1", "1.1"), planRefresh("r", "l3", "3.0")),
			},
			want: want{recommendations: []string{"a", "b"}, actions: 3, firstActionIDs: []string{"a", "b"}, covered: []string{"l1", "l2", "l3"}},
		},
		{
			// Rule: greedy cover picks the widest first and skips recommendations that add nothing.
			name: "greedy picks widest and skips no gain",
			recs: []Recommendation{
				planRec("a-small", []string{"l1"}, planRefresh("p", "l1", "1.1")),
				planRec("z-wide", []string{"l1", "l2", "l3"}, planRefresh("p", "l1", "1.1")),
			},
			want: want{recommendations: []string{"z-wide"}, actions: 1, covered: []string{"l1", "l2", "l3"}},
		},
		{
			// Rule: a recommendation whose target conflicts with a picked one is not picked; covered counts picked ones only and its copies remain.
			name: "conflict excludes the conflicting recommendation",
			recs: []Recommendation{
				planRec("a", []string{"l1", "l2"}, planRefresh("p", "l1", "1.1")),
				planRec("b", []string{"l1", "l3"}, planRefresh("p", "l1", "1.2")),
			},
			want: want{recommendations: []string{"a"}, actions: 1, covered: []string{"l1", "l2"}, remaining: []string{"l3"},
				conflicts: []PlanConflict{{Package: "p", Location: "l1", Targets: []string{"1.1", "1.2"}, Recommendations: []string{"a", "b"}}}},
		},
		{
			// Rule: after a conflict the greedy loop continues with the next best non-conflicting candidate.
			name: "conflict falls through to next candidate",
			recs: []Recommendation{
				planRec("a", []string{"l1", "l2", "l3"}, planRefresh("p", "l1", "1.1")),
				planRec("b", []string{"l1", "l4", "l5"}, planRefresh("p", "l1", "1.2")),
				planRec("c", []string{"l4"}, planRefresh("q", "l4", "2.0")),
			},
			want: want{recommendations: []string{"a", "c"}, actions: 2, covered: []string{"l1", "l2", "l3", "l4"}, remaining: []string{"l5"},
				conflicts: []PlanConflict{{Package: "p", Location: "l1", Targets: []string{"1.1", "1.2"}, Recommendations: []string{"a", "b"}}}},
		},
		{
			// Rule: an empty-target range-refresh is dropped when another action changes its location.
			name: "skips empty range refresh",
			recs: []Recommendation{planRec("a", []string{"l1"}, planRefresh("p", "l1", ""),
				RecommendationAction{Action: "direct-upgrade", Package: "p", Location: "l1", Target: "2.0"})},
			want: want{recommendations: []string{"a"}, actions: 1, covered: []string{"l1"}},
		},
		{
			// Rule: remaining excludes covered locations and prefers non-separate_controller entries.
			name: "remaining prefers actionable copy",
			recs: []Recommendation{
				withRemaining(planRec("a", []string{"l1"}, planRefresh("p", "l1", "1.1")), sep, planCopy("l1")),
				withRemaining(planRec("b", nil), other),
			},
			want: want{recommendations: []string{"a"}, actions: 1, covered: []string{"l1"}, remaining: []string{"l9"}},
		},
		{
			// Rule: no candidate-found recommendations yield empty lists and every copy remains.
			name: "no candidates keeps all remaining",
			recs: []Recommendation{{ID: "a", Status: unknown, Covered: []RecommendationCopy{planCopy("l1")}, Remaining: []RecommendationCopy{planCopy("l2")}}},
			want: want{recommendations: []string{}, covered: []string{}, remaining: []string{"l1", "l2"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan := consolidatePlan(tc.recs, nil)
			var remaining []string
			for _, copy := range plan.Remaining {
				remaining = append(remaining, copy.Location)
			}
			if !reflect.DeepEqual(plan.Recommendations, tc.want.recommendations) || len(plan.Actions) != tc.want.actions ||
				!reflect.DeepEqual(plan.Covered, tc.want.covered) || !reflect.DeepEqual(plan.Conflicts, tc.want.conflicts) ||
				!reflect.DeepEqual(remaining, tc.want.remaining) {
				t.Fatalf("plan = %+v", plan)
			}
			if tc.want.firstActionIDs != nil && !reflect.DeepEqual(plan.Actions[0].Recommendations, tc.want.firstActionIDs) {
				t.Fatalf("first action = %+v", plan.Actions[0])
			}
			if plan.Actions == nil {
				t.Fatal("actions must be non-nil")
			}
		})
	}
}

func TestConsolidatePlanDropsNoOpActions(t *testing.T) {
	// Rule: a plan action must change something; the no-op stays on its recommendation.
	noop := RecommendationAction{Action: rangeRefresh, Package: "eslint-config-next", Location: "l1", Declaration: "15.0.0"}
	edit := RecommendationAction{Action: rangeRefresh, Package: "q", Location: "l2", ManifestEdit: true}
	rec := planRec("a", []string{"l1", "l2"}, noop, edit, planRefresh("p", "l3", "1.1"))
	plan := consolidatePlan([]Recommendation{rec}, nil)
	if len(plan.Actions) != 2 || plan.Actions[0].Package != "q" || plan.Actions[1].Package != "p" {
		t.Fatalf("plan actions = %+v", plan.Actions)
	}
	if len(rec.Actions) != 3 || !reflect.DeepEqual(rec.Actions[0], noop) {
		t.Fatalf("recommendation actions changed: %+v", rec.Actions)
	}
	if len(plan.Conflicts) != 0 {
		t.Fatalf("conflicts = %+v", plan.Conflicts)
	}
}

func TestConsolidatePlanExclusions(t *testing.T) {
	// Rule: every unpicked recommendation is excluded with one reason: own status, conflict, or no added coverage.
	none := Recommendation{ID: "e-none", Status: "none-available"}
	unknownRec := Recommendation{ID: "d-unknown", Status: unknown}
	recs := []Recommendation{
		planRec("a", []string{"l1", "l2"}, planRefresh("p", "l1", "1.1")),
		planRec("b-conflict", []string{"l1", "l3"}, planRefresh("p", "l1", "2.0")),
		planRec("c-dup", []string{"l1"}, planRefresh("p", "l1", "1.1")),
		unknownRec, none,
	}
	plan := consolidatePlan(recs, nil)
	want := []PlanExclusion{
		{"b-conflict", "conflict"}, {"c-dup", "no_added_coverage"},
		{"d-unknown", unknown}, {"e-none", "none-available"},
	}
	if !reflect.DeepEqual(plan.Excluded, want) {
		t.Fatalf("excluded = %+v, want %+v", plan.Excluded, want)
	}
	if !reflect.DeepEqual(plan.Recommendations, []string{"a"}) {
		t.Fatalf("recommendations = %v", plan.Recommendations)
	}
}
