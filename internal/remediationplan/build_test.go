package remediationplan

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const lookAfter = "the difference after the step"

func ptr[T any](v T) *T { return &v }

func credit(n int) Count { return Count{Value: &n, Of: OfAffectedCopies, Basis: BasisCredited} }

func judged(n int) Count { return Count{Value: &n, Of: OfAffectedCopies, Basis: BasisEvaluated} }

func openCount(look string) Count {
	return Count{Of: OfAffectedCopies, Basis: BasisNotKnown,
		Open: &Open{About: "clears", Reason: ReasonCountNotWorkedOut, Look: look}}
}

// step is an ordinary step inside its line that writes the value with its own
// name and is credited with one copy.
func step(id string, change ...func(*Step)) Step {
	s := Step{
		ID: id, Source: "row of " + id, Kind: KindChange, Name: id, Forced: ForcedNo, Line: LineInside,
		Edits:          []Edit{{File: "wanted.txt", Value: id, Before: "1.0.0", After: "1.0.1", Target: "1.0.1"}},
		Moves:          []Move{{Name: id, From: "1.0.0", To: "1.0.1", Line: LineInside}},
		InstalledAfter: InstalledAfter{Form: InstalledPackageDigest, Digest: "d-" + id},
		Runtime:        StepRuntime{State: RuntimeMet},
		Clears:         credit(1),
	}
	for _, c := range change {
		c(&s)
	}
	return s
}

func needs(ids ...string) func(*Step) { return func(s *Step) { s.Needs = ids } }

func leaves(s *Step) { s.Line = LineLeaves }

func forced(s *Step) { s.Forced = ForcedYes }

func removes(s *Step) {
	s.Kind, s.Line = KindRemove, LineNoValue
	s.Edits = []Edit{{File: "wanted.txt", Value: s.ID, Before: "1.0.0"}}
}

func waits(s *Step) { s.Runtime = StepRuntime{State: RuntimeNeeded, Runtime: "engine", Requires: "17"} }

func writes(edits ...Edit) func(*Step) { return func(s *Step) { s.Edits = edits } }

func says(about, reason string) func(*Step) {
	return func(s *Step) { s.Open = append(s.Open, Open{About: about, Reason: reason, Look: "row of " + s.ID}) }
}

func plan(steps ...Step) PlanInput {
	sum := 0
	for _, s := range steps {
		if s.Clears.Value != nil {
			sum += *s.Clears.Value
		}
	}
	return PlanInput{Steps: steps, Cleared: credit(sum)}
}

func engine() Runtime {
	return Runtime{ID: "engine", Name: "engine", Change: ChangeRaise, Line: "11", LineStatus: StatusEOL, TargetLine: "17",
		PublisherStatus: StatusUnknown, Source: "row of engine",
		Open: []Open{{About: "publisher", Reason: ReasonPublisherNotRead, Look: "the images of the project"}}}
}

// project has one plan whose versions state lines, so Option A is read off it.
func project(steps ...Step) ProjectInput {
	return ProjectInput{Dir: ".", Ecosystem: "made-up", Source: SourceRows, VersionsStateLines: true,
		Affected: judged(20), Plan: plan(steps...)}
}

func withEngine(in ProjectInput) ProjectInput {
	in.Runtimes = append(in.Runtimes, engine())
	return in
}

func withOptionA(in ProjectInput, steps ...Step) ProjectInput {
	in.Source, in.OptionA = SourcePlanner, ptr(plan(steps...))
	return in
}

// build gives the record of the projects and holds the table of shapes and
// places for it, so the table is held for every record that a test makes.
func build(t *testing.T, projects ...ProjectInput) Record {
	t.Helper()
	r, err := Build(Input{Projects: projects})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range r.Projects {
		checkShapeTable(t, p)
	}
	return r
}

func planned(t *testing.T, in ProjectInput) Project {
	t.Helper()
	p := build(t, in).Projects[0]
	if p.NoPlan != nil {
		t.Fatalf("no plan: %+v", *p.NoPlan)
	}
	return p
}

