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
	On                 string
	StandsFor          string // how many pull requests the row stands for, when it is not one
	Note               string
	What               []line
	Steps              []stepView
	StepsTitle         string
	Open               []line
	Clears             []line
	Size               string
	Tags               []tag
	Sentences          []string
}

// stepView is one step with everything that the record says of it.
type stepView struct {
	Name, Source string
	Leaves       bool
	NotKnown     string // why nobody knows whether it is a forced version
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
		u := g.first()
		r := rowView{Name: g.name, Title: g.title, Class: placeClass(u.Place), On: "on the base", Tags: p.tags(g), Sentences: p.sentences(g, everyMark)}
		if g.on != nil {
			r.On = "on " + g.on.name
		}
		steps := p.stepsOf(g)
		switch u.Kind {
		case plan.UnitTests:
			r.What = []line{{Text: "Working tests for the application, so that a later pull request can fail them. Audit did not look for tests."}}
			r.Clears = []line{{Text: "Nothing by itself."}}
			r.Size = "Not known until they are written."
		case plan.UnitRuntime:
			r.What = p.runtimeLines(p.runtime(u.Runtime))
			r.Clears = []line{{Text: "Nothing by itself."}}
			if waiting := p.waitingFor(g); len(waiting) > 0 {
				r.What = append(r.What, line{Text: waitFor(len(waiting)), Names: stepNames(waiting)})
			} else {
				r.What = append(r.What, line{Text: noStepNeedsIt})
			}
			r.Size = notAtThisTime
		default:
			what := stepNoun
			if g.forced() {
				what = forcedNoun
				r.StandsFor = "Stands for " + requestNoun.count(len(g.units)) + "."
				if len(g.units) > 1 {
					r.On = "each " + r.On
				}
				if p.onlyIfStopped(g) {
					r.Note = onlyIfYouStop
				}
			}
			r.StepsTitle = what.count(len(steps))
			for _, u := range g.units {
				for _, id := range u.Steps {
					r.Steps = append(r.Steps, p.step(u, p.steps[stepKey{u.Place, id}]))
				}
			}
			r.Open, r.Clears, r.Size = p.openOf(steps, what), p.clearsOf(g, steps, what), sizeOf(steps)
		}
		out = append(out, r)
	}
	return out
}

func placeClass(place string) string {
	return map[string]string{plan.PlaceOptionA: "a", plan.PlaceOptionB: "b"}[place]
}

// onlyIfStopped says whether a group belongs to the first place to stop and not to the stack above it.
func (p *project) onlyIfStopped(g *group) bool {
	return g.first().Place == plan.PlaceOptionA && p.Shape != plan.ShapeFork
}

// clearsOf states what a group clears. The count of a part is the group's when the group has all of
// its steps. Else the credits of its steps are added, when each is known.
func (p *project) clearsOf(g *group, steps []plan.Step, what noun) []line {
	part := p.part(g.first().Place)
	ordinary, forced := split(p.stepsAt(g.first().Place))
	count := plan.Count{}
	switch {
	case g.forced() && len(forced) == len(steps):
		count = part.ForcedClears
	case !g.forced() && len(ordinary) == len(steps):
		count = part.Clears
	default:
		count = added(steps)
	}
	if count.Value == nil {
		return []line{p.open(*count.Open)}
	}
	return []line{{Text: p.credit(count, these(len(steps), what))}}
}

