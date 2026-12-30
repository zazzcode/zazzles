package remediationplan

import (
	"math/rand"
	"slices"
	"strings"
	"testing"
)

func unsure(ids ...string) func(*Step) { return func(s *Step) { s.OrderUnknown = ids } }

func lineNotStated(s *Step) {
	s.Line = LineNotStated
	says("line", ReasonLineNotStated)(s)
}

func TestMajorUpgradesStandAlone(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   ProjectInput
		want []string
	}{
		{"no link", project(step("a", leaves), step("u"), step("b", leaves)),
			[]string{"tests", "common on tests: u", "major:option_b:a on common: a [migration]", "major:option_b:b on common: b [migration]"}},
		{"one needs the other", project(step("a", leaves, needs("b")), step("u"), step("b", leaves)),
			[]string{"tests", "common on tests: u", "option_b on common: b a [migration]"}},
		{"through a step inside its line", project(step("a", leaves), step("b", leaves), step("r", needs("a", "b")), step("c", leaves)),
			[]string{"tests", "major:option_b:a on tests: a b r [migration]", "major:option_b:c on tests: c [migration]"}},
		{"what both need is below them", project(step("u"), step("a", leaves, needs("u")), step("b", leaves, needs("u"))),
			[]string{"tests", "common on tests: u", "major:option_b:a on common: a [migration]", "major:option_b:b on common: b [migration]"}},
		{"a line that is not known", project(step("a", leaves), step("b", lineNotStated)),
			[]string{"tests", "major:option_b:a on tests: a [migration]", "major:option_b:b on tests: b [migration]"}},
		{"updates stay together", project(step("u"), step("v"), step("w", needs("u"))), []string{"tests", "common on tests: u v w"}},
		// A forced version that needs two of them stands on both, so they stand in one line.
		{"a forced version on two", project(step("a", leaves), step("b", leaves), step("c", leaves), step("f", forced, needs("a", "c"))),
			[]string{"tests", "major:option_b:a on tests: a [migration]", "major:option_b:b on tests: b [migration]",
				"major:option_b:c on major:option_b:a: c [migration]", "forced:option_b:f on major:option_b:c: f [forced_version migration]"}},
		{"and another one on two others", project(step("a", leaves), step("b", leaves), step("c", leaves),
			step("f", forced, needs("a", "c")), step("g", forced, needs("b", "c"))),
			[]string{"tests", "major:option_b:a on tests: a [migration]", "major:option_b:b on major:option_b:a: b [migration]",
				"major:option_b:c on major:option_b:b: c [migration]", "forced:option_b:f on major:option_b:c: f [forced_version migration]",
				"forced:option_b:g on major:option_b:c: g [forced_version migration]"}},
		// Both options start from the common steps, which are one line.
		{"common to both options", withOptionA(project(step("a", leaves), step("b", leaves), step("u"), step("own", leaves)), step("a", leaves), step("b", leaves), step("u"), step("x", leaves), step("y", leaves), step("z")),
			[]string{"tests", "common on tests: u", "major:common:a on common: a", "major:common:b on major:common:a: b",
				"option_a on major:common:b: z", "major:option_a:x on option_a: x", "major:option_a:y on option_a: y",
				"option_b on major:common:b: own [migration]"}},
	} {
		t.Log(tc.name)
		wantTree(t, planned(t, tc.in), tc.want...)
	}

	// Where versions state no line, no step is known to be a major upgrade.
	in := project(step("a", lineNotStated), step("b", lineNotStated))
	in.VersionsStateLines = false
	wantTree(t, planned(t, in), "tests", "common on tests: a b")
}

