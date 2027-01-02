package planpage

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// randomPages is how many records are made at random. Each test of a whole text reads every one.
const randomPages = 400

// dice makes a record at random, and the same one for the same number. Chosen records leave out what
// nobody thought of, so every sentence that depends on a value is also read on these.
type dice struct {
	*rand.Rand
	waitsFor string // the runtime for which the steps of a project wait
}

func (d dice) one(in int) bool { return d.IntN(in) == 0 }

func pick[T any](d dice, from ...T) T { return from[d.IntN(len(from))] }

// texts gives up to six texts, so that some lists fold.
func (d dice) texts(what string) []string {
	out := []string{}
	for i := range d.IntN(7) {
		out = append(out, fmt.Sprintf("%s-%d", what, i))
	}
	return out
}

func randomRecord(t *testing.T, number uint64) plan.Record {
	t.Helper()
	d := dice{rand.New(rand.NewPCG(number, 28)), "kiln"}
	var projects []plan.ProjectInput
	for i := range pick(d, 1, 1, 1, 2, 3) {
		in := d.project(fmt.Sprintf("loom-%d", i))
		if i > 0 && d.one(2) {
			in = d.withoutPlan(in)
		}
		projects = append(projects, in)
	}
	r, err := plan.Build(plan.Input{Projects: projects, Identity: plan.Identity{Target: "clay-shop",
		Revision: pick(d, nil, ptr(""), ptr("c0ffee")), Evaluator: pick(d, nil, ptr(7)), Build: plan.ToolBuild{AuditVersion: pick(d, "0.0.1", "0.0.1", ""),
			VCSRevision: pick(d, "", "beef001"), VCSModified: pick(d, nil, ptr(true), ptr(false))}}})
	if err != nil {
		t.Fatal(err)
	}
	if !d.one(6) {
		r.Run = &plan.Run{AssessedAt: pick(d, nil, ptr("2026-02-03T04:05:06Z"), ptr("2026-02-03T23:45:06-05:00"), ptr("last week")), AuditVersion: pick(d, "0.0.1", "0.0.1", ""), Scope: pick(d, "all", "prod", "dev"),
			Sources: pick(d, []plan.AdvisorySource{}, []plan.AdvisorySource{{Name: "Slate List", Statuses: d.texts("state")}}), Limits: d.texts("limit")}
	}
	for i, p := range r.Projects {
		if d.one(12) {
			continue // a record without values beside the plan
		}
		r.Projects[i] = p.WithBeside(d.beside(p))
		known := p.Affected.Value != nil && !slices.ContainsFunc(p.Ends, func(e plan.End) bool { return e.Cleared.Value == nil || *e.Cleared.Value > *p.Affected.Value })
		if known && r.Projects[i].Beside == nil {
			t.Fatalf("record %d: the values do not fit: %+v", number, r.Projects[i].Open)
		}
	}
	return r
}

func (d dice) project(dir string) plan.ProjectInput {
	lines := !d.one(5)
	d.waitsFor = pick(d, "kiln", "kiln", "forge")
	steps := d.steps(1+d.IntN(6), lines)
	in := madeProject(dir, steps...)
	in.VersionsStateLines = lines
	in.Plan.Cleared = d.cleared(steps)
	of := 0
	if in.Plan.Cleared.Value != nil {
		of = *in.Plan.Cleared.Value
	}
	if d.one(2) {
		a := planInput(d.optionA(steps, lines)...)
		a.Cleared = d.cleared(a.Steps)
		if a.Cleared.Value != nil {
			of = max(of, *a.Cleared.Value)
		}
		in.OptionA = &a
	}
	in.Affected = count(max(0, of+pick(d, 0, 0, 1, 7, 7, -1)), plan.BasisEvaluated)
	if d.one(15) {
		in.Affected = d.open("affected")
	}
	in.Runtimes = []plan.Runtime{d.runtime("kiln")}
	if d.waitsFor == "forge" || d.one(3) {
		in.Runtimes = append(in.Runtimes, d.runtime("forge"))
	}
	ofRuntime := func(s plan.Step) bool { return s.Runtime.Runtime != "" }
	if !slices.ContainsFunc(steps, ofRuntime) && (in.OptionA == nil || !slices.ContainsFunc(in.OptionA.Steps, ofRuntime)) && d.one(2) {
		in.Runtimes = nil // a plan that changes no runtime
	}
	for range d.IntN(4) {
		in.Open = append(in.Open, plan.Open{About: pick(d, "beside.stays_open", "runtimes"), Reason: plan.ReasonListCut, Look: fmt.Sprintf("place %d of %s", d.IntN(2), dir)})
	}
	return in
}

