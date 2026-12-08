package digest

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// subjectFixture declares zz-d with its own copy and one copy beneath it.
func subjectFixture(t *testing.T, ownAffected bool) (*fixture, string) {
	f := newFixture(t)
	f.declare("zz-d", "^1.0.0", "prod", "1.0.0")
	if ownAffected {
		f.affected(loc("zz-d"), "zz-d", "1.0.0", "prod", "high", "zz-d")
	}
	child := loc("zz-d/node_modules/zz-c")
	f.affected(child, "zz-c", "1.0.0", "prod", "moderate", "zz-d")
	return f, child
}

func TestDigestActionClassLadder(t *testing.T) {
	for _, tc := range []struct {
		name  string
		class string
		build func(t *testing.T) *fixture
		check func(t *testing.T, r Record)
	}{
		{"rule 2 replace: no release and every trial none or ineligible", ClassReplace, func(t *testing.T) *fixture {
			f, child := subjectFixture(t, false)
			r := f.rec("rec-d", "zz-d", "none-available")
			r.Evaluated = []facts.RecommendationTrial{{Target: "1.1.0", Status: "none-available"}, {Target: "2.0.0", Status: "candidate-found", Eligibility: "ineligible"}}
			f.remain(child, "no_clearing_release")
			return f
		}, nil},
		{"rule 2 replace: every solely controlled left copy has a replace step for the dependency", ClassReplace, func(t *testing.T) *fixture {
			f, child := subjectFixture(t, false)
			f.rec("rec-d", "zz-d", "candidate-found")
			f.remain(child, "no_clearing_release", facts.RecommendationStep{Action: "replace", Package: "zz-d", Location: loc("zz-d"), Reason: "no_clearing_release_deprecated"})
			return f
		}, func(t *testing.T, r Record) {
			if r.Leaves.ByReason["no_clearing_release_deprecated"] != 1 {
				t.Fatalf("leaves %+v", r.Leaves)
			}
		}},
		{"unknown recommendation gives none with its hold reason", ClassNone, func(t *testing.T) *fixture {
			f, child := subjectFixture(t, false)
			f.rec("rec-d", "zz-d", "unknown")
			f.remain(child, "recommendation_limit", facts.RecommendationStep{Action: "replace", Package: "zz-d", Location: loc("zz-d"), Reason: "no_clearing_release"})
			f.recs[0].Status = "unknown"
			return f
		}, nil},
		{"rule 3 major", ClassMajor, func(t *testing.T) *fixture {
			f, child := subjectFixture(t, false)
			f.rec("rec-d", "zz-d", "candidate-found", child)
			f.action("parent-upgrade", "zz-d", loc("zz-d"), "1.0.0", "2.0.0", "major", "rec-d")
			f.cover(child)
			return f
		}, nil},
		{"rule 4 bump", ClassBump, func(t *testing.T) *fixture {
			f, child := subjectFixture(t, true)
			f.rec("rec-d", "zz-d", "candidate-found", loc("zz-d"), child)
			f.action("direct-upgrade", "zz-d", loc("zz-d"), "1.0.0", "1.3.0", "minor", "rec-d")
			f.cover(loc("zz-d"), child)
			return f
		}, nil},
		{"bump with a clearing release and a no-route copy", ClassBump, func(t *testing.T) *fixture {
			f, child := subjectFixture(t, true)
			f.rec("rec-d", "zz-d", "candidate-found", loc("zz-d"))
			f.action("direct-upgrade", "zz-d", loc("zz-d"), "1.0.0", "1.3.0", "minor", "rec-d")
			f.cover(loc("zz-d"))
			f.remain(child, "no_clearing_release", facts.RecommendationStep{Action: "replace", Package: "zz-c", Location: child, Reason: "no_clearing_release"})
			return f
		}, func(t *testing.T, r Record) {
			if len(r.Residual) != 1 || r.Residual[0].Route.Class != ClassReplace || !slices.Contains(r.Notes, NotePartialReplace) {
				t.Fatalf("residual %+v notes %v", r.Residual, r.Notes)
			}
		}},
		{"rule 5 parent-led", ClassParent, func(t *testing.T) *fixture {
			f, child := subjectFixture(t, false)
			f.rec("rec-d", "zz-d", "candidate-found", child)
			f.action("parent-upgrade", "zz-d", loc("zz-d"), "1.0.0", "1.1.0", "minor", "rec-d")
			f.cover(child)
			return f
		}, nil},
		{"rule 6 override", ClassOverride, func(t *testing.T) *fixture {
			f, child := subjectFixture(t, false)
			f.rec("rec-d", "zz-d", "unknown")
			f.remain(child, "range_excludes", step("override", "zz-c", child, "1.0.0", "1.0.4", "patch"))
			return f
		}, func(t *testing.T, r Record) {
			if r.Clears.Via != "set:.:override" || r.Basis != basisPlan || slices.Contains(Flags(r, nil), "step") {
				t.Fatalf("clears %+v basis %s flags %v", r.Clears, r.Basis, Flags(r, nil))
			}
		}},
		{"rule 7 refresh-in-range", ClassRefresh, func(t *testing.T) *fixture {
			f, child := subjectFixture(t, false)
			f.rec("rec-d", "zz-d", "candidate-found", child)
			f.action("child-refresh", "zz-c", child, "1.0.0", "1.0.2", "patch", "rec-d")
			f.cover(child)
			return f
		}, nil},
		{"rule 8 none", ClassNone, func(t *testing.T) *fixture {
			f, child := subjectFixture(t, false)
			f.rec("rec-d", "zz-d", "unknown")
			f.remain(child, "range_excludes")
			return f
		}, nil},
		{"opaque root", ClassNone, func(t *testing.T) *fixture {
			f := newFixture(t)
			f.declare("zz-d", "", "prod", "1.0.0")
			child := loc("zz-d/node_modules/zz-c")
			f.affected(child, "zz-c", "1.0.0", "prod", "moderate", "zz-d")
			f.rec("rec-d", "zz-d", "unknown")
			f.remain(child, "range_excludes")
			return f
		}, func(t *testing.T, r Record) {
			if r.Opaque == nil || r.Declared != "" || !slices.Contains(Flags(r, nil), "opaque") {
				t.Fatalf("opaque %+v declared %q", r.Opaque, r.Declared)
			}
		}},
		{"declared in two sections", ClassNone, func(t *testing.T) *fixture {
			f, child := subjectFixture(t, false)
			f.declareIn("package.json", "zz-d", "^1.0.0", "dev", "1.0.0", loc("zz-d"))
			f.rec("rec-d", "zz-d", "unknown")
			f.remain(child, "range_excludes")
			return f
		}, func(t *testing.T, r Record) {
			if r.DeclaredIn != "dependencies" {
				t.Fatalf("declared_in %s", r.DeclaredIn)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := built(t, tc.build(t).input())
			count := 0
			for _, r := range res.Records {
				if r.Kind == KindDependency && r.Name == "zz-d" {
					count++
				}
			}
			r := byID(res.Records)["dep:package.json:zz-d"]
			if count != 1 || r.Action == nil || r.Action.Class != tc.class {
				t.Fatalf("%d records; class %+v, want %s", count, r.Action, tc.class)
			}
			if tc.check != nil {
				tc.check(t, r)
			}
		})
	}
	t.Run("rule 1 remove-unused is never chosen without usage evidence, and its record validates", func(t *testing.T) {
		res := built(t, twoControllers(t).input())
		for _, r := range res.Records {
			if r.Action != nil && r.Action.Class == ClassRemove {
				t.Fatalf("%s is remove-unused without a usage scan", r.ID)
			}
		}
		r := byID(res.Records)["dep:package.json:zz-ctl-a"]
		r.Action = &Action{Class: ClassRemove, ManifestEdit: true, CommandReason: commandUnverified, Cwd: "."}
		r.Fallback = &Action{Class: ClassParent, Target: "1.2.0", ManifestEdit: true, CommandReason: commandUnverified}
		r.Basis, r.Usage = "usage", &Usage{Status: "not-found", Confidence: "hint"}
		checkRecords(t, []Record{r})
		md, _ := Render(res.Header, []Record{r})
		if !strings.Contains(string(md), "| no | ") || !strings.Contains(string(md), "remove-unused") {
			t.Fatal("remove-unused row not rendered")
		}
	})
}

func TestDigestCanonicalOrder(t *testing.T) {
	f := newFixture(t)
	for _, name := range []string{"zz-a", "zz-b"} {
		f.declare(name, "^1.0.0", "prod", "1.0.0")
	}
	f.declare("zz-dev", "^1.0.0", "dev", "1.0.0")
	f.declare("zz-unknown", "^1.0.0", "prod", "1.0.0")
	shared := loc("zz-shared")
	f.affected(shared, "zz-shared", "1.0.0", "prod", "high", "zz-a", "zz-b")
	f.affected(loc("zz-a/node_modules/zz-pa"), "zz-pa", "1.0.0", "prod", "medium", "zz-a")
	f.affected(loc("zz-dev/node_modules/zz-pd"), "zz-pd", "1.0.0", "dev", "high", "zz-dev")
	f.affected(loc("zz-unknown/node_modules/zz-pu"), "zz-pu", "1.0.0", "unknown", "high", "zz-unknown")
	f.rec("rec-a", "zz-a", "candidate-found", shared, loc("zz-a/node_modules/zz-pa"))
	f.rec("rec-b", "zz-b", "candidate-found", shared)
	f.rec("rec-dev", "zz-dev", "candidate-found", loc("zz-dev/node_modules/zz-pd"))
	f.rec("rec-u", "zz-unknown", "candidate-found", loc("zz-unknown/node_modules/zz-pu"))
	f.action("parent-upgrade", "zz-a", loc("zz-a"), "1.0.0", "1.1.0", "minor", "rec-a")
	f.action("parent-upgrade", "zz-b", loc("zz-b"), "1.0.0", "1.1.0", "minor", "rec-b")
	f.action("parent-upgrade", "zz-dev", loc("zz-dev"), "1.0.0", "1.1.0", "minor", "rec-dev")
	f.action("parent-upgrade", "zz-unknown", loc("zz-unknown"), "1.0.0", "1.1.0", "minor", "rec-u")
	f.cover(shared, loc("zz-a/node_modules/zz-pa"), loc("zz-dev/node_modules/zz-pd"), loc("zz-unknown/node_modules/zz-pu"))
	in := f.input()
	res := built(t, in)
	var order []string
	for _, r := range res.Records {
		if r.Kind == KindDependency {
			order = append(order, r.Name)
		}
	}
	// zz-a clears two alone; zz-b one, of high band, before the dev and unknown-scope rows of
	// the same count and band, which keep scope order.
	if want := []string{"zz-a", "zz-b", "zz-dev", "zz-unknown"}; !slices.Equal(order, want) {
		t.Fatalf("order %v, want %v", order, want)
	}
	records := byID(res.Records)
	a, b := records["dep:package.json:zz-a"], records["dep:package.json:zz-b"]
	if *b.StandaloneClears != 1 || b.Clears.Copies != 0 || a.Clears.Copies != 2 {
		t.Fatalf("shared copy: zz-a clears %d, zz-b alone %d clears %d", a.Clears.Copies, *b.StandaloneClears, b.Clears.Copies)
	}
	if a.Affected.ByBand["moderate"] != 1 {
		t.Fatalf("medium not counted as moderate: %v", a.Affected.ByBand)
	}
	for seed := int64(1); seed <= 5; seed++ {
		again := Build(shuffled(in, seed))
		var got []string
		for _, r := range again.Records {
			got = append(got, r.ID)
		}
		var want []string
		for _, r := range res.Records {
			want = append(want, r.ID)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("seed %d changed the order: %v", seed, got)
		}
	}
}

func TestDigestCodeChangeHint(t *testing.T) {
	for _, tc := range []struct {
		name, change string
		hint         string
		reasons      []string
		ecosystem    string
	}{
		{"breaking move, usage not assessed", "major", hintLikely, []string{"crosses_breaking_boundary", "usage_not_assessed"}, "npm"},
		{"within the line", "minor", hintUnlikely, []string{"within_line"}, "npm"},
		{"unknown change size", "", hintUnknown, []string{"change_size_unknown"}, "npm"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, child := subjectFixture(t, false)
			f.rec("rec-d", "zz-d", "candidate-found", child)
			target := "1.1.0"
			if tc.change == "major" {
				target = "2.0.0"
			}
			f.action("parent-upgrade", "zz-d", loc("zz-d"), "1.0.0", target, tc.change, "rec-d")
			if tc.change == "" {
				f.plan.Actions[len(f.plan.Actions)-1].Current = "unknown"
			}
			f.cover(child)
			res := built(t, f.input())
			r := byID(res.Records)["dep:package.json:zz-d"]
			if r.CodeChange == nil || r.CodeChange.Hint != tc.hint || !slices.Equal(r.CodeChange.Reasons, tc.reasons) {
				t.Fatalf("code change %+v", r.CodeChange)
			}
			if slices.Contains(Flags(r, nil), "code-change") != (tc.hint == hintLikely) {
				t.Fatalf("flags %v", Flags(r, nil))
			}
			line, _ := EncodeRecord(r)
			if strings.Contains(string(line), "decision") {
				t.Fatal("a record names a decision")
			}
		})
	}
}

