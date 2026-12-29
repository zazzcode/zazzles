package remediationplan

import (
	"reflect"
	"testing"
)

func TestRecommend(t *testing.T) {
	row := func(at string, critical, high, moderate, low int) SeverityRow {
		return SeverityRow{At: at, Critical: critical, High: high, Moderate: moderate, Low: low}
	}
	fork := func(a, b SeverityRow) Project {
		evaluated := func(place string) End { return End{Place: place, Cleared: judged(1)} }
		return Project{Shape: ShapeFork, Ends: []End{evaluated(PlaceOptionA), evaluated(PlaceOptionB)},
			Beside: &Beside{Severity: []SeverityRow{row(AtToday, 9, 9, 9, 9), a, b}}}
	}
	upgrades := func(shape string, of Count, ends ...End) Project {
		return Project{Shape: shape, Ends: ends, Parts: []Part{{Place: PlaceCommon, Clears: credit(7)}, {Place: PlaceOptionB, Clears: of, ForcedClears: credit(5)}}}
	}
	a := func(critical, high, moderate, low int) SeverityRow {
		return row(PlaceOptionA, critical, high, moderate, low)
	}
	b := func(critical, high, moderate, low int) SeverityRow {
		return row(PlaceOptionB, critical, high, moderate, low)
	}
	creditedOnly := fork(a(1, 0, 0, 0), b(0, 0, 0, 0))
	creditedOnly.Ends[0].Cleared = credit(1)
	countOpen := fork(a(1, 0, 0, 0), b(0, 0, 0, 0))
	countOpen.Ends[1].Cleared = openCount("the plan")
	noSeverity := fork(a(1, 0, 0, 0), b(0, 0, 0, 0))
	noSeverity.Beside = nil
	noRow := fork(a(1, 0, 0, 0), b(0, 0, 0, 0))
	noRow.Beside.Severity = noRow.Beside.Severity[:2]
	oneEnd := fork(a(1, 0, 0, 0), b(0, 0, 0, 0))
	oneEnd.Ends = oneEnd.Ends[1:]

	three, two, one, none := credit(3), credit(2), credit(1), credit(0)
	for name, tc := range map[string]struct {
		p    Project
		want Recommendation
	}{
		"no plan":                          {Project{Shape: ShapeNone, NoPlan: &Open{}}, Recommendation{Rule: 1}},
		"one stack":                        {Project{Shape: ShapeOneStack}, Recommendation{Rule: 2, Place: PlaceCommon}},
		"on top, credited":                 {upgrades(ShapeMigrationOnTop, three), Recommendation{Rule: 3, Place: PlaceOptionB, Credit: &three}},
		"on top, credited with two":        {upgrades(ShapeMigrationOnTop, two), Recommendation{Rule: 3, Place: PlaceOptionB, Credit: &two}},
		"on top, credited with one":        {upgrades(ShapeMigrationOnTop, one), Recommendation{Rule: 3, Place: PlaceOptionB, Credit: &one}},
		"alone, credited with two":         {upgrades(ShapeMigrationAlone, two), Recommendation{Rule: 5, Place: PlaceOptionB, Credit: &two}},
		"alone, credited with one":         {upgrades(ShapeMigrationAlone, one), Recommendation{Rule: 5, Place: PlaceOptionB, Credit: &one}},
		"on top, credited with nothing":    {upgrades(ShapeMigrationOnTop, none), Recommendation{Rule: 4, Place: PlaceOptionA, Credit: &none}},
		"on top, a count that is open":     {upgrades(ShapeMigrationOnTop, openCount("a step")), Recommendation{Rule: 7}},
		"alone, credited":                  {upgrades(ShapeMigrationAlone, three), Recommendation{Rule: 5, Place: PlaceOptionB, Credit: &three}},
		"alone, credited with nothing":     {upgrades(ShapeMigrationAlone, none), Recommendation{Rule: 5, Credit: &none}},
		"alone, nothing, and a first stop": {upgrades(ShapeMigrationAlone, none, End{Place: PlaceOptionA}), Recommendation{Rule: 5, Place: PlaceOptionA, Credit: &none}},
		"alone, a count that is open":      {upgrades(ShapeMigrationAlone, openCount("a step")), Recommendation{Rule: 7}},

		"fork: fewer critical, more of all else": {fork(a(2, 0, 0, 0), b(1, 9, 9, 9)), Recommendation{Rule: 6, Place: PlaceOptionB, OptionA: ptr(a(2, 0, 0, 0)), OptionB: ptr(b(1, 9, 9, 9))}},
		"fork: more critical, fewer in all":      {fork(a(1, 9, 9, 9), b(2, 0, 0, 0)), Recommendation{Rule: 6, Place: PlaceOptionA, OptionA: ptr(a(1, 9, 9, 9)), OptionB: ptr(b(2, 0, 0, 0))}},
		"fork: fewer high, more in all":          {fork(a(1, 3, 0, 0), b(1, 2, 5, 5)), Recommendation{Rule: 6, Place: PlaceOptionB, OptionA: ptr(a(1, 3, 0, 0)), OptionB: ptr(b(1, 2, 5, 5))}},
		"fork: more high, fewer in all":          {fork(a(1, 2, 5, 5), b(1, 3, 0, 0)), Recommendation{Rule: 6, Place: PlaceOptionA, OptionA: ptr(a(1, 2, 5, 5)), OptionB: ptr(b(1, 3, 0, 0))}},
		"fork: fewer in all":                     {fork(a(1, 2, 0, 5), b(1, 2, 4, 0)), Recommendation{Rule: 6, Place: PlaceOptionB, OptionA: ptr(a(1, 2, 0, 5)), OptionB: ptr(b(1, 2, 4, 0))}},
		"fork: a tie, moderate against low":      {fork(a(1, 2, 3, 0), b(1, 2, 0, 3)), Recommendation{Rule: 6, Place: PlaceOptionA, OptionA: ptr(a(1, 2, 3, 0)), OptionB: ptr(b(1, 2, 0, 3))}},
		"fork: one end is a sum of credits":      {creditedOnly, Recommendation{Rule: 7, NotJudged: true}},
		"fork: one end has an open count":        {countOpen, Recommendation{Rule: 7, NotJudged: true}},
		"fork: no severity":                      {noSeverity, Recommendation{Rule: 7, NoSeverities: true}},
		"fork: one severity is missing":          {noRow, Recommendation{Rule: 7, NoSeverities: true}},
		"fork: Option A was not evaluated":       {oneEnd, Recommendation{Rule: 7, NotJudged: true}},
	} {
		if got := Recommend(tc.p); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %+v, want %+v", name, got, tc.want)
		}
	}

	// The shapes as Build makes them.
	for _, name := range []string{"F1", "F2"} {
		if !Recommend(rebuilt(t, name).Projects[0]).NoSeverities {
			t.Errorf("%s: both options were judged, and the answer does not say that only the severities are missing", name)
		}
	}
	for name, rules := range map[string][]int{"F1": {RuleNothingCompared}, "F2": {RuleNothingCompared}, "M2": {RuleMigrationAlone}, "N": {RuleNoPlan}} {
		var got []int
		for _, p := range rebuilt(t, name).Projects {
			got = append(got, Recommend(p).Rule)
		}
		if !reflect.DeepEqual(got, rules) {
			t.Errorf("%s: rules %v, want %v", name, got, rules)
		}
	}
	p, beside := forkOfFive(t)
	if got := Recommend(p.WithBeside(beside)); got.Rule != RuleFork || got.Place != PlaceOptionB || got.OptionA.Total() != 2 || got.OptionB.Total() != 1 {
		t.Errorf("a fork with its severities: %+v", got)
	}
}
