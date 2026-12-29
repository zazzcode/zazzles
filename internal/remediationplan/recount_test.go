package remediationplan

import (
	"cmp"
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"testing"
)

// checkCounts works parts, ends and written_by_both out a second time, from the placed steps and the
// text of R11, R13 and R14, and calls no function of the package. So a clause that is lost in the
// package differs from it in every record that a test makes.
func checkCounts(t *testing.T, in ProjectInput, p Project) {
	t.Helper()
	parts, ends, written := []Part{}, []End{}, []Value{}
	if p.NoPlan == nil {
		parts, ends, written = partsAgain(in, p), endsAgain(in, p), writtenAgain(p)
	}
	if !reflect.DeepEqual(p.Parts, parts) {
		t.Errorf("parts %s\nwant  %s", inJSON(t, p.Parts), inJSON(t, parts))
	}
	if !reflect.DeepEqual(p.Ends, ends) {
		t.Errorf("ends %s\nwant %s", inJSON(t, p.Ends), inJSON(t, ends))
	}
	if !reflect.DeepEqual(p.WrittenByBoth, written) {
		t.Errorf("written by both %v, want %v, steps %s", p.WrittenByBoth, written, inJSON(t, p.Steps))
	}
}

func partsAgain(in ProjectInput, p Project) []Part {
	parts := []Part{}
	for _, place := range []string{"common", "option_a", "option_b"} {
		total, open, number := [2]int{}, [2]*Open{}, [2]int{}
		for _, s := range p.Steps {
			if s.Place != place {
				continue
			}
			kind := 0
			if s.Forced == "yes" || s.Forced == "not_known" {
				kind = 1
			}
			number[kind]++
			if s.Clears.Value != nil {
				total[kind] += *s.Clears.Value
			} else if open[kind] == nil {
				open[kind] = &Open{[2]string{"clears", "forced_clears"}[kind], "count_not_worked_out", s.Clears.Open.Look}
			}
		}
		if number == [2]int{} {
			continue
		}
		var sums [2]Count
		for kind := range sums {
			sums[kind] = Count{Value: &total[kind], Of: in.Affected.Of, Basis: "credited_in_audit_order"}
			if open[kind] != nil {
				sums[kind] = Count{Of: in.Affected.Of, Basis: "not_known", Open: open[kind]}
			}
		}
		if number[0] == len(p.Steps) {
			sums[0] = in.Plan.Cleared
		}
		parts = append(parts, Part{place, sums[0], sums[1]})
	}
	return parts
}

func endsAgain(in ProjectInput, p Project) []End {
	ends := []End{}
	if in.OptionA != nil {
		ends = append(ends, End{"option_a", in.OptionA.Cleared})
	}
	last := "common"
	for _, s := range p.Steps {
		if s.Place == "option_b" && s.Forced == "no" {
			last = "option_b"
		}
	}
	return append(ends, End{last, in.Plan.Cleared})
}

func writtenAgain(p Project) []Value {
	found := map[Value]bool{}
	for _, a := range p.Steps {
		for _, b := range p.Steps {
			if a.Place != "option_a" || b.Place != "option_b" {
				continue
			}
			for _, x := range a.Edits {
				for _, y := range b.Edits {
					texts, releases := x.After != "" && y.After != "", x.Target != "" && y.Target != ""
					differ := texts && x.After != y.After || !texts && releases && x.Target != y.Target
					// Two edits that start from two known texts are of two values under one name.
					differ = differ && (x.Before == y.Before || x.Before == "" || y.Before == "")
					if x.File != "" && x.File == y.File && x.Value == y.Value && x.Forces == y.Forces && !x.Removes && !y.Removes && differ {
						found[Value{x.File, x.Value, x.Forces}] = true
					}
				}
			}
		}
	}
	written := []Value{}
	for v := range found {
		written = append(written, v)
	}
	slices.SortFunc(written, func(a, b Value) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Value, b.Value), cmp.Compare(fmt.Sprint(a.Forces), fmt.Sprint(b.Forces)))
	})
	return written
}