func (d dice) open(about string) plan.Count {
	return plan.Count{Of: plan.OfPackages, Basis: plan.BasisNotKnown, Open: &plan.Open{About: about, Reason: plan.ReasonCountNotWorkedOut, Look: "the " + about + " count"}}
}

// cleared is the sum of the credits, a count of its own, or nothing.
func (d dice) cleared(steps []plan.Step) plan.Count {
	sum := planInput(steps...).Cleared
	switch {
	case d.one(20):
		return d.open("cleared")
	case d.one(2) || slices.ContainsFunc(steps, func(s plan.Step) bool { return s.Clears.Value == nil }):
		return count(d.IntN(9), plan.BasisEvaluated)
	}
	return sum
}

func (d dice) steps(n int, lines bool) []plan.Step {
	var out []plan.Step
	for i := range n {
		s := madeStep(fmt.Sprintf("bead-%d", i), credited(d.IntN(4)))
		d.change(&s, lines)
		if i > 0 && d.one(3) {
			s.Needs = []string{fmt.Sprintf("bead-%d", d.IntN(i))}
		}
		out = append(out, s)
	}
	return out
}

// withoutLines gives a step of a project whose versions state no line what the adapter gives it.
func withoutLines(s *plan.Step) {
	s.Line = plan.LineNotStated
	for i := range s.Moves {
		s.Moves[i].Line = plan.LineNotStated
	}
}

func (d dice) change(s *plan.Step, lines bool) {
	if d.one(8) {
		taking(pick(d, "ledger.toml", "third.toml"))(s)
		return
	}
	switch d.IntN(4) {
	case 0:
		leaves(s)
	case 1:
		if noLine(s); lines {
			lineOpen(s)
		}
	}
	for _, c := range []struct {
		in     int
		change func(*plan.Step)
	}{
		{4, pick(d, forced, notRead)}, {4, func(s *plan.Step) {
			waits(s)
			s.Runtime.Runtime = d.waitsFor
		}},
		{9, func(s *plan.Step) { s.Runtime = plan.StepRuntime{State: plan.RuntimeMet, Runtime: d.waitsFor} }}, {9, func(s *plan.Step) {
			notCredited(s)
			s.Clears.Open.Reason = pick(d, plan.ReasonCountNotWorkedOut, plan.ReasonClearsUnconfirmed)
		}},
		{5, func(s *plan.Step) {
			s.Moves = append(s.Moves, plan.Move{Name: "grout", From: "1.0", To: "3.0", Line: plan.LineLeaves})
		}},
		// One value of the same name in two files, and one of which only the release is known.
		{4, func(s *plan.Step) {
			s.Edits = append(s.Edits, plan.Edit{File: "second.toml", Value: s.Name, Before: "1", Target: pick(d, "5", "6")})
			s.Open = append(s.Open, plan.Open{About: "edits.after", Reason: plan.ReasonPackageManagerDecides, Look: pick(d, "the difference", "the difference of "+s.ID)})
		}},
		{6, func(s *plan.Step) {
			s.Moves = nil
			s.Open = append(s.Open, plan.Open{About: "moves", Reason: plan.ReasonPackageManagerDecides, Look: "the lockfile"})
		}},
		// A package of which only the name is known, and an entry with any reason about any field.
		{9, func(s *plan.Step) {
			s.Moves = append(s.Moves, plan.Move{Name: "putty", Line: plan.LineInside})
			s.Open = append(s.Open, plan.Open{About: "moves", Reason: plan.ReasonPackageManagerDecides, Look: "the lockfile"})
		}},
		{3, func(s *plan.Step) {
			s.Open = append(s.Open, plan.Open{About: pick(d, append(slices.Sorted(maps.Keys(aboutSaid)), "glaze")...), Reason: pick(d, slices.Sorted(maps.Keys(openSaid))...), Look: "the notes"})
		}},
		// A text of today that nobody read.
		{7, func(s *plan.Step) {
			s.Edits[0].Before = ""
			s.Open = append(s.Open, plan.Open{About: "edits.before", Reason: plan.ReasonValueNotRead, Look: "ledger.toml"})
		}},
		{5, func(s *plan.Step) { s.Commands = []string{"mason set " + s.Name, "mason lock"} }},
	} {
		if d.one(c.in) {
			c.change(s)
		}
	}
	// Some forced versions are of a package that the project declares itself.
	if s.Forced != plan.ForcedNo && len(s.Moves) > 0 && len(s.Edits) == 1 {
		s.Moves[0].Own = true
	}
	stays := s.Line == plan.LineInside && !slices.ContainsFunc(s.Moves, func(m plan.Move) bool { return m.Line != plan.LineInside })
	if !lines && !(stays && d.one(2)) { // a record can say so of a step also where the versions state no line
		withoutLines(s)
	}
}

