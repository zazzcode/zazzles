package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

func TestRuntimeReplayManifestSize(t *testing.T) {
	parallel(t)
	for _, command := range []string{"ingest", "enrich"} {
		t.Run(command, func(t *testing.T) {
			out := lifecycleOut(t, "eol-node")
			file := filepath.Join(out, "raw", "run.json")
			raw := string(get(t, file))
			// Place harmless indentation inside the inline object. Canonical bytes stay small.
			raw = strings.Replace(raw, `"runtimes":`, `"runtimes":`+strings.Repeat(" ", int(schema.RunLimit)), 1)
			put(t, file, []byte(raw))
			args := []string{"enrich", "--out", out, "--offline"}
			if command == "ingest" {
				args = []string{"ingest", "--raw", out, "--out", filepath.Join(t.TempDir(), "replay")}
			}
			expect(t, 3, lifecycleEnv(), args...)
		})
	}
}

func TestQueryChecksSavedScheduleOnEveryRead(t *testing.T) {
	parallel(t)
	original := engineBundle(t)
	for _, stored := range []bool{true, false} {
		name := "rebuilt"
		if stored {
			name = "stored"
		}
		t.Run(name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "bundle")
			copyTree(t, original, out)
			rewriteManifest(t, out, func(m map[string]any) {
				if !stored {
					delete(m, "dependencies")
				}
				m["runtime_schedules"].(map[string]any)["snapshot"].(map[string]any)["id"] = "runtime-schedules-other"
			})
			for _, command := range []string{"deps", "summary", "runtime", "validate"} {
				got := queryRun(t, command, "--bundle", out)
				if got.code != 3 {
					t.Errorf("%s = %d, want invalid: %s", command, got.code, got.stderr)
				}
				if command == "validate" && strings.Count(got.stderr, `"file":"raw/run.json"`) != 1 {
					t.Errorf("validate should report one result per file: %s", got.stderr)
				}
			}
		})
	}
	t.Run("no findings", func(t *testing.T) {
		out := lifecycleOut(t, "eol-node")
		for _, name := range []string{"findings.json", "evidence.json"} {
			if err := os.Remove(filepath.Join(out, name)); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
		}
		rewriteManifest(t, out, func(m map[string]any) {
			m["runtime_schedules"].(map[string]any)["snapshot"].(map[string]any)["id"] = "runtime-schedules-other"
		})
		if got := queryRun(t, "validate", "--bundle", out); got.code != 3 {
			t.Errorf("validate = %d, want invalid: %s", got.code, got.stderr)
		}
	})
}

func TestReplayChecksCompleteScheduleShape(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name string
		edit func(map[string]any)
	}{
		{"missing provisional", func(row map[string]any) { delete(row, "provisional") }},
		{"null provisional", func(row map[string]any) { row["provisional"] = nil }},
		{"missing nullable end", func(row map[string]any) { delete(row, "active_end") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := lifecycleOut(t, "eol-node")
			rewriteManifest(t, out, func(m map[string]any) {
				snapshot := m["runtime_schedules"].(map[string]any)["snapshot"].(map[string]any)
				runtime := snapshot["runtimes"].([]any)[0].(map[string]any)
				tc.edit(runtime["lines"].([]any)[0].(map[string]any))
			})
			expect(t, 3, lifecycleEnv(), "ingest", "--raw", out, "--out", filepath.Join(t.TempDir(), "replay"))
			if got := queryRun(t, "runtime", "--bundle", out); got.code != 3 {
				t.Errorf("runtime = %d, want invalid: %s", got.code, got.stderr)
			}
		})
	}
}

