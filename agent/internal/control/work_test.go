package control

import (
	"fmt"
	"strings"
	"testing"
)

func h(c string) string   { return strings.Repeat(c, 64) }
func oid(c string) string { return strings.Repeat(c, 40) }
func baseline() Genesis {
	return Genesis{Base: oid("1"), ReviewLimit: 2, Approval: "consequential", Paths: map[string][]string{"a": {"api.js", "package-lock.json"}, "b": {"deps/package-lock.json"}}}
}
func accept(t *testing.T, s *State, a Action) {
	t.Helper()
	if err := s.apply(a); err != nil {
		t.Fatalf("%s: %v", a.Kind, err)
	}
}
func deny(t *testing.T, s *State, a Action) {
	t.Helper()
	before := digest(s)
	if err := s.apply(a); err == nil || before != digest(s) {
		t.Fatalf("%s should fail without mutation", a.Kind)
	}
}
func testCase() Contract {
	return Contract{Harness: h("1"), Runner: h("2"), Cases: []Case{
		{ID: "good", API: "lookup", Kind: "success", Before: "200", After: "200"},
		{ID: "bad", API: "lookup", Kind: "error", Before: "404", After: "404"},
	}}
}
func proposal(id string) Action {
	return Action{Kind: "propose", IDs: []string{id}, Plan: &Plan{Route: "patch", Spec: "Upgrade the locked child to the clearing patch.", Paths: baseline().Paths[id], Checks: testCase(), Trials: []Trial{{Base: oid("1"), Commit: oid("2"), Version: "1.2.3", Resolver: h("a"), Runtime: h("b"), Evidence: h("c"), Outcome: "pass", Option: "minimum"}}}}
}
func step(kind, id, subject string) Action {
	return Action{Kind: kind, IDs: []string{id}, Subject: subject, Reason: "Reviewed exact inputs and outcomes"}
}
func TestRefactorHoldsOnlyItsOwnWork(t *testing.T) {
	s := start(baseline())
	d := Action{Kind: "design", IDs: []string{"a"}, Design: &Design{Route: "replace", Proposal: "Preserve lookup behavior", Callers: []string{"api.js"}, APIs: []string{"lookup"}, Gaps: []string{"bad"}, Consequential: true}}
	accept(t, s, d)
	if s.Items["a"].Next != "review-design" {
		t.Fatal(s)
	}
	accept(t, s, step("review-design", "a", s.Items["a"].Subject))
	if s.Items["a"].Next != "tests" {
		t.Fatal(s)
	}
	p := proposal("a")
	p.Plan.Route = "replace"
	p.Subject = s.Items["a"].Subject
	deny(t, s, p)
	accept(t, s, Action{Kind: "tests", IDs: []string{"a"}, Subject: s.Items["a"].Subject, Checks: &p.Plan.Checks})
	accept(t, s, p)
	subject := s.Items["a"].Subject
	accept(t, s, step("review", "a", subject))
	deny(t, s, step("dispatch", "a", subject))
	b := proposal("b")
	accept(t, s, b)
	bs := s.Items["b"].Subject
	deny(t, s, step("dispatch", "b", bs))
	accept(t, s, step("review", "b", bs))
	accept(t, s, step("dispatch", "b", bs))
	if s.Items["a"].Next != "approve" || s.Items["b"].Next != "observe" || s.Complete {
		t.Fatal(s)
	}
	accept(t, s, step("approve", "a", subject))
	accept(t, s, step("reject", "a", subject))
	deny(t, s, p)
	p.Plan.Spec += " Add rollback coverage."
	accept(t, s, p)
	deny(t, s, step("approve", "a", subject))
	accept(t, s, step("review", "a", s.Items["a"].Subject))
	if s.Items["a"].Next != "approve" {
		t.Fatal("stale human approval")
	}
	accept(t, s, step("reject", "a", s.Items["a"].Subject))
	p.Plan.Spec += " Revised."
	deny(t, s, p)
	if s.Items["a"].Next != "escalate" {
		t.Fatal("cap reset")
	}
}
func TestClosedVocabularyAndNoGroupBypass(t *testing.T) {
	s := start(baseline())
	p := proposal("b")
	p.Plan.Route = "majro"
	deny(t, s, p)
	p.Plan.Route = "replace"
	deny(t, s, p)
	p.Plan.Route = "major"
	p.Plan.Paths = []string{"api.js"}
	deny(t, s, p)
	p = proposal("b")
	p.IDs = []string{"a", "b"}
	s.Genesis.Paths["a"] = append(s.Genesis.Paths["a"], "deps/package-lock.json")
	accept(t, s, p)
	deny(t, s, step("review", "b", s.Items["b"].Subject))
	deny(t, s, step("verify", "b", s.Items["b"].Subject))
}

