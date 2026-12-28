package remediationplan

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestCommonNeedsEveryEdit(t *testing.T) {
	base := Edit{File: "project.cfg", Value: "base", Before: "5.0.2", After: "5.0.9", Target: "5.0.9"}
	tools := func(to string) Edit {
		return Edit{File: "project.cfg", Value: "tools", Before: "1.3.0", After: to, Target: to}
	}
	last := step("last", leaves)

	// The two plans share the first edit and differ in the second: each option has its own step, whole.
	p := planned(t, withOptionA(project(step("base", writes(base, tools("1.4.0"))), last), step("base", writes(base, tools("1.3.9")))))
	wantPlaces(t, p, "base option_b", "last option_b", "base option_a")
	if p.Shape != ShapeFork || len(p.Steps[0].Edits) != 2 || len(p.Steps[2].Edits) != 2 {
		t.Errorf("shape %s, steps %+v", p.Shape, p.Steps)
	}

	// The same edits in another order are the same step.
	p = planned(t, withOptionA(project(step("base", writes(base, tools("1.4.0"))), last), step("base", writes(tools("1.4.0"), base))))
	wantPlaces(t, p, "base common", "last option_b")

	// One edit more is another step.
	p = planned(t, withOptionA(project(step("base", writes(base, tools("1.4.0"))), last), step("base", writes(base))))
	wantPlaces(t, p, "base option_b", "last option_b", "base option_a")

	// A step that both plans hold alike follows what it needs into the options, also through another step.
	a := []Step{step("base", writes(tools("1.3.9"))), step("child", needs("base")), step("grandchild", needs("child")), step("alone")}
	b := []Step{step("base", writes(tools("1.4.0"))), step("child", needs("base")), step("grandchild", needs("child")), step("alone")}
	p = planned(t, withOptionA(project(b...), a...))
	wantPlaces(t, p, "base option_b", "child option_b", "grandchild option_b", "alone common",
		"base option_a", "child option_a", "grandchild option_a")
	if !slices.Equal(p.Units[1].Steps, []string{"alone"}) {
		t.Errorf("common unit %v", p.Units[1])
	}

	// The record written by hand: a step adds a value that is not there, and a step has two edits and no command.
	common := rebuilt(t, "F1").Projects[0].Steps[:2]
	adds := Edit{File: "billing/versions.toml", Value: "pdf.version", Absent: true, After: "2.8.1", Target: "2.8.1"}
	if s := common[0]; s.ID != "pdf" || s.Place != PlaceCommon || !slices.Equal(s.Edits, []Edit{adds}) {
		t.Errorf("a value that is not there: %+v", s)
	}
	if s := common[1]; s.ID != "base" || s.Place != PlaceCommon || len(s.Edits) != 2 || s.Edits[0] == s.Edits[1] || len(s.Commands) != 0 {
		t.Errorf("two edits and no command: %+v", s)
	}
}

func TestOptionAIsReadOff(t *testing.T) {
	p := planned(t, project(
		step("inside"),
		step("leaves", leaves),
		step("unknown", func(s *Step) { s.Line = LineNotStated }, says("line", ReasonLineNotStated)),
		step("child", needs("leaves", "inside"), func(s *Step) { s.Kind, s.Line = KindRefresh, LineNoValue }),
		step("grandchild", needs("child")),
		step("refresh", needs("inside"), func(s *Step) { s.Kind, s.Line = KindRefresh, LineNoValue }),
	))
	wantPlaces(t, p, "inside common", "leaves option_b", "unknown option_b", "child option_b", "grandchild option_b", "refresh common")
	if p.OptionA != OptionADerived {
		t.Errorf("option A is %s", p.OptionA)
	}

	// Versions that state no line give nothing to read Option A from.
	in := project(step("a"), step("b", leaves), step("c", func(s *Step) { s.Line = LineNotStated }))
	in.VersionsStateLines = false
	p = planned(t, in)
	wantPlaces(t, p, "a common", "b common", "c common")
	if p.OptionA != OptionANotStated || p.Shape != ShapeOneStack {
		t.Errorf("option A is %s, shape %s", p.OptionA, p.Shape)
	}

	// A planner that gives Option A has evaluated it, whether versions state lines or not.
	in = withOptionA(in, step("a"))
	p = planned(t, in)
	wantPlaces(t, p, "a common", "b option_b", "c option_b")
	if p.OptionA != OptionAEvaluated {
		t.Errorf("option A is %s", p.OptionA)
	}
}

