package digest

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// guardCounts builds the first project as Build does and returns what half 1 of the
// contradiction guard did: the steps it dropped and the copies it joined to a plan action.
func guardCounts(t *testing.T, in Input) (dropped, joins int) {
	t.Helper()
	p := in.Findings.Projects[0]
	copies, candidates := companionFor(in, p)
	b := newProjectBuilder(in, 0, p, copies, candidates, true)
	if failure := b.build(); failure != "" {
		t.Fatal(failure)
	}
	return b.dropped, b.planJoins
}

// consolidatedFixture is the plan evaluator 6 writes for two changed controllers, zz-alpha and
// zz-beta, with zz-kilo pinning a shared child: the steps are judged on the consolidated graph,
// one location is covered by an appended child refresh, one by removal, one copy is held and
// two have a parent step that leaves zz-kilo's selector.
func consolidatedFixture(t *testing.T) *fixture {
	f := newFixture(t)
	f.confirm = &allConfirmed
	for _, name := range []string{"zz-alpha", "zz-beta", "zz-kilo"} {
		f.declare(name, "^1.0.0", "prod", "1.0.0")
	}
	all := []string{"zz-alpha", "zz-beta", "zz-kilo"}
	for _, name := range []string{"zz-chip", "zz-echo", "zz-fox", "zz-golf", "zz-hotel", "zz-india", "zz-juliet"} {
		f.node(loc("zz-alpha"), loc(name), name, "1.0.0", "1.0.0")
		f.affected(loc(name), name, "1.0.0", "prod", "high", all...)
	}
	f.affected(loc("zz-alpha"), "zz-alpha", "1.0.0", "prod", "high", "zz-alpha")
	f.node(loc("zz-beta"), loc("zz-dent"), "zz-dent", "1.0.0", ">=1.1.0")
	f.affected(loc("zz-dent"), "zz-dent", "1.0.0", "prod", "high", "zz-beta")
	f.rec("rec-a", "zz-alpha", "candidate-found", loc("zz-alpha"))
	f.rec("rec-b", "zz-beta", "candidate-found", loc("zz-dent"))
	f.action("direct-upgrade", "zz-alpha", loc("zz-alpha"), "1.0.0", "1.1.0", "minor", "rec-a")
	f.action("parent-upgrade", "zz-beta", loc("zz-beta"), "1.0.0", "1.0.5", "patch", "rec-b")
	f.action("child-refresh", "zz-dent", loc("zz-dent"), "1.0.0", "1.1.0", "minor", "rec-b")
	f.action("child-refresh", "zz-echo", loc("zz-echo"), "1.0.0", "1.1.0", "minor", "rec-a", "rec-b")
	f.action("child-refresh", "zz-juliet", loc("zz-juliet"), "1.0.0", "1.1.0", "minor", "rec-a")
	f.cover(loc("zz-alpha"), loc("zz-dent"), loc("zz-echo"), loc("zz-fox"), loc("zz-juliet"))
	f.plan.Reconciled = []facts.PlanReconciliation{
		{Location: loc("zz-echo"), Name: "zz-echo", Version: "1.0.0", Change: "covered", Reason: "requires_child_resolution", Recommendations: []string{"rec-a", "rec-b"}},
		{Location: loc("zz-fox"), Name: "zz-fox", Version: "1.0.0", Change: "covered", Reason: "route_removed", Recommendations: []string{"rec-a", "rec-b"}},
		// zz-juliet's only selector is zz-alpha's selected release, so it moves with zz-alpha's row.
		{Location: loc("zz-juliet"), Name: "zz-juliet", Version: "1.0.0", Change: "covered", Reason: "requires_child_resolution",
			Recommendations: []string{"rec-a"}, MovedBy: "rec-a"},
	}
	kilo := facts.Edge{From: loc("zz-kilo"), To: loc("zz-hotel"), Name: "zz-hotel", Range: "1.0.0", Kind: "prod"}
	partial := func(name string) facts.RecommendationStep {
		s := step("parent-upgrade", "zz-beta", loc("zz-beta"), "1.0.5", "1.1.0", "minor")
		s.RemainingSelectors = []facts.Edge{kilo}
		s.RemainingSelectors[0].To, s.RemainingSelectors[0].Name = loc(name), name
		return s
	}
	f.remain(loc("zz-chip"), "range_excludes", step("override", "zz-chip", loc("zz-chip"), "1.0.0", "1.2.0", "minor"))
	f.remain(loc("zz-golf"), "range_excludes")
	f.plan.Remaining[len(f.plan.Remaining)-1].Hold = "consolidated_graph_unknown"
	f.remain(loc("zz-hotel"), "range_excludes", partial("zz-hotel"), step("override", "zz-hotel", loc("zz-hotel"), "1.0.0", "1.1.0", "minor"))
	f.remain(loc("zz-india"), "range_excludes", partial("zz-india"))
	return f
}

