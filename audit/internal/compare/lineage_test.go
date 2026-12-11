package compare

import (
	"slices"
	"testing"
)

// The answer keys below were written by hand from the graph sketches before running the
// comparator.

const advA, advB = "GHSA-aaaa-aaaa-aaaa", "GHSA-bbbb-bbbb-bbbb"

// nested: package.json > a > vuln and package.json > b > vuln, two same-version copies.
func nestedBefore() *Side {
	g := graphOf([]node{{"node_modules/a", "a", "1.0.0"}, {"node_modules/b", "b", "1.0.0"},
		{"node_modules/a/node_modules/vuln", "vuln", "1.0.0"}, {"node_modules/b/node_modules/vuln", "vuln", "1.0.0"}},
		[]edge{{"", "a", "node_modules/a"}, {"", "b", "node_modules/b"},
			{"node_modules/a", "vuln", "node_modules/a/node_modules/vuln"}, {"node_modules/b", "vuln", "node_modules/b/node_modules/vuln"}}, ".")
	return sideOf("nested-before", npmProject(g, rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0"))))
}

func TestCompareCopyLineage(t *testing.T) {
	t.Run("nested copies, one parent upgraded, companion entry gone", func(t *testing.T) {
		// Key: a's copy moves to 1.1.0 (outside <1.1.0) and vanishes from the after findings;
		// b's copy stays affected, so A's predicate is evidenced on both sides. One exact clear
		// by anchor, one remaining; whole copy units 2 before, 1 after.
		before := nestedBefore()
		g := graphOf([]node{{"node_modules/a", "a", "2.0.0"}, {"node_modules/b", "b", "1.0.0"},
			{"node_modules/a/node_modules/vuln", "vuln", "1.1.0"}, {"node_modules/b/node_modules/vuln", "vuln", "1.0.0"}},
			[]edge{{"", "a", "node_modules/a"}, {"", "b", "node_modules/b"},
				{"node_modules/a", "vuln", "node_modules/a/node_modules/vuln"}, {"node_modules/b", "vuln", "node_modules/b/node_modules/vuln"}}, ".")
		after := sideOf("nested-after", npmProject(g, rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0"))))
		bound(before, after)
		res := run(t, before, after, nil)
		if got, want := advisoryRows(res, "vuln"), []string{"cleared/copy/anchor+common_predicate", "remaining/copy/anchor"}; !slices.Equal(got, want) {
			t.Fatalf("rows %v, want %v", got, want)
		}
		wantTally(t, "copy", res.Summary.Counts.Copy.Whole, Tally{BeforeAffected: 2, AfterAffected: 1, Cleared: 1, Remaining: 1, Survivors: 1})
		// The surviving copy evidences the predicate after, so detection is complete without a
		// frozen source; the source dimension still reports its own partial coverage.
		if res.Summary.Status != "complete" {
			t.Fatalf("status %s %v, want complete", res.Summary.Status, res.Summary.StatusReasons)
		}
	})
	t.Run("alias selector resolves to the real package", func(t *testing.T) {
		// Key: package.json declares va -> vuln. The alias keeps the anchor; one exact clear.
		mk := func(version string) *Side {
			g := graphOf([]node{{"node_modules/va", "vuln", version}, {"node_modules/b", "b", "1.0.0"}, {"node_modules/b/node_modules/vuln", "vuln", "1.0.0"}},
				[]edge{{"", "va", "node_modules/va"}, {"", "b", "node_modules/b"}, {"node_modules/b", "vuln", "node_modules/b/node_modules/vuln"}}, ".")
			records := []Record{rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0"))}
			return sideOf("alias-"+version, npmProject(g, records...))
		}
		before, after := mk("1.0.0"), mk("1.1.0")
		bound(before, after)
		res := run(t, before, after, nil)
		if got, want := advisoryRows(res, "vuln"), []string{"cleared/copy/anchor+common_predicate", "remaining/copy/anchor"}; !slices.Equal(got, want) {
			t.Fatalf("rows %v, want %v", got, want)
		}
		for _, r := range res.Rows {
			if r.Outcome == OutcomeCleared && r.Before.Units[0].Anchor != "package.json>va" {
				t.Fatalf("alias anchor %q", r.Before.Units[0].Anchor)
			}
		}
	})
	t.Run("changed shortest anchor matched by reciprocal lineage", func(t *testing.T) {
		// Key: after, the root also declares vuln directly, so the copy's shortest anchor
		// changes; the a>vuln declaring edge survives on both sides: lineage match and clear.
		before := sideOf("short-before", npmProject(graphOf([]node{{"node_modules/a", "a", "1.0.0"}, {"node_modules/vuln", "vuln", "1.0.0"},
			{"node_modules/b", "b", "1.0.0"}, {"node_modules/b/node_modules/vuln", "vuln", "1.0.0"}},
			[]edge{{"", "a", "node_modules/a"}, {"node_modules/a", "vuln", "node_modules/vuln"}, {"", "b", "node_modules/b"},
				{"node_modules/b", "vuln", "node_modules/b/node_modules/vuln"}}, "."), rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0"))))
		after := sideOf("short-after", npmProject(graphOf([]node{{"node_modules/a", "a", "1.0.0"}, {"node_modules/vuln", "vuln", "1.1.0"},
			{"node_modules/b", "b", "1.0.0"}, {"node_modules/b/node_modules/vuln", "vuln", "1.0.0"}},
			[]edge{{"", "a", "node_modules/a"}, {"node_modules/a", "vuln", "node_modules/vuln"}, {"", "vuln", "node_modules/vuln"},
				{"", "b", "node_modules/b"}, {"node_modules/b", "vuln", "node_modules/b/node_modules/vuln"}}, "."), rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0"))))
		bound(before, after)
		res := run(t, before, after, nil)
		if got, want := advisoryRows(res, "vuln"), []string{"cleared/copy/lineage+common_predicate", "remaining/copy/anchor"}; !slices.Equal(got, want) {
			t.Fatalf("rows %v, want %v", got, want)
		}
	})
	t.Run("fallback collision, split and merge stay ambiguous", func(t *testing.T) {
		// Key: two a locations share the anchor package.json>a>vuln, so both vuln copies fall
		// back to locators. After, one copy merges into a single location: an ambiguous 2:1
		// group, no clear, both before units inconclusive.
		before := sideOf("merge-before", npmProject(graphOf([]node{{"node_modules/a", "a", "1.0.0"}, {"x/node_modules/a", "a", "1.0.0"},
			{"node_modules/a/node_modules/vuln", "vuln", "1.0.0"}, {"x/node_modules/a/node_modules/vuln", "vuln", "1.0.0"}},
			[]edge{{"", "a", "node_modules/a"}, {"", "a", "x/node_modules/a"},
				{"node_modules/a", "vuln", "node_modules/a/node_modules/vuln"}, {"x/node_modules/a", "vuln", "x/node_modules/a/node_modules/vuln"}}, "."),
			rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0"))))
		after := sideOf("merge-after", npmProject(graphOf([]node{{"node_modules/a", "a", "1.0.0"}, {"x/node_modules/a", "a", "1.0.0"}, {"node_modules/vuln", "vuln", "1.1.0"}},
			[]edge{{"", "a", "node_modules/a"}, {"", "a", "x/node_modules/a"},
				{"node_modules/a", "vuln", "node_modules/vuln"}, {"x/node_modules/a", "vuln", "node_modules/vuln"}}, "."), rec("x", "1.0.0")))
		bound(before, after)
		res := run(t, before, after, nil)
		if got, want := advisoryRows(res, "vuln"), []string{"inconclusive/inconclusive/ambiguous"}; !slices.Equal(got, want) {
			t.Fatalf("merge rows %v, want %v", got, want)
		}
		wantTally(t, "merge", res.Summary.Counts.Copy.Whole, Tally{BeforeAffected: 2, Inconclusive: 2, AmbiguousBefore: 2})
		r := rowsWith(res, KindAdvisory, "ambiguous_lineage")[0]
		if len(r.Before.Units) != 2 || len(r.After.Units) != 1 || !r.Before.Units[0].AnchorFallback {
			t.Fatalf("merge group sets: %+v", r)
		}
		// Split: the reverse direction, one copy before and two after, both still affected.
		res = run(t, sideOf("split-before", npmProject(graphOf([]node{{"node_modules/a", "a", "1.0.0"}, {"x/node_modules/a", "a", "1.0.0"}, {"node_modules/vuln", "vuln", "1.0.0"}},
			[]edge{{"", "a", "node_modules/a"}, {"", "a", "x/node_modules/a"},
				{"node_modules/a", "vuln", "node_modules/vuln"}, {"x/node_modules/a", "vuln", "node_modules/vuln"}}, "."),
			rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0")))), splitAfter(), nil)
		if got := advisoryRows(res, "vuln"); !slices.Equal(got, []string{"inconclusive/inconclusive/ambiguous"}) {
			t.Fatalf("split rows %v", got)
		}
		wantTally(t, "split", res.Summary.Counts.Copy.Whole, Tally{BeforeAffected: 1, AfterAffected: 2, Inconclusive: 1, UnresolvedAfter: 2, AmbiguousBefore: 1, AmbiguousAfter: 2})
	})
	t.Run("same-name peer variants are not interchangeable", func(t *testing.T) {
		// Key: pnpm copies p@1.0.0(react@18.0.0) and p@1.0.0(vue@3.0.0). After, only the react
		// variant upgrades; the vue variant's peer context differs, so it never matches the
		// react successor. One exact clear (react), one remaining (vue).
		mk := func(name, reactVersion string) *Side {
			g := graphOf([]node{{"react-host@1.0.0", "react-host", "1.0.0"}, {"vue-host@1.0.0", "vue-host", "1.0.0"},
				{"p@" + reactVersion + "(react@18.0.0)", "p", reactVersion}, {"p@1.0.0(vue@3.0.0)", "p", "1.0.0"}},
				[]edge{{"", "react-host", "react-host@1.0.0"}, {"", "vue-host", "vue-host@1.0.0"},
					{"react-host@1.0.0", "p", "p@" + reactVersion + "(react@18.0.0)"}, {"vue-host@1.0.0", "p", "p@1.0.0(vue@3.0.0)"}}, ".")
			project := npmProject(g, rec("p", "1.0.0", adv(advA, "high", "<1.1.0")))
			project.Ecosystem = "pnpm"
			return sideOf(name, project)
		}
		before, after := mk("peer-before", "1.0.0"), mk("peer-after", "1.1.0")
		bound(before, after)
		res := run(t, before, after, nil)
		if got, want := advisoryRows(res, "p"), []string{"cleared/copy/anchor+common_predicate", "remaining/copy/anchor"}; !slices.Equal(got, want) {
			t.Fatalf("rows %v, want %v", got, want)
		}
		for _, r := range res.Rows {
			if r.Outcome == OutcomeCleared && r.Before.Units[0].Location != "p@1.0.0(react@18.0.0)" {
				t.Fatalf("the vue variant was credited: %+v", r.Before.Units)
			}
		}
	})
	t.Run("one of two advisories fixed keeps the copy affected", func(t *testing.T) {
		// Key: vuln@1.0.0 has A (<1.1.0) and B (<2.0.0); after 1.1.0 has B only. Without a
		// common source A clears on the before_predicate basis (A's predicate is not evidenced
		// after); with a frozen source A clears on the frozen basis. Either way the copy unit
		// remains (B).
		mk := func(name, version string, records ...Record) *Side {
			g := graphOf([]node{{"node_modules/vuln", "vuln", version}}, []edge{{"", "vuln", "node_modules/vuln"}}, ".")
			return sideOf(name, npmProject(g, records...))
		}
		before := mk("two-before", "1.0.0", rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0"), adv(advB, "moderate", "<2.0.0")))
		after := mk("two-after", "1.1.0", rec("vuln", "1.1.0", adv(advB, "moderate", "<2.0.0")))
		bound(before, after)
		res := run(t, before, after, nil)
		if got, want := advisoryRows(res, "vuln"), []string{"cleared/copy/anchor+before_predicate", "remaining/copy/anchor"}; !slices.Equal(got, want) {
			t.Fatalf("unfrozen rows %v, want %v", got, want)
		}
		wantTally(t, "unfrozen", res.Summary.Counts.Copy.Whole, Tally{BeforeAffected: 1, AfterAffected: 1, Remaining: 1, Survivors: 1})
		freeze(before, after)
		res = run(t, before, after, nil)
		if got, want := advisoryRows(res, "vuln"), []string{"cleared/copy/anchor+frozen_source", "remaining/copy/anchor"}; !slices.Equal(got, want) {
			t.Fatalf("frozen rows %v, want %v", got, want)
		}
		wantTally(t, "frozen", res.Summary.Counts.Copy.Whole, Tally{BeforeAffected: 1, AfterAffected: 1, Remaining: 1, Survivors: 1})
	})
	t.Run("removed route clears only with a complete after graph", func(t *testing.T) {
		// Key: b and its nested vuln disappear; the after graph is complete: route_removed clear.
		before := nestedBefore()
		g := graphOf([]node{{"node_modules/a", "a", "1.0.0"}, {"node_modules/a/node_modules/vuln", "vuln", "1.0.0"}},
			[]edge{{"", "a", "node_modules/a"}, {"node_modules/a", "vuln", "node_modules/a/node_modules/vuln"}}, ".")
		after := sideOf("removed-after", npmProject(g, rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0"))))
		bound(before, after)
		res := run(t, before, after, nil)
		if got, want := advisoryRows(res, "vuln"), []string{"cleared/copy/route_removed", "remaining/copy/anchor"}; !slices.Equal(got, want) {
			t.Fatalf("rows %v, want %v", got, want)
		}
		// The same removal without proven lineage (no captures) earns no clear.
		unboundAfter := sideOf("removed-unbound", npmProject(g, rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0"))))
		res = run(t, nestedBefore(), unboundAfter, nil)
		if got, want := advisoryRows(res, "vuln"), []string{"inconclusive/inconclusive/route_removed", "remaining/copy/anchor"}; !slices.Equal(got, want) ||
			len(rowsWith(res, KindAdvisory, "binding_unbound")) != 1 {
			t.Fatalf("unbound rows %v, want %v with binding_unbound", got, want)
		}
		// The same removal with an unresolved declaration after cannot clear.
		g.Edges = append(g.Edges, graphOf(nil, []edge{{"node_modules/a", "ghost", ""}}).Edges...)
		res = run(t, before, sideOf("removed-gap", npmProject(g, rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0")))), nil)
		if clears(res) != 0 {
			t.Fatalf("a removal with an incomplete after graph was credited: %v", advisoryRows(res, ""))
		}
	})
}

// splitAfter is the split test's after side: two copies of a, each with an affected vuln.
func splitAfter() *Side {
	g := graphOf([]node{{"node_modules/a", "a", "1.0.0"}, {"x/node_modules/a", "a", "1.0.0"},
		{"node_modules/a/node_modules/vuln", "vuln", "1.0.0"}, {"x/node_modules/a/node_modules/vuln", "vuln", "1.0.0"}},
		[]edge{{"", "a", "node_modules/a"}, {"", "a", "x/node_modules/a"},
			{"node_modules/a", "vuln", "node_modules/a/node_modules/vuln"}, {"x/node_modules/a", "vuln", "x/node_modules/a/node_modules/vuln"}}, ".")
	return sideOf("split-after", npmProject(g, rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0"))))
}