func TestShapeIgnoresForcedVersions(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   ProjectInput
		want string
	}{
		{"a forced version alone leaves its line", project(step("a"), step("f", leaves, forced)), ShapeOneStack},
		{"only forced versions", project(step("f", leaves, forced), step("g", forced)), ShapeOneStack},
		{"a forced version below no migration", project(step("f", forced), step("b", leaves)), ShapeMigrationAlone},
		{"a forced version in Option B", project(step("a"), step("b", leaves), step("f", leaves, forced)), ShapeMigrationOnTop},
		{"a forced version only in Option A", withOptionA(project(step("a"), step("b", leaves)), step("a"), step("f", forced)), ShapeMigrationOnTop},
		{"the same with nothing common", withOptionA(project(step("b", leaves)), step("f", forced)), ShapeMigrationAlone},
		{"an ordinary step only in Option A", withOptionA(project(step("b", leaves)), step("a")), ShapeFork},
	} {
		if p := planned(t, tc.in); p.Shape != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, p.Shape, tc.want)
		}
	}
}

// savedSamples has the plans that Dependency Audit's adapter makes from saved bundles. Its test
// holds them equal to what it makes today.
var savedSamples = filepath.Join("..", "..", "audit", "internal", "plansteps", "testdata")

// savedPlans reads a saved sample: a line for each project, and after it one for each of its steps
// and units.
func savedPlans(t *testing.T, path string) []Project {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var projects []Project
	for line := range bytes.Lines(data) {
		var kind struct {
			Shape string `json:"shape"`
			Edits []any  `json:"edits"`
		}
		if err := json.Unmarshal(line, &kind); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		switch {
		case kind.Shape != "":
			var p Project
			if err := json.Unmarshal(line, &p); err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			projects = append(projects, p)
		case kind.Edits != nil:
			var s Step
			if err := json.Unmarshal(line, &s); err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			last := &projects[len(projects)-1]
			last.Steps = append(last.Steps, s)
		}
	}
	return projects
}