func (p *project) stepsAt(place string) []plan.Step {
	return slices.DeleteFunc(slices.Clone(p.Steps), func(s plan.Step) bool { return s.Place != place })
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

func (p *project) step(u plan.Unit, s plan.Step) stepView {
	v := stepView{Name: s.Name, Source: s.Source, Leaves: s.Line == plan.LineLeaves, Commands: s.Commands}
	if s.Forced == plan.ForcedNotKnown {
		v.NotKnown = openWords[plan.ReasonRangeNotRead]
	}
	v.Edits = editTexts(s.Edits)
	if s.Clears.Value != nil {
		v.Credit.Text = p.credit(s.Clears, "it")
	} else {
		v.Credit = p.open(*s.Clears.Open)
	}
	var needs []string
	for _, id := range s.Needs {
		need, ok := p.steps[stepKey{s.Place, id}]
		if !ok {
			need = p.steps[stepKey{plan.PlaceCommon, id}]
		}
		needs = append(needs, need.Name)
	}
	if len(needs) > 0 {
		v.Needs = "Needs " + listed(needs) + "."
	}
	if s.Runtime.State == plan.RuntimeNeeded {
		v.Runtime = "Needs the change of " + p.runtime(s.Runtime.Runtime).Name + " first."
	}
	if s.Runtime.Requires != "" {
		v.Runtime = strings.TrimSpace(v.Runtime + " The release asks for the runtime " + s.Runtime.Requires + ".")
	}
	p.movesOf(s, &v)
	if p.Beside != nil {
		for _, t := range p.Beside.Targets {
			if t.Place != s.Place || t.Step != s.ID || t.Published == nil {
				continue
			}
			v.Release = append(v.Release, line{Text: "Published " + moment(*t.Published) + ":", Links: []ref{linked(t.Package+" "+t.Version, t.URL)}})
		}
	}
	return v
}

// movesOf lists the packages that a step moves, as far as that was worked out.
func (p *project) movesOf(s plan.Step, v *stepView) {
	v.Moves.Of = packageNoun
	for _, m := range s.Moves {
		v.Moves.Items = append(v.Moves.Items, moveText(m))
	}
	i := slices.IndexFunc(s.Open, func(o plan.Open) bool { return o.About == "moves" })
	if i < 0 || len(s.Moves) > 0 { // what else moves is said once, below the steps
		return
	}
	v.MovesNote = p.open(s.Open[i])
	v.MovesNote.Text = "What it moves: " + lowerNot(v.MovesNote.Text)
}

// lowerNot lets a sentence of the closed set go on after a colon.
func lowerNot(sentence string) string {
	if rest, ok := strings.CutPrefix(sentence, "Not "); ok {
		return "not " + rest
	}
	return sentence
}

func moveText(m plan.Move) string {
	text := m.Name
	if m.From != "" {
		text += " " + m.From
	}
	if m.To != "" {
		text += " to " + m.To
	} else {
		text += " to a version that is not known"
	}
	if m.Line == plan.LineLeaves {
		text += ", across a version line"
	}
	return text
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
			out[i] = fmt.Sprintf("%s (%d entries)", text, times[text])
		}
	}
	return out
}

// editText says what a step does to one value of a file.
func editText(e plan.Edit) string {
	file := "a file that is not known"
	if e.File != "" {
		file = e.File
	}
	what := e.Value
	if e.Forces {
		what = "the entry that forces " + e.Value
	}
	switch {
	case e.Removes && e.Before != "":
		return fmt.Sprintf("Removes %s (today %s) from %s", what, e.Before, file)
	case e.Removes:
		return fmt.Sprintf("Removes %s from %s", what, file)
	case e.Absent:
		return fmt.Sprintf("Adds %s to %s: %s", what, file, writtenText(e))
	case e.Before != "":
		return fmt.Sprintf("%s in %s: %s to %s", upperThe(what), file, e.Before, writtenText(e))
	}
	return fmt.Sprintf("%s in %s: to %s", upperThe(what), file, writtenText(e))
}

func upperThe(what string) string {
	if rest, ok := strings.CutPrefix(what, "the entry that forces "); ok {
		return "The entry that forces " + rest
	}
	return what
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
		looks := map[string]string{}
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
			if !strings.Contains("; "+looks[o.Reason]+"; ", "; "+o.Look+"; ") {
				looks[o.Reason] = strings.TrimPrefix(looks[o.Reason]+"; "+o.Look, "; ")
			}
		}
		for _, reason := range reasons {
			e := entry{reason, listed(abouts[reason])}
			if _, ok := found[e]; !ok {
				order = append(order, e)
			}
			found[e] = append(found[e], place{s.Name, looks[reason]})
		}
	}
	var out []line
	for _, e := range order {
		places := found[e]
		concerned := fmt.Sprintf("For %d of %s", len(places), what.count(len(steps)))
		if len(steps) == 1 {
			concerned = "For this " + what.one
		}
		l := line{Text: fmt.Sprintf("%s: %s This concerns %s.", concerned, say(p.words, "reason", openWords, e.reason), e.about)}
		l.Names.Of = what
		same := !slices.ContainsFunc(places, func(at place) bool { return at.look != places[0].look })
		if same {
			l.Look = places[0].look
		}
		if !same || len(places) < len(steps) {
			for _, at := range places {
				name := at.step
				if !same {
					name += ": look at " + at.look
				}
				l.Names.Items = append(l.Names.Items, name)
			}
		}
		out = append(out, l)
	}
	return out
}
