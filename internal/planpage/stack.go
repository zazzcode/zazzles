package planpage

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// This file says on what each planned pull request stands, and why. The label of a box follows from the parent in the
// record alone. A need follows from what the steps need, and a precaution from what nobody knows of them. Any other parent
// is a choice of the plan.

// orderView is the label of a box: independent, or stacked on another pull request.
type orderView struct {
	ID      string
	Stacked bool
	Label   line
	// Says is what the work changed below it, "" for a plan.
	Says string
}

// stackView stands above the path: how the pull requests are merged.
type stackView struct {
	words2
	Explained bool // the first one of the page says what stacked means
	Lockfile  bool // that says too what a shared lockfile asks for
}

// orderOf gives the label of a planned pull request. One that is open after the work stands on the nearest one below it
// that was made and is not merged. One that is decided keeps the label of the plan.
func (p *project) orderOf(u plan.Unit) orderView {
	on := p.at(u).standsOn()
	v := orderView{ID: p.labels[u.ID], Label: line{Text: labelIndependent}}
	if on.in != nil {
		v.Stacked, v.Label = true, line{Text: labelStacked, Links: []ref{p.linkTo(on)}}
	}
	v.Says = p.passed(u, on)
	f, falls := p.falls(spot.request)[p.at(u)]
	if !falls || !p.undecided(u) {
		return v
	}
	var gone []string
	for _, below := range f.gone {
		name, says := thatPull, isClosed
		if below != on || v.Says != "" && !f.close { // a sentence about another one stands between
			name = capital(p.shortOf(below))
		}
		if below.request().State != plan.WorkClosed {
			says = mustClose
		}
		gone = append(gone, fmt.Sprintf(says, name))
	}
	if f.close { // nobody has to point a pull request at another branch that is to be closed
		v.Says = sentences(append(gone, closeThis)...)
	} else {
		v.Says = sentences(append(append([]string{v.Says}, gone...), buildThis.of(len(gone)))...)
	}
	return v
}

// undecided says whether a pull request exists and is neither merged nor closed.
func (p *project) undecided(u plan.Unit) bool { return p.at(u).undecided() }

func (s spot) undecided() bool {
	return s.request().State == plan.WorkOpen || s.request().State == plan.WorkReady
}

// standsOn gives the one that the label of a planned pull request names, none for an independent one.
func (s spot) standsOn() spot {
	on := s.below()
	for on.in != nil && s.undecided() && passes(on.request().State) {
		on = on.below()
	}
	return on
}

// passes says whether a pull request in this state is none that another one stands on: what a merged one brought is there, and
// one that was not made has no branch. So whatever exists above it was built without it.
func passes(state string) bool { return state == plan.WorkMerged || state == plan.WorkNotMade }

// passed says what lies between an open pull request and the one that it stands on: the nearest of each state, and of those
// that were not made the nearest one that it needs by the plan.
func (p *project) passed(u plan.Unit, on spot) string {
	var merged, notMade, needed string
	for at := p.at(u).below(); at != on; at = at.below() {
		switch name := capital(p.shortOf(at)); {
		case at.request().State == plan.WorkMerged && merged == "":
			merged = fmt.Sprintf(belowMerged, name)
		case at.request().State == plan.WorkNotMade && needed == "" && p.at(u).needs(at):
			needed = sentences(fmt.Sprintf(belowNotMade, name), neededByPlan)
		case at.request().State == plan.WorkNotMade && notMade == "":
			notMade = fmt.Sprintf(belowNotMade, name)
		}
	}
	return sentences(cmp.Or(needed, notMade), merged)
}

// ---- when one is closed ----

// fall says because of which closed ones a pull request cannot be merged as it was planned, the nearest first, and whether it
// has to be closed too. Then it names only the one that was closed.
type fall struct {
	gone  []spot
	close bool
}

// falls goes through the pull requests from the first one up. One that needs a closed one has to be closed too, because the
// owner closes whole pull requests, and from then on it counts as a closed one. Each other one is built again without every
// closed one below it. Nothing falls because of one that was not made. It asks all projects whose pull requests stand on each
// other.
func (p *project) falls(request func(spot) plan.Request) map[spot]fall {
	out := map[spot]fall{}
	for _, s := range p.stacked() {
		if request(s).State == plan.WorkMerged || request(s).Gone() {
			continue
		}
		var gone []spot
		for at := s.below(); at.in != nil && !out[s].close; at = at.below() {
			root := []spot{at}
			if out[at].close {
				root = out[at].gone
			} else if request(at).State != plan.WorkClosed {
				continue
			}
			if gone = append(gone, at); s.needs(at) {
				out[s] = fall{root, true}
			}
		}
		if len(gone) > 0 && !out[s].close {
			out[s] = fall{gone: gone}
		}
	}
	return out
}

// closing says what follows when a planned pull request is closed.
func (p *project) closing(u plan.Unit) map[spot]fall {
	return p.falls(func(s spot) plan.Request {
		if s == p.at(u) {
			return plan.Request{State: plan.WorkClosed}
		}
		return plan.Request{}
	})
}

