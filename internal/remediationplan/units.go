package remediationplan

import (
	"fmt"
	"slices"
)

// planPlaces is the reading order of the places.
var planPlaces = []string{PlaceCommon, PlaceOptionA, PlaceOptionB}

type stepKey struct{ place, id string }

// graph is the relation "needs" between placed steps, by their position.
type graph struct {
	index map[stepKey]int
	needs [][]int
	// all[i][j] says that step i needs step j, directly or through others.
	all [][]bool
}

func newGraph(steps []Step) graph {
	g := graph{index: map[stepKey]int{}, needs: make([][]int, len(steps)), all: make([][]bool, len(steps))}
	for i, s := range steps {
		g.index[stepKey{s.Place, s.ID}] = i
	}
	for i, s := range steps {
		for _, id := range s.Needs {
			need, own := g.index[stepKey{s.Place, id}]
			if !own {
				need = g.index[stepKey{PlaceCommon, id}]
			}
			g.needs[i] = append(g.needs[i], need)
		}
	}
	for i := range steps {
		g.all[i] = make([]bool, len(steps))
		next := slices.Clone(g.needs[i])
		for len(next) > 0 {
			j := next[0]
			next = next[1:]
			if !g.all[i][j] {
				g.all[i][j] = true
				next = append(next, g.needs[j]...)
			}
		}
	}
	return g
}

// order keeps the planner's order, but holds a step back until what it needs
// stands before it. Steps that need each other do not hold each other back.
func (g graph) order(members []int) []int {
	var out []int
	left := slices.Clone(members)
	for len(left) > 0 {
		next := slices.IndexFunc(left, func(i int) bool {
			return !slices.ContainsFunc(left, func(j int) bool { return g.all[i][j] && !g.all[j][i] })
		})
		out = append(out, left[next])
		left = slices.Delete(left, next, next+1)
	}
	return out
}

// stack builds the units one after the other, a parent before its children.
type stack struct {
	steps  []Step
	graph  graph
	units  []Unit
	parent []int // of each unit, -1 for the first
	at     []int // the unit of each step, -1 until it has one
	failed *Open
}

// stackUnits puts the placed steps into planned pull requests.
func stackUnits(steps []Step, runtimes []Runtime) ([]Unit, *Open) {
	needed, bad := neededRuntime(steps)
	if bad != nil {
		return nil, bad
	}
	b := &stack{steps: steps, graph: newGraph(steps), at: slices.Repeat([]int{-1}, len(steps))}
	above, runtimePlace := b.aboveRuntime()
	removal := b.removals(above)

	below := b.add(Unit{ID: UnitTests, Kind: UnitTests, Place: PlaceCommon}, -1, nil)
	if members := b.members(func(i int) bool { return removal[i] }); len(members) > 0 {
		below = b.add(Unit{ID: UnitRemovals, Kind: UnitRemovals, Place: PlaceCommon}, below, members)
	}
	for _, r := range runtimes {
		if r.ID != needed {
			b.addRuntime(r.ID, PlaceCommon, below)
		}
	}
	trunk, runtime := below, -1
	for _, place := range planPlaces {
		in := func(i int) bool { return steps[i].Place == place && !removal[i] }
		ordinary := func(i int) bool { return in(i) && !isForced(steps[i]) }
		top := trunk
		if members := b.members(func(i int) bool { return ordinary(i) && !above[i] }); len(members) > 0 {
			top = b.add(Unit{ID: place, Kind: UnitSteps, Place: place}, trunk, members)
		}
		if place == PlaceCommon {
			trunk = top
		}
		if place == runtimePlace {
			runtime = b.addRuntime(needed, place, top)
		}
		if members := b.members(func(i int) bool { return ordinary(i) && above[i] }); len(members) > 0 {
			b.add(Unit{ID: place + "-on-runtime", Kind: UnitSteps, Place: place}, runtime, members)
		}
		for _, i := range b.members(func(i int) bool { return in(i) && isForced(steps[i]) }) {
			floor := top
			if above[i] {
				floor = runtime
			}
			b.add(Unit{ID: "forced:" + place + ":" + steps[i].ID, Kind: UnitForced, Place: place}, floor, []int{i})
		}
	}
	return b.units, b.failed
}

// neededRuntime gives the one runtime that steps are known to need, or "".
func neededRuntime(steps []Step) (string, *Open) {
	needed := ""
	for _, s := range steps {
		if s.Runtime.State != RuntimeNeeded {
			continue
		}
		if needed != "" && needed != s.Runtime.Runtime {
			return "", failed(CheckRuntime, fmt.Sprintf("%s needs runtime %s, and another step needs %s", label(s), s.Runtime.Runtime, needed))
		}
		needed = s.Runtime.Runtime
	}
	return needed, nil
}

