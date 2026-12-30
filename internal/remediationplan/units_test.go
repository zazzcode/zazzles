package remediationplan

import (
	"math/rand"
	"slices"
	"strings"
	"testing"
)

func TestUnitsStandInOrder(t *testing.T) {
	gone := step("gone", removes)
	p := planned(t, withOptionA(project(step("b", leaves), step("a"), gone), gone, step("a"), step("c")))
	wantTree(t, p, "tests", "removals on tests: gone", "common on removals: a", "option_a on common: c", "option_b on common: b [migration]")
	if u := p.Units[0]; u.Kind != UnitTests || u.Place != PlaceCommon || u.Parent != "" {
		t.Errorf("the first unit is %+v", u)
	}

	// An empty unit is left out, and the next stands on what is below.
	p = planned(t, project(step("b", leaves), gone))
	wantTree(t, p, "tests", "removals on tests: gone", "option_b on removals: b [migration]")
	p = planned(t, project(step("b", leaves)))
	wantTree(t, p, "tests", "option_b on tests: b [migration]")

	// Every kind of unit, in reading order.
	beside := engine()
	beside.ID, beside.Name = "motor", "motor"
	in := withEngine(withOptionA(
		project(gone, step("a"), step("c", waits), step("f", forced), step("b", leaves), step("bw", leaves, waits), step("bf", leaves, forced)),
		gone, step("a"), step("c", waits), step("f", forced), step("x"), step("xw", waits), step("xf", forced)))
	in.Runtimes = append(in.Runtimes, beside)
	wantTree(t, planned(t, in),
		"tests",
		"removals on tests: gone",
		"common on removals: a",
		"runtime:motor on common [runtime]",
		"runtime:engine on common [runtime]",
		"common-on-runtime on runtime:engine: c [runtime]",
		"forced:common:f on common: f [forced_version]",
		"option_a on common: x",
		"option_a-on-runtime on runtime:engine: xw [runtime]",
		"forced:option_a:xf on option_a: xf [forced_version]",
		"option_b on common: b [migration]",
		"option_b-on-runtime on runtime:engine: bw [runtime migration]",
		"forced:option_b:bf on common: bf [forced_version]")

	// A removal stands with the removals only when all that it needs does.
	p = planned(t, project(step("old", removes, needs("new")), step("new"), step("older", removes), step("oldest", removes, needs("older"))))
	wantTree(t, p, "tests", "removals on tests: older oldest", "common on removals: new old")
	p = planned(t, withEngine(project(step("old", removes, waits), step("own", leaves))))
	wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "common-on-runtime on runtime:engine: old [runtime]", "option_b on tests: own [migration]")
	p = planned(t, project(step("a"), step("gone", removes, forced)))
	wantTree(t, p, "tests", "common on tests: a", "forced:common:gone on common: gone [forced_version]")
	p = planned(t, withOptionA(project(step("own", removes)), step("a")))
	wantTree(t, p, "tests", "option_a on tests: a", "option_b on tests: own [migration]")
}