// randomProject gives a plan of up to six steps, and every other time an Option A: any needs, any of
// the facts that place, group and count a step, and values that more than one step writes.
func randomProject(r *rand.Rand) ProjectInput {
	some := func(one int) bool { return r.Intn(one) == 0 }
	of := []string{OfAffectedCopies, OfPackages}[r.Intn(2)]
	rewrite := func(s *Step) {
		s.Kind, s.Edits, s.Open = KindRemove, nil, nil
		for range 1 + r.Intn(2) {
			e := Edit{File: "wanted.txt", Value: s.ID, Removes: some(4), Before: []string{"1.0.0", "1.0.0", "0.9.0", ""}[r.Intn(4)]}
			if some(3) {
				e.Value = "shared"
			}
			if some(6) {
				e.File = ""
			}
			e.Forces = (s.Forced != ForcedNo) != some(4)
			if !e.Removes {
				s.Kind = KindChange
				e.After, e.Target = []string{"", "~1.1", "~2.0", "2.0.0"}[r.Intn(4)], []string{"", "1.1.0", "2.0.0"}[r.Intn(3)]
			}
			s.Edits = append(s.Edits, e)
		}
		if s.Kind == KindRemove {
			s.Line = LineNoValue
		}
		for _, about := range []string{"edits.file", "edits.before", "edits.after", "edits.target"} {
			says(about, ReasonPackageManagerDecides)(s)
		}
	}
	counted := func(steps []Step) PlanInput {
		p := plan(steps...)
		if some(2) {
			p.Cleared = judged(7)
		}
		p.Cleared.Of = of
		return p
	}

	b := make([]Step, 1+r.Intn(6))
	for i := range b {
		s := step(string(rune('a' + i)))
		for j := range b {
			if i != j && some(5) {
				s.Needs = append(s.Needs, string(rune('a'+j)))
			}
		}
		for _, change := range []func(*Step){leaves, forced, waits} {
			if some(3) {
				change(&s)
			}
		}
		rewrite(&s)
		s.Clears = credit(r.Intn(4))
		if some(4) {
			s.Clears = openCount("the credit of " + s.ID)
			s.Clears.Open.Reason = ReasonClearsUnconfirmed
		}
		s.Clears.Of = of
		b[i] = s
	}
	in := withEngine(project(b...))
	in.Affected.Of, in.Plan = of, counted(b)
	if some(2) {
		return in
	}
	var a []Step
	gone := map[string]bool{}
	for _, s := range b {
		if gone[s.ID] = some(6); gone[s.ID] {
			continue
		}
		if some(3) {
			s.Line = LineInside
			rewrite(&s)
		}
		a = append(a, s)
	}
	for i := range a {
		a[i].Needs = slices.DeleteFunc(slices.Clone(a[i].Needs), func(id string) bool { return gone[id] })
	}
	in.Source, in.OptionA = SourcePlanner, ptr(counted(a))
	return in
}

// The records are held by build. This test shows that the random plans reach each clause of the counts.
func TestCountsWorkedOutTwice(t *testing.T) {
	r := rand.New(rand.NewSource(2029))
	met := map[string]int{"an open part": 0, "packages": 0, "the plan's own count": 0, "only forced versions, judged": 0,
		"a place with forced versions only": 0, "an option writes one value twice": 0, "written by both": 0,
		"removed in one option and written in the other": 0, "declared in one option and forced in the other": 0}
	for range 4000 {
		in := randomProject(r)
		p := build(t, in).Projects[0]
		if t.Failed() {
			return
		}
		if p.NoPlan != nil {
			continue
		}
		ordinary, writes, removed, kinds := map[string]int{}, map[string]int{}, map[string]bool{}, map[string]bool{}
		for _, s := range p.Steps {
			if s.Forced == ForcedNo {
				ordinary[s.Place]++
			}
			for _, e := range s.Edits {
				if e.Value == "shared" && e.File != "" && e.Removes {
					removed[s.Place] = true
				} else if e.Value == "shared" && e.File != "" {
					writes[s.Place]++
					kinds[fmt.Sprint(s.Place, " ", e.Forces)] = true
				}
			}
		}
		has := map[string]bool{
			"packages":                                       in.Affected.Of == OfPackages,
			"only forced versions, judged":                   len(ordinary) == 0 && in.Plan.Cleared.Basis == BasisEvaluated,
			"the plan's own count":                           len(p.Parts) == 1 && ordinary[p.Parts[0].Place] == len(p.Steps) && in.Plan.Cleared.Basis == BasisEvaluated,
			"written by both":                                len(p.WrittenByBoth) > 0,
			"an option writes one value twice":               writes[PlaceOptionA] > 0 && writes[PlaceOptionB] > 0 && writes[PlaceOptionA]+writes[PlaceOptionB] > 2,
			"removed in one option and written in the other": removed[PlaceOptionA] && writes[PlaceOptionB] > 0 || removed[PlaceOptionB] && writes[PlaceOptionA] > 0,
			"declared in one option and forced in the other": kinds["option_a false"] && kinds["option_b true"] || kinds["option_a true"] && kinds["option_b false"],
		}
		for _, part := range p.Parts {
			has["an open part"] = has["an open part"] || part.Clears.Value == nil || part.ForcedClears.Value == nil
			has["a place with forced versions only"] = has["a place with forced versions only"] || ordinary[part.Place] == 0
		}
		for name, is := range has {
			if is {
				met[name]++
			}
		}
	}
	for name, n := range met {
		if n < 25 {
			t.Errorf("%s: met in %d plans only", name, n)
		}
	}
	t.Log(met)
}
