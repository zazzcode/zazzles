package planpage

import (
	"fmt"
	"slices"
	"strings"
	"time"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// pathView leads from today to the end of the plan. A fork ends in two columns.
type pathView struct {
	Items []pathItem
	Split []pathColumn
}

type pathColumn struct {
	Side  string // the class of its option, when the owner can choose one
	Items []pathItem
}

// pathItem is one place of the path: a mark such as "Today: 58 open", the name of a phase, or a step.
type pathItem struct {
	Class      string
	Dot, Phase string
	Step       *pathStep
	Choice     *choiceView
	LeftOut    *leftOutView // beside the name of an option
}

type pathStep struct {
	Number string // "Step 3"
	Title  string
	Tag    string // that the step is recommended
	Notes  []string
	Ask    *askView
	Boxes  []box
}

// box is one planned pull request.
type box struct {
	Name, Tests string
	Order       orderView
	What        names
	Lines       []string
	State       string    // of a planned pull request that was not begun
	Made        *madeView // what became of it, nil when it was not begun
	Drawn       string    // after the work, what the list of pull requests said of it when the page was drawn
	There       *ref      // on the page of a plan, the box of another project that shows the state of this pull request
}

// askView is a decision: whether it is still to be made, the trade, and what follows from each answer, "" when no pull
// request was made.
type askView struct{ ID, Label, Trade, Merge, Close string }

func (p *project) path() pathView {
	today := dotTodayOpen
	if p.Affected.Value != nil {
		today = fmt.Sprintf(dotToday, *p.Affected.Value)
	}
	v := pathView{Items: []pathItem{{Dot: today}}}
	columns := p.columns()
	switch {
	case p.Shape == plan.ShapeFork:
		v.Items = append(append(v.Items, p.stretch("a", columns[0])...), p.split())
		for i, places := range columns[1:] {
			class := placeClass(places[0])
			head, column := pathItem{Class: class, Phase: p.heading(places[0], plan.PlaceCommon, places[0])}, pathColumn{}
			if p.choosing() {
				head.LeftOut, column.Side = p.leftOut(places[0], columns[2-i][0]), class
			}
			column.Items = append(append([]pathItem{head}, p.stretch(class, places)...), pathItem{Class: class, Dot: p.endAt(p.stopName(places[0]), places[0])})
			v.Split = append(v.Split, column)
		}
	case p.phases():
		stop := dotStop
		if text := p.firstText(); text == stepNoFix {
			stop = fmt.Sprintf(dotStopNoFix, phaseOne)
		} else if text != "" {
			stop = p.planned(fmt.Sprintf(dotStopFixed, p.withDoubt(text, plan.PlaceOptionA)), plan.PlaceOptionA)
		}
		v.Items = slices.Concat(v.Items, []pathItem{{Class: "a", Phase: p.heading(plan.PlaceOptionA, columns[0]...)}}, p.stretch("a", columns[0]),
			[]pathItem{{Class: "a", Dot: stop}, {Class: "b", Phase: p.heading(plan.PlaceOptionB, plan.PlaceOptionB)}}, p.stretch("b", columns[1]),
			[]pathItem{{Class: "b", Dot: p.endAt(thePlan, plan.PlaceOptionB)}})
	default:
		class := "a"
		if p.major() {
			class = "b"
		}
		v.Items = append(append(v.Items, p.stretch(class, columns[0])...), pathItem{Class: class, Dot: p.endAt(thePlan, p.Ends[len(p.Ends)-1].Place)})
	}
	return v
}

// endAt is the mark at an end, with what is fixed there.
func (p *project) endAt(name, place string) string {
	if end := p.end(place); end != nil && end.Cleared.Value != nil {
		statement := dotEndFixed
		if p.requests != nil {
			statement = dotEndPlanned
		}
		return p.planned(p.ifAccepted(p.withDoubt(fmt.Sprintf(statement, name, p.ofToday(*end.Cleared.Value)), place)), place)
	}
	return fmt.Sprintf(dotEnd, name)
}

// stretch draws the steps of some places.
func (p *project) stretch(class string, places []string) []pathItem {
	var out []pathItem
	for _, g := range p.groupsIn(places...) {
		tone := class
		if g.first().Kind == plan.UnitTests {
			tone = ""
		}
		out = append(out, pathItem{Class: tone, Step: p.pathStep(g)})
	}
	return out
}

func (p *project) pathStep(g *group) *pathStep {
	s := &pathStep{Number: fmt.Sprintf(stepNumber, g.number), Title: g.title, Notes: p.notes(g), Ask: p.askOf(g)}
	if u := g.first(); u.Kind == plan.UnitRuntime && !p.decided(g.units) {
		if r := p.runtime(u.Runtime); p.lowerBound(r) {
			s.Notes = append([]string{fmt.Sprintf(runtimeFindFirst, runtimeName(r.Name), code(evidenceOption))}, s.Notes...)
		} else if p.dueEnd(r) != "" {
			s.Tag = stepRecommended
		}
	}
	for _, u := range g.units {
		s.Boxes = append(s.Boxes, p.box(u))
	}
	return s
}

// notes says what a step fixes, why it stands where it does, and what stands on it.
func (p *project) notes(g *group) []string {
	var out []string
	if n := p.stepFixes(p.stepsOf(g)); n != nil {
		out = append(out, p.fixesOf(*n, g.first().Place))
	}
	switch u := g.first(); {
	case u.Kind == plan.UnitRuntime:
		if due := p.dueNote(p.runtime(u.Runtime)); due != "" {
			out = append(out, due)
		} else if end := p.supportEnd(u.Runtime); end != "" && len(p.at(u).above()) == 0 {
			out = append(out, fmt.Sprintf(supportSaid, capital(end)))
		}
		if p.set() == nil || len(p.at(u).above()) > 0 { // Else the set comes first.
			out = append(out, runtimeIsEarly)
		}
		out = slices.Concat(out, p.whyOneRuntime(u), p.whatIsAbove(g))
	case g.forced() || p.upgrades(u):
		out = slices.Concat(out, p.whyStacked(g), p.whatIsAbove(g))
	case !p.trunk(u) && !p.trunk(p.unit(u.Parent)):
		out = append(out, p.whyStacked(g)...)
	}
	if p.leftOutLater(g) {
		out = append(out, onlyIfYouStop)
	}
	return out
}

func (p *project) fixesOf(n int, place string) string {
	if n == 0 {
		return stepNoFix
	}
	return fmt.Sprintf(shareSaid, capital(p.shareOf(n, place)))
}

// inSentence gives the name of a pull request as it stands inside a sentence. An option keeps its capital.
func inSentence(name string) string {
	if strings.HasPrefix(name, optionA) || strings.HasPrefix(name, optionB) {
		return name
	}
	return lowerFirst(name)
}

// stepFixes adds the credits of those steps that count at the end against which their share is set. It is nil when no
// step counts there, when a credit is not known, or when the credits do not add up to the ends.
func (p *project) stepFixes(steps []plan.Step) *int {
	if p.Shape != plan.ShapeFork {
		last := p.Ends[len(p.Ends)-1].Place
		steps = slices.DeleteFunc(slices.Clone(steps), func(s plan.Step) bool { return s.Place != plan.PlaceCommon && s.Place != last })
	} else if slices.ContainsFunc(steps, func(s plan.Step) bool { return s.Place != steps[0].Place }) {
		return nil // no end has steps of both options
	}
	if len(steps) == 0 || !p.creditsHold() {
		return nil
	}
	return added(steps).Value
}

// supportToday gives the support of a runtime that the plan changes, nil when the end of its line of today is not known.
func (p *project) supportToday(id string) *plan.Support {
	if p.Beside == nil {
		return nil
	}
	for _, s := range p.Beside.Support {
		if s.Runtime != nil && *s.Runtime == id && s.Today != nil && s.Today.End != nil {
			return &s
		}
	}
	return nil
}

// lowerBound says that the version which a change of a runtime replaces is only the lowest that the project allows.
func (p *project) lowerBound(r plan.Runtime) bool {
	return p.Beside != nil && r.Change == plan.ChangeRaise && slices.ContainsFunc(p.Beside.Support, func(s plan.Support) bool {
		return s.Runtime != nil && *s.Runtime == r.ID && s.LowerBound
	})
}

// supportEnd says until when the runtime of today is supported.
func (p *project) supportEnd(id string) string {
	s := p.supportToday(id)
	if s == nil {
		return ""
	}
	statement := supportEndsOn
	if s.Today.Status == plan.StatusEOL {
		statement = supportEndedOn
	}
	return fmt.Sprintf(statement, runtimeName(s.Name), code(s.Today.Line), *s.Today.End)
}

// dueEnd says until when the runtime of today is supported, when that is why the plan changes it, and else "". A record
// of an older build does not say why.
func (p *project) dueEnd(r plan.Runtime) string {
	if r.Change == plan.ChangeBuild || r.Upgrade != plan.UpgradeEnded && r.Upgrade != plan.UpgradeWithinLimit {
		return ""
	}
	return p.supportEnd(r.ID)
}

// dueNote is the sentence of dueEnd. For a line that is still supported it says how many months are left.
func (p *project) dueNote(r plan.Runtime) string {
	end := p.dueEnd(r)
	if end == "" {
		return ""
	}
	if today := p.supportToday(r.ID).Today; today.Status != plan.StatusEOL {
		if n := p.monthsTo(*today.End); n > 0 {
			return supportEndsIn.of(n, capital(end), n)
		}
	}
	return fmt.Sprintf(supportSaid, capital(end))
}

// monthsTo counts the whole months from the day on which Audit looked to an end of support, as the rule for the upgrade
// does: an end that is known by its month is the first day, and a shorter month ends with its last day. It gives 0 for
// less than a month, and when a day is not known.
func (p *project) monthsTo(end string) int {
	from, err := time.Parse(time.RFC3339, p.looked)
	to, wrong := time.Parse(time.DateOnly, end)
	if wrong != nil {
		to, wrong = time.Parse("2006-01", end)
	}
	if err != nil || wrong != nil {
		return 0
	}
	from = from.UTC()
	months := (to.Year()-from.Year())*12 + int(to.Month()-from.Month())
	if last := time.Date(to.Year(), to.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day(); to.Day() < min(from.Day(), last) {
		months--
	}
	return max(0, months)
}

func (p *project) box(u plan.Unit) box {
	b := box{Name: p.names[u.ID], Order: p.orderOf(u), Tests: testsExisting, State: statePlanned}
	steps := p.stepsOfUnit(u)
	switch u.Kind {
	case plan.UnitTests:
		b.Tests, b.Lines = testsFirst, []string{boxTests}
	case plan.UnitRuntime:
		b.Tests, b.Lines = testsPerhaps, []string{runtimeMove(p.runtime(u.Runtime))}
	case plan.UnitForced:
		b.Tests, b.What = testsNew, stepNames(steps)
		for _, s := range steps {
			b.Lines = append(append(b.Lines, versionsOf(s)...), p.asksOf(s)...)
			if s.Forced == plan.ForcedNotKnown {
				b.Lines = append(b.Lines, boxAcceptsUnread)
			}
		}
	default:
		b.What = p.namesOf(steps)
		if slices.ContainsFunc(steps, func(s plan.Step) bool { return s.Line == plan.LineLeaves || lineNotKnown(s) }) {
			b.Tests = testsPerhaps
		}
		if u.Kind == plan.UnitSteps && len(steps) == 1 {
			b.Lines = ownMoves(steps[0])
		}
		if u.Kind == plan.UnitSteps && p.set() != nil {
			b.Lines = append(b.Lines, p.setLines(steps)...)
		}
	}
	p.made(&b, u)
	if s := p.at(u); s.in != p {
		b.There = p.stateOfShared(s)
	} else {
		b.Drawn = p.drawn(u)
	}
	return b
}

// asksOf names each library that asks for another version than a step forces, with what it asks for.
func (p *project) asksOf(s plan.Step) []string {
	if p.Beside == nil {
		return nil
	}
	var libraries []string
	ranges := map[string][]string{}
	for _, a := range p.Beside.AskedBy {
		if a.Place == s.Place && a.Step == s.ID {
			libraries = append(libraries, a.Library)
			ranges[a.Library] = append(ranges[a.Library], code(a.Range))
		}
	}
	var out []string
	for _, library := range distinct(libraries) {
		out = append(out, fmt.Sprintf(asksFor, code(library), listed(distinct(ranges[library]))))
	}
	return out
}

// versionsOf says from which version to which a forced version goes, or else what it writes.
func versionsOf(s plan.Step) []string {
	if out := ownMoves(s); len(out) > 0 {
		return out
	}
	return editTexts(s.Edits)
}

// ownMoves says from which version to which a step moves the package of its own name.
func ownMoves(s plan.Step) []string {
	var out []string
	for _, m := range s.Moves {
		if m.Name == s.Name && m.From != "" && m.To != "" {
			out = append(out, fmt.Sprintf(versionMove, code(m.From), code(m.To)))
		}
	}
	return out
}

// askOf gives the decision of a step: forced versions, or a change of a runtime.
func (p *project) askOf(g *group) *askView {
	if g.ask == "" {
		return nil
	}
	a := p.askRuntime
	if g.forced() {
		a = p.askForced
	}
	v := a(g)
	v.ID, v.Label = g.ask, p.askLabel(g.units)
	if !slices.ContainsFunc(g.units, func(u plan.Unit) bool { return p.stateOf(u) != plan.WorkNotMade }) {
		v.Merge, v.Close = "", "" // there is nothing to merge or to close
	}
	return v
}

func (p *project) askForced(g *group) *askView {
	a, steps := &askView{Trade: tradeOfUnread}, p.stepsOf(g)
	if slices.ContainsFunc(steps, func(s plan.Step) bool { return s.Forced == plan.ForcedYes }) {
		a.Trade = tradeOfForced
	}
	var own []string
	for _, s := range steps {
		for _, m := range s.Moves {
			if m.Own {
				own = append(own, moveSaid(m))
			}
		}
	}
	if len(own) > 0 {
		a.Trade = sentences(a.Trade, fmt.Sprintf(ownUpgrade, listed(own)))
	}
	if a.Merge, a.Close = forcedAnswers(steps); slices.ContainsFunc(g.units, p.notPassed) {
		a.Merge = mergeForcedTested
	}
	alone := true // no pull request of another step has to be closed too
	for _, u := range g.units {
		falls := p.closing(u)
		for _, above := range p.at(u).above() {
			alone = alone && slices.ContainsFunc(g.units, func(u plan.Unit) bool { return p.at(u) == above })
			words := buildWithout
			if falls[above].close {
				words = closeTogether
			}
			a.Close = sentences(a.Close, fmt.Sprintf(words, inSentence(p.names[u.ID]), inSentence(p.names[above.id])))
		}
	}
	if n := p.stepFixes(steps); alone && n != nil && *n > 0 && len(g.units) > 1 {
		a.Close = sentences(a.Close, closeAllForced.of(*n, p.shareOf(*n, steps[0].Place)))
	}
	return a
}

// unconfirmed says whether the credit of a step holds only after a look at what is installed.
func unconfirmed(s plan.Step) bool {
	return slices.ContainsFunc(s.Open, func(o plan.Open) bool { return o.Reason == plan.ReasonClearsUnconfirmed })
}

// forcedAnswers says what follows from a merge of forced versions and from closing them, by what each one fixes: something,
// nothing, or nobody knows.
func forcedAnswers(steps []plan.Step) (merge, closed string) {
	fixes, nothing := 0, 0
	for _, s := range steps {
		switch n := s.Clears.Value; {
		case n == nil:
		case *n == 0:
			nothing++
		case !unconfirmed(s):
			fixes++
		}
	}
	switch {
	case fixes == len(steps):
		return mergeForced, closeForced
	case nothing == len(steps):
		return mergeForcedNoFix, closeForcedNoFix
	case fixes+nothing == 0:
		return mergeForcedOpen, closeForcedOpen
	}
	return mergeForcedSome, closeForcedOpen
}

func (p *project) askRuntime(g *group) *askView {
	r := p.runtime(g.first().Runtime)
	to := runtimeTo(r)
	a := &askView{Trade: fmt.Sprintf(tradeOfRuntime, to), Merge: fmt.Sprintf(mergeRuntime, to)}
	if end := p.supportOf(r); end != "" {
		a.Merge = fmt.Sprintf(mergeSupported, to, end)
		if r.Newest != nil {
			a.Merge = sentences(a.Merge, fmt.Sprintf(mergeNewest, fmt.Sprintf(runtimeLine, runtimeName(r.Name), code(r.Newest.Line)), r.Newest.End))
		}
	}
	falls := p.closing(g.first())
	a.Close = p.leftWithout(g.first())
	again := len(falls)
	for _, of := range append([]*project{p}, p.others()...) {
		closed := slices.DeleteFunc(p.stacked(), func(s spot) bool { return s.in != of || !falls[s].close })
		if len(closed) == 0 {
			if of == p {
				a.Close = sentences(a.Close, p.countedOn(r))
			}
			continue
		}
		again -= len(closed)
		var waiting []plan.Step
		for _, s := range closed {
			waiting = append(waiting, of.stepsOfUnit(of.unit(s.id))...)
		}
		needs := distinct(stepNames(slices.DeleteFunc(slices.Clone(waiting), func(s plan.Step) bool { return s.Runtime.State != plan.RuntimeNeeded })).Items)
		a.Close = sentences(a.Close, closeRuntime.of(len(needs), p.shortly(closed), someNames(needs)))
		if n := of.stepFixes(waiting); n != nil && *n > 0 {
			missing := capital(of.shareOf(*n, waiting[0].Place))
			if of != p {
				missing = fmt.Sprintf(shareElsewhere, missing, of.called)
			}
			a.Close = sentences(a.Close, closeMissing.of(*n, missing))
		}
	}
	if again > 0 {
		a.Close = sentences(a.Close, buildAbove)
	}
	return a
}

// supportOf gives the day until which the new line of a runtime gets fixes, "" when it is not saved.
func (p *project) supportOf(r plan.Runtime) string {
	if p.Beside == nil || r.TargetLine == "" {
		return ""
	}
	for _, s := range p.Beside.Support {
		if s.Runtime != nil && *s.Runtime == r.ID && s.Suggested != nil && s.Suggested.Line == r.TargetLine && s.Suggested.End != nil {
			return *s.Suggested.End
		}
	}
	return ""
}

// stayOn says what stays when the change of a runtime is closed, and until when that gets fixes.
func (p *project) stayOn(r plan.Runtime) string {
	name := runtimeName(r.Name)
	if r.Change == plan.ChangeBuild {
		return fmt.Sprintf(stayOnBuild, name)
	}
	if r.Line == "" || p.lowerBound(r) {
		return fmt.Sprintf(stayOnToday, name)
	}
	if p.Beside != nil {
		for _, s := range p.Beside.Support {
			if s.Runtime != nil && *s.Runtime == r.ID && s.Today != nil && s.Today.Line == r.Line && s.Today.End != nil {
				return fmt.Sprintf(stayOnUntil, name, code(r.Line), *s.Today.End)
			}
		}
	}
	return fmt.Sprintf(stayOnLine, name, code(r.Line))
}

// countedOn says that the counts of the page were worked out on the new runtime, when they were.
func (p *project) countedOn(r plan.Runtime) string {
	if p.Beside == nil || p.Beside.JudgedOn == nil {
		return ""
	}
	on := p.Beside.JudgedOn
	if on.Name != r.Name || on.Line == nil || on.IsToday == plan.IsTodayYes {
		return ""
	}
	statement := countsOnNew
	if on.IsToday == plan.IsTodayNotKnown {
		statement = countsOnNewNoToday
	}
	return fmt.Sprintf(statement, runtimeName(on.Name), code(*on.Line))
}

// barView is the plan as one bar: what each phase fixes, and what stays open. The cards have the same
// numbers as text.
type barView struct {
	Name   string
	Pieces []barPiece
}

type barPiece struct {
	Class, Text string // no text where it does not fit
	X, Width    int
	Middle      int
}

// The measures of the bar, in the units of its drawing.
const (
	barWidth = 1000
	letter   = 8
)

// bar draws the counts, when each of them is known.
func (p *project) bars() []*barView {
	var out []*barView
	switch {
	case p.Shape == plan.ShapeFork:
		for _, place := range []string{plan.PlaceOptionA, plan.PlaceOptionB} {
			out = append(out, p.bar(p.end(place).Cleared.Value, barShare{placeClass(place), p.stopName(place), p.end(place).Cleared.Value}))
		}
	case p.phases():
		first, _ := p.firstPhase()
		all := p.Ends[len(p.Ends)-1].Cleared.Value
		out = append(out, p.bar(all, barShare{"a", phaseOne, first}, barShare{"b", phaseTwo, more(first, all)}))
	default:
		all, class := p.Ends[len(p.Ends)-1].Cleared.Value, "a"
		if p.major() {
			class = "b"
		}
		fixed := barFixed
		switch {
		case p.requests != nil:
			fixed = barPlanned
		case p.canBeRefused():
			fixed = setBarFixed
		}
		out = append(out, p.bar(all, barShare{class, fixed, all}))
	}
	if slices.Contains(out, nil) { // one bar of two compares nothing
		return nil
	}
	return out
}

type barShare struct {
	class, text string
	n           *int
}

// bar draws what is fixed and what stays open, or nothing when a count is not known.
func (p *project) bar(fixed *int, shares ...barShare) *barView {
	if fixed == nil || !p.comparable(*fixed) || *p.Affected.Value == 0 || slices.ContainsFunc(shares, func(s barShare) bool { return s.n == nil }) {
		return nil
	}
	total := *p.Affected.Value
	open := total - *fixed
	v, x, said := &barView{}, 0, []string{}
	for _, s := range append(shares, barShare{"open", barOpen, &open}) {
		if *s.n == 0 {
			continue
		}
		width := max(2, *s.n*barWidth/total)
		text := fmt.Sprintf(barPart, *s.n, s.text)
		said = append(said, text)
		piece := barPiece{Class: s.class, X: x, Width: width, Middle: x + width/2}
		if width >= letter*len(text)+8 {
			piece.Text = text
		}
		v.Pieces, x = append(v.Pieces, piece), x+width
	}
	v.Name = fmt.Sprintf(barShows, capital(p.noun.many), inRow(said))
	return v
}