func TestShapeAgreesWithPlaces(t *testing.T) {
	// Every record that a test makes is held against the table, see build and
	// rebuilt. These are the cases at its edges.
	for _, name := range handRecords {
		rebuilt(t, name)
	}
	samples, err := filepath.Glob(filepath.Join(savedSamples, "*", "plan.jsonl"))
	if err != nil || len(samples) < 7 {
		t.Fatalf("saved samples %v, %v", samples, err)
	}
	for _, path := range samples {
		for _, p := range savedPlans(t, path) {
			checkShapeTable(t, p)
		}
	}

	// Only a forced version leaves its line: it stands on the common trunk and keeps its warning.
	p := planned(t, project(step("a"), step("f", leaves, forced)))
	wantPlaces(t, p, "a common", "f common")
	wantTree(t, p, "tests", "common on tests: a", "forced:common:f on common: f [forced_version]")
	if p.Shape != ShapeOneStack || p.Steps[1].Line != LineLeaves {
		t.Errorf("shape %s, line %s", p.Shape, p.Steps[1].Line)
	}

	// An Option A that holds all of Option B is no second option, whatever it has more.
	all := []Step{step("a"), step("b", leaves)}
	refused(t, withOptionA(project(all...), append(all, step("more"))...), CheckInput, "Option A")
	refused(t, withOptionA(project(all...), all...), CheckInput, "Option A")
	refused(t, withOptionA(project(step("a"), step("x", forced)), step("a"), step("x")), CheckInput, "Option A")

	// An Option A with a forced version of its own.
	p = planned(t, withOptionA(project(step("a"), step("b", leaves)), step("a"), step("f", forced)))
	wantPlaces(t, p, "a common", "b option_b", "f option_a")
	wantTree(t, p, "tests", "common on tests: a", "forced:option_a:f on common: f [forced_version]", "option_b on common: b [migration]")
	if p.Shape != ShapeMigrationOnTop {
		t.Errorf("shape %s", p.Shape)
	}
}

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
		"runtime:motor on removals [runtime]",
		"common on removals: a",
		"runtime:engine on common [runtime]",
		"common-on-runtime on runtime:engine: c [runtime]",
		"forced:common:f on common: f [forced_version]",
		"option_a on common: x",
		"option_a-on-runtime on runtime:engine: xw [runtime]",
		"forced:option_a:xf on option_a: xf [forced_version]",
		"option_b on common: b [migration]",
		"option_b-on-runtime on runtime:engine: bw [runtime migration]",
		"forced:option_b:bf on option_b: bf [forced_version migration]")

	// A removal stands with the removals only when all that it needs does.
	p = planned(t, project(step("old", removes, needs("new")), step("new"), step("older", removes), step("oldest", removes, needs("older"))))
	wantTree(t, p, "tests", "removals on tests: older oldest", "common on removals: new old")
	p = planned(t, withEngine(project(step("old", removes, waits), step("own", leaves))))
	wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "common-on-runtime on runtime:engine: old [runtime]", "option_b on tests: own [migration]")
	p = planned(t, withOptionA(project(step("own", removes)), step("a")))
	wantTree(t, p, "tests", "option_a on tests: a", "option_b on tests: own [migration]")
}

func TestRuntimeStandsBelowWhatNeedsIt(t *testing.T) {
	// The hand record: the raise stands on Option B, and only the step that needs it stands on it.
	wantTree(t, rebuilt(t, "F1").Projects[0], "tests", "common on tests: pdf base", "option_a on common: platform",
		"option_b on common: mail [migration]", "runtime:engine on option_b [runtime migration]",
		"option_b-on-runtime on runtime:engine: platform [runtime migration]")

	// A step that needs a waiting one waits too, whatever its own runtime is.
	p := planned(t, withEngine(project(step("a"), step("w", waits), step("child", needs("w")), step("b", leaves))))
	wantTree(t, p, "tests", "common on tests: a", "runtime:engine on common [runtime]",
		"common-on-runtime on runtime:engine: w child [runtime]", "option_b on common: b [migration]")

	// Two parts wait, so the raise stands on the common trunk. r1 takes a along, and r2 goes with a.
	p = planned(t, withEngine(project(step("c", waits), step("a", leaves), step("r1", needs("a"), waits), step("r2", needs("a")), step("free", leaves))))
	wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "common-on-runtime on runtime:engine: c [runtime]",
		"option_b on tests: free [migration]", "option_b-on-runtime on runtime:engine: a r1 r2 [runtime migration]")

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

	// Without that forced version the option stands directly on the raise.
	p = planned(t, withEngine(project(step("c", waits), step("a", leaves, waits))))
	wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "common-on-runtime on runtime:engine: c [runtime]",
		"option_b-on-runtime on runtime:engine: a [runtime migration]")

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
	wantTree(t, p, "tests", "removals on tests: gone", "runtime:engine on removals [runtime]", "common on removals: a", "option_b on common: b [migration]")

	refusedRuntimes := withEngine(project(step("a", waits), step("b", func(s *Step) { waits(s); s.Runtime.Runtime = "motor" })))
	motor := engine()
	motor.ID, motor.Name = "motor", "motor"
	refusedRuntimes.Runtimes = append(refusedRuntimes.Runtimes, motor)
	refused(t, refusedRuntimes, CheckRuntime, "motor")
}

