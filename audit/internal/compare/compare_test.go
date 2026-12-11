package compare

import (
	"slices"
	"testing"
)

const advR = "GHSA-rrrr-rrrr-rrrr"

// A vulnerable copy whose route disappears while another copy of the same package appears
// under a new parent may simply have moved: no route-removal clear, no new install.
func TestCompareReparentedCopy(t *testing.T) {
	before := sideOf("rp-before", npmProject(graphOf([]node{{"node_modules/a", "a", "1.0.0"}, {"node_modules/c", "c", "1.0.0"},
		{"node_modules/vuln", "vuln", "1.0.0"}},
		[]edge{{"", "a", "node_modules/a"}, {"", "c", "node_modules/c"}, {"node_modules/a", "vuln", "node_modules/vuln"}}),
		rec("vuln", "1.0.0", adv(advR, "high", "<1.1.0"))))
	moved := sideOf("rp-moved", npmProject(graphOf([]node{{"node_modules/a", "a", "1.1.0"}, {"node_modules/c", "c", "1.0.0"},
		{"node_modules/vuln", "vuln", "1.0.0"}},
		[]edge{{"", "a", "node_modules/a"}, {"", "c", "node_modules/c"}, {"node_modules/c", "vuln", "node_modules/vuln"}}),
		rec("vuln", "1.0.0", adv(advR, "high", "<1.1.0"))))
	fixed := sideOf("rp-fixed", npmProject(graphOf([]node{{"node_modules/a", "a", "1.1.0"}, {"node_modules/c", "c", "1.0.0"},
		{"node_modules/vuln", "vuln", "1.1.0"}},
		[]edge{{"", "a", "node_modules/a"}, {"", "c", "node_modules/c"}, {"node_modules/c", "vuln", "node_modules/vuln"}})))
	removed := sideOf("rp-removed", npmProject(graphOf([]node{{"node_modules/a", "a", "1.1.0"}, {"node_modules/c", "c", "1.0.0"}},
		[]edge{{"", "a", "node_modules/a"}, {"", "c", "node_modules/c"}})))
	for _, tc := range []struct {
		name  string
		after *Side
		want  []string
		tally Tally
	}{
		// Key: one before copy and one after copy of vuln@1.0.0 share no declaring edge.
		{"same package under a new parent", moved, []string{"inconclusive/inconclusive/ambiguous"},
			Tally{BeforeAffected: 1, AfterAffected: 1, Inconclusive: 1, AmbiguousBefore: 1, AmbiguousAfter: 1, UnresolvedAfter: 1}},
		// Key: the new copy under c is 1.1.0, outside <1.1.0: the removal clears and the clean
		// copy is not a row.
		{"fixed copy under a new parent", fixed, []string{"cleared/copy/route_removed"}, Tally{BeforeAffected: 1, Cleared: 1}},
		// Control: the package is gone from the complete after graph.
		{"package removed", removed, []string{"cleared/copy/route_removed"}, Tally{BeforeAffected: 1, Cleared: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bound(before, tc.after)
			freeze(before, tc.after)
			res := run(t, before, tc.after, nil)
			if got := advisoryRows(res, "vuln"); !slices.Equal(got, tc.want) {
				t.Fatalf("rows %v, want %v", got, tc.want)
			}
			wantTally(t, "copy", res.Summary.Counts.Copy.Whole, tc.tally)
		})
	}
}

// A lineage conflict makes the pair incomparable: even a frozen source earns no clear.
func TestCompareConflictEarnsNoClear(t *testing.T) {
	mk := func(name, version string) *Side {
		g := graphOf([]node{{"node_modules/vuln", "vuln", version}}, []edge{{"", "vuln", "node_modules/vuln"}})
		var records []Record
		if version == "1.0.0" {
			records = append(records, rec("vuln", version, adv(advR, "high", "<1.1.0")))
		}
		return sideOf(name, npmProject(g, records...))
	}
	before, after := mk("cf-before", "1.0.0"), mk("cf-after", "1.1.0")
	bound(before, after)
	after.Capture.Declared.Lineage = "lineage-2"
	freeze(before, after)
	res := run(t, before, after, nil)
	if res.Summary.Status != "incomparable" || clears(res) != 0 || res.Summary.Counts.Copy.Whole.Cleared != 0 {
		t.Fatalf("conflict: status %s clears %d rows %v", res.Summary.Status, clears(res), advisoryRows(res, ""))
	}
	if r := rowsWith(res, KindAdvisory, "binding_conflict"); len(r) != 1 {
		t.Fatalf("conflict reason missing: %v", advisoryRows(res, ""))
	}
}