func TestRuntimeStandsBelowWhatNeedsIt(t *testing.T) {
	// The hand record: the raise is the first change of Option B, and only the step that needs it stands on it.
	wantTree(t, rebuilt(t, "F1").Projects[0], "tests", "common on tests: pdf base", "option_a on common: platform",
		"runtime:engine on common [runtime]", "option_b on common: mail [migration]",
		"option_b-on-runtime on runtime:engine: platform [runtime migration]")

	// A step that needs a waiting one waits too, whatever its own runtime is.
	p := planned(t, withEngine(project(step("a"), step("w", waits), step("child", needs("w")), step("b", leaves))))
	wantTree(t, p, "tests", "common on tests: a", "runtime:engine on common [runtime]",
		"common-on-runtime on runtime:engine: w child [runtime]", "option_b on common: b [migration]")

	// Two parts wait, so the raise stands on the common trunk. r1 takes a along, and r2 goes with a.
	p = planned(t, withEngine(project(step("c", waits), step("a", leaves), step("r1", needs("a"), waits), step("r2", needs("a")), step("free", leaves))))
	wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "common-on-runtime on runtime:engine: c [runtime]",
		"option_b on tests: free [migration]", "option_b-on-runtime on runtime:engine: a r1 r2 [runtime migration]")

	// Two steps of one part wait. Nothing links them, so each has its own unit.
	p = planned(t, withEngine(project(step("a"), step("b", leaves), step("w1", leaves, waits), step("w2", leaves, waits))))
	wantTree(t, p, "tests", "common on tests: a", "runtime:engine on common [runtime]", "option_b on common: b [migration]",
		"major:option_b:w1 on runtime:engine: w1 [runtime migration]", "major:option_b:w2 on runtime:engine: w2 [runtime migration]")

	// p differs in the two options and needs the waiting c: each option's unit stands on c's.
	x := func(to string) func(*Step) {
		return writes(Edit{File: "wanted.txt", Value: "p", Before: "1.0.0", After: to, Target: to})
	}
	p = planned(t, withEngine(withOptionA(
		project(step("c", waits), step("p", needs("c"), leaves, x("2.0.0"))),
		step("c", waits), step("p", needs("c"), x("1.0.9")))))
	wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "common-on-runtime on runtime:engine: c [runtime]",
		"option_a-on-runtime on common-on-runtime: p [runtime]", "option_b-on-runtime on common-on-runtime: p [runtime migration]")

	// f needs two waiting units. They stand on each other, so that f can stand on both.
	p = planned(t, withEngine(project(step("c", waits), step("a", leaves, waits), step("f", forced, leaves, needs("c", "a")))))
	wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "common-on-runtime on runtime:engine: c [runtime]",
		"option_b-on-runtime on common-on-runtime: a [runtime migration]",
		"forced:option_b:f on option_b-on-runtime: f [runtime forced_version migration]")

	// f waits only through what it needs. It stands above the raise, and not on the trunk of its option.
	p = planned(t, withEngine(project(step("c", waits), step("b", leaves), step("f", forced, leaves, needs("c")))))
	wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "common-on-runtime on runtime:engine: c [runtime]",
		"option_b on tests: b [migration]", "forced:option_b:f on common-on-runtime: f [runtime forced_version]")

	// Without that forced version the option stands directly on the raise.
	p = planned(t, withEngine(project(step("c", waits), step("a", leaves, waits))))
	wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "common-on-runtime on runtime:engine: c [runtime]",
		"option_b-on-runtime on runtime:engine: a [runtime migration]")

	// How a plan spells its needs decides nothing: f needs c through g, whether that is written or not.
	c, i, g := step("c", waits), step("i", leaves, waits), step("g", forced, leaves, needs("c"))
	for _, spelled := range [][]string{{"g", "i"}, {"g", "i", "c"}} {
		p = planned(t, withEngine(project(c, i, g, step("f", forced, leaves, needs(spelled...)))))
		wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "common-on-runtime on runtime:engine: c [runtime]",
			"option_b-on-runtime on common-on-runtime: i [runtime migration]",
			"forced:option_b:g on option_b-on-runtime: g [runtime forced_version migration]",
			"forced:option_b:f on forced:option_b:g: f [runtime forced_version migration]")
	}

	// Two forced versions stand on g. One needs i and the other c, so that g has both below it.
	p = planned(t, withEngine(project(c, i, step("g", forced, leaves), step("f1", forced, needs("g", "i")), step("f2", forced, needs("g", "c")))))
	wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "common-on-runtime on runtime:engine: c [runtime]",
		"option_b-on-runtime on common-on-runtime: i [runtime migration]",
		"forced:option_b:g on option_b-on-runtime: g [runtime forced_version migration]",
		"forced:option_b:f1 on forced:option_b:g: f1 [runtime forced_version migration]",
		"forced:option_b:f2 on forced:option_b:g: f2 [runtime forced_version migration]")

	// A forced version of each option needs the common u. That does not put one option on the other.
	i2 := step("i", waits, writes(Edit{File: "wanted.txt", Value: "i", Before: "1.0.0", After: "1.0.9", Target: "1.0.9"}))
	f := step("f", forced, needs("u", "i"))
	p = planned(t, withEngine(withOptionA(project(step("u"), i, f), step("u"), i2, f)))
	wantTree(t, p, "tests", "common on tests: u", "runtime:engine on common [runtime]",
		"option_a-on-runtime on runtime:engine: i [runtime]", "forced:option_a:f on option_a-on-runtime: f [runtime forced_version]",
		"option_b-on-runtime on runtime:engine: i [runtime migration]",
		"forced:option_b:f on option_b-on-runtime: f [runtime forced_version migration]")

	// Only the steps of an option go with a waiting one. The common u stays below the raise.
	p = planned(t, withEngine(project(step("u"), step("w", waits, needs("u")))))
	wantTree(t, p, "tests", "common on tests: u", "runtime:engine on common [runtime]", "common-on-runtime on runtime:engine: w [runtime]")

	// A forced version waits as well. All ordinary steps of Option B wait here, and g does not.
	p = planned(t, withEngine(project(step("a"), step("b", leaves, waits), step("f", forced, leaves, waits), step("g", forced, leaves))))
	wantTree(t, p, "tests", "common on tests: a", "runtime:engine on common [runtime]",
		"option_b-on-runtime on runtime:engine: b [runtime migration]",
		"forced:option_b:f on runtime:engine: f [runtime forced_version]", "forced:option_b:g on common: g [forced_version]")
}

