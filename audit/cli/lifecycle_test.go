package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// lifecycleTime is the assessment instant of the lifecycle keys in testdata/runtime/README.md.
var lifecycleTime = time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)

func lifecycleEnv() Env {
	env := testEnv()
	env.Now = func() time.Time { return lifecycleTime }
	return env
}

// runtimeRow returns the one summary row of a project, environment and context.
func runtimeRow(t *testing.T, f model.Findings, project, environment, context string) model.RuntimeRow {
	t.Helper()
	if f.Runtimes == nil {
		t.Fatal("findings carry no runtimes")
	}
	var found []model.RuntimeRow
	for _, row := range f.Runtimes.Summary {
		if row.Project == project && row.Environment == environment && row.Context == context {
			found = append(found, row)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d rows for %s %s %q in %+v", len(found), project, environment, context, f.Runtimes.Summary)
	}
	return found[0]
}

func hasRow(f model.Findings, project, environment string) bool {
	return f.Runtimes != nil && slices.ContainsFunc(f.Runtimes.Summary, func(row model.RuntimeRow) bool {
		return row.Project == project && row.Environment == environment
	})
}

func rowLines(row model.RuntimeRow) []string {
	var lines []string
	for _, line := range row.Lines {
		lines = append(lines, line.Line)
	}
	return lines
}

func expectRow(t *testing.T, row model.RuntimeRow, governing, status string, lines ...string) {
	t.Helper()
	if row.Governing != governing || row.Status != status || !slices.Equal(rowLines(row), lines) {
		t.Errorf("%s %s %s: governing %s status %s lines %v, want %s %s %v", row.Project, row.Environment, row.Context,
			row.Governing, row.Status, rowLines(row), governing, status, lines)
	}
}

func rowDeclarations(f model.Findings, row model.RuntimeRow) []model.RuntimeDeclaration {
	var out []model.RuntimeDeclaration
	for _, d := range f.Runtimes.Declarations {
		if slices.Contains(row.Declarations, d.ID) {
			out = append(out, d)
		}
	}
	return out
}

// lifecycleRun audits a runtime fixture at lifecycleTime with fake package managers.
func lifecycleRun(t *testing.T, fixture string, code int, extra ...string) (string, string) {
	t.Helper()
	fakeTools(t, "npm", "pnpm")
	pythonTool(t, "pip-audit", "2.10.1", "", get(t, "../testdata/pip-audit/outputs/clean.json"), 0)
	dir := t.TempDir()
	target := cloneFixture(t, dir, filepath.Join("runtime", fixture))
	out := filepath.Join(dir, "out")
	expect(t, code, lifecycleEnv(), append([]string{"run", "--target", target, "--out", out, "--no-input"}, extra...)...)
	return target, out
}

// TestLifecycleEOLZeroFindings (A1): Node, Python and PHP projects on end-of-life lines with no
// advisory expose their lifecycle rows on a plain run that exits 0.
func TestLifecycleEOLZeroFindings(t *testing.T) {
	check := func(t *testing.T, f model.Findings) {
		t.Helper()
		if f.Totals != nil && f.Totals.Records != 0 || len(f.Projects) != 1 || len(f.Projects[0].Libraries) != 0 {
			t.Fatalf("expected zero findings: %+v", f.Projects)
		}
	}
	t.Run("node", func(t *testing.T) {
		_, out := lifecycleRun(t, "eol-node", 0)
		f := findings(t, out)
		check(t, f)
		expectRow(t, runtimeRow(t, f, ".", "project", ""), "floor", "eol", "16")
		expectRow(t, runtimeRow(t, f, ".", "local", ""), "exact", "eol", "16")
	})
	t.Run("python", func(t *testing.T) {
		_, out := lifecycleRun(t, "eol-python", 0)
		f := findings(t, out)
		check(t, f)
		expectRow(t, runtimeRow(t, f, ".", "project", ""), "floor", "eol", "3.7")
		expectRow(t, runtimeRow(t, f, ".", "local", ""), "exact", "eol", "3.9")
	})
	t.Run("php", func(t *testing.T) {
		fakeTools(t)
		dir := t.TempDir()
		target := cloneFixture(t, dir, "runtime/eol-php")
		out := filepath.Join(dir, "out")
		clean := composerFakePass{stdout: composerClean}
		installFakeComposer(t, target, "", target, clean, clean)
		expect(t, 0, lifecycleEnv(), "run", "--target", target, "--out", out, "--no-input")
		f := findings(t, out)
		check(t, f)
		project := runtimeRow(t, f, ".", "project", "")
		expectRow(t, project, "floor", "eol", "7.3")
		if !slices.Contains(project.Reasons, "older_than_oldest_listed_eol") {
			t.Errorf("project row reasons %v", project.Reasons)
		}
		expectRow(t, runtimeRow(t, f, ".", "platform", ""), "exact", "eol", "8.1")
		if hasRow(f, ".", "local") {
			t.Error("a local row without .php-version")
		}
	})
}

// TestLifecycleProvenance (A2): a CI matrix, a CI job with two runtimes, a multi-stage image,
// an aliased final stage and a nested project outside the workspace keep separate provenance.
func TestLifecycleProvenance(t *testing.T) {
	_, out := lifecycleRun(t, "multi", 0)
	f := findings(t, out)
	workflow := ".github/workflows/ci.yml"
	expectRow(t, runtimeRow(t, f, ".", "project", ""), "floor", "eol", "18")
	test := runtimeRow(t, f, ".", "ci", workflow+"#test")
	expectRow(t, test, "exact", "eol", "20", "22", "24")
	if test.Conflict || test.Suggested != "24" {
		t.Errorf("job test: conflict %v suggested %q", test.Conflict, test.Suggested)
	}
	e2e := runtimeRow(t, f, ".", "ci", workflow+"#e2e")
	expectRow(t, e2e, "exact", "eol", "20", "22")
	if !e2e.Conflict {
		t.Error("job e2e: no conflict between container node:20 and setup-node 22")
	}
	expectRow(t, runtimeRow(t, f, ".", "build", "Dockerfile"), "exact", "supported", "24")
	expectRow(t, runtimeRow(t, f, ".", "runtime", "Dockerfile"), "exact", "ending", "22")
	api := runtimeRow(t, f, "services/api", "runtime", "services/api/Dockerfile")
	expectRow(t, api, "exact", "supported", "3.12")
	if d := rowDeclarations(f, api); len(d) != 1 || d[0].StageRole != "final" || d[0].Declaration != "base" {
		t.Errorf("aliased final stage: %+v", d)
	}
	expectRow(t, runtimeRow(t, f, "services/api", "local", ""), "exact", "supported", "3.12")
	web := runtimeRow(t, f, "apps/web", "project", "")
	expectRow(t, web, "floor", "eol", "18")
	if d := rowDeclarations(f, web); len(d) != 1 || d[0].Binding != "inherited" || d[0].File != "package.json" {
		t.Errorf("apps/web engines: %+v", d)
	}
	for _, context := range []string{workflow + "#test", workflow + "#e2e"} {
		for _, d := range rowDeclarations(f, runtimeRow(t, f, "apps/web", "ci", context)) {
			if d.Binding != "indirect" {
				t.Errorf("apps/web sees root CI as %s", d.Binding)
			}
		}
	}
	for _, d := range rowDeclarations(f, runtimeRow(t, f, "apps/web", "runtime", "Dockerfile")) {
		if d.Binding != "indirect" {
			t.Errorf("apps/web sees the root image as %s", d.Binding)
		}
	}
}

// TestLifecycleBindings (A3): missing, indirect, floating, disabled, conflicting and unresolved
// bindings stay conditional or unknown. None yields a guessed line.
func TestLifecycleBindings(t *testing.T) {
	fakeTools(t)
	pythonTool(t, "pip-audit", "2.10.1", "", get(t, "../testdata/pip-audit/outputs/clean.json"), 0)
	dir := t.TempDir()
	target := cloneFixture(t, dir, "runtime/bindings")
	out := filepath.Join(dir, "out")
	expect(t, 3, lifecycleEnv(), "run", "--target", target, "--out", out, "--no-input", "--ecosystems", "npm,python,php")
	f := findings(t, out)
	workflow := ".github/workflows/ci.yml"
	for _, tc := range []struct {
		name, project, environment, context string
		status, kind, reason, limit         string
		conflict                            bool
		lines                               []string
	}{
		{name: "no declaration", project: "node-none", environment: "project", status: "unknown", reason: "no_declaration", limit: "deployment_unobserved"},
		{name: "python-version-file", project: "py-images", environment: "ci", context: workflow + "#file", status: "unknown", kind: "file_reference", limit: "file_reference:.python-version"},
		{name: "lts/*", project: "node-lts", environment: "local", status: "unknown", kind: "floating"},
		{name: "python:3", project: "py-images", environment: "runtime", context: "py-images/Dockerfile", status: "unknown", kind: "floating", limit: "floating_tag"},
		{name: "php:8", project: "php-floating", environment: "runtime", context: "php-floating/Dockerfile", status: "unknown", kind: "floating", limit: "floating_tag"},
		{name: "latest", project: "node-latest", environment: "runtime", context: "node-latest/Dockerfile", status: "unknown", kind: "floating", limit: "floating_tag"},
		{name: "platform disabled", project: "php-disabled", environment: "platform", status: "unknown", kind: "disabled"},
		{name: "platform-check false", project: "php-check", environment: "project", status: "ending", kind: "range", limit: "platform_check_disabled", lines: []string{"8.2"}},
		{name: "nvmrc vs node-version", project: "node-pins", environment: "local", status: "eol", conflict: true, lines: []string{"18", "20"}},
		{name: "platform vs lock override", project: "php-override", environment: "platform", status: "eol", conflict: true, lines: []string{"8.1", "8.2"}},
		{name: "include-only matrix", project: "py-images", environment: "ci", context: workflow + "#include", status: "unknown", kind: "unresolved", limit: "matrix_include_unsupported"},
		{name: "ARG without default", project: "php-arg", environment: "runtime", context: "php-arg/Dockerfile", status: "unknown", kind: "unresolved", limit: "variable_unresolved"},
		{name: "incomplete Dockerfile", project: "node-incomplete", environment: "build", context: "node-incomplete/Dockerfile", status: "eol", kind: "line", limit: "dockerfile_incomplete", lines: []string{"20"}},
		{name: "pypy3.10", project: "py-images", environment: "local", status: "unknown", kind: "unsupported_implementation", limit: "unsupported_implementation"},
		{name: "distribution suffix", project: "py-images", environment: "runtime", context: "py-images/Dockerfile.bookworm", status: "eol", kind: "line", lines: []string{"3.9"}},
		{name: "node:0.6", project: "node-old", environment: "runtime", context: "node-old/Dockerfile", status: "eol", kind: "line", reason: "older_than_oldest_listed_eol", lines: []string{"0.6"}},
		{name: "detector interpreter", project: "py-images", environment: "audit_tool", status: "unknown", reason: "detector_interpreter"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := runtimeRow(t, f, tc.project, tc.environment, tc.context)
			if row.Status != tc.status || row.Conflict != tc.conflict || !slices.Equal(rowLines(row), tc.lines) ||
				tc.reason != "" && !slices.Contains(row.Reasons, tc.reason) || tc.limit != "" && !slices.Contains(row.Limits, tc.limit) {
				t.Errorf("row %+v", row)
			}
			if tc.kind != "" && !slices.ContainsFunc(rowDeclarations(f, row), func(d model.RuntimeDeclaration) bool { return d.Kind == tc.kind }) {
				t.Errorf("no %s declaration in %+v", tc.kind, rowDeclarations(f, row))
			}
		})
	}
	t.Run("server and stage roles", func(t *testing.T) {
		if d := rowDeclarations(f, runtimeRow(t, f, "php-arg", "runtime", "php-arg/Dockerfile")); len(d) != 1 || d[0].ServerRole != "server" {
			t.Errorf("php-arg: %+v", d)
		}
		if d := rowDeclarations(f, runtimeRow(t, f, "node-incomplete", "build", "node-incomplete/Dockerfile")); len(d) != 1 || d[0].StageRole != "undetermined" {
			t.Errorf("node-incomplete: %+v", d)
		}
	})
	t.Run("distribution image", func(t *testing.T) {
		for _, d := range f.Runtimes.Declarations {
			if strings.Contains(d.Declaration, "ubuntu") || d.File == "py-images/Dockerfile.ubuntu" {
				t.Errorf("ubuntu:24.04 yielded %+v", d)
			}
		}
	})
	t.Run("excluded", func(t *testing.T) {
		if !slices.Contains(f.Runtimes.Limits, "runtime_project_excluded:pnpm-excluded") || hasRow(f, "pnpm-excluded", "project") {
			t.Errorf("limits %v", f.Runtimes.Limits)
		}
	})
	t.Run("no guessed line", func(t *testing.T) {
		for _, row := range f.Runtimes.Summary {
			if row.Governing == "none" && len(row.Lines) != 0 || row.Status == "supported" && row.Governing == "none" {
				t.Errorf("guessed row %+v", row)
			}
		}
	})
}

