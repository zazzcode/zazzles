package digest

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// A line counts as its newest release, an exact release as itself and a floor as its lowest release, for
// every language.
func TestNeedAgainstTheKindOfTheVersion(t *testing.T) {
	versions := map[string]struct {
		current, exact, line, floor, evaluated string
		below, inLine, above                   string
	}{
		"node":   {"18", "18.5.0", "18", "18.0.0", "24.x", ">=16", ">=18.12.0", ">=20"},
		"php":    {"8.2", "8.2.5", "8.2", "8.2.0", "8.4.x", ">=8.1", ">=8.2.12", ">=8.3"},
		"python": {"3.10", "3.10.5", "3.10", "3.10", "3.13.x", ">=3.9", ">=3.10.12", ">=3.11"},
	}
	seen := map[string]bool{}
	for _, r := range registryCases {
		v := versions[r.runtime]
		seen[r.runtime] = true
		for _, tc := range []struct{ need, basis, current, want string }{
			{v.below, "exact", v.exact, runtimeMet}, {v.below, "line", v.line, runtimeMet}, {v.below, "floor", v.floor, runtimeMet},
			{v.inLine, "exact", v.exact, runtimeNeeds}, {v.inLine, "line", v.line, runtimeMet}, {v.inLine, "floor", v.floor, runtimeNeeds},
			{v.above, "exact", v.exact, runtimeNeeds}, {v.above, "line", v.line, runtimeNeeds}, {v.above, "floor", v.floor, runtimeNeeds},
		} {
			t.Run(r.ecosystem+"/"+tc.basis+" needs "+tc.need, func(t *testing.T) {
				f := newFixture(t)
				f.declare(r.name, "^1.0.0", "prod", "1.0.0")
				f.affected(loc(r.name), r.name, "1.0.0", "prod", "high", r.name)
				rec := f.rec("rec-1", r.name, "candidate-found", loc(r.name))
				rec.ReleaseEvidence = []facts.RecommendationRelease{{Package: r.name, Version: "1.3.0", Engines: map[string]string{r.selector: tc.need}}}
				f.action("direct-upgrade", r.name, loc(r.name), "1.0.0", "1.3.0", "minor", "rec-1")
				f.cover(loc(r.name))
				in := r.on(f)
				rt := f.cand.Runtime
				rt.Current, rt.CurrentBasis, rt.Recommended, rt.Evaluated = tc.current, tc.basis, v.evaluated, v.evaluated
				row := byID(built(t, in).Records)["dep:"+f.root(r.name).Manifest+":"+r.name]
				if row.Target == nil || row.Target.RuntimeStatus != tc.want {
					t.Errorf("target %+v, want %s", row.Target, tc.want)
				}
			})
		}
	}
	if len(seen) != len(versions) {
		t.Errorf("the registries have the runtimes %v", seen)
	}
}
