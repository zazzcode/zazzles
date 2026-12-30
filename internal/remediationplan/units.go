package remediationplan

import (
	"fmt"
	"slices"
)

// planPlaces is the reading order of the places.
var planPlaces = []string{PlaceCommon, PlaceOptionA, PlaceOptionB}

type stepKey struct{ place, id string }

// graph has the relations between placed steps, by their position.
type graph struct {
	index map[stepKey]int
	needs [][]int
	// all[i][j] says that step i needs step j, directly or through others.
	all [][]bool
	// unsure[i] are the steps of which nobody knows whether i and they need each other.
	unsure [][]int
}

func newGraph(steps []Step) graph {
	g := graph{index: map[stepKey]int{}, needs: make([][]int, len(steps)), all: make([][]bool, len(steps)), unsure: make([][]int, len(steps))}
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
		for j, other := range steps {
			// A step of one option says nothing about the other option.
			inOnePlan := s.Place == other.Place || s.Place == PlaceCommon || other.Place == PlaceCommon
			if inOnePlan && slices.Contains(s.OrderUnknown, other.ID) {
				g.unsure[i], g.unsure[j] = append(g.unsure[i], j), append(g.unsure[j], i)
			}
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

// linked divides members into parts: steps that need each other, directly or through others, are in one.
// The members keep their order, and a part stands where its first one did.
func (g graph) linked(members []int) [][]int {
	var parts [][]int
	left := slices.Clone(members)
	for len(left) > 0 {
		part := []int{left[0]}
		for at := 0; at < len(part); at++ {
			for _, i := range left {
				if (g.all[i][part[at]] || g.all[part[at]][i]) && !slices.Contains(part, i) {
					part = append(part, i)
				}
			}
		}
		inPart := func(i int) bool { return slices.Contains(part, i) }
		parts = append(parts, slices.DeleteFunc(slices.Clone(left), func(i int) bool { return !inPart(i) }))
		left = slices.DeleteFunc(left, inPart)
	}
	return parts
}

// stack holds the units in reading order, which is also an order to merge them in. The members of
// every unit are decided first, and then what it stands on.
type stack struct {
	steps []Step
	// statesLines says whether versions of the project state a line that a step can leave.
	statesLines bool
	graph       graph
	units       []Unit
	holds       [][]int // of each unit, its steps
	floor       []int   // of each unit, the lowest that it can stand on, -1 for the first
	at          []int   // the unit of each step
}

// stackUnits puts the placed steps into planned pull requests. The tests, the removals and the common
// ordinary steps are the trunk. The runtime stands right on it, so that its problems show before other
// changes hide them, and only what waits for it stands on the runtime. The units of an option come after.
func stackUnits(steps []Step, runtimes []Runtime, statesLines bool) ([]Unit, *Open) {
	needed, bad := neededRuntime(steps)
	if bad != nil {
		return nil, bad
	}
	b := &stack{steps: steps, statesLines: statesLines, graph: newGraph(steps), at: make([]int, len(steps))}
	above, runtimePlace := b.aboveRuntime()
	removal := b.removals(above)

	trunk, runtime := b.add(Unit{ID: UnitTests, Kind: UnitTests, Place: PlaceCommon}, -1, nil), -1
	if members := b.members(func(i int) bool { return removal[i] }); len(members) > 0 {
		trunk = b.add(Unit{ID: UnitRemovals, Kind: UnitRemovals, Place: PlaceCommon}, trunk, members)
	}
	for _, place := range planPlaces {
		in := func(i int) bool { return steps[i].Place == place && !removal[i] }
		ordinary := func(waits bool) []int {
			return b.members(func(i int) bool { return in(i) && !isForced(steps[i]) && above[i] == waits })
		}
		if place == PlaceCommon {
			trunk = b.addSteps(place, place, trunk, ordinary(false))
		}
		if place == runtimePlace {
			runtime = b.addRuntimes(runtimes, needed, place, trunk)
		}
		top := trunk
		if place != PlaceCommon {
			top = b.addSteps(place, place, trunk, ordinary(false))
		}
		b.addSteps(place+"-on-runtime", place, runtime, ordinary(true))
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

// addSteps adds the units of ordinary steps of one place. The steps that no major upgrade is linked with
// share the first one. Each major upgrade has its own, on that one, because a person can refuse one and
// take another. It gives the unit that the rest of the place stands on. Both options start from the
// common steps, and a unit has one parent, so the major upgrades among those stand in one line.
func (b *stack) addSteps(id, place string, floor int, members []int) int {
	majors := slices.DeleteFunc(b.graph.linked(members), func(part []int) bool {
		return !b.statesLines || !slices.ContainsFunc(part, func(i int) bool { return mayLeave(b.steps[i]) })
	})
	together := slices.DeleteFunc(members, func(i int) bool { return slices.Contains(slices.Concat(majors...), i) })
	top := floor
	if len(together) > 0 {
		top = b.add(Unit{ID: id, Kind: UnitSteps, Place: place}, floor, together)
	}
	alone := len(together) == 0 && len(majors) == 1
	for _, part := range majors {
		u := Unit{ID: "major:" + place + ":" + b.steps[part[0]].ID, Kind: UnitSteps, Place: place}
		if alone {
			u.ID = id
		}
		at := b.add(u, top, part)
		if place == PlaceCommon {
			top = at
		}
	}
	return top
}

// addRuntimes adds the changes of the runtime, last the one that steps need, and gives that one.
func (b *stack) addRuntimes(runtimes []Runtime, needed, place string, floor int) int {
	at := -1
	add := func(id string) {
		at = b.add(Unit{ID: "runtime:" + id, Kind: UnitRuntime, Place: place, Runtime: id}, floor, nil)
	}
	for _, r := range runtimes {
		if r.ID != needed {
			add(r.ID)
		}
	}
	if needed != "" {
		add(needed)
	}
	return at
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

// aboveRuntime says which steps stand above the runtime, and in which place the runtime stands. What a
// waiting step needs besides the trunk stands above it too, because a unit has one parent only.
func (b *stack) aboveRuntime() ([]bool, string) {
	above := make([]bool, len(b.steps))
	for i, s := range b.steps {
		above[i] = s.Runtime.State == RuntimeNeeded
	}
	trunk := func(i int) bool { return b.steps[i].Place == PlaceCommon && !isForced(b.steps[i]) }
	for again := true; again; {
		again = false
		lift := func(i int) {
			if !above[i] {
				above[i], again = true, true
			}
		}
		for i := range b.steps {
			for j, needs := range b.graph.all[i] {
				if needs && above[j] {
					lift(i)
				}
				if needs && above[i] && !trunk(j) {
					lift(j)
				}
			}
			for _, j := range b.graph.unsure[i] {
				if above[i] && !trunk(j) {
					lift(j)
				}
			}
		}
	}
	return above, b.runtimePlace(above)
}

// runtimePlace is the common part when a step there waits, or when steps of both options do. The runtime
// is else the first change of the option that waits, or of Option B: a person who stops before that
// option keeps the runtime of today.
func (b *stack) runtimePlace(above []bool) string {
	waits, exists := map[string]bool{}, map[string]bool{}
	for i, s := range b.steps {
		exists[s.Place] = true
		waits[s.Place] = waits[s.Place] || above[i]
	}
	switch {
	case waits[PlaceCommon] || waits[PlaceOptionA] && waits[PlaceOptionB] || !exists[PlaceOptionB]:
		return PlaceCommon
	case waits[PlaceOptionA]:
		return PlaceOptionA
	}
	return PlaceOptionB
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
// of its floor, the units that its steps need, and the units that have to share
// a line with it. Every question is asked of all that a step needs, also
// through others: how a plan spells its needs decides nothing.
func (b *stack) stand() *Open {
	lines := b.lines()
	parent := make([]int, len(b.units))
	for u := range b.units {
		below := []int{b.floor[u]}
		for _, i := range b.holds[u] {
			below = append(below, b.earlier(u, b.unitsNeeded(i))...)
			if x, y, apart := twoLines(below, parent); apart {
				return failed(CheckUnits, fmt.Sprintf("%s needs units %s and %s, and neither stands on the other",
					label(b.steps[i]), b.units[x].ID, b.units[y].ID))
			}
		}
		parent[u] = slices.Max(append(below, lines[u]...))
		b.mark(u, parent[u])
	}
	return nil
}

// lines lists for each unit the ones before it that it has to stand on. A unit has one parent, so all
// that it stands on is one line: its floor, the units of the steps that it needs, and as a precaution
// those of which nobody knows whether it needs them. Each of these stands on the others before it. A
// forced version is no part of such a line, because nothing stands on one but another one that needs it.
func (b *stack) lines() [][]int {
	lines := make([][]int, len(b.units))
	for u, members := range b.holds {
		if b.floor[u] >= 0 {
			lines[u] = []int{b.floor[u]}
		}
		for _, i := range members {
			lines[u] = append(lines[u], b.earlier(u, b.unitsNeeded(i))...)
			for _, j := range b.graph.unsure[i] {
				lines[u] = append(lines[u], b.earlier(u, []int{b.at[j]})...)
			}
		}
	}
	// The last unit first: then all that stands on a unit has given it what they share.
	for u := len(lines) - 1; u >= 0; u-- {
		slices.Sort(lines[u])
		lines[u] = slices.Compact(lines[u])
		line := slices.DeleteFunc(slices.Clone(lines[u]), func(v int) bool { return b.units[v].Kind == UnitForced })
		for _, v := range lines[u] {
			lines[v] = append(lines[v], b.earlier(v, line)...)
		}
	}
	return lines
}

// earlier keeps the units that come before u in the reading order. Only those can be below it: a later
// one may belong to the other option.
func (b *stack) earlier(u int, units []int) []int {
	return slices.DeleteFunc(slices.Clone(units), func(v int) bool { return v >= u })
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
	u.Marks = []string{}
	if parent >= 0 {
		u.Parent = b.units[parent].ID
	}
	own := map[string]bool{
		MarkRuntime:       u.Kind == UnitRuntime,
		MarkForcedVersion: u.Kind == UnitForced,
		MarkMigration:     u.Kind == UnitSteps && u.Place == PlaceOptionB,
	}
	for _, mark := range []string{MarkRuntime, MarkForcedVersion, MarkMigration} {
		if own[mark] || parent >= 0 && slices.Contains(b.units[parent].Marks, mark) {
			u.Marks = append(u.Marks, mark)
		}
	}
}