func TestForcedVersionsStandApart(t *testing.T) {
	notRead := func(s *Step) { s.Forced = ForcedNotKnown; says("forced", ReasonRangeNotRead)(s) }
	p := planned(t, project(step("a"), step("f", forced), step("n", notRead), step("b", leaves), step("g", forced, leaves)))
	wantTree(t, p, "tests", "common on tests: a", "forced:common:f on common: f [forced_version]", "forced:common:n on common: n [forced_version]",
		"option_b on common: b [migration]", "forced:option_b:g on option_b: g [forced_version migration]")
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

	// Option A crosses no line and needs no word.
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
}

func TestTwoPlansWriteOneValue(t *testing.T) {
	for name, want := range map[string]struct{ parent, file, value string }{
		"F1": {"common", "billing/versions.toml", "platform.version"},
		"F2": {"tests", "catalog.list", "suite"},
	} {
		p := rebuilt(t, name).Projects[0]
		var ids, parents []string
		for _, s := range p.Steps {
			if s.Place != PlaceCommon && slices.ContainsFunc(s.Edits, func(e Edit) bool { return e.Value == want.value }) {
				ids = append(ids, s.ID+" "+s.Place)
			}
		}
		for _, u := range p.Units {
			if u.ID == PlaceOptionA || u.ID == PlaceOptionB {
				parents = append(parents, u.Parent)
			}
		}
		id := p.Steps[len(p.Steps)-1].ID
		if !slices.Equal(ids, []string{id + " option_b", id + " option_a"}) || !slices.Equal(parents, []string{want.parent, want.parent}) ||
			p.Shape != ShapeFork || !slices.Equal(p.WrittenByBoth, []Value{{want.file, want.value}}) {
			t.Errorf("%s: steps %v on %v, shape %s, written by both %v", name, ids, parents, p.Shape, p.WrittenByBoth)
		}
	}

	edit := func(file, value, after, target string) Edit {
		return Edit{File: file, Value: value, Before: "1.0.0", After: after, Target: target}
	}
	open := says("edits.after", ReasonPackageManagerDecides)
	for _, tc := range []struct {
		name string
		a, b Edit
		want []Value
	}{
		{"another text", edit("f", "x", "~1.1", "1.1.0"), edit("f", "x", "~2.0", "2.0.0"), []Value{{"f", "x"}}},
		{"another text, one release", edit("f", "x", "~2.0", "2.0.0"), edit("f", "x", "2.0.0", "2.0.0"), []Value{{"f", "x"}}},
		{"open texts, two releases", edit("f", "x", "", "1.1.0"), edit("f", "x", "", "2.0.0"), []Value{{"f", "x"}}},
		{"one open text, two releases", edit("f", "x", "1.1.0", "1.1.0"), edit("f", "x", "", "2.0.0"), []Value{{"f", "x"}}},
		{"one open text, one release", edit("f", "x", "~2.0", "2.0.0"), edit("f", "x", "", "2.0.0"), []Value{}},
		{"another file", edit("g", "x", "1.1.0", "1.1.0"), edit("f", "x", "2.0.0", "2.0.0"), []Value{}},
	} {
		p := planned(t, withOptionA(project(step("x", writes(tc.b), leaves, open)), step("x", writes(tc.a), open)))
		if !slices.Equal(p.WrittenByBoth, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, p.WrittenByBoth, tc.want)
		}
	}

	// Sorted by file and then value, each once, and never a value of a common step.
	both := func(after string) []Step {
		return []Step{
			step("s", writes(edit("same", "z", "1", "1"))),
			step("x", writes(edit("g", "b", after, after), edit("g", "a", after, after), edit("f", "z", after, after))),
			step("y", writes(edit("f", "z", after+"-y", after+"-y"))),
		}
	}
	p := planned(t, withOptionA(project(both("2")...), both("1")...))
	if want := []Value{{"f", "z"}, {"g", "a"}, {"g", "b"}}; !slices.Equal(p.WrittenByBoth, want) {
		t.Errorf("%v, want %v", p.WrittenByBoth, want)
	}
}

