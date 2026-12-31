package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/testprogram"
)

const pipHelp = "--requirement --no-deps --disable-pip --format --progress-spinner"
const osvHelp = "--lockfile --format --no-resolve"

func shellWord(value string) string { return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'" }

func pythonTool(t *testing.T, tool, version, help string, raw []byte, exit int) string {
	t.Helper()
	return pythonToolOnScan(t, tool, version, help, raw, exit, "")
}

// onScan runs after the fake detector reads its snapshot, never during preflight.
func pythonToolOnScan(t *testing.T, tool, version, help string, raw []byte, exit int, onScan string) string {
	t.Helper()
	return fakeAuditTool(t, fakeTool{tool: tool, version: version, help: help, raw: raw, exit: exit, onScan: onScan,
		requireConfig: tool == "osv-scanner"})
}

// fakeTool is a pip-audit or OSV-Scanner stand-in. lock, when set, is the only lockfile name
// the fake scans; requireConfig makes a scan without osv-scanner.toml beside the lockfile copy
// exit 90. The fake appends "config" to the file config beside the log when that copy exists.
type fakeTool struct {
	tool, version, help, onScan, lock string
	raw                               []byte
	exit                              int
	requireConfig                     bool
}

// fakeAuditTool installs the fake on PATH and returns the path of its argument log.
func fakeAuditTool(t *testing.T, f fakeTool) string {
	t.Helper()
	exeDir := getenv(t, "PATH")
	if exeDir == "" || strings.ContainsRune(exeDir, os.PathListSeparator) {
		exeDir = t.TempDir()
		setenv(t, "PATH", exeDir)
	}
	work := t.TempDir()
	log := filepath.Join(work, "argv")
	response := filepath.Join(work, "response.json")
	put(t, response, f.raw)
	help := f.help
	helpArgs, scanArgs, versionLine, pathPosition := "--help", "--requirement", "pip-audit "+f.version, "2"
	if f.tool == "osv-scanner" {
		helpArgs, scanArgs, versionLine, pathPosition = "scan source --help", "scan source --lockfile", "osv-scanner version: "+f.version, "4"
		if help == "" {
			// OSV-Scanner 2.7.1's help, with the Yarn flag; a test of a help without it says so.
			help = osvYarnHelp
		}
	} else if help == "" {
		help = pipHelp
	}
	lockCheck := ""
	if f.lock != "" {
		lockCheck = fmt.Sprintf(`test "${%s##*/}" = %s || exit 91`, pathPosition, shellWord(f.lock))
	}
	configCheck := ""
	if f.requireConfig {
		configCheck = `if [ ! -f "${4%/*}/osv-scanner.toml" ]; then exit 90; fi`
	}
	script := fmt.Sprintf(`#!/bin/sh
set -eu
printf '%%s\t%%s\n' "$PWD" "$*" >> %s
if [ "${NVD_API_KEY+set}${PIP_AUDIT_VULNERABILITY_SERVICE+set}${PYTHONPATH+set}${OSV_API_KEY+set}" != "" ]; then
  exit 77
fi
if [ "$HOME" = "$PWD" ] || [ "$TMPDIR" != "$HOME" ] || [ "$XDG_CACHE_HOME" != "$HOME" ]; then
  exit 78
fi
case "$*" in
  --version) printf '%%s\n' %s ;;
  %s) printf '%%s\n' %s ;;
  %s*)
    test -f "$%s"
    test "${%s#"$HOME"/input/}" != "$%s"
    %s
    /bin/cat "$%s" >> %s
    if [ %s = osv-scanner ] && [ -f "${4%%/*}/osv-scanner.toml" ]; then echo config >> %s; fi
    %s
    /bin/cat %s
    %s
    printf 'sample diagnostic\n' >&2
    exit %d ;;
  *) exit 79 ;;
esac
`, shellWord(log), shellWord(versionLine), shellWord(helpArgs), shellWord(help), shellWord(scanArgs),
		pathPosition, pathPosition, pathPosition, lockCheck, pathPosition, shellWord(filepath.Join(work, "snapshot")),
		shellWord(f.tool), shellWord(filepath.Join(work, "config")), f.onScan, shellWord(response), configCheck, f.exit)
	testprogram.Write(t, filepath.Join(exeDir, f.tool), []byte(script))
	return log
}

func fixture(t *testing.T, tree, file string) []byte {
	t.Helper()
	return get(t, filepath.Join("../testdata", tree, file))
}

func TestRunPipAudit(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, requirements, response, reason string
		toolExit, auditExit, libraries       int
	}{
		{"findings", "Flask==2.2.5\n", "outputs/no-fix.json", "", 1, 0, 1},
		{"invalid", "Flask==2.2.5\n", "invalid", "invalid pip-audit JSON", 0, 3, 0},
		{"skipped", "Flask==2.2.5\n", "outputs/skipped.json", "skipped packages", 1, 3, 1},
		{"unexpected exit", "Flask==2.2.5\n", "outputs/no-fix.json", "code 42", 42, 3, 0},
		{"unpinned", "Flask==2.*\n", "outputs/no-fix.json", "requirements not pinned", 1, 3, 0},
		{"remote include", "-r https://example.org/evil.txt\n", "outputs/no-fix.json", "unsafe requirements include", 1, 3, 0},
		{"missing tool", "Flask==2.2.5\n", "missing", "was not found", 1, 3, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setenv(t, "PATH", t.TempDir())
			for _, name := range []string{"NVD_API_KEY", "PIP_AUDIT_VULNERABILITY_SERVICE", "PYTHONPATH", "OSV_API_KEY"} {
				setenv(t, name, "must not appear in child")
			}
			parent := t.TempDir()
			target, out := filepath.Join(parent, "target"), filepath.Join(parent, "out")
			put(t, filepath.Join(target, "requirements.txt"), []byte(tc.requirements))
			var log string
			if tc.response != "missing" {
				raw := []byte("{invalid")
				if tc.response != "invalid" {
					raw = fixture(t, "pip-audit", tc.response)
				}
				log = pythonTool(t, "pip-audit", "2.10.1", "", raw, tc.toolExit)
			}
			expect(t, tc.auditExit, testEnv(), "run", "--target", target, "--out", out)
			p := findings(t, out).Projects[0]
			if len(p.PythonInputs) != 1 || len(p.Libraries) != tc.libraries ||
				(tc.reason != "" && !strings.Contains(p.Reason, tc.reason)) {
				t.Fatalf("project: %+v", p)
			}
			switch tc.name {
			case "unpinned", "remote include":
				if _, err := os.Stat(log); !os.IsNotExist(err) {
					t.Fatal("rejected input reached preflight")
				}
				if p.PythonInputs[0].Snapshot != nil {
					t.Fatal("unexpected prepared input")
				}
			case "missing tool":
				if !strings.Contains(p.Reason, "docs/audit/install-tools.md") {
					t.Fatal(p.Reason)
				}
			default:
				canonical, err := filepath.EvalSymlinks(target)
				if err != nil {
					t.Fatal(err)
				}
				rows := strings.Split(strings.TrimSpace(string(get(t, log))), "\n")
				if len(rows) != 3 || rows[0] != canonical+"\t--version" || rows[1] != canonical+"\t--help" ||
					!strings.HasPrefix(rows[2], canonical+"\t--requirement ") ||
					!strings.HasSuffix(rows[2], "/input/requirements.txt --no-deps --disable-pip --format json --progress-spinner off") {
					t.Fatalf("unexpected commands: %q", rows)
				}
				if p.Markers == nil || p.Markers.Version == "" || p.Markers.Platform == "" || p.Markers.Machine == "" {
					t.Fatalf("missing markers: %+v", p.Markers)
				}
				if got := string(get(t, filepath.Join(filepath.Dir(log), "snapshot"))); got != tc.requirements {
					t.Fatalf("snapshot=%q, want %q", got, tc.requirements)
				}
			}
		})
	}
}

