package remediationplan

import (
	"fmt"
	"slices"
	"strings"
)

// isForced treats a version of which nobody knows whether a library accepts it
// as a forced one.
func isForced(s Step) bool { return s.Forced != ForcedNo }

// mayLeave says whether a step leaves the line of a version, or nobody knows whether it does.
func mayLeave(s Step) bool { return s.Line == LineLeaves || s.Line == LineNotStated }

// optionA gives the steps of Option A and how it was found. Without a second
// plan it is the plan without the steps that leave their line or may leave it,
// and without the steps that need one of those. Where versions state no line
// there is nothing to read it from, and it is the plan itself.
func optionA(in ProjectInput) ([]Step, string) {
	if in.OptionA != nil {
		return in.OptionA.Steps, OptionAEvaluated
	}
	if !in.VersionsStateLines {
		return in.Plan.Steps, OptionANotStated
	}
	out := map[string]bool{}
	for _, s := range in.Plan.Steps {
		out[s.ID] = mayLeave(s)
	}
	spread(out, in.Plan.Steps)
	left := func(s Step) bool { return out[s.ID] }
	return slices.DeleteFunc(slices.Clone(in.Plan.Steps), left), OptionADerived
}

// spread adds each step that needs a marked one to the marked ones.
func spread(marked map[string]bool, steps []Step) {
	isMarked := func(id string) bool { return marked[id] }
	for again := true; again; {
		again = false
		for _, s := range steps {
			if !marked[s.ID] && slices.ContainsFunc(s.Needs, isMarked) {
				marked[s.ID], again = true, true
			}
		}
	}
}

// place gives each step of the two plans its place: the steps of the plan in
// their order, then those that only Option A holds in theirs. When the plan has
// no ordinary step of its own, the options do not differ and all of it is common.
func place(plan, a []Step) []Step {
	inA, inPlan := map[string]Step{}, map[string]bool{}
	for _, s := range a {
		inA[s.ID] = s
	}
	differs := map[string]bool{}
	for _, s := range plan {
		inPlan[s.ID] = true
		other, both := inA[s.ID]
		differs[s.ID] = !both || !sameEdits(s.Edits, other.Edits)
	}
	for _, s := range a {
		differs[s.ID] = differs[s.ID] || !inPlan[s.ID]
	}
	spread(differs, slices.Concat(plan, a))

	own := func(s Step) bool { return differs[s.ID] && !isForced(s) }
	options := slices.ContainsFunc(plan, own)
	var placed []Step
	for _, s := range plan {
		s.Place = PlaceCommon
		if options && differs[s.ID] {
			s.Place = PlaceOptionB
		} else {
			// Both plans must find below it what they need for it.
			s.Needs, s.OrderUnknown = union(s.Needs, inA[s.ID].Needs), union(s.OrderUnknown, inA[s.ID].OrderUnknown)
		}
		placed = append(placed, s)
	}
	for _, s := range a {
		if options && differs[s.ID] {
			s.Place = PlaceOptionA
			placed = append(placed, s)
		}
	}
	return placed
}

// decisive has the facts of a step that a rule reads to give it a place, a unit or an order, beside
// its ID, its edits and its needs. A step that both plans hold with the same edits is one step only
// when these are the same in both. A fact that a new rule reads belongs in this list.
var decisive = []struct {
	name string
	of   func(Step) string
}{
	{"kind", func(s Step) string { return s.Kind }},
	{"forced", func(s Step) string { return s.Forced }},
	{"line", func(s Step) string {
		if isForced(s) {
			return "" // Each forced version stands apart, whatever line it is in.
		}
		return s.Line
	}},
	{"runtime", func(s Step) string { return strings.TrimSpace(s.Runtime.State + " " + s.Runtime.Runtime) }},
}

// undecided refuses a common step of which a decisive fact differs between the plans. It has one
// place and one set of facts, so one of the two would be lost.
func undecided(placed, a []Step) *Open {
	for _, s := range placed {
		i := slices.IndexFunc(a, func(o Step) bool { return o.ID == s.ID })
		if s.Place != PlaceCommon || i < 0 {
			continue
		}
		for _, fact := range decisive {
			if inA, inB := fact.of(a[i]), fact.of(s); inA != inB {
				return failed(CheckInput, fmt.Sprintf("%s: both plans write the same, and %s is %q in Option A and %q in Option B",
					label(s), fact.name, inA, inB))
			}
		}
	}
	return nil
}

// writtenDifferently says whether two edits of one value are known to write it differently: with
// another text when both texts are known, else with another release when both releases are. An
// edit that removes has neither (removalProblem), so it is never known to write another one. A
// lockfile can have one name in several versions: two edits that start from two known texts are
// not two writes of one value.
func writtenDifferently(a, b Edit) bool {
	if a.Before != "" && b.Before != "" && a.Before != b.Before {
		return false
	}
	if a.After != "" && b.After != "" {
		return a.After != b.After
	}
	return a.Target != "" && b.Target != "" && a.Target != b.Target
}

// sameEdits compares two lists of edits as sets. An edit is compared as a whole, with every field.
func sameEdits(a, b []Edit) bool {
	within := func(a, b []Edit) bool {
		return !slices.ContainsFunc(a, func(e Edit) bool { return !slices.Contains(b, e) })
	}
	return within(a, b) && within(b, a)
}

func union(a, b []string) []string {
	out := slices.Clone(a)
	for _, id := range b {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// hasOrdinary says whether an ordinary step stands in a place.
func hasOrdinary(steps []Step, place string) bool {
	return slices.ContainsFunc(steps, func(s Step) bool { return s.Place == place && !isForced(s) })
}

func shape(steps []Step) string {
	onlyA, onlyB := hasOrdinary(steps, PlaceOptionA), hasOrdinary(steps, PlaceOptionB)
	switch {
	case onlyA && onlyB:
		return ShapeFork
	case onlyB && hasOrdinary(steps, PlaceCommon):
		return ShapeMigrationOnTop
	case onlyB:
		return ShapeMigrationAlone
	}
	return ShapeOneStack
}