func TestUnneededRuntimeStandsBeside(t *testing.T) {
	r := rebuilt(t, "M2").Projects[0]
	wantTree(t, r, "tests", "runtime:engine on tests [runtime]", "option_b on tests: store [migration]")
	if rt := r.Runtimes[0]; rt.Change != ChangeBuild || rt.Line != rt.TargetLine || rt.LineStatus != StatusSupported ||
		rt.PublisherStatus != StatusEOL || rt.Publisher == rt.TargetPublisher {
		t.Errorf("the runtime keeps its line and changes its publisher: %+v", rt)
	}

	// A need that is not verified puts no runtime below a step.
	notVerified := func(s *Step) {
		s.Runtime = StepRuntime{State: RuntimeNotVerified}
		s.Open = []Open{{"runtime", ReasonRuntimeNotStated, "row of engine"}}
	}
	p := planned(t, withEngine(project(step("gone", removes), step("a", notVerified), step("b", leaves, notVerified))))
	wantTree(t, p, "tests", "removals on tests: gone", "common on removals: a", "runtime:engine on common [runtime]", "option_b on common: b [migration]")

	refusedRuntimes := withEngine(project(step("a", waits), step("b", func(s *Step) { waits(s); s.Runtime.Runtime = "motor" })))
	motor := engine()
	motor.ID, motor.Name = "motor", "motor"
	refusedRuntimes.Runtimes = append(refusedRuntimes.Runtimes, motor)
	refused(t, refusedRuntimes, CheckRuntime, "motor")
}

