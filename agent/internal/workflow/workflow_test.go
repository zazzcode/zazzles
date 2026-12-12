package workflow

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func testDigest(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

type scenario struct {
	t      *testing.T
	input  Input
	state  *State
	events []Event
	keys   map[string]ed25519.PrivateKey
}

func fixture(t *testing.T) *scenario {
	t.Helper()
	input := Input{
		Schema: Schema, Profile: "dependency", Execute: true, Run: "synthetic", Base: testDigest("base"), Policy: "consequential",
		Projects: []string{"app", "worker"},
		Findings: []Finding{
			{ID: "templates", Association: testDigest("templates association"), Project: "app", Owner: "lead", Routes: []string{"replace"}, Paths: []string{"app/lock"}},
			{ID: "parser", Association: testDigest("parser association"), Project: "worker", Owner: "lead", Routes: []string{"upgrade"}, Paths: []string{"worker/lock"}},
		},
	}
	keys := make(map[string]ed25519.PrivateKey)
	for _, role := range []string{"lead", "reviewer", "other-reviewer", "third-reviewer", "operator", "executor", "verifier"} {
		seed := sha256.Sum256([]byte(role))
		key := ed25519.NewKeyFromSeed(seed[:])
		keys[role] = key
		kind := role
		if strings.Contains(role, "reviewer") {
			kind = "reviewer"
		}
		input.Actors = append(input.Actors, Actor{ID: role, Role: kind, Key: hex.EncodeToString(key.Public().(ed25519.PublicKey))})
	}
	state, err := Replay(input, nil)
	if err != nil {
		t.Fatal(err)
	}
	s := &scenario{t: t, input: input, state: state, keys: keys}
	s.ok("verifier", "intake", "", intakeCoverage(input, "app", "worker"))
	return s
}

func (s *scenario) event(actor, action, target string, value any) Event {
	s.t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		s.t.Fatal(err)
	}
	n := len(s.events) + 1
	e := Event{ID: "event-" + time.Unix(int64(n), 0).UTC().Format("150405"), Actor: actor,
		Action: action, Finding: target, Data: data, Sequence: n, Previous: s.state.Head,
		Time: time.Unix(int64(n), 0).UTC()}
	if err := Sign(s.state.Pin, &e, s.keys[actor]); err != nil {
		s.t.Fatal(err)
	}
	return e
}

func (s *scenario) ok(actor, action, target string, data any) {
	s.t.Helper()
	e := s.event(actor, action, target, data)
	log := append(append([]Event(nil), s.events...), e)
	st, err := Replay(s.input, log)
	if err != nil {
		s.t.Fatalf("%s %s: %v", action, target, err)
	}
	s.events, s.state = log, st
}

func (s *scenario) deny(actor, action, target string, data any, reason string) {
	s.t.Helper()
	e := s.event(actor, action, target, data)
	_, err := Replay(s.input, append(append([]Event(nil), s.events...), e))
	if err == nil || !strings.Contains(err.Error(), reason) {
		s.t.Fatalf("%s %s: got %v, want %s", action, target, err, reason)
	}
}

func intakeCoverage(input Input, projects ...string) Inventory {
	result := coverage(input.Base, projects...)
	for idx := range result.Scopes {
		scope := &result.Scopes[idx]
		if scope.Scope != "all" {
			continue
		}
		for _, finding := range input.Findings {
			if finding.Project == scope.Project {
				scope.Associations = append(scope.Associations, finding.Association)
			}
		}
	}
	return result
}

func coverage(tree string, projects ...string) Inventory {
	result := Inventory{Tree: tree}
	for _, project := range projects {
		for _, scope := range []string{"all", "production"} {
			result.Scopes = append(result.Scopes, Scope{Project: project, Scope: scope, Status: "audited", Associations: []string{},
				Evidence: testDigest(project + scope + tree), Lock: testDigest(project + tree)})
		}
	}
	return result
}

func (s *scenario) plan(id, route string) {
	s.t.Helper()
	s.ok("lead", "plan", id, Plan{Route: route, Digest: testDigest(id + "plan")})
	s.ok("reviewer", "review", id, Review{Kind: "plan", Digest: testDigest(id + "plan"), Verdict: "ready", Evidence: testDigest("review")})
}

func (s *scenario) artifact(id, kind, value string) {
	s.t.Helper()
	digest := testDigest(value)
	s.ok("lead", "artifact", id, Artifact{Kind: kind, Digest: digest})
	s.ok("reviewer", "review", id, Review{Kind: kind, Digest: digest, Verdict: "ready", Evidence: testDigest("review" + digest)})
}

func baseline() Behavior {
	return Behavior{Tree: testDigest("base"), Check: testDigest("check"), Evidence: testDigest("baseline"), Cases: 2,
		Passed: 2, Setup: true, Negative: true}
}

func trial(route string) Trial {
	return Trial{Route: route, Base: testDigest("base"), Candidate: testDigest(route + "candidate"),
		Inputs: testDigest(route + "inputs"), Evidence: testDigest(route + "trial"), Passed: true}
}

