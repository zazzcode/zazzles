package cli

import (
	"encoding/json"
	"io/fs"
	"maps"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// editLifecycle rewrites the runtime_lifecycle object of a bundle's run.json.
func editLifecycle(t *testing.T, bundle string, edit func(raw map[string]any)) {
	t.Helper()
	rewriteManifest(t, bundle, func(m map[string]any) { edit(m["runtime_lifecycle"].(map[string]any)) })
}

// declarationWhere returns the saved declaration object a predicate selects.
func declarationWhere(t *testing.T, raw map[string]any, match func(d map[string]any) bool) map[string]any {
	t.Helper()
	for _, item := range raw["declarations"].([]any) {
		if d := item.(map[string]any); match(d) {
			return d
		}
	}
	t.Fatal("no matching declaration")
	return nil
}

// TestLifecycleReplay: a bundle captured at T1 replays at T2 under another embedded
// snapshot with the same runtimes; a fresh run at T2 differs. Tampered, swapped and
// unknown-image objects and an older algorithm are refused; --reevaluate derives a lifecycle-only
// bundle again; a pre-19 bundle replays with no runtimes.
func TestLifecycleReplay(t *testing.T) {
	target, out := lifecycleRun(t, "multi", 0)
	captured := findings(t, out).Runtimes
	later := lifecycleTime.AddDate(1, 2, 0)
	useSnapshot(t, loadSnapshotFile(t, "../testdata/runtime/schedules/replacement.json"))
	env := replayEnv(t, later)
	replay := func(t *testing.T, bundle string, code int, extra ...string) (string, cliResult) {
		t.Helper()
		dest := filepath.Join(t.TempDir(), "replay")
		got := invoke(ownEnv(t, env), append([]string{"ingest", "--raw", filepath.Join(bundle, "raw"), "--out", dest}, extra...)...)
		if got.code != code {
			t.Fatalf("ingest --raw %v: exit %d want %d: %s", extra, got.code, code, got.stderr)
		}
		return dest, got
	}
	t.Run("reproduces", func(t *testing.T) {
		dest, _ := replay(t, out, 0)
		if got := findings(t, dest).Runtimes; !reflect.DeepEqual(got, captured) {
			t.Fatalf("replay changed runtimes:\n%+v\nwant\n%+v", got, captured)
		}
		if m := runManifest(t, dest); m.LifecycleReplayedBy != lifecycleReplayIngest || m.RuntimeLifecycle.AssessedAt != captured.AssessedAt {
			t.Fatalf("marker %q, assessed_at %s", m.LifecycleReplayedBy, m.RuntimeLifecycle.AssessedAt)
		}
		if m := runManifest(t, out); m.LifecycleReplayedBy != "" {
			t.Fatal("a fresh run carries a replay marker")
		}
	})
	t.Run("fresh run differs", func(t *testing.T) {
		fresh := filepath.Join(t.TempDir(), "fresh")
		expect(t, 0, replayEnvWithTools(t, later), "run", "--target", target, "--out", fresh, "--no-input")
		got := findings(t, fresh).Runtimes
		if got == nil || got.AssessedAt == captured.AssessedAt || got.Schedule.ID == captured.Schedule.ID {
			t.Fatalf("fresh run at T2: %+v", got)
		}
	})
	_, eolNode := lifecycleRun(t, "eol-node", 0)
	var swapped map[string]any
	if err := json.Unmarshal(get(t, filepath.Join(eolNode, "raw", "run.json")), &swapped); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		edit  func(raw map[string]any)
		query bool
	}{
		{"tampered line", func(raw map[string]any) {
			declarationWhere(t, raw, func(d map[string]any) bool { return d["source"] == "python_version_file" })["normalized"] = []any{"3.11"}
		}, true},
		{"swapped object", func(raw map[string]any) {
			clear(raw)
			maps.Copy(raw, swapped["runtime_lifecycle"].(map[string]any))
		}, true},
		{"tampered container line", func(raw map[string]any) {
			d := declarationWhere(t, raw, func(d map[string]any) bool { return d["source"] == "container_stage" && d["stage_role"] == "final" })
			d["kind"], d["normalized"] = "exact", []any{"24"}
		}, false},
		{"unknown image", func(raw map[string]any) {
			declarationWhere(t, raw, func(d map[string]any) bool { return d["source"] == "container_stage" })["ref"] = "img:image-0000000000000000"
		}, false},
		{"older algorithm", func(raw map[string]any) { raw["algorithm"] = "audit-lifecycle-0" }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bundle := filepath.Join(t.TempDir(), "bundle")
			copyTree(t, out, bundle)
			editLifecycle(t, bundle, tc.edit)
			if _, got := replay(t, bundle, 3); !strings.Contains(got.stderr, "runtime lifecycle") {
				t.Errorf("stderr %s", got.stderr)
			}
			if tc.query {
				if r := queryRun(t, "summary", "--project", ".", "--bundle", bundle); r.code != 3 || !strings.Contains(r.stderr, "runtime lifecycle") {
					t.Errorf("query: exit %d, stderr %s", r.code, r.stderr)
				}
				if plan := planReportDigest(bundle, findings(t, bundle)); plan.manifest != nil || plan.summary.notice == "" {
					t.Error("report rebuilt the digest from a tampered lifecycle object")
				}
			}
		})
	}
	t.Run("reevaluate", func(t *testing.T) {
		bundle := filepath.Join(t.TempDir(), "bundle")
		copyTree(t, out, bundle)
		editLifecycle(t, bundle, func(raw map[string]any) { raw["algorithm"] = "audit-lifecycle-0" })
		dest, _ := replay(t, bundle, 0, "--reevaluate")
		m := runManifest(t, dest)
		if got := findings(t, dest).Runtimes; !reflect.DeepEqual(got, captured) || m.RuntimeLifecycle.Algorithm != lifecycle.Algorithm ||
			m.ReevaluatedFrom == nil || m.ReevaluatedFrom.LifecycleAlgorithm != "audit-lifecycle-0" || m.ReevaluatedFrom.CandidateEvaluationVersion != 0 {
			t.Fatalf("re-evaluated: %+v %+v", m.ReevaluatedFrom, got)
		}
		if _, got := replay(t, out, 3, "--reevaluate"); !strings.Contains(got.stderr, "--reevaluate needs a saved candidate assessment or an older lifecycle algorithm") {
			t.Errorf("current algorithm: %s", got.stderr)
		}
	})
	t.Run("pre-19 bundle", func(t *testing.T) {
		bundle := filepath.Join(t.TempDir(), "bundle")
		copyTree(t, out, bundle)
		rewriteManifest(t, bundle, func(m map[string]any) { delete(m, "runtime_lifecycle") })
		dest, _ := replay(t, bundle, 0)
		if f := findings(t, dest); f.Runtimes != nil || runManifest(t, dest).LifecycleReplayedBy != "" {
			t.Fatal("a pre-19 bundle replayed with runtimes")
		}
	})
}

