package remediationplan

import "testing"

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

func edit(change func(*Edit)) func(*Step) { return func(s *Step) { change(&s.Edits[0]) } }

func TestBuildRefusesInput(t *testing.T) {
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
		"today's version of a move":    func(s *Step) { s.Moves[0].From = "" },
		"name of a move":               func(s *Step) { s.Moves[0].Name = "" },
		"a met step with a runtime that is not there": func(s *Step) { s.Runtime.Runtime = "other" },
		"reason of an open count":                     func(s *Step) { s.Clears = openCount("x"); s.Clears.Open.Reason = "tired" },
		"an open count without a look":                func(s *Step) { s.Clears = openCount("") },
		"a removal that writes a text":                func(s *Step) { removes(s); s.Edits[0].After = "2.0.0" },
		"a removal with a release":                    func(s *Step) { removes(s); s.Edits[0].Target = "2.0.0" },
		"a removal that leaves a line":                func(s *Step) { removes(s); s.Line = LineLeaves },
		"a line that is not stated":                   func(s *Step) { s.Line = LineNotStated },
		"a move's line, not stated":                   func(s *Step) { s.Moves[0].Line = LineNotStated },
		"a range that was not read":                   func(s *Step) { s.Forced = ForcedNotKnown },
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
}

func TestMissingValueNeedsAnEntry(t *testing.T) {
	for about, change := range map[string]func(*Step){
		"edits.file":   edit(func(e *Edit) { e.File = "" }),
		"edits.before": edit(func(e *Edit) { e.Before = "" }),
		"edits.after":  edit(func(e *Edit) { e.After = "" }),
		"edits.target": edit(func(e *Edit) { e.Target = "" }),
		"moves":        func(s *Step) { s.Moves[0].To = "" },
		"line":         func(s *Step) { s.Line = LineNotStated },
		"moves.line":   func(s *Step) { s.Moves[0].Line = LineNotStated },
		"forced":       func(s *Step) { s.Forced = ForcedNotKnown },
		"clears":       func(s *Step) { s.Clears = openCount("x") },
	} {
		planned(t, project(step("a", change, says(about, ReasonValueNotRead))))
	}
	planned(t, project(step("a", removes, func(s *Step) { s.Line = LineNoValue })))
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
	} {
		in := withEngine(project(step("a")))
		change(&in)
		t.Log(name)
		refused(t, in, CheckInput, "")
	}

	// Facts that break the form are not written into the record of a refused project.
	in := withEngine(project(step("a")))
	in.Source, in.Affected = "guess", Count{}
	in.Open = []Open{{"x", "tired", "x"}}
	p := build(t, in).Projects[0]
	if p.Source != SourceNone || p.Affected.Value != nil || p.Affected.Of != OfPackages || p.Affected.Open == nil || len(p.Runtimes) != 0 || len(p.Open) != 0 {
		t.Errorf("%+v", p)
	}
}