func TestRejectedMigrationCannotBecomePatch(t *testing.T) {
	s := start(baseline())
	d := Action{Kind: "design", IDs: []string{"b"}, Design: &Design{Route: "runtime", Proposal: "Upgrade runtime", Callers: []string{"index.js"}, APIs: []string{"lookup"}}}
	accept(t, s, d)
	accept(t, s, step("reject", "b", s.Items["b"].Subject))
	deny(t, s, proposal("b"))
	d.Design.Proposal = "Upgrade runtime and replace the retired API"
	accept(t, s, d)
	accept(t, s, step("review-design", "b", s.Items["b"].Subject))
	p := proposal("b")
	p.Plan.Route = "runtime"
	p.Subject = s.Items["b"].Subject
	accept(t, s, p)
}
func TestConflictingIntegrationCanRegroup(t *testing.T) {
	g := baseline()
	g.Paths["a"] = g.Paths["b"]
	s := start(g)
	p := proposal("b")
	p.IDs = []string{"a"}
	accept(t, s, p)
	sub := s.Items["a"].Subject
	for _, k := range []string{"review", "dispatch", "observe"} {
		accept(t, s, step(k, "a", sub))
	}
	accept(t, s, Action{Kind: "verify", IDs: []string{"a"}, Subject: sub, Proof: proof("a")})
	q := proposal("b")
	q.Plan.Trials[0].Commit = oid("3")
	accept(t, s, q)
	other := s.Items["b"].Subject
	accept(t, s, step("review", "b", other))
	deny(t, s, step("dispatch", "b", other))
	accept(t, s, step("reject", "b", other))
	accept(t, s, step("reopen", "a", sub))
	q.IDs = []string{"a", "b"}
	accept(t, s, q)
	if s.Items["a"].Verified != nil || s.Items["a"].Next != "review" {
		t.Fatal("regroup kept stale verification")
	}
}

func TestStableAttemptAndMinimumLatest(t *testing.T) {
	s := start(baseline())
	p := proposal("b")
	trial := p.Plan.Trials[0]
	trial.Outcome = "fail"
	second := trial
	second.Evidence = h("d")
	second.Option = "latest"
	b := Action{Kind: "block", IDs: []string{"b"}, Blocker: &Blocker{Owner: "maintainer", Obstacle: "resolver", Next: "retry another version", Retry: "new release", Attempts: []Trial{trial, second}}}
	deny(t, s, b)
	second.Commit = oid("3")
	second.Version = "1.3.0"
	b.Blocker.Attempts[1] = second
	accept(t, s, b)
	accept(t, s, Action{Kind: "resume", IDs: b.IDs, Reason: h("e")})
	deny(t, s, p)
	s = start(baseline())
	latest := p.Plan.Trials[0]
	latest.Option = "latest"
	second.Option = "alternative"
	p.Plan.Comparable = true
	p.Plan.Trials = append(p.Plan.Trials, second, latest)
	deny(t, s, p)
}