// needs says whether a planned pull request needs one below it. Only a project that has both, or shares the lower one, can
// have a step that does.
func (s spot) needs(below spot) bool {
	u, found := s.in.seen(below)
	return found && s.in.needsUnit(s.in.unit(s.id), u)
}

// needsUnit says whether a step of a planned pull request needs a step or the new runtime of one below it.
func (p *project) needsUnit(u, below plan.Unit) bool {
	return slices.ContainsFunc(p.stepsOfUnit(u), func(s plan.Step) bool {
		if below.Kind == plan.UnitRuntime {
			return s.Runtime.State == plan.RuntimeNeeded && s.Runtime.Runtime == below.Runtime
		}
		return slices.ContainsFunc(p.stepsOfUnit(below), func(o plan.Step) bool {
			return slices.Contains(s.Needs, o.ID) && p.stepNamed(s.Place, o.ID).Place == o.Place
		})
	})
}

// closedBelowOthers says which pull requests were closed although others need them or are stacked on them.
func (p *project) closedBelowOthers(falls map[spot]fall) string {
	closed, stays := map[spot][]spot{}, map[spot]bool{}
	for _, u := range p.Units {
		f := falls[p.at(u)]
		for _, below := range f.gone {
			if f.close {
				closed[below] = append(closed[below], p.at(u))
			} else {
				stays[below] = true
			}
		}
	}
	var out []string
	for _, s := range p.stacked() {
		if too := closed[s]; len(too) > 0 {
			out = append(out, fmt.Sprintf(isClosed, capital(p.shortOf(s))), closeNeedy.of(len(too), p.shortly(too)))
		} else if stays[s] && !falls[s].close {
			out = append(out, fmt.Sprintf(isClosed, capital(p.shortOf(s))))
		}
	}
	if len(stays) > 0 {
		out = append(out, buildAbove)
	}
	return sentences(out...)
}

// trunk says whether a planned pull request is one that all others of its part come after: the tests, the removals and
// the common steps that wait for no runtime.
func (p *project) trunk(u plan.Unit) bool {
	switch u.Kind {
	case plan.UnitTests, plan.UnitRemovals:
		return true
	case plan.UnitSteps:
		return u.Place == plan.PlaceCommon && p.trunk(p.unit(u.Parent))
	}
	return false
}

// shared says whether a planned pull request is one that others are stacked on by choice of the plan: one of the trunk, or
// the updates of an option.
func (p *project) shared(u plan.Unit) bool {
	return p.trunk(u) || u.Kind == plan.UnitSteps && !p.upgrades(u)
}

// stack says in which order the pull requests are merged that are not decided yet. It is nil when nothing is stacked.
func (p *project) stack() *stackView {
	if len(p.Units) < 2 {
		return nil
	}
	var trunk []string
	others, common, falls := 0, 0, p.falls(spot.request)
	for i, u := range p.Units {
		switch {
		case falls[p.at(u)].close || p.stateOf(u) == plan.WorkMerged || p.requests[u.ID].Gone():
		case p.trunk(u):
			trunk = append(trunk, strconv.Itoa(i+1)) // the trunk comes first in the record, and so on the page
		default:
			others++
			if u.Place == plan.PlaceCommon {
				common++
			}
		}
	}
	v := &stackView{words2: words2{Strong: stackedAll, Text: sentences(p.closedBelowOthers(falls), p.afterAnother())}}
	numbers, rest := listed(trunk), ""
	switch {
	case others == 0 && len(trunk) > 0:
		v.Text = sentences(v.Text, mergeTrunk.of(len(trunk), numbers))
		return v
	case others == 0:
		return v
	case p.Shape == plan.ShapeFork && common > 0:
		rest = mergeCommonAndOption
	case p.Shape == plan.ShapeFork:
		rest = mergeOption
	default:
		rest = mergeOthers.of(others)
	}
	switch {
	case len(trunk) > 0:
		v.Text = sentences(v.Text, mergeFirst.of(len(trunk), numbers), fmt.Sprintf(mergeThen, rest))
	case v.Text != "":
		v.Text = sentences(v.Text, fmt.Sprintf(mergeThen, rest))
	default:
		v.Text = fmt.Sprintf(mergeNow, rest)
	}
	return v
}

// ---- why ----

// needs says whether a step needs another one, directly or through others.
func (p *project) needs(s, other plan.Step) bool {
	seen, left := map[stepKey]bool{}, []plan.Step{s}
	for len(left) > 0 {
		at := left[0]
		left = left[1:]
		for _, id := range at.Needs {
			next := p.stepNamed(at.Place, id)
			key := stepKey{next.Place, next.ID}
			if key == (stepKey{other.Place, other.ID}) {
				return true
			}
			if !seen[key] {
				seen[key], left = true, append(left, next)
			}
		}
	}
	return false
}

// notOrdered says whether nobody knows if one of two steps of a plan needs the other. One of them has it in the record.
func notOrdered(s, other plan.Step) bool {
	return slices.Contains(s.OrderUnknown, other.ID) || slices.Contains(other.OrderUnknown, s.ID)
}

