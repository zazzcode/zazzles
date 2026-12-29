package remediationplan

import (
	"reflect"
	"testing"
)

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
	beside = without(Open{AboutPlan, NoPlanNoStepFound, "x"})
	beside.OptionA = ptr(plan(step("a")))
	refused(t, beside, CheckInput, "beside")
	refused(t, project(), CheckInput, "no step")
}

// flaw is what R1 does not accept in one edit or in one move of a step.
type flaw struct {
	name  string
	about string      // the open entry that explains it, or "" when none does
	of    func(*Step) // makes the sound step; nil for one that writes
	edit  func(*Edit)
	move  func(*Move)
}

// at gives a sound step two edits and two moves, and puts the flaw into one of them. So a check that
// reads only the first or only the last of a list is seen.
func (f flaw) at(i int) func(*Step) {
	return func(s *Step) {
		if f.of != nil {
			f.of(s)
		}
		e, m := s.Edits[0], s.Moves[0]
		e.Value, m.Name = e.Value+"-2", m.Name+"-2"
		s.Edits, s.Moves = append(s.Edits, e), append(s.Moves, m)
		if f.edit != nil {
			f.edit(&s.Edits[i])
		} else {
			f.move(&s.Moves[i])
		}
	}
}

func removesValue(e *Edit) { e.Removes, e.After, e.Target = true, "", "" }

var flaws = []flaw{
	{name: "no value in an edit", edit: func(e *Edit) { e.Value = "" }},
	{name: "a text for an absent value", edit: func(e *Edit) { e.Absent = true }},
	{name: "no file", about: "edits.file", edit: func(e *Edit) { e.File = "" }},
	{name: "no text of today", about: "edits.before", edit: func(e *Edit) { e.Before = "" }},
	{name: "no text", about: "edits.after", edit: func(e *Edit) { e.After = "" }},
	{name: "no release", about: "edits.target", edit: func(e *Edit) { e.Target = "" }},
	{name: "a removing edit with a text", edit: func(e *Edit) { e.Removes, e.Target = true, "" }},
	{name: "a removing edit with a release", edit: func(e *Edit) { e.Removes, e.After = true, "" }},
	{name: "a removing edit of what is not there", edit: func(e *Edit) { removesValue(e); e.Absent, e.Before = true, "" }},
	{name: "a removing edit without a file", about: "edits.file", edit: func(e *Edit) { removesValue(e); e.File = "" }},
	{name: "a removing edit without the text of today", about: "edits.before", edit: func(e *Edit) { removesValue(e); e.Before = "" }},
	{name: "a removal that writes a text", of: removes, edit: func(e *Edit) { e.After = "2.0.0" }},
	{name: "a removal with a release", of: removes, edit: func(e *Edit) { e.Target = "2.0.0" }},
	{name: "a removal with an edit that writes", of: removes, edit: func(e *Edit) { e.Removes, e.After, e.Target = false, "2.0.0", "2.0.0" }},
	{name: "no name of a move", move: func(m *Move) { m.Name = "" }},
	{name: "line of a move", move: func(m *Move) { m.Line = "" }},
	{name: "no version of a move", about: "moves", move: func(m *Move) { m.To = "" }},
	{name: "no version of today of a move", about: "moves", move: func(m *Move) { m.From = "" }},
	{name: "line of a move, not stated", about: "moves.line", move: func(m *Move) { m.Line = LineNotStated }},
}

// sound is an open entry that R1 accepts.
var sound = Open{"moves", ReasonPackageManagerDecides, "row of second"}

func opens(entries ...Open) func(*Step) { return func(s *Step) { s.Open = entries } }

