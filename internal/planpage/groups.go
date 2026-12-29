package planpage

import (
	"fmt"
	"slices"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// group is one step of the path: a planned pull request, or the forced versions that stand on the same
// one, each a planned pull request of its own.
type group struct {
	units  []plan.Unit
	on     *group // what it stands on, nil for the first
	above  []*group
	number int // its step on the path, 0 for an optional one
	title  string
	ask    string            // the ID of its decision, "" without one
	below  map[string]string // the forced version that one of the group stands on, by their units
}

func (g *group) first() plan.Unit { return g.units[0] }

func (g *group) forced() bool { return g.first().Kind == plan.UnitForced }

// optional says whether a group is the change of a runtime on which nothing stands.
func (g *group) optional() bool { return g.first().Kind == plan.UnitRuntime && len(g.above) == 0 }

// beside says whether a group stands next to the trunk, so that no trunk stands on it.
func (g *group) beside() bool { return g.forced() || g.optional() }

// unitBelow gives the forced version that a unit stands on, in this group or in another one, "" without one.
func (g *group) unitBelow(u plan.Unit) string { return g.below[u.ID] }

// stepsOf gives the steps of a group in the order of the record.
func (p *project) stepsOf(g *group) []plan.Step {
	var out []plan.Step
	for _, u := range g.units {
		out = append(out, p.stepsOfUnit(u)...)
	}
	return out
}

func (p *project) stepsOfUnit(u plan.Unit) []plan.Step {
	var out []plan.Step
	for _, id := range u.Steps {
		out = append(out, p.steps[stepKey{u.Place, id}])
	}
	return out
}

// group makes the steps of the path from the planned pull requests, in the order of the page.
func (p *project) group() []*group {
	type part struct {
		place string
		on    *group
	}
	at := map[string]*group{}
	forced := map[part]*group{}
	var found []*group
	for _, u := range p.Units {
		on := at[u.Parent]
		if u.Kind == plan.UnitForced {
			// A forced version always stands on another pull request. One that needs another forced version stands beside
			// the same pull request as that one.
			below := ""
			if on.forced() {
				on, below = on.on, u.Parent
			}
			key := part{u.Place, on}
			same := forced[key]
			if same == nil {
				same = &group{on: on, below: map[string]string{}}
				forced[key], found = same, append(found, same)
				on.above = append(on.above, same)
			}
			same.units, at[u.ID] = append(same.units, u), same
			if below != "" {
				same.below[u.ID] = below
			}
			continue
		}
		g := &group{units: []plan.Unit{u}, on: on}
		at[u.ID] = g
		if on != nil {
			on.above = append(on.above, g)
		}
		found = append(found, g)
	}
	var out []*group
	for _, places := range p.columns() {
		out = append(out, ordered(found, places)...)
	}
	return out
}

// ordered gives the groups of some places as the page shows them: the forced versions right after what they
// stand on, and before the trunk when that is not here, and the optional ones last.
func ordered(groups []*group, places []string) []*group {
	here := func(g *group) bool { return slices.Contains(places, g.first().Place) }
	var out, last []*group
	for _, g := range groups {
		if here(g) && g.forced() && !here(g.on) {
			out = append(out, g)
		}
	}
	for _, g := range groups {
		switch {
		case !here(g) || g.forced():
			continue
		case g.optional():
			last = append(last, g)
			continue
		}
		out = append(out, g)
		for _, above := range groups {
			if here(above) && above.forced() && above.on == g {
				out = append(out, above)
			}
		}
	}
	return append(out, last...)
}

// name numbers the steps and the pull requests in the order of the page, and gives each decision its ID.
func (p *project) name(id string) {
	fork := p.Shape == plan.ShapeFork
	step, pull, common := 0, 0, 0
	place := plan.PlaceCommon
	p.names = map[string]string{}
	for i, g := range p.groups {
		if at := g.first().Place; fork && at != place { // each option goes on from the common steps
			if place == plan.PlaceCommon {
				common = step
			}
			step, pull, place = common, 0, at
		}
		if !g.optional() {
			step++
			g.number = step
		}
		if g.forced() || g.first().Kind == plan.UnitRuntime {
			g.ask = fmt.Sprintf("%s-decision-%d", id, i+1)
		}
		g.title = p.titleOf(g)
		for _, u := range g.units {
			pull++
			switch {
			case !fork:
				p.names[u.ID] = fmt.Sprintf(requestOf, pull, len(p.Units))
			case place == plan.PlaceCommon:
				p.names[u.ID] = fmt.Sprintf(requestInBoth, pull)
			default:
				of := len(slices.DeleteFunc(slices.Clone(p.Units), func(u plan.Unit) bool { return u.Place != place }))
				p.names[u.ID] = fmt.Sprintf(requestInOne, p.stopName(place), pull, of)
			}
		}
	}
}

func (p *project) titleOf(g *group) string {
	u, steps := g.first(), p.stepsOf(g)
	switch u.Kind {
	case plan.UnitTests:
		return titleTests
	case plan.UnitRemovals:
		return removalNoun.count(packagesOf(steps))
	case plan.UnitRuntime:
		return runtimeMove(p.runtime(u.Runtime))
	case plan.UnitForced:
		return forcedNoun.count(len(g.units))
	case plan.UnitSteps:
	default:
		p.missing(setRequest, u.Kind)
	}
	var removed, rest, major []plan.Step
	for _, s := range steps {
		if s.Kind == plan.KindRemove {
			removed = append(removed, s)
			continue
		}
		if rest = append(rest, s); s.Line == plan.LineLeaves {
			major = append(major, s)
		}
	}
	var parts []string
	switch {
	case len(rest) == 0:
	case len(major) == 0:
		parts = append(parts, updateNoun.count(len(rest)))
	case len(major) == len(rest):
		parts = append(parts, majorNoun.count(len(rest)))
	default:
		parts = append(parts, fmt.Sprintf(titleForMajor, packageNoun.count(packagesOf(rest))))
	}
	if len(removed) > 0 {
		parts = append(parts, removalNoun.count(packagesOf(removed)))
	}
	title := listed(parts)
	if g.on != nil && g.on.first().Kind == plan.UnitRuntime {
		r := p.runtime(g.on.first().Runtime)
		title = fmt.Sprintf(titleOnNew, title, runtimeName(r.Name))
	}
	return title
}

// packagesOf counts the packages of some steps. Two steps can be about one package.
func packagesOf(steps []plan.Step) int { return len(distinct(stepNames(steps).Items)) }

func (p *project) runtime(id string) plan.Runtime {
	i := slices.IndexFunc(p.Runtimes, func(r plan.Runtime) bool { return r.ID == id })
	return p.Runtimes[i]
}

// standsOn says whether a group stands on another one, also through others.
func (g *group) standsOn(other *group) bool {
	return g.on != nil && (g.on == other || g.on.standsOn(other))
}

// partSteps are the steps that one part of a plan has: the common pull requests, or what only one option has.
type partSteps struct {
	place string
	says  string // how a line about them begins, "" where the plan is one stack
	steps []plan.Step
}

// byPart splits steps by their part. Of two options only one is merged, so no number and no list of the page
// takes in the steps of both: what is counted or listed for a whole plan goes through here.
func (p *project) byPart(steps []plan.Step) []partSteps {
	var out []partSteps
	for _, place := range []string{plan.PlaceCommon, plan.PlaceOptionA, plan.PlaceOptionB} {
		part := partSteps{place: place, steps: stepsAt(steps, place)}
		switch {
		case p.Shape == plan.ShapeFork && place == plan.PlaceCommon:
			part.says = saysBoth
		case p.phases() && place == plan.PlaceOptionA:
			part.says = saysForStop
		case p.Shape == plan.ShapeFork || p.phases():
			part.says = fmt.Sprintf(saysPart, p.stopName(place))
		}
		if len(part.steps) > 0 {
			out = append(out, part)
		}
	}
	return out
}

func stepsAt(steps []plan.Step, place string) []plan.Step {
	return slices.DeleteFunc(slices.Clone(steps), func(s plan.Step) bool { return s.Place != place })
}

// waitingFor gives the steps that stand above a runtime, in the order of the record.
func (p *project) waitingFor(g *group) []plan.Step {
	var out []plan.Step
	for _, above := range p.groups {
		if above.standsOn(g) {
			out = append(out, p.stepsOf(above)...)
		}
	}
	return out
}

// leftOutLater says whether a group is merged only when the owner stops after Phase 1.
func (p *project) leftOutLater(g *group) bool {
	return p.phases() && g.first().Place == plan.PlaceOptionA
}
