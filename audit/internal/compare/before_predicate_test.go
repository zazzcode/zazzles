package compare

import (
	"slices"
	"testing"
)

// one builds a side whose single direct dependency vuln is at version, with optional records.
func one(name, version string, records ...Record) *Side {
	g := graphOf([]node{{"node_modules/vuln", "vuln", version}}, []edge{{"", "vuln", "node_modules/vuln"}}, ".")
	return sideOf(name, npmProject(g, records...))
}

// The weaker live-feed basis clears an upgrade only while nothing in the changed state or the
// run conditions could explain the advisory's disappearance.
func TestCompareBeforePredicateGuards(t *testing.T) {
	before := func(name string) *Side { return one(name, "1.0.0", rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0"))) }
	t.Run("plain live upgrade clears on the weaker basis", func(t *testing.T) {
		b, a := before("bp-plain-before"), one("bp-plain-after", "1.1.0")
		bound(b, a)
		res := run(t, b, a, nil)
		if got := advisoryRows(res, "vuln"); !slices.Equal(got, []string{"cleared/copy/anchor+before_predicate"}) {
			t.Fatalf("rows %v", got)
		}
	})
	t.Run("a prerelease successor stays undecided", func(t *testing.T) {
		// Key: 1.1.0-beta.1 sorts below 1.1.0, so an audit tool still reports it under <1.1.0.
		b, a := before("bp-pre-before"), one("bp-pre-after", "1.1.0-beta.1")
		bound(b, a)
		res := run(t, b, a, nil)
		if clears(res) != 0 || len(rowsWith(res, KindAdvisory, "prerelease_successor")) != 1 {
			t.Fatalf("rows %v", advisoryRows(res, ""))
		}
	})
	t.Run("a new detector version stays undecided", func(t *testing.T) {
		b, a := before("bp-tool-before"), one("bp-tool-after", "1.1.0")
		a.Projects[0].ToolVersion = "12.3.0"
		bound(b, a)
		res := run(t, b, a, nil)
		if clears(res) != 0 || len(rowsWith(res, KindAdvisory, "detector_version_changed")) != 1 {
			t.Fatalf("rows %v", advisoryRows(res, ""))
		}
	})
	t.Run("a widened range reported after contradicts the clear", func(t *testing.T) {
		// Key: a second copy at 0.5.0 still reports A, now as <1.2.0, which covers the moved
		// copy's 1.1.0: the changed state itself says 1.1.0 is affected.
		mk := func(name, moved string, a Advisory) *Side {
			g := graphOf([]node{{"node_modules/vuln", "vuln", moved}, {"node_modules/x", "x", "1.0.0"}, {"node_modules/x/node_modules/vuln", "vuln", "0.5.0"}},
				[]edge{{"", "vuln", "node_modules/vuln"}, {"", "x", "node_modules/x"}, {"node_modules/x", "vuln", "node_modules/x/node_modules/vuln"}}, ".")
			records := []Record{rec("vuln", "0.5.0", a)}
			if moved == "1.0.0" {
				records = append(records, rec("vuln", "1.0.0", a))
			}
			return sideOf(name, npmProject(g, records...))
		}
		b := mk("bp-wide-before", "1.0.0", adv(advA, "high", "<1.1.0"))
		a := mk("bp-wide-after", "1.1.0", adv(advA, "high", "<1.2.0"))
		bound(b, a)
		res := run(t, b, a, nil)
		if len(rowsWith(res, KindAdvisory, "predicate_changed")) != 1 || slices.Contains(advisoryRows(res, "vuln"), "cleared/copy/anchor+before_predicate") {
			t.Fatalf("rows %v", advisoryRows(res, ""))
		}
	})
	t.Run("a met objective names the weaker basis", func(t *testing.T) {
		b, a := before("bp-obj-before"), one("bp-obj-after", "1.1.0")
		bound(b, a)
		res := run(t, b, a, &Objective{Schema: ObjectiveSchema, Kind: "all", BeforeID: b.ID, Scope: "all",
			Projects: []ObjectiveProject{{Dir: ".", Ecosystem: "npm", Members: []string{"."}}}})
		got := res.Summary.ObjectiveResult
		if got.Result != "met_in_compared_state" || !slices.Equal(got.Reasons, []string{"before_predicate_clears"}) {
			t.Fatalf("verdict %+v", got)
		}
		freeze(b, a)
		if got := run(t, b, a, &Objective{Schema: ObjectiveSchema, Kind: "all", BeforeID: b.ID, Scope: "all",
			Projects: []ObjectiveProject{{Dir: ".", Ecosystem: "npm", Members: []string{"."}}}}).Summary.ObjectiveResult; len(got.Reasons) != 0 {
			t.Fatalf("frozen verdict %+v carries a reason", got)
		}
	})
	t.Run("a renumbered advisory on the successor keeps the copy remaining", func(t *testing.T) {
		// Key: A clears on 1.1.0 but an unrelated B now reports 1.1.0: the copy is still affected.
		b, a := before("bp-renum-before"), one("bp-renum-after", "1.1.0", rec("vuln", "1.1.0", adv(advB, "high", "<1.2.0")))
		bound(b, a)
		res := run(t, b, a, nil)
		wantTally(t, "renumbered", res.Summary.Counts.Copy.Whole, Tally{BeforeAffected: 1, AfterAffected: 1, Remaining: 1, Survivors: 1})
	})
}
