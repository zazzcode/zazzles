package cli

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/internal/testprogram"
)

const composerFixture = "../testdata/composer"

type composerFakePass struct {
	stdout, stderr string
	exit           int
}

func installFakeComposer(t *testing.T, target, log, fixtures string, all, prod composerFakePass) string {
	t.Helper()
	return installFakeComposerVersion(t, run.TestedComposer, target, log, fixtures, all, prod)
}

func installFakeComposerVersion(t *testing.T, version, target, log, fixtures string, all, prod composerFakePass) string {
	t.Helper()
	tool := filepath.Join(strings.Split(getenv(t, "PATH"), string(os.PathListSeparator))[0], run.Composer)
	script := fmt.Sprintf(`#!/bin/sh
set -eu
test -z "${COMPOSER_AUTH:-}${COMPOSER_POLICY:-}${COMPOSER_NO_DEV:-}${NPM_TOKEN:-}${GITHUB_TOKEN:-}${HTTPS_PROXY:-}${PHPRC:-}${SSH_AUTH_SOCK:-}"
test "$HOME" = "$COMPOSER_HOME" && test "$HOME" != "$PWD"
test "$COMPOSER_CACHE_DIR" != "$HOME" && test "$TMPDIR" != "$HOME"
test -d "$HOME" && test -d "$COMPOSER_CACHE_DIR" && test -d "$TMPDIR"
test "$PWD" != "%s"
if [ -n "%s" ]; then printf '%%s\t%%s\n' "$PWD" "$*" >> "%s"; fi
case "$*" in
  '--version --no-interaction --no-plugins --no-scripts')
    set -- .[!.]* *; test "$*" = '.[!.]* *'
    echo 'Composer version %s 2026-11-24 10:14:18'; exit 0 ;;
  'audit --help --no-interaction --no-plugins --no-scripts')
    set -- .[!.]* *; test "$*" = '.[!.]* *'
    echo '--locked --format=FORMAT --no-dev --no-interaction --no-plugins --no-scripts'; exit 0 ;;
  'audit --locked --format=json --no-interaction --no-plugins --no-scripts') pass=all ;;
  'audit --locked --format=json --no-interaction --no-plugins --no-scripts --no-dev') pass=prod ;;
  *) exit 98 ;;
esac
set -- .[!.]* *; test "$*" = '.[!.]* composer.json composer.lock'
/usr/bin/cmp composer.json "%s/composer.json"
/usr/bin/cmp composer.lock "%s/composer.lock"
/bin/cat "%s/$pass.stdout"
/bin/cat "%s/$pass.stderr" >&2
case "$pass" in all) exit %d;; prod) exit %d;; esac
`, target, log, log, version, fixtures, fixtures, fixtures, fixtures, all.exit, prod.exit)
	if fixtures != "" {
		for _, tc := range []struct {
			scope string
			pass  composerFakePass
		}{{"all", all}, {"prod", prod}} {
			put(t, filepath.Join(fixtures, tc.scope+".stdout"), []byte(tc.pass.stdout))
			put(t, filepath.Join(fixtures, tc.scope+".stderr"), []byte(tc.pass.stderr))
		}
	}
	testprogram.Write(t, tool, []byte(script))
	return tool
}

const composerEmptyLock = `{"packages":[],"packages-dev":[]}`
const composerMixedLock = `{"packages":[{"name":"prod/pkg","version":"v1.0.0"}],"packages-dev":[{"name":"dev/pkg","version":"v2.0.0"}]}`
const composerClean = `{"advisories":[],"abandoned":[],"filter":[],"cooldown":[]}`
const composerAllFinding = `{"advisories":{"prod/pkg":[{"advisoryId":"PKSA-x001-test-test","packageName":"prod/pkg"}],"dev/pkg":[{"advisoryId":"PKSA-x002-test-test","packageName":"dev/pkg"}]},"abandoned":[]}`
const composerProdPolicy = `{"advisories":[],"abandoned":[],"filter":{"prod/pkg":[{"packageName":"prod/pkg","listName":"malware","constraint":"*"}]},"cooldown":[]}`
const composerDevPolicy = `{"advisories":[],"abandoned":[],"filter":{"dev/pkg":[{"packageName":"dev/pkg","listName":"malware","constraint":"*"}]},"cooldown":[]}`
const composerProdFinding = `{"advisories":{"prod/pkg":[{"advisoryId":"PKSA-x001-test-test","packageName":"prod/pkg"}]},"abandoned":[]}`