func TestForcedVersionsStandApart(t *testing.T) {
	p := planned(t, project(step("a"), step("f", forced), step("n", notRead), step("b", leaves), step("g", forced, leaves)))
	wantTree(t, p, "tests", "common on tests: a", "forced:common:f on common: f [forced_version]", "forced:common:n on common: n [forced_version]",
		"option_b on common: b [migration]", "forced:option_b:g on common: g [forced_version]")
	if !slices.Equal([]int{*p.Parts[0].Clears.Value, *p.Parts[0].ForcedClears.Value}, []int{1, 2}) {
		t.Errorf("counted apart: %+v", p.Parts[0])
	}

	// One that is not known does not count for the shape. It makes no migration, and an ordinary one does.
	p = planned(t, project(step("a"), step("n", notRead, leaves)))
	wantTree(t, p, "tests", "common on tests: a", "forced:common:n on common: n [forced_version]")
	if p.Shape != ShapeOneStack {
		t.Errorf("shape %s", p.Shape)
	}
	if p = planned(t, project(step("a"), step("n", leaves))); p.Shape != ShapeMigrationOnTop {
		t.Errorf("shape %s", p.Shape)
	}

	// Only a forced version that needs it stands on another one, also when the planner names it first.
	p = planned(t, project(step("a"), step("g", forced, needs("f")), step("f", forced), step("h", forced)))
	wantTree(t, p, "tests", "common on tests: a", "forced:common:f on common: f [forced_version]",
		"forced:common:g on forced:common:f: g [forced_version]", "forced:common:h on common: h [forced_version]")
	refused(t, project(step("f", forced), step("g", forced), step("h", forced, needs("f", "g"))), CheckUnits, "step h")

	// The look names the step that needs both units, and not g, which could stand without it.
	refused(t, withEngine(project(step("c", forced, waits), step("a", leaves, waits), step("g", forced, leaves, needs("c")), step("f", forced, needs("g", "a")))),
		CheckUnits, "step f of row of f (wanted.txt) needs units")

	// A forced version that waits by itself needs one that does not wait. That one stands on the raise with it.
	p = planned(t, withEngine(project(step("a"), step("g", forced), step("f", forced, waits, needs("g")))))
	wantTree(t, p, "tests", "common on tests: a", "runtime:engine on common [runtime]",
		"forced:common:g on runtime:engine: g [runtime forced_version]", "forced:common:f on forced:common:g: f [runtime forced_version]")
	// A forced version of an option needs a common one, and stands beside the option's steps.
	p = planned(t, project(step("a"), step("b", leaves), step("g", forced), step("f", forced, leaves, needs("g"))))
	wantTree(t, p, "tests", "common on tests: a", "forced:common:g on common: g [forced_version]",
		"option_b on common: b [migration]", "forced:option_b:f on forced:common:g: f [forced_version]")

	// It is the same where the raise is the first change of Option B, and where it stands in the common part.
	b, g, f := step("b", leaves), step("g", forced, leaves), step("f", forced, leaves, waits, needs("g"))
	p = planned(t, withEngine(project(b, g, f)))
	wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "option_b on tests: b [migration]",
		"forced:option_b:g on runtime:engine: g [runtime forced_version]", "forced:option_b:f on forced:option_b:g: f [runtime forced_version]")
	p = planned(t, withEngine(project(b, g, f, step("c", waits))))
	wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "common-on-runtime on runtime:engine: c [runtime]", "option_b on tests: b [migration]",
		"forced:option_b:g on runtime:engine: g [runtime forced_version]", "forced:option_b:f on forced:option_b:g: f [runtime forced_version]")

	// Each forced version has a unit of its own, so two that need each other cannot both stand on the other.
	refused(t, project(step("a"), step("f", forced, needs("g")), step("g", forced, needs("f"))), CheckNeeds, "step f of row of f (wanted.txt): step g")
	refused(t, project(step("a"), step("f", forced, needs("g")), step("g", notRead, needs("f"))), CheckNeeds, "step f of row of f (wanted.txt): step g")
}

