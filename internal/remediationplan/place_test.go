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
	p = planned(t, withOptionA(project(step("base", writes(base)), last), step("base", writes(base, tools("1.4.0")))))
	wantPlaces(t, p, "base option_b", "last option_b", "base option_a")

	// child needs base in one of the two plans only. It is common in neither case.
	own := func(to string) Step { return step("base", writes(tools(to))) }
	p = planned(t, withOptionA(project(step("child"), own("1.4.0")), step("child", needs("base")), own("1.3.9")))
	wantPlaces(t, p, "child option_b", "base option_b", "child option_a", "base option_a")
	p = planned(t, withOptionA(project(step("child", needs("base")), own("1.4.0")), step("child"), own("1.3.9")))
	wantPlaces(t, p, "child option_b", "base option_b", "child option_a", "base option_a")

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

// A common step has one set of facts. A planner whose plans differ about one has not decided it.
func TestCommonStepHasTheSameFactsInBothPlans(t *testing.T) {
	motor := engine()
	motor.ID, motor.Name = "motor", "motor"
	both := func(a, b func(*Step)) ProjectInput {
		in := withEngine(withOptionA(project(step("p", b), step("own", leaves)), step("p", a)))
		in.Runtimes = append(in.Runtimes, motor)
		return in
	}
	same := func(*Step) {}
	onMotor := func(s *Step) { waits(s); s.Runtime.Runtime = "motor" }
	// Both plans remove an entry that forces a version. In one of them the step also is a forced version.
	drops := func(s *Step) { removes(s); s.Edits[0].Forces = true }
	dropsForced := func(s *Step) { drops(s); forced(s) }
	open := func(s *Step) {
		s.Edits[0].After, s.Edits[0].Target = "", ""
		says("edits.after", ReasonPackageManagerDecides)(s)
		says("edits.target", ReasonPackageManagerDecides)(s)
	}
	refreshes := func(s *Step) { s.Kind = KindRefresh }
	for _, tc := range []struct {
		name string
		a, b func(*Step)
		look string
	}{
		{"refreshed in Option A only", refreshes, same, `kind is "refresh" in Option A and "change" in Option B`},
		{"forced in Option A only", dropsForced, drops, `forced is "yes" in Option A and "no" in Option B`},
		{"forced in Option B only", drops, dropsForced, `forced is "no" in Option A and "yes" in Option B`},
		{"not known in Option A", notRead, forced, `forced is "not_known" in Option A and "yes" in Option B`},
		{"waits in Option A only", waits, same, `runtime is "needed engine" in Option A and "met" in Option B`},
		{"waits in Option B only", same, waits, `runtime is "met" in Option A and "needed engine" in Option B`},
		{"waits for another runtime", onMotor, waits, `runtime is "needed motor" in Option A and "needed engine" in Option B`},
	} {
		t.Log(tc.name)
		refused(t, both(tc.a, tc.b), CheckInput, "step p of row of p (wanted.txt): both plans write the same, and "+tc.look)
	}
	// Every common step is asked, also one that comes after a step of Option B.
	refused(t, withOptionA(project(step("own", leaves), step("p")), step("p", refreshes)), CheckInput, "step p of row of p (wanted.txt): both plans write the same")
	for _, change := range []func(*Step){same, forced, waits, notRead, removes, open, refreshes} {
		wantPlaces(t, planned(t, both(change, change)), "p common", "own option_b")
	}

	// To remove a value and to write one that is not known are two things, so each option has its own step.
	// So are the declaration of a package and an entry that forces a version of it, whether they are written or removed.
	for _, in := range []ProjectInput{both(removes, open), both(open, removes), both(forced, same), both(same, forced), both(drops, removes), both(removes, drops)} {
		wantPlaces(t, planned(t, in), "p option_b", "own option_b", "p option_a")
	}

	// A step with one set of edits that stands in each option keeps the facts of each.
	q := func(to string) Step {
		return step("q", writes(Edit{File: "wanted.txt", Value: "q", Before: "1.0.0", After: to, Target: to}))
	}
	p := planned(t, withOptionA(project(step("p", needs("q")), q("2.0.0")), step("p", needs("q"), forced), q("1.0.9")))
	wantPlaces(t, p, "p option_b", "q option_b", "p option_a", "q option_a")
	if p.Steps[0].Forced != ForcedNo || p.Steps[2].Forced != ForcedYes {
		t.Errorf("forced %s and %s", p.Steps[0].Forced, p.Steps[2].Forced)
	}
}

