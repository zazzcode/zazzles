package compare

import (
	"slices"
	"testing"
)

// single is package.json > vuln@1.0.0 and clean@1.0.0 with the given records.
func single(name string, records ...Record) *Side {
	g := graphOf([]node{{"node_modules/vuln", "vuln", "1.0.0"}, {"node_modules/clean", "clean", "1.0.0"}},
		[]edge{{"", "vuln", "node_modules/vuln"}, {"", "clean", "node_modules/clean"}}, ".")
	return sideOf(name, npmProject(g, records...))
}

func TestCompareCoverageAndDrift(t *testing.T) {
	vulnRec := rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0"))
	base := func() *Side { return single("drift-before", vulnRec) }
	type check func(t *testing.T, res *Result)
	noClear := func(t *testing.T, res *Result) {
		t.Helper()
		if clears(res) != 0 {
			t.Fatalf("negative control credited a clear: %v", advisoryRows(res, ""))
		}
	}
	for _, tc := range []struct {
		name   string
		before func() *Side
		after  func() *Side
		check  check
	}{
		{"new vulnerable edge is a remediation regression", base, func() *Side {
			g := graphOf([]node{{"node_modules/vuln", "vuln", "1.0.0"}, {"node_modules/clean", "clean", "1.0.0"}, {"node_modules/evil", "evil", "1.0.0"}},
				[]edge{{"", "vuln", "node_modules/vuln"}, {"", "clean", "node_modules/clean"}, {"node_modules/clean", "evil", "node_modules/evil"}}, ".")
			return sideOf("drift-new-edge", npmProject(g, vulnRec, rec("evil", "1.0.0", adv(advB, "critical", "<2.0.0"))))
		}, func(t *testing.T, res *Result) {
			noClear(t, res)
			news := rowsWith(res, KindAdvisory, "remediation_regression")
			if len(news) != 1 || news[0].Outcome != OutcomeNew || !slices.Contains(news[0].Reasons, "new_install") {
				t.Fatalf("regression rows %+v", news)
			}
		}},
		{"changed feed on an identical lock", base, func() *Side {
			// A disappears and B is newly reported, both at unchanged versions.
			return single("drift-feed", rec("clean", "1.0.0", adv(advB, "low", "<9.0.0")))
		}, func(t *testing.T, res *Result) {
			noClear(t, res)
			if got := advisoryRows(res, ""); !slices.Equal(got, []string{"inconclusive/inconclusive/anchor", "new/copy/anchor"}) {
				t.Fatalf("rows %v", got)
			}
			if len(rowsWith(res, KindAdvisory, "feed_omission_same_version")) != 1 || len(rowsWith(res, KindAdvisory, "newly_reported")) != 1 ||
				len(rowsWith(res, KindAdvisory, "remediation_regression")) != 0 {
				t.Fatal("feed drift was not kept apart from remediation")
			}
		}},
		{"alias addition is an enrichment-only source change", base, func() *Side {
			a := adv(advA, "high", "<1.1.0")
			a.IDs = append(a.IDs, "CVE-2026-0001")
			return single("drift-alias", rec("vuln", "1.0.0", a))
		}, func(t *testing.T, res *Result) {
			noClear(t, res)
			if src := rowsWith(res, KindSource, "alias_added"); len(src) != 1 || slices.Contains(src[0].Reasons, "predicate_changed") {
				t.Fatalf("alias source rows %+v", src)
			}
			if got := advisoryRows(res, "vuln"); !slices.Equal(got, []string{"remaining/copy/anchor"}) {
				t.Fatalf("rows %v", got)
			}
		}},
		{"alias conflict makes the advisory ambiguous", func() *Side {
			x, y := adv(advA, "high", "<1.1.0"), adv(advB, "high", "<1.1.0")
			x.IDs, y.IDs = append(x.IDs, "CVE-2026-0002"), append(y.IDs, "CVE-2026-0003")
			return single("conflict-before", rec("vuln", "1.0.0", x, y))
		}, func() *Side {
			z := adv("GHSA-cccc-cccc-cccc", "high", "<1.1.0")
			z.IDs = append(z.IDs, "CVE-2026-0002", "CVE-2026-0003")
			g := graphOf([]node{{"node_modules/vuln", "vuln", "1.1.0"}, {"node_modules/clean", "clean", "1.0.0"}}, []edge{{"", "vuln", "node_modules/vuln"}, {"", "clean", "node_modules/clean"}}, ".")
			return sideOf("conflict-after", npmProject(g, rec("vuln", "1.0.9", z)))
		}, func(t *testing.T, res *Result) {
			noClear(t, res)
			if len(rowsWith(res, KindSource, "alias_conflict")) != 3 || len(rowsWith(res, KindAdvisory, "alias_conflict")) != 2 {
				t.Fatalf("alias conflict rows: %v", advisoryRows(res, ""))
			}
		}},
		{"title alone never joins renumbered advisories", func() *Side {
			a := adv(advA, "high", "<1.1.0")
			a.Title = "Prototype pollution"
			return single("title-before", rec("vuln", "1.0.0", a))
		}, func() *Side {
			b := adv(advB, "high", "<1.1.0")
			b.Title = "Prototype pollution"
			return single("title-after", rec("vuln", "1.0.0", b))
		}, func(t *testing.T, res *Result) {
			noClear(t, res)
			if len(rowsWith(res, KindSource, "identity_ambiguous")) != 2 {
				t.Fatalf("identity rows: %v", advisoryRows(res, ""))
			}
		}},
		{"an ambiguous identity earns no live-feed clear after an upgrade", func() *Side {
			a := adv(advA, "high", "<1.1.0")
			a.Title = "Prototype pollution"
			return single("upgrade-title-before", rec("vuln", "1.0.0", a))
		}, func() *Side {
			// Key: vuln moved outside A's baseline range, but B shares A's title, so A may have
			// been renumbered as B: the before_predicate basis must not clear it.
			b := adv(advB, "high", "<1.2.0")
			b.Title = "Prototype pollution"
			g := graphOf([]node{{"node_modules/vuln", "vuln", "1.1.0"}}, []edge{{"", "vuln", "node_modules/vuln"}}, ".")
			return sideOf("upgrade-title-after", npmProject(g, rec("vuln", "1.1.0", b)))
		}, func(t *testing.T, res *Result) {
			noClear(t, res)
			if len(rowsWith(res, KindAdvisory, "identity_ambiguous")) == 0 || len(rowsWith(res, KindAdvisory, "successor_outside_before_predicate")) != 0 {
				t.Fatalf("ambiguous upgrade rows: %v", advisoryRows(res, ""))
			}
		}},
		{"missing CVE/NVD enrichment changes enrichment, not the advisory", func() *Side {
			s := base()
			s.AdvisorySources = []string{"nvd", "osv"}
			return s
		}, func() *Side {
			s := single("drift-nvd", rec("vuln", "1.0.0", adv(advA, "", "<1.1.0")))
			s.AdvisorySources = []string{"osv"}
			return s
		}, func(t *testing.T, res *Result) {
			noClear(t, res)
			if len(rowsWith(res, KindPolicy, "advisory_sources_changed")) != 1 || len(rowsWith(res, KindSource, "enrichment_changed")) != 1 {
				t.Fatalf("enrichment rows missing: %+v", res.Summary.ExampleRowIDs)
			}
		}},
		{"altered floor, release policy and runtime are policy rows", base, func() *Side {
			s := single("drift-policy", vulnRec)
			s.MinReleaseAge = "7d"
			s.Projects[0].ReleaseAge = `{"declared":{"minutes":1440}}`
			s.Projects[0].Runtime = "node 26"
			return s
		}, func(t *testing.T, res *Result) {
			noClear(t, res)
			for _, reason := range []string{"min_release_age_changed", "release_age_policy_changed", "runtime_changed"} {
				if len(rowsWith(res, KindPolicy, reason)) != 1 {
					t.Fatalf("no %s row", reason)
				}
			}
		}},
		{"new severity band is enrichment drift", base, func() *Side {
			return single("drift-band", rec("vuln", "1.0.0", adv(advA, "critical", "<1.1.0")))
		}, func(t *testing.T, res *Result) {
			noClear(t, res)
			if src := rowsWith(res, KindSource, "enrichment_changed"); len(src) != 1 || src[0].Advisory.Before.Band != "high" || src[0].Advisory.After.Band != "critical" {
				t.Fatalf("band rows %+v", src)
			}
		}},
		{"missing prod pass blocks every claim", base, func() *Side {
			s := single("drift-pass", rec("vuln", "1.0.0", adv(advA, "high", "<1.1.0")))
			s.Projects[0].Graph.Nodes["node_modules/vuln"] = s.Projects[0].Graph.Nodes["node_modules/vuln"]
			n := s.Projects[0].Graph.Nodes["node_modules/vuln"]
			n.Version = "1.1.0"
			s.Projects[0].Graph.Nodes["node_modules/vuln"] = n
			s.Projects[0].Records = []Record{rec("clean", "1.0.0")}
			s.Projects[0].Passes = s.Projects[0].Passes[:1]
			return s
		}, func(t *testing.T, res *Result) {
			noClear(t, res)
			if res.Summary.Status != "partial" || !slices.Contains(res.Summary.StatusReasons, "detection_partial") {
				t.Fatalf("status %s %v", res.Summary.Status, res.Summary.StatusReasons)
			}
		}},
		{"project absent after is not an empty clean project", base, func() *Side {
			s := sideOf("drift-absent")
			return s
		}, func(t *testing.T, res *Result) {
			noClear(t, res)
			if res.Summary.Status != "incomparable" || len(rowsWith(res, KindScope, "project_absent_after")) != 1 {
				t.Fatalf("status %s rows %v", res.Summary.Status, res.Summary.ExampleRowIDs.Scope)
			}
			wantTally(t, "absent", res.Summary.Counts.Copy.Whole, Tally{BeforeAffected: 1, Inconclusive: 1})
		}},
		{"truncated after graph cannot prove a removal", base, func() *Side {
			g := graphOf([]node{{"node_modules/clean", "clean", "1.0.0"}}, []edge{{"", "clean", "node_modules/clean"}, {"node_modules/clean", "lost", ""}}, ".")
			return sideOf("drift-truncated", npmProject(g))
		}, func(t *testing.T, res *Result) {
			noClear(t, res)
			if !slices.Contains(res.Summary.StatusReasons, "graph_partial") {
				t.Fatalf("status reasons %v", res.Summary.StatusReasons)
			}
		}},
		{"lineage conflict is incomparable", base, func() *Side {
			s := single("drift-lineage", vulnRec)
			return s
		}, func(t *testing.T, res *Result) {
			noClear(t, res)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := tc.before(), tc.after()
			bound(before, after)
			if tc.name == "lineage conflict is incomparable" {
				after.Capture.Declared.Lineage = "other"
			}
			res := run(t, before, after, nil)
			tc.check(t, res)
			if tc.name == "lineage conflict is incomparable" && (res.Summary.Status != "incomparable" || res.Summary.Binding.Status != "conflict") {
				t.Fatalf("lineage conflict: %s %+v", res.Summary.Status, res.Summary.Binding)
			}
		})
	}
	t.Run("unbound sides stay partial and an objective inconclusive", func(t *testing.T) {
		before, after := base(), single("unbound-after", rec("clean", "1.0.0"))
		res := run(t, before, after, &Objective{Schema: ObjectiveSchema, Kind: "all", BeforeID: before.ID, Scope: "all",
			Projects: []ObjectiveProject{{Dir: ".", Ecosystem: "npm", Members: []string{"."}}}})
		if res.Summary.Binding.Status != "unbound" || res.Summary.ObjectiveResult.Result == "met_in_compared_state" {
			t.Fatalf("unbound: %+v %+v", res.Summary.Binding, res.Summary.ObjectiveResult)
		}
	})
}
