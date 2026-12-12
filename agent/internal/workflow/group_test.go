package workflow

import "testing"

func TestParentUpgradeVerifiesEveryGroupedFinding(t *testing.T) {
	s := fixture(t)
	s.input.Findings[0].Project = "worker"
	s.input.Findings[0].Paths = []string{"worker/lock"}
	s.input.Findings[0].Routes = []string{"parent-upgrade", "replace"}
	s.input.Findings[1].Routes = []string{"parent-upgrade"}
	s = resetScenario(t, s)
	const id = "parser"
	plan := Plan{Route: "parent-upgrade", Digest: testDigest("parent and children"), Covers: []string{"templates"}}
	s.ok("lead", "plan", id, plan)
	s.ok("reviewer", "review", id, Review{Kind: "plan", Digest: plan.Digest, Verdict: "ready", Evidence: testDigest("scope review")})
	s.ok("verifier", "baseline", id, baseline())
	t1 := trial("parent-upgrade")
	t1.Targets = []string{id}
	s.deny("verifier", "trial", id, t1, "every finding")
	t1.Targets = append(t1.Targets, "templates")
	s.ok("verifier", "trial", id, t1)
	s.artifact(id, "spec", "add parent release")
	e := Execution{Candidate: t1.Candidate, Spec: testDigest("add parent release")}
	s.ok("executor", "begin", id, e)
	s.deny("lead", "plan", "templates", Plan{Route: "replace", Digest: testDigest("second writer")}, "group")
	s.ok("executor", "applied", id, e)
	check := baseline()
	check.Tree, check.Evidence = e.Candidate, testDigest("candidate checks")
	zero := 0
	v := Verification{Before: s.input.Base, After: e.Candidate, Scope: coverage(e.Candidate, "worker"), Checks: check,
		Evidence: testDigest("shared comparison"), Regressions: &zero, Targets: []Target{{ID: id, Outcome: "cleared"}}}
	s.deny("verifier", "verify", id, v, "target set")
	v.Targets = append(v.Targets, Target{ID: "templates", Outcome: "cleared"})
	s.ok("verifier", "verify", id, v)
	for _, id := range []string{"parser", "templates"} {
		if s.state.Items[id].Disposition != "verified" || s.state.Items[id].Candidate != e.Candidate {
			t.Fatalf("group member %s missing verified attribution", id)
		}
	}
}

func TestParentCannotAbsorbChildWithCappedReviewAfterRebase(t *testing.T) {
	s := fixture(t)
	s.input.Findings[0].Project = "worker"
	s.input.Findings[0].Paths = []string{"worker/lock"}
	s.input.Findings[0].Routes = []string{"parent-upgrade", "replace"}
	s.input.Findings[1].Routes = []string{"parent-upgrade", "upgrade"}
	s = resetScenario(t, s)
	s.ok("lead", "plan", "templates", Plan{Route: "parent-upgrade", Digest: testDigest("round one")})
	s.ok("reviewer", "review", "templates", Review{Kind: "plan", Digest: testDigest("round one"), Verdict: "revise", Cause: "text", Evidence: testDigest("review one")})
	s.ok("lead", "plan", "templates", Plan{Route: "parent-upgrade", Digest: testDigest("round two")})
	s.ok("other-reviewer", "review", "templates", Review{Kind: "plan", Digest: testDigest("round two"), Verdict: "revise", Cause: "trial", Evidence: testDigest("review two")})
	s.ok("operator", "rebase", "", Rebase{Base: testDigest("new base"), Evidence: testDigest("real rebase")})
	group := Plan{Route: "parent-upgrade", Digest: testDigest("parent and children"), Covers: []string{"templates"}}
	s.deny("lead", "plan", "parser", group, "group requires eligible")
	s.plan("parser", "upgrade")
}

func TestParentCannotDiscardChildBaseline(t *testing.T) {
	s := fixture(t)
	s.input.Findings[0].Project = "worker"
	s.input.Findings[0].Paths = []string{"worker/lock"}
	s.input.Findings[0].Routes = []string{"parent-upgrade"}
	s.input.Findings[1].Routes = []string{"parent-upgrade"}
	s = resetScenario(t, s)
	s.ok("verifier", "baseline", "templates", baseline())
	group := Plan{Route: "parent-upgrade", Digest: testDigest("group"), Covers: []string{"templates"}}
	s.deny("lead", "plan", "parser", group, "distinct child behavior baseline")
	s.ok("verifier", "baseline", "parser", baseline())
	s.ok("lead", "plan", "parser", group)
}