// A line without an exact pin leaves the other packages checked and the result incomplete.
func TestRunPipAuditPartial(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		pin, response   string
		exit, libraries int
	}{
		{"Flask==2.2.5\n", "outputs/no-fix.json", 1, 1},
		{"flask-restx==1.3.0\n", "outputs/clean.json", 0, 0},
	} {
		t.Run(tc.response, func(t *testing.T) {
			setenv(t, "PATH", t.TempDir())
			parent := t.TempDir()
			target, out := filepath.Join(parent, "target"), filepath.Join(parent, "out")
			put(t, filepath.Join(target, "requirements.txt"),
				[]byte(tc.pin+"git+https://user:s3cret@github.com/dolevf/flask-sockets@master\n"))
			log := pythonTool(t, "pip-audit", "2.10.1", "", fixture(t, "pip-audit", tc.response), tc.exit)
			expect(t, 3, testEnv(), "run", "--target", target, "--out", out)
			if got := string(get(t, filepath.Join(filepath.Dir(log), "snapshot"))); got != tc.pin {
				t.Fatalf("pip-audit read %q, want %q", got, tc.pin)
			}
			line := model.UnauditedLine{File: "requirements.txt", Line: 2, Kind: "vcs", Package: "flask-sockets", Host: "github.com"}
			text := "1 requirements line not audited: requirements.txt line 2 (flask-sockets, installed from a source repository on github.com)"
			f := findings(t, out)
			p := f.Projects[0]
			if p.Status != "failed" || len(p.Libraries) != tc.libraries || len(p.PythonInputs) != 1 ||
				p.PythonInputs[0].Status != "partial" || p.PythonInputs[0].Reason != text ||
				!slices.Equal(p.PythonInputs[0].NotAudited, []model.UnauditedLine{line}) || !strings.Contains(strings.Join(f.Limits, "\n"), text) {
				t.Fatalf("project %+v, limits %q", p, f.Limits)
			}
			e := savedEvidence(t, out)
			if rows := detectorRows(e); len(rows) == 0 || !strings.HasSuffix(rows[0], " partial python_lines_not_audited provide_input") {
				t.Fatalf("detector rows %q", rows)
			}
			if row := e.Sources[0]; !slices.Equal(row.NotAudited, []model.UnauditedLine{line}) || !slices.Contains(row.Gaps, "requirement_not_auditable") {
				t.Fatalf("source row %+v", row)
			}
			for _, name := range []string{"findings.json", "evidence.json", "report.html", "summary.md", "sbom.cdx.json", "raw/run.json"} {
				if strings.Contains(string(get(t, filepath.Join(out, name))), "s3cret") {
					t.Errorf("%s holds the credential of the URL", name)
				}
			}
			if !strings.Contains(string(get(t, filepath.Join(out, "sbom.cdx.json"))), "1 requirement lines not audited") {
				t.Error("the SBOM does not count the line")
			}
			expect(t, 3, testEnv(), "report", "--out", out)
			// A saved line can name only a public code host.
			rewriteManifest(t, out, func(m map[string]any) {
				input := m["projects"].([]any)[0].(map[string]any)["python"].([]any)[0].(map[string]any)
				input["not_audited"].([]any)[0].(map[string]any)["host"] = "s3cret.example"
			})
			replay := filepath.Join(parent, "replay")
			expect(t, 3, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
			if _, err := os.Stat(filepath.Join(replay, "findings.json")); !os.IsNotExist(err) {
				t.Fatalf("an altered line was published: %v", err)
			}
		})
	}
}

