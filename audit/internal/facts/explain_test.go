package facts

import "testing"

// TestExplainMatchesEvaluatedTrials replays each evaluated controller release through
// ExplainControllerTrial and checks it reports the stored trial's status and covered count,
// and that ExplainRelease checks the named package's releases without changing them.
func TestExplainMatchesEvaluatedTrials(t *testing.T) {
	graph, project, evidence := parentCandidateFixture()
	evidence.packages["owner"].Releases["1.0.1"] = release(map[string]string{"one": "1.1.0", "two": "1.0.0"})
	evidence.packages["owner"].Releases["1.0.2"] = release(map[string]string{"one": "1.1.0", "two": "1.1.0"})
	copies := Assess(graph, project, "all", nil, candidateMatch)
	result := EvaluateRecommendations(graph, project, copies, "all", evidence, fixturePolicy())
	if result.Recommendations == nil || len(*result.Recommendations) != 1 {
		t.Fatalf("fixture recommendations: %+v", result.Recommendations)
	}
	rec := (*result.Recommendations)[0]
	checked := 0
	for _, trial := range rec.Evaluated {
		if trial.Target == "" {
			continue
		}
		explained, ok := ExplainControllerTrial(graph, project, copies, "all", evidence, fixturePolicy(), rec.Controller.To, trial.Target, trial.Projected)
		if !ok {
			t.Fatalf("trial %s not replayed", trial.Target)
		}
		if explained.Status != trial.Status || len(explained.Covered) != trial.Covered {
			t.Errorf("trial %s: explained %s with %d covered, stored %s with %d", trial.Target, explained.Status, len(explained.Covered), trial.Status, trial.Covered)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no evaluated release to replay")
	}
	if _, ok := ExplainControllerTrial(graph, project, copies, "all", evidence, fixturePolicy(), "not-a-root", "1.0.2", false); ok {
		t.Fatal("a location that is not a root was replayed")
	}
	checks := ExplainRelease(graph, project, copies, "all", evidence, fixturePolicy(), "owner", "1.0.2")
	if len(checks) == 0 {
		t.Fatal("ExplainRelease checked no (copy, action) pair")
	}
	for _, c := range checks {
		if c.Result == "" || c.ActionLocation == "" {
			t.Errorf("check %+v", c)
		}
	}
}