func TestBuildRefusesInput(t *testing.T) {
	cases := map[string]func(*Step){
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
		"unit of a count":              func(s *Step) { s.Clears.Of = "things" },
		"basis of a count":             func(s *Step) { s.Clears.Basis = "guess" },
		"a negative count":             func(s *Step) { s.Clears = credit(-1) },
		"a count without a value":      func(s *Step) { s.Clears.Value = nil },
		"an open count without a word": func(s *Step) { s.Clears = openCount("x"); s.Clears.Open = nil },
		"a value beside an open entry": func(s *Step) { s.Clears.Open = openCount("x").Open },
		"reason of an open entry":      says("moves", "tired"),
		"an open entry about nothing":  says("", ReasonListCut),
		"an open entry without look":   func(s *Step) { s.Open = []Open{{"moves", ReasonListCut, ""}} },
		"a met step with a runtime that is not there": func(s *Step) { s.Runtime.Runtime = "other" },
		"reason of an open count":                     func(s *Step) { s.Clears = openCount("x"); s.Clears.Open.Reason = "tired" },
		"an open count without a look":                func(s *Step) { s.Clears = openCount("") },
		"a value with the basis of an open count":     func(s *Step) { s.Clears.Basis = BasisNotKnown },
		"an open count with the basis of a credit":    func(s *Step) { s.Clears = openCount("x"); s.Clears.Basis = BasisCredited },
		"a removal that leaves a line":                func(s *Step) { removes(s); s.Line = LineLeaves },
		"a change of which every edit removes":        func(s *Step) { removes(s); s.Kind = KindChange },
		"a line that is not stated":                   func(s *Step) { s.Line = LineNotStated },
		"a range that was not read":                   func(s *Step) { notRead(s); s.Open = nil },
	}
	for _, f := range flaws {
		cases[f.name+", in the first of two"], cases[f.name+", in the last of two"] = f.at(0), f.at(1)
	}
	reason, look := Open{"moves", "tired", "row of second"}, Open{"moves", ReasonListCut, ""}
	for name, two := range map[string][2]func(*Step){
		"a need that names no step":    {needs("nobody", "first"), needs("first", "nobody")},
		"reason of an open entry":      {opens(reason, sound), opens(sound, reason)},
		"an open entry without a look": {opens(look, sound), opens(sound, look)},
	} {
		cases[name+", in the first of two"], cases[name+", in the last of two"] = two[0], two[1]
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			second := step("second")
			change(&second)
			look := "step second"
			if second.ID != "second" {
				look = "step " + second.ID
			}
			// Every step is asked, wherever it stands. The steps of a given Option A are held to the same form.
			for _, steps := range [][]Step{{step("first"), second}, {second, step("first")}} {
				refused(t, withEngine(project(steps...)), CheckInput, look)
				refused(t, withEngine(withOptionA(project(step("own", leaves)), steps...)), CheckInput, look)
			}
		})
	}
}

func TestMissingValueNeedsAnEntry(t *testing.T) {
	for about, change := range map[string]func(*Step){
		"line":   func(s *Step) { s.Line = LineNotStated },
		"forced": func(s *Step) { notRead(s); s.Open = nil },
		"clears": func(s *Step) { s.Clears = openCount("x") },
	} {
		planned(t, project(step("a", change, says(about, ReasonValueNotRead))))
	}
	for _, f := range flaws {
		if f.about == "" {
			continue
		}
		// Entries about every other field explain nothing.
		others := func(s *Step) {
			for _, other := range flaws {
				if other.about != "" && other.about != f.about {
					says(other.about, ReasonValueNotRead)(s)
				}
			}
		}
		for i := range 2 {
			t.Log(f.name, i)
			planned(t, project(step("a", f.at(i), says(f.about, ReasonValueNotRead))))
			refused(t, project(step("a", f.at(i), others)), CheckInput, f.about+" is open")
		}
	}
	// What a step removes has no text and no release, and needs no entry about them. Another step can
	// remove a value beside what it writes.
	planned(t, project(step("a", removes)))
	for i := range 2 {
		beside := planned(t, project(step("a", flaw{edit: removesValue}.at(i)))).Steps[0]
		if beside.Kind != KindChange || !beside.Edits[i].Removes || beside.Edits[1-i].Removes {
			t.Errorf("a change that also removes a value: %+v", beside)
		}
	}
	// The kind of value that an edit touches does not follow from the step's version. Any step can write or remove
	// an entry that forces one, and a forced version can be written into a declaration.
	for _, of := range []func(*Step){nil, removes, forced} {
		for i := range 2 {
			for _, edit := range []func(*Edit){func(e *Edit) { e.Forces = !e.Forces }, func(e *Edit) { removesValue(e); e.Forces = !e.Forces }} {
				s := planned(t, project(step("a", flaw{of: of, edit: edit}.at(i)))).Steps[0]
				if s.Edits[i].Forces == s.Edits[1-i].Forces {
					t.Errorf("a step with two kinds of value: %+v", s)
				}
			}
		}
	}
	// A child that a manifest also declares changes a value and does not say what that does to a line. Its move does.
	p := planned(t, project(step("a", func(s *Step) { s.Line, s.Moves[0].Line = LineNoValue, LineLeaves })))
	if s := p.Steps[0]; s.Kind != KindChange || s.Line != LineNoValue || s.Moves[0].Line != LineLeaves || s.Place != PlaceCommon {
		t.Errorf("a child that a manifest declares: %+v", s)
	}
	// Where versions state no line, there is nothing to explain.
	noLines := project(step("a", func(s *Step) { s.Line, s.Moves[0].Line = LineNotStated, LineNotStated }))
	noLines.VersionsStateLines = false
	planned(t, noLines)
}