// TestLifecycleScopesAndCounts (A9): --scope all and --scope prod give identical runtimes; a
// target with npm, Python and PHP projects gives each its rows; lifecycle evidence changes no
// library, count, total or exit code of a golden fixture.
func TestLifecycleScopesAndCounts(t *testing.T) {
	t.Run("scopes", func(t *testing.T) {
		_, all := lifecycleRun(t, "multi", 0, "--scope", "all")
		_, prod := lifecycleRun(t, "multi", 0, "--scope", "prod")
		a, p := findings(t, all).Runtimes, findings(t, prod).Runtimes
		if a == nil || !reflect.DeepEqual(a, p) {
			t.Fatalf("scope all and prod differ:\n%+v\n%+v", a, p)
		}
	})
	t.Run("mixed", func(t *testing.T) {
		fakeTools(t, "npm", "pnpm")
		pythonTool(t, "pip-audit", "2.10.1", "", get(t, "../testdata/pip-audit/outputs/clean.json"), 0)
		dir := t.TempDir()
		target := filepath.Join(dir, "mixed")
		for _, fixture := range []string{"eol-node", "eol-python", "eol-php"} {
			copyTree(t, filepath.Join("..", "testdata", "runtime", fixture), filepath.Join(target, fixture))
		}
		clean := composerFakePass{stdout: composerClean}
		installFakeComposer(t, target, "", filepath.Join(target, "eol-php"), clean, clean)
		out := filepath.Join(dir, "out")
		expect(t, 0, lifecycleEnv(), "run", "--target", target, "--out", out, "--no-input")
		f := findings(t, out)
		for project, runtime := range map[string]string{"eol-node": "node", "eol-python": "python", "eol-php": "php"} {
			if row := runtimeRow(t, f, project, "project", ""); row.Runtime != runtime || row.Status != "eol" {
				t.Errorf("%s: %+v", project, row)
			}
		}
	})
	t.Run("counts", func(t *testing.T) {
		for _, fixture := range []string{"pnpm/vuln-nextjs", "layouts/monorepo", "npm/mixed"} {
			f := findings(t, goldenBundle(t, fixture))
			if f.Runtimes == nil {
				t.Fatalf("%s: no runtimes", fixture)
			}
			golden, err := report.ReadFindings(get(t, filepath.Join("../testdata/golden", filepath.Base(fixture)+".findings.json")))
			if err != nil {
				t.Fatal(err)
			}
			without := f
			without.Runtimes, golden.Runtimes = nil, nil
			got, _ := report.EncodeFindings(without)
			want, _ := report.EncodeFindings(golden)
			if !bytes.Equal(got, want) {
				t.Errorf("%s: findings without runtimes differ from the golden", fixture)
			}
			if f.Totals == nil || !reflect.DeepEqual(*f.Totals, model.ComputeTotals(without)) {
				t.Errorf("%s: totals depend on runtimes", fixture)
			}
		}
	})
}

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

