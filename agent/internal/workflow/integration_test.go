package workflow

import "testing"

func TestRefactorWorkflowCompletesOnExactCombinedAssertions(t *testing.T) {
	s := fixture(t)
	s.input.Findings = s.input.Findings[:1]
	s = resetScenario(t, s)
	const id = "templates"
	s.plan(id, "replace")
	s.ok("lead", "refactor", id, Refactor{Impact: "public-api", Evidence: testDigest("changed calling convention")})
	s.artifact(id, "design", "adapter and rollback")
	behavior := behaviorFixture()
	trial := trial("replace")
	behavior.Candidate.Tree = trial.Candidate
	proof, err := CheckBehavior(behavior)
	if err != nil {
		t.Fatal(err)
	}
	s.ok("verifier", "coverage", id, Coverage{Check: proof.Baseline.Check, Evidence: testDigest("caller inventory"), Gaps: true})
	s.artifact(id, "test-spec", "baseline api cases")
	s.ok("operator", "approve", id, Artifact{Kind: "test-spec", Digest: testDigest("baseline api cases")})
	s.ok("verifier", "baseline", id, proof.Baseline)
	s.ok("verifier", "trial", id, trial)
	s.artifact(id, "spec", "new renderer migration")
	intent := Execution{Spec: testDigest("new renderer migration"), Candidate: trial.Candidate}
	s.deny("executor", "begin", id, intent, "human approval")
	s.ok("operator", "approve", id, Artifact{Kind: "spec", Digest: intent.Spec})
	s.ok("executor", "begin", id, intent)
	s.ok("executor", "applied", id, intent)
	zero := 0
	checks := Verification{Before: s.input.Base, After: intent.Candidate, Scope: coverage(intent.Candidate, "app"),
		Checks: *proof.Candidate, Regressions: &zero, Evidence: testDigest("exact advisory rows"),
		Targets: []Target{{ID: id, Outcome: "cleared"}}}
	s.ok("verifier", "verify", id, checks)
	s.deny("verifier", "finalize", "", checks, "required scope")
	checks.Scope = coverage(intent.Candidate, "app", "worker")
	checks.CombinedChecks = []Behavior{checks.Checks}
	checks.Checks = Behavior{}
	s.ok("verifier", "finalize", "", checks)
	report := s.state.Report()
	if report.Outcome != "verified" || report.Final != intent.Candidate {
		t.Fatalf("combined run did not close on measured candidate: %+v", report)
	}
}