func TestRunOSVScanner(t *testing.T) {
	parallel(t)
	for _, code := range []int{1, 127, 128} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			setenv(t, "PATH", t.TempDir())
			target := cloneFixture(t, t.TempDir(), "osv-scanner/uv")
			lock := get(t, filepath.Join(target, "uv.lock"))
			put(t, filepath.Join(target, "poetry.lock"), fixture(t, "osv-scanner/poetry", "poetry.lock"))
			put(t, filepath.Join(target, "requirements.txt"), []byte("Flask==2.2.5\n"))
			put(t, filepath.Join(target, "osv-scanner.toml"), []byte("# config fixture\n"))
			log := pythonTool(t, "osv-scanner", "2.7.1", "", fixture(t, "osv-scanner/uv", "audit.json"), code)
			out := filepath.Join(t.TempDir(), "out")
			want := 3
			if code == 1 {
				want = 0
			}
			got := expect(t, want, testEnv(), "run", "--target", target, "--out", out)
			f := findings(t, out)
			p := f.Projects[0]
			if len(p.PythonInputs) != 2 || !strings.Contains(strings.Join(f.Limits, " "), "osv-scanner.toml") ||
				p.ScopeRule != "lockfile has no split" || !strings.Contains(strings.Join(f.Limits, " "), "requirements skipped") {
				t.Fatalf("project: %+v limits=%q", p, f.Limits)
			}
			if !strings.Contains(got.stderr, "sample diagnostic") {
				t.Fatal(got.stderr)
			}
			if code == 1 && len(p.Libraries) != 1 || code != 1 && (p.Status != "failed" || !strings.Contains(p.Reason, fmt.Sprint(code))) {
				t.Fatalf("wrong coverage: %+v", p)
			}
			rows := strings.Split(strings.TrimSpace(string(get(t, log))), "\n")
			canonical, _ := filepath.EvalSymlinks(target)
			if len(rows) != 4 || rows[0] != canonical+"\t--version" || rows[1] != canonical+"\tscan source --help" {
				t.Fatalf("unexpected commands: %q", rows)
			}
			for i, file := range []string{"uv.lock", "poetry.lock"} {
				row := rows[i+2]
				if !strings.HasPrefix(row, canonical+"\tscan source --lockfile ") ||
					!strings.HasSuffix(row, "/input/"+file+" --format json --no-resolve") || strings.Count(row, "--lockfile") != 1 {
					t.Fatalf("unexpected lock command: %q", row)
				}
			}
			if !bytes.Equal(lock, get(t, filepath.Join(target, "uv.lock"))) {
				t.Fatal("changed input")
			}
		})
	}
}