// TestLifecycleReplay (A8): a bundle captured at T1 replays at T2 under another embedded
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
		got := invoke(env, append([]string{"ingest", "--raw", filepath.Join(bundle, "raw"), "--out", dest}, extra...)...)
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
				if r := queryRun("summary", "--project", ".", "--bundle", bundle); r.code != 3 || !strings.Contains(r.stderr, "runtime lifecycle") {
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

// TestFreshAssessmentOneClockRead (decision 5): a fresh run reads the clock once for its
// assessment, so generated_at, the candidate fetch time and the lifecycle's assessed_at agree on
// a clock that moves at every read.
func TestFreshAssessmentOneClockRead(t *testing.T) {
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

// TestLifecycleLegacyBundles (A9): every saved bundle under audit/testdata validates, replays and
// queries as at the slice base: a bundle without a lifecycle object replays with no runtimes,
// and one with an object reproduces it.
func TestLifecycleLegacyBundles(t *testing.T) {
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
			got := invoke(env, append([]string{"ingest", "--raw", filepath.Join(bundle, "raw"), "--out", dest}, args...)...)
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
			if saved := findings(t, bundle).Runtimes; !reflect.DeepEqual(replayed.Runtimes, saved) {
				t.Fatal("replay changed the saved runtimes")
			}
		})
	}
}

