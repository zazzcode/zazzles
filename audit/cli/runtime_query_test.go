package cli

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// lifecycleOut is the bundle of a lifecycle fixture audited at lifecycleTime.
func lifecycleOut(t *testing.T, fixture string) string {
	t.Helper()
	_, out := lifecycleRun(t, fixture, 0)
	return out
}

// swapRunObject replaces one inline object of a bundle's raw/run.json with another bundle's.
func swapRunObject(t *testing.T, bundle, from, key string) {
	t.Helper()
	var source map[string]json.RawMessage
	if err := json.Unmarshal(get(t, filepath.Join(from, "raw", "run.json")), &source); err != nil {
		t.Fatal(err)
	}
	editJSON(t, filepath.Join(bundle, "raw", "run.json"), func(doc map[string]any) {
		var value any
		if err := json.Unmarshal(source[key], &value); err != nil {
			t.Fatal(err)
		}
		doc[key] = value
	})
}

// TestQueryRuntime: audit query runtime prints a header and the summary rows its filters key,
// refuses an unknown project, runtime, --scope and a table format, prints the measured-release
// schema, and a swapped inline lifecycle object or schedule fails validation with exit 3.
func TestQueryRuntime(t *testing.T) {
	out := lifecycleOut(t, "multi")
	f := findings(t, out)
	rowsOf := func(args ...string) []runtimeQueryRow {
		t.Helper()
		lines := queryRuntimeLines(t, out, args...)
		if !strings.Contains(lines[0], `"kind":"header","scope":"all","lifecycle":"recorded"`) {
			t.Fatalf("header: %s", lines[0])
		}
		var rows []runtimeQueryRow
		for _, line := range lines[1:] {
			var row runtimeQueryRow
			if err := json.Unmarshal([]byte(line), &row); err != nil {
				t.Fatal(err)
			}
			rows = append(rows, row)
		}
		return rows
	}
	for _, tc := range []struct {
		name string
		args []string
		keep func(model.RuntimeRow) bool
	}{
		{"all", nil, func(model.RuntimeRow) bool { return true }},
		{"project", []string{"--project", "services/api"}, func(r model.RuntimeRow) bool { return r.Project == "services/api" }},
		{"runtime", []string{"--runtime", "node"}, func(r model.RuntimeRow) bool { return r.Runtime == "node" }},
		{"environment", []string{"--environment", "ci"}, func(r model.RuntimeRow) bool { return r.Environment == "ci" }},
		{"combined", []string{"--project", ".", "--environment", "runtime"}, func(r model.RuntimeRow) bool {
			return r.Project == "." && r.Environment == "runtime"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var want []string
			for _, row := range f.Runtimes.Summary {
				if tc.keep(row) {
					want = append(want, row.Project+"|"+row.Environment+"|"+row.Context)
				}
			}
			var got []string
			for _, row := range rowsOf(tc.args...) {
				got = append(got, row.Project+"|"+row.Environment+"|"+row.Context)
			}
			if len(want) == 0 || !slices.Equal(got, want) {
				t.Errorf("rows %v, want %v", got, want)
			}
		})
	}
	t.Run("declarations", func(t *testing.T) {
		line := queryRuntimeLines(t, out, "--project", "services/api", "--environment", "local", "--declarations")[1]
		if !strings.Contains(line, `"file":"services/api/.python-version"`) || !strings.Contains(line, `"source":"python_version_file"`) {
			t.Errorf("declarations not expanded: %s", line)
		}
	})
	t.Run("usage", func(t *testing.T) {
		for _, tc := range []struct {
			args []string
			want string
		}{
			{[]string{"--project", "nowhere"}, `"error":"unknown_project"`},
			{[]string{"--runtime", "ruby"}, "--runtime must be node, python, php or java"},
			{[]string{"--scope", "prod"}, "--scope does not apply to runtime"},
			{[]string{"--format", "table"}, "--format must be jsonl for runtime"},
		} {
			r := queryRun(t, append([]string{"runtime", "--bundle", out}, tc.args...)...)
			if r.code != 2 || !strings.Contains(r.stderr, tc.want) {
				t.Errorf("%v: exit %d, stderr %s", tc.args, r.code, r.stderr)
			}
		}
		if got := queryOK(t, "schema", "runtime-evidence"); !strings.Contains(got, "zazzles.audit.runtime-observation/v1") {
			t.Errorf("schema runtime-evidence: %.200s", got)
		}
	})
	t.Run("swapped objects", func(t *testing.T) {
		other := lifecycleOut(t, "eol-node")
		useSnapshot(t, freshness.Embedded())
		otherSchedule := lifecycleOut(t, "multi")
		for _, tc := range []struct{ key, from string }{{"runtime_lifecycle", other}, {"runtime_schedules", otherSchedule}} {
			bundle := filepath.Join(t.TempDir(), "bundle")
			copyTree(t, out, bundle)
			queryOK(t, "validate", "--bundle", bundle)
			swapRunObject(t, bundle, tc.from, tc.key)
			for _, sub := range []string{"validate", "runtime"} {
				if r := queryRun(t, sub, "--bundle", bundle); r.code != 3 || !strings.Contains(r.stdout+r.stderr, "runtime") {
					t.Errorf("%s swapped, query %s: exit %d\n%s%s", tc.key, sub, r.code, r.stdout, r.stderr)
				}
			}
		}
	})
	t.Run("tampered object naming another algorithm", func(t *testing.T) {
		bundle := filepath.Join(t.TempDir(), "bundle")
		copyTree(t, out, bundle)
		editLifecycle(t, bundle, func(raw map[string]any) {
			raw["declarations"] = raw["declarations"].([]any)[1:]
			raw["assessed_at"], raw["algorithm"] = "2020-01-01T00:00:00Z", "audit-lifecycle-0"
		})
		for _, sub := range []string{"validate", "runtime"} {
			if r := queryRun(t, sub, "--bundle", bundle); r.code != 3 || !strings.Contains(r.stdout+r.stderr, "algorithm") {
				t.Errorf("query %s: exit %d\n%s%s", sub, r.code, r.stdout, r.stderr)
			}
		}
	})
	t.Run("genuine older algorithm", func(t *testing.T) {
		bundle := filepath.Join(t.TempDir(), "bundle")
		copyTree(t, out, bundle)
		editLifecycle(t, bundle, func(raw map[string]any) { raw["algorithm"] = "audit-lifecycle-0" })
		q, err := openQuery(bundle)
		if err != nil {
			t.Fatal(err)
		}
		defer q.close()
		saved, err := q.loadFindings()
		if err != nil {
			t.Fatal(err)
		}
		// findings.runtimes of the same older algorithm is the saved derivation and stays as saved.
		older := *saved.Runtimes
		older.Algorithm = "audit-lifecycle-0"
		saved.Runtimes = &older
		if err := q.lifecycleMismatch(saved); err != nil {
			t.Errorf("an older-algorithm bundle is refused: %v", err)
		}
	})
}