// refused builds a project that a rule refuses, and checks that nothing of its
// plan is left.
func refused(t *testing.T, in ProjectInput, check, look string) {
	t.Helper()
	p := build(t, in).Projects[0]
	if p.NoPlan == nil {
		t.Fatalf("not refused, units %v", tree(p))
	}
	if p.NoPlan.About != check || p.NoPlan.Reason != NoPlanNotPlaced || !strings.Contains(p.NoPlan.Look, look) {
		t.Errorf("refused with %+v, want about %q and a look that names %q", *p.NoPlan, check, look)
	}
	if len(p.Steps)+len(p.Parts)+len(p.Units)+len(p.Ends)+len(p.WrittenByBoth) != 0 || p.Shape != ShapeNone || p.OptionA != "" {
		t.Errorf("a refused project still has a plan: %+v", p)
	}
}

// tree gives a line for each unit: its ID, what it stands on, its steps, its marks.
func tree(p Project) []string {
	var lines []string
	for _, u := range p.Units {
		line := u.ID
		if u.Parent != "" {
			line += " on " + u.Parent
		}
		if len(u.Steps) > 0 {
			line += ": " + strings.Join(u.Steps, " ")
		}
		if len(u.NeedsWord) > 0 {
			line += " [" + strings.Join(u.NeedsWord, " ") + "]"
		}
		lines = append(lines, line)
	}
	return lines
}

