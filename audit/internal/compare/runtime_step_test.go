package compare

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// chainOf computes the whole stack of three sides with its two steps.
func chainOf(t *testing.T, before, parent, after *Side) *Delta {
	t.Helper()
	delta := func(b, a *Side) *Delta {
		pair, err := Bind(b, a, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		d, err := Compare(pair)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	first, second := delta(before, parent), delta(parent, after)
	pair, err := Bind(before, after, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	d, err := CompareChain(pair, first, second)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// decided is each advisory row's outcome and basis for a package, and its reasons.
func decided(d *Delta, subject string) (rows []string, reasons []string) {
	for _, r := range d.Rows {
		if r.Kind == KindAdvisory && r.Subject == subject {
			rows = append(rows, r.Outcome+" "+r.MatchBasis)
			reasons = append(reasons, r.Reasons...)
		}
	}
	return rows, reasons
}

// TestCompareChainRuntimeStep: a first step that changes only the runtime lets the whole stack
// take the clear of the second step; every other difference in it leaves the row undecided.
func TestCompareChainRuntimeStep(t *testing.T) {
	const undecided = "inconclusive replacement"
	old, current := &model.PythonMarkers{Version: "3.8", Platform: "linux", Machine: "x86_64"}, &model.PythonMarkers{Version: "3.13", Platform: "linux", Machine: "x86_64"}
	const pins, fixed = "requests==2.32.3\nflask==3.1.3\n", "requests==2.32.4\nflask==3.1.3\n"
	vulnerable := func(pins string, m *model.PythonMarkers) Project {
		return pythonProject(pins, m, rec("requests", "2.32.3", reqAdvisory()))
	}
	other := Advisory{IDs: []string{"PYSEC-2026-9"}, FixVersions: []string{"9.0"}, Source: "pip-audit"}
	type sides struct{ before, parent, after *Side }
	for _, tc := range []struct {
		name   string
		edit   func(*sides)
		want   string
		reason string
	}{
		{"runtime only, then the fix", func(*sides) {}, "cleared replacement+runtime_steps+before_predicate", ReasonSuccessorOutsideBeforePredicate},
		{"one frozen feed", func(s *sides) { freeze(s.before, s.parent, s.after) }, "cleared replacement+runtime_steps+frozen_source", ""},
		{"another version of the package in the middle", func(s *sides) {
			s.parent.Projects[0] = pythonProject("requests==2.32.2\nflask==3.1.3\n", current, rec("requests", "2.32.2", reqAdvisory()))
		}, undecided, ReasonFirstStepPackages},
		{"another version of another package in the middle", func(s *sides) {
			s.parent.Projects[0] = vulnerable("requests==2.32.3\nflask==3.1.2\n", current)
		}, undecided, ReasonFirstStepPackages},
		{"the advisory is missing in the middle", func(s *sides) { s.parent.Projects[0] = pythonProject(pins, current) }, undecided, ReasonFirstStepAdvisories},
		{"another advisory in the middle", func(s *sides) {
			s.parent.Projects[0].Records = append(s.parent.Projects[0].Records, rec("flask", "3.1.3", other))
		}, undecided, ReasonFirstStepAdvisories},
		{"another dependency scope in the middle", func(s *sides) {
			s.parent.Projects[0] = pythonProject(pins, current, Record{Name: "requests", Version: "2.32.3", Scope: "dev", Advisories: []Advisory{reqAdvisory()}})
		}, undecided, ReasonFirstStepScope},
		{"another audit scope in the middle", func(s *sides) { s.parent.Scope = "prod" }, undecided, ReasonFirstStepScope},
		{"another detector version in the middle", func(s *sides) { s.parent.Projects[0].ToolVersion = "2.9.1" }, undecided, ReasonFirstStepDetector},
		{"a failed pass in the middle", func(s *sides) { s.parent.Projects[0].Passes[0].Reason = "timeout" }, undecided, ReasonFirstStepIncomplete},
		{"no capture in the middle", func(s *sides) { s.parent.Capture = nil }, undecided, ReasonFirstStepIncomplete},
		{"another lineage in the middle", func(s *sides) { s.parent.Capture.Declared.Lineage = "other" }, undecided, ReasonFirstStepIncomplete},
		{"no runtime in the baseline", func(s *sides) { s.before.Projects[0].Runtime = "" }, undecided, ReasonFirstStepIncomplete},
		{"the project is missing in the middle", func(s *sides) { s.parent.Projects = nil }, undecided, ReasonFirstStepIncomplete},
		{"the second step changes the runtime too", func(s *sides) {
			s.after.Projects[0] = pythonProject(fixed, &model.PythonMarkers{Version: "3.14", Platform: "linux", Machine: "x86_64"})
		}, undecided, ReasonSecondStepNotCleared},
		{"the new version is below the fix", func(s *sides) {
			s.after.Projects[0] = pythonProject("requests==2.32.3.1\nflask==3.1.3\n", current)
		}, undecided, ReasonSecondStepNotCleared},
		{"the baseline's range holds the new version", func(s *sides) {
			later := reqAdvisory()
			later.FixVersions = []string{"2.33.0"}
			s.before.Projects[0] = pythonProject(pins, old, rec("requests", "2.32.3", later))
		}, undecided, ReasonPredicateContradictsDetector},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := sides{sideOf("a", vulnerable(pins, old)), sideOf("b", vulnerable(pins, current)), sideOf("c", pythonProject(fixed, current))}
			bound(s.before, s.parent)
			bound(s.parent, s.after)
			tc.edit(&s)
			rows, reasons := decided(chainOf(t, s.before, s.parent, s.after), "requests")
			if !slices.Equal(rows, []string{tc.want}) || tc.reason != "" && !slices.Contains(reasons, tc.reason) {
				t.Errorf("rows %v %v, want %s with %s", rows, reasons, tc.want, tc.reason)
			}
			if tc.want == undecided && tc.reason != ReasonPredicateContradictsDetector && !slices.Contains(reasons, ReasonEnvironmentChanged) {
				t.Errorf("reasons %v do not name the changed runtime", reasons)
			}
		})
	}
}