// aboveRuntime says which steps stand above the runtime, and in which place the
// runtime stands, or "" when no step waits for it.
func (b *stack) aboveRuntime() ([]bool, string) {
	above := make([]bool, len(b.steps))
	place := ""
	for i, s := range b.steps {
		above[i] = s.Runtime.State == RuntimeNeeded
		for j, needs := range b.graph.all[i] {
			above[i] = above[i] || needs && b.steps[j].Runtime.State == RuntimeNeeded
		}
		switch {
		case !above[i]:
		case place == "" || place == s.Place:
			place = s.Place
		default:
			place = PlaceCommon
		}
	}
	if place != PlaceCommon {
		return above, place
	}
	// The runtime does not stand on an option's trunk. So the steps of an option
	// that are linked with a waiting one stand above the runtime with it.
	for again := true; again; {
		again = false
		for i, needs := range b.graph.needs {
			for _, j := range needs {
				if b.steps[i].Place == b.steps[j].Place && b.steps[i].Place != PlaceCommon && above[i] != above[j] {
					above[i], above[j], again = true, true, true
				}
			}
		}
	}
	return above, place
}

// removals says which steps the unit of the removals holds: the common ones
// that need nothing but one another.
func (b *stack) removals(above []bool) []bool {
	plain := make([]bool, len(b.steps))
	for i, s := range b.steps {
		plain[i] = s.Kind == KindRemove && s.Place == PlaceCommon && !isForced(s) && !above[i]
	}
	out := slices.Clone(plain)
	for i := range out {
		for j, needs := range b.graph.all[i] {
			out[i] = out[i] && (!needs || plain[j])
		}
	}
	return out
}

// members lists the steps that fit, in the order of a unit.
func (b *stack) members(fits func(int) bool) []int {
	var out []int
	for i := range b.steps {
		if fits(i) {
			out = append(out, i)
		}
	}
	return b.graph.order(out)
}

func (b *stack) addRuntime(id, place string, floor int) int {
	return b.add(Unit{ID: "runtime:" + id, Kind: UnitRuntime, Place: place, Runtime: id}, floor, nil)
}

// add puts a unit on the highest of the units that must be below it, with the
// marks of that one and its own.
func (b *stack) add(u Unit, floor int, members []int) int {
	parent := floor
	if floor >= 0 {
		parent = b.highest(append(b.mustBeBelow(members), floor), members)
		u.Parent = b.units[parent].ID
	}
	u.Steps, u.NeedsWord = []string{}, []string{}
	for _, i := range members {
		u.Steps = append(u.Steps, b.steps[i].ID)
		b.at[i] = len(b.units)
	}
	own := map[string]bool{
		WordRuntime:       u.Kind == UnitRuntime,
		WordForcedVersion: u.Kind == UnitForced,
		WordMigration:     u.Kind == UnitSteps && u.Place == PlaceOptionB,
	}
	for _, word := range []string{WordRuntime, WordForcedVersion, WordMigration} {
		if own[word] || parent >= 0 && slices.Contains(b.units[parent].NeedsWord, word) {
			u.NeedsWord = append(u.NeedsWord, word)
		}
	}
	b.units = append(b.units, u)
	b.parent = append(b.parent, parent)
	return len(b.units) - 1
}

// mustBeBelow lists the units that the steps need, and those that the forced
// versions above them need. A forced version stands on one unit only, so what
// it needs has to stand in one line. Only a unit that is there already can be
// below, and nothing stands on a forced version but another one that needs it.
func (b *stack) mustBeBelow(members []int) []int {
	var below []int
	for _, i := range members {
		for _, need := range b.graph.needs[i] {
			if at := b.at[need]; at >= 0 && (isForced(b.steps[i]) || b.units[at].Kind != UnitForced) {
				below = append(below, at)
			}
		}
		for f, s := range b.steps {
			if !isForced(s) || !b.graph.all[f][i] {
				continue
			}
			for _, need := range b.graph.needs[f] {
				if at := b.at[need]; at >= 0 && b.units[at].Kind != UnitForced {
					below = append(below, at)
				}
			}
		}
	}
	return below
}

// highest gives the unit that stands on all the others. Without one the steps
// need two units that do not stand on each other.
func (b *stack) highest(units, members []int) int {
	// A unit is added after all that it stands on, so the last one is the highest.
	top := slices.Max(units)
	chain := map[int]bool{}
	for u := top; u >= 0; u = b.parent[u] {
		chain[u] = true
	}
	for _, u := range units {
		if !chain[u] && b.failed == nil {
			b.failed = failed(CheckUnits, fmt.Sprintf("%s needs units %s and %s, and neither stands on the other",
				label(b.steps[members[0]]), b.units[u].ID, b.units[top].ID))
		}
	}
	return top
}
