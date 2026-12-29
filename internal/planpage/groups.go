package planpage

import (
	"fmt"
	"slices"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// group is one row of the table and one box of the picture: a planned pull request, or the forced
// versions of one part that stand on the same one, each a planned pull request of its own.
type group struct {
	units []plan.Unit
	on    *group // what it stands on, nil for the first
	above []*group
	name  string // "PR 2", "B, 1 of 2"
	title string
}

func (g *group) first() plan.Unit { return g.units[0] }

func (g *group) forced() bool { return g.first().Kind == plan.UnitForced }

// beside says whether a group stands next to the stack: nothing stands on it that is no forced
// version, and it is one or a runtime.
func (g *group) beside() bool {
	return g.forced() || g.first().Kind == plan.UnitRuntime && len(g.above) == 0
}

// steps gives the steps of a group in the order of the record.
func (p *project) stepsOf(g *group) []plan.Step {
	var out []plan.Step
	for _, u := range g.units {
		for _, id := range u.Steps {
			out = append(out, p.steps[stepKey{u.Place, id}])
		}
	}
	return out
}

func (p *project) group() []*group {
	type part struct {
		place string
		on    *group
	}
	at := map[string]*group{}
	forced := map[part]*group{}
	var out []*group
	for _, u := range p.Units {
		on := at[u.Parent]
		if u.Kind == plan.UnitForced {
			// A forced version that needs another one stands beside the same pull request as that one.
			if on != nil && on.forced() {
				on = on.on
			}
			if same := forced[part{u.Place, on}]; same != nil {
				same.units, at[u.ID] = append(same.units, u), same
				continue
			}
		}
		g := &group{units: []plan.Unit{u}, on: on}
		at[u.ID] = g
		if u.Kind == plan.UnitForced {
			forced[part{u.Place, on}] = g
		}
		if on != nil {
			on.above = append(on.above, g)
		}
		out = append(out, g)
	}
	p.nameGroups(out)
	return out
}

// nameGroups numbers the common trunk through, and the stack of each option by itself.
func (p *project) nameGroups(groups []*group) {
	letters := map[string]string{plan.PlaceOptionA: "A", plan.PlaceOptionB: "B"}
	total, at := map[string]int{}, map[string]int{}
	for _, g := range groups {
		if !g.beside() {
			total[g.first().Place]++
		}
	}
	for _, g := range groups {
		place := g.first().Place
		switch {
		case g.forced() && g.on != nil:
			g.name = "Beside " + g.on.name
		case g.beside():
			g.name = "Beside"
		default:
			at[place]++
			if letter := letters[place]; letter != "" {
				g.name = fmt.Sprintf("%s, %d of %d", letter, at[place], total[place])
			} else {
				g.name = fmt.Sprintf("PR %d", at[place])
			}
		}
		g.title = p.titleOf(g)
	}
}

func (p *project) titleOf(g *group) string {
	u := g.first()
	switch u.Kind {
	case plan.UnitTests:
		return "Tests that can fail"
	case plan.UnitRemovals:
		return "Removals"
	case plan.UnitRuntime:
		return runtimeTitle(p.runtime(u.Runtime))
	case plan.UnitForced:
		title := forcedNoun.count(len(g.units))
		if u.Place == plan.PlaceOptionA {
			title += ", only for Option A"
		}
		return title
	case plan.UnitSteps:
	default:
		p.missing("kind of pull request", u.Kind)
	}
	title := "Upgrades"
	inside := func(s plan.Step) bool { return s.Line == plan.LineInside || s.Line == plan.LineNoValue }
	switch steps := p.stepsOf(g); {
	case u.Place == plan.PlaceOptionB:
		title = "Major upgrade"
	case u.Place == plan.PlaceOptionA:
		title = "Upgrades of Option A"
	case p.Shape == plan.ShapeFork:
		title = "Common upgrades"
	case p.VersionsStateLines && !slices.ContainsFunc(steps, func(s plan.Step) bool { return !inside(s) }):
		title = "Upgrades inside their line"
	}
	if g.on != nil && g.on.first().Kind == plan.UnitRuntime {
		title += ", on the new " + p.runtime(g.on.first().Runtime).Name
	}
	return title
}

func (p *project) runtime(id string) plan.Runtime {
	i := slices.IndexFunc(p.Runtimes, func(r plan.Runtime) bool { return r.ID == id })
	return p.Runtimes[i]
}

func runtimeTitle(r plan.Runtime) string {
	switch {
	case r.Change == plan.ChangeBuild:
		return "Change the build of " + r.Name + ", keep the line" + spaced(r.Line)
	case r.Line != "" && r.TargetLine != "":
		return fmt.Sprintf("Raise %s from %s to %s", r.Name, r.Line, r.TargetLine)
	case r.TargetLine != "":
		return fmt.Sprintf("Raise %s to %s", r.Name, r.TargetLine)
	}
	return "Raise " + r.Name
}

func spaced(text string) string {
	if text == "" {
		return ""
	}
	return " " + text
}

// waitingFor gives the steps that stand above a runtime, in the order of the record.
func (p *project) waitingFor(g *group) []plan.Step {
	var out []plan.Step
	for _, above := range g.above {
		out = append(append(out, p.stepsOf(above)...), p.waitingFor(above)...)
	}
	return out
}

// own says whether a group has a mark by itself and not from what it stands on.
func own(g *group, mark string) bool {
	switch u := g.first(); mark {
	case plan.MarkRuntime:
		return u.Kind == plan.UnitRuntime
	case plan.MarkForcedVersion:
		return u.Kind == plan.UnitForced
	default:
		return u.Kind == plan.UnitSteps
	}
}

// asksForWord says whether a planned pull request has a mark that asks for the owner's word.
func (p *project) asksForWord() bool {
	return slices.ContainsFunc(p.Units, func(u plan.Unit) bool {
		return slices.ContainsFunc(u.Marks, func(mark string) bool { return say(p.words, "mark", markWords, mark).AsksForWord })
	})
}

// tags gives the labels of a group, each once.
func (p *project) tags(g *group) []tag {
	out := []tag{{"planned", "planned"}}
	for _, mark := range g.first().Marks {
		text := say(p.words, "mark", markWords, mark)
		if t := (tag{text.Tag, text.Class}); !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out
}

// sentences gives what is true today of the marks of a group that fit, and where a mark comes from
// when it is not the group's own.
func (p *project) sentences(g *group, fits func(markText) bool) []string {
	var out []string
	for _, mark := range g.first().Marks {
		if !fits(say(p.words, "mark", markWords, mark)) {
			continue
		}
		text := say(p.words, "mark", markWords, mark).Sentence
		from := ""
		switch mark {
		case plan.MarkRuntime:
			from = markOfRaise
		case plan.MarkMigration:
			from = markOfUpgrade
			if !p.leavesStated() {
				text = unstatedMajor
			}
		}
		if from != "" && !own(g, mark) {
			text += " " + from
		}
		out = append(out, text)
	}
	return out
}

func everyMark(markText) bool { return true }

func asksForWord(m markText) bool { return m.AsksForWord }

// majorBelow gives the major upgrade that a group stands on, or nil.
func majorBelow(g *group) *group {
	for on := g.on; on != nil; on = on.on {
		if own(on, plan.MarkMigration) && slices.Contains(on.first().Marks, plan.MarkMigration) {
			return on
		}
	}
	return nil
}

// leavesStated says whether an ordinary step of Option B is known to leave its line. Such a step can
// also stand there because nobody knows.
func (p *project) leavesStated() bool {
	return slices.ContainsFunc(p.Steps, func(s plan.Step) bool {
		return s.Place == plan.PlaceOptionB && s.Forced == plan.ForcedNo && s.Line == plan.LineLeaves
	})
}