func TestRuntimeStandsOnTheTrunk(t *testing.T) {
	// Nothing waits, and the plan has a second phase: the runtime is its first change.
	p := planned(t, withEngine(project(step("u"), step("f", forced), step("a", leaves))))
	wantTree(t, p, "tests", "common on tests: u", "forced:common:f on common: f [forced_version]",
		"runtime:engine on common [runtime]", "option_b on common: a [migration]")
	if got := p.Units[3].Place; got != PlaceOptionB {
		t.Errorf("the runtime stands in %s", got)
	}
	// Without a second phase, or when a common step waits, it stands in the first one.
	for _, in := range []ProjectInput{project(step("u"), step("f", forced)), project(step("u"), step("f", forced, waits), step("a", leaves))} {
		if u := planned(t, withEngine(in)).Units[2]; u.Kind != UnitRuntime || u.Place != PlaceCommon || u.Parent != PlaceCommon {
			t.Errorf("the third unit is %+v", u)
		}
	}
	// It stands on the major upgrades that both options have.
	p = planned(t, withEngine(withOptionA(project(step("a", leaves), step("u"), step("own", leaves, waits)), step("a", leaves), step("u"), step("x"))))
	wantTree(t, p, "tests", "common on tests: u", "major:common:a on common: a", "option_a on major:common:a: x",
		"runtime:engine on major:common:a [runtime]", "option_b-on-runtime on runtime:engine: own [runtime migration]")
}

func TestUnknownOrderIsAPrecaution(t *testing.T) {
	// The two are not joined, and the later one stands on the earlier one, whichever of them has the entry.
	for _, steps := range [][]Step{
		{step("u"), step("a", leaves), step("b", leaves, unsure("a")), step("c", leaves)},
		{step("u"), step("a", leaves, unsure("b")), step("b", leaves), step("c", leaves)},
	} {
		wantTree(t, planned(t, project(steps...)), "tests", "common on tests: u", "major:option_b:a on common: a [migration]",
			"major:option_b:b on major:option_b:a: b [migration]", "major:option_b:c on common: c [migration]")
	}
	// c stands on both others, so these are one line.
	p := planned(t, project(step("a", leaves), step("b", leaves), step("c", leaves, unsure("a", "b"))))
	wantTree(t, p, "tests", "major:option_b:a on tests: a [migration]", "major:option_b:b on major:option_b:a: b [migration]",
		"major:option_b:c on major:option_b:b: c [migration]")
	// b waits. A unit has one parent, so a stands above the runtime with it.
	p = planned(t, withEngine(project(step("a", leaves), step("b", leaves, waits, unsure("a")), step("c", leaves))))
	wantTree(t, p, "tests", "runtime:engine on tests [runtime]", "option_b on tests: c [migration]",
		"major:option_b:a on runtime:engine: a [runtime migration]", "major:option_b:b on major:option_b:a: b [runtime migration]")

	// A common step has what either plan says, and the record is read back.
	r := build(t, withOptionA(project(step("m", leaves, unsure("own")), step("own", leaves)), step("m", leaves), step("x")))
	if got := r.Projects[0].Steps[0].OrderUnknown; !slices.Equal(got, []string{"own"}) {
		t.Errorf("order unknown %v", got)
	}
	r.Identity = handRecord(t, "M2").Identity
	if _, err := Decode([]byte(encoded(t, r))); err != nil {
		t.Errorf("not read back: %v", err)
	}

	for _, steps := range [][]Step{
		{step("a", leaves, unsure("a"))},
		{step("a", leaves, unsure("gone"))},
		{step("a", leaves), step("f", forced, unsure("a"))},
		{step("a", leaves, unsure("f")), step("f", forced)},
	} {
		refused(t, project(steps...), CheckInput, "is not known, and the two are no ordinary steps")
	}
}

// What a plan promises, asked of each made plan from its units alone: it can be merged in the order of
// its numbers, and nobody has to take a major upgrade or the runtime with a change that does not ask for it.
func TestEachUpgradeCanBeDecidedAlone(t *testing.T) {
	r := rand.New(rand.NewSource(2030))
	met := map[string]int{}
	for range 12000 {
		in := randomProject(r)
		in.OptionA = nil // The two spellings of one step in randomProject would refuse most plans.
		in.Plan.Steps = slices.Clone(in.Plan.Steps)
		for i := range in.Plan.Steps {
			s := &in.Plan.Steps[i]
			for _, other := range in.Plan.Steps[:i] {
				if s.Forced == ForcedNo && other.Forced == ForcedNo && !slices.Contains(s.Needs, other.ID) && r.Intn(6) == 0 {
					s.OrderUnknown = append(s.OrderUnknown, other.ID)
				}
			}
		}
		p := build(t, in).Projects[0]
		if t.Failed() {
			return
		}
		if p.NoPlan != nil {
			met["refused"]++
			continue
		}
		other := in
		other.Ecosystem = "another-name"
		if q := planned(t, other); !slices.Equal(tree(q), tree(p)) {
			t.Fatalf("another ecosystem gives %v, want %v", tree(q), tree(p))
		}
		alone(t, p, met)
		if t.Failed() {
			t.Fatalf("units %s\nsteps %s", strings.Join(tree(p), "\n  "), inJSON(t, p.Steps))
		}
	}
	for _, name := range []string{"majors in one unit", "majors apart", "on the runtime", "beside the runtime", "a precaution"} {
		if met[name] < 100 {
			t.Errorf("%s: met in %d plans", name, met[name])
		}
	}
	t.Log(met)
}