// replayEnvWithTools is replayEnv on a target the fake tools can audit again.
func replayEnvWithTools(t *testing.T, at time.Time) Env {
	env := testEnv()
	env.Now = func() time.Time { return at }
	return env
}

// TestFreshAssessmentOneClockRead: a fresh run reads the clock once for its
// assessment, so generated_at, the candidate fetch time and the lifecycle's assessed_at agree on
// a clock that moves at every read.
func TestFreshAssessmentOneClockRead(t *testing.T) {
	parallel(t)
	for _, command := range []string{"run", "ingest"} {
		t.Run(command, func(t *testing.T) {
			fakeTools(t, "npm", "pnpm")
			dir := t.TempDir()
			target := cloneFixture(t, dir, "runtime/eol-node")
			out := filepath.Join(dir, "out")
			env := testEnv()
			var mu sync.Mutex
			tick := lifecycleTime
			env.Now = func() time.Time {
				mu.Lock()
				defer mu.Unlock()
				tick = tick.Add(time.Second)
				return tick
			}
			env.packageTransport, env.advisoryTransport = refusingTransport(t), refusingTransport(t)
			args := []string{command, "--target", target, "--out", out, "--offline", "--remediation-facts"}
			if command == "run" {
				args = append(args, "--no-input")
			} else {
				args = append(args, "--npm-all", filepath.Join(target, "all.json"), "--npm-prod", filepath.Join(target, "prod.json"))
			}
			expect(t, 0, env, args...)
			m, f := runManifest(t, out), findings(t, out)
			if m.CandidateAssessedAt == "" || m.RuntimeLifecycle == nil || f.Runtimes == nil {
				t.Fatalf("assessment not recorded: %q %+v", m.CandidateAssessedAt, m.RuntimeLifecycle)
			}
			for name, got := range map[string]string{"findings generated_at": f.GeneratedAt, "candidate_assessed_at": m.CandidateAssessedAt,
				"runtime_lifecycle.assessed_at": m.RuntimeLifecycle.AssessedAt, "runtimes.assessed_at": f.Runtimes.AssessedAt} {
				if got != m.GeneratedAt {
					t.Errorf("%s %s, generated_at %s", name, got, m.GeneratedAt)
				}
			}
		})
	}
}

