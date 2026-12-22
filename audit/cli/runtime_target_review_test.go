package cli

import (
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestRuntimeTargetLinkedNodeDependency(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, target, reason string
		workspace            bool
	}{
		{"file dependency", "24.x", "stepped_down:excludes_line", false},
		{"declared workspace", "26.x", "newest_maintained", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			member := "vendor/zz-local"
			if tc.workspace {
				member = "packages/zz-local"
			}
			out := nodeFixtureRun(t, "node-ordering", func(target string) {
				put(t, filepath.Join(target, member, "package.json"), []byte(`{"name":"zz-local","version":"1.0.0","engines":{"node":">=18 <26"}}`))
				editJSON(t, filepath.Join(target, "package.json"), func(doc map[string]any) {
					if tc.workspace {
						doc["workspaces"] = []string{"packages/*"}
					} else {
						doc["dependencies"].(map[string]any)["zz-local"] = "file:" + member
					}
				})
				editJSON(t, filepath.Join(target, "package-lock.json"), func(doc map[string]any) {
					packages := doc["packages"].(map[string]any)
					root := packages[""].(map[string]any)
					if tc.workspace {
						root["workspaces"] = []string{"packages/*"}
					} else {
						root["dependencies"].(map[string]any)["zz-local"] = "file:" + member
					}
					packages["node_modules/zz-local"] = map[string]any{"resolved": member, "link": true}
					packages[member] = map[string]any{"name": "zz-local", "version": "1.0.0", "engines": map[string]any{"node": ">=18 <26"}}
				})
			})
			if got := runManifest(t, out).Projects[0].Project.Workspaces; slices.Contains(got, member) != tc.workspace {
				t.Fatalf("wrong captured workspace members %v", got)
			}
			b := baselineOf(t, out)
			if b.Recommended != tc.target || b.RecommendedReason != tc.reason || fallbackLine(b) != "24.x" ||
				!slices.ContainsFunc(b.Impact, func(row facts.RuntimeImpact) bool {
					return row.Location == member && row.Line == "26" && row.Reason == "excludes_line"
				}) {
				t.Errorf("target %s (%s), fallback %s, impact %+v", b.Recommended, b.RecommendedReason, fallbackLine(b), b.Impact)
			}
		})
	}
}

func TestRuntimeTargetNodeManifestImpact(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, mirror, engines, reason string
	}{
		{"npm absent mirror", "", ">=18 <21", "excludes_line"},
		{"npm matching mirror", ">=18 <21", ">=18 <21", "excludes_line"},
		{"npm stale mirror", ">=27", ">=18 <21", "excludes_line"},
		{"pnpm", "", ">=18 <21", "excludes_line"},
		{"pnpm project minimum", "", ">=27", "requires_newer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			editManifest := func(target string) {
				editJSON(t, filepath.Join(target, "package.json"), func(doc map[string]any) {
					doc["engines"] = map[string]any{"node": tc.engines}
				})
			}
			var out string
			if strings.HasPrefix(tc.name, "npm") {
				out = nodeFixtureRun(t, "node-ordering", func(target string) {
					editManifest(target)
					editJSON(t, filepath.Join(target, "package-lock.json"), func(doc map[string]any) {
						root := doc["packages"].(map[string]any)[""].(map[string]any)
						if tc.mirror == "" {
							delete(root, "engines")
						} else {
							root["engines"] = map[string]any{"node": tc.mirror}
						}
					})
				})
			} else {
				fakeTools(t, "pnpm")
				target := cloneFixture(t, t.TempDir(), "pnpm/vuln-nextjs")
				editManifest(target)
				if tc.reason == "requires_newer" {
					put(t, filepath.Join(target, ".nvmrc"), []byte("18.0.0\n"))
				}
				out = filepath.Join(t.TempDir(), "out")
				env := lifecycleEnv()
				env.advisoryTransport = adviceTransport(noAdvisoryLookup)
				env.packageTransport = runtimeFixtureRegistry(t, "node-ordering")
				expect(t, 0, env, "run", "--target", target, "--out", out, "--no-input", "--sources", "osv", "--remediation-facts", "--min-release-age=0")
			}
			b := baselineOf(t, out)
			if b.Recommended != "26.x" || b.RecommendedReason != "newest_maintained" ||
				fallbackLine(b) != "24.x" || slices.Contains(b.Limits, "recommended_below_locked_minimum") {
				t.Fatalf("project range interfered with admission: %+v", b)
			}
			for line, impact := range map[string][]facts.RuntimeImpact{"26": b.Impact, "24": b.Fallback.Impact} {
				var own []facts.RuntimeImpact
				for _, row := range impact {
					if row.Line == line && row.Location == "package.json" {
						own = append(own, row)
					}
				}
				if len(own) != 1 || own[0].Requires != tc.engines || own[0].Reason != tc.reason {
					t.Errorf("line %s needs one manifest impact for %s (%s), got %+v", line, tc.engines, tc.reason, own)
				}
			}
			replay := filepath.Join(t.TempDir(), "replay")
			expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
			if !reflect.DeepEqual(b, baselineOf(t, replay)) {
				t.Error("plain replay changed manifest impact")
			}
		})
	}
}