// Every field of a step is either compared between the two plans or read by no rule that gives a
// common step its place, its unit or its order. A new field has to be named here.
func TestEveryFactOfACommonStepIsComparedOrPlacesNothing(t *testing.T) {
	const compared, common, free = "compared", "makes the step common, or is taken from both plans", "free"
	fields := map[string]struct {
		how    string
		change func(*Step)
	}{
		"ID": {how: common}, "Edits": {how: common}, "Needs": {how: common}, "OrderUnknown": {how: common}, "Place": {how: common},
		"Kind":             {compared, func(s *Step) { s.Kind = KindRefresh }},
		"Forced":           {compared, func(s *Step) { s.Forced = ForcedNotKnown; says("forced", ReasonRangeNotRead)(s) }},
		"Runtime.State":    {compared, func(s *Step) { s.Runtime.State = RuntimeMet }},
		"Runtime.Runtime":  {compared, func(s *Step) { s.Runtime.Runtime = "motor" }},
		"Runtime.Requires": {free, func(s *Step) { s.Runtime.Requires = "18" }},
		"Source":           {free, func(s *Step) { s.Source = "another row" }},
		"Name":             {free, func(s *Step) { s.Name = "another name" }},
		"Line":             {free, leaves},
		"Commands":         {free, func(s *Step) { s.Commands = []string{"get p"} }},
		"Moves":            {free, func(s *Step) { s.Moves = append(s.Moves, Move{Name: "side", From: "1", To: "2", Line: LineLeaves}) }},
		"InstalledAfter":   {free, func(s *Step) { s.InstalledAfter.Digest = "another digest" }},
		"Clears":           {free, func(s *Step) { s.Clears = credit(5) }},
		"Open":             {free, says("moves", ReasonPackageManagerDecides)},
	}
	var names []string
	for typ, at := range map[reflect.Type]string{reflect.TypeFor[Step](): "", reflect.TypeFor[StepRuntime](): "Runtime."} {
		for i := range typ.NumField() {
			if name := at + typ.Field(i).Name; name != "Runtime" {
				names = append(names, name)
			}
		}
	}
	motor := engine()
	motor.ID, motor.Name = "motor", "motor"
	// p waits and is forced, so that each part of its runtime has a value and forced has two that fit its edits.
	both := func(a, b func(*Step)) ProjectInput {
		in := withEngine(withOptionA(project(step("c"), step("p", waits, forced, b), step("own", leaves)), step("c"), step("p", waits, forced, a)))
		in.Runtimes = append(in.Runtimes, motor)
		return in
	}
	same := func(*Step) {}
	want := planned(t, both(same, same))
	for _, name := range names {
		field, known := fields[name]
		switch {
		case !known:
			t.Errorf("the field %s of a step is not named here", name)
		case field.how == compared:
			for _, in := range []ProjectInput{both(field.change, same), both(same, field.change)} {
				if p := build(t, in).Projects[0]; p.NoPlan == nil || p.NoPlan.About != CheckInput || !strings.Contains(p.NoPlan.Look, "both plans write the same") {
					t.Errorf("%s differs between the plans: %+v, units %v", name, p.NoPlan, tree(p))
				}
			}
		case field.how == free:
			for _, in := range []ProjectInput{both(field.change, same), both(same, field.change), both(field.change, field.change)} {
				p := planned(t, in)
				wantPlaces(t, p, places(want)...)
				wantTree(t, p, tree(want)...)
			}
		}
	}
	if len(names) != len(fields) {
		t.Errorf("%d fields, and %d are named here", len(names), len(fields))
	}

	// Of an edit every field is compared, so that it makes the step common or not.
	for i := range reflect.TypeFor[Edit]().NumField() {
		e := want.Steps[0].Edits[0]
		field := reflect.ValueOf(&e).Elem().Field(i)
		switch field.Kind() {
		case reflect.Bool:
			field.SetBool(!field.Bool())
		case reflect.String:
			field.SetString(field.String() + "-other")
		default:
			t.Fatalf("no other value is made for a field of an edit of kind %s", field.Kind())
		}
		if name := reflect.TypeFor[Edit]().Field(i).Name; sameEdits([]Edit{e}, want.Steps[0].Edits) || sameEdits(want.Steps[0].Edits, []Edit{e}) {
			t.Errorf("two edits that differ in %s are taken for the same", name)
		}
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

func edit(file, value, after, target string) Edit {
	return Edit{File: file, Value: value, Before: "1.0.0", After: after, Target: target}
}

func forces(file, value, after, target string) Edit {
	e := edit(file, value, after, target)
	e.Forces = true
	return e
}

// of makes a step write one edit.
// A step that writes an entry which forces is a forced version, so Option B has an ordinary step beside it.
func of(e Edit) func(*Step) {
	return func(s *Step) {
		if s.Edits = []Edit{e}; e.Forces {
			s.Forced = ForcedYes
		}
	}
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
			p.Shape != ShapeFork || !slices.Equal(p.WrittenByBoth, []Value{{want.file, want.value, false}}) {
			t.Errorf("%s: steps %v on %v, shape %s, written by both %v", name, ids, parents, p.Shape, p.WrittenByBoth)
		}
	}

	open := says("edits.after", ReasonPackageManagerDecides)
	for _, tc := range []struct {
		name string
		a, b Edit
		want []Value
	}{
		{"another text", edit("f", "x", "~1.1", "1.1.0"), edit("f", "x", "~2.0", "2.0.0"), []Value{{"f", "x", false}}},
		{"another text, one release", edit("f", "x", "~2.0", "2.0.0"), edit("f", "x", "2.0.0", "2.0.0"), []Value{{"f", "x", false}}},
		{"open texts, two releases", edit("f", "x", "", "1.1.0"), edit("f", "x", "", "2.0.0"), []Value{{"f", "x", false}}},
		{"one open text, two releases", edit("f", "x", "1.1.0", "1.1.0"), edit("f", "x", "", "2.0.0"), []Value{{"f", "x", false}}},
		{"one open text, one release", edit("f", "x", "~2.0", "2.0.0"), edit("f", "x", "", "2.0.0"), []Value{}},
		{"an open text and an open release", edit("f", "x", "~2.0", ""), edit("f", "x", "", "2.0.0"), []Value{}},
		{"two texts, no release", edit("f", "x", "~1.1", ""), edit("f", "x", "~2.0", ""), []Value{{"f", "x", false}}},
		{"one text, two releases", edit("f", "x", "~2.0", "2.0.0"), edit("f", "x", "~2.0", "2.0.1"), []Value{}},
		{"nothing known on one side", edit("f", "x", "~2.0", "2.0.0"), edit("f", "x", "", ""), []Value{}},
		{"the declaration and an entry that forces", edit("f", "x", "1.1.0", "1.1.0"), forces("f", "x", "2.0.0", "2.0.0"), []Value{}},
		{"two releases of an entry that forces", forces("f", "x", "", "1.1.0"), forces("f", "x", "", "2.0.0"), []Value{{"f", "x", true}}},
		{"an open text of today", Edit{File: "f", Value: "x", After: "~1.1", Target: "1.1.0"}, edit("f", "x", "~2.0", "2.0.0"), []Value{{"f", "x", false}}},
		{"another file", edit("g", "x", "1.1.0", "1.1.0"), edit("f", "x", "2.0.0", "2.0.0"), []Value{}},
	} {
		release := func(s *Step) {
			says("edits.target", ReasonPackageManagerDecides)(s)
			says("edits.before", ReasonValueNotRead)(s)
		}
		for _, two := range [][2]Edit{{tc.a, tc.b}, {tc.b, tc.a}} {
			p := planned(t, withOptionA(project(step("x", of(two[1]), leaves, open, release), step("own", leaves)), step("x", of(two[0]), open, release)))
			if want := tc.want; !slices.Equal(p.WrittenByBoth, want) {
				t.Errorf("%s: %v, want %v", tc.name, p.WrittenByBoth, want)
			}
		}
	}
}

func TestRemovedValueIsNotWrittenByBoth(t *testing.T) {
	open := says("edits.after", ReasonPackageManagerDecides)
	// A step that removes a value writes nothing. So the value is not listed, whatever is known of what the other
	// option writes, in both directions, and when the two steps have one ID or two.
	for _, writesIt := range []Edit{edit("f", "x", "2.0", "2.0"), edit("f", "x", "", "2.0"), edit("f", "x", "2.0", ""), edit("f", "x", "", "")} {
		removesIt := Edit{File: "f", Value: "x", Before: "1.0.0", Removes: true}
		for _, id := range []string{"x", "y"} {
			gone, own := step("x", removes, writes(removesIt)), step("own", leaves)
			change := step(id, writes(writesIt), open, says("edits.target", ReasonPackageManagerDecides))
			for _, in := range []ProjectInput{withOptionA(project(change, own), gone), withOptionA(project(gone, own), change)} {
				if p := planned(t, in); p.Shape != ShapeFork || len(p.WrittenByBoth) != 0 {
					t.Errorf("removed beside %+v of step %s: shape %s, %v", writesIt, id, p.Shape, p.WrittenByBoth)
				}
			}
		}
	}
}

func TestWrittenByBothListsEachValueOnce(t *testing.T) {
	// Each pair of a step of A and a step of B counts, not only the first or the last write of an option.
	write := func(id, after string) Step { return step(id, writes(edit("f", "x", after, after)), leaves) }
	for _, two := range [][]Step{{write("p", "1"), write("q", "2")}, {write("p", "2"), write("q", "1")}} {
		for _, in := range []ProjectInput{withOptionA(project(write("own", "2")), two...), withOptionA(project(two...), write("own", "2"))} {
			if p := planned(t, in); !slices.Equal(p.WrittenByBoth, []Value{{"f", "x", false}}) {
				t.Errorf("one of two writes differs: %v", p.WrittenByBoth)
			}
		}
	}

	// Both options write the declaration of x differently, and force it differently too. The list has both values,
	// the declaration first, and each once although two steps write the declaration.
	kinds := func(first, last, release string) []Step {
		declares := writes(edit("f", "x", release, release))
		return []Step{step(first, declares, leaves), step("forced", of(forces("f", "x", release, release)), leaves), step(last, declares, leaves)}
	}
	p := planned(t, withOptionA(project(kinds("declared", "again", "2")...), kinds("declared", "again", "1")...))
	if want := []Value{{"f", "x", false}, {"f", "x", true}}; !slices.Equal(p.WrittenByBoth, want) {
		t.Errorf("two kinds of value under one name: %v, want %v", p.WrittenByBoth, want)
	}

	// An ordinary step raises an entry that forces x, to a release that the libraries accept. It is one where only
	// this plan is given, and where Option B forces the same entry to another release.
	raised := step("x", writes(forces("f", "x", "1.9.0", "1.9.0")))
	wantPlaces(t, planned(t, project(raised)), "x common")
	p = planned(t, withOptionA(project(step("own", leaves), step("x", of(forces("f", "x", "2.0.0", "2.0.0")))), raised))
	if want := []Value{{"f", "x", true}}; p.Steps[2].Forced != ForcedNo || !slices.Equal(p.WrittenByBoth, want) {
		t.Errorf("one entry, forced in one option: %+v, %v, want %v", p.Steps[2], p.WrittenByBoth, want)
	}

	// A lockfile has x in two versions, and both options move both alike. Only what differs is listed, also when it is
	// one of the two, and whether the refresh is one step or two.
	open := says("edits.after", ReasonPackageManagerDecides)
	from := func(before, release string) Edit {
		return Edit{File: "lock", Value: "x", Before: before, Target: release}
	}
	refresh := func(second string, split bool) []Step {
		if split {
			return []Step{step("x@6", needs("up"), open, writes(from("6.1", "6.2"))), step("x@8", needs("up"), open, writes(from("8.1", second)))}
		}
		return []Step{step("x", needs("up"), open, writes(from("6.1", "6.2"), from("8.1", second)))}
	}
	for _, split := range []bool{false, true} {
		for second, want := range map[string][]Value{"8.2": {{"f", "up", false}}, "8.3": {{"f", "up", false}, {"lock", "x", false}}} {
			up := func(release string) Step { return step("up", leaves, writes(edit("f", "up", release, release))) }
			p := planned(t, withOptionA(project(append([]Step{up("2")}, refresh("8.2", split)...)...), append([]Step{up("1")}, refresh(second, split)...)...))
			if len(p.Steps) < 4 || !slices.Equal(p.WrittenByBoth, want) {
				t.Errorf("two installed versions, split %v, second to %s: %v, want %v", split, second, p.WrittenByBoth, want)
			}
		}
	}

	// A value whose file nobody read cannot be told to be the same one.
	noFile := says("edits.file", ReasonValueNotRead)
	p = planned(t, withOptionA(project(step("x", writes(edit("", "x", "2.0.0", "2.0.0")), leaves, noFile)),
		step("x", writes(edit("", "x", "1.1.0", "1.1.0")), noFile)))
	if p.Shape != ShapeFork || len(p.WrittenByBoth) != 0 {
		t.Errorf("without a file: shape %s, %v", p.Shape, p.WrittenByBoth)
	}

	// Sorted by file and then value, each once, and never a value of a common step.
	both := func(after string) []Step {
		return []Step{
			step("s", writes(edit("same", "z", "1", "1"))),
			step("x", writes(edit("g", "b", after, after), edit("g", "a", after, after), edit("f", "z", after, after))),
			step("y", writes(edit("f", "z", after+"-y", after+"-y"))),
		}
	}
	p = planned(t, withOptionA(project(both("2")...), both("1")...))
	if want := []Value{{"f", "z", false}, {"g", "a", false}, {"g", "b", false}}; !slices.Equal(p.WrittenByBoth, want) {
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
	if u := p.Units[4]; !slices.Equal(u.Steps, []string{"mail"}) || slices.Contains(u.Marks, MarkRuntime) {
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
	check("a place with a forced version only", withOptionA(project(step("a"), step("b", leaves)), step("a"), step("f", forced, worth(3))),
		Part{PlaceCommon, credit(1), credit(0)}, Part{PlaceOptionA, credit(0), credit(3)}, Part{PlaceOptionB, credit(1), credit(0)})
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
