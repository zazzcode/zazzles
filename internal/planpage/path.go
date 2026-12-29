package planpage

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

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
	Number   string // "Step 3", or "Optional"
	Title    string
	Notes    []string
	Ask      *askView
	Optional bool
	Boxes    []box
}

// box is one planned pull request.
type box struct {
	Name, Tests string
	What        names
	Lines       []string
	State       string    // of a planned pull request that was not begun
	Made        *madeView // what became of it, nil when it was not begun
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
		common, last := p.stretch(nil, "a", columns[0])
		v.Items = append(append(v.Items, common...), p.split())
		for i, places := range columns[1:] {
			class := placeClass(places[0])
			items, _ := p.stretch(last, class, places)
			head, column := pathItem{Class: class, Phase: p.heading(places[0], plan.PlaceCommon, places[0])}, pathColumn{}
			if p.choosing() {
				head.LeftOut, column.Side = p.leftOut(places[0], columns[2-i][0]), class
			}
			column.Items = append(append([]pathItem{head}, items...), pathItem{Class: class, Dot: p.endAt(p.stopName(places[0]), places[0])})
			v.Split = append(v.Split, column)
		}
	case p.phases():
		first, last := p.stretch(nil, "a", columns[0])
		second, _ := p.stretch(last, "b", columns[1])
		stop := dotStop
		if text := p.firstText(); text == stepNoFix {
			stop = fmt.Sprintf(dotStopNoFix, phaseOne)
		} else if text != "" {
			stop = p.planned(fmt.Sprintf(dotStopFixed, text), plan.PlaceOptionA)
		}
		v.Items = slices.Concat(v.Items, []pathItem{{Class: "a", Phase: p.heading(plan.PlaceOptionA, columns[0]...)}}, first,
			[]pathItem{{Class: "a", Dot: stop}, {Class: "b", Phase: p.heading(plan.PlaceOptionB, plan.PlaceOptionB)}}, second,
			[]pathItem{{Class: "b", Dot: p.endAt(thePlan, plan.PlaceOptionB)}})
	default:
		class := "a"
		if p.major() {
			class = "b"
		}
		all, _ := p.stretch(nil, class, columns[0])
		v.Items = append(append(v.Items, all...), pathItem{Class: class, Dot: p.endAt(thePlan, p.Ends[len(p.Ends)-1].Place)})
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
		return p.planned(fmt.Sprintf(statement, name, p.ofToday(*end.Cleared.Value)), place)
	}
	return fmt.Sprintf(dotEnd, name)
}

// stretch draws the steps of some places, above the last one that was drawn before them.
func (p *project) stretch(last *group, class string, places []string) ([]pathItem, *group) {
	var out []pathItem
	for _, g := range p.groupsIn(places...) {
		s := p.pathStep(g)
		if g.on != last && !g.optional() {
			s.Notes = append(s.Notes, fmt.Sprintf(standsOn, p.refsOf([]*group{g.on})))
		}
		if !g.beside() {
			last = g
		}
		tone := class
		if g.first().Kind == plan.UnitTests {
			tone = ""
		}
		out = append(out, pathItem{Class: tone, Step: s})
	}
	return out, last
}

func (p *project) pathStep(g *group) *pathStep {
	s := &pathStep{Number: stepOptional, Title: g.title, Optional: g.optional(), Notes: p.notes(g), Ask: p.askOf(g)}
	if !g.optional() {
		s.Number = fmt.Sprintf(stepNumber, g.number)
	}
	for _, u := range g.units {
		s.Boxes = append(s.Boxes, p.box(g, u))
	}
	return s
}

