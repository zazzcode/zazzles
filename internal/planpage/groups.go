package planpage

import (
	"fmt"
	"slices"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// group is one step of the path: a planned pull request, or several of one kind that a person decides one by one. These
// are the major upgrades of a place and its forced versions.
type group struct {
	units  []plan.Unit
	number int // its step on the path
	title  string
	ask    string // the ID of its decision, "" without one
}

func (g *group) first() plan.Unit { return g.units[0] }

func (g *group) forced() bool { return g.first().Kind == plan.UnitForced }

// stepsOf gives the steps of a group in the order of the record.
func (p *project) stepsOf(g *group) []plan.Step { return p.stepsOfUnits(g.units) }

func (p *project) stepsOfUnits(units []plan.Unit) []plan.Step {
	var out []plan.Step
	for _, u := range units {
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

// group makes the steps of the path from the planned pull requests. It keeps the order of the record, which is an order
// to merge them in.
func (p *project) group() []*group {
	var out []*group
	for _, u := range p.Units {
		if n := len(out); n > 0 && p.together(out[n-1].first(), u) {
			out[n-1].units = append(out[n-1].units, u)
			continue
		}
		out = append(out, &group{units: []plan.Unit{u}})
	}
	return out
}

// together says whether two planned pull requests, one after the other, are of one step of the path.
func (p *project) together(a, b plan.Unit) bool {
	return a.Place == b.Place && a.Kind == b.Kind && (a.Kind == plan.UnitForced || p.upgrades(a) && p.upgrades(b))
}

// upgrades says whether a planned pull request has a step that leaves its line, or of which nobody knows whether it does.
// Where versions state no line nobody can say so, and the steps stay together as updates do.
func (p *project) upgrades(u plan.Unit) bool { return len(p.upgradesOf(u)) > 0 }

func (p *project) upgradesOf(u plan.Unit) []plan.Step {
	if !p.VersionsStateLines || u.Kind != plan.UnitSteps {
		return nil
	}
	return slices.DeleteFunc(p.stepsOfUnit(u), func(s plan.Step) bool { return s.Line != plan.LineLeaves && s.Line != plan.LineNotStated })
}

func (p *project) unit(id string) plan.Unit {
	return p.Units[slices.IndexFunc(p.Units, func(u plan.Unit) bool { return u.ID == id })]
}

// stackedOn gives the planned pull requests right above another one.
func (p *project) stackedOn(u plan.Unit) []plan.Unit {
	return slices.DeleteFunc(slices.Clone(p.Units), func(above plan.Unit) bool { return above.Parent != u.ID })
}

// allAbove gives the planned pull requests above another one, also through others.
func (p *project) allAbove(u plan.Unit) []plan.Unit {
	on := map[string]bool{u.ID: true}
	var out []plan.Unit
	for _, above := range p.Units {
		if on[above.Parent] {
			on[above.ID], out = true, append(out, above)
		}
	}
	return out
}

// name numbers the steps and the pull requests in the order of the page, and gives each decision its ID.
func (p *project) name(id string) {
	fork := p.Shape == plan.ShapeFork
	step, pull, common := 0, 0, 0
	place := plan.PlaceCommon
	p.names, p.short, p.labels = map[string]string{}, map[string]string{}, map[string]string{}
	for i, g := range p.groups {
		if at := g.first().Place; fork && at != place { // each option goes on from the common steps
			if place == plan.PlaceCommon {
				common = step
			}
			step, pull, place = common, 0, at
		}
		step++
		g.number = step
		if g.forced() || g.first().Kind == plan.UnitRuntime {
			g.ask = fmt.Sprintf("%s-decision-%d", id, i+1)
		}
		g.title = p.titleOf(g)
		for _, u := range g.units {
			pull++
			p.short[u.ID], p.labels[u.ID] = fmt.Sprintf(requestShortly, pull), fmt.Sprintf("%s-%d", id, len(p.labels)+1)
			switch {
			case !fork:
				p.names[u.ID] = fmt.Sprintf(requestOf, pull, len(p.Units))
			case place == plan.PlaceCommon:
				p.names[u.ID] = fmt.Sprintf(requestInBoth, pull)
			default:
				of := len(slices.DeleteFunc(slices.Clone(p.Units), func(u plan.Unit) bool { return u.Place != place }))
				p.names[u.ID] = fmt.Sprintf(requestInOne, p.stopName(place), pull, of)
				p.short[u.ID] = p.names[u.ID]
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
	title, each := titleOfSteps(steps), len(g.units) > 1 && len(g.units) == len(steps)
	if each { // no package only comes with another one
		major := len(slices.DeleteFunc(slices.Clone(steps), func(s plan.Step) bool { return s.Line != plan.LineLeaves }))
		var parts []string
		if major > 0 {
			parts = append(parts, majorNoun.count(major))
		}
		if rest := len(steps) - major; rest > 0 {
			parts = append(parts, updateNoun.count(rest))
		}
		title = listed(parts)
	}
	if on := p.runtimeBelow(g.units); on != nil {
		title = fmt.Sprintf(titleOnNew, title, runtimeName(on.Name))
	}
	if each {
		title = fmt.Sprintf(titleOneEach, title)
	}
	return title
}

// runtimeBelow gives the change of a runtime on which some pull requests stand directly, nil when one of them does not.
func (p *project) runtimeBelow(units []plan.Unit) *plan.Runtime {
	if on := units[0].Parent; on != "" && p.unit(on).Kind == plan.UnitRuntime &&
		!slices.ContainsFunc(units, func(u plan.Unit) bool { return u.Parent != on }) {
		r := p.runtime(p.unit(on).Runtime)
		return &r
	}
	return nil
}

// titleOfSteps says how many updates, major upgrades and removals some steps are.
func titleOfSteps(steps []plan.Step) string {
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
	return listed(parts)
}

// packagesOf counts the packages of some steps. Two steps can be about one package.
func packagesOf(steps []plan.Step) int { return len(distinct(stepNames(steps).Items)) }

func (p *project) runtime(id string) plan.Runtime {
	i := slices.IndexFunc(p.Runtimes, func(r plan.Runtime) bool { return r.ID == id })
	return p.Runtimes[i]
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
func (p *project) waitingFor(g *group) []plan.Step { return p.stepsOfUnits(p.allAbove(g.first())) }

// leftOutLater says whether a group is merged only when the owner stops after Phase 1.
func (p *project) leftOutLater(g *group) bool {
	return p.phases() && g.first().Place == plan.PlaceOptionA
}