func TestToolsPipAudit(t *testing.T) {
	parallel(t)
	testPythonToolPreflight(t, "pip-audit", "2.10.1", pipHelp, []string{"--no-deps", "--disable-pip"}, "requirements.txt", "Flask==2.2.5\n")
}

func TestToolsOSVScanner(t *testing.T) {
	parallel(t)
	testPythonToolPreflight(t, "osv-scanner", "2.7.1", osvHelp, []string{"--lockfile", "--format", "--no-resolve"}, "uv.lock", "version = 1\n")
}

func testPythonToolPreflight(t *testing.T, name, version, help string, required []string, filename, data string) {
	t.Helper()
	for _, flag := range required {
		t.Run(flag, func(t *testing.T) {
			setenv(t, "PATH", t.TempDir())
			log := pythonTool(t, name, version, strings.ReplaceAll(help, flag, ""), nil, 90)
			tools := expect(t, 3, testEnv(), "tools")
			if !strings.Contains(tools.stdout, name+"\tfound\t") || !strings.Contains(tools.stderr, name+" audit flag support is unverified") {
				t.Fatalf("tools: %+v", tools)
			}
			target := filepath.Join(t.TempDir(), "target")
			put(t, filepath.Join(target, filename), []byte(data))
			out := filepath.Join(t.TempDir(), "out")
			expect(t, 3, testEnv(), "run", "--target", target, "--out", out)
			rows := strings.Split(strings.TrimSpace(string(get(t, log))), "\n")
			// audit tools checks OSV-Scanner for Python, Yarn, Maven and Gradle; the run checks once.
			checks := 2
			if name == "osv-scanner" {
				checks = 5
			}
			if len(rows) != 2*checks || slices.ContainsFunc(rows, func(row string) bool {
				return !strings.HasSuffix(row, "--version") && !strings.HasSuffix(row, "--help")
			}) {
				t.Fatalf("attempted scan after preflight: %q", rows)
			}
		})
	}
}

