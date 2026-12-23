package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// TestLifecycleHostileInputs: control characters, HTML and a local path are cleaned; an
// oversized, a symlinked and an over-long declaration file are limits, not reads; 2,001
// declarations are capped. The target is unchanged, no request is made and the package
// managers run exactly as they do without the runtime files.
func TestLifecycleHostileInputs(t *testing.T) {
	parallel(t)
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
	got := invoke(ownEnv(t, env), "run", "--target", target, "--out", out, "--no-input")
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
	invoke(ownEnv(t, env), "run", "--target", plain, "--out", filepath.Join(dir, "plain-out"), "--no-input")
	if again := len(strings.Split(strings.TrimSpace(string(get(t, log))), "\n")); again != 2*calls {
		t.Errorf("package manager calls %d with runtime files, %d without", calls, again-calls)
	}
	// Invisible runes are cleaned before the declaration is read, and text up to 256 bytes is
	// kept whole, so the saved text still normalizes to the saved form and the bundle replays.
	longEngines := strings.Repeat(">=16.0.0 || ", 18) + ">=14"
	for _, tc := range []struct {
		name, file, text, source, declaration, kind, line string
	}{
		{"byte order mark", ".nvmrc", "\ufeff16.20.2\n", "nvmrc", "16.20.2", "exact", "16"},
		{"zero-width space", ".nvmrc", "16.20.2\u200b\n", "nvmrc", "16.20.2", "exact", "16"},
		{"declaration of 220 bytes", "package.json", `{"name":"zz-eol-node","version":"1.0.0","engines":{"node":"` + longEngines + `"}}`,
			"engines", longEngines, "range", "14"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeTools(t, "npm", "pnpm")
			dir := t.TempDir()
			target := cloneFixture(t, dir, "runtime/eol-node")
			put(t, filepath.Join(target, tc.file), []byte(tc.text))
			out := filepath.Join(dir, "out")
			expect(t, 0, lifecycleEnv(), "run", "--target", target, "--out", out, "--no-input")
			var d *model.RuntimeDeclaration
			declarations := findings(t, out).Runtimes.Declarations
			for i := range declarations {
				if declarations[i].Source == tc.source {
					d = &declarations[i]
				}
			}
			if d == nil || d.Declaration != tc.declaration || d.Kind != tc.kind || !slices.Equal(d.Normalized, []string{tc.line}) || len(d.Limits) != 0 {
				t.Errorf("declaration %+v", d)
			}
			if r := queryRun(t, "summary", "--project", ".", "--bundle", out); r.code != 0 {
				t.Errorf("query: exit %d, %s", r.code, r.stderr)
			}
			if got := invoke(ownEnv(t, replayEnv(t, lifecycleTime)), "ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(dir, "replay")); got.code != 0 {
				t.Errorf("ingest --raw: exit %d, %s", got.code, got.stderr)
			}
		})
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

// TestRuntimeEvidenceRecords: measured releases from
// --runtime-evidence and the --php-runtime-evidence alias give observed rows of their own;
// invalid, mismatched, duplicate and oversized records are refused; a raw replay reproduces the
// rows without the record files.
func TestRuntimeEvidenceRecords(t *testing.T) {
	parallel(t)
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
		// The record that --runtime-evidence documents gives the same release through either flag.
		documented := observationRecord(t, dir, "documented.json", ".", "php", "8.3.14")
		for _, flag := range []string{"--php-runtime-evidence", "--runtime-evidence"} {
			out := filepath.Join(dir, "documented"+flag)
			expect(t, 0, lifecycleEnv(), "run", "--target", target, "--out", out, "--no-input", flag, documented)
			row := runtimeRow(t, findings(t, out), ".", "observed:production", "")
			if !slices.Equal(rowLines(row), []string{"8.3"}) {
				t.Errorf("%s: %+v", flag, row)
			}
		}
		node := observationRecord(t, dir, "node.json", ".", "node", "22.11.0")
		if got := invoke(ownEnv(t, lifecycleEnv()), "run", "--target", target, "--out", filepath.Join(dir, "node"), "--no-input",
			"--php-runtime-evidence", node); got.code != 2 {
			t.Errorf("a Node record as PHP evidence: exit %d", got.code)
		}
		duplicate := observationRecord(t, dir, "dup.json", ".", "php", "8.3.15")
		if got := invoke(ownEnv(t, lifecycleEnv()), "run", "--target", target, "--out", filepath.Join(dir, "dup"), "--no-input",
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
			"oversized line":     observationRecord(t, dir, "large-line.json", "services/api", "python", "3.11234.0"),
			"unknown project":    observationRecord(t, dir, "unknown.json", "apps/api", "node", "22.11.0"),
			"33 KiB file":        big,
		} {
			if got := invoke(ownEnv(t, lifecycleEnv()), "run", "--target", target, "--out", filepath.Join(t.TempDir(), "out"), "--no-input",
				"--runtime-evidence", record); got.code != 2 || !strings.Contains(got.stderr, "runtime evidence") {
				t.Errorf("%s: exit %d, %s", name, got.code, got.stderr)
			}
		}
		// A project --ecosystems excludes is refused like an unknown one, not silently dropped.
		if got := invoke(ownEnv(t, lifecycleEnv()), "run", "--target", target, "--out", filepath.Join(t.TempDir(), "out"), "--no-input",
			"--ecosystems", "npm,pnpm", "--runtime-evidence", observationRecord(t, dir, "excluded.json", "services/api", "python", "3.11.9")); got.code != 2 ||
			!strings.Contains(got.stderr, "runtime evidence") {
			t.Errorf("excluded project: exit %d, %s", got.code, got.stderr)
		}
	})
}
