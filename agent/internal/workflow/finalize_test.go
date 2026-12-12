package workflow

import "testing"

func TestFinalizationNeedsOriginalScopes(t *testing.T) {
	f := fixture(t)
	f.input.Findings = nil
	state, err := Replay(f.input, nil)
	if err != nil {
		t.Fatal(err)
	}
	f.state, f.events = state, nil
	zero := 0
	v := Verification{Before: f.input.Base, After: f.input.Base, Scope: coverage(f.input.Base, "app", "worker"),
		Regressions: &zero, Evidence: testDigest("no findings, both scopes")}
	f.deny("verifier", "finalize", "", v, "original project scopes")
	f.ok("verifier", "intake", "", coverage(f.input.Base, "app"))
	f.deny("verifier", "finalize", "", v, "original project scopes")
	f.ok("verifier", "intake", "", v.Scope)
	f.ok("verifier", "finalize", "", v)
	if f.state.Report().Outcome != "verified" {
		t.Fatal("fully covered clean baseline should reach a completed no-change decision")
	}
}

func TestFinalizationRejectsAllBaselineReceiptReuse(t *testing.T) {
	s := fixture(t)
	base1, base2 := baseline(), baseline()
	base2.Evidence = testDigest("second baseline observation")
	for id, b := range map[string]Behavior{"parser": base1, "templates": base2} {
		s.state.Items[id].Disposition = "verified"
		s.state.Items[id].baseline = &b
	}
	tree := testDigest("combined candidate")
	zero := 0
	check := base1
	check.Tree = tree
	v := Verification{Before: s.input.Base, After: tree, Scope: coverage(tree, "app", "worker"), Regressions: &zero,
		Evidence: testDigest("combined comparator"), Targets: []Target{{ID: "parser", Outcome: "cleared"}, {ID: "templates", Outcome: "cleared"}},
		CombinedChecks: []Behavior{check}}
	for _, evidence := range []string{base1.Evidence, base2.Evidence} {
		v.CombinedChecks[0].Evidence = evidence
		for range 64 {
			if err := s.state.finalize(v); err == nil {
				t.Fatal("finalization reused the evidence from an original baseline")
			}
		}
	}
	v.CombinedChecks[0].Evidence = testDigest("combined observation")
	if err := s.state.finalize(v); err != nil {
		t.Fatal(err)
	}
}

func TestFinalizationAfterRebaseRetainsOriginalScopeEvidence(t *testing.T) {
	s := fixture(t)
	s.input.Findings = nil
	s = resetScenario(t, s)
	candidate := testDigest("rebased tree")
	s.ok("operator", "rebase", "", Rebase{Base: candidate, Evidence: testDigest("recorded lineage")})
	s.ok("verifier", "intake", "", coverage(candidate, "app", "worker"))
	zero := 0
	s.ok("verifier", "finalize", "", Verification{Before: s.input.Base, After: candidate,
		Scope: coverage(candidate, "app", "worker"), Regressions: &zero, Evidence: testDigest("both baselines retained")})
}

func TestIntakeRetainsUnassignedAuditFindings(t *testing.T) {
	s := fixture(t)
	s.input.Findings = nil
	s = resetScenario(t, s)
	scopes := coverage(s.input.Base, "app", "worker")
	scopes.Scopes[0].Associations = []string{testDigest("an observed advisory association")}
	s.ok("verifier", "intake", "", scopes)
	if s.state.covered("app") || !s.state.covered("worker") {
		t.Fatal("an omitted finding must hold its own project only")
	}
	zero := 0
	s.deny("verifier", "finalize", "", Verification{Before: s.input.Base, After: s.input.Base, Scope: scopes,
		Regressions: &zero, Evidence: testDigest("ignored baseline row")}, "original project scopes")
}
