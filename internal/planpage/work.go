package planpage

import (
	"cmp"
	"fmt"
	"html/template"
	"slices"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// This file has the rules of the page after the work: what became of the planned pull requests, the choice between two
// options, and what follows from it. A page without the work asks none of them.

// topView is what stands at the top after the work, in place of the words of a plan.
type topView struct {
	Said, Read string
	Styles     template.CSS
}

// madeView is what a box says of the real pull request.
type madeView struct {
	Request ref // without a text when it was not made
	State   string
	Says    string
	Tests   string
	// Result is the result of the tests when they did not pass.
	Result string
	// Told is what the box says in place of its state when an option is chosen.
	Told []toldView
}

// toldView is what a box says when the option with the class When is chosen: merge it, close it, or neither.
type toldView struct {
	When, Says   string
	Merge, Close bool
}

// choiceView stands where the path splits, when the owner can choose an option.
type choiceView struct {
	ID      string
	Mark    string // the mark of the plan, for a browser that cannot follow the choice
	Open    bool   // nothing is chosen at first
	Options []choiceOption
}

type choiceOption struct {
	Class, Title         string
	First                bool // chosen at first
	Made, Still          string
	Review, Check, Close []ref
}

// leftOutView says above an option that was not chosen which pull requests to close.
type leftOutView struct {
	When string // the class of the other option
	words2
	List []ref
}

// earlierView is a pull request of an earlier plan that the plan of the page does not have.
type earlierView struct {
	Title, Where, Why, Note string
	Made                    *madeView
}

// earlierOf lists the pull requests of earlier plans, in the order of the record.
func (w *words) earlierOf(work *plan.Work) []earlierView {
	if work == nil {
		return nil
	}
	var out []earlierView
	for _, p := range work.Projects {
		for _, e := range p.Earlier {
			out = append(out, earlierView{Title: e.Title, Where: fmt.Sprintf(withKind, directory(p.Dir), p.Ecosystem),
				Why: say(w, setEarlier, earlierWords, e.Reason), Note: e.Note, Made: w.made(e.Request)})
		}
	}
	return out
}

// made says what became of a pull request: its number with its link, its state and the result of its tests.
func (w *words) made(r plan.Request) *madeView {
	if r.State == plan.WorkPlanned {
		return &madeView{State: r.State, Says: statePlanned}
	}
	v := &madeView{State: r.State, Says: say(w, setWork, stateWords, r.State)}
	if r.State == plan.WorkNotMade {
		return v
	}
	v.Request, v.Tests = linked(fmt.Sprintf(requestReal, r.PR()), &r.URL), say(w, setTests, testWords, r.Tests)
	if r.Tests != plan.TestsPassed {
		v.Result = r.Tests
	}
	return v
}

// writtenOf gives what the record of the work says of each planned pull request of a project, by its ID. It is nil only
// without the work.
func writtenOf(work *plan.Work, p plan.Project) map[string]plan.Request {
	if work == nil {
		return nil
	}
	out := map[string]plan.Request{}
	for _, of := range work.Projects {
		if of.Dir == p.Dir && of.Ecosystem == p.Ecosystem {
			for _, r := range of.Requests {
				out[r.Unit] = r
			}
		}
	}
	return out
}

// top says for all parts together how far the work is.
func top(r plan.Record, work *plan.Work) *topView {
	if work == nil {
		return nil
	}
	all, finished, made, tested, ready := 0, 0, 0, 0, 0
	for _, p := range r.Projects {
		requests := begun(writtenOf(work, p))
		for _, u := range p.Units {
			all++
			request, begun := requests[u.ID]
			if !begun || request.State == plan.WorkOpen {
				continue
			}
			finished++
			if request.State != plan.WorkNotMade {
				made++
			}
			if request.Tests == plan.TestsPassed || request.Tests == plan.TestsFailed {
				tested++
			}
			if request.State == plan.WorkReady {
				ready++
			}
		}
	}
	v := &topView{Read: fmt.Sprintf(workRead, moment(work.ReadAt)), Styles: template.CSS(workStyles)}
	if all == 0 {
		return v
	}
	if finished < all {
		v.Said = workGoesOn.of(finished, finished, all)
		return v
	}
	if made == 0 {
		v.Said = workNoneMade.of(all)
		return v
	}
	said, others, decide := workAllTested, "", workDecided
	if tested < all {
		said = fmt.Sprintf(workFinished, made, all)
	}
	if missing := all - made; missing > 0 {
		others = workNotMade.of(missing)
	}
	if ready > 0 {
		decide = workYouDecide
	}
	v.Said = sentences(said, others, decide)
	return v
}

func (p *project) stateOf(u plan.Unit) string { return p.requests[u.ID].State }

// finished says whether the remediation has ended its work on every pull request of the project.
func (p *project) finished() bool {
	return p.requests != nil && !slices.ContainsFunc(p.Units, func(u plan.Unit) bool { return p.stateOf(u) == "" || p.stateOf(u) == plan.WorkOpen })
}

// prepared says whether every pull request is there, or will be: a plan says so before the work.
func (p *project) prepared() bool {
	return p.requests == nil || p.finished() && !slices.ContainsFunc(p.Units, func(u plan.Unit) bool { return p.stateOf(u) == plan.WorkNotMade })
}

// decided says whether nothing is left to decide on some pull requests.
func (p *project) decided(units []plan.Unit) bool {
	return !slices.ContainsFunc(units, func(u plan.Unit) bool { return p.stateOf(u) != plan.WorkMerged && !p.requests[u.ID].Gone() })
}

// askLabel stands at a decision about some pull requests.
func (p *project) askLabel(units []plan.Unit) string {
	if p.decided(units) {
		return labelDecided
	}
	return labelDecision
}

// notPassed says of a pull request that was made whether its tests have another result than passed.
func (p *project) notPassed(u plan.Unit) bool {
	tests := p.requests[u.ID].Tests
	return tests != "" && tests != plan.TestsPassed
}

// missingAt counts the pull requests on the way to an end that were closed or not made. One that is known to fix nothing
// does not count, and a runtime counts when something on that way stands on it.
func (p *project) missingAt(place string) int {
	n := 0
	onWay := func(u plan.Unit) bool { return u.Place == plan.PlaceCommon || u.Place == place }
	for _, u := range p.Units {
		needed := slices.ContainsFunc(p.stepsOfUnit(u), func(s plan.Step) bool { return s.Clears.Value == nil || *s.Clears.Value != 0 }) ||
			u.Kind == plan.UnitRuntime && slices.ContainsFunc(p.Units, func(above plan.Unit) bool { return above.Parent == u.ID && onWay(above) })
		if onWay(u) && p.requests[u.ID].Gone() && needed {
			n++
		}
	}
	return n
}

// wayName names the pull requests on the way to an end: all of them on the way to the last one.
func (p *project) wayName(place string) string {
	if p.Shape != plan.ShapeFork && place == p.Ends[len(p.Ends)-1].Place {
		return thePlan
	}
	return p.stopName(place)
}

// mayMiss adds to what the plan fixes at some ends that a pull request on the way to one of them is missing.
func (p *project) mayMiss(text string, places ...string) string {
	for _, place := range places {
		if p.missingAt(place) > 0 {
			text = sentences(text, fmt.Sprintf(exploitedMayMiss, p.wayName(place)))
		}
	}
	return text
}

// planned is the mark of an end with a count, which is no result: only a new audit says what is fixed.
func (p *project) planned(mark, place string) string {
	if n := p.missingAt(place); n > 0 {
		return fewerFixed.of(n, mark, n)
	}
	return mark
}

// closedBelow says whether a pull request below another one was closed.
func (s spot) closedBelow() bool {
	for at := s.below(); at.in != nil; at = at.below() {
		if at.request().State == plan.WorkClosed {
			return true
		}
	}
	return false
}

// begun leaves out the entries of pull requests that are still only planned.
func begun(entries map[string]plan.Request) map[string]plan.Request {
	if entries == nil {
		return nil
	}
	out := map[string]plan.Request{}
	for unit, r := range entries {
		if r.State != plan.WorkPlanned {
			out[unit] = r
		}
	}
	return out
}

// made adds to a box what became of its pull request.
func (p *project) made(b *box, u plan.Unit) {
	if note := p.entries[u.ID].Note; note != "" && p.stateOf(u) != plan.WorkNotMade {
		b.Lines = append(b.Lines, note)
	}
	request, begun := p.requests[u.ID]
	if !begun {
		return
	}
	b.Made = p.words.made(request)
	if request.State == plan.WorkNotMade {
		b.Lines = append(b.Lines, fmt.Sprintf(boxNotMade, request.Note))
		return
	}
	if request.State != plan.WorkOpen && request.State != plan.WorkReady {
		return
	}
	if !p.choosing() {
		return
	}
	for _, option := range []string{plan.PlaceOptionA, plan.PlaceOptionB} {
		told := toldView{When: placeClass(option), Says: b.Made.Says}
		switch {
		case u.Place != plan.PlaceCommon && u.Place != option && len(p.sharers(u)) > 0: // another project can want it
		case u.Place != plan.PlaceCommon && u.Place != option:
			told.Says, told.Close = boxClose, true
		case !p.at(u).closedBelow():
			told.Says, told.Merge = boxMerge, true
		}
		b.Made.Told = append(b.Made.Told, told)
	}
}

// ---- the choice ----

// withoutRequest names an option of which no pull request was made, "" when both have one.
func (p *project) withoutRequest() string {
	for _, option := range []string{plan.PlaceOptionA, plan.PlaceOptionB} {
		if !slices.ContainsFunc(p.Units, func(u plan.Unit) bool { return u.Place == option && p.stateOf(u) != plan.WorkNotMade }) {
			return p.stopName(option)
		}
	}
	return ""
}

// choosing says whether the owner can choose an option on the page.
func (p *project) choosing() bool {
	return p.Shape == plan.ShapeFork && p.finished() && p.withoutRequest() == ""
}

// split is the place of the path where the options begin.
func (p *project) split() pathItem {
	switch {
	case p.choosing():
		return pathItem{Choice: p.choice()}
	case p.finished():
		return pathItem{Dot: fmt.Sprintf(choiceNothing, p.withoutRequest())}
	}
	return pathItem{Dot: dotChoose}
}

// ready gives the pull requests of a place that wait for the owner, in the order of the page.
func (p *project) ready(places ...string) []plan.Unit {
	var out []plan.Unit
	for _, g := range p.groupsIn(places...) {
		for _, u := range g.units {
			if p.stateOf(u) == plan.WorkReady {
				out = append(out, u)
			}
		}
	}
	return out
}

// toClose gives the links of those of an option that go when the other one is chosen. What another project shares stays.
func (p *project) toClose(option string) []ref {
	return p.links(p.spotsOf(slices.DeleteFunc(p.ready(option), func(u plan.Unit) bool { return len(p.sharers(u)) > 0 })))
}

func (p *project) spotsOf(units []plan.Unit) []spot {
	var out []spot
	for _, u := range units {
		out = append(out, p.at(u))
	}
	return out
}

// links gives each real pull request by its number, and one that is not in this project with its directory.
func (p *project) links(spots []spot) []ref {
	var out, known []ref
	for _, s := range spots {
		request := s.request()
		link := linked(fmt.Sprintf(requestShort, request.PR()), &request.URL)
		if slices.Contains(known, link) { // one can stand for two planned ones
			continue
		}
		known = append(known, link)
		if _, here := p.seen(s); !here {
			link.Text = fmt.Sprintf(requestOfProject, link.Text, s.in.called)
		}
		out = append(out, link)
	}
	return out
}

// withBelow adds to some pull requests each undecided one that is below them, in any project. Each one comes after those that
// it stands on.
func withBelow(spots []spot) []spot {
	var out []spot
	var add func(spot)
	add = func(s spot) {
		if s.in == nil || slices.Contains(out, s) {
			return
		}
		if add(s.below()); s.undecided() {
			out = append(out, s)
		}
	}
	for _, s := range spots {
		add(s)
	}
	return out
}

func (p *project) choice() *choiceView {
	v := &choiceView{ID: p.id, Mark: dotChoose}
	merged := func(option string) bool {
		return slices.ContainsFunc(p.Units, func(u plan.Unit) bool { return u.Place == option && p.stateOf(u) == plan.WorkMerged })
	}
	options := []string{plan.PlaceOptionA, plan.PlaceOptionB}
	for i, option := range options {
		other, units := options[1-i], p.ready(plan.PlaceCommon, option)
		o := choiceOption{Class: placeClass(option), Title: p.heading(option, plan.PlaceCommon, option), First: merged(option) && !merged(other),
			Made: fmt.Sprintf(choiceMade, p.stopName(option)), Still: p.stillToDecide(units), Close: p.toClose(other)}
		all := withBelow(p.spotsOf(units))
		o.Review = p.links(slices.DeleteFunc(slices.Clone(all), spot.closedBelow))
		o.Check = p.links(slices.DeleteFunc(all, func(s spot) bool { return !s.closedBelow() }))
		v.Options = append(v.Options, o)
	}
	v.Open = !v.Options[0].First && !v.Options[1].First
	return v
}

// stillToDecide names the kinds of decisions that some pull requests ask for.
func (p *project) stillToDecide(units []plan.Unit) string {
	forced, runtimes := false, []string{}
	for _, u := range units {
		switch u.Kind {
		case plan.UnitForced:
			forced = true
		case plan.UnitRuntime:
			runtimes = append(runtimes, runtimeName(p.runtime(u.Runtime).Name))
		}
	}
	switch names := listed(distinct(runtimes)); {
	case forced && names != "":
		return fmt.Sprintf(stillBoth, names)
	case forced:
		return stillForced
	case names != "":
		return fmt.Sprintf(stillRuntime, names)
	}
	return ""
}

// leftOut is the line above an option for when the other one is chosen.
func (p *project) leftOut(option, other string) *leftOutView {
	v := &leftOutView{When: placeClass(other), words2: words2{Strong: notChosen}, List: p.toClose(option)}
	switch n := len(v.List); {
	case n == 1:
		v.Text = closeThisOne
	case n > 1:
		v.Text = fmt.Sprintf(closeTheseAll, n)
	}
	return v
}

// ---- what stays open ----

// follow adds to what stays open what the work changes: the pull requests that are missing, and the choice.
func (p *project) follow(v *staysView) {
	if p.requests == nil {
		return
	}
	choosing := p.choosing()
	var lines []line
	if choosing {
		v.ID = p.id
		for _, end := range p.Ends {
			lines = append(lines, line{Text: p.openWhenChosen(end), When: placeClass(end.Place)})
		}
	}
	for _, end := range p.Ends {
		n := p.missingAt(end.Place)
		if n == 0 {
			continue
		}
		statement := moreOpen
		if slices.ContainsFunc(v.Tables, func(t staysTable) bool { return t.option == "" || t.option == end.Place }) {
			statement = moreOpenThanList
		}
		lines = append(lines, line{Text: statement.of(n, n, p.wayName(end.Place)), option: end.Place})
	}
	v.Lines = append(lines, v.Lines...)
	if !choosing {
		return
	}
	// What belongs to one option goes when the other one is chosen.
	other := map[string]string{plan.PlaceOptionA: placeClass(plan.PlaceOptionB), plan.PlaceOptionB: placeClass(plan.PlaceOptionA)}
	for i := range v.Lines {
		v.Lines[i].Not = other[v.Lines[i].option]
	}
	own := map[string]bool{}
	for i, table := range v.Tables {
		v.Tables[i].Not, own[table.option] = other[table.option], true
	}
	for i, table := range v.Tables {
		if table.option != "" {
			continue
		}
		for _, end := range p.Ends {
			caption := table.Caption
			if !own[end.Place] {
				caption = fmt.Sprintf(staysAfterOne, p.stopName(end.Place))
			}
			v.Tables[i].Chosen = append(v.Tables[i].Chosen, line{Text: caption, When: placeClass(end.Place)})
		}
	}
}

// openWhenChosen says how much stays open with an option. The number is that of its card.
func (p *project) openWhenChosen(end plan.End) string {
	text := ""
	open, _, _ := p.openAt(end.Place)
	why := p.openNotKnown(end)
	switch count := p.openRow(end.Place).Text; {
	case why != "":
		text = fmt.Sprintf(chosenOpenNotKnown, why)
	case open == 0:
		text = cmp.Or(p.doubtAt(end.Place), chosenNothingOpen)
	case p.Beside != nil && slices.ContainsFunc(p.Beside.StaysOpen, func(e plan.StaysOpen) bool { return slices.Contains(e.OpenAt, end.Place) }):
		text = chosenOpenListed.of(open, count)
	default:
		text = fmt.Sprintf(chosenOpen, count)
	}
	return sentences(fmt.Sprintf(choiceMade, p.stopName(end.Place)), text)
}
