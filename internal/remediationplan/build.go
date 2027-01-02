package remediationplan

import (
	"cmp"
	"fmt"
	"slices"
)

// Input is what Build makes a record from.
type Input struct {
	Identity Identity
	Projects []ProjectInput
}

// ProjectInput has the facts of one project and the steps of its plan. NoPlan
// says why there are none.
type ProjectInput struct {
	Dir, Ecosystem, Source string
	VersionsStateLines     bool
	NoPlan                 *Open
	Affected               Count
	Runtimes               []Runtime
	Plan                   PlanInput  // Option B, or the only plan
	OptionA                *PlanInput // nil: read off Plan
	Open                   []Open
}

// PlanInput is one plan: its steps in the planner's order, without a place, and
// what is cleared with all of them in place.
type PlanInput struct {
	Steps   []Step
	Cleared Count
}

// Build gives each project its places, shape, units and order. It returns an
// error only for an input that is wrong for the whole record. A project that a
// rule refuses has no plan and says which check failed.
func Build(in Input) (Record, error) {
	projects := slices.Clone(in.Projects)
	compare := func(a, b ProjectInput) int {
		return cmp.Or(cmp.Compare(a.Dir, b.Dir), cmp.Compare(a.Ecosystem, b.Ecosystem))
	}
	slices.SortFunc(projects, compare)
	r := Record{Schema: Schema, Algorithm: Algorithm, Identity: in.Identity, Projects: []Project{}}
	r.Identity.Inputs = list(in.Identity.Inputs)
	for i, p := range projects {
		if i > 0 && compare(projects[i-1], p) == 0 {
			return Record{}, fmt.Errorf("project %q (%s) is given twice", p.Dir, p.Ecosystem)
		}
		r.Projects = append(r.Projects, buildProject(p))
	}
	joinRuntimes(r.Projects)
	return r, nil
}

func buildProject(in ProjectInput) Project {
	// A refusal names the project first, because not every one is about a single step.
	refused := func(why *Open) Project {
		why.Look = "project " + in.Dir + ", " + why.Look
		return withoutPlan(in, why)
	}
	if bad := checkInput(in); bad != nil {
		return refused(bad)
	}
	if in.NoPlan != nil {
		return withoutPlan(in, in.NoPlan)
	}
	bad := checkCredits(in.Plan)
	if bad == nil && in.OptionA != nil {
		bad = checkCredits(*in.OptionA)
	}
	if bad != nil {
		return refused(bad)
	}
	a, found := optionA(in)
	steps := place(in.Plan.Steps, a)
	if in.OptionA != nil && !hasOrdinary(steps, PlaceOptionB) {
		return refused(failed(CheckInput, "Option A: it was given, and Option B has no ordinary step of its own"))
	}
	if bad := undecided(steps, a); bad != nil {
		return refused(bad)
	}
	units, bad := stackUnits(steps, in.Runtimes, in.VersionsStateLines)
	if bad == nil {
		bad = checkUnits(steps, units)
	}
	if bad != nil {
		return refused(bad)
	}
	p := newProject(in)
	p.Shape, p.OptionA, p.Units = shape(steps), found, units
	p.Ends, p.Parts, p.WrittenByBoth = ends(in, steps), parts(in.Plan, steps), writtenByBoth(steps)
	for _, s := range steps {
		s.Needs, s.Edits, s.Commands, s.Moves, s.Open = list(s.Needs), list(s.Edits), list(s.Commands), list(s.Moves), list(s.Open)
		p.Steps = append(p.Steps, s)
	}
	return p
}

// newProject has the facts of a project and no plan.
func newProject(in ProjectInput) Project {
	p := Project{Dir: in.Dir, Ecosystem: in.Ecosystem, Source: in.Source, VersionsStateLines: in.VersionsStateLines,
		Shape: ShapeNone, Affected: in.Affected, Ends: []End{}, Parts: []Part{}, WrittenByBoth: []Value{},
		Steps: []Step{}, Runtimes: []Runtime{}, Units: []Unit{}, Open: list(in.Open)}
	for _, r := range in.Runtimes {
		r.Open = list(r.Open)
		p.Runtimes = append(p.Runtimes, r)
	}
	return p
}