func TestPythonScope(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		layout, rule string
		want         map[string]string
	}{
		{"flat", "file names", map[string]string{"requests": "prod", "jinja2": "dev"}},
		{"nested", "file names", map[string]string{"requests": "prod", "jinja2": "dev"}},
		{"single", "single file, all production", map[string]string{}},
	} {
		t.Run(tc.layout, func(t *testing.T) {
			target := cloneFixture(t, t.TempDir(), "pip-audit/layouts/"+tc.layout)
			out := filepath.Join(t.TempDir(), "out")
			inputs := []string{"requirements.txt"}
			switch tc.layout {
			case "flat":
				inputs = append(inputs, "requirements-dev.txt")
			case "nested":
				inputs = []string{"requirements/base.txt", "requirements/dev.txt"}
			}
			args := []string{"ingest", "--target", target, "--out", out}
			for _, source := range inputs {
				args = append(args, "--pip-all", ".::"+source+"="+filepath.Join(target, strings.TrimSuffix(source, ".txt")+".json"))
			}
			expect(t, 0, testEnv(), args...)
			p := findings(t, out).Projects[0]
			if p.ScopeRule != tc.rule || len(p.Libraries) != len(tc.want) {
				t.Fatalf("unexpected scope: %+v", p)
			}
			for _, l := range p.Libraries {
				if l.Scope != tc.want[l.Name] {
					t.Fatalf("unexpected scope for %s: %s", l.Name, l.Scope)
				}
			}
		})
	}
}

// TestCleanNamesLimits checks the clean sentence of real runs: a requirements file, and a uv.lock
// whose advisories a development audit leaves out because the lockfile gives no scope. The yarn.lock
// has a vulnerable package that a production git package and a development declaration both need.
func TestCleanNamesLimits(t *testing.T) {
	parallel(t)
	root := t.TempDir()
	put(t, filepath.Join(root, "pip", "requirements.txt"), []byte("flask==3.0.0\n"))
	put(t, filepath.Join(root, "pip.json"), []byte(`{"dependencies":[{"name":"flask","version":"3.0.0","vulns":[]}]}`))
	put(t, filepath.Join(root, "uv", "uv.lock"), fixture(t, "osv-scanner/uv", "uv.lock"))
	put(t, filepath.Join(root, "uv.json"), fixture(t, "osv-scanner/uv", "audit.json"))
	put(t, filepath.Join(root, "yarn", "package.json"), []byte(`{"name":"t","version":"1.0.0",
		"dependencies":{"gitdep":"git+ssh://git@example.com/owner/gitdep.git#v1.0.0"},"devDependencies":{"minimist":"0.0.8"}}`))
	put(t, filepath.Join(root, "yarn", "yarn.lock"), []byte(`# THIS IS AN AUTOGENERATED FILE. DO NOT EDIT THIS FILE DIRECTLY.
# yarn lockfile v1


"gitdep@git+ssh://git@example.com/owner/gitdep.git#v1.0.0":
  version "1.0.0"
  resolved "git+ssh://git@example.com/owner/gitdep.git#0123456789abcdef0123456789abcdef01234567"
  dependencies:
    minimist "0.0.8"

minimist@0.0.8:
  version "0.0.8"
  resolved "https://registry.yarnpkg.com/minimist/-/minimist-0.0.8.tgz#857fcabfc3397d2625b8228262e86aa7a011b05d"
`))
	put(t, filepath.Join(root, "yarn.json"), []byte(`{"results":[{"source":{"path":"yarn.lock","type":"lockfile"},"packages":[
		{"package":{"name":"minimist","version":"0.0.8","ecosystem":"npm"},"vulnerabilities":[{"id":"GHSA-xvch-5gv4-984h",
		"affected":[{"package":{"name":"minimist","ecosystem":"npm"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.2.6"}]}]}]}]}]}]}`))
	for _, tc := range []struct{ target, scope, option, want string }{
		{"pip", "all", "--pip-all", "No known advisories found. Not checked: the packages that the listed ones bring in, if the requirements files do not list them."},
		{"uv", "dev", "--osv-python", "No known advisories found in development packages. Production packages were not requested. " +
			"Not checked: packages that Audit cannot tell apart from production packages."},
		{"yarn", "prod", "--osv-yarn", "No known advisories found in production packages. Development packages were not requested. " +
			"Not checked: the packages that git or URL packages bring in, if Audit counts them as development packages."},
	} {
		out := filepath.Join(root, "out-"+tc.target)
		expect(t, 0, testEnv(), "ingest", "--target", filepath.Join(root, tc.target), "--out", out, "--scope", tc.scope,
			tc.option, ".="+filepath.Join(root, tc.target+".json"))
		for _, name := range []string{"digest.md", "summary.md"} {
			if text := string(get(t, filepath.Join(out, name))); !strings.Contains(text, tc.want+" The packages' own publishers were not asked.\n") {
				t.Errorf("%s of %s lacks %q", name, tc.target, tc.want)
			}
		}
	}
}

