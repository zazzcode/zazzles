package compare

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// A threshold objective cannot be met while an affected unit of unknown severity remains or
// appears after: the unknown band could lie at or above the floor.
func TestCompareThresholdUnknownSeverity(t *testing.T) {
	threshold := func(before *Side, eco, floor string) *Objective {
		return &Objective{Schema: ObjectiveSchema, Kind: "threshold", BeforeID: before.ID, Scope: "all", SeverityFloor: floor,
			Projects: []ObjectiveProject{{Dir: ".", Ecosystem: eco, Members: []string{"."}}}}
	}
	t.Run("python pin without severity stays affected", func(t *testing.T) {
		markers := &model.PythonMarkers{Version: "3.12", Platform: "linux", Machine: "x86_64"}
		pins := "requests==2.32.3\nflask==3.1.3\n"
		before := sideOf("py-before", pythonProject(pins, markers, rec("requests", "2.32.3", reqAdvisory())))
		after := sideOf("py-after", pythonProject(pins, markers, rec("requests", "2.32.3", reqAdvisory())))
		bound(before, after)
		res := run(t, before, after, threshold(before, "python", "low"))
		got := res.Summary.ObjectiveResult
		if got.Result != "inconclusive" || !slices.Contains(got.Reasons, "severity_unknown") {
			t.Fatalf("verdict %+v, want inconclusive with severity_unknown", got)
		}
	})
	g := func(extra bool) Project {
		nodes := []node{{"node_modules/a", "a", "1.0.0"}}
		edges := []edge{{"", "a", "node_modules/a"}}
		if extra {
			nodes = append(nodes, node{"node_modules/b", "b", "1.0.0"})
			edges = append(edges, edge{"", "b", "node_modules/b"})
		}
		return npmProject(graphOf(nodes, edges))
	}
	for _, tc := range []struct {
		severity, want string
	}{
		{"", "inconclusive"},
		{"low", "met_in_compared_state"},
		{"high", "open"},
	} {
		t.Run("new install with severity "+tc.severity, func(t *testing.T) {
			before := sideOf("thr-before", g(false))
			ap := g(true)
			ap.Records = []Record{rec("b", "1.0.0", adv("GHSA-bbbb-bbbb-bbbb", tc.severity, "<2.0.0"))}
			after := sideOf("thr-after-"+tc.severity, ap)
			bound(before, after)
			freeze(before, after)
			res := run(t, before, after, threshold(before, "npm", "high"))
			got := res.Summary.ObjectiveResult
			if got.Result != tc.want || got.Regressions != 1 {
				t.Fatalf("verdict %+v, want %s with one regression", got, tc.want)
			}
		})
	}
}

// Rows of one bounded target that disagree never resolve to the favourable outcome.
func TestBoundedTargetRowsDisagree(t *testing.T) {
	target := ObjectiveTarget{Dir: ".", Ecosystem: "npm", Unit: "copy", ID: "c-1", Advisory: "GHSA-x"}
	for _, tc := range []struct {
		outcomes []string
		want     string
	}{
		{[]string{OutcomeRemaining, OutcomeCleared}, OutcomeRemaining},
		{[]string{OutcomeCleared, OutcomeRemaining}, OutcomeRemaining},
		{[]string{OutcomeCleared, OutcomeInconclusive}, OutcomeInconclusive},
		{[]string{OutcomeCleared, OutcomeCleared}, OutcomeCleared},
	} {
		d := &Delta{Pair: &Pair{Objective: &Objective{Kind: "bounded", Targets: []ObjectiveTarget{target}}, Binding: Binding{Status: "bound"}}}
		for i, o := range tc.outcomes {
			d.Rows = append(d.Rows, &Row{ID: "r-" + string(rune('a'+i)), Kind: KindAdvisory, Outcome: o, Precision: PrecisionCopy, ObjectiveKeys: []string{target.Key()}})
		}
		res := verdict(d, Summary{Status: "complete"})
		if len(res.Targets) != 1 || res.Targets[0].Outcome != tc.want {
			t.Errorf("%v: targets %+v, want %s", tc.outcomes, res.Targets, tc.want)
		}
	}
}

// The band follows Audit's ordering band, not the tool label: a "moderate" tool severity that
// Audit orders as high counts at a high floor, as the digest shows it.
func TestCompareBandFollowsOrdering(t *testing.T) {
	g := func(extra bool) Project {
		nodes := []node{{"node_modules/a", "a", "1.0.0"}}
		edges := []edge{{"", "a", "node_modules/a"}}
		if extra {
			nodes = append(nodes, node{"node_modules/b", "b", "1.0.0"})
			edges = append(edges, edge{"", "b", "node_modules/b"})
		}
		return npmProject(graphOf(nodes, edges))
	}
	for _, tc := range []struct{ ordering, want string }{{"high", "open"}, {"medium", "met_in_compared_state"}, {"", "met_in_compared_state"}} {
		before := sideOf("band-before", g(false))
		ap := g(true)
		a := adv("GHSA-oooo-oooo-oooo", "moderate", "<2.0.0")
		a.Band = tc.ordering
		ap.Records = []Record{rec("b", "1.0.0", a)}
		after := sideOf("band-after-"+tc.ordering, ap)
		bound(before, after)
		freeze(before, after)
		res := run(t, before, after, &Objective{Schema: ObjectiveSchema, Kind: "threshold", BeforeID: before.ID, Scope: "all", SeverityFloor: "high",
			Projects: []ObjectiveProject{{Dir: ".", Ecosystem: "npm", Members: []string{"."}}}})
		if got := res.Summary.ObjectiveResult.Result; got != tc.want {
			t.Errorf("ordering %q: verdict %s, want %s", tc.ordering, got, tc.want)
		}
	}
}