// optionA keeps some steps of a plan, writes some in another way and has some of its own.
func (d dice) optionA(steps []plan.Step, lines bool) []plan.Step {
	var out []plan.Step
	for _, s := range steps {
		switch d.IntN(4) {
		case 0:
			continue
		case 1:
			other := madeStep(s.ID)
			other.Clears = s.Clears // a step that both plans hold has the credit of the one that is saved
			if s.Forced != plan.ForcedNo {
				forced(&other)
			}
			if !lines {
				withoutLines(&other)
			}
			s = other
			if d.one(2) {
				s.Edits[0].After, s.Edits[0].Target = "2.0.9", "2.0.9"
			}
		}
		out = append(out, s)
	}
	if d.one(3) {
		s := madeStep("tar", credited(d.IntN(4)))
		d.change(&s, lines)
		out = append(out, s)
	}
	for i := range out {
		out[i].Needs = slices.DeleteFunc(slices.Clone(out[i].Needs), func(id string) bool {
			return !slices.ContainsFunc(out, func(s plan.Step) bool { return s.ID == id })
		})
	}
	return out
}

func (d dice) runtime(name string) plan.Runtime {
	r := kiln()
	r.ID, r.Name, r.Source, r.LineStatus = name, name, "search:"+name, d.status()
	if d.one(4) {
		r.Line = ""
		r.Open = append(r.Open, plan.Open{About: "line", Reason: plan.ReasonRuntimeNotStated, Look: "the files of the project"})
	}
	switch d.IntN(6) {
	case 0:
		r.Change, r.TargetLine, r.TargetPublisher = plan.ChangeBuild, r.Line, "New Clay"
	case 1:
		r.TargetLine = ""
		r.Open = append(r.Open, plan.Open{About: "target_line", Reason: plan.ReasonRuntimeNotStated, Look: "the schedule"})
	}
	r.Upgrade = pick(d, "", plan.UpgradeEnded, plan.UpgradeWithinLimit, plan.UpgradeNeededByStep)
	if d.one(4) {
		r.Newest = &plan.RuntimeLine{Line: "13", End: "2035-01"}
	}
	if d.one(2) {
		r.Publisher, r.PublisherStatus = "Old Clay", d.status()
	}
	return r
}

func (d dice) status() string {
	return pick(d, plan.StatusSupported, plan.StatusEnding, plan.StatusEOL, plan.StatusUnknown)
}