// AC7: on a reconciled plan the contradiction guard's plan half finds nothing, the reconciled
// locations are cleared by the rows the rule names, a held copy is left with its hold and a
// partial parent step is never a clearing route.
func TestDigestConsolidatedPlan(t *testing.T) {
	f := consolidatedFixture(t)
	in := f.input()
	evaluator := 6
	in.Evaluator = &evaluator
	res := built(t, in)
	if dropped, joins := guardCounts(t, in); dropped != 0 || joins != 0 || res.Header.Projects[0].Dropped != 0 {
		t.Fatalf("the plan half of the guard dropped %d and joined %d", dropped, joins)
	}
	for _, r := range res.Records {
		if slices.Contains(r.Notes, NoteStepsDropped) {
			t.Fatalf("%s carries %s", r.ID, NoteStepsDropped)
		}
	}
	states := map[string]CopyState{}
	for _, c := range res.Copies {
		states[c.Name] = c
	}
	for name, want := range map[string]string{
		"zz-echo":   "set:.:refresh",
		"zz-juliet": "dep:package.json:zz-alpha",
		"zz-fox":    "dep:package.json:zz-alpha",
		"zz-chip":   "set:.:override",
		"zz-hotel":  "set:.:override",
	} {
		if got := states[name].ClearedBy; got != want {
			t.Errorf("%s cleared by %q, want %q", name, got, want)
		}
	}
	records := byID(res.Records)
	if _, member := records["pkg:.:refresh:zz-juliet"]; member {
		t.Error("zz-juliet is a refresh-set member although zz-alpha's row moves it")
	}
	if set := records["set:.:refresh"]; set.Action != nil && slices.ContainsFunc(set.Action.Commands, func(c string) bool { return strings.Contains(c, "zz-juliet") }) {
		t.Errorf("the refresh set has a command for zz-juliet: %v", set.Action.Commands)
	}
	if golf := states["zz-golf"]; golf.ClearedBy != "" || golf.Reason != "consolidated_graph_unknown" || golf.Route.Class != ClassNone {
		t.Errorf("held copy: %+v", golf)
	}
	if india := states["zz-india"]; india.ClearedBy != "" || india.Reason != "range_excludes" || india.Route.Package != "zz-beta" {
		t.Errorf("partial parent step cleared or lost its route: %+v", india)
	}
	if beta := byID(res.Records)["dep:package.json:zz-beta"]; beta.Clears != nil && beta.Clears.Copies > 1 {
		t.Errorf("zz-beta's row clears copies through a partial step: %+v", beta.Clears)
	}
	// The same steps without remaining selectors are taken as the parent route, a higher step for
	// zz-beta's own plan action, so the remaining selectors decide both copies' routes.
	f = consolidatedFixture(t)
	for i := range f.plan.Remaining {
		for j := range f.plan.Remaining[i].NextSteps {
			f.plan.Remaining[i].NextSteps[j].RemainingSelectors = nil
		}
	}
	res = built(t, f.input())
	for _, c := range res.Copies {
		if (c.Name == "zz-india" || c.Name == "zz-hotel") && c.Reason != ReasonHigherStep {
			t.Fatalf("without remaining selectors %s should take the parent route: %+v", c.Name, c)
		}
	}
}