func TestRuntimeTargetPythonSameLine(t *testing.T) {
	serial(t)
	savedTime := lifecycleTime
	t.Cleanup(func() { lifecycleTime = savedTime })
	lifecycleTime = time.Date(2032, 6, 1, 0, 0, 0, 0, time.UTC)
	out := pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil),
		withPythonFiles(t, map[string]string{".python-version": "3.16\n"}))
	entry, projection := projectionOf(t, out)
	b := entry.Runtime
	if b.Current != "3.16" || b.CurrentStatus != "ending" || b.Recommended != "3.16.x" || projection.Line != "3.16" {
		t.Fatalf("want a diagnostic projection of the ending, bound line: %+v", b)
	}
	if !slices.Contains(b.Limits, "no_forward_runtime_target") {
		t.Errorf("no explanation for the missing forward target in %v", b.Limits)
	}
	if entry.Plan == nil {
		t.Fatal("missing current plan")
	}
	if got := entry.Plan.Actions; len(got) != 1 || got[0].Package != "zz-easy" || slices.ContainsFunc(got, func(action facts.PlanAction) bool {
		return action.Action == "runtime-upgrade" || action.Basis == "projected" || action.Prerequisite != ""
	}) {
		t.Errorf("want only the independent current action, got %+v", got)
	}
}

// TestRuntimeTargetHistoricalEnrichReplay: enrich refuses a bundle frozen by evaluator 11 before
// 19H, names --reevaluate and leaves the bundle unchanged. Re-evaluated into a new folder, the
// bundle enriches to adaptive rows on its original lifecycle assessment and snapshot, and a
// plain replay reproduces them.
func TestRuntimeTargetHistoricalEnrichReplay(t *testing.T) {
	parallel(t)
	out := filepath.Join(t.TempDir(), "old")
	copyTree(t, filepath.Join("..", "testdata", "runtime", "pre-target", "node-ordering"), out)
	original := findings(t, out).Runtimes
	if original == nil || slices.ContainsFunc(original.Summary, func(row model.RuntimeRow) bool { return row.SuggestedReason != "" }) {
		t.Fatalf("want historical lifecycle rows, got %+v", original)
	}
	before := treeDigests(t, out)
	env := replayEnv(t, lifecycleTime.Add(time.Hour))
	got := expect(t, 3, env, "enrich", "--out", out, "--offline", "--remediation-facts")
	if !strings.Contains(got.stderr, "saved candidate evaluator 11 differs") || !strings.Contains(got.stderr, "--reevaluate") {
		t.Errorf("enrich of an evaluator-11 bundle: %s", got.stderr)
	}
	if after := treeDigests(t, out); !maps.Equal(before, after) {
		t.Error("a refused enrich changed the bundle")
	}

	migrated := filepath.Join(t.TempDir(), "migrated")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--reevaluate", "--out", migrated)
	expect(t, 0, env, "enrich", "--out", migrated, "--offline", "--remediation-facts")
	m := runManifest(t, migrated)
	if m.AdvisoryEvidence != nil || m.CandidateAssessedAt != lifecycleTime.Add(time.Hour).Format(time.RFC3339Nano) ||
		m.LifecycleReplayedBy != lifecycleReplayEnrich {
		t.Fatalf("enrich must publish a new assessment without advisory evidence, got evidence %v time %s marker %s",
			m.AdvisoryEvidence, m.CandidateAssessedAt, m.LifecycleReplayedBy)
	}
	refreshed := findings(t, migrated).Runtimes
	if refreshed == nil || refreshed.AssessedAt != original.AssessedAt || !reflect.DeepEqual(refreshed.Schedule, original.Schedule) ||
		!slices.ContainsFunc(refreshed.Summary, func(row model.RuntimeRow) bool { return row.SuggestedReason == "stepped_down:lts_unrecorded" }) {
		t.Errorf("enrich should publish adaptive rows on the original assessment and snapshot: %+v", refreshed)
	}
	replay := filepath.Join(t.TempDir(), "replay")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(migrated, "raw"), "--out", replay)
	if replayed := findings(t, replay).Runtimes; !reflect.DeepEqual(refreshed, replayed) {
		t.Errorf("plain replay changed enriched lifecycle rows\nenriched: %+v\nreplayed: %+v", refreshed, replayed)
	}
}