// TestLifecycleHostileInputs (A10): control characters, HTML and a local path are cleaned; an
// oversized, a symlinked and an over-long declaration file are limits, not reads; 2,001
// declarations are capped. The target is unchanged, no request is made and the package
// managers run exactly as they do without the runtime files.
func TestLifecycleHostileInputs(t *testing.T) {
	log := fakeTools(t, "npm", "pnpm")
	pythonTool(t, "pip-audit", "2.10.1", "", get(t, "../testdata/pip-audit/outputs/clean.json"), 0)
	dir := t.TempDir()
	target := cloneFixture(t, dir, "runtime/hostile")
	put(t, filepath.Join(target, "py", "requirements.txt"), []byte("zz-dep==1.0.0\n"))
	put(t, filepath.Join(target, "py", ".python-version"), bytes.Repeat([]byte("3.12.7\n"), 2<<20/7+1))
	put(t, filepath.Join(target, "php", "composer.json"), []byte(`{"name":"zz/hostile","require":{"php":"^8.2"}}`+"\n"))
	put(t, filepath.Join(target, "php", "composer.lock"), []byte(`{"packages":[],"packages-dev":[]}`+"\n"))
	put(t, filepath.Join(dir, "outside-version"), []byte("8.3.1\n"))
	if err := os.Symlink(filepath.Join(dir, "outside-version"), filepath.Join(target, "php", ".php-version")); err != nil {
		t.Fatal(err)
	}
	var stages strings.Builder
	for i := range 2001 {
		fmt.Fprintf(&stages, "FROM node:20 AS s%d\n", i)
	}
	put(t, filepath.Join(target, "Dockerfile"), []byte(stages.String()))
	before := treeDigest(t, target)
	env := lifecycleEnv()
	env.packageTransport, env.advisoryTransport = refusingTransport(t), refusingTransport(t)
	out := filepath.Join(dir, "out")
	got := invoke(env, "run", "--target", target, "--out", out, "--no-input")
	if got.code != 3 {
		t.Fatalf("exit %d: %s", got.code, got.stderr)
	}
	if treeDigest(t, target) != before {
		t.Fatal("the run changed the target")
	}
	calls := len(strings.Split(strings.TrimSpace(string(get(t, log))), "\n"))
	f := findings(t, out)
	r := f.Runtimes
	for _, limit := range []string{"runtime_declaration_cap", "runtime_declaration_unreadable:py/.python-version", "runtime_declaration_unreadable:php/.php-version"} {
		if !slices.Contains(r.Limits, limit) {
			t.Errorf("limits %v lack %s", r.Limits, limit)
		}
	}
	if len(r.Declarations) != 2000 {
		t.Errorf("%d declarations, want the cap", len(r.Declarations))
	}
	for name, file := range map[string]string{"findings.json": filepath.Join(out, "findings.json"), "run.json": filepath.Join(out, "raw", "run.json")} {
		data := string(get(t, file))
		for _, leak := range []string{"zz-sentinel", "<script", "\\u001b", "\\u0007", dir} {
			if strings.Contains(data, leak) {
				t.Errorf("%s holds %q", name, leak)
			}
		}
	}
	var engines, nvmrc, oversized *model.RuntimeDeclaration
	for i, d := range r.Declarations {
		switch d.Source {
		case "engines":
			engines = &r.Declarations[i]
		case "nvmrc":
			nvmrc = &r.Declarations[i]
		case "node_version_file":
			oversized = &r.Declarations[i]
		}
	}
	if engines == nil || !strings.Contains(engines.Declaration, "[local path]") {
		t.Errorf("engines: %+v", engines)
	}
	if nvmrc == nil || strings.ContainsFunc(nvmrc.Declaration, func(r rune) bool { return r < 0x20 }) {
		t.Errorf(".nvmrc: %+v", nvmrc)
	}
	if oversized == nil || oversized.Kind != "unresolved" || !slices.Contains(oversized.Limits, "declaration_oversized") || len(oversized.Declaration) > 256 {
		t.Errorf(".node-version: %+v", oversized)
	}
	// The package managers run exactly as often without any runtime declaration file.
	plain := filepath.Join(dir, "plain")
	if err := os.MkdirAll(plain, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"package.json", "package-lock.json", "all.json", "prod.json"} {
		if data, err := os.ReadFile(filepath.Join(target, name)); err == nil {
			put(t, filepath.Join(plain, name), data)
		}
	}
	put(t, filepath.Join(plain, "py", "requirements.txt"), []byte("zz-dep==1.0.0\n"))
	put(t, filepath.Join(plain, "php", "composer.json"), get(t, filepath.Join(target, "php", "composer.json")))
	put(t, filepath.Join(plain, "php", "composer.lock"), get(t, filepath.Join(target, "php", "composer.lock")))
	invoke(env, "run", "--target", plain, "--out", filepath.Join(dir, "plain-out"), "--no-input")
	if again := len(strings.Split(strings.TrimSpace(string(get(t, log))), "\n")); again != 2*calls {
		t.Errorf("package manager calls %d with runtime files, %d without", calls, again-calls)
	}
}

