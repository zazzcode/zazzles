package compare

import (
	"errors"
	"slices"
	"testing"
)

// TestBindRejectsProjectIdentity: a duplicate or unsafe project key in either side is an input
// integrity failure, never a lower-precision success.
func TestBindRejectsProjectIdentity(t *testing.T) {
	good := func() *Side { return sideOf("good", npmProject(graphOf(nil, nil), rec("a", "1.0.0"))) }
	duplicate := sideOf("dup", npmProject(graphOf(nil, nil), rec("a", "1.0.0")), npmProject(graphOf(nil, nil), rec("a", "1.0.0")))
	unsafe := good()
	unsafe.Projects[0].Dir = "../outside"
	for _, tc := range []struct {
		name, code    string
		before, after *Side
	}{
		{"duplicate before", "duplicate_project", duplicate, good()},
		{"duplicate after", "duplicate_project", good(), duplicate},
		{"unsafe before", "unsafe_project", unsafe, good()},
		{"unsafe after", "unsafe_project", good(), unsafe},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Bind(tc.before, tc.after, nil, nil)
			var ie *InputError
			if !errors.As(err, &ie) || ie.Code != tc.code {
				t.Fatalf("Bind error = %v, want %s", err, tc.code)
			}
		})
	}
}

// TestCompareLiveFeedFullFix: both nested copies move outside the affected range and the live
// feed no longer reports the advisory at all. Nothing evidences the predicate after, so both
// copies clear on the weaker before_predicate basis; with a common frozen source the same pair
// clears both copies on the frozen basis.
func TestCompareLiveFeedFullFix(t *testing.T) {
	after := func() *Side {
		g := graphOf([]node{{"node_modules/a", "a", "1.0.0"}, {"node_modules/b", "b", "1.0.0"},
			{"node_modules/a/node_modules/vuln", "vuln", "1.1.0"}, {"node_modules/b/node_modules/vuln", "vuln", "1.2.0"}},
			[]edge{{"", "a", "node_modules/a"}, {"", "b", "node_modules/b"},
				{"node_modules/a", "vuln", "node_modules/a/node_modules/vuln"}, {"node_modules/b", "vuln", "node_modules/b/node_modules/vuln"}}, ".")
		return sideOf("full-fix-after", npmProject(g))
	}
	before, live := nestedBefore(), after()
	bound(before, live)
	res := run(t, before, live, nil)
	if got, want := advisoryRows(res, "vuln"), []string{"cleared/copy/anchor+before_predicate", "cleared/copy/anchor+before_predicate"}; !slices.Equal(got, want) ||
		len(rowsWith(res, KindAdvisory, "successor_outside_before_predicate")) != 2 {
		t.Fatalf("live full fix rows %v, want %v", got, want)
	}
	wantTally(t, "live", res.Summary.Counts.Copy.Whole, Tally{BeforeAffected: 2, Cleared: 2})

	before, frozen := nestedBefore(), after()
	bound(before, frozen)
	freeze(before, frozen)
	res = run(t, before, frozen, nil)
	if got, want := advisoryRows(res, "vuln"), []string{"cleared/copy/anchor+frozen_source", "cleared/copy/anchor+frozen_source"}; !slices.Equal(got, want) {
		t.Fatalf("frozen full fix rows %v, want %v", got, want)
	}
	wantTally(t, "frozen", res.Summary.Counts.Copy.Whole, Tally{BeforeAffected: 2, Cleared: 2})
}