func TestIngestPip(t *testing.T) {
	parallel(t)
	setenv(t, "PATH", t.TempDir())
	root := t.TempDir()
	target := filepath.Join(root, "target")
	for dir, file := range map[string]string{"uv": "uv.lock", "poetry": "poetry.lock"} {
		put(t, filepath.Join(target, "app", file), fixture(t, "osv-scanner/"+dir, file))
		put(t, filepath.Join(root, dir+".json"), fixture(t, "osv-scanner/"+dir, "audit.json"))
	}
	put(t, filepath.Join(target, "workers", "requirements.txt"), []byte("Flask==2.2.5\n"))
	pip := filepath.Join(root, "pip.json")
	put(t, pip, fixture(t, "pip-audit", "outputs/no-fix.json"))
	osv := filepath.Join(root, "uv.json")
	for _, tc := range []struct {
		name    string
		options []string
	}{
		{"ambiguous", []string{"--osv-python", "app=" + osv}},
		{"duplicate", []string{"--osv-python", "app::uv.lock=" + osv, "--osv-python", "app::uv.lock=" + osv}},
		{"escape", []string{"--pip-prod", "workers::../requirements.txt=" + pip}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"ingest", "--target", target, "--out", filepath.Join(root, tc.name)}, tc.options...)
			expect(t, 2, testEnv(), args...)
		})
	}
	out := filepath.Join(root, "out")
	expect(t, 0, testEnv(), "ingest", "--target", target, "--out", out,
		"--pip-prod", "workers="+pip, "--osv-python", "app::uv.lock="+osv,
		"--osv-python", "app::poetry.lock="+filepath.Join(root, "poetry.json"))
	p := findings(t, out).Projects[0]
	if len(p.PythonInputs) != 2 || len(p.Libraries) != 2 || p.Libraries[0].Name != p.Libraries[1].Name ||
		p.Libraries[0].Version == p.Libraries[1].Version {
		t.Fatalf("distinct locked versions were merged: %+v", p)
	}

	bad := filepath.Join(root, "bad.json")
	put(t, bad, []byte("{bad"))
	mixed := filepath.Join(root, "mixed")
	expect(t, 3, testEnv(), "ingest", "--target", target, "--out", mixed,
		"--pip-all", "workers="+pip, "--osv-python", "app::uv.lock="+osv, "--osv-python", "app::poetry.lock="+bad)
	f := findings(t, mixed)
	p = f.Projects[0]
	if p.Status != "failed" || len(p.Libraries) != 1 || p.PythonInputs[1].Status != "failed" {
		t.Fatalf("expected partial coverage and retained findings: %+v", p)
	}
	if !strings.Contains(string(get(t, filepath.Join(mixed, "report.html"))), "protobuf") {
		t.Fatal("partial findings absent from HTML")
	}
	if err := os.RemoveAll(target); err != nil {
		t.Fatal(err)
	}
	replay := filepath.Join(root, "replay")
	expect(t, 3, testEnv(), "ingest", "--raw", filepath.Join(mixed, "raw"), "--out", replay)
	for _, file := range []string{"findings.json", "report.html", "summary.md", "raw/run.json"} {
		before, after := get(t, filepath.Join(mixed, file)), get(t, filepath.Join(replay, file))
		if file == "raw/run.json" {
			before, after = withoutRunRecord(t, before), withoutRunRecord(t, after)
		}
		if !bytes.Equal(withoutReplayMarker(before), withoutReplayMarker(after)) {
			t.Fatalf("replay changed %s", file)
		}
	}
	put(t, filepath.Join(mixed, p.PythonInputs[0].Snapshot.Path), []byte("tamper"))
	expect(t, 3, testEnv(), "ingest", "--raw", filepath.Join(mixed, "raw"), "--out", filepath.Join(root, "tamper"))
	if _, err := os.Stat(filepath.Join(root, "tamper", "findings.json")); !os.IsNotExist(err) {
		t.Fatalf("tampered input published: %v", err)
	}
}