func TestContradictoryTrialCannotReenter(t *testing.T) {
	s := start(baseline())
	p := proposal("b")
	failed := p.Plan.Trials[0]
	failed.Outcome = "fail"
	failed.Option = "alternative"
	failed.Evidence = h("f")
	p.Plan.Trials = append(p.Plan.Trials, failed)
	deny(t, s, p)
	failed.Commit = oid("4")
	failed.Version = "2.1.1"
	p.Plan.Trials[1] = failed
	accept(t, s, p)
	accept(t, s, step("reject", "b", s.Items["b"].Subject))
	changed := proposal("b")
	changed.Plan.Trials[0] = failed
	changed.Plan.Trials[0].Outcome = "pass"
	changed.Plan.Trials[0].Evidence = h("4")
	deny(t, s, changed)
	p.Plan.Spec += " Include prior failure for comparison."
	accept(t, s, p)
}

func TestReopenInvalidatesDependentApproval(t *testing.T) {
	g := baseline()
	g.Requires = map[string][]string{"b": {"a"}}
	s := start(g)
	p := proposal("a")
	p.Plan.Paths = []string{"package-lock.json"}
	accept(t, s, p)
	sub := s.Items["a"].Subject
	for _, k := range []string{"review", "dispatch", "observe"} {
		accept(t, s, step(k, "a", sub))
	}
	accept(t, s, Action{Kind: "verify", IDs: []string{"a"}, Subject: sub, Proof: proof("a")})
	b := proposal("b")
	b.Plan.Consequential = true
	accept(t, s, b)
	subject := s.Items["b"].Subject
	accept(t, s, step("review", "b", subject))
	accept(t, s, step("approve", "b", subject))
	accept(t, s, step("reopen", "a", sub))
	if s.Items["b"].Next != "plan" || s.Items["b"].Subject != "" {
		t.Fatal("kept stale dependent review")
	}
	deny(t, s, step("dispatch", "b", subject))
}

func TestPrerequisitesAndGroupInvalidation(t *testing.T) {
	g := baseline()
	g.Paths["c"] = g.Paths["b"]
	g.Paths["d"] = g.Paths["b"]
	g.Requires = map[string][]string{"b": {"a"}, "d": {"c"}}
	s := start(g)
	deny(t, s, proposal("b"))
	s.Items["a"] = &Item{Next: "verified", Subject: "previous", Plan: proposal("a").Plan, Verified: proof("a")}
	accept(t, s, Action{Kind: "propose", IDs: []string{"b", "c"}, Plan: proposal("b").Plan})
	s.Items["d"] = &Item{Next: "plan", Group: []string{"d"}, Design: &Design{Route: "replace"}, Checks: &Contract{}, Rejected: []string{"older"}}
	accept(t, s, step("reopen", "a", "previous"))
	for _, id := range []string{"b", "c"} {
		if s.Items[id].Plan != nil || s.Items[id].Next != "plan" {
			t.Fatalf("stale group plan for %s", id)
		}
	}
	d := s.Items["d"]
	if d.Next != "review-design" || d.Checks != nil || len(d.Rejected) != 1 {
		t.Fatal("transitive review not invalidated", d)
	}
}

func TestRejectedPlanCanCiteFailedAlternativeInBlocker(t *testing.T) {
	s := start(baseline())
	p := proposal("b")
	failed := p.Plan.Trials[0]
	failed.Outcome = "fail"
	failed.Option = "latest"
	failed.Commit = oid("4")
	failed.Version = "2"
	p.Plan.Trials = append(p.Plan.Trials, failed)
	accept(t, s, p)
	accept(t, s, step("reject", "b", s.Items["b"].Subject))
	other := failed
	other.Commit = oid("5")
	other.Version = "3"
	other.Option = "alternative"
	b := Action{Kind: "block", IDs: p.IDs, Blocker: &Blocker{Owner: "maintainer", Obstacle: "no compatible route", Next: "repeat on release", Retry: "new version", Attempts: []Trial{failed, other}}}
	b.Blocker.Attempts[0].Evidence = h("4")
	deny(t, s, b)
	b.Blocker.Attempts[0] = failed
	accept(t, s, b)
	if len(s.Items["b"].Failures) != 2 {
		t.Fatal("duplicate failure")
	}
	accept(t, s, Action{Kind: "resume", IDs: p.IDs, Reason: h("e")})
	deny(t, s, b)
}