func TestRuntimeBaselineScheduleIdentity(t *testing.T) {
	parallel(t)
	fakeTools(t)
	setenv(t, "XDG_CONFIG_DIRS", t.TempDir())
	original, _ := captureRuntimeFamilies(t, t.TempDir(), fixedTime)
	for _, tc := range []struct {
		field string
		value any
	}{
		{"schedule_sha256", 42},
		{"schedule_id", "runtime-schedules-other"},
		{"schedule_retrieved", "2000-01-01"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "bundle")
			copyTree(t, original, out)
			file := filepath.Join(out, companionName)
			var doc map[string]any
			if err := json.Unmarshal(get(t, file), &doc); err != nil {
				t.Fatal(err)
			}
			rt := doc["candidates"].([]any)[0].(map[string]any)["runtime"].(map[string]any)
			rt[tc.field] = tc.value
			data, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			put(t, file, data)
			rewriteManifest(t, out, func(m map[string]any) {
				m["remediation"].(map[string]any)["sha256"] = digest(data)
			})
			expect(t, 3, replayEnv(t, fixedTime), "ingest", "--raw", out, "--reevaluate", "--out", filepath.Join(t.TempDir(), "replay"))
			if got := queryRun(t, "runtime", "--bundle", out); got.code != 3 {
				t.Errorf("runtime = %d, want invalid: %s", got.code, got.stderr)
			}
		})
	}
}

func TestQueryValidateReadsFindingsRuntimeReferences(t *testing.T) {
	parallel(t)
	out := lifecycleOut(t, "eol-node")
	editJSON(t, filepath.Join(out, "findings.json"), func(f map[string]any) {
		row := f["runtimes"].(map[string]any)["summary"].([]any)[0].(map[string]any)
		row["declarations"] = []any{"rd:" + strings.Repeat("a", 64)}
	})
	for _, command := range []string{"validate", "runtime"} {
		got := queryRun(t, command, "--bundle", out)
		if got.code != 3 || !strings.Contains(got.stderr, `"file":"findings.json"`) {
			t.Errorf("%s = %d, want invalid findings: %s %s", command, got.code, got.stdout, got.stderr)
		}
	}
}

func TestOlderQueryLifecycleChecksIdentity(t *testing.T) {
	original := lifecycleOut(t, "eol-node")
	editLifecycle(t, original, func(raw map[string]any) { raw["algorithm"] = "audit-lifecycle-0" })
	editJSON(t, filepath.Join(original, "findings.json"), func(f map[string]any) {
		f["runtimes"].(map[string]any)["algorithm"] = "audit-lifecycle-0"
	})
	useSnapshot(t, freshness.Embedded())
	other := lifecycleOut(t, "eol-node")
	editLifecycle(t, other, func(raw map[string]any) { raw["algorithm"] = "audit-lifecycle-0" })
	for _, name := range []string{"matching", "different clock", "different schedule"} {
		t.Run(name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "bundle")
			copyTree(t, original, out)
			want := 3
			switch name {
			case "matching":
				want = 0
			case "different clock":
				editLifecycle(t, out, func(raw map[string]any) { raw["assessed_at"] = "2020-01-01T00:00:00Z" })
			case "different schedule":
				swapRunObject(t, out, other, "runtime_lifecycle")
				swapRunObject(t, out, other, "runtime_schedules")
			}
			for _, command := range []string{"runtime", "validate"} {
				if got := queryRun(t, command, "--bundle", out); got.code != want {
					t.Errorf("%s = %d, want %d: %s", command, got.code, want, got.stderr)
				}
			}
		})
	}
}

func TestReportPreservesReplayMarkerWhenScheduleFails(t *testing.T) {
	parallel(t)
	out := lifecycleOut(t, "eol-node")
	replay := filepath.Join(t.TempDir(), "bundle")
	expect(t, 0, lifecycleEnv(), "ingest", "--raw", out, "--out", replay)
	rewriteManifest(t, replay, func(m map[string]any) {
		m["runtime_schedules"].(map[string]any)["sha256"] = strings.Repeat("a", 64)
	})
	expect(t, 0, lifecycleEnv(), "report", "--out", replay)
	for _, file := range []string{"report.html", "summary.md"} {
		if got := string(get(t, filepath.Join(replay, file))); !strings.Contains(got, "ingest_raw") {
			t.Errorf("%s loses the saved lifecycle replay marker", file)
		}
	}
}
