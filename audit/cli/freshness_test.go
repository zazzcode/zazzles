package cli

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestFreshnessRunReplay(t *testing.T) {
	parallel(t)
	setenv(t, cachedir.EnvVar, t.TempDir())
	env := testEnv()
	env.advisoryTransport = adviceTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
	})
	var requests, selectedRequests atomic.Int32
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		requests.Add(1)
		if req.URL.Host != "registry.npmjs.org" {
			t.Error("unexpected package registry")
		}
		name := strings.TrimPrefix(req.URL.Path, "/")
		switch name {
		case "mkdirp", "yargs", "semver":
		case "minimist":
			selectedRequests.Add(1)
		default:
			t.Errorf("transitive package was sent to the registry: %q", name)
		}
		body := fmt.Sprintf(`{"name":%q,"versions":{"0.0.8":{},"1.0.0":{},"2.0.0":{}},"time":{"0.0.8":"2019-01-01T00:00:00Z","1.0.0":"2020-01-01T00:00:00Z","2.0.0":"2022-01-01T00:00:00Z"}}`, name)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	args := []string{"run", "--target", target, "--out", out, "--package-freshness", "--sources", "osv"}
	expect(t, 0, env, args...)
	old := findings(t, out)
	maint := old.Projects[0].Maintenance
	count := requests.Load()
	if maint == nil || len(maint.Packages) != 3 || len(maint.Runtime) == 0 || count != 3 || selectedRequests.Load() != 0 ||
		!bytes.Contains(get(t, filepath.Join(out, "report.html")), []byte("Runtime and dependency maintenance")) {
		t.Fatal("package freshness output was not published")
	}
	if _, err := os.Stat(filepath.Join(out, "package-metadata.json")); !os.IsNotExist(err) {
		t.Fatal("package metadata cache was written into the bundle")
	}
	expect(t, 0, env, append(args, "--replace")...)
	if requests.Load() != count {
		t.Fatal("replacement did not reuse the shared package metadata cache")
	}
	env.Now = func() time.Time { return fixedTime.Add(time.Minute) }
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	got := findings(t, replay)
	got.GeneratedAt = old.GeneratedAt
	if requests.Load() != count || !reflect.DeepEqual(old, got) {
		t.Fatal("raw replay made requests or changed maintenance results")
	}
	offline := filepath.Join(dir, "offline")
	expect(t, 0, env, "ingest", "--target", target, "--out", offline, "--offline", "--package-freshness",
		"--npm-all", filepath.Join(target, "all.json"), "--npm-prod", filepath.Join(target, "prod.json"))
	if requests.Load() != count || findings(t, offline).Projects[0].Maintenance == nil {
		t.Fatal("offline ingest lost local maintenance results or sent a request")
	}
	offlineReplay := filepath.Join(dir, "offline-replay")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(offline, "raw"), "--out", offlineReplay)
	if findings(t, offlineReplay).Projects[0].Maintenance == nil {
		t.Fatal("offline replay lost maintenance evidence")
	}
	expect(t, 0, env, append(args, "--replace", "--package-freshness-include", "minimist",
		"--package-freshness-include", "absent")...)
	packages := findings(t, out).Projects[0].Maintenance.Packages
	found := false
	for _, pkg := range packages {
		if pkg.Name == "minimist" && !pkg.Direct && pkg.Published == "2019-01-01T00:00:00Z" && pkg.LastPublished == "2022-01-01T00:00:00Z" {
			found = true
		}
		if !pkg.Direct && pkg.Name != "minimist" {
			t.Errorf("unexpected transitive package: %s", pkg.Name)
		}
	}
	if !found || requests.Load() != count+1 || selectedRequests.Load() != 1 {
		t.Fatal("expected exactly one additional lookup for the selected transitive package")
	}
	html := get(t, filepath.Join(out, "report.html"))
	if !bytes.Contains(html, []byte("2019-01-01")) || !bytes.Contains(html, []byte("2022-01-01")) {
		t.Fatal("expected both publication dates in the HTML report")
	}
	expect(t, 2, env, "run", "--target", target, "--out", out, "--package-freshness-include", "minimist")
}