// TestLifecycleLegacyBundles: every saved bundle under audit/testdata validates, replays and
// queries as at the slice base: a bundle without a lifecycle object replays with no runtimes,
// and one with an object reproduces it, unless an older evaluator froze it and it is re-evaluated.
func TestLifecycleLegacyBundles(t *testing.T) {
	parallel(t)
	var bundles []string
	err := filepath.WalkDir("../testdata", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && filepath.Base(name) == "run.json" && filepath.Base(filepath.Dir(name)) == "raw" {
			bundles = append(bundles, filepath.Dir(filepath.Dir(name)))
		}
		return err
	})
	if err != nil || len(bundles) < 3 {
		t.Fatalf("saved bundles %v: %v", bundles, err)
	}
	env := replayEnv(t, lifecycleTime)
	for _, saved := range bundles {
		t.Run(filepath.ToSlash(saved), func(t *testing.T) {
			if _, err := schema.ValidateBundle(saved, recommendationEvaluator); err != nil {
				t.Fatalf("validate: %v", err)
			}
			queryOK(t, "summary", "--bundle", saved)
			bundle := filepath.Join(t.TempDir(), "bundle")
			copyTree(t, saved, bundle)
			m := runManifest(t, bundle)
			var args []string
			if v := m.CandidateEvaluationVersion; v != nil && *v != recommendationEvaluator {
				args = append(args, "--reevaluate")
			}
			dest := filepath.Join(t.TempDir(), "replay")
			got := invoke(ownEnv(t, env), append([]string{"ingest", "--raw", filepath.Join(bundle, "raw"), "--out", dest}, args...)...)
			// Audit has no reader for a Maven project yet. The reader takes this exception away.
			if filepath.Clean(saved) == filepath.Clean(inventoryBundle) {
				if got.code != 3 || !strings.Contains(got.stderr, "Audit has no reader") {
					t.Fatalf("replay: exit %d, %s", got.code, got.stderr)
				}
				return
			}
			if got.code == 2 || !fileExists(filepath.Join(dest, "findings.json")) {
				t.Fatalf("replay: exit %d, %s", got.code, got.stderr)
			}
			replayed := findings(t, dest)
			if m.RuntimeLifecycle == nil {
				if replayed.Runtimes != nil || runManifest(t, dest).RuntimeLifecycle != nil {
					t.Fatal("a bundle without a lifecycle object replayed with one")
				}
				return
			}
			saved := findings(t, bundle).Runtimes
			if len(args) != 0 {
				// A bundle frozen by an older evaluator is re-evaluated: its rows follow this build,
				// on the saved lifecycle assessment and snapshot.
				if replayed.Runtimes == nil || saved == nil || replayed.Runtimes.AssessedAt != saved.AssessedAt ||
					!reflect.DeepEqual(replayed.Runtimes.Schedule, saved.Schedule) {
					t.Fatalf("a re-evaluated bundle changed its lifecycle assessment or snapshot: %+v", replayed.Runtimes)
				}
				return
			}
			if !reflect.DeepEqual(replayed.Runtimes, saved) {
				t.Fatal("replay changed the saved runtimes")
			}
		})
	}
}