func TestRunComposer(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, lock, manifest string
		all, prod            composerFakePass
		want, libraries      int
		noExecution          bool
	}{
		{name: "paired", lock: composerMixedLock, all: composerFakePass{composerAllFinding, "", 1}, prod: composerFakePass{composerProdFinding, "", 1}, libraries: 2},
		{name: "empty", lock: composerEmptyLock, all: composerFakePass{"", "No packages - skipping audit.\n", 0}, prod: composerFakePass{"", "No packages - skipping audit.\n", 0}},
		{name: "unversioned project package", lock: strings.Replace(composerMixedLock, "v2.0.0", "dev-main", 1), all: composerFakePass{composerClean, "", 0}, prod: composerFakePass{composerClean, "", 0}, want: 3},
		{name: "false empty", lock: composerMixedLock, all: composerFakePass{"", "No packages - skipping audit.\n", 0}, prod: composerFakePass{"", "No packages - skipping audit.\n", 0}, want: 3},
		{name: "skipped advisories", lock: composerMixedLock, all: composerFakePass{`{"abandoned":[]}`, "", 0}, prod: composerFakePass{composerProdFinding, "", 1}, want: 3, libraries: 1},
		{name: "unexplained exit", lock: composerMixedLock, all: composerFakePass{composerAllFinding, "", 1}, prod: composerFakePass{composerClean, "", 1}, want: 3, libraries: 2},
		{name: "policy findings", lock: composerMixedLock, all: composerFakePass{composerProdPolicy, "", 1}, prod: composerFakePass{composerProdPolicy, "", 1}},
		{name: "policy dev-only scope", lock: composerMixedLock, all: composerFakePass{composerDevPolicy, "", 1}, prod: composerFakePass{composerClean, "", 0}},
		{name: "policy dev record in production", lock: composerMixedLock, all: composerFakePass{composerDevPolicy, "", 1}, prod: composerFakePass{composerDevPolicy, "", 1}, want: 3},
		{name: "policy missing production record", lock: composerMixedLock, all: composerFakePass{composerProdPolicy, "", 1}, prod: composerFakePass{composerClean, "", 0}, want: 3},
		{name: "invalid policy findings", lock: composerMixedLock, all: composerFakePass{`{"advisories":[],"abandoned":[],"filter":{"prod/pkg":null}}`, "", 1}, prod: composerFakePass{composerClean, "", 0}, want: 3},
		{name: "nonzero operational", lock: composerMixedLock, all: composerFakePass{"", "unreachable", 100}, prod: composerFakePass{composerProdFinding, "", 1}, want: 3, libraries: 1},
		{name: "ignored advisories", lock: composerMixedLock, all: composerFakePass{`{"advisories":[],"ignored-advisories":{"prod/pkg":[]},"abandoned":[]}`, "", 0}, prod: composerFakePass{composerClean, "", 0}, want: 3},
		{name: "scope disagreement", lock: composerMixedLock, all: composerFakePass{composerAllFinding, "", 1}, prod: composerFakePass{composerAllFinding, "", 1}, want: 3, libraries: 2},
		{name: "missing production finding", lock: composerMixedLock, all: composerFakePass{composerAllFinding, "", 1}, prod: composerFakePass{composerClean, "", 0}, want: 3, libraries: 2},
		{name: "project policy", lock: composerMixedLock, manifest: `{"config":{"policy":false}}`, want: 3, noExecution: true},
		{name: "locked version override", lock: strings.Replace(composerMixedLock, `"version":"v2.0.0"`, `"version":"v2.0.0","version_normalized":"9.0.0.0"`, 1), want: 3, noExecution: true},
		{name: "private registry", lock: composerMixedLock, manifest: `{"repositories":[{"type":"composer","url":"https://registry.invalid"}]}`, want: 3, noExecution: true},
		{name: "external vendor", lock: composerMixedLock, manifest: `{"config":{"vendor-dir":"/outside"}}`, want: 3, noExecution: true},
		{name: "manifest auth", lock: composerMixedLock, manifest: `{"config":{"bearer":{"registry.invalid":"secret"}}}`, want: 3, noExecution: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeTools(t)
			for _, key := range []string{"COMPOSER_AUTH", "COMPOSER_POLICY", "COMPOSER_NO_DEV", "NPM_TOKEN", "GITHUB_TOKEN", "HTTPS_PROXY", "PHPRC", "SSH_AUTH_SOCK"} {
				setenv(t, key, "private-test-value")
			}
			dir, fixtures := t.TempDir(), t.TempDir()
			target, out := filepath.Join(dir, "target"), filepath.Join(dir, "out")
			manifest := tc.manifest
			if manifest == "" {
				manifest = `{"name":"valid/project","scripts":{"post-autoload-dump":"unexpected"},"config":{"allow-plugins":true}}`
			}
			put(t, filepath.Join(target, "auth.json"), []byte("private auth"))
			put(t, filepath.Join(target, "vendor", "evil", "autoload.php"), []byte("private code"))
			for _, root := range []string{target, fixtures} {
				put(t, filepath.Join(root, "composer.json"), []byte(manifest))
				put(t, filepath.Join(root, "composer.lock"), []byte(tc.lock))
			}
			log := filepath.Join(dir, "argv")
			installFakeComposer(t, target, log, fixtures, tc.all, tc.prod)
			expect(t, tc.want, testEnv(), "run", "--target", target, "--ecosystems", "php", "--out", out)
			f := findings(t, out)
			if len(f.Projects) != 1 || len(f.Projects[0].Libraries) != tc.libraries || (tc.want == 3) == (f.Projects[0].Status == "audited") {
				t.Fatalf("projects: %+v, limits: %v", f.Projects, f.Limits)
			}
			if tc.manifest == "" && f.Projects[0].Name != "valid/project" {
				t.Fatal("project manifest name was lost")
			}
			for _, l := range f.Projects[0].Libraries {
				if l.Name == "dev/pkg" && (l.Scope != "dev" || l.Version != "v2.0.0") ||
					l.Name == "prod/pkg" && (l.Scope != "prod" || l.Version != "v1.0.0") {
					t.Fatalf("lockfile label changed: %+v", l)
				}
			}
			if tc.noExecution {
				if _, err := os.Stat(log); !os.IsNotExist(err) {
					t.Fatal("Composer ran with unsupported project configuration")
				}
				return
			}
			lines := strings.Split(strings.TrimSpace(string(get(t, log))), "\n")
			want := []string{
				"--version --no-interaction --no-plugins --no-scripts",
				"audit --help --no-interaction --no-plugins --no-scripts",
				"audit --locked --format=json --no-interaction --no-plugins --no-scripts",
				"audit --locked --format=json --no-interaction --no-plugins --no-scripts --no-dev",
			}
			var calls []string
			paths := map[string]bool{}
			for _, line := range lines {
				cwd, args, _ := strings.Cut(line, "\t")
				calls = append(calls, args)
				if paths[cwd] || within(target, cwd) || filepath.Base(cwd) != "input" {
					t.Fatalf("unexpected scratch directory: %s", cwd)
				}
				paths[cwd] = true
				if _, err := os.Stat(cwd); !os.IsNotExist(err) {
					t.Fatalf("scratch directory still exists: %s", cwd)
				}
			}
			if !slices.Equal(calls, want) {
				t.Fatalf("calls = %v; want %v", calls, want)
			}
			if !bytes.Equal(get(t, filepath.Join(target, "composer.json")), []byte(manifest)) ||
				!bytes.Equal(get(t, filepath.Join(target, "composer.lock")), []byte(tc.lock)) {
				t.Fatal("audit changed source bytes")
			}
		})
	}
}