func TestRefactorWorkflow(t *testing.T) {
	s := fixture(t)
	const id = "templates"
	s.plan(id, "replace")
	r := Refactor{Impact: "public-api", Evidence: testDigest("caller")}
	s.ok("lead", "refactor", id, r)
	s.ok("lead", "refactor", id, r)
	item := s.state.Items[id]
	if !item.Refactor || item.Disposition != "open" || len(item.Tasks) != 3 {
		t.Fatalf("%+v", item)
	}
	s.artifact(id, "design", "design")
	s.ok("verifier", "coverage", id, Coverage{Check: testDigest("check"), Evidence: testDigest("coverage"), Gaps: true})
	if len(s.state.Items[id].Tasks) != 4 {
		t.Fatal("missing tests-only work")
	}
	s.deny("verifier", "baseline", id, baseline(), "test-spec")
	s.artifact(id, "test-spec", "test")
	s.ok("operator", "approve", id, Artifact{Kind: "test-spec", Digest: testDigest("test")})
	empty := baseline()
	empty.Cases, empty.Passed = 0, 0
	s.deny("verifier", "baseline", id, empty, "behavior")
	s.ok("verifier", "baseline", id, baseline())
	s.ok("verifier", "trial", id, trial("replace"))
	s.artifact(id, "spec", "migration")
	run := Execution{Candidate: trial("replace").Candidate, Spec: testDigest("migration")}
	s.deny("executor", "begin", id, run, "human approval")
	s.ok("operator", "approve", id, Artifact{Kind: "spec", Digest: run.Spec})
	s.artifact(id, "spec", "revised migration")
	run.Spec = testDigest("revised migration")
	s.deny("executor", "begin", id, run, "human approval")
	s.ok("operator", "approve", id, Artifact{Kind: "spec", Digest: run.Spec})
	s.ok("executor", "begin", id, run)
	if s.state.Items[id].Disposition != "open" {
		t.Fatal("refactor or approval cleared the finding")
	}
}

func TestReviewRecovery(t *testing.T) {
	s := fixture(t)
	s.ok("lead", "plan", "templates", Plan{Route: "replace", Digest: testDigest("p1")})
	s.ok("verifier", "trial", "templates", trial("replace"))
	s.ok("reviewer", "review", "templates", Review{Kind: "plan", Digest: testDigest("p1"), Verdict: "revise", Cause: "text", Evidence: testDigest("r1")})
	s.ok("lead", "plan", "templates", Plan{Route: "replace", Digest: testDigest("p2")})
	if s.state.Items["templates"].Trial == nil {
		t.Fatal("text repair invalidated independent trial")
	}
	s.deny("reviewer", "review", "templates", Review{Kind: "plan", Digest: testDigest("p2"), Verdict: "ready", Evidence: testDigest("r2")}, "fresh reviewer")
	s.ok("other-reviewer", "review", "templates", Review{Kind: "plan", Digest: testDigest("p2"), Verdict: "revise", Cause: "trial", Evidence: testDigest("r2")})
	if s.state.Items["templates"].Trial != nil {
		t.Fatal("failed trial survived review")
	}
	s.deny("lead", "plan", "templates", Plan{Route: "replace", Digest: testDigest("renamed")}, "review cap")
	s.plan("parser", "upgrade")
	if s.state.Items["parser"].PlanReview.Verdict != "ready" {
		t.Fatal("independent plan stranded")
	}
}

func TestExactVerification(t *testing.T) {
	s := fixture(t)
	const id = "parser"
	s.plan(id, "upgrade")
	s.ok("verifier", "baseline", id, baseline())
	s.ok("verifier", "trial", id, trial("upgrade"))
	s.artifact(id, "spec", "upgrade")
	tree := trial("upgrade").Candidate
	run := Execution{Candidate: tree, Spec: testDigest("upgrade")}
	s.ok("executor", "begin", id, run)
	s.ok("executor", "applied", id, run)
	check := baseline()
	check.Tree = tree
	check.Evidence = testDigest("candidate behavior")
	zero := 0
	proof := Verification{Before: s.input.Base, After: tree, Scope: coverage(tree, "worker"),
		Checks: check, Regressions: &zero, Evidence: testDigest("comparison"), Targets: []Target{{ID: "templates", Outcome: "cleared"}}}
	s.deny("verifier", "verify", id, proof, "target")
	proof.Targets[0].ID = id
	proof.Targets[0].Outcome = "remaining"
	s.deny("verifier", "verify", id, proof, "target")
	proof.Targets[0].Outcome = "cleared"
	proof.Scope.Scopes = proof.Scope.Scopes[:1]
	s.deny("verifier", "verify", id, proof, "scope")
	proof.Scope = coverage(tree, "worker")
	proof.Scope.Scopes[0].Associations = []string{s.state.Items[id].Association}
	s.deny("verifier", "verify", id, proof, "association remains")
	proof.Scope.Scopes[0].Associations = []string{}
	s.ok("verifier", "verify", id, proof)
	if s.state.Items[id].Disposition != "verified" || s.state.Report().Outcome != "partial" {
		t.Fatalf("%+v", s.state.Report())
	}
	s.deny("verifier", "finalize", "", proof, "open finding")
}

func TestHumanRequestForChangesCannotBeApprovedInPlace(t *testing.T) {
	s := fixture(t)
	s.plan("parser", "upgrade")
	s.ok("verifier", "baseline", "parser", baseline())
	s.ok("verifier", "trial", "parser", trial("upgrade"))
	s.artifact("parser", "spec", "first")
	a := Artifact{Kind: "spec", Digest: testDigest("first")}
	s.ok("operator", "request-changes", "parser", OperatorReview{Artifact: a, Reason: "retain the old API response", Evidence: testDigest("operator review")})
	s.deny("operator", "approve", "parser", a, "revised specification")
	s.deny("executor", "begin", "parser", Execution{Candidate: trial("upgrade").Candidate, Spec: a.Digest}, "operator requested")
	s.artifact("parser", "spec", "changed")
	s.ok("operator", "approve", "parser", Artifact{Kind: "spec", Digest: testDigest("changed")})
}