// TestMaintenanceRuntimeRowsPythonPHP: with --package-freshness a Python or PHP
// project gets the Node maintenance table, its runtime rows taken from the project's own
// lifecycle declarations in manifest, version file, Dockerfile and workflow order, and no
// request is sent.
func TestMaintenanceRuntimeRowsPythonPHP(t *testing.T) {
	parallel(t)
	type row = model.RuntimeHealth
	python := embeddedSnapshot().SourceURL("python")
	php := embeddedSnapshot().SourceURL("php")
	check := func(t *testing.T, out string, want []row) {
		t.Helper()
		f := findings(t, out)
		m := f.Projects[0].Maintenance
		if m == nil {
			t.Fatal("no maintenance object")
		}
		if m.AsOf != "2026-12-12" || m.Packages == nil || len(m.Packages) != 0 || m.Notice != "Package freshness covers npm, pnpm and Yarn." {
			t.Errorf("maintenance header: %+v", m)
		}
		if !reflect.DeepEqual(m.Runtime, want) {
			t.Errorf("runtime rows:\n got %+v\nwant %+v", m.Runtime, want)
		}
		if !runManifest(t, out).PackageFreshness {
			t.Error("manifest does not record package freshness")
		}
		replay := filepath.Join(t.TempDir(), "replay")
		expect(t, 0, lifecycleEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
		if got := findings(t, replay).Projects[0].Maintenance; !reflect.DeepEqual(got, m) {
			t.Errorf("raw replay changed maintenance: %+v", got)
		}
	}
	refusing := func(t *testing.T) Env {
		env := lifecycleEnv()
		env.packageTransport, env.advisoryTransport = refusingTransport(t), refusingTransport(t)
		return env
	}
	t.Run("python", func(t *testing.T) {
		fakeTools(t)
		pythonTool(t, "pip-audit", "2.10.1", "", get(t, "../testdata/pip-audit/outputs/clean.json"), 0)
		dir := t.TempDir()
		target := cloneFixture(t, dir, "runtime/eol-python")
		out := filepath.Join(dir, "out")
		expect(t, 0, refusing(t), "run", "--target", target, "--out", out, "--no-input", "--package-freshness")
		check(t, out, []row{
			{File: "pyproject.toml", Declaration: ">=3.7", Version: "3.7", Status: "eol", EOL: "2023-06-27", Source: python},
			{File: ".python-version", Declaration: "3.9.18", Version: "3.9.18", Status: "eol", EOL: "2025-10-31", Source: python},
		})
	})
	t.Run("php", func(t *testing.T) {
		fakeTools(t)
		dir := t.TempDir()
		target := cloneFixture(t, dir, "runtime/eol-php")
		out := filepath.Join(dir, "out")
		clean := composerFakePass{stdout: composerClean}
		installFakeComposer(t, target, "", target, clean, clean)
		expect(t, 0, refusing(t), "run", "--target", target, "--out", out, "--no-input", "--package-freshness")
		check(t, out, []row{
			{File: "composer.json", Declaration: "^7.3 || ^8.1", Version: "7.3", Status: "eol", Source: php},
			{File: "composer.json", Declaration: "8.1.27", Version: "8.1.27", Status: "eol", EOL: "2025-12-31", Source: php},
		})
	})
	t.Run("scope", func(t *testing.T) {
		// Workflow and Dockerfile rows of the project's own directory follow its manifest and version
		// files; a measured release is not a maintenance row.
		fakeTools(t)
		pythonTool(t, "pip-audit", "2.10.1", "", get(t, "../testdata/pip-audit/outputs/clean.json"), 0)
		dir := t.TempDir()
		target := cloneFixture(t, dir, "runtime/eol-python")
		for name, content := range map[string]string{
			".github/workflows/ci.yml": "jobs:\n  test:\n    steps:\n      - uses: actions/setup-python@v5\n        with:\n          python-version: '3.12'\n",
			"Dockerfile":               "FROM python:3.11-slim AS build\nFROM python:3.13-slim\n",
		} {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(target, name)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(target, name), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		record := filepath.Join(dir, "observed.json")
		if err := os.WriteFile(record, []byte(`{"schema":"zazzles.audit.runtime-observation/v1","project":".","environment":"production","runtime":"python","version":"3.12.7"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(dir, "out")
		expect(t, 0, refusing(t), "run", "--target", target, "--out", out, "--no-input", "--package-freshness", "--runtime-evidence", record)
		check(t, out, []row{
			{File: "pyproject.toml", Declaration: ">=3.7", Version: "3.7", Status: "eol", EOL: "2023-06-27", Source: python},
			{File: ".python-version", Declaration: "3.9.18", Version: "3.9.18", Status: "eol", EOL: "2025-10-31", Source: python},
			{File: "Dockerfile", Declaration: "python:3.11-slim", Version: "3.11", Status: "ending", EOL: "2027-10", Source: python},
			{File: "Dockerfile", Declaration: "python:3.13-slim", Version: "3.13", Status: "supported", EOL: "2029-10", Source: python},
			{File: ".github/workflows/ci.yml", Declaration: "3.12", Version: "3.12", Status: "supported", EOL: "2028-10", Source: python},
		})
	})
}