func TestToolsComposer(t *testing.T) {
	parallel(t)
	for _, found := range []bool{true, false} {
		t.Run(fmt.Sprint(found), func(t *testing.T) {
			fakeTools(t, "npm", "pnpm")
			pythonTool(t, "pip-audit", "2.10.1", "", nil, 0)
			pythonTool(t, "osv-scanner", "2.7.1", "", nil, 0)
			if found {
				log := filepath.Join(t.TempDir(), "argv")
				tool := installFakeComposer(t, "", log, "", composerFakePass{}, composerFakePass{})
				got := expect(t, 0, testEnv(), "tools")
				tool, err := filepath.EvalSymlinks(tool)
				if err != nil {
					t.Fatal(err)
				}
				want := "composer\tfound\t" + tool + "\t" + run.TestedComposer + "\ttested\taudit flags: supported"
				if !strings.Contains(got.stdout, want) || bytes.Count(get(t, log), []byte("\n")) != 2 {
					t.Fatalf("unexpected composer tool check: %+v", got)
				}
			} else {
				got := expect(t, 3, testEnv(), "tools")
				if !strings.Contains(got.stdout, "composer\tmissing\t") ||
					!strings.Contains(got.stderr, run.InstallHint(run.Composer, runtime.GOOS)) {
					t.Fatalf("missing composer was not diagnosed: %+v", got)
				}
			}
		})
	}
}