// withoutPlan gives a project without steps and the reason. Facts that break
// the form of the record are left out, so that the record stays readable.
func withoutPlan(in ProjectInput, why *Open) Project {
	if factsProblem(in) != "" {
		in.Source, in.Runtimes, in.Open = SourceNone, nil, nil
		if countProblem(in.Affected, in.Affected.Of) != "" {
			in.Affected = Count{Of: OfPackages, Basis: BasisNotKnown,
				Open: &Open{About: "affected", Reason: ReasonCountNotWorkedOut, Look: why.Look}}
		}
	}
	p := newProject(in)
	p.NoPlan = why
	return p
}

// parts counts what the steps of each place are credited with. A plan that
// stands in one place as a whole has its own count.
func parts(plan PlanInput, steps []Step) []Part {
	out := []Part{}
	for _, place := range planPlaces {
		var ordinary, forced []Step
		for _, s := range steps {
			switch {
			case s.Place != place:
			case isForced(s):
				forced = append(forced, s)
			default:
				ordinary = append(ordinary, s)
			}
		}
		if len(ordinary)+len(forced) == 0 {
			continue
		}
		part := Part{Place: place, Clears: sumOf(ordinary, plan.Cleared.Of, "clears"),
			ForcedClears: sumOf(forced, plan.Cleared.Of, "forced_clears")}
		if len(ordinary) == len(steps) {
			part.Clears = plan.Cleared
		}
		out = append(out, part)
	}
	return out
}

// sumOf adds the credits of steps. It is not known when one of them is not.
func sumOf(steps []Step, of, about string) Count {
	sum := 0
	for _, s := range steps {
		if s.Clears.Value == nil {
			return Count{Of: of, Basis: BasisNotKnown,
				Open: &Open{About: about, Reason: ReasonCountNotWorkedOut, Look: s.Clears.Open.Look}}
		}
		sum += *s.Clears.Value
	}
	return Count{Value: &sum, Of: of, Basis: BasisCredited}
}

// ends lists the places to stop whose count was worked out.
func ends(in ProjectInput, steps []Step) []End {
	var out []End
	if in.OptionA != nil {
		out = append(out, End{Place: PlaceOptionA, Cleared: in.OptionA.Cleared})
	}
	last := PlaceCommon
	if hasOrdinary(steps, PlaceOptionB) {
		last = PlaceOptionB
	}
	return append(out, End{Place: last, Cleared: in.Plan.Cleared})
}

// writtenByBoth lists the values that a step of Option A and a step of Option B
// are known to write differently.
func writtenByBoth(steps []Step) []Value {
	written := map[string]map[Value][]Edit{PlaceOptionA: {}, PlaceOptionB: {}}
	values := []Value{}
	for _, s := range steps {
		for _, e := range s.Edits {
			if s.Place == PlaceCommon || e.File == "" {
				continue
			}
			v := Value{File: e.File, Value: e.Value, Forces: e.Forces}
			written[s.Place][v] = append(written[s.Place][v], e)
			values = append(values, v)
		}
	}
	slices.SortFunc(values, func(a, b Value) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Value, b.Value), falseFirst(a.Forces, b.Forces))
	})
	same := func(v Value) bool {
		a, b := written[PlaceOptionA][v], written[PlaceOptionB][v]
		return !slices.ContainsFunc(a, func(x Edit) bool {
			return slices.ContainsFunc(b, func(y Edit) bool { return writtenDifferently(x, y) })
		})
	}
	return slices.DeleteFunc(slices.Compact(values), same)
}

func falseFirst(a, b bool) int {
	switch {
	case a == b:
		return 0
	case b:
		return -1
	}
	return 1
}

// list copies a list, so that an empty one is written as [] and the caller's
// stays its own.
func list[T any](items []T) []T { return append([]T{}, items...) }