func wantTree(t *testing.T, p Project, want ...string) {
	t.Helper()
	if got := tree(p); !slices.Equal(got, want) {
		t.Errorf("units\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

// places gives "id place" for each step, in the order of the record.
func places(p Project) []string {
	var out []string
	for _, s := range p.Steps {
		out = append(out, s.ID+" "+s.Place)
	}
	return out
}

func wantPlaces(t *testing.T, p Project, want ...string) {
	t.Helper()
	if got := places(p); !slices.Equal(got, want) {
		t.Errorf("places %v, want %v", got, want)
	}
}

// checkShapeTable holds the table that says in which places the ordinary steps
// and the forced versions of each shape stand.
func checkShapeTable(t *testing.T, p Project) {
	t.Helper()
	ordinary, forced := map[string]bool{}, map[string]bool{}
	for _, s := range p.Steps {
		if s.Forced == ForcedNo {
			ordinary[s.Place] = true
		} else {
			forced[s.Place] = true
		}
	}
	common, a, b := ordinary[PlaceCommon], ordinary[PlaceOptionA], ordinary[PlaceOptionB]
	holds := false
	switch p.Shape {
	case ShapeOneStack:
		holds = !a && !b && !forced[PlaceOptionA] && !forced[PlaceOptionB] && len(p.Steps) > 0
	case ShapeMigrationOnTop:
		holds = common && !a && b
	case ShapeMigrationAlone:
		holds = !common && !a && b
	case ShapeFork:
		holds = a && b
	case ShapeNone:
		holds = len(p.Steps) == 0 && p.NoPlan != nil
	}
	if forced[PlaceOptionA] && p.OptionA != OptionAEvaluated {
		holds = false
	}
	if !holds {
		t.Errorf("shape %s (%s) with ordinary steps in %v and forced versions in %v", p.Shape, p.OptionA, ordinary, forced)
	}
}

var handRecords = []string{"F1", "F2", "M1", "M2", "N"}

func encoded(t *testing.T, r Record) string {
	t.Helper()
	data, err := Encode(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// handRecord reads a record that a person wrote. It is refused when it has a
// field that the types do not have, or leaves out one that is always written.
func handRecord(t *testing.T, name string) Record {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "records", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var r Record
	if err := decoder.Decode(&r); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		t.Fatalf("%s has more than one document", name)
	}
	var file bytes.Buffer
	if err := json.Compact(&file, data); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSuffix(encoded(t, r), "\n"); got != file.String() {
		t.Fatalf("%s does not have the saved form\nfile    %s\nencoded %s", name, file.String(), got)
	}
	return r
}

// takenApart gives the input that a record was made from: its facts and steps,
// without places, units, shape, parts, ends and written_by_both.
func takenApart(r Record) Input {
	in := Input{Identity: r.Identity}
	for _, p := range r.Projects {
		project := ProjectInput{Dir: p.Dir, Ecosystem: p.Ecosystem, Source: p.Source, VersionsStateLines: p.VersionsStateLines,
			NoPlan: p.NoPlan, Affected: p.Affected, Runtimes: p.Runtimes, Open: p.Open}
		var a []Step
		for _, s := range p.Steps {
			place := s.Place
			s.Place = ""
			if place != PlaceOptionA {
				project.Plan.Steps = append(project.Plan.Steps, s)
			}
			if place != PlaceOptionB {
				a = append(a, s)
			}
		}
		if len(p.Ends) > 0 {
			project.Plan.Cleared = p.Ends[len(p.Ends)-1].Cleared
		}
		if p.OptionA == OptionAEvaluated {
			project.OptionA = &PlanInput{Steps: a, Cleared: p.Ends[0].Cleared}
		}
		in.Projects = append(in.Projects, project)
	}
	return in
}

func rebuilt(t *testing.T, name string) Record {
	t.Helper()
	r, err := Build(takenApart(handRecord(t, name)))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range r.Projects {
		checkShapeTable(t, p)
	}
	return r
}

func TestRecordsWrittenByHand(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "records", "*.json"))
	if err != nil || len(files) != len(handRecords) {
		t.Fatalf("records %v, %v", files, err)
	}
	for _, name := range handRecords {
		want, got := handRecord(t, name), rebuilt(t, name)
		if got.Algorithm != Algorithm {
			t.Errorf("%s: algorithm %d", name, got.Algorithm)
		}
		// The number of the rules goes up with later fields. The files stay as they were written.
		want.Algorithm = Algorithm
		if w, g := encoded(t, want), encoded(t, got); w != g {
			t.Errorf("%s\nwant %s\ngot  %s", name, w, g)
		}
	}
}

func TestSwappingTheEcosystemLabelChangesNoResult(t *testing.T) {
	for _, name := range handRecords {
		in := takenApart(handRecord(t, name))
		want := encoded(t, rebuilt(t, name))
		for _, label := range []string{"npm", "composer", "in-no-table", ""} {
			for i := range in.Projects {
				in.Projects[i].Ecosystem = label
			}
			r, err := Build(in)
			if err != nil {
				t.Fatal(err)
			}
			for i := range r.Projects {
				if r.Projects[i].Ecosystem != label {
					t.Errorf("%s: label %q", name, r.Projects[i].Ecosystem)
				}
				r.Projects[i].Ecosystem = "made-up"
			}
			if got := encoded(t, r); got != want {
				t.Errorf("%s with the label %q\nwant %s\ngot  %s", name, label, want, got)
			}
		}
	}
	// The control: the fact that the label must not stand for does change the result.
	in := takenApart(handRecord(t, "M1")).Projects[1]
	if p := planned(t, in); p.Shape != ShapeMigrationOnTop || p.OptionA != OptionADerived {
		t.Errorf("with lines: %s, %s", p.Shape, p.OptionA)
	}
	in.VersionsStateLines = false
	p := planned(t, in)
	if p.Shape != ShapeOneStack || p.OptionA != OptionANotStated {
		t.Errorf("without lines: %s, %s", p.Shape, p.OptionA)
	}
	for _, s := range p.Steps {
		if s.Place != PlaceCommon {
			t.Errorf("without lines step %s stands in %s", s.ID, s.Place)
		}
	}
}

func TestStepSaysWhatItMoves(t *testing.T) {
	p := rebuilt(t, "F2").Projects[0]
	b, a := p.Steps[0], p.Steps[1]
	if len(a.Edits) != 1 || len(a.Moves) != 6 || len(a.Open) != 0 {
		t.Errorf("one value and what it moves: %+v", a)
	}
	if len(b.Moves) != 0 || !slices.Contains(b.Open, Open{"moves", ReasonPackageManagerDecides, lookAfter}) {
		t.Errorf("one value, and what it moves is open: %+v", b)
	}
	none := func(s *Step) { s.Moves = nil }
	refused(t, project(step("a", none)), CheckInput, "step a")
	planned(t, project(step("a", none, says("moves", ReasonPackageManagerDecides))))
}

func TestWhatIsInstalledAfter(t *testing.T) {
	r := rebuilt(t, "F2")
	for _, s := range r.Projects[0].Steps {
		if s.InstalledAfter.Form != InstalledPackageDigest || s.InstalledAfter.File != "" {
			t.Errorf("%s %s: %+v", s.ID, s.Place, s.InstalledAfter)
		}
	}
	if strings.Contains(encoded(t, r), "lock") {
		t.Error("the record names a lockfile")
	}
	for name, after := range map[string]InstalledAfter{
		"a lockfile without a path":   {Form: InstalledLockfile, Digest: "d"},
		"a lockfile without a digest": {Form: InstalledLockfile, File: "installed.lock"},
		"no digest":                   {Form: InstalledPackageDigest},
	} {
		about := "installed_after.digest"
		if after.File == "" && after.Digest != "" {
			about = "installed_after.file"
		}
		set := func(s *Step) { s.InstalledAfter = after }
		t.Log(name)
		refused(t, project(step("a", set)), CheckInput, about)
		planned(t, project(step("a", set, says(about, ReasonPackageManagerDecides))))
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

func TestNoOrderedPlanSaysWhy(t *testing.T) {
	p := rebuilt(t, "N").Projects[0]
	if p.Shape != ShapeNone || p.NoPlan == nil || p.NoPlan.Reason != NoPlanEvidenceIncomplete || p.NoPlan.Look == "" || p.OptionA != "" ||
		len(p.Steps)+len(p.Units)+len(p.Parts)+len(p.Ends) != 0 {
		t.Errorf("%+v", p)
	}
	without := func(why Open) ProjectInput {
		in := withEngine(project())
		in.Source, in.Plan, in.NoPlan = SourceNone, PlanInput{}, &why
		return in
	}
	for _, reason := range noPlanReasons {
		about := AboutPlan
		if reason == NoPlanNotPlaced {
			about = CheckBalance
		}
		why := Open{about, reason, "remediation.json, the project"}
		p := build(t, without(why)).Projects[0]
		if p.NoPlan == nil || *p.NoPlan != why || *p.Affected.Value != 20 || len(p.Runtimes) != 1 {
			t.Errorf("%s: %+v", reason, p)
		}
	}
	for _, why := range []Open{
		{AboutPlan, "tired", "x"}, {AboutPlan, NoPlanNoStepFound, ""}, {CheckNeeds, NoPlanNoStepFound, "x"}, {AboutPlan, NoPlanNotPlaced, "x"},
	} {
		refused(t, without(why), CheckInput, "the plan")
	}
	beside := without(Open{AboutPlan, NoPlanNoStepFound, "x"})
	beside.Plan = plan(step("a"))
	refused(t, beside, CheckInput, "beside")
	refused(t, project(), CheckInput, "no step")
}

func TestBuildRefusesInput(t *testing.T) {
	edit := func(change func(*Edit)) func(*Step) { return func(s *Step) { change(&s.Edits[0]) } }
	for name, change := range map[string]func(*Step){
		"no ID":                        func(s *Step) { s.ID = "" },
		"an ID used twice":             func(s *Step) { s.ID = "first" },
		"no edit":                      func(s *Step) { s.Edits = nil },
		"no source":                    func(s *Step) { s.Source = "" },
		"no name":                      func(s *Step) { s.Name = "" },
		"a need that names no step":    needs("nobody"),
		"kind":                         func(s *Step) { s.Kind = "replace" },
		"forced":                       func(s *Step) { s.Forced = "" },
		"line":                         func(s *Step) { s.Line = "major" },
		"form":                         func(s *Step) { s.InstalledAfter.Form = "folder" },
		"runtime state":                func(s *Step) { s.Runtime.State = "perhaps" },
		"a runtime that is not there":  func(s *Step) { waits(s); s.Runtime.Runtime = "other" },
		"line of a move":               func(s *Step) { s.Moves[0].Line = "" },
		"unit of a count":              func(s *Step) { s.Clears.Of = "things" },
		"basis of a count":             func(s *Step) { s.Clears.Basis = "guess" },
		"a negative count":             func(s *Step) { s.Clears = credit(-1) },
		"a count without a value":      func(s *Step) { s.Clears.Value = nil },
		"an open count without a word": func(s *Step) { s.Clears = openCount("x"); s.Clears.Open = nil },
		"a value beside an open entry": func(s *Step) { s.Clears.Open = openCount("x").Open },
		"reason of an open entry":      says("moves", "tired"),
		"an open entry about nothing":  says("", ReasonListCut),
		"an open entry without look":   func(s *Step) { s.Open = []Open{{"moves", ReasonListCut, ""}} },
		"no value in an edit":          edit(func(e *Edit) { e.Value = "" }),
		"text for an absent value":     edit(func(e *Edit) { e.Absent = true }),
		"file":                         edit(func(e *Edit) { e.File = "" }),
		"before":                       edit(func(e *Edit) { e.Before = "" }),
		"after":                        edit(func(e *Edit) { e.After = "" }),
		"target":                       edit(func(e *Edit) { e.Target = "" }),
		"version of a move":            func(s *Step) { s.Moves[0].To = "" },
		"a line that is not stated":    func(s *Step) { s.Line = LineNotStated },
		"a range that was not read":    func(s *Step) { s.Forced = ForcedNotKnown },
	} {
		t.Run(name, func(t *testing.T) {
			second := step("second")
			change(&second)
			look := "step second"
			if second.ID != "second" {
				look = "step " + second.ID
			}
			refused(t, withEngine(project(step("first"), second)), CheckInput, look)
			// The steps of a given Option A are held to the same form.
			refused(t, withEngine(withOptionA(project(step("own", leaves)), step("first"), second)), CheckInput, look)
		})
	}

	// Each missing value is accepted when an entry says why.
	for about, change := range map[string]func(*Step){
		"edits.file":   edit(func(e *Edit) { e.File = "" }),
		"edits.before": edit(func(e *Edit) { e.Before = "" }),
		"edits.after":  edit(func(e *Edit) { e.After = "" }),
		"edits.target": edit(func(e *Edit) { e.Target = "" }),
		"moves":        func(s *Step) { s.Moves[0].To = "" },
		"line":         func(s *Step) { s.Line = LineNotStated },
		"forced":       func(s *Step) { s.Forced = ForcedNotKnown },
		"clears":       func(s *Step) { s.Clears = openCount("x") },
	} {
		planned(t, project(step("a", change, says(about, ReasonValueNotRead))))
	}
	planned(t, project(step("a", removes, func(s *Step) { s.Line = LineNoValue })))

	for name, change := range map[string]func(*ProjectInput){
		"source":            func(in *ProjectInput) { in.Source = "guess" },
		"no source":         func(in *ProjectInput) { in.Source = SourceNone },
		"affected":          func(in *ProjectInput) { in.Affected = Count{} },
		"open":              func(in *ProjectInput) { in.Open = []Open{{"x", "tired", "x"}} },
		"runtime change":    func(in *ProjectInput) { in.Runtimes[0].Change = "drop" },
		"line status":       func(in *ProjectInput) { in.Runtimes[0].LineStatus = "old" },
		"publisher status":  func(in *ProjectInput) { in.Runtimes[0].PublisherStatus = "" },
		"runtime ID":        func(in *ProjectInput) { in.Runtimes[0].ID = "" },
		"runtime twice":     func(in *ProjectInput) { in.Runtimes = append(in.Runtimes, engine()) },
		"runtime line":      func(in *ProjectInput) { in.Runtimes[0].Line = "" },
		"target line":       func(in *ProjectInput) { in.Runtimes[0].TargetLine = "" },
		"publisher":         func(in *ProjectInput) { in.Runtimes[0].Open = nil },
		"another line":      func(in *ProjectInput) { in.Runtimes[0].Change = ChangeBuild },
		"target publisher":  func(in *ProjectInput) { in.Runtimes[0].Change, in.Runtimes[0].TargetLine = ChangeBuild, "11" },
		"cleared":           func(in *ProjectInput) { in.Plan.Cleared.Basis = "" },
		"runtime open word": func(in *ProjectInput) { in.Runtimes[0].Open[0].Reason = "tired" },
	} {
		in := withEngine(project(step("a")))
		change(&in)
		t.Log(name)
		refused(t, in, CheckInput, "")
	}

	// Facts that break the form are not written into the record of a refused project.
	in := withEngine(project(step("a")))
	in.Source, in.Affected = "guess", Count{}
	p := build(t, in).Projects[0]
	if p.Source != SourceNone || p.Affected.Value != nil || p.Affected.Of != OfPackages || p.Affected.Open == nil || len(p.Runtimes) != 0 {
		t.Errorf("%+v", p)
	}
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

func TestEqualInputGivesEqualBytes(t *testing.T) {
	var in Input
	for _, name := range handRecords {
		hand := takenApart(handRecord(t, name))
		in.Identity = hand.Identity
		in.Projects = append(in.Projects, hand.Projects...)
	}
	other := in.Projects[0]
	other.Ecosystem = "another"
	in.Projects = append(in.Projects, other)
	before, _ := json.Marshal(in)
	r, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	want := encoded(t, r)
	for range 20 {
		slices.Reverse(in.Projects)
		in.Projects = append(in.Projects[1:], in.Projects[0])
		again, err := Build(in)
		if err != nil || encoded(t, again) != want {
			t.Fatalf("another order gave other bytes, %v", err)
		}
	}
	var order []string
	for _, p := range r.Projects {
		order = append(order, p.Dir+" "+p.Ecosystem)
	}
	if !slices.Equal(order, []string{". made-up", "billing another", "billing made-up", "jobs made-up", "parcels made-up", "tides made-up", "web made-up"}) {
		t.Errorf("projects %v", order)
	}
	// Build leaves its input as it was.
	fresh := Input{Identity: in.Identity}
	for _, name := range handRecords {
		fresh.Projects = append(fresh.Projects, takenApart(handRecord(t, name)).Projects...)
	}
	fresh.Projects = append(fresh.Projects, other)
	if after, _ := json.Marshal(fresh); string(after) != string(before) {
		t.Error("the input changed")
	}

	// Empty lists are written, nothing is escaped for HTML, and one line feed ends the file.
	empty := encoded(t, build(t, project(step("a", func(s *Step) { s.Name = "a<b>&c" }))))
	for _, want := range []string{`"inputs":[]`, `"needs":[]`, `"commands":[]`, `"open":[]`, `"runtimes":[]`, `"written_by_both":[]`,
		`"steps":[]`, `"needs_word":[]`, `"revision":null`, `"evaluator":null`, `"a<b>&c"`} {
		if !strings.Contains(empty, want) {
			t.Errorf("no %s in %s", want, empty)
		}
	}
	if strings.Contains(empty, ":null,\"ends") || strings.Count(empty, "\n") != 1 || !strings.HasSuffix(empty, "}\n") {
		t.Errorf("form of %s", empty)
	}
	if none, err := Build(Input{}); err != nil || !strings.Contains(encoded(t, none), `"projects":[]`) {
		t.Errorf("a record without projects: %v, %v", none, err)
	}
}

func TestOneProjectCostsNoOther(t *testing.T) {
	other := Runtime{ID: "motor", Name: "motor", Change: ChangeRaise, Line: "1", LineStatus: StatusEOL, TargetLine: "2",
		Publisher: "p", PublisherStatus: StatusSupported, Source: "row of motor"}
	twoRuntimes := withEngine(project(step("a", waits), step("b", func(s *Step) { waits(s); s.Runtime.Runtime = "motor" })))
	twoRuntimes.Runtimes = append(twoRuntimes.Runtimes, other)
	unbalanced := project(step("a"))
	unbalanced.Plan.Cleared = credit(9)
	sound := withEngine(project(step("a"), step("b", leaves, waits), step("f", forced)))
	sound.Dir = "sound"
	alone := encoded(t, Record{Projects: build(t, sound).Projects})

	for check, tc := range map[string]struct {
		in   ProjectInput
		look string
	}{
		CheckInput:   {project(step("a", func(s *Step) { s.Edits = nil })), "step a of row of a"},
		CheckRuntime: {twoRuntimes, "step b of row of b"},
		CheckUnits:   {project(step("f", forced), step("g", forced), step("h", forced, needs("f", "g"))), "step h of row of h"},
		CheckNeeds:   {project(step("f", forced), step("a", needs("f"))), "step a of row of a"},
		CheckBalance: {unbalanced, "the plan with 9"},
	} {
		refused(t, tc.in, check, tc.look)
		r := build(t, sound, tc.in)
		if r.Projects[0].NoPlan == nil || r.Projects[0].NoPlan.About != check || *r.Projects[0].Affected.Value != 20 {
			t.Errorf("%s: %+v", check, r.Projects[0])
		}
		if got := encoded(t, Record{Projects: r.Projects[1:]}); got != alone {
			t.Errorf("%s changed the other project\nwant %s\ngot  %s", check, alone, got)
		}
	}

	r, err := Build(Input{Projects: []ProjectInput{sound, project(step("a")), sound}})
	if err == nil || !strings.Contains(err.Error(), "sound") || !reflect.DeepEqual(r, Record{}) {
		t.Errorf("the same project twice: %+v, %v", r, err)
	}
}

// The schema of the record is a draft until it is published. It says exactly
// what the types say.
func TestDraftSchemaHasTheFieldsOfTheTypes(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "zazzles.audit.remediation-plan.v1.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	type node struct {
		Ref         string           `json:"$ref"`
		Description string           `json:"description"`
		Type        any              `json:"type"`
		Properties  map[string]*node `json:"properties"`
		Required    []string         `json:"required"`
		Additional  *bool            `json:"additionalProperties"`
		Items       *node            `json:"items"`
		Enum        []string         `json:"enum"`
		Const       string           `json:"const"`
	}
	var schema struct {
		node
		Defs map[string]*node `json:"$defs"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	sets := map[string][]string{
		"Project.source": sources, "Project.option_a": {OptionADerived, OptionAEvaluated, OptionANotStated},
		"Project.shape": {ShapeFork, ShapeMigrationOnTop, ShapeMigrationAlone, ShapeOneStack, ShapeNone},
		"Open.reason":   reasons, "NoPlan.reason": noPlanReasons, "NoPlan.about": append([]string{AboutPlan}, checks...),
		"Count.of": countable, "Count.basis": bases, "End.place": planPlaces, "Part.place": planPlaces,
		"Step.place": planPlaces, "Step.kind": kinds, "Step.forced": forcings, "Step.line": lines, "Move.line": lines,
		"InstalledAfter.form": forms, "StepRuntime.state": states, "Runtime.change": changes,
		"Runtime.line_status": statuses, "Runtime.publisher_status": statuses, "Unit.place": planPlaces,
		"Unit.kind":       {UnitTests, UnitRemovals, UnitRuntime, UnitSteps, UnitForced},
		"Unit.needs_word": {WordRuntime, WordForcedVersion, WordMigration},
	}
	used := map[string]bool{}
	names := map[reflect.Kind]string{reflect.String: "string", reflect.Int: "integer", reflect.Bool: "boolean",
		reflect.Slice: "array", reflect.Struct: "object"}
	var check func(at string, n *node, typ reflect.Type, nullable bool)
	check = func(at string, n *node, typ reflect.Type, nullable bool) {
		if n != nil && n.Ref != "" {
			at = strings.TrimPrefix(n.Ref, "#/$defs/")
			used[at] = true
			n = schema.Defs[at]
		}
		var want any = names[typ.Kind()]
		if nullable {
			want = []any{want, "null"}
		}
		if n == nil || !reflect.DeepEqual(n.Type, want) {
			t.Errorf("%s: %+v, want type %v", at, n, want)
			return
		}
		if set, ok := sets[at]; typ.Kind() == reflect.String && (ok || n.Enum != nil) {
			used[at] = true
			if !slices.Equal(n.Enum, set) {
				t.Errorf("%s: words %v, want %v", at, n.Enum, set)
			}
		}
		switch typ.Kind() {
		case reflect.Slice:
			check(at, n.Items, typ.Elem(), false)
		case reflect.Struct:
			var fields, required []string
			for i := range typ.NumField() {
				field := typ.Field(i)
				name, option, _ := strings.Cut(field.Tag.Get("json"), ",")
				fields = append(fields, name)
				if option != "omitempty" {
					required = append(required, name)
				}
				property := n.Properties[name]
				if property == nil || property.Description == "" {
					t.Errorf("%s.%s is not in the schema, or has no description", at, name)
					continue
				}
				inner, pointer := field.Type, field.Type.Kind() == reflect.Pointer
				if pointer {
					inner = inner.Elem()
				}
				check(at+"."+name, property, inner, pointer && option != "omitempty")
			}
			if len(n.Properties) != len(fields) || !slices.Equal(n.Required, required) || n.Additional == nil || *n.Additional {
				t.Errorf("%s: %d fields for %v, required %v, want %v, open %v", at, len(n.Properties), fields, n.Required, required, n.Additional)
			}
		}
	}
	check("Record", &schema.node, reflect.TypeFor[Record](), false)
	if got := schema.Properties["schema"].Const; got != Schema {
		t.Errorf("schema %q", got)
	}
	for name := range schema.Defs {
		if !used[name] {
			t.Errorf("definition %s is used by no type", name)
		}
	}
	for at := range sets {
		if !used[at] {
			t.Errorf("no words were compared at %s", at)
		}
	}
}