func TestIngestComposer(t *testing.T) {
	parallel(t)
	fakeTools(t)
	dir := t.TempDir()
	target, fixtures := filepath.Join(dir, "target"), filepath.Join(dir, "fixtures")
	nested := filepath.Join(target, "services", "php")
	for _, root := range []string{nested, fixtures} {
		put(t, filepath.Join(root, "composer.json"), []byte("{}"))
		put(t, filepath.Join(root, "composer.lock"), []byte(`{"packages":[{"name":"sensio/framework-extra-bundle","version":"v6.2.10"}],"packages-dev":[]}`))
	}
	raw := string(get(t, filepath.Join(composerFixture, "outputs", "abandoned.json")))
	pass := composerFakePass{stdout: raw, exit: 1}
	installFakeComposer(t, nested, "", fixtures, pass, pass)
	env := testEnv()
	env.advisoryTransport = composeNoRequests(t)
	runOut, ingestOut, replayOut := filepath.Join(dir, "run"), filepath.Join(dir, "ingest"), filepath.Join(dir, "replay")
	expect(t, 0, env, "run", "--target", target, "--fail-on", "low", "--out", runOut)
	for _, name := range []string{"composer.json", "composer.lock", "composer-all.json", "composer-prod.json", "composer-all.stderr", "composer-prod.stderr"} {
		if _, err := os.Stat(filepath.Join(runOut, "raw", "projects", "1", name)); err != nil {
			t.Fatal(err)
		}
	}
	fakeTools(t)
	expect(t, 0, env, "ingest", "--target", target, "--out", ingestOut, "--fail-on", "low", "--tool-version", "composer=2.11.3",
		"--composer-all", "services/php="+filepath.Join(fixtures, "all.stdout"),
		"--composer-prod", "services/php="+filepath.Join(fixtures, "prod.stdout"))
	first, ingested := findings(t, runOut), findings(t, ingestOut)
	if !reflect.DeepEqual(first.Projects, ingested.Projects) {
		t.Fatalf("run and ingest differ: %+v, %+v", first.Projects, ingested.Projects)
	}
	if len(first.Projects) != 1 || len(first.Projects[0].Libraries) != 1 || len(first.GateHits()) != 0 {
		t.Fatalf("unexpected abandonment findings: %+v", first)
	}
	l := first.Projects[0].Libraries[0]
	if l.Abandoned == nil || l.Abandoned.Replacement != "Symfony" || l.Rank != 0 || first.Projects[0].Counts.Advisories() != 0 {
		t.Fatalf("abandonment was treated as an advisory: %+v", l)
	}
	if err := os.Rename(target, target+"-removed"); err != nil {
		t.Fatal(err)
	}
	expect(t, 0, env, "ingest", "--raw", filepath.Join(runOut, "raw"), "--out", replayOut)
	if !bytes.Equal(get(t, filepath.Join(runOut, "findings.json")), get(t, filepath.Join(replayOut, "findings.json"))) {
		t.Fatal("raw replay changed abandonment findings")
	}
	for _, name := range []string{"composer.json", "composer.lock", "composer-all.json", "composer-prod.stderr"} {
		t.Run("alter "+name, func(t *testing.T) {
			path := filepath.Join(runOut, "raw", "projects", "1", name)
			prior := get(t, path)
			defer put(t, path, prior)
			put(t, path, append(bytes.Clone(prior), ' '))
			got := expect(t, 3, env, "ingest", "--raw", filepath.Join(runOut, "raw"), "--out", filepath.Join(dir, "bad"))
			if !strings.Contains(got.stderr, "digest mismatch") {
				t.Fatal(got.stderr)
			}
		})
	}
}