// TestReevaluateMigrationIntoNewFolder: the evaluator migration docs/audit documents,
// `audit ingest --raw <bundle>/raw --reevaluate --out <new folder>`, run on a copy of the frozen
// evaluator-10 bundle offline, writes an evaluator-14 bundle into the new folder and leaves every
// byte of the source unchanged.
func TestReevaluateMigrationIntoNewFolder(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "legacy10")
	copyTree(t, "../testdata/recommendations/legacy10", source)
	before := treeDigests(t, source)
	env := replayEnv(t, fixedTime.AddDate(1, 0, 0))
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	migrated := filepath.Join(dir, "migrated")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(source, "raw"), "--reevaluate", "--out", migrated)
	if after := treeDigests(t, source); !maps.Equal(before, after) {
		t.Fatal("the migration changed the source bundle")
	}
	var m manifest
	if err := json.Unmarshal(get(t, filepath.Join(migrated, "raw", "run.json")), &m); err != nil {
		t.Fatal(err)
	}
	if m.CandidateEvaluationVersion == nil || *m.CandidateEvaluationVersion != recommendationEvaluator || recommendationEvaluator != 14 ||
		m.ReevaluatedFrom == nil {
		t.Fatalf("migrated run.json: evaluator %v, reevaluated from %+v", m.CandidateEvaluationVersion, m.ReevaluatedFrom)
	}
	companion := companionDocument(t, migrated)
	if v, _ := companion["candidate_evaluation_version"].(float64); v != 14 {
		t.Fatalf("migrated companion evaluator %v", companion["candidate_evaluation_version"])
	}
	queryOK(t, "validate", "--bundle", migrated)
}