func TestRuntimeNeedIsReadOrOpen(t *testing.T) {
	p := rebuilt(t, "F1").Projects[0]
	platform, mail := p.Steps[2], p.Steps[3]
	if platform.Runtime != (StepRuntime{RuntimeNeeded, "engine", "17"}) {
		t.Errorf("a need that was read: %+v", platform.Runtime)
	}
	if mail.Runtime != (StepRuntime{State: RuntimeNotVerified}) || mail.Open[1].About != "runtime" || mail.Open[1].Reason != ReasonRuntimeRequirementUnknown {
		t.Errorf("a need that is not verified: %+v, %v", mail.Runtime, mail.Open)
	}
	if u := p.Units[3]; !slices.Equal(u.Steps, []string{"mail"}) || slices.Contains(u.NeedsWord, WordRuntime) {
		t.Errorf("a step that nobody knows to wait stands on a raise: %+v", u)
	}
	notVerified := func(s *Step) { s.Runtime = StepRuntime{State: RuntimeNotVerified} }
	refused(t, withEngine(project(step("a", notVerified))), CheckInput, "runtime")
	unread := func(s *Step) { waits(s); s.Runtime.Requires = "" }
	refused(t, withEngine(project(step("a", unread))), CheckInput, "runtime.requires")
	planned(t, withEngine(project(step("a", unread, says("runtime.requires", ReasonValueNotRead)))))
}

func TestUnbalancedPlanIsRefused(t *testing.T) {
	in := project(step("a"), step("b", leaves))
	in.Plan.Cleared = credit(3)
	refused(t, in, CheckBalance, "2 and the plan with 3")
	in = withOptionA(project(step("a", leaves)), step("b"))
	in.OptionA.Cleared = credit(0)
	refused(t, in, CheckBalance, "1 and the plan with 0")

	// A count that is no sum of credits, or a credit that is open, cannot be compared.
	in = project(step("a"), step("b", leaves))
	in.Plan.Cleared = judged(3)
	planned(t, in)
	in = project(step("a"), step("b", func(s *Step) { s.Clears = openCount("x") }))
	in.Plan.Cleared = credit(3)
	planned(t, in)

	// Every step stands in one unit, once.
	p := planned(t, project(step("a"), step("b"), step("c", leaves)))
	if bad := checkUnits(p.Steps, p.Units); bad != nil {
		t.Fatalf("%+v", *bad)
	}
	for name, change := range map[string]func([]Unit) []Unit{
		"a step in no unit":      func(u []Unit) []Unit { u[1].Steps = u[1].Steps[:1]; return u },
		"a step in two units":    func(u []Unit) []Unit { u[0].Steps = []string{"a"}; return u },
		"a step twice in one":    func(u []Unit) []Unit { u[1].Steps = []string{"a", "b", "a"}; return u },
		"a step of another plan": func(u []Unit) []Unit { u[1].Steps = []string{"a", "b", "z"}; return u },
		"a unit less":            func(u []Unit) []Unit { return u[:2] },
	} {
		bad := checkUnits(p.Steps, change(slices.Clone(p.Units)))
		if bad == nil || bad.About != CheckBalance {
			t.Errorf("%s: %+v", name, bad)
		}
	}
}

// counts gives every count of a project.
func counts(p Project) []Count {
	out := []Count{p.Affected}
	for _, e := range p.Ends {
		out = append(out, e.Cleared)
	}
	for _, part := range p.Parts {
		out = append(out, part.Clears, part.ForcedClears)
	}
	for _, s := range p.Steps {
		out = append(out, s.Clears)
	}
	return out
}

