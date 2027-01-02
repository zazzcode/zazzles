package planpage

import (
	"fmt"
	"slices"
	"strings"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// rowView is one row of the table of pull requests.
type rowView struct {
	Name, Class, Title string
	On, Note           string
	What               []line
	Steps              []stepView
	StepsTitle         string
	Open               []line
	Clears             []line
	Size               string
}

// stepView is one step with everything that the record says of it.
type stepView struct {
	Name, Source string
	Leaves       string   // that it leaves its line or is large, or ""
	NotKnown     string   // why nobody knows whether it is a forced version
	Asks         []string // which libraries keep out the version that it forces
	Set          []string // why it moves with a set of versions
	Edits        []string
	Credit       line
	Release      []line
	Needs        string
	Runtime      string
	Moves        names
	MovesNote    line
	Commands     []string
}

func (p *project) rows() []rowView {
	var out []rowView
	for _, g := range p.groups {
		for _, u := range g.units {
			out = append(out, p.row(g, u))
		}
	}
	return out
}

func (p *project) row(g *group, u plan.Unit) rowView {
	r := rowView{Name: p.names[u.ID], Title: p.titleOfRequest(g, u), Class: placeClass(u.Place), On: onToday, Clears: []line{{Text: fixesNothing}}}
	if on := p.at(u).below(); on.in != nil {
		name := p.shortOf(on)
		if below, found := p.seen(on); found {
			name = inSentence(p.names[below.ID])
		}
		r.On = fmt.Sprintf(onRequest, name)
	}
	if p.leftOutLater(g) {
		r.Note = onlyIfYouStop
	}
	steps := p.stepsOfUnit(u)
	switch u.Kind {
	case plan.UnitTests:
		r.What = []line{{Text: rowTests}}
		r.Size = sizeOfTests
	case plan.UnitRuntime:
		r.What = append(p.runtimeLines(p.runtime(u.Runtime)), p.waitLines(g)...)
		r.Size = notAtThisTime
	default:
		what := stepNoun
		if g.forced() {
			what = forcedNoun
		}
		r.StepsTitle = what.count(len(steps))
		for _, s := range steps {
			r.Steps = append(r.Steps, p.step(s))
		}
		r.Open, r.Clears, r.Size = p.openOf(steps, what), p.clearsOf(u, steps, what), sizeOf(steps)
	}
	return r
}

// titleOfRequest says what one planned pull request does. The step of the path can have several.
func (p *project) titleOfRequest(g *group, u plan.Unit) string {
	steps := p.stepsOfUnit(u)
	switch {
	case g.forced():
		return fmt.Sprintf(titleForcedOf, listed(stepNames(steps).Items))
	case len(g.units) == 1:
		return g.title
	case slices.ContainsFunc(steps, func(s plan.Step) bool { return s.Line != plan.LineLeaves }):
		return titleOfSteps(steps)
	}
	return fmt.Sprintf(titleMajorOf, listed(distinct(stepNames(steps).Items)))
}

// waitLines lists the steps that wait for a runtime, those of each part for themselves, and then those of the projects that
// share its pull request.
func (p *project) waitLines(g *group) []line {
	out := p.waiting(g.first(), "")
	for _, other := range p.sharers(g.first()) {
		u, _ := other.seen(p.at(g.first()))
		out = append(out, other.waiting(u, fmt.Sprintf(saysPart, other.called))...)
	}
	if len(out) == 0 {
		return []line{{Text: noStepNeeds}}
	}
	return out
}

func (p *project) waiting(runtime plan.Unit, where string) []line {
	var out []line
	for _, part := range p.byPart(p.waitingFor(runtime)) {
		n := len(part.steps)
		out = append(out, line{Text: stepsWait.of(n, where+part.says, n), Names: p.namesOf(part.steps)})
	}
	return out
}

func placeClass(place string) string {
	return map[string]string{plan.PlaceOptionA: "a", plan.PlaceOptionB: "b"}[place]
}

// clearsOf states what a planned pull request fixes. The count of a part is its own when it has all steps of
// the part. Else the credits of its steps are added, when each is known.
func (p *project) clearsOf(u plan.Unit, steps []plan.Step, what noun) []line {
	forced, count := u.Kind == plan.UnitForced, added(steps)
	if p.counts[stepsLike{u.Place, forced}] == len(steps) {
		if count = p.part(u.Place).Clears; forced {
			count = p.part(u.Place).ForcedClears
		}
	}
	if count.Value == nil {
		return []line{p.open(*count.Open)}
	}
	return []line{{Text: p.credit(count, thisOne.of(len(steps), what.of(len(steps))))}}
}

// added sums credits. The sum is open when one of them is.
func added(steps []plan.Step) plan.Count {
	sum := 0
	for _, s := range steps {
		if s.Clears.Value == nil {
			return s.Clears
		}
		sum += *s.Clears.Value
	}
	return plan.Count{Value: &sum, Basis: plan.BasisCredited}
}

func (p *project) step(s plan.Step) stepView {
	v := stepView{Name: p.nameOf(s), Source: code(s.Source), Commands: s.Commands}
	if s.Line == plan.LineLeaves {
		v.Leaves = leavesItsLine
	}
	m := p.setMove(s)
	if m != nil {
		if v.Set = p.setSays(s, *m); m.Large {
			v.Leaves = setIsLarge
		}
	}
	if s.Forced == plan.ForcedNotKnown {
		v.NotKnown = openWords[plan.ReasonRangeNotRead]
	}
	v.Asks, v.Edits = p.asksOf(s), editTexts(s.Edits)
	if declaresToo(s.Edits) {
		v.Edits = append(v.Edits, declarationToo)
	}
	switch {
	case s.Clears.Value == nil:
		v.Credit = p.open(*s.Clears.Open)
	case m == nil || *s.Clears.Value > 0: // Else the step of a set says why it moves.
		v.Credit.Text = p.credit(s.Clears, creditedStep)
		if s.Forced != plan.ForcedNo && unconfirmed(s) {
			v.Credit.Text = sentences(v.Credit.Text, forcedHolds)
		}
	}
	var needs []string
	for _, id := range s.Needs {
		needs = append(needs, p.nameOf(p.stepNamed(s.Place, id)))
	}
	if len(needs) > 0 {
		v.Needs = fmt.Sprintf(needsSteps, listed(needs))
	}
	if s.Runtime.State == plan.RuntimeNeeded {
		v.Runtime = fmt.Sprintf(needsRuntime, runtimeName(p.runtime(s.Runtime.Runtime).Name))
	}
	if s.Runtime.Requires != "" {
		v.Runtime = sentences(v.Runtime, fmt.Sprintf(asksForRuntime, code(s.Runtime.Requires)))
	}
	if m == nil { // A step of a set moves what its edit says.
		p.movesOf(s, &v)
	}
	if p.Beside != nil {
		for _, t := range p.Beside.Targets {
			if t.Place != s.Place || t.Step != s.ID || t.Published == nil {
				continue
			}
			v.Release = append(v.Release, line{Text: fmt.Sprintf(publishedAt, moment(*t.Published)), Links: []ref{linked(code(t.Package+" "+t.Version), t.URL)}})
		}
	}
	return v
}

// declaresToo says whether a file gets the entry that forces a package and also a new declaration of that package.
func declaresToo(edits []plan.Edit) bool {
	return slices.ContainsFunc(edits, func(e plan.Edit) bool {
		return !e.Forces && !e.Removes && slices.ContainsFunc(edits, func(o plan.Edit) bool { return o.Forces && o.File == e.File && o.Value == e.Value })
	})
}

// movesOf lists the packages that a step moves, as far as that was worked out.
func (p *project) movesOf(s plan.Step, v *stepView) {
	v.Moves.Of = packageNoun
	for _, m := range s.Moves {
		v.Moves.Items = append(v.Moves.Items, moveSaid(m))
	}
	if len(s.Moves) > 0 { // what else moves is said once, below the steps
		return
	}
	i := slices.IndexFunc(s.Open, func(o plan.Open) bool { return o.About == aboutMoves }) // a step without moves says why
	v.MovesNote = p.open(s.Open[i])
	v.MovesNote.Text = fmt.Sprintf(movesNotKnown, lowerNot(v.MovesNote.Text))
}

// lowerNot lets a statement of openWords go on after a colon.
func lowerNot(statement string) string {
	if strings.HasPrefix(statement, notBegins) {
		return lowerFirst(statement)
	}
	return statement
}

// moveSaid says a move and that it crosses a version line.
func moveSaid(m plan.Move) string {
	if m.Line == plan.LineLeaves {
		return fmt.Sprintf(moveAcross, moveText(m))
	}
	return moveText(m)
}

func moveText(m plan.Move) string {
	text := code(strings.TrimSpace(m.Name + " " + m.From))
	if m.To != "" {
		return fmt.Sprintf(moveKnown, text, code(m.To))
	}
	return fmt.Sprintf(moveOpen, text)
}

// editTexts gives each edit once. Edits of several installed versions can read the same when the text
// of today is not known.
func editTexts(edits []plan.Edit) []string {
	var out []string
	times := map[string]int{}
	for _, e := range edits {
		text := editText(e)
		if times[text]++; times[text] == 1 {
			out = append(out, text)
		}
	}
	for i, text := range out {
		if times[text] > 1 {
			out[i] = fmt.Sprintf(entriesOf, text, times[text])
		}
	}
	return out
}

// editText says what a step does to one value of a file.
func editText(e plan.Edit) string {
	file := fileNotKnown
	if e.File != "" {
		file = code(e.File)
	}
	what, first := code(e.Value), code(e.Value) // inside the sentence, and as its first words
	if e.Forces {
		what, first = fmt.Sprintf(entryForces, what), fmt.Sprintf(entryForcesHead, what)
	}
	switch {
	case e.Removes && e.Before != "":
		return fmt.Sprintf(removesToday, what, code(e.Before), file)
	case e.Removes:
		return fmt.Sprintf(removes, what, file)
	case e.Absent:
		return fmt.Sprintf(adds, what, file, writtenText(e))
	case e.Before != "":
		return fmt.Sprintf(changes, first, file, code(e.Before), writtenText(e))
	}
	return fmt.Sprintf(changesUnread, first, file, writtenText(e))
}

// openOf groups what is open below the steps of one row: the same reason about the same fields once,
// with the steps that it concerns.
func (p *project) openOf(steps []plan.Step, what noun) []line {
	type entry struct{ reason, about string }
	type place struct{ step, look string }
	found := map[entry][]place{}
	var order []entry
	for _, s := range steps {
		abouts := map[string][]string{}
		looks := map[string][]string{}
		var reasons []string
		for _, o := range s.Open {
			if _, ok := abouts[o.Reason]; !ok {
				reasons = append(reasons, o.Reason)
			}
			about := o.About
			if known, ok := aboutWords[o.About]; ok {
				about = known
			}
			if !slices.Contains(abouts[o.Reason], about) {
				abouts[o.Reason] = append(abouts[o.Reason], about)
			}
			if !slices.Contains(looks[o.Reason], o.Look) {
				looks[o.Reason] = append(looks[o.Reason], o.Look)
			}
		}
		for _, reason := range reasons {
			e := entry{reason, listed(abouts[reason])}
			if _, ok := found[e]; !ok {
				order = append(order, e)
			}
			found[e] = append(found[e], place{p.nameOf(s), inGroups(looks[reason])})
		}
	}
	var out []line
	for _, e := range order {
		places := found[e]
		l := line{Text: fmt.Sprintf(concernsSome, len(places), what.count(len(steps)), p.reason(e.reason), e.about)}
		if len(steps) == 1 {
			l.Text = fmt.Sprintf(concernsOne, what.one, p.reason(e.reason), e.about)
		}
		l.Names.Of = what
		same := !slices.ContainsFunc(places, func(at place) bool { return at.look != places[0].look })
		if same {
			l.Look = places[0].look
		}
		if !same || len(places) < len(steps) {
			for _, at := range places {
				name := at.step
				if !same {
					name = fmt.Sprintf(lookAt, name, code(at.look))
				}
				l.Names.Items = append(l.Names.Items, name)
			}
		}
		out = append(out, l)
	}
	return out
}