func alone(t *testing.T, p Project, met map[string]int) {
	t.Helper()
	at, unit := map[string]int{}, map[string]int{}
	for u, of := range p.Units {
		if parent, there := at[of.Parent]; of.Parent != "" && (!there || parent >= u) || of.Parent == "" && u > 0 {
			t.Errorf("unit %s stands on %q, which is no earlier one", of.ID, of.Parent)
		}
		at[of.ID] = u
		for _, id := range of.Steps {
			unit[id] = u
		}
	}
	stands := func(u, on int) bool {
		for u != on && p.Units[u].Parent != "" {
			u = at[p.Units[u].Parent]
		}
		return u == on
	}
	// related has the needs, and tied also the pairs of which the order is not known.
	related, tied := map[string][]string{}, map[string][]string{}
	tie := func(of map[string][]string, a, b string) { of[a], of[b] = append(of[a], b), append(of[b], a) }
	step := map[string]Step{}
	for _, s := range p.Steps {
		step[s.ID] = s
		for _, id := range s.Needs {
			tie(related, s.ID, id)
			tie(tied, s.ID, id)
		}
		for _, id := range s.OrderUnknown {
			met["a precaution"]++
			tie(tied, s.ID, id)
			if a, b := unit[s.ID], unit[id]; !stands(a, b) && !stands(b, a) {
				t.Errorf("%s and %s: the order is not known, and neither stands on the other", s.ID, id)
			}
		}
	}
	major := func(id string) bool { return p.VersionsStateLines && step[id].Line == LineLeaves }
	// reach follows one of the two through the steps that fit, from one step.
	reach := func(from string, of map[string][]string, fits func(string) bool) []string {
		found := []string{from}
		for i := 0; i < len(found); i++ {
			for _, id := range of[found[i]] {
				if fits(id) && !slices.Contains(found, id) {
					found = append(found, id)
				}
			}
		}
		return found
	}
	runtime := slices.IndexFunc(p.Units, func(u Unit) bool { return u.Kind == UnitRuntime })
	for u, of := range p.Units {
		in := func(id string) bool { return slices.Contains(of.Steps, id) }
		majors := slices.DeleteFunc(slices.Clone(of.Steps), func(id string) bool { return of.Kind != UnitSteps || !major(id) })
		if len(majors) > 0 {
			if linked := reach(majors[0], related, in); len(linked) != len(of.Steps) {
				t.Errorf("unit %s has steps that nothing links with %s", of.ID, majors[0])
			}
			met["majors apart"]++
		}
		if len(majors) > 1 {
			met["majors in one unit"]++
		}
		if of.Kind == UnitRuntime {
			if below := p.Units[at[of.Parent]]; below.Place != PlaceCommon || below.Kind != UnitTests && below.Kind != UnitRemovals && below.Kind != UnitSteps {
				t.Errorf("the runtime stands on %s", below.ID)
			}
		} else if runtime >= 0 && stands(u, runtime) {
			met["on the runtime"]++
			waiting := func(id string) bool { return step[id].Runtime.State == RuntimeNeeded }
			beside := func(id string) bool { return stands(unit[id], runtime) || stands(runtime, unit[id]) }
			for _, id := range of.Steps {
				if !slices.ContainsFunc(reach(id, tied, beside), waiting) {
					t.Errorf("%s stands on the runtime, and nothing that it is linked with waits", id)
				}
			}
		} else if runtime >= 0 {
			met["beside the runtime"]++
		}
	}
}
