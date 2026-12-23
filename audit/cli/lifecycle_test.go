package cli

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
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

// TestLifecycleEOLZeroFindings: Node, Python and PHP projects on end-of-life lines with no
// advisory expose their lifecycle rows on a plain run that exits 0.
func TestLifecycleEOLZeroFindings(t *testing.T) {
	parallel(t)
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

// TestLifecycleProvenance: a CI matrix, a CI job with two runtimes, a multi-stage image,
// an aliased final stage and a nested project outside the workspace keep separate provenance.
func TestLifecycleProvenance(t *testing.T) {
	parallel(t)
	_, out := lifecycleRun(t, "multi", 0)
	f := findings(t, out)
	workflow := ".github/workflows/ci.yml"
	expectRow(t, runtimeRow(t, f, ".", "project", ""), "floor", "eol", "18")
	test := runtimeRow(t, f, ".", "ci", workflow+"#test")
	expectRow(t, test, "exact", "eol", "20", "22", "24")
	if test.Conflict || test.Suggested != "26" {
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

// TestLifecycleBindings: missing, indirect, floating, disabled, conflicting and unresolved
// bindings stay conditional or unknown. None yields a guessed line.
func TestLifecycleBindings(t *testing.T) {
	parallel(t)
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

// TestLifecycleScopesAndCounts: --scope all and --scope prod give identical runtimes; a
// target with npm, Python and PHP projects gives each its rows; lifecycle evidence changes no
// library, count, total or exit code of a golden fixture.
func TestLifecycleScopesAndCounts(t *testing.T) {
	parallel(t)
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
	// Every golden findings file without runtimes has the bytes it had before lifecycle capture,
	// pinned by digest; the golden tests prove each producer still writes the golden. The monorepo
	// digest changed once more, when Audit began to list requirement lines without an exact pin.
	t.Run("counts", func(t *testing.T) {
		before := map[string]string{
			"golden/mixed.findings.json":                "efd0e8a7fb8584403eadd2016e1081dd79ac43be7420e204a512692c32ddb68f",
			"golden/monorepo.findings.json":             "e33d9a9604c2fcd48498b3caadb470448313092fd12b64de1606992ee6766813",
			"golden/threatbyte.findings.json":           "5e48cb5876b822fd52b35f8ac482e47151b491f10722fcdd4f0013beee2a0177",
			"golden/vuln-nextjs.findings.json":          "918fe81d2d9a6ab775d6a03a86785b306a44fbfcdacf11b829853e86ed74b0ac",
			"golden/vuln-symfony.findings.json":         "88d503fdb2d2eff6ae269e47db710cae19c4d7c59149cd61aacd9ce5d19348fe",
			"enrich/vuln-nextjs.enriched.findings.json": "ad0893ab57d6be2e5a9ee65d487c982b9cdc932a57a966b49b50d0d63bc5db25",
		}
		goldens, err := filepath.Glob("../testdata/golden/*.findings.json")
		if err != nil {
			t.Fatal(err)
		}
		goldens = append(goldens, "../testdata/enrich/vuln-nextjs.enriched.findings.json")
		if len(goldens) != len(before) {
			t.Fatalf("golden findings %v, pinned %d", goldens, len(before))
		}
		for _, name := range goldens {
			key := filepath.ToSlash(strings.TrimPrefix(name, "../testdata/"))
			golden, err := report.ReadFindings(get(t, name))
			if err != nil {
				t.Fatal(err)
			}
			if golden.Runtimes == nil {
				t.Errorf("%s: no runtimes", key)
			}
			without := golden
			without.Runtimes = nil
			// The support dates came later and change nothing else.
			for i := range without.Projects {
				without.Projects[i].Support = nil
			}
			encoded, err := report.EncodeFindings(without)
			if err != nil {
				t.Fatal(err)
			}
			if digest(encoded) != before[key] {
				t.Errorf("%s: findings without runtimes differ from the bytes before lifecycle capture: %s", key, digest(encoded))
			}
			if golden.Totals != nil && !reflect.DeepEqual(*golden.Totals, model.ComputeTotals(without)) {
				t.Errorf("%s: totals depend on runtimes", key)
			}
		}
	})
}
