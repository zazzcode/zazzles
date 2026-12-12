package workflow

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

const BehaviorSchema = "zazzles.remediation.behavior/v1"

type BehaviorRequest struct {
	Plan      BehaviorPlan         `json:"plan"`
	Baseline  BehaviorObservation  `json:"baseline"`
	Candidate *BehaviorObservation `json:"candidate,omitempty"`
	Negative  *BehaviorControl     `json:"negative_control,omitempty"`
}

type BehaviorPlan struct {
	Schema   string         `json:"schema"`
	Runner   string         `json:"runner_sha256"`
	Harness  string         `json:"harness_sha256"`
	Authored bool           `json:"authored_for_this_change"`
	Cases    []BehaviorCase `json:"cases"`
}

type BehaviorCase struct {
	ID          string `json:"id"`
	Boundary    string `json:"boundary"`
	Expectation string `json:"expectation"`
	Assertions  int    `json:"assertions"`
}

type BehaviorObservation struct {
	Tree     string       `json:"tree"`
	Check    string       `json:"check_sha256"`
	Runner   string       `json:"runner_sha256"`
	Exit     *int         `json:"exit"`
	Setup    StepResult   `json:"setup"`
	Teardown StepResult   `json:"teardown"`
	Cases    []CaseResult `json:"cases"`
}

type BehaviorControl struct {
	Case        string              `json:"case"`
	Change      string              `json:"changed_expectation_sha256"`
	Observation BehaviorObservation `json:"observation"`
}

type StepResult struct {
	Status   string `json:"status"`
	Evidence string `json:"evidence_sha256"`
}

type CaseResult struct {
	ID     string `json:"id"`
	Passed int    `json:"passed"`
	Failed int    `json:"failed"`
}

type BehaviorProof struct {
	Baseline  Behavior  `json:"baseline"`
	Candidate *Behavior `json:"candidate,omitempty"`
}

func behaviorCheck(plan BehaviorPlan) string {
	data, _ := json.Marshal(plan)
	return hash(data)
}

// CheckBehavior verifies observations from the approved test harness. It
// applies the same case and assertion counts to both revisions.
func CheckBehavior(r BehaviorRequest) (BehaviorProof, error) {
	plan := r.Plan
	cases, err := validateBehaviorPlan(plan)
	if err != nil {
		return BehaviorProof{}, err
	}
	check := behaviorCheck(plan)
	base, err := observeBehavior(r.Baseline, check, plan.Runner, cases, "")
	if err != nil {
		return BehaviorProof{}, err
	}
	if r.Negative != nil {
		control := r.Negative
		if cases[control.Case].ID == "" || control.Observation.Tree != r.Baseline.Tree ||
			!isDigest(control.Change) {
			return BehaviorProof{}, errors.New("negative control must change an expected assertion on the baseline")
		}
		if _, err := observeBehavior(control.Observation, check, plan.Runner, cases, control.Case); err != nil {
			return BehaviorProof{}, fmt.Errorf("negative control: %w", err)
		}
		data, _ := json.Marshal(control)
		base.Evidence = hash(append([]byte(base.Evidence), data...))
		base.Negative = true
	} else if plan.Authored {
		return BehaviorProof{}, errors.New("authored behavior checks require a failing negative control")
	}
	out := BehaviorProof{Baseline: base}
	if r.Candidate != nil {
		if r.Candidate.Tree == r.Baseline.Tree {
			return BehaviorProof{}, errors.New("candidate behavior must identify a distinct tree")
		}
		candidate, err := observeBehavior(*r.Candidate, check, plan.Runner, cases, "")
		if err != nil {
			return BehaviorProof{}, err
		}
		out.Candidate = &candidate
	}
	return out, nil
}

func PrepareBehavior(plan BehaviorPlan) (string, error) {
	if _, err := validateBehaviorPlan(plan); err != nil {
		return "", err
	}
	return behaviorCheck(plan), nil
}

func validateBehaviorPlan(plan BehaviorPlan) (map[string]BehaviorCase, error) {
	if plan.Schema != BehaviorSchema || !isDigest(plan.Runner) || !isDigest(plan.Harness) || len(plan.Cases) == 0 {
		return nil, errors.New("behavior requires a pinned runner, harness and case inventory")
	}
	cases := make(map[string]BehaviorCase, len(plan.Cases))
	api := map[string]bool{}
	for _, c := range plan.Cases {
		if !label(c.ID) || cases[c.ID].ID != "" || c.Assertions < 1 ||
			!slices.Contains([]string{"unit", "integration", "api", "browser"}, c.Boundary) ||
			!slices.Contains([]string{"normal", "error"}, c.Expectation) {
			return nil, errors.New("invalid or duplicate planned behavior case")
		}
		cases[c.ID] = c
		if c.Boundary == "api" {
			api[c.Expectation] = true
		}
	}
	if plan.Authored && len(api) > 0 && (!api["normal"] || !api["error"]) {
		return nil, errors.New("authored API behavior requires normal and error assertions")
	}
	return cases, nil
}

func observeBehavior(run BehaviorObservation, check, runner string, cases map[string]BehaviorCase, fail string) (Behavior, error) {
	if run.Check != check || run.Runner != runner || !isDigest(run.Tree) {
		return Behavior{}, errors.New("behavior run identity differs from the approved check")
	}
	if run.Setup.Status != "passed" || !isDigest(run.Setup.Evidence) {
		return Behavior{}, errors.New("behavior setup is not proven")
	}
	if run.Teardown.Status != "passed" || !isDigest(run.Teardown.Evidence) {
		return Behavior{}, errors.New("behavior teardown is not proven")
	}
	if run.Exit == nil || *run.Exit < 0 || (*run.Exit != 0) != (fail != "") {
		return Behavior{}, errors.New("runner exit did not match the expected outcome")
	}
	if len(run.Cases) != len(cases) {
		return Behavior{}, errors.New("observed behavior case set differs from the plan")
	}
	seen := make(map[string]bool, len(run.Cases))
	for _, result := range run.Cases {
		want := cases[result.ID]
		if want.ID == "" || seen[result.ID] {
			return Behavior{}, errors.New("unknown or duplicate behavior case")
		}
		expectedFailures := 0
		if result.ID == fail {
			expectedFailures = 1
		}
		if result.Failed != expectedFailures || result.Passed != want.Assertions-expectedFailures {
			return Behavior{}, fmt.Errorf("assertion result differs for case %s", result.ID)
		}
		seen[result.ID] = true
	}
	data, _ := json.Marshal(run)
	return Behavior{Tree: run.Tree, Check: check, Evidence: hash(data), Cases: len(cases), Passed: len(cases), Setup: true}, nil
}