func TestDigestExploitMarkers(t *testing.T) {
	for _, tc := range []struct {
		name       string
		enriched   bool
		kevSource  bool
		listed     bool
		epss       []float64
		wantKEV    int
		wantEPSS   string
		wantStatus string
	}{
		{"listed and fetched", true, true, true, []float64{0.123456, 0.0421}, 1, "0.123", "`kev` fetched"},
		{"not listed", true, true, false, []float64{0.5}, 0, "0.5", "`kev` fetched"},
		{"catalogue not fetched", false, false, true, nil, 0, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, child := subjectFixture(t, false)
			lib := &f.project.Libraries[0]
			lib.Advisories[0].IDs = append(lib.Advisories[0].IDs, "CVE-2026-0001")
			e := &model.Enrichment{}
			if tc.listed {
				e.KEV = []model.KEVEntry{{CVE: "CVE-2026-0001", Listed: true}}
			}
			for _, score := range tc.epss {
				e.EPSS = append(e.EPSS, model.EPSSScore{CVE: "CVE-2026-0001", Score: score})
			}
			lib.Advisories[0].Enrichment = e
			f.rec("rec-d", "zz-d", "unknown")
			f.remain(child, "range_excludes")
			in := f.input()
			if tc.enriched {
				in.Findings.AdvisoryDetails = "enabled"
				no := false
				in.Findings.Run = &model.RunRecord{Options: &model.RunOptions{AdvisoryOptions: model.AdvisoryOptions{Sources: []string{"osv", "kev", "epss"}, RemediationFacts: &no}}}
			}
			res := built(t, in)
			r := byID(res.Records)["dep:package.json:zz-d"]
			if r.Advisories.KEV != tc.wantKEV || slices.Contains(Flags(r, nil), "exploited") != (tc.wantKEV > 0) {
				t.Fatalf("kev %d flags %v", r.Advisories.KEV, Flags(r, nil))
			}
			got := ""
			if r.Advisories.EPSSMax != nil {
				got = fmt.Sprint(*r.Advisories.EPSSMax)
			}
			if got != tc.wantEPSS {
				t.Fatalf("epss_max %q, want %q", got, tc.wantEPSS)
			}
			md, _ := Render(res.Header, res.Records)
			if tc.wantStatus != "" && !strings.Contains(string(md), tc.wantStatus) {
				t.Fatalf("run conditions lack the kev fetch status")
			}
		})
	}
}