func composeNoRequests(t *testing.T) http.RoundTripper {
	t.Helper()
	return composerTransport(func(r *http.Request) (*http.Response, error) {
		t.Errorf("abandonment triggered a network request: %s", r.URL.Host)
		return nil, errors.New("unexpected request")
	})
}

type composerTransport func(*http.Request) (*http.Response, error)

func (c composerTransport) RoundTrip(r *http.Request) (*http.Response, error) { return c(r) }

func TestComposerFindingsGolden(t *testing.T) {
	parallel(t)
	fakeTools(t)
	dir := t.TempDir()
	target := cloneFixture(t, dir, "composer/vuln-symfony")
	out := filepath.Join(dir, "out")
	all := composerFakePass{stdout: string(get(t, filepath.Join(target, "all.json"))), exit: 1}
	prod := composerFakePass{stdout: string(get(t, filepath.Join(target, "prod.json"))), exit: 1}
	installFakeComposer(t, target, "", target, all, prod)
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--ecosystems", "php", "--no-input")
	got := get(t, filepath.Join(out, "findings.json"))
	expected := "../testdata/golden/vuln-symfony.findings.json"
	if *update {
		put(t, expected, got)
	}
	if !bytes.Equal(got, get(t, expected)) {
		t.Fatal("Symfony findings differ from the golden")
	}
	f := findings(t, out)
	if f.Projects[0].Counts.Advisories() != 75 {
		t.Fatalf("unexpected advisory count: %+v", f.Projects[0].Counts)
	}
}

func TestComposerPatchedBoundCapture(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		version  string
		wantExit int
	}{{"2.11.4", 0}, {"2.11.5", 3}} {
		t.Run(tc.version, func(t *testing.T) {
			fakeTools(t)
			dir := t.TempDir()
			target := cloneFixture(t, dir, "compare/composer/record/before")
			all := composerFakePass{stdout: string(get(t, filepath.Join(target, "all.json"))), exit: 1}
			prod := composerFakePass{stdout: string(get(t, filepath.Join(target, "prod.json"))), exit: 1}
			installFakeComposerVersion(t, tc.version, target, "", target, all, prod)
			declaration := writeJSON(t, filepath.Join(dir, "context.json"), map[string]any{
				"schema": "zazzles.audit.comparison-context/v1", "kind": "declaration",
				"lineage": "composer-test", "baseline_revision": "fixture", "project_roots": []string{"."},
				"resolver":        map[string]string{"executable": "composer", "version": tc.version},
				"runtime":         []map[string]string{{"runtime": "php 8.3", "platform": "linux-x64"}},
				"evidence_origin": map[string]string{"class": "saved_outputs"},
			})
			out := filepath.Join(dir, "bundle")
			expect(t, tc.wantExit, testEnv(), "run", "--offline", "--no-input", "--target", target,
				"--out", out, "--comparison-context", declaration)
			b, err := readBundle(filepath.Join(out, "raw"))
			if err != nil {
				t.Fatal(err)
			}
			p := b.Manifest.Projects[0]
			if p.Project.Tool.Version != tc.version {
				t.Fatalf("captured tool = %+v", p.Project.Tool)
			}
			if tc.wantExit != 0 {
				if len(p.Passes) != 0 || !strings.Contains(p.Project.Reason, "unverified") {
					t.Fatalf("unqualified version produced passes or unexpected reason: %+v", p)
				}
				return
			}
			if len(p.Passes) != 2 || p.Passes[0].Scope != "all" || p.Passes[1].Scope != "prod" ||
				string(b.Raw[p.Passes[0].Input.Path]) != all.stdout || string(b.Raw[p.Passes[1].Input.Path]) != prod.stdout {
				t.Fatal("missing all or production pass evidence")
			}
			s := compareSummary(t, out, out)
			if s.Binding.Status != "bound" || s.Counts.Record.Whole == nil || s.Counts.Record.Whole.Remaining != 2 {
				t.Fatalf("self comparison: binding=%+v records=%+v", s.Binding, s.Counts.Record)
			}
		})
	}
}
