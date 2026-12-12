package workflow

import (
	"strings"
	"testing"
)

func behaviorFixture() BehaviorRequest {
	plan := BehaviorPlan{Schema: BehaviorSchema, Runner: testDigest("runner"), Harness: testDigest("contract and cases"),
		Authored: true, Cases: []BehaviorCase{
			{ID: "request-success", Boundary: "api", Expectation: "normal", Assertions: 2},
			{ID: "request-rejected", Boundary: "api", Expectation: "error", Assertions: 3},
		}}
	okExit, failedExit := 0, 1
	base := BehaviorObservation{Tree: testDigest("base"), Check: behaviorCheck(plan), Runner: plan.Runner,
		Exit: &okExit, Setup: StepResult{Status: "passed", Evidence: testDigest("setup")},
		Teardown: StepResult{Status: "passed", Evidence: testDigest("teardown")},
		Cases:    []CaseResult{{ID: "request-success", Passed: 2}, {ID: "request-rejected", Passed: 3}}}
	candidate := base
	candidate.Tree = testDigest("candidate")
	control := base
	control.Exit = &failedExit
	control.Cases = []CaseResult{{ID: "request-success", Passed: 1, Failed: 1}, {ID: "request-rejected", Passed: 3}}
	return BehaviorRequest{Plan: plan, Baseline: base, Candidate: &candidate,
		Negative: &BehaviorControl{Case: "request-success", Change: testDigest("wrong expected status"), Observation: control}}
}

func TestBehaviorEvidence(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*BehaviorRequest)
		want   string
	}{
		{"exact parity", func(*BehaviorRequest) {}, ""},
		{"one-sided API plan", func(r *BehaviorRequest) { r.Plan.Cases = r.Plan.Cases[:1] }, "normal and error"},
		{"empty green", func(r *BehaviorRequest) { r.Baseline.Cases = nil }, "case"},
		{"masked setup failure", func(r *BehaviorRequest) { r.Baseline.Setup.Status = "failed" }, "setup"},
		{"incomplete candidate assertions", func(r *BehaviorRequest) {
			r.Candidate.Cases = []CaseResult{{ID: "request-success", Passed: 1}, {ID: "request-rejected", Passed: 3}}
		}, "assertion"},
		{"candidate expects expiry in different units", func(r *BehaviorRequest) { r.Candidate.Check = testDigest("changed expectations") }, "identity"},
		{"missing negative control", func(r *BehaviorRequest) { r.Negative = nil }, "negative"},
		{"unrelated negative case", func(r *BehaviorRequest) { r.Negative.Case = "request-rejected" }, "negative"},
		{"control exits zero", func(r *BehaviorRequest) { r.Negative.Observation.Exit = r.Baseline.Exit }, "negative"},
		{"no candidate teardown", func(r *BehaviorRequest) { r.Candidate.Teardown = StepResult{} }, "teardown"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := behaviorFixture()
			tt.change(&r)
			proof, err := CheckBehavior(r)
			if tt.want != "" {
				if err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Fatalf("got %v, want %s", err, tt.want)
				}
				return
			}
			if err != nil || !proof.Baseline.Negative || !matchesBehavior(*proof.Candidate, &proof.Baseline, r.Candidate.Tree) {
				t.Fatalf("unusable proof %+v: %v", proof, err)
			}
		})
	}
}