func TestSharedSubjectRetainsMemberChecks(t *testing.T) {
	g := baseline()
	g.Paths["a"] = g.Paths["b"]
	p := proposal("b")
	p.IDs = []string{"a", "b"}
	s := start(g)
	subject := digest([]any{p.IDs, (*Design)(nil), p.Plan})
	s.Items["b"].Rejected = []string{subject}
	deny(t, s, p)
	s.Items["b"].Rejected = nil
	accept(t, s, p)
	for _, id := range p.IDs {
		if s.Items[id].Subject != subject {
			t.Fatalf("wrong digest for %s", id)
		}
	}
}

func BenchmarkSharedProposal(b *testing.B) {
	g := baseline()
	p := proposal("b")
	p.IDs = nil
	g.Paths = map[string][]string{}
	for i := range 1000 {
		id := fmt.Sprintf("copy|npm:.|%064x|%064x", i, i+1)
		g.Paths[id] = p.Plan.Paths
		p.IDs = append(p.IDs, id)
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := start(g).apply(p); err != nil {
			b.Fatal(err)
		}
	}
}

func TestGroupRejectionRestoresReviewedDesign(t *testing.T) {
	g := baseline()
	g.Paths["a"] = g.Paths["b"]
	s := start(g)
	p := proposal("b")
	p.IDs = []string{"a", "b"}
	p.Plan.Route = "replace"
	d := &Design{Route: "replace", Proposal: "Preserve the lookup contract", Callers: []string{"api.js"}, APIs: []string{"lookup"}}
	accept(t, s, Action{Kind: "design", IDs: p.IDs, Design: d})
	p.Subject = digest([]any{p.IDs, d})
	accept(t, s, Action{Kind: "review-design", IDs: p.IDs, Subject: p.Subject, Reason: "reviewed"})
	accept(t, s, p)
	accept(t, s, Action{Kind: "reject", IDs: p.IDs, Subject: digest([]any{p.IDs, d, p.Plan}), Reason: "revise"})
	for _, id := range p.IDs {
		if s.Items[id].Subject != p.Subject || s.Items[id].Next != "plan" {
			t.Fatal("design lost for", id)
		}
	}
	p.Plan.Spec += " Revise both callers."
	accept(t, s, p)
}

// TestValidatePlan: without a reviewed design a plan may change only package.json and the npm
// and pnpm lockfiles. yarn.lock is left off the list on purpose (Audit 06 D-11): no Yarn command
// is verified, so a plan that changes it without a design is a source change.
func TestValidatePlan(t *testing.T) {
	for _, tc := range []struct {
		name, file, want string
	}{
		{"manifest", "package.json", ""},
		{"npm lockfile", "package-lock.json", ""},
		{"pnpm lockfile", "pnpm-lock.yaml", ""},
		{"nested npm lockfile", "deps/package-lock.json", ""},
		{"yarn lockfile", "yarn.lock", ""},
		{"nested yarn lockfile", "web/yarn.lock", ""},
		{"source", "api.js", "source changes require design"},
		// Yarn's settings are registry and release-age policy, and Plug'n'Play files and the
		// .yarn folder are generated code and package archives (Audit 22 D-12).
		{"yarn berry settings", ".yarnrc.yml", "source changes require design"},
		{"yarn 1 settings", ".yarnrc", "source changes require design"},
		{"plug'n'play loader", ".pnp.cjs", "source changes require design"},
		{"plug'n'play esm loader", ".pnp.loader.mjs", "source changes require design"},
		{"yarn cache archive", ".yarn/cache/zz-child-npm-1.0.1-0.zip", "source changes require design"},
		{"yarn install state", ".yarn/install-state.gz", "source changes require design"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := baseline()
			g.Paths["a"] = []string{tc.file}
			s := start(g)
			p := proposal("a").Plan
			p.Paths = []string{tc.file}
			err := s.validatePlan("a", p)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || err.Error() != tc.want) {
				t.Fatalf("validatePlan(%s) = %v, want %q", tc.file, err, tc.want)
			}
		})
	}
}