func TestMarksAreInherited(t *testing.T) {
	// f stands on Option B's raise and on what waits for it, so it has all three marks.
	p := planned(t, withEngine(project(step("a"), step("b", leaves, waits), step("f", forced, needs("b")))))
	wantTree(t, p, "tests", "common on tests: a", "runtime:engine on common [runtime]",
		"option_b-on-runtime on runtime:engine: b [runtime migration]",
		"forced:option_b:f on option_b-on-runtime: f [runtime forced_version migration]")

	// A forced version of Option B that stands on no unit of Option B has no mark for a migration.
	p = planned(t, withEngine(project(step("a"), step("b", leaves, waits), step("f", forced, leaves))))
	wantTree(t, p, "tests", "common on tests: a", "runtime:engine on common [runtime]",
		"option_b-on-runtime on runtime:engine: b [runtime migration]", "forced:option_b:f on common: f [forced_version]")

	// Option A crosses no line and has no mark.
	p = planned(t, withOptionA(project(step("b", leaves)), step("a"), step("f", forced)))
	wantTree(t, p, "tests", "option_a on tests: a", "forced:option_a:f on option_a: f [forced_version]", "option_b on tests: b [migration]")
}

func TestStepFollowsWhatItNeeds(t *testing.T) {
	order := func(steps ...Step) []string { return planned(t, project(steps...)).Units[1].Steps }
	for _, tc := range []struct {
		name  string
		steps []Step
		want  []string
	}{
		{"the planner's order", []Step{step("c"), step("a"), step("b")}, []string{"c", "a", "b"}},
		{"only the step that needs another moves", []Step{step("r", needs("u")), step("x"), step("u"), step("y")}, []string{"x", "u", "r", "y"}},
		{"through another step", []Step{step("a", needs("b")), step("b", needs("c")), step("c")}, []string{"c", "b", "a"}},
		{"steps that need each other", []Step{step("b", needs("a")), step("a", needs("b")), step("c")}, []string{"b", "a", "c"}},
		{"and one of them needs a third", []Step{step("a", needs("b")), step("b", needs("a", "c")), step("c")}, []string{"c", "a", "b"}},
	} {
		if got := order(tc.steps...); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
	// The record keeps the order in which the planner gave the steps.
	web := rebuilt(t, "M1").Projects[1]
	if web.Steps[1].ID != "row-2/parser" || web.Steps[3].ID != "row-3" || !slices.Equal(web.Units[4].Steps, []string{"row-3", "row-2/parser"}) {
		t.Errorf("steps %v, unit %v", places(web), web.Units[4])
	}

	// A common step follows what either of the two plans needs for it.
	p := planned(t, withOptionA(project(step("r"), step("u"), step("b", leaves)), step("u"), step("r", needs("u"))))
	wantTree(t, p, "tests", "common on tests: u r", "option_b on common: b [migration]")
	// A need that both plans write stands there once.
	p = planned(t, withOptionA(project(step("r", needs("u")), step("u"), step("b", leaves)), step("u"), step("r", needs("u"))))
	if got := p.Steps[0].Needs; !slices.Equal(got, []string{"u"}) {
		t.Errorf("needs of both plans: %v", got)
	}
}

func TestNeedsAreBelow(t *testing.T) {
	p := planned(t, withEngine(project(step("c", waits), step("a", leaves), step("r1", needs("a"), waits), step("r2", needs("a")))))
	wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "common-on-runtime on runtime:engine: c [runtime]",
		"option_b-on-runtime on runtime:engine: a r1 r2 [runtime migration]")
	if bad := checkUnits(p.Steps, p.Units); bad != nil {
		t.Fatalf("%+v", *bad)
	}
	apart := slices.Clone(p.Units)
	apart[3].Steps = []string{"a", "r1"}
	apart = append(apart, Unit{ID: "option_b", Kind: UnitSteps, Place: PlaceOptionB, Parent: "tests", Steps: []string{"r2"}})
	if bad := checkUnits(p.Steps, apart); bad == nil || bad.About != CheckNeeds || !strings.Contains(bad.Look, "step r2") {
		t.Errorf("r2 beside what it needs: %+v", bad)
	}
	before := slices.Clone(p.Units)
	before[3].Steps = []string{"r1", "a", "r2"}
	if bad := checkUnits(p.Steps, before); bad == nil || bad.About != CheckNeeds || !strings.Contains(bad.Look, "step r1") {
		t.Errorf("r1 before what it needs: %+v", bad)
	}

	// Steps that need each other stand in one unit, in any order.
	p = planned(t, project(step("a", needs("b")), step("b", needs("a"))))
	split := []Unit{p.Units[0], {ID: "x", Place: PlaceCommon, Parent: "tests", Steps: []string{"a"}}, {ID: "y", Place: PlaceCommon, Parent: "x", Steps: []string{"b"}}}
	if bad := checkUnits(p.Steps, split); bad == nil || bad.About != CheckNeeds {
		t.Errorf("steps that need each other in two units: %+v", bad)
	}

	// An ordinary step cannot stand on a forced version, not even one of the common trunk.
	refused(t, project(step("f", forced), step("a", needs("f"))), CheckNeeds, "step f")
	refused(t, project(step("a"), step("f", forced), step("b", leaves, needs("f"))), CheckNeeds, "step b")
	refused(t, withEngine(project(step("f", forced, waits), step("b", leaves, needs("f")))), CheckNeeds, "step b")
	// The look names the step whose own need is not met, and not one that needs it.
	for _, spelled := range [][]string{{"x"}, {"x", "f"}} {
		refused(t, project(step("a", needs(spelled...)), step("x", needs("f")), step("f", forced)), CheckNeeds, "step x of row of x (wanted.txt): step f")
	}
}