func TestPipFindingsGolden(t *testing.T) {
	parallel(t)
	target := cloneFixture(t, t.TempDir(), "pip-audit/threatbyte")
	out := filepath.Join(t.TempDir(), "out")
	env := testEnv()
	// The support dates depend on the pip settings, which differ between machines.
	env.publicPyPIDefaults = func(string) bool { return true }
	expect(t, 0, env, "ingest", "--target", target, "--out", out, "--pip-all", filepath.Join(target, "audit.json"), "--tool-version", "pip-audit=2.10.1")
	checkGolden(t, "threatbyte", "findings.json", out)
	html := string(get(t, filepath.Join(out, "report.html")))
	if !strings.Contains(html, "Directness unknown") || !strings.Contains(html, "transitive dependencies not listed") {
		t.Fatal("missing Python coverage in HTML")
	}
}

func TestPythonCanceledBeforePreflightReplays(t *testing.T) {
	parallel(t)
	setenv(t, "PATH", t.TempDir())
	log := pythonTool(t, "pip-audit", "2.10.1", "", nil, 1)
	dir := t.TempDir()
	target, out, replay := filepath.Join(dir, "target"), filepath.Join(dir, "out"), filepath.Join(dir, "replay")
	put(t, filepath.Join(target, "requirements.txt"), []byte("Flask==2.2.5\n"))
	env := testEnv()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	env.Context = ctx
	expect(t, 3, env, "run", "--target", target, "--out", out)
	expect(t, 3, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Fatal("tool reached after cancellation")
	}
	if !bytes.Equal(get(t, filepath.Join(out, "findings.json")), get(t, filepath.Join(replay, "findings.json"))) {
		t.Fatal("canceled findings changed in replay")
	}
}

func TestPythonRawRequiresInputEvidence(t *testing.T) {
	parallel(t)
	target := cloneFixture(t, t.TempDir(), "pip-audit/layouts/single")
	root := t.TempDir()
	out := filepath.Join(root, "out")
	expect(t, 0, testEnv(), "ingest", "--target", target, "--out", out, "--pip-all", filepath.Join(target, "requirements.json"))
	raw := filepath.Join(out, "raw")
	manifestPath := filepath.Join(raw, "run.json")
	m, err := readManifest(get(t, manifestPath))
	if err != nil {
		t.Fatal(err)
	}
	m.Projects[0].Python = nil
	modified, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	put(t, manifestPath, modified)
	replay := filepath.Join(root, "replay")
	got := expect(t, 3, testEnv(), "ingest", "--raw", raw, "--out", replay)
	if _, err := os.Stat(replay); !os.IsNotExist(err) || !strings.Contains(got.stderr, "invalid run manifest") {
		t.Fatalf("replay accepted missing evidence: %v, %s", err, got.stderr)
	}
}
