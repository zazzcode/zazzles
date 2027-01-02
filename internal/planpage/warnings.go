package planpage

import (
	"cmp"
	"fmt"
	"slices"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// warning is one label of the closed set. Amber needs the owner's eye, the others inform.
type warning struct {
	Label string
	Amber bool
	Lines []line
}

// warnings gives the labels that apply, in the order of the set. A project without an ordered plan
// has only those that do not speak of a plan.
func (p *project) warnings() []warning {
	stated := func(label, text string, amber bool) func() (warning, bool) {
		return func() (warning, bool) { return warning{label, amber, []line{{Text: text}}}, true }
	}
	all := []func() (warning, bool){p.acrossLine, p.runtimeWarning, p.limits, p.installStops, p.apartFiles, stated(warnNotSeen, notSeenText, true), stated(warnTests, testsNotLooked, true),
		stated(warnAdvisories, p.newAdvisories(), true), p.aToB, p.forcedVersions, p.exploited, p.youngReleases, stated(warnSize, sizeNotKnown, false), p.otherVersions}
	if p.NoPlan != nil {
		all = []func() (warning, bool){p.runtimeWarning, p.limits, p.apartFiles, p.exploited}
	}
	var out []warning
	for _, find := range all {
		if w, ok := find(); ok {
			out = append(out, w)
		}
	}
	return out
}

// crossing lists the packages that move across a line as part of a step, apart from the package that the step itself
// takes out of its line. A package stands there once, with its first move. Each step in the details has all of its moves.
func crossing(steps []plan.Step) names {
	out, seen := names{Of: packageNoun}, map[string]bool{}
	for _, s := range steps {
		for _, m := range s.Moves {
			if m.Line == plan.LineLeaves && (s.Line != plan.LineLeaves || m.Name != s.Name) && !seen[m.Name] {
				seen[m.Name] = true
				out.Items = append(out.Items, fmt.Sprintf(moveByStep, moveText(m), code(s.Name)))
			}
		}
	}
	return out
}

func (p *project) acrossLine() (warning, bool) {
	w := warning{Label: warnAcross, Amber: true}
	if !p.VersionsStateLines {
		text := noStatedLines
		if p.set() != nil {
			text = p.setNoLines()
		}
		w.Lines = append(w.Lines, line{Text: text})
	}
	add := func(statement plural, says string, steps []plan.Step) {
		if n := len(steps); n > 0 {
			w.Lines = append(w.Lines, line{Text: statement.of(n, says, n), Names: p.namesOf(steps)})
		}
	}
	for _, part := range p.byPart(p.Steps) {
		ordinary, forced := split(slices.DeleteFunc(slices.Clone(part.steps), func(s plan.Step) bool { return s.Line != plan.LineLeaves }))
		add(stepsLeaveLine, part.says, ordinary)
		add(forcedLeaveLine, part.says, forced)
		if moved := crossing(part.steps); len(moved.Items) > 0 {
			n := len(moved.Items)
			w.Lines = append(w.Lines, line{Text: movesAcross.of(n, part.says, n), Names: moved})
		}
	}
	return w, len(w.Lines) > 0
}

// raised is how many projects have a planned raise of a runtime, and whether the file that states it is known for each.
type raised struct {
	parts int
	known bool
}

// raisedIn counts the raises by the name of the runtime. A project without a plan has none, and a change of the build keeps
// the line.
func raisedIn(r plan.Record) map[string]raised {
	out := map[string]raised{}
	for _, p := range r.Projects {
		of := map[string]bool{}
		for _, rt := range p.Runtimes {
			if p.NoPlan == nil && rt.Change == plan.ChangeRaise {
				by, before := out[rt.Name]
				by.known = (by.known || !before) && rt.StatedFile != ""
				if !of[rt.Name] {
					by.parts++
				}
				of[rt.Name], out[rt.Name] = true, by
			}
		}
	}
	return out
}

// runtimeWarning states each runtime: those that the plan changes, and those that it leaves.
func (p *project) runtimeWarning() (warning, bool) {
	w := warning{Label: warnRuntime}
	for _, r := range p.Runtimes {
		w.Amber = true
		move := fmt.Sprintf(runtimeChange, runtimeMove(r))
		if p.NoPlan != nil {
			move = fmt.Sprintf(runtimeInNoPlan, runtimeMove(r))
		}
		w.Lines = append(append(w.Lines, line{Text: move}), p.runtimeLines(r)...)
		if by := p.raising[r.Name]; p.NoPlan == nil && by.parts > 1 && r.Change == plan.ChangeRaise {
			statement := runtimeRaisedByParts
			if by.known {
				statement = runtimeRaisedKnown
			}
			w.Lines = append(w.Lines, line{Text: fmt.Sprintf(statement, by.parts)})
		}
	}
	if p.Beside != nil {
		for _, s := range p.Beside.Support {
			if s.Runtime == nil {
				w.Amber = w.Amber || s.Today == nil || s.Today.Status != plan.StatusSupported
				w.Lines = append(w.Lines, line{Text: cmp.Or(p.noUpgrade(s), fmt.Sprintf(runtimeNoMove, runtimeName(s.Name)))})
				w.Lines = append(w.Lines, p.supportLines(s)...)
			}
		}
	}
	return w, len(w.Lines) > 0
}

// noUpgrade says why the plan has no upgrade of a runtime, and nothing for a supported one.
func (p *project) noUpgrade(s plan.Support) string {
	if s.UpgradeMonths > 0 && s.Today != nil && s.Today.Status == plan.StatusEnding && s.Today.End != nil {
		line := fmt.Sprintf(runtimeLine, runtimeName(s.Name), code(s.Today.Line))
		return sentences(fmt.Sprintf(mergeSupported, line, *s.Today.End), plan.NoUpgradeYet(s.UpgradeMonths, *s.Today.End))
	}
	today := plan.StatusUnknown
	if s.Today != nil {
		today = s.Today.Status
	}
	return plan.NoUpgrade(today, s.Suggested != nil, p.NoPlan != nil && p.NoPlan.Reason == plan.NoPlanPinsWithoutOrder)
}

// runtimeLines says what the record knows of a planned change of a runtime.
func (p *project) runtimeLines(r plan.Runtime) []line {
	var out []line
	if r.Change == plan.ChangeBuild {
		text := runtimeKeepsLine
		if r.Line != "" {
			text = fmt.Sprintf(runtimeKeepsLineOf, code(r.Line), runtimeName(r.Name), p.status(r.LineStatus))
		}
		out = append(out, line{Text: text})
	}
	supported := false
	if p.Beside != nil {
		for _, s := range p.Beside.Support {
			if s.Runtime != nil && *s.Runtime == r.ID {
				supported = true
				out = append(out, p.supportLines(s)...)
			}
		}
	}
	if !supported && r.Change != plan.ChangeBuild {
		if r.Line != "" {
			out = append(out, line{Text: fmt.Sprintf(runtimeToday, code(r.Line), p.status(r.LineStatus))})
		}
		missing := p.besideMissing()
		if missing == nil {
			missing = &line{Text: notKnown}
		}
		out = append(out, line{Text: fmt.Sprintf(runtimeEndNotKnown, lowerNot(missing.Text)), Look: missing.Look})
	}
	if r.Publisher != "" {
		out = append(out, line{Text: fmt.Sprintf(runtimeBuildToday, r.Publisher, p.status(r.PublisherStatus))})
	}
	if r.TargetPublisher != "" {
		out = append(out, line{Text: fmt.Sprintf(runtimeBuildNew, r.TargetPublisher)})
	}
	for _, o := range r.Open {
		out = append(out, p.open(o))
	}
	return out
}

func (p *project) status(word string) string { return say(p.words, setStatus, statusWords, word) }

// raises reports whether the plan has the upgrade of a runtime to another line.
func (p *project) raises(s plan.Support) bool {
	return s.Runtime != nil && p.runtime(*s.Runtime).Change == plan.ChangeRaise
}

func (p *project) supportLines(s plan.Support) []line {
	var out []line
	add := func(label string, at *plan.SupportLine) {
		if at == nil {
			return
		}
		end := notKnownInText
		if at.End != nil {
			end = *at.End
		}
		out = append(out, line{Text: fmt.Sprintf(supportOfLine, label, code(at.Line), p.status(at.Status), end)})
	}
	if s.LowerBound {
		add(supportLowest, s.Today)
	} else {
		add(supportToday, s.Today)
	}
	if at := s.Suggested; at != nil && !p.raises(s) {
		// Nothing is suggested where no upgrade is planned. The line is a fact for later.
		if s.Today == nil || s.Today.Line != at.Line {
			end := ""
			if at.End != nil {
				end = *at.End
			}
			out = append(out, line{Text: plan.NextLine(code(at.Line), end, s.Today != nil, at.Status == plan.StatusSupported)})
		}
	} else {
		add(supportSuggested, at)
	}
	if f := s.Fallback; f != nil && (s.Today == nil || s.Today.Line != f.Line) && (s.Suggested == nil || s.Suggested.Line != f.Line) {
		add(supportFallback, f)
	}
	var said []string
	if s.Today == nil && s.Runtime == nil {
		said = append(said, fmt.Sprintf(supportNoToday, runtimeName(s.Name)))
	}
	if n := len(s.DeclaredIn); n > 0 {
		said = append(said, filesName.of(n, n, runtimeName(s.Name)))
	}
	if len(said) > 0 {
		out = append(out, line{Text: sentences(said...), Names: names{fileNoun, codes(s.DeclaredIn)}})
	}
	for _, text := range statedText(s) {
		out = append(out, line{Text: text})
	}
	return out
}

func (p *project) limits() (warning, bool) {
	w := warning{Label: warnLimits, Amber: true}
	if p.Beside != nil && p.Beside.Limits != nil && p.Beside.Limits.State == plan.LimitsPartial {
		var reasons []string
		for _, r := range p.Beside.Limits.Reasons {
			reasons = append(reasons, r.Text)
		}
		text, withReasons := limitsPartial, limitsPartialReasons
		if p.set() != nil { // Its search has its own answer.
			text, withReasons = setLimits, setLimitsReasons
		}
		if len(reasons) > 0 {
			text = withReasons
		}
		w.Lines = append(w.Lines, line{Text: text, Names: names{reasonNoun, reasons}})
	}
	for _, o := range p.Open {
		if o.About == aboutStaysOpen { // the list says it
			continue
		}
		w.Lines = append(w.Lines, p.open(o))
	}
	return w, len(w.Lines) > 0
}

func (p *project) aToB() (warning, bool) {
	return warning{Label: warnAToB, Amber: true, Lines: []line{{Text: aToBNotChecked}}},
		p.Shape == plan.ShapeFork
}

func (p *project) forcedVersions() (warning, bool) {
	w := warning{Label: warnForced, Amber: true}
	_, all := split(p.Steps)
	for _, part := range p.byPart(all) {
		w.Lines = append(w.Lines, line{Text: forcedAre.of(len(part.steps), part.says, len(part.steps)), Names: stepNames(part.steps)})
		if credit := p.part(part.place).ForcedClears; credit.Value != nil {
			w.Lines = append(w.Lines, line{Text: fmt.Sprintf(creditOfForced, themAll.of(len(part.steps)), p.noun.count(*credit.Value))})
		} else {
			w.Lines = append(w.Lines, p.open(*credit.Open))
		}
	}
	return w, len(w.Lines) > 0
}

type alarm struct {
	Package  string
	Advisory ref
	Fix      string
}

// alarms names each installed version of which an advisory is known to be exploited, and what the plan does
// with it. A step is named as the fix only when it is the one step that moves that version.
func (p *project) alarms() []alarm {
	if p.Beside == nil {
		return nil
	}
	var out []alarm
	for _, e := range p.Beside.Exploited.Entries {
		a := alarm{Package: code(e.Package + " " + e.Version), Advisory: linked(code(e.ID), e.URL)}
		if p.NoPlan == nil {
			a.Fix = p.fixOf(e)
		}
		out = append(out, a)
	}
	return out
}

func (p *project) fixOf(e plan.ExploitedEntry) string {
	is := func(state string) bool {
		return len(e.At) > 0 && !slices.ContainsFunc(e.At, func(at plan.StateAt) bool { return at.State != state })
	}
	switch {
	case is(plan.ExploitedOpen) && p.Shape == plan.ShapeFork:
		return exploitedStaysBoth
	case is(plan.ExploitedOpen):
		return exploitedStays
	case is(plan.ExploitedCleared) && p.Shape == plan.ShapeFork:
		return p.mayMiss(exploitedFixedBoth, plan.PlaceOptionA, plan.PlaceOptionB)
	case is(plan.ExploitedCleared):
	case len(e.At) > 1:
		var at, fixed []string
		for _, s := range e.At {
			at = append(at, fmt.Sprintf(exploitedAt, capital(p.stopName(s.Place)), say(p.words, setState, exploitedWords, s.State)))
			if s.State == plan.ExploitedCleared {
				fixed = append(fixed, s.Place)
			}
		}
		return p.mayMiss(sentences(at...), fixed...)
	default:
		return exploitedNoState
	}
	var by []plan.Step
	var move string
	for _, s := range p.Steps {
		for _, m := range s.Moves {
			if m.Name == e.Package && m.From == e.Version && m.To != "" {
				by, move = append(by, s), fmt.Sprintf(moveFromTo, code(m.Name), code(m.From), code(m.To))
			}
		}
	}
	if len(by) != 1 || !p.phases() || by[0].Place == plan.PlaceOptionA { // the way to Phase 2 leaves out what is there
		fixed := exploitedFixed
		if p.canBeRefused() {
			fixed = setFixesIt
		}
		return p.mayMiss(fixed, p.Ends[len(p.Ends)-1].Place)
	}
	return p.mayMiss(fmt.Sprintf(exploitedFixIn, p.stopName(by[0].Place), move), by[0].Place)
}

func (p *project) exploited() (warning, bool) {
	w := warning{Label: warnExploited}
	if missing := p.besideMissing(); missing != nil {
		return warning{Label: w.Label, Lines: []line{*missing}}, p.NoPlan == nil
	}
	e := p.Beside.Exploited
	var notKnown []string
	for _, entry := range e.Entries {
		w.Amber = true
		var at []string
		is := func(state string) bool {
			return slices.ContainsFunc(entry.At, func(at plan.StateAt) bool { return at.State == state })
		}
		for _, state := range entry.At {
			at = append(at, fmt.Sprintf(exploitedAfter, p.stopName(state.Place), say(p.words, setState, exploitedWords, state.State)))
		}
		installed := code(entry.Package + " " + entry.Version)
		text := fmt.Sprintf(exploitedEntry, installed)
		if len(at) > 0 {
			text = fmt.Sprintf(exploitedStates, installed, inGroups(at))
		}
		w.Lines = append(w.Lines, line{Text: text, Links: []ref{linked(code(entry.ID), entry.URL)}})
		if is(plan.ExploitedNotKnown) && !slices.Contains(notKnown, entry.Package) {
			notKnown = append(notKnown, entry.Package)
		}
		if is(plan.ExploitedOpen) && !p.staysOpenAs(entry.Package, entry.Version) {
			w.Lines = append(w.Lines, line{Text: exploitedOtherName})
		}
	}
	if len(notKnown) > 0 {
		look := p.staysOpenLook()
		if look == "" {
			look = fmt.Sprintf(dependencyRowsOf, listed(notKnown))
		}
		w.Lines = append(w.Lines, line{Text: exploitedNotKnown, Look: look})
	}
	if len(e.Entries) > 0 && p.phases() && p.end(plan.PlaceOptionA) == nil {
		w.Lines = append(w.Lines, line{Text: exploitedPhaseOpen})
	}
	affected := p.Affected.Value == nil || *p.Affected.Value > 0
	switch {
	case e.List == plan.ListNotRead:
		w.Amber = true
		w.Lines = append(w.Lines, line{Text: listNotWhole})
		return w, p.NoPlan == nil || affected || len(e.Entries) > 0
	case len(e.Entries) == 0:
		w.Lines = []line{{Text: exploitedNoneListed}}
		return w, p.NoPlan == nil
	}
	return w, true
}

func (p *project) youngReleases() (warning, bool) {
	w := warning{Label: warnYoung}
	if missing := p.besideMissing(); missing != nil {
		w.Lines = []line{*missing}
		return w, true
	}
	age := p.Beside.ReleaseAge
	if text := p.setAge(age); text != "" {
		return warning{w.Label, true, []line{{Text: text}}}, true
	}
	switch age.State {
	case plan.AgeNotApplied:
		w.Amber = true
		w.Lines = append(w.Lines, line{Text: ageNotApplied})
	case plan.AgeNotKnown:
		w.Amber = true
		w.Lines = append(w.Lines, line{Text: ageNotKnown, Look: fmt.Sprintf(releaseAgeOf, projectAt(p.Dir))})
	default:
		text := fmt.Sprintf(ageMinimumOpen, orNotKnown(age.Source))
		if age.Minutes != nil {
			text = fmt.Sprintf(ageMinimum, minutes(*age.Minutes), orNotKnown(age.Source))
		}
		w.Lines = append(w.Lines, line{Text: text})
	}
	var passed []string
	for _, r := range age.PassedOver {
		passed = append(passed, code(r.Package+" "+r.Version))
	}
	switch {
	case len(passed) > 0:
		w.Amber = true
		w.Lines = append(w.Lines, line{Text: agePassedOver.of(len(passed), len(passed)), Names: names{releaseNoun, passed}})
	case age.State == plan.AgeApplied:
		w.Lines = append(w.Lines, line{Text: ageNonePassed})
	}
	if age.NewUnchecked {
		w.Amber = true
		w.Lines = append(w.Lines, line{Text: ageNewOpen})
	}
	return w, true
}

func minutes(n int) string {
	text := minuteNoun.count(n)
	if n >= 60 && n%60 == 0 {
		text = fmt.Sprintf(ageHours, text, hourNoun.count(n/60))
	}
	return text
}

func (p *project) otherVersions() (warning, bool) {
	w := warning{Label: warnVersions, Amber: true}
	for _, part := range p.byPart(p.Steps) {
		accepted, notKnown := 0, 0
		for _, s := range part.steps {
			switch s.Forced {
			case plan.ForcedYes:
				accepted++
			case plan.ForcedNotKnown:
				notKnown++
			}
		}
		if accepted > 0 {
			w.Lines = append(w.Lines, line{Text: forcedNotAsked.of(accepted, part.says, accepted)})
		}
		if notKnown > 0 {
			w.Lines = append(w.Lines, line{Text: forcedUnread.of(notKnown, part.says, notKnown)})
		}
	}
	if p.Beside != nil && len(p.Beside.Fit) > 0 {
		var facts []string
		for _, n := range p.Beside.Fit {
			facts = append(facts, n.Text)
		}
		w.Lines = append(w.Lines, line{Text: versionsDoNotFit, Names: names{factNoun, facts}})
	}
	return w, len(w.Lines) > 0
}
