package workflow

import "testing"

func TestExecutionRecovery(t *testing.T) {
	s := fixture(t)
	const id = "parser"
	s.plan(id, "upgrade")
	s.ok("verifier", "baseline", id, baseline())
	t1 := trial("upgrade")
	s.ok("verifier", "trial", id, t1)
	s.artifact(id, "spec", "upgrade")
	run := Execution{Candidate: t1.Candidate, Spec: testDigest("upgrade")}
	s.ok("executor", "begin", id, run)
	replayed, err := Replay(s.input, s.events)
	if err != nil {
		t.Fatal(err)
	}
	work := replayed.Report().Items[0]
	if work.Action != "resolve" || work.Execution == nil || *work.Execution != run {
		t.Fatalf("restart lost the exact intent: %+v", work)
	}
	s.ok("verifier", "resolve", id, Resolve{Execution: run, Outcome: "applied", ObservedTree: t1.Candidate, Evidence: testDigest("readback")})
	s.deny("verifier", "resolve", id, Resolve{Execution: run, Outcome: "restored", ObservedTree: t1.Candidate, Evidence: testDigest("rollback")}, "restored base")
	s.ok("verifier", "resolve", id, Resolve{Execution: run, Outcome: "restored", ObservedTree: s.input.Base, Evidence: testDigest("rollback")})
	s.deny("verifier", "trial", id, t1, "already recorded")
	t1.Evidence = testDigest("different output same inputs")
	s.deny("verifier", "trial", id, t1, "changed inputs")
	t1.Inputs = testDigest("new fixture")
	s.ok("verifier", "trial", id, t1)
	s.deny("executor", "begin", id, run, "ready plan, spec")
}

func TestReplacementCannotSkipClassification(t *testing.T) {
	s := fixture(t)
	s.plan("templates", "replace")
	i := s.state.Items["templates"]
	if !i.Refactor || len(i.Tasks) != 3 {
		t.Fatalf("replacement did not open migration work: %+v", i)
	}
	s.deny("lead", "artifact", "templates", Artifact{Kind: "design", Digest: testDigest("unqualified")}, "recorded refactor")
	s.deny("verifier", "baseline", "templates", baseline(), "coverage")
}

func TestTechnicalBlockerNeedsCurrentFailedAlternatives(t *testing.T) {
	s := fixture(t)
	const id = "parser"
	s.plan(id, "upgrade")
	first := Trial{Route: "upgrade", Base: s.input.Base, Inputs: testDigest("original"), Evidence: testDigest("negative"), Failure: "incompatible selector"}
	s.ok("verifier", "trial", id, first)
	block := Blocker{Owner: "lead", Failure: "incompatible selector", Alternatives: []string{first.Evidence}, Paths: []string{"worker/lock"},
		Capability: "a compatible parent release", Next: "verify the parent range on the locked input", Trigger: "supported parent release"}
	s.ok("lead", "block", id, block)
	s.deny("lead", "resume", id, Resume{Trigger: "timer", Evidence: testDigest("time")}, "recorded trigger")
	s.ok("lead", "resume", id, Resume{Trigger: block.Trigger, Evidence: testDigest("new parent")})
	s.ok("verifier", "trial", id, trial("upgrade"))
	s.deny("lead", "block", id, block, "current base")
	if s.state.Items[id].Disposition != "open" {
		t.Fatal("a technical blocker closed the finding")
	}
}

func TestMissingScopeLeavesIndependentProjectEligible(t *testing.T) {
	s := fixture(t)
	s.ok("verifier", "intake", "", intakeCoverage(s.input, "worker"))
	s.plan("templates", "replace")
	s.deny("verifier", "trial", "templates", trial("replace"), "scope evidence unavailable")
	s.plan("parser", "upgrade")
	s.ok("verifier", "trial", "parser", trial("upgrade"))
	if s.state.Items["parser"].Trial == nil {
		t.Fatal("incomplete independent project blocked a usable result")
	}
}