func TestRuntimeTargetFallbackProjectionViews(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, pin, query, warning, limit string
		registryStatus                   map[string]int
	}{
		{"blocked", "", `"projection":{"status":"conditional","blocker_count":1`, "fallback projection has 1 blocker", "", nil},
		{"partially known", "", `"projection":{"status":"conditional","blocker_count":1`, "fallback projection has 1 blocker and uncertain evidence",
			"metadata_unavailable:zz-web", map[string]int{"zz-web/2.0.0": 500}},
		{"unknown", "", `"projection":{"status":"unknown","blocker_count":0`, "fallback projection uncertain", "metadata_unavailable:zz-web",
			map[string]int{"zz-web/2.0.0": 500, "zz-tool/3.0.0": 500, "zz-easy/1.0.1": 500}},
		{"absent", "3.15\n", "", "", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var edit func(string)
			if tc.pin != "" {
				edit = withPythonFiles(t, map[string]string{".python-version": tc.pin})
			}
			out := pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", tc.registryStatus), edit)
			query := queryRuntimeLines(t, out, "--environment", "project")[1]
			if tc.query == "" {
				if strings.Contains(query, `"projection":`) {
					t.Error("query invented fallback projection evidence")
				}
			} else if !strings.Contains(query, tc.query) || !strings.Contains(query, `"blockers":[]`) {
				t.Errorf("query must show fallback projection %s with no evaluated target blockers: %s", tc.query, query)
			}
			if tc.limit != "" && !strings.Contains(query, tc.limit) {
				t.Errorf("query lost fallback projection limit %q: %s", tc.limit, query)
			}
			for _, name := range []string{"report.html", "summary.md"} {
				content := string(get(t, filepath.Join(out, name)))
				if tc.warning == "" {
					if strings.Contains(content, "fallback projection") {
						t.Errorf("%s invented a fallback projection warning", name)
					}
				} else if !strings.Contains(content, tc.warning) {
					t.Errorf("%s missing %q", name, tc.warning)
				}
			}
		})
	}
}

func TestRuntimeTargetComputesImpactOnce(t *testing.T) {
	parallel(t)
	tested := map[string]int{}
	rules := rangeRules{
		runtime: "node",
		match: func(version, _ string) (bool, bool) {
			tested[version]++
			return false, true
		},
		minimum:    func(string) string { return "" },
		laterPatch: func(string, string, string) bool { return true },
	}
	requirements := []facts.RuntimeImpact{{Location: "node_modules/dependency", Requires: ">=24.1 <25"}}
	own := func(string) bool { return false }
	impact := cachedLockImpact(requirements, rules)
	admit := lineAdmission(impact, own)
	for _, line := range []string{"26", "24", "24"} {
		if !admit(line).Excluded {
			t.Errorf("line %s should retain its exclusion", line)
		}
	}
	b := &facts.RuntimeBaseline{Runtime: "node", Current: "24.0.0", Recommended: "24.x",
		Fallback: &facts.RuntimeFallback{Line: "24.x"}}
	choice := freshness.Choice{SteppedOver: []string{"26"}, Fallback: "24"}
	applyLockImpact(b, choice, impact, true, own, false)
	if !reflect.DeepEqual(tested, map[string]int{"24.0.0": 1, "24.99999.0": 1, "26.99999.0": 1}) {
		t.Errorf("each prospective line and the bound release should be matched once, got %v", tested)
	}
	if len(b.Fallback.Impact) != 1 || b.Fallback.Impact[0].Reason != "excludes_line" ||
		!slices.ContainsFunc(b.Impact, func(row facts.RuntimeImpact) bool { return row.Line == "24" && row.Reason == "requires_newer_patch" }) {
		t.Errorf("fallback and bound impact must remain distinct: %+v, %+v", b.Fallback.Impact, b.Impact)
	}
}