func (d dice) withoutPlan(in plan.ProjectInput) plan.ProjectInput {
	about, reason := plan.AboutPlan, pick(d, plan.NoPlanProjectNotAudited, plan.NoPlanEvaluationUnsupported, plan.NoPlanRecommendationsNotComputed, plan.NoPlanDigestUnbalanced,
		plan.NoPlanNothingAffected, plan.NoPlanPinsWithoutOrder, plan.NoPlanNoStepFound, plan.NoPlanNotPlaced, plan.NoPlanEvidenceIncomplete)
	switch reason {
	case plan.NoPlanNotPlaced:
		about = plan.CheckUnits
	case plan.NoPlanNothingAffected, plan.NoPlanProjectNotAudited:
		in.Affected = count(0, plan.BasisEvaluated)
	}
	in.Plan, in.OptionA, in.NoPlan = plan.PlanInput{}, nil, &plan.Open{About: about, Reason: reason, Look: "the saved reasons of " + in.Dir}
	return in
}

// row spreads a number over the severities.
func (d dice) row(at string, sum int) plan.SeverityRow {
	r := plan.SeverityRow{At: at}
	for range sum {
		*r.Of(pick(d, plan.Severities...))++
	}
	return r
}

func (d dice) beside(p plan.Project) plan.Beside {
	b := fitting(plan.Project{})
	places, left := []string{}, map[string]int{}
	if p.Affected.Value != nil && *p.Affected.Value > 0 {
		b.Severity = append(b.Severity, d.row(plan.AtToday, *p.Affected.Value))
	}
	for _, end := range p.Ends {
		places = append(places, end.Place)
		if p.Affected.Value != nil && end.Cleared.Value != nil {
			left[end.Place] = *p.Affected.Value - *end.Cleared.Value
			if *p.Affected.Value > 0 {
				b.Severity = append(b.Severity, d.row(end.Place, left[end.Place]))
			}
		}
	}
	if len(places) == 2 {
		if both := min(left[places[0]], left[places[1]]); both > 0 && d.one(2) {
			both = 1 + d.IntN(both)
			b.StaysOpen = append(b.StaysOpen, d.staysOpen(both, places...))
			left[places[0]], left[places[1]] = left[places[0]]-both, left[places[1]]-both
		}
	}
	for _, place := range places {
		if left[place] > 0 {
			b.StaysOpen = append(b.StaysOpen, d.staysOpen(left[place], place))
		}
	}
	b.Exploited.List = pick(d, plan.ListRead, plan.ListNotRead)
	for i := range d.IntN(4) {
		e := plan.ExploitedEntry{ID: fmt.Sprintf("SLATE-%d", 70+i), URL: d.address(), Package: d.name(), Version: "2.0.0", At: []plan.StateAt{}}
		for _, place := range places {
			e.At = append(e.At, plan.StateAt{Place: place, State: pick(d, plan.ExploitedCleared, plan.ExploitedOpen, plan.ExploitedNotKnown)})
		}
		b.Exploited.Entries = append(b.Exploited.Entries, e)
	}
	notes := func(what string) []plan.Note {
		out := []plan.Note{}
		for _, text := range d.texts(what) {
			out = append(out, plan.Note{Code: "code", Text: text})
		}
		return out
	}
	b.Limits = pick(d, nil, &plan.PlannerLimits{State: plan.LimitsComplete, Reasons: []plan.Note{}}, &plan.PlannerLimits{State: plan.LimitsPartial, Reasons: notes("reason")})
	b.JudgedOn = pick(d, nil, &plan.JudgedOn{Name: "kiln", IsToday: pick(d, plan.IsTodayYes, plan.IsTodayNotKnown)}, &plan.JudgedOn{Name: pick(d, "kiln", "forge"), Line: ptr("7"), IsToday: pick(d, plan.IsTodayYes, plan.IsTodayYes, plan.IsTodayNo, plan.IsTodayNotKnown)})
	for _, r := range p.Runtimes {
		if d.one(2) {
			b.Support = append(b.Support, d.support(r.Name, ptr(r.ID)))
		}
	}
	if d.one(2) {
		b.Support = append(b.Support, d.support("wheel", nil))
	}
	b.ReleaseAge = plan.ReleaseAge{State: pick(d, plan.AgeApplied, plan.AgeNotApplied, plan.AgeNotKnown), Minutes: pick(d, nil, ptr(0), ptr(1), ptr(60), ptr(90), ptr(120)), Source: pick(d, nil, ptr(""), ptr("oven.toml")), PassedOver: []plan.PackageRelease{}, NewUnchecked: d.one(2)}
	for _, name := range d.texts("crust") {
		b.ReleaseAge.PassedOver = append(b.ReleaseAge.PassedOver, plan.PackageRelease{Package: name, Version: "9"})
	}
	b.Fit = notes("fact")
	some, releases := pick(d, 1, 2, 9), map[string]plan.TargetRelease{}
	for _, s := range p.Steps {
		if s.Kind != plan.KindRemove && !d.one(some) {
			release, known := releases[s.Name+s.Edits[0].Target]
			if !known {
				release = plan.TargetRelease{Package: s.Name, Version: s.Edits[0].Target, Published: pick(d, nil, ptr("2026-01-02T23:20:30+02:00")), URL: d.address()}
				releases[s.Name+s.Edits[0].Target] = release
			}
			release.Place, release.Step = s.Place, s.ID
			b.Targets = append(b.Targets, release)
		}
	}
	if p.NoPlan != nil && p.NoPlan.Reason == plan.NoPlanPinsWithoutOrder {
		b.Pins = append(b.Pins, plan.Pin{Package: "chisel", Today: "0.3", Fixed: "0.4"})
	}
	b.Checks = plan.Checks{Done: d.texts("done"), NotDone: d.texts("not-done")}
	return b
}

