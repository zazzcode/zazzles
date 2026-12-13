package digest

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// pythonRuntimeRecord builds one dependency row whose target requires a Python range, on a
// Python baseline bound to current, and returns it.
func pythonRuntimeRecord(t *testing.T, current, requires, basis string) Record {
	t.Helper()
	f := newFixture(t)
	f.declare("zz-d", "^1.0.0", "prod", "1.0.0")
	f.affected(loc("zz-d"), "zz-d", "1.0.0", "prod", "high", "zz-d")
	f.runtime(current, "3.12.x")
	f.cand.Runtime.Runtime = "python"
	r := f.rec("rec-d", "zz-d", "candidate-found", loc("zz-d"))
	r.ReleaseEvidence = []facts.RecommendationRelease{{Package: "zz-d", Version: "1.3.0", Engines: map[string]string{"python": requires}}}
	f.action("direct-upgrade", "zz-d", loc("zz-d"), "1.0.0", "1.3.0", "minor", "rec-d")
	f.plan.Actions[len(f.plan.Actions)-1].Basis = basis
	f.cover(loc("zz-d"))
	in := f.input()
	in.Projects[0].Policy = facts.VersionPolicy{Match: model.MatchPythonSpecifier, Valid: model.IsPythonVersion,
		Compare: func(a, b string) int { c, _ := model.ComparePythonVersions(a, b); return c }, ChangeSize: model.PythonChangeSize}
	return byID(built(t, in).Records)["dep:package.json:zz-d"]
}

// TestPythonLineRuntimeStatus: a Python current bound to a line is checked over the whole line,
// a full release with Match, and a projected action needs the recommended line.
func TestPythonLineRuntimeStatus(t *testing.T) {
	for _, tc := range []struct{ name, current, requires, basis, want string }{
		{"line admitted whole", "3.12", ">=3.8", "", runtimeMet},
		{"line admitted from a later patch", "3.12", ">=3.12.4", "", runtimeNeeds},
		{"line admitted up to a patch", "3.12", "<3.12.5", "", runtimeNeeds},
		{"line too old", "3.9", ">=3.10", "", runtimeNeeds},
		{"line and recommended too old", "3.9", ">=3.13", "", runtimeExceeds},
		{"release admitted", "3.12.7", ">=3.12.4", "", runtimeMet},
		{"release too old", "3.9.18", ">=3.10", "", runtimeNeeds},
		{"projected action", "3.12", ">=3.8", "projected", runtimeNeeds},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := pythonRuntimeRecord(t, tc.current, tc.requires, tc.basis).Target.RuntimeStatus; got != tc.want {
				t.Errorf("current %s requires %s: %s, want %s", tc.current, tc.requires, got, tc.want)
			}
		})
	}
}