// notes says what a step fixes, and whether another one needs it.
func (p *project) notes(g *group) []string {
	var out []string
	if n := p.stepFixes(p.stepsOf(g)); n != nil {
		out = append(out, p.fixesOf(*n, g.first().Place))
	}
	switch {
	case g.forced():
		out = append(out, p.eitherWay(g))
	case g.optional():
		out = append(out, noStepNeeds)
		if end := p.supportEnd(g.first().Runtime); end != "" {
			out = append(out, fmt.Sprintf(supportSaid, capital(end)))
		}
	case g.first().Kind == plan.UnitRuntime:
		_, needs := p.laterSteps(g)
		out = append(out, needs)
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

// carried is a forced version that needs another one, by the names of their pull requests.
type carried struct {
	by          *group // the step that it is in
	name, below string
}

// carriedBy gives each forced version that stands on one of a step, in whatever step it is itself.
func (p *project) carriedBy(g *group) []carried {
	var out []carried
	for _, other := range p.groups {
		for _, u := range other.units {
			if below := other.unitBelow(u); below != "" && slices.ContainsFunc(g.units, func(u plan.Unit) bool { return u.ID == below }) {
				out = append(out, carried{other, p.names[u.ID], inSentence(p.names[below])})
			}
		}
	}
	return out
}

// eitherWay says whether the forced versions of a step can be taken or left, and what needs one of them.
func (p *project) eitherWay(g *group) string {
	var steps []*group
	var needs []string
	for _, c := range p.carriedBy(g) {
		if c.by != g && !slices.Contains(steps, c.by) {
			steps = append(steps, c.by)
		}
		needs = append(needs, fmt.Sprintf(requestNeeds, c.name, c.below))
	}
	single := len(g.units) == 1
	switch {
	case len(needs) == 0 && single:
		return stepTakeOne
	case len(needs) == 0:
		return stepTakeEach
	case single:
		return needIt.of(len(steps), capital(p.refsOf(steps)))
	case len(steps) == 0:
		return sentences(append([]string{stepNoneNeeds}, needs...)...)
	}
	return sentences(needs...)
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

// supportEnd says until when the runtime of today is supported.
func (p *project) supportEnd(id string) string {
	if p.Beside == nil {
		return ""
	}
	for _, s := range p.Beside.Support {
		if s.Runtime == nil || *s.Runtime != id || s.Today == nil || s.Today.End == nil {
			continue
		}
		statement := supportEndsOn
		if s.Today.Status == plan.StatusEOL {
			statement = supportEndedOn
		}
		return fmt.Sprintf(statement, runtimeName(s.Name), code(s.Today.Line), *s.Today.End)
	}
	return ""
}

// laterSteps names the steps that stand on a change of a runtime, and says that they need it.
func (p *project) laterSteps(g *group) (who, needs string) {
	above := slices.DeleteFunc(slices.Clone(p.groups), func(other *group) bool { return !other.standsOn(g) })
	if who = p.refsOf(above); len(above) == 1 { // a runtime stands directly below the steps that need it
		who = stepNext
	}
	return who, needIt.of(len(above), capital(who))
}

// refsOf names steps in a sentence. The two options of a fork number their steps alike, so there the option is named too.
func (p *project) refsOf(groups []*group) string {
	parts := [][]string{{plan.PlaceCommon, plan.PlaceOptionA, plan.PlaceOptionB}}
	if p.Shape == plan.ShapeFork {
		parts = p.columns()
	}
	var refs []string
	for _, places := range parts {
		var at []string
		for _, g := range groups {
			if slices.Contains(places, g.first().Place) {
				at = append(at, strconv.Itoa(g.number))
			}
		}
		switch n := len(at); {
		case n == 0:
		case p.Shape == plan.ShapeFork && places[0] != plan.PlaceCommon:
			refs = append(refs, stepRefsOfOption.of(n, listed(at), p.stopName(places[0])))
		default:
			refs = append(refs, stepRefs.of(n, listed(at)))
		}
	}
	return listed(refs)
}

func (p *project) box(g *group, u plan.Unit) box {
	b := box{Name: p.names[u.ID], Tests: testsExisting, State: statePlanned}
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
		b.What = stepNames(steps)
		if slices.ContainsFunc(steps, func(s plan.Step) bool { return s.Line == plan.LineLeaves || lineNotKnown(s) }) {
			b.Tests = testsPerhaps
		}
		if u.Kind == plan.UnitSteps && len(steps) == 1 {
			b.Lines = ownMoves(steps[0])
		}
	}
	if parent := g.unitBelow(u); parent != "" {
		b.Lines = append(b.Lines, fmt.Sprintf(standsOn, inSentence(p.names[parent])))
	}
	p.made(&b, u)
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
	if a.Merge, a.Close = forcedAnswers(steps); slices.ContainsFunc(g.units, p.notPassed) {
		a.Merge = mergeForcedTested
	}
	alone := true // no pull request of another step has to be closed too
	for _, c := range p.carriedBy(g) {
		alone = alone && c.by == g
		a.Close = sentences(a.Close, fmt.Sprintf(closeTogether, c.below, inSentence(c.name)))
	}
	if n := p.stepFixes(steps); alone && n != nil && *n > 0 && len(g.units) > 1 {
		a.Close = sentences(a.Close, closeAllForced.of(*n, p.shareOf(*n, steps[0].Place)))
	}
	return a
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
		case !slices.ContainsFunc(s.Open, func(o plan.Open) bool { return o.Reason == plan.ReasonClearsUnconfirmed }):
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
	a := &askView{}
	r := p.runtime(g.first().Runtime)
	to := runtimeTo(r)
	a.Trade = fmt.Sprintf(tradeOfRuntime, to)
	if g.optional() {
		a.Merge, a.Close = fmt.Sprintf(mergeOptional, to), sentences(closeOptional, p.countedOn(r))
		return a
	}
	who, _ := p.laterSteps(g)
	waiting := p.waitingFor(g)
	a.Merge = fmt.Sprintf(mergeRuntime, who)
	a.Close = fmt.Sprintf(closeRuntime, who, firstNames(waiting))
	if n := p.stepFixes(waiting); n != nil && *n > 0 {
		a.Close = sentences(a.Close, closeMissing.of(*n, capital(p.shareOf(*n, waiting[0].Place))))
	}
	return a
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
		if p.requests != nil {
			fixed = barPlanned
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