// name is that of a step, or one that no step has.
func (d dice) name() string { return pick(d, "bead-0", "bead-1", "bead-2", "old-shard") }

func (d dice) address() *string {
	return pick(d, nil, ptr("https://kiln.example/a"), ptr("http://kiln.example/a"))
}

func (d dice) staysOpen(n int, at ...string) plan.StaysOpen {
	e := plan.StaysOpen{Source: "left", Count: n, Severity: pick(d, plan.Severities...), PackagesMore: pick(d, 0, 0, 1, 3), AdvisoriesMore: pick(d, 0, 0, 1, 2),
		Packages: []plan.PackageCount{}, Advisories: []plan.Advisory{}, OpenAt: at,
		Reason: plan.Note{Code: "none", Text: pick(d, "", "No release clears it.")}, Way: plan.Way{Action: plan.WayNone, Text: pick(d, "", "Replace it.")}}
	for range 1 + d.IntN(2) {
		e.Packages = append(e.Packages, plan.PackageCount{Name: d.name(), Version: pick(d, "2.0.0", "2.0.0", "1.9"), Count: 1 + d.IntN(n)})
	}
	for _, id := range d.texts("CHALK") {
		e.Advisories = append(e.Advisories, plan.Advisory{ID: id, URL: d.address()})
	}
	return e
}

func (d dice) support(name string, runtime *string) plan.Support {
	line := func(at string) *plan.SupportLine {
		if d.one(4) {
			return nil
		}
		return &plan.SupportLine{Line: at, Status: d.status(), End: pick(d, nil, ptr("2031-05"), ptr("2026-06-30"))}
	}
	s := plan.Support{Runtime: runtime, Name: name, Today: line("7"), Suggested: line(pick(d, "7", "9")), Fallback: line(pick(d, "7", "8", "9")), DeclaredIn: d.texts("file"),
		ScheduleURL: d.address(), ScheduleRead: pick(d, nil, ptr("2026-01-01"))}
	var files []plan.InFile
	for _, file := range d.texts("loam") {
		files = append(files, plan.InFile{File: file, Text: pick(d, "6", "8.1")})
	}
	s.UpgradeMonths = pick(d, 0, 1, 6)
	switch {
	case s.Today == nil && len(files) > 1 && d.one(2):
		s.VersionFiles = files
	case s.Today == nil:
		s.NotUsable = files
	case d.one(2):
		s.StatedBy = &plan.StatedBy{Version: pick(d, "", "7.1.2"), File: pick(d, "", "loam.cfg"), Others: append([]plan.InFile{}, files...), OthersMore: pick(d, 0, 0, 3)}
	}
	if s.LowerBound = s.Today != nil && d.one(3); s.LowerBound && d.one(2) {
		s.NotUsable = files
	}
	return s
}