// observationRecord writes a --runtime-evidence record and returns its path.
func observationRecord(t *testing.T, dir, name, project, runtime, version string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	put(t, path, []byte(fmt.Sprintf(`{"schema":"zazzles.audit.runtime-observation/v1","project":%q,"environment":"production","runtime":%q,"version":%q}`+"\n",
		project, runtime, version)))
	return path
}

// TestRuntimeEvidenceRecords (owner spec §1, plan decision 19): measured releases from
// --runtime-evidence and the --php-runtime-evidence alias give observed rows of their own;
// invalid, mismatched, duplicate and oversized records are refused; a raw replay reproduces the
// rows without the record files.
func TestRuntimeEvidenceRecords(t *testing.T) {
	records := t.TempDir()
	web := observationRecord(t, records, "web.json", "apps/web", "node", "22.11.0")
	api := observationRecord(t, records, "api.json", "services/api", "python", "3.11.9")
	target, out := lifecycleRun(t, "multi", 0, "--runtime-evidence", web, "--runtime-evidence", api)
	f := findings(t, out)
	for _, tc := range []struct{ project, path, line, status string }{
		{"apps/web", web, "22", "ending"},
		{"services/api", api, "3.11", "ending"},
	} {
		row := runtimeRow(t, f, tc.project, "observed:production", "")
		d := rowDeclarations(f, row)
		if len(d) != 1 || d[0].Binding != "observed" || d[0].Kind != "exact" || d[0].File != "" || d[0].Field != "--runtime-evidence" ||
			d[0].RecordSHA256 != digest(get(t, tc.path)) || !slices.Equal(rowLines(row), []string{tc.line}) || row.Status != tc.status {
			t.Errorf("%s observed row %+v %+v", tc.project, row, d)
		}
		for _, other := range f.Runtimes.Summary {
			if other.Project == tc.project && other.Environment != row.Environment &&
				slices.ContainsFunc(rowDeclarations(f, other), func(d model.RuntimeDeclaration) bool { return d.Binding == "observed" }) {
				t.Errorf("%s: a measured release governs the %s row", tc.project, other.Environment)
			}
		}
	}
	t.Run("replay without records", func(t *testing.T) {
		if err := os.RemoveAll(records); err != nil {
			t.Fatal(err)
		}
		dest := filepath.Join(t.TempDir(), "replay")
		expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", filepath.Join(out, "raw"), "--out", dest)
		if got := findings(t, dest).Runtimes; !reflect.DeepEqual(got, f.Runtimes) {
			t.Fatal("replay changed the observed rows")
		}
	})
	t.Run("php alias", func(t *testing.T) {
		fakeTools(t)
		dir := t.TempDir()
		target := cloneFixture(t, dir, "runtime/eol-php")
		clean := composerFakePass{stdout: composerClean}
		installFakeComposer(t, target, "", target, clean, clean)
		alias := filepath.Join(dir, "php.json")
		put(t, alias, []byte(`{"project":".","environment":"production","php":"8.3.14"}`+"\n"))
		out := filepath.Join(dir, "out")
		expect(t, 0, lifecycleEnv(), "run", "--target", target, "--out", out, "--no-input", "--php-runtime-evidence", alias)
		f := findings(t, out)
		row := runtimeRow(t, f, ".", "observed:production", "")
		if d := rowDeclarations(f, row); len(d) != 1 || d[0].Field != "--php-runtime-evidence" || d[0].RecordSHA256 != digest(get(t, alias)) ||
			!slices.Equal(rowLines(row), []string{"8.3"}) {
			t.Errorf("alias row %+v %+v", row, d)
		}
		var platform model.Platform
		if err := decodePlatform(get(t, filepath.Join(out, "raw", "platform.json")), &platform); err != nil ||
			!reflect.DeepEqual(platform.PHPRuntimes, []model.PHPRuntimeEvidence{{Project: ".", Environment: "production", PHP: "8.3.14", SHA256: digest(get(t, alias))}}) {
			t.Errorf("raw/platform.json php_runtimes %+v: %v", platform.PHPRuntimes, err)
		}
		duplicate := observationRecord(t, dir, "dup.json", ".", "php", "8.3.15")
		if got := invoke(lifecycleEnv(), "run", "--target", target, "--out", filepath.Join(dir, "dup"), "--no-input",
			"--php-runtime-evidence", alias, "--runtime-evidence", duplicate); got.code != 2 || !strings.Contains(got.stderr, "duplicate runtime evidence") {
			t.Errorf("duplicate across flags: exit %d, %s", got.code, got.stderr)
		}
	})
	t.Run("refused", func(t *testing.T) {
		dir := t.TempDir()
		big := filepath.Join(dir, "big.json")
		put(t, big, append([]byte(`{"schema":"zazzles.audit.runtime-observation/v1","project":"apps/web","environment":"production","runtime":"node","version":"22.11.0"`),
			append(bytes.Repeat([]byte(" "), 33<<10), '}')...))
		for name, record := range map[string]string{
			"mismatched runtime": observationRecord(t, dir, "mismatch.json", "apps/web", "python", "3.11.9"),
			"non-exact version":  observationRecord(t, dir, "line.json", "apps/web", "node", "22"),
			"unknown project":    observationRecord(t, dir, "unknown.json", "apps/api", "node", "22.11.0"),
			"33 KiB file":        big,
		} {
			if got := invoke(lifecycleEnv(), "run", "--target", target, "--out", filepath.Join(t.TempDir(), "out"), "--no-input",
				"--runtime-evidence", record); got.code != 2 || !strings.Contains(got.stderr, "runtime evidence") {
				t.Errorf("%s: exit %d, %s", name, got.code, got.stderr)
			}
		}
	})
}