// Units follow from what the steps need and not from how a planner writes it: a need that already
// follows from the others changes no byte of a plan or of a refusal.
func TestNeedThatFollowsChangesNothing(t *testing.T) {
	r := rand.New(rand.NewSource(2028))
	// spelled writes every need that follows, in another order.
	spelled := func(steps []Step) ([]Step, bool) {
		out, more := slices.Clone(steps), false
		g := newGraph(steps)
		for i := range out {
			out[i].Needs = nil
			for j := len(steps) - 1; j >= 0; j-- {
				if i != j && g.all[i][j] {
					out[i].Needs = append(out[i].Needs, steps[j].ID)
				}
			}
			more = more || len(out[i].Needs) > len(steps[i].Needs)
		}
		return out, more
	}
	// result is the project without the needs as they were written.
	result := func(in ProjectInput) (Project, string) {
		p := build(t, in).Projects[0]
		for i := range p.Steps {
			p.Steps[i].Needs = nil
		}
		return p, encoded(t, Record{Projects: []Project{p}})
	}
	placed, refusals := 0, 0
	for range 6000 {
		in := randomProject(r)
		other, more := in, false
		other.Plan.Steps, more = spelled(in.Plan.Steps)
		if in.OptionA != nil {
			a := *in.OptionA
			a.Steps, _ = spelled(a.Steps)
			other.OptionA = &a
		}
		p, want := result(in)
		_, got := result(other)
		if t.Failed() {
			return
		}
		if got != want {
			t.Fatalf("project %+v\nwant %s\ngot  %s", in, want, got)
		}
		if p.NoPlan != nil {
			if more && p.NoPlan.About != CheckInput {
				refusals++
			}
			continue
		}
		if more {
			placed++
		}
		// A step that waits has the raise below it.
		unit := map[string]Unit{}
		for _, u := range p.Units {
			unit[u.ID] = u
		}
		for _, s := range p.Steps {
			at := p.Units[slices.IndexFunc(p.Units, func(u Unit) bool { return u.Place == s.Place && slices.Contains(u.Steps, s.ID) })]
			for at.Kind != UnitRuntime && at.Parent != "" {
				at = unit[at.Parent]
			}
			if s.Runtime.State == RuntimeNeeded && at.Kind != UnitRuntime {
				t.Fatalf("step %s waits and stands on no raise: %v", s.ID, tree(p))
			}
		}
	}
	if placed < 500 || refusals < 500 {
		t.Errorf("another spelling of %d placed and %d refused plans", placed, refusals)
	}
}