// stepNamed gives the step that another one at the place names by its ID: one of the same place, or a common one.
func (p *project) stepNamed(place, id string) plan.Step {
	if s, ok := p.steps[stepKey{place, id}]; ok {
		return s
	}
	return p.steps[stepKey{plan.PlaceCommon, id}]
}

// linkedBy gives the names of the steps of two pull requests between which something holds.
func linkedBy(steps, below []plan.Step, holds func(s, other plan.Step) bool) (who, what []string) {
	for _, s := range steps {
		if slices.ContainsFunc(below, func(o plan.Step) bool { return holds(s, o) }) {
			who = append(who, code(s.Name))
		}
	}
	for _, o := range below {
		if slices.ContainsFunc(steps, func(s plan.Step) bool { return holds(s, o) }) {
			what = append(what, code(o.Name))
		}
	}
	return distinct(who), distinct(what)
}

// whyStacked says why the pull requests of a step stand on what is below them. The trunk has no reason of its own: the
// words above the path say that it comes first.
func (p *project) whyStacked(g *group) []string {
	var out, shared, waiting, chosen []string
	var runtime, base plan.Unit
	for _, u := range g.units {
		below, steps := p.unit(u.Parent), p.stepsOfUnit(u)
		if together := distinct(stepNames(p.upgradesOf(u)).Items); len(together) > 1 {
			shared = append(shared, fmt.Sprintf(shareOneRequest, someNames(together)))
		}
		if below.Kind == plan.UnitRuntime {
			waits := slices.DeleteFunc(slices.Clone(steps), func(s plan.Step) bool { return s.Runtime.State != plan.RuntimeNeeded })
			if len(waits) > 0 {
				runtime, waiting = below, append(waiting, stepNames(waits).Items...)
				continue
			}
		}
		who, what := linkedBy(steps, p.stepsOfUnit(below), p.needs)
		if len(who) > 0 {
			out = append(out, stackedNeed.of(len(who), someNames(who), someNames(notItself(what, who)), thatOne.of(len(what))))
			continue
		}
		if who, what := linkedBy(steps, p.stepsOfUnit(below), notOrdered); len(who) > 0 {
			out = append(out, stackedUnsure.of(len(who), someNames(who), someNames(notItself(what, who)), thatOne.of(len(what))))
			continue
		}
		if who := distinct(stepNames(steps).Items); p.shared(below) && !p.together(below, u) {
			base, chosen = below, append(chosen, u.ID)
		} else {
			out = append(out, stackedLine.of(len(who), someNames(who), p.changeOf(below, who...)))
		}
	}
	if waiting = distinct(waiting); len(waiting) > 0 {
		out = append([]string{stackedRuntime.of(len(waiting), someNames(waiting), p.changeOf(runtime))}, out...)
	}
	updates := base.Kind == plan.UnitSteps
	switch n := len(chosen); {
	case n == 0:
	case len(out) > 0 && updates:
		out = append(out, othersOnUpdates.of(n))
	case len(out) > 0:
		out = append(out, othersOnTests.of(n))
	case updates:
		out = append(out, stackedByChoice.of(len(g.units)))
	default:
		out = append(out, stackedOnTests)
	}
	return append(shared, out...)
}

// notItself names the packages that others are stacked on. Two changes can have one package, in two directories or as an
// upgrade and a forced version, and a package is not stacked on itself.
func notItself(what, who []string) []string {
	var out []string
	for _, name := range what {
		if slices.Contains(who, name) {
			name = fmt.Sprintf(otherChange, name)
		}
		out = append(out, name)
	}
	return out
}

// changeOf names what a planned pull request changes, inside a sentence about the packages that are stacked on it.
func (p *project) changeOf(u plan.Unit, who ...string) string {
	if u.Kind != plan.UnitRuntime {
		return someNames(notItself(distinct(stepNames(p.stepsOfUnit(u)).Items), who))
	}
	r := p.runtime(u.Runtime)
	if r.Change == plan.ChangeBuild {
		return runtimeTo(r)
	}
	return fmt.Sprintf(upgradeOfRuntime, runtimeName(r.Name))
}

// whatIsAbove says what stands on the pull requests of a step, and which of them can be closed alone.
func (p *project) whatIsAbove(g *group) []string {
	var out []string
	alone := 0
	for _, u := range g.units {
		above := p.at(u).above()
		switch {
		case len(above) == 0:
			alone++
		case len(g.units) == 1:
			out = append(out, areStackedOnIt.of(len(above), capital(p.shortly(above))))
		default:
			out = append(out, areStackedOn.of(len(above), capital(p.shortly(above)), p.short[u.ID]))
		}
	}
	switch {
	case alone == 0:
	case len(out) == 0:
		out = append(out, nothingAbove.of(alone))
	default:
		out = append(out, nothingAboveOthers.of(alone))
	}
	return out
}

// shortly names some pull requests inside a sentence.
func (p *project) shortly(spots []spot) string {
	var out []string
	for _, s := range spots {
		out = append(out, p.shortOf(s))
	}
	return someNames(out)
}