func TestBuildRefusesFactsOfAProject(t *testing.T) {
	for name, change := range map[string]func(*ProjectInput){
		"source":            func(in *ProjectInput) { in.Source = "guess" },
		"no source":         func(in *ProjectInput) { in.Source = SourceNone },
		"affected":          func(in *ProjectInput) { in.Affected = Count{} },
		"open":              func(in *ProjectInput) { in.Open = []Open{{"x", "tired", "x"}} },
		"runtime change":    func(in *ProjectInput) { in.Runtimes[0].Change = "drop" },
		"line status":       func(in *ProjectInput) { in.Runtimes[0].LineStatus = "old" },
		"publisher status":  func(in *ProjectInput) { in.Runtimes[0].PublisherStatus = "" },
		"runtime name":      func(in *ProjectInput) { in.Runtimes[0].Name = "" },
		"runtime source":    func(in *ProjectInput) { in.Runtimes[0].Source = "" },
		"runtime ID":        func(in *ProjectInput) { in.Runtimes[0].ID = "" },
		"runtime twice":     func(in *ProjectInput) { in.Runtimes = append(in.Runtimes, engine()) },
		"runtime line":      func(in *ProjectInput) { in.Runtimes[0].Line = "" },
		"target line":       func(in *ProjectInput) { in.Runtimes[0].TargetLine = "" },
		"publisher":         func(in *ProjectInput) { in.Runtimes[0].Open = nil },
		"another line":      func(in *ProjectInput) { in.Runtimes[0].Change = ChangeBuild },
		"target publisher":  func(in *ProjectInput) { in.Runtimes[0].Change, in.Runtimes[0].TargetLine = ChangeBuild, "11" },
		"line of a build":   func(in *ProjectInput) { in.Runtimes[0].Change, in.Runtimes[0].TargetPublisher = ChangeBuild, "another" },
		"cleared":           func(in *ProjectInput) { in.Plan.Cleared.Basis = "" },
		"runtime open word": func(in *ProjectInput) { in.Runtimes[0].Open[0].Reason = "tired" },
		"things": func(in *ProjectInput) {
			in.Affected.Of, in.Plan.Cleared.Of, in.Plan.Steps[0].Clears.Of = "things", "things", "things"
		},
	} {
		in := withEngine(project(step("a")))
		change(&in)
		t.Log(name)
		refused(t, in, CheckInput, "")
		// A count that is sound stays, whatever else is refused.
		if affected := build(t, in).Projects[0].Affected; name != "affected" && name != "things" && (affected.Value == nil || *affected.Value != 20) {
			t.Errorf("affected %+v", affected)
		}
	}

	// A build keeps the line, so an entry about the line covers the target line too.
	keeps := engine()
	keeps.Change, keeps.Line, keeps.TargetLine, keeps.TargetPublisher = ChangeBuild, "", "", "another"
	keeps.Open = append(keeps.Open, Open{"line", ReasonRuntimeNotStated, "row of engine"})
	noLine := project(step("a"))
	noLine.Runtimes = []Runtime{keeps}
	planned(t, noLine)

	// Facts that break the form are not written into the record of a refused project.
	in := withEngine(project(step("a")))
	in.Source, in.Affected = "guess", Count{}
	in.Open = []Open{{"x", "tired", "x"}}
	p := build(t, in).Projects[0]
	notCounted := Count{Of: OfPackages, Basis: BasisNotKnown, Open: &Open{"affected", ReasonCountNotWorkedOut, p.NoPlan.Look}}
	if p.Source != SourceNone || !reflect.DeepEqual(p.Affected, notCounted) || len(p.Runtimes) != 0 || len(p.Open) != 0 {
		t.Errorf("%+v", p)
	}
}
