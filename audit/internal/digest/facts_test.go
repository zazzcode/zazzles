package digest

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// majorFixture is a dependency with three copies, a major plan target and an unreachable copy
// in its recommendation's remaining list.
func majorFixture(t *testing.T, trials []facts.RecommendationTrial, alternatives []facts.RecommendationAlternative) *fixture {
	f := newFixture(t)
	f.declare("zz-d", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-other", "^1.0.0", "prod", "1.0.0")
	f.affected(loc("zz-d"), "zz-d", "1.0.0", "prod", "high", "zz-d")
	f.affected(loc("zz-d/node_modules/zz-a"), "zz-a", "1.0.0", "prod", "critical", "zz-d")
	f.affected(loc("zz-d/node_modules/zz-b"), "zz-b", "1.0.0", "prod", "moderate", "zz-d")
	f.affected(loc("zz-other/node_modules/zz-u"), "zz-u", "1.0.0", "prod", "low", "zz-other")
	r := f.rec("rec-d", "zz-d", "candidate-found", loc("zz-d"), loc("zz-d/node_modules/zz-a"), loc("zz-d/node_modules/zz-b"))
	r.Evaluated, r.Alternatives = trials, alternatives
	r.Remaining = []facts.RecommendationCopy{{Location: loc("zz-other/node_modules/zz-u"), Name: "zz-u", Reason: "separate_controller"}}
	f.rec("rec-o", "zz-other", "unknown")
	f.action("direct-upgrade", "zz-d", loc("zz-d"), "1.0.0", "2.0.0", "major", "rec-d")
	f.cover(loc("zz-d"), loc("zz-d/node_modules/zz-a"), loc("zz-d/node_modules/zz-b"))
	f.remain(loc("zz-other/node_modules/zz-u"), "range_excludes")
	f.trial = func(_ int, controller, target string) ([]string, bool) {
		if controller != loc("zz-d") {
			return nil, false
		}
		switch target {
		case "1.2.0", "1.3.0":
			return []string{loc("zz-d"), loc("zz-other/node_modules/zz-u")}, true
		case "3.0.0":
			return []string{loc("zz-d"), loc("zz-d/node_modules/zz-a"), loc("zz-d/node_modules/zz-b")}, true
		}
		return nil, false
	}
	return f
}

func TestDigestAlternatives(t *testing.T) {
	trials := []facts.RecommendationTrial{
		{Target: "", Status: "candidate-found", Eligibility: "eligible", Covered: 9},
		{Target: "1.3.0", Status: "candidate-found", Eligibility: "eligible", Covered: 1, Coverage: "partial"},
		{Target: "1.2.0", Status: "candidate-found", Eligibility: "eligible", Covered: 1, Coverage: "partial"},
		{Target: "1.4.0", Status: "candidate-found", Eligibility: "ineligible", Covered: 3},
		{Target: "2.0.0", Status: "candidate-found", Eligibility: "eligible", Covered: 3, Coverage: "complete"},
	}
	alternatives := []facts.RecommendationAlternative{
		{Kind: "minimum", Target: "1.2.0", ChangeSize: "minor", Coverage: "partial", Covered: 1, Reason: "range_excludes:zz-x 1.0"},
		{Kind: "", Target: "2.0.1", ChangeSize: "patch", Coverage: "complete", Covered: 3},
		{Kind: "full_coverage", Target: "3.0.0", ChangeSize: "major", Coverage: "complete", Covered: 3, Reason: "minimum_unknown"},
		{Kind: "minimum", Target: "2.0.0", ChangeSize: "major", Coverage: "complete", Covered: 3},
	}
	t.Run("within-line, minimum and full-coverage", func(t *testing.T) {
		res := built(t, majorFixture(t, trials, alternatives).input())
		d := byID(res.Records)["dep:package.json:zz-d"]
		if len(d.Alternatives) != 2 {
			t.Fatalf("alternatives %+v", d.Alternatives)
		}
		within, full := d.Alternatives[0], d.Alternatives[1]
		if within.Kind != alternativeWithin || within.Target != "1.2.0" || within.Clears != 1 || within.Leaves == nil || *within.Leaves != 2 ||
			within.LeavesWorst != "critical" || within.Status != "partial" || within.Reason != "" {
			t.Fatalf("within-line %+v", within)
		}
		if full.Kind != alternativeFull || full.Target != "3.0.0" || full.Reason != "minimum_unknown" || full.Clears != 3 || *full.Leaves != 0 || full.LeavesWorst != "" {
			t.Fatalf("full coverage %+v", full)
		}
		for _, a := range d.Alternatives {
			if a.Clears+*a.Leaves != d.Affected.Copies || a.Target == d.Action.Target {
				t.Fatalf("alternative %+v against affected %d", a, d.Affected.Copies)
			}
		}
	})
	t.Run("installed line evaluated without a qualifying release", func(t *testing.T) {
		held := []facts.RecommendationTrial{{Target: "1.2.0", Status: "none-available", Eligibility: "eligible"}}
		res := built(t, majorFixture(t, held, nil).input())
		if d := byID(res.Records)["dep:package.json:zz-d"]; !slices.Contains(d.Notes, NoteNoWithinLineCandidate) {
			t.Fatalf("notes %v", d.Notes)
		}
	})
	t.Run("only the in-place trial was evaluated", func(t *testing.T) {
		held := []facts.RecommendationTrial{{Status: "candidate-found", Eligibility: "eligible", Held: []string{"child_routes_unverified"}},
			{Target: "2.0.0", Status: "candidate-found", Eligibility: "eligible"}}
		res := built(t, majorFixture(t, held, nil).input())
		d := byID(res.Records)["dep:package.json:zz-d"]
		if slices.Contains(d.Notes, NoteNoWithinLineEvaluated) || !slices.Contains(d.Notes, NoteNoWithinLineCandidate) {
			t.Fatalf("an evaluated in-place trial is not an unevaluated line: notes %v", d.Notes)
		}
	})
	t.Run("installed line not evaluated", func(t *testing.T) {
		res := built(t, majorFixture(t, []facts.RecommendationTrial{{Target: "2.0.0", Status: "candidate-found", Eligibility: "eligible"}}, nil).input())
		if d := byID(res.Records)["dep:package.json:zz-d"]; !slices.Contains(d.Notes, NoteNoWithinLineEvaluated) || len(d.Alternatives) != 0 {
			t.Fatalf("notes %v alternatives %v", d.Notes, d.Alternatives)
		}
	})
	t.Run("without candidate inputs", func(t *testing.T) {
		f := majorFixture(t, trials, alternatives)
		f.trial = nil
		res := built(t, f.input())
		d := byID(res.Records)["dep:package.json:zz-d"]
		if !slices.Contains(d.Notes, NoteAlternativeLeaves) || slices.ContainsFunc(d.Alternatives, func(a Alternative) bool { return a.Leaves != nil || a.LeavesWorst != "" }) {
			t.Fatalf("notes %v alternatives %+v", d.Notes, d.Alternatives)
		}
	})
	t.Run("a row outside the decision set has none", func(t *testing.T) {
		f, child := subjectFixture(t, true)
		r := f.rec("rec-d", "zz-d", "candidate-found", loc("zz-d"), child)
		r.Alternatives = []facts.RecommendationAlternative{{Kind: "minimum", Target: "1.0.5", ChangeSize: "patch", Coverage: "partial", Covered: 1}}
		f.action("direct-upgrade", "zz-d", loc("zz-d"), "1.0.0", "1.1.0", "minor", "rec-d")
		f.cover(loc("zz-d"), child)
		res := built(t, f.input())
		if d := byID(res.Records)["dep:package.json:zz-d"]; len(d.Alternatives) != 0 {
			t.Fatalf("alternatives %+v", d.Alternatives)
		}
	})
	t.Run("at most three in order", func(t *testing.T) {
		many := append(slices.Clone(alternatives), facts.RecommendationAlternative{Kind: "full_coverage", Target: "4.0.0", ChangeSize: "major", Coverage: "complete", Covered: 3},
			facts.RecommendationAlternative{Kind: "full_coverage", Target: "5.0.0", ChangeSize: "major", Coverage: "complete", Covered: 3})
		res := built(t, majorFixture(t, trials, many).input())
		d := byID(res.Records)["dep:package.json:zz-d"]
		var kinds []string
		for _, a := range d.Alternatives {
			kinds = append(kinds, a.Kind+" "+a.Target)
		}
		if want := []string{"within-line 1.2.0", "full-coverage 3.0.0", "full-coverage 4.0.0"}; !slices.Equal(kinds, want) {
			t.Fatalf("alternatives %v, want %v", kinds, want)
		}
	})
}

func TestDigestTargetFacts(t *testing.T) {
	setup := func(t *testing.T, declared, current, engines string, change func(*fixture, *facts.Recommendation)) Record {
		f := newFixture(t)
		f.declare("zz-d", declared, "prod", "1.0.0")
		f.affected(loc("zz-d"), "zz-d", "1.0.0", "prod", "high", "zz-d")
		f.runtime(current, "24.x")
		r := f.rec("rec-d", "zz-d", "candidate-found", loc("zz-d"))
		release := facts.RecommendationRelease{Package: "zz-d", Version: "1.3.0", Source: "npm-registry"}
		if engines != "" {
			release.Engines = map[string]string{"node": engines}
		}
		r.ReleaseEvidence = []facts.RecommendationRelease{release}
		f.action("direct-upgrade", "zz-d", loc("zz-d"), "1.0.0", "1.3.0", "minor", "rec-d")
		f.cover(loc("zz-d"))
		if change != nil {
			change(f, &f.recs[0])
		}
		res := built(t, f.input())
		return byID(res.Records)["dep:package.json:zz-d"]
	}
	for _, tc := range []struct{ current, engines, want string }{
		{"22.1.0", ">=20", runtimeMet},
		{"", ">=18", runtimeNeeds},
		{"18.0.0", ">=20", runtimeNeeds},
		{"22.1.0", ">=26", runtimeExceeds},
		{"22.1.0", "not a range!", runtimeUnknown},
		{"", "", runtimeMet},
	} {
		r := setup(t, "^1.0.0", tc.current, tc.engines, nil)
		if r.Target.RuntimeStatus != tc.want {
			t.Errorf("current %q engines %q: %s, want %s", tc.current, tc.engines, r.Target.RuntimeStatus, tc.want)
		}
		needs := slices.Contains(Flags(r, map[string]int{"rt:.:node": 1}), "needs:#1")
		if needs != (tc.want == runtimeNeeds) || (tc.want == runtimeNeeds) != slices.Equal(r.Action.Requires, []string{"rt:.:node"}) {
			t.Errorf("current %q engines %q: requires %v flags %v", tc.current, tc.engines, r.Action.Requires, Flags(r, nil))
		}
	}
	yes, no := true, false
	r := setup(t, "^1.0.0", "22.1.0", ">=20", func(f *fixture, rec *facts.Recommendation) {
		rec.ReleaseEvidence[0].Deprecated = &yes
		rec.InstalledDeprecated = &no
		f.plan.Actions[len(f.plan.Actions)-1].UnmetPeers = []string{"zz-d 1.3.0 → zz-peer ^2.0.0 (1.0.0)"}
		f.packages["zz-d"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.3.0": {Published: "2026-01-02T00:00:00Z"}}}
	})
	if r.Target.Deprecated == nil || !*r.Target.Deprecated || r.Target.InDeclaredRange == nil || !*r.Target.InDeclaredRange ||
		r.Target.Published != "2026-01-02T00:00:00Z" || r.InstalledDeprecated == nil || *r.InstalledDeprecated {
		t.Fatalf("target %+v installed_deprecated %v", r.Target, r.InstalledDeprecated)
	}
	flags := Flags(r, nil)
	if !slices.Contains(flags, "deprecated-target") || !slices.Contains(flags, "peers") || slices.Contains(flags, "deprecated-installed") {
		t.Fatalf("flags %v", flags)
	}
	if r := setup(t, "", "22.1.0", "", nil); r.Target.InDeclaredRange != nil || r.InstalledDeprecated != nil {
		t.Fatalf("opaque target %+v, installed_deprecated %v", r.Target, r.InstalledDeprecated)
	}
	// A step target takes its facts from the saved candidate inputs.
	f := newFixture(t)
	f.declare("zz-d", "^1.0.0", "prod", "1.0.0")
	child := loc("zz-d/node_modules/zz-c")
	f.affected(child, "zz-c", "1.0.0", "prod", "high", "zz-d")
	f.runtime("22.1.0", "24.x")
	f.rec("rec-d", "zz-d", "unknown")
	f.remain(child, "range_excludes", step("parent-upgrade", "zz-d", loc("zz-d"), "1.0.0", "1.4.0", "minor"))
	f.packages["zz-d"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.4.0": {Engines: map[string]string{"node": ">=21"}, Deprecated: &yes, Published: "2026-03-04T00:00:00Z"}}}
	step := byID(built(t, f.input()).Records)["dep:package.json:zz-d"]
	if step.Target.Runtime["node"] != ">=21" || step.Target.RuntimeStatus != runtimeMet || step.Target.Published != "2026-03-04T00:00:00Z" || !*step.Target.Deprecated {
		t.Fatalf("step target %+v", step.Target)
	}
}

func TestDigestPointers(t *testing.T) {
	for _, tc := range []struct{ installed, target, want string }{
		{"2.2.36", "3.7.4", "3"},
		{"0.3.5", "4.3.0", "1,2,3,4"},
		{"0.3.5", "0.6.1", "0.4,0.5,0.6"},
		{"1.4.0", "1.9.0", ""},
	} {
		if got := strings.Join(crossedLines(tc.installed, tc.target), ","); got != tc.want {
			t.Errorf("%s to %s crosses %q, want %q", tc.installed, tc.target, got, tc.want)
		}
	}
	for _, tc := range []struct{ raw, want string }{
		{"git+https://github.com/zz-org/zz-lib.git", "https://github.com/zz-org/zz-lib"},
		{"https://gitlab.com/zz-org/zz-lib/", "https://gitlab.com/zz-org/zz-lib"},
		{"https://zz.example.invalid/zz-lib", "https://zz.example.invalid/zz-lib"},
		{"https://user:secret@github.com/zz-org/zz-lib", ""},
		{"https://github.com/zz-org/zz-lib?ref=main", ""},
		{"https://github.com/zz-org/zz-lib#readme", ""},
		{"http://github.com/zz-org/zz-lib", ""},
		{"git://github.com/zz-org/zz-lib.git", ""},
		{"https://github.com/" + strings.Repeat("a", 200), ""},
	} {
		if got := RepositoryURL(tc.raw); got != tc.want {
			t.Errorf("RepositoryURL(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
	if p := pointers("https://github.com/zz-org/zz-lib"); len(p) != 2 || p[1].URL != "https://github.com/zz-org/zz-lib/releases" {
		t.Fatalf("github pointers %+v", p)
	}
	if p := pointers("https://zz.example.invalid/zz-lib"); len(p) != 1 || p[0].Kind != "repository" {
		t.Fatalf("other host pointers %+v", p)
	}
	f, child := subjectFixture(t, false)
	f.rec("rec-d", "zz-d", "candidate-found", child)
	f.action("parent-upgrade", "zz-d", loc("zz-d"), "1.0.0", "3.0.0", "major", "rec-d")
	f.cover(child)
	f.packages["zz-d"] = PackageFacts{Repository: "git+https://github.com/zz-org/zz-d.git"}
	d := byID(built(t, f.input()).Records)["dep:package.json:zz-d"]
	if !slices.Equal(d.CodeChange.Crosses, []string{"2", "3"}) || len(d.CodeChange.Pointers) != 2 {
		t.Fatalf("code change %+v", d.CodeChange)
	}
}

func TestDigestAdvisoryRefs(t *testing.T) {
	f := newFixture(t)
	f.declare("zz-d", "^1.0.0", "prod", "1.0.0")
	for i := range 23 {
		band := "low"
		if i == 22 {
			band = "critical"
		}
		f.affected(loc(fmt.Sprintf("zz-d/node_modules/zz-c%02d", i)), fmt.Sprintf("zz-c%02d", i), "1.0.0", "prod", band, "zz-d")
	}
	f.rec("rec-d", "zz-d", "unknown")
	res := built(t, f.input())
	d := byID(res.Records)["dep:package.json:zz-d"]
	if len(d.Advisories.IDs) != 20 || d.Advisories.More != 3 || d.Advisories.IDs[0] != "GHSA-zzzz-zzzz-0023" {
		t.Fatalf("advisories %+v", d.Advisories)
	}
	// Native IDs map to the primary ID through any member of the advisory's ids; a native ID no
	// findings advisory carries is kept as written.
	f2 := newFixture(t)
	f2.declare("zz-d", "^1.0.0", "prod", "1.0.0")
	f2.affected(loc("zz-d/node_modules/zz-c"), "zz-c", "1.0.0", "prod", "high", "zz-d")
	f2.copies.Copies[0].AdvisoryIDs = append(f2.copies.Copies[0].AdvisoryIDs, "npm-advisory:9999")
	f2.project.Libraries[0].Advisories[0].IDs = []string{"GHSA-zzzz-zzzz-0001", "CVE-2026-1111", "npm-advisory:1001"}
	d2 := byID(built(t, f2.input()).Records)["dep:package.json:zz-d"]
	if !slices.Equal(d2.Advisories.IDs, []string{"GHSA-zzzz-zzzz-0001", "npm-advisory:9999"}) {
		t.Fatalf("mapped IDs %v", d2.Advisories.IDs)
	}
}
