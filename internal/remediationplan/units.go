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

// stack holds the units in reading order. The members of every unit are decided
// first, and then what it stands on.
type stack struct {
	steps []Step
	graph graph
	units []Unit
	holds [][]int // of each unit, its steps
	floor []int   // of each unit, the lowest that it can stand on, -1 for the first
	at    []int   // the unit of each step
}

// stackUnits puts the placed steps into planned pull requests.
func stackUnits(steps []Step, runtimes []Runtime) ([]Unit, *Open) {
	needed, bad := neededRuntime(steps)
	if bad != nil {
		return nil, bad
	}
	b := &stack{steps: steps, graph: newGraph(steps), at: make([]int, len(steps))}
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
	if bad := b.stand(); bad != nil {
		return nil, bad
	}
	return b.units, nil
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
		for i, all := range b.graph.all {
			for j, needs := range all {
				if needs && b.steps[i].Place == b.steps[j].Place && b.steps[i].Place != PlaceCommon && above[i] != above[j] {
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

// add puts a unit after the others and gives its position.
func (b *stack) add(u Unit, floor int, members []int) int {
	u.Steps = []string{}
	for _, i := range members {
		u.Steps = append(u.Steps, b.steps[i].ID)
		b.at[i] = len(b.units)
	}
	b.units = append(b.units, u)
	b.holds = append(b.holds, members)
	b.floor = append(b.floor, floor)
	return len(b.units) - 1
}

// stand gives each unit its parent and its marks. A unit stands on the highest
// of its floor, the units that its steps need, and the units that the forced
// versions above it need. Every question is asked of all that a step needs, also
// through others: how a plan spells its needs decides nothing.
func (b *stack) stand() *Open {
	needed := make([][]int, len(b.steps))
	for i := range b.steps {
		needed[i] = b.unitsNeeded(i)
	}
	lines := b.belowForced(needed)
	parent := make([]int, len(b.units))
	for u := range b.units {
		below := []int{b.floor[u]}
		// Only a unit that comes earlier in the reading order can be below.
		earlier := func(units []int) {
			for _, v := range units {
				if v < u {
					below = append(below, v)
				}
			}
		}
		for _, i := range b.holds[u] {
			earlier(needed[i])
			if x, y, apart := twoLines(below, parent); apart {
				return failed(CheckUnits, fmt.Sprintf("%s needs units %s and %s, and neither stands on the other",
					label(b.steps[i]), b.units[x].ID, b.units[y].ID))
			}
		}
		for f, line := range lines {
			if b.at[f] == u || slices.Contains(line, u) {
				earlier(line)
			}
		}
		parent[u] = slices.Max(below)
		b.mark(u, parent[u])
	}
	return nil
}

// belowForced lists for each step the units of ordinary steps before its own
// that share a line with it: those that the forced versions above it need, and
// for a forced version also those that it needs itself. A forced version stands
// on one unit only, so all that is below it has to stand in one line. A later
// unit cannot be below the step: it may belong to the other option.
func (b *stack) belowForced(needed [][]int) [][]int {
	lines := make([][]int, len(b.steps))
	for f, s := range b.steps {
		if !isForced(s) {
			continue
		}
		for g := range b.steps {
			if f != g && !b.graph.all[f][g] {
				continue
			}
			for _, u := range needed[f] {
				if u < b.at[g] && b.units[u].Kind != UnitForced && !slices.Contains(lines[g], u) {
					lines[g] = append(lines[g], u)
				}
			}
		}
	}
	return lines
}

// unitsNeeded lists the units of all that a step needs. Nothing stands on a
// forced version but another one that needs it.
func (b *stack) unitsNeeded(i int) []int {
	var out []int
	for j, needs := range b.graph.all[i] {
		if needs && (isForced(b.steps[i]) || !isForced(b.steps[j])) {
			out = append(out, b.at[j])
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// twoLines finds two of the units that do not stand on each other. A unit comes
// after all that it stands on, so the last one is the highest.
func twoLines(units, parent []int) (one, other int, apart bool) {
	top := slices.Max(units)
	chain := map[int]bool{}
	for u := top; u >= 0; u = parent[u] {
		chain[u] = true
	}
	off := slices.IndexFunc(units, func(u int) bool { return u >= 0 && !chain[u] })
	if off < 0 {
		return 0, 0, false
	}
	return units[off], top, true
}

// mark names the parent of a unit, and gives it the marks of that one and its own.
func (b *stack) mark(at, parent int) {
	u := &b.units[at]
	u.NeedsWord = []string{}
	if parent >= 0 {
		u.Parent = b.units[parent].ID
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
}