func TestEveryCountNamesItsUnit(t *testing.T) {
	r := rebuilt(t, "M1")
	for i, of := range []string{OfPackages, OfAffectedCopies} {
		all := counts(r.Projects[i])
		if len(all) < 6 {
			t.Errorf("%s has %d counts", r.Projects[i].Dir, len(all))
		}
		for _, c := range all {
			if c.Of != of {
				t.Errorf("%s counts %s, want %s", r.Projects[i].Dir, c.Of, of)
			}
		}
	}
	packages := Count{Value: ptr(1), Of: OfPackages, Basis: BasisEvaluated}
	in := project(step("a"), step("b", func(s *Step) { s.Clears = packages }))
	refused(t, in, CheckInput, "step b")
	in = project(step("a"))
	in.Plan.Cleared = packages
	refused(t, in, CheckInput, "cleared")
	in = withOptionA(project(step("a", leaves)), step("b"))
	in.OptionA.Cleared = packages
	refused(t, in, CheckInput, "cleared")
}

func TestPartsSayHowTheyWereCounted(t *testing.T) {
	worth := func(n int) func(*Step) { return func(s *Step) { s.Clears = credit(n) } }
	unknown := func(s *Step) { s.Clears = openCount("the action of " + s.ID) }
	check := func(name string, in ProjectInput, want ...Part) {
		t.Helper()
		if got := planned(t, in).Parts; !reflect.DeepEqual(got, want) {
			g, _ := json.Marshal(got)
			w, _ := json.Marshal(want)
			t.Errorf("%s\n got %s\nwant %s", name, g, w)
		}
	}
	check("ordinary steps and forced versions apart",
		project(step("a", worth(2)), step("b", worth(3)), step("f", forced, worth(4)), step("c", leaves, worth(5)), step("g", leaves, forced, worth(6))),
		Part{PlaceCommon, credit(5), credit(4)}, Part{PlaceOptionB, credit(5), credit(6)})

	notKnown := func(about, look string) Count {
		return Count{Of: OfAffectedCopies, Basis: BasisNotKnown, Open: &Open{about, ReasonCountNotWorkedOut, look}}
	}
	in := project(step("a", worth(2)), step("b", unknown), step("f", forced, unknown), step("c", leaves, worth(5)))
	in.Plan.Cleared = judged(9)
	check("one open credit opens its part", in,
		Part{PlaceCommon, notKnown("clears", "the action of b"), notKnown("forced_clears", "the action of f")},
		Part{PlaceOptionB, credit(5), credit(0)})

	in = project(step("a", unknown), step("b", unknown))
	in.Plan.Cleared = judged(9)
	check("one place has the plan's own count", in, Part{PlaceCommon, judged(9), credit(0)})
	in = project(step("a", leaves, worth(2)))
	in.Plan.Cleared = judged(7)
	check("also when it is Option B", in, Part{PlaceOptionB, judged(7), credit(0)})
	in = project(step("a", worth(2)), step("f", forced, worth(1)))
	in.Plan.Cleared = judged(7)
	check("not with a forced version", in, Part{PlaceCommon, credit(2), credit(1)})
}

func TestEndsSayWhereTheyStand(t *testing.T) {
	check := func(name string, in ProjectInput, want ...End) {
		t.Helper()
		if got := planned(t, in).Ends; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %+v, want %+v", name, got, want)
		}
	}
	check("one stack, with its forced version", project(step("a"), step("f", forced)), End{PlaceCommon, credit(2)})
	check("a derived first place to stop has none", project(step("a"), step("b", leaves)), End{PlaceOptionB, credit(2)})
	check("only a forced version leaves its line", project(step("a"), step("f", forced, leaves)), End{PlaceCommon, credit(2)})
	in := withOptionA(project(step("a"), step("b", leaves)), step("a"), step("f", forced))
	in.Plan.Cleared, in.OptionA.Cleared = judged(8), judged(5)
	check("a given Option A", in, End{PlaceOptionA, judged(5)}, End{PlaceOptionB, judged(8)})
	if ends := rebuilt(t, "N").Projects[0].Ends; len(ends) != 0 {
		t.Errorf("without a plan: %v", ends)
	}
}
