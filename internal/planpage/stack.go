package planpage

import (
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
}

// orderOf gives the label of a planned pull request. One that is open after the work stands on the nearest one below it
// that is not merged. One that is decided keeps the label of the plan.
func (p *project) orderOf(u plan.Unit) orderView {
	on := p.standsOn(u)
	v := orderView{ID: p.labels[u.ID], Label: line{Text: labelIndependent}}
	if on != "" {
		v.Stacked, v.Label = true, line{Text: labelStacked, Links: []ref{{p.short[on], "#" + p.labels[on]}}}
	}
	if on != u.Parent {
		v.Says = fmt.Sprintf(belowMerged, capital(p.short[u.Parent]))
	}
	gone, needed := p.goneUnder(u)
	if gone == nil || !p.undecided(u) {
		return v
	}
	name := thatPull
	if gone.ID != on {
		name = capital(p.short[gone.ID])
	}
	if needed { // nobody has to point a pull request at another branch that is to be closed
		v.Says = sentences(p.saysGone(*gone, name), closeThis)
	} else {
		v.Says = sentences(v.Says, p.saysGone(*gone, name), buildThis)
	}
	return v
}

// undecided says whether a pull request exists and is neither merged nor closed.
func (p *project) undecided(u plan.Unit) bool {
	return p.stateOf(u) == plan.WorkOpen || p.stateOf(u) == plan.WorkReady
}

// standsOn gives the unit that the label of a planned pull request names, "" for an independent one.
func (p *project) standsOn(u plan.Unit) string {
	if p.undecided(u) {
		return p.notMergedBelow(u)
	}
	return u.Parent
}

// notMergedBelow gives the nearest unit below another one that is not merged, "" when there is none.
func (p *project) notMergedBelow(u plan.Unit) string {
	on := u.Parent
	for on != "" && p.stateOf(p.unit(on)) == plan.WorkMerged {
		on = p.unit(on).Parent
	}
	return on
}

// ---- when one is closed ----

// needsUnit says whether a planned pull request cannot be built without one below it: a step of it needs a step or the new
// runtime of that one, directly or through others. What stands there by choice of the plan or as a precaution can.
func (p *project) needsUnit(u, below plan.Unit) bool {
	lower := p.stepsOfUnit(below)
	return slices.ContainsFunc(p.stepsOfUnit(u), func(s plan.Step) bool {
		return slices.ContainsFunc(append(p.allNeeds(s), s), func(needed plan.Step) bool {
			if below.Kind == plan.UnitRuntime {
				return needed.Runtime.State == plan.RuntimeNeeded && needed.Runtime.Runtime == below.Runtime
			}
			return slices.ContainsFunc(lower, func(o plan.Step) bool { return keyOf(needed) == keyOf(o) })
		})
	})
}

// closing says what follows when a planned pull request is closed: which ones above it are closed too because they need it,
// and which ones are built again because they stand on it or on one of those.
func (p *project) closing(u plan.Unit) (closed, again []plan.Unit) {
	gone := map[string]bool{u.ID: true}
	for _, above := range p.allAbove(u) {
		if p.needsUnit(above, u) {
			gone[above.ID], closed = true, append(closed, above)
		} else if gone[above.Parent] {
			again = append(again, above)
		}
	}
	return closed, again
}

// goneUnder gives the pull request that was closed or not made and because of which one that is not decided cannot be
// merged as it is, and whether the latter needs the former. A need counts before a place in the stack, however far below it is.
func (p *project) goneUnder(u plan.Unit) (gone *plan.Unit, needed bool) {
	if !p.undecided(u) && p.stateOf(u) != "" {
		return nil, false
	}
	for at := u.Parent; at != ""; at = p.unit(at).Parent {
		if below := p.unit(at); p.requests[at].Gone() && p.needsUnit(u, below) {
			return &below, true
		}
	}
	on := p.notMergedBelow(u)
	if on == "" {
		return nil, false
	}
	below := p.unit(on)
	if p.requests[on].Gone() {
		return &below, false
	}
	if gone, needed = p.goneUnder(below); !needed { // the one below is not closed, so this one stays on it
		return nil, false
	}
	return gone, false
}

func (p *project) saysGone(u plan.Unit, name string) string {
	if p.stateOf(u) == plan.WorkNotMade {
		return fmt.Sprintf(isNotMade, name)
	}
	return fmt.Sprintf(isClosed, name)
}

// goneBelowOthers says which pull requests were closed or not made although others need them or are stacked on them.
func (p *project) goneBelowOthers() string {
	closed, again := map[string][]plan.Unit{}, map[string]int{}
	for _, u := range p.Units {
		if gone, needed := p.goneUnder(u); needed {
			closed[gone.ID] = append(closed[gone.ID], u)
		} else if gone != nil {
			again[gone.ID]++
		}
	}
	var out []string
	for _, u := range p.Units {
		too, n := closed[u.ID], again[u.ID]
		if len(too)+n == 0 {
			continue
		}
		out = append(out, p.saysGone(u, capital(p.short[u.ID])))
		if len(too) > 0 {
			out = append(out, closeNeedy.of(len(too), p.shortly(too)))
		}
		switch {
		case n > 0 && len(too) > 0:
			out = append(out, buildOthers.of(n))
		case n > 0:
			out = append(out, buildAll)
		}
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
	others, common := 0, 0
	for i, u := range p.Units {
		_, needed := p.goneUnder(u)
		switch {
		case needed || p.stateOf(u) == plan.WorkMerged || p.requests[u.ID].Gone():
		case p.trunk(u):
			trunk = append(trunk, strconv.Itoa(i+1)) // the trunk comes first in the record, and so on the page
		default:
			others++
			if u.Place == plan.PlaceCommon {
				common++
			}
		}
	}
	v := &stackView{words2: words2{Strong: stackedAll, Text: p.goneBelowOthers()}}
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

func keyOf(s plan.Step) stepKey { return stepKey{s.Place, s.ID} }

// needs says whether a step needs another one, directly or through others.
func (p *project) needs(s, other plan.Step) bool {
	return slices.ContainsFunc(p.allNeeds(s), func(needed plan.Step) bool { return keyOf(needed) == keyOf(other) })
}

// allNeeds gives the steps that a step needs, directly or through others.
func (p *project) allNeeds(s plan.Step) []plan.Step {
	var out []plan.Step
	seen, left := map[stepKey]bool{}, []plan.Step{s}
	for len(left) > 0 {
		at := left[0]
		left = left[1:]
		for _, id := range at.Needs {
			next := p.stepNamed(at.Place, id)
			if key := keyOf(next); !seen[key] {
				seen[key], out, left = true, append(out, next), append(left, next)
			}
		}
	}
	return out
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
		above := p.stackedOn(u)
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
func (p *project) shortly(units []plan.Unit) string {
	var out []string
	for _, u := range units {
		out = append(out, p.short[u.ID])
	}
	return someNames(out)
}
