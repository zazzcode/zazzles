package cli

import (
	"bytes"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/support"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
	"github.com/zazzcode/zazzles/internal/testprogram"
)

var fixedTime = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

// harnessSchedulePath is the embedded snapshot with the harness id and a retrieval date of
// fixedTime's day, so goldens carry neither schedule_future nor the real snapshot's identity.
const harnessSchedulePath = "../testdata/runtime/schedules/harness.json"

// harnessSupportPath holds a few products of the real support dates, so a refresh of those does
// not change the goldens.
const harnessSupportPath = "../testdata/support/harness.json"

// The test harness evaluates fresh assessments on the harness snapshot.
func init() {
	data, err := os.ReadFile(harnessSchedulePath)
	if err != nil {
		panic(err)
	}
	harness, err := freshness.LoadSnapshot(data)
	if err == nil {
		err = harness.Validate()
	}
	if err != nil {
		panic(err)
	}
	embeddedSnapshot = func() *freshness.Snapshot { return harness }
	if data, err = os.ReadFile(harnessSupportPath); err != nil {
		panic(err)
	}
	dates, err := support.Load(data)
	if err != nil {
		panic(err)
	}
	embeddedSupport = func() *support.Snapshot { return dates }
}

func testEnv() Env {
	return Env{
		Now:       func() time.Time { return fixedTime },
		buildInfo: func() (*debug.BuildInfo, bool) { return nil, false },
	}
}

type cliResult struct {
	code           int
	stdout, stderr string
}

func invoke(env Env, args ...string) cliResult {
	if env.advisoryTransport == nil && len(args) > 0 && (args[0] == "run" || args[0] == "ingest" && !slices.Contains(args, "--raw")) {
		args = append(slices.Clone(args), "--offline")
	}
	var stdout, stderr bytes.Buffer
	code := Run(args, env, &stdout, &stderr)
	return cliResult{code, stdout.String(), stderr.String()}
}

func expect(t *testing.T, want int, env Env, args ...string) cliResult {
	t.Helper()
	got := invoke(ownEnv(t, env), args...)
	if got.code != want {
		t.Fatalf("audit %v: exit %d want %d\nstdout: %s\nstderr: %s", args, got.code, want, got.stdout, got.stderr)
	}
	// Every kind of limit that a run writes has words.
	if n := slices.Index(args, "--out"); n >= 0 && n+1 < len(args) {
		if data, err := os.ReadFile(filepath.Join(args[n+1], "findings.json")); err == nil && bytes.Contains(data, []byte(model.LimitWithoutWords)) {
			t.Fatalf("audit %v: findings.json has a limit without words", args)
		}
	}
	return got
}

func get(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func put(t *testing.T, name string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func cloneFixture(t *testing.T, container, fixture string) string {
	t.Helper()
	src := filepath.Join("../testdata", fixture)
	dest := filepath.Join(container, filepath.Base(fixture))
	err := filepath.WalkDir(src, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(src, name)
		if err != nil {
			return err
		}
		put(t, filepath.Join(dest, relative), get(t, name))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return dest
}

// environments holds the own environment of each test that called parallel, and of each of
// its subtests that changed its parent's, by test name.
var environments sync.Map

// testVars is one test's own environment, in os.Environ form.
type testVars struct {
	list []string
}

// parallel marks t parallel, as t.Parallel does, and gives it its own environment, a copy of
// its parent test's or of the process environment. From then on fakeTools and setenv change
// that environment instead of the process's, which t.Parallel forbids, and expect runs commands
// in it, as queryRun does. A test that calls invoke or Run itself passes its Env through
// ownEnv, and one that calls a function taking a sysenv.Vars passes testVarsOf(t).
//
// With -update the tests run one at a time, each still in its own environment: they rewrite
// goldens and fixture bundles that other tests read.
func parallel(t *testing.T) {
	t.Helper()
	if !*update {
		t.Parallel()
	}
	register(t, inherited(t))
}

// register makes a copy of from, or of the process environment when from is nil, t's own.
func register(t *testing.T, from *testVars) *testVars {
	list := os.Environ()
	if from != nil {
		list = from.list
	}
	v := &testVars{list: slices.Clone(list)}
	environments.Store(t.Name(), v)
	t.Cleanup(func() { environments.Delete(t.Name()) })
	return v
}

// inherited returns the environment of t or of its nearest parent test that has one, or nil
// when none has: then t runs in the process environment.
func inherited(t testing.TB) *testVars {
	for name := t.Name(); ; {
		if v, ok := environments.Load(name); ok {
			return v.(*testVars)
		}
		i := strings.LastIndex(name, "/")
		if i < 0 {
			return nil
		}
		name = name[:i]
	}
}

// serial fails t when t or a parent test called parallel. A test or helper calls it before it
// changes process-wide state, a package variable, the working directory or the process
// environment, which parallel tests would see.
func serial(t testing.TB) {
	t.Helper()
	if inherited(t) != nil {
		t.Fatalf("%s changes process-wide state, so it must not call parallel or run inside a test that does", t.Name())
	}
}

// setenv sets name to value for the rest of t, as t.Setenv does: in t's own environment when
// it has one through parallel, else in the process environment.
func setenv(t *testing.T, name, value string) {
	t.Helper()
	from := inherited(t)
	if from == nil {
		t.Setenv(name, value)
		return
	}
	own, ok := environments.Load(t.Name())
	if !ok {
		own = register(t, from)
	}
	v := own.(*testVars)
	v.list = slices.DeleteFunc(v.list, func(item string) bool { return strings.HasPrefix(item, name+"=") })
	v.list = append(v.list, name+"="+value)
}

// getenv returns name's value in t's environment, as os.Getenv does for the process.
func getenv(t *testing.T, name string) string {
	if v := inherited(t); v != nil {
		return sysenv.Of(v.list).Get(name)
	}
	return os.Getenv(name)
}

// ownEnv returns env with t's own environment when t has one and env names none.
func ownEnv(t *testing.T, env Env) Env {
	if !env.vars.Own() {
		env.vars = testVarsOf(t)
	}
	return env
}

// testVarsOf returns t's own environment, or the zero Vars, the process environment, when t
// has none.
func testVarsOf(t *testing.T) sysenv.Vars {
	if v := inherited(t); v != nil {
		return sysenv.Of(v.list)
	}
	return sysenv.Vars{}
}

// fakeTools puts only the named fake tools on PATH, with empty home and configuration
// directories, for the rest of the test; setenv says where. It returns the tools' log.
func fakeTools(t *testing.T, tools ...string) string {
	t.Helper()
	setenv(t, "PATH", fakeToolDir(t, tools))
	setenv(t, "HOME", t.TempDir())
	setenv(t, "XDG_CONFIG_HOME", t.TempDir())
	log := filepath.Join(t.TempDir(), "argv")
	setenv(t, "FAKE_LOG", log)
	return log
}

// fakeToolDir returns a new directory holding the named fake tools.
func fakeToolDir(t *testing.T, tools []string) string {
	t.Helper()
	dir := t.TempDir()
	script := get(t, "../testdata/fake-tools/tool.sh")
	for _, tool := range tools {
		testprogram.Write(t, filepath.Join(dir, tool), script)
	}
	return dir
}

func findings(t *testing.T, out string) model.Findings {
	t.Helper()
	f, err := loadFindings(out)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// fatalRecorder is t with Fatalf recorded instead of stopping the test.
type fatalRecorder struct {
	testing.TB
	failed string
}

func (r *fatalRecorder) Helper() {}

func (r *fatalRecorder) Fatalf(format string, args ...any) { r.failed = fmt.Sprintf(format, args...) }

// TestSerialRefusesParallelTests checks that serial passes a serial test and fails a parallel
// test and the subtests of one.
func TestSerialRefusesParallelTests(t *testing.T) {
	alone := &fatalRecorder{TB: t}
	serial(alone)
	if alone.failed != "" {
		t.Fatalf("serial failed a serial test: %s", alone.failed)
	}
	t.Run("parallel", func(t *testing.T) {
		parallel(t)
		inside := &fatalRecorder{TB: t}
		serial(inside)
		if inside.failed == "" {
			t.Error("serial passed a parallel test")
		}
		t.Run("child", func(t *testing.T) {
			child := &fatalRecorder{TB: t}
			serial(child)
			if child.failed == "" {
				t.Error("serial passed the subtest of a parallel test")
			}
		})
	})
}

// TestParallelIsSerialUnderUpdate checks that parallel leaves a test serial under -update,
// which rewrites goldens and fixture bundles that other tests read: the subtest has finished
// when t.Run returns. Without -update it has not, so the check can see the difference.
func TestParallelIsSerialUnderUpdate(t *testing.T) {
	serial(t)
	saved := *update
	t.Cleanup(func() { *update = saved })
	for _, set := range []bool{false, true} {
		*update = set
		finished := false
		t.Run(fmt.Sprint("update=", set), func(t *testing.T) {
			parallel(t)
			finished = true
		})
		if finished != set {
			t.Errorf("with -update=%v the subtest had finished when t.Run returned: %v", set, finished)
		}
	}
}

func TestRunCommands(t *testing.T) {
	parallel(t)
	log := fakeTools(t, "npm", "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "layouts/monorepo")
	out := filepath.Join(dir, "out")
	env := testEnv()
	expect(t, 0, env, "run", "--target", target, "--ecosystems", "npm,pnpm", "--out", out)
	real, err := filepath.EvalSymlinks(target)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSpace(string(get(t, log))), "\n")
	var want []string
	for _, p := range []struct {
		tool, dir string
		args      []string
	}{
		{"pnpm", "clients/web", []string{"--version", "audit --help", "audit --json", "audit --json --prod"}},
		{"npm", "services/api", []string{"--version", "audit --help", "audit --json --include=dev", "audit --json --omit=dev"}},
	} {
		for _, arg := range p.args {
			want = append(want, strings.Join([]string{p.tool, filepath.Join(real, p.dir), arg, "0", "0"}, "\t"))
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("commands:\n%q\nwant:\n%q", got, want)
	}
}

const cleanNPM = `{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"total":0}}}`

func TestRunFailures(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, raw, exit string
		signal, missing bool
	}{
		{name: "empty with finding exit", raw: cleanNPM, exit: "1"},
		{name: "unexpected exit", exit: "2"},
		{name: "signal", signal: true},
		{name: "bad JSON", raw: "bad JSON", exit: "0"},
		{name: "malformed fields", raw: `{"auditReportVersion":2,"vulnerabilities":{"p":null},"metadata":{"vulnerabilities":{"high":1}}}`, exit: "0"},
		{name: "error envelope", raw: `{"error":{"code":"ENOLOCK"},"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"total":0}}}`},
		{name: "missing tool", missing: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.missing {
				fakeTools(t)
			} else {
				fakeTools(t, "npm")
			}
			dir := t.TempDir()
			target := cloneFixture(t, dir, "npm/mixed")
			if tc.raw != "" {
				put(t, filepath.Join(target, "prod.json"), []byte(tc.raw))
			}
			if tc.exit != "" {
				setenv(t, "FAKE_AUDIT_CODE", tc.exit)
			}
			if tc.signal {
				setenv(t, "FAKE_SIGNAL", "1")
			}
			out := filepath.Join(dir, "out")
			expect(t, 3, testEnv(), "run", "--target", target, "--scope", "prod", "--out", out)
			f := findings(t, out)
			if len(f.Projects) != 1 || f.Projects[0].Status != "failed" || f.Projects[0].Reason == "" {
				t.Fatalf("outcome: %+v", f.Projects)
			}
		})
	}
}

func TestRunScopeFlag(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		scope string
		names []string
	}{
		{"all", []string{"minimist:prod", "semver:dev", "yargs-parser:prod"}},
		{"prod", []string{"minimist:prod", "yargs-parser:prod"}},
		{"dev", []string{"semver:dev"}},
	} {
		t.Run(tc.scope, func(t *testing.T) {
			log := fakeTools(t, "npm")
			dir := t.TempDir()
			target := cloneFixture(t, dir, "npm/mixed")
			out := filepath.Join(dir, "out")
			expect(t, 0, testEnv(), "run", "--target", target, "--scope", tc.scope, "--out", out)
			var names []string
			for _, library := range findings(t, out).Projects[0].Libraries {
				names = append(names, library.Name+":"+library.Scope)
			}
			if !slices.Equal(names, tc.names) {
				t.Errorf("findings: %v", names)
			}
			if tc.scope == "prod" && strings.Contains(string(get(t, log)), "include=dev") {
				t.Fatal("production scope ran all pass")
			}
			if tc.scope == "dev" && strings.Contains(string(get(t, filepath.Join(out, "report.html"))), "<code>minimist</code>") {
				t.Fatal("development report showed a production record")
			}
		})
	}
}

func TestNoLockfileSteps(t *testing.T) {
	parallel(t)
	log := fakeTools(t, "npm", "pnpm")
	for _, tool := range []string{"npm", "pnpm"} {
		dir := t.TempDir()
		target := filepath.Join(dir, "app")
		out := filepath.Join(dir, "out")
		put(t, filepath.Join(target, "package.json"), []byte(`{"packageManager":"`+tool+`@12.2.0","dependencies":{"a":"1.0.0"}}`))
		result := expect(t, 3, testEnv(), "run", "--target", target, "--out", out)
		flag := "--package-lock-only"
		if tool == "pnpm" {
			flag = "--lockfile-only"
		}
		if !strings.Contains(result.stderr, flag) || !strings.Contains(string(get(t, filepath.Join(out, "report.html"))), flag) ||
			findings(t, out).Projects[0].Status != "no_lockfile" {
			t.Fatalf("missing lockfile hint: %s", result.stderr)
		}
	}
	if _, err := os.Stat(log); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("tools ran for a noninteractive project without a lockfile")
	}
}

type forbiddenInput struct{}

func (forbiddenInput) Read([]byte) (int, error) { panic("read stdin in a noninteractive run") }

func TestRunNonInteractive(t *testing.T) {
	parallel(t)
	setenv(t, "CI", "true")
	setenv(t, "FAKE_DIAG", "\x1b[31mtool diagnostic\x1b[0m")
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	put(t, filepath.Join(target, "unlocked", "package.json"), []byte(`{"dependencies":{"abc":"1.0.0"}}`))
	out := filepath.Join(dir, "out")
	env := testEnv()
	env.Stdin = forbiddenInput{}
	env.IsTerminal = func() bool { return true }
	result := expect(t, 3, env, "run", "--target", target, "--out", out, "--fail-on", "high")
	// 09: the counting units and advisory IDs stay in report.html; summary.md keeps the coverage
	// line of the project without a lockfile.
	summary := string(get(t, filepath.Join(out, "summary.md")))
	page := html.UnescapeString(string(get(t, filepath.Join(out, "report.html"))))
	if strings.ContainsAny(result.stdout+result.stderr, "\x1b") ||
		!strings.Contains(result.stderr, "tool diagnostic") || !strings.Contains(page, "Development-only records: 1") || !strings.Contains(summary, "no_lockfile") ||
		!strings.Contains(page, "7.8.6") || !strings.Contains(page, "GHSA-c2qf-rxjj-qqgw") {
		t.Fatal("noninteractive summary lacks results or output emitted color")
	}
}

func nonInteractive(t *testing.T) {
	t.Helper()
	serial(t)
	if prior, found := os.LookupEnv("CI"); found {
		if err := os.Unsetenv("CI"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Setenv("CI", prior) })
	}
}

func TestLockfilePrompt(t *testing.T) {
	nonInteractive(t)
	for _, tc := range []struct {
		name, answer, genCode                        string
		code                                         int
		generates, disable, ci, unsupported, missing bool
	}{
		{name: "approve", answer: "y\n", generates: true},
		{name: "approve yes", answer: "YeS\n", generates: true},
		{name: "decline", answer: "n\n", code: 3},
		{name: "blank", answer: "\n", code: 3},
		{name: "EOF", code: 3},
		{name: "disable", answer: "yes\n", code: 3, disable: true},
		{name: "CI", answer: "yes\n", code: 3, ci: true},
		{name: "unsupported settings", answer: "yes\n", code: 3, unsupported: true},
		{name: "missing tool", answer: "yes\n", code: 3, missing: true},
		{name: "generation failure", answer: "yes\n", genCode: "7", code: 3, generates: true},
		{name: "missing generated lock", answer: "yes\n", genCode: "0", code: 3, generates: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.ci {
				t.Setenv("CI", "true")
			}
			tools := []string{"npm"}
			if tc.missing {
				tools = nil
			}
			log := fakeTools(t, tools...)
			dir := t.TempDir()
			target := cloneFixture(t, dir, "npm/mixed")
			lock := filepath.Join(target, "package-lock.json")
			stash := filepath.Join(dir, "package-lock.json")
			if err := os.Rename(lock, stash); err != nil {
				t.Fatal(err)
			}
			t.Setenv("FAKE_NPM_LOCK", stash)
			t.Setenv("FAKE_GENERATE_CODE", tc.genCode)
			if tc.unsupported {
				put(t, filepath.Join(target, ".npmrc"), []byte("include=dev\n"))
			}
			out := filepath.Join(dir, "out")
			env := testEnv()
			env.Stdin = strings.NewReader(tc.answer)
			env.IsTerminal = func() bool { return true }
			args := []string{"run", "--target", target, "--out", out}
			if tc.disable {
				args = append(args, "--no-input")
			}
			res := expect(t, tc.code, env, args...)
			data, _ := os.ReadFile(log)
			if got := strings.Count(string(data), "install --package-lock-only --ignore-scripts"); (got == 1) != tc.generates {
				t.Fatalf("unexpected generated commands: %q", data)
			}
			real, err := filepath.EvalSymlinks(target)
			if err != nil {
				t.Fatal(err)
			}
			if tc.generates && (!strings.Contains(res.stderr, "Project: "+strconv.Quote(real)) ||
				!strings.Contains(res.stderr, "Generate the lockfile now? [y/N]") ||
				!strings.Contains(string(get(t, filepath.Join(out, "raw", "run.json"))), `"lockfile_consent": "approved"`)) {
				t.Fatal("missing consent prompt or raw evidence")
			}
		})
	}
}

// A project whose only lockfile is Bun's binary bun.lockb is a Bun project: an interactive run
// offers no package-lock.json, runs no tool and saves it unsupported.
func TestBunLockbNoLockfileOffer(t *testing.T) {
	nonInteractive(t)
	log := fakeTools(t, "npm")
	dir := t.TempDir()
	target := filepath.Join(dir, "app")
	put(t, filepath.Join(target, "package.json"), []byte(`{"dependencies":{"a":"1.0.0"}}`))
	put(t, filepath.Join(target, "bun.lockb"), []byte("\x00invented-binary-lockfile\xff"))
	out := filepath.Join(dir, "out")
	env := testEnv()
	env.Stdin = forbiddenInput{}
	env.IsTerminal = func() bool { return true }
	result := expect(t, 3, env, "run", "--target", target, "--out", out)
	p := findings(t, out).Projects[0]
	if p.Ecosystem != "bun" || p.Status != "unsupported" || p.Reason != "Bun is not supported yet" ||
		strings.Contains(result.stderr, "package-lock") || strings.Contains(result.stderr, "Generate the lockfile") {
		t.Fatalf("project %+v, stderr %s", p, result.stderr)
	}
	for _, filename := range []string{log, filepath.Join(target, "package-lock.json")} {
		if _, err := os.Stat(filename); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("unexpected output at %s: %v", filename, err)
		}
	}
}

func TestRunLeavesTargetUnchanged(t *testing.T) {
	nonInteractive(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	put(t, filepath.Join(target, "other", "package.json"), []byte(`{"dependencies":{"abc":"1.0.0"}}`))
	hashes := func() string {
		var entries strings.Builder
		err := filepath.WalkDir(target, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				entries.WriteString(p + digest(get(t, p)))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return entries.String()
	}
	original := hashes()
	for _, terminal := range []bool{false, true} {
		env := testEnv()
		env.Stdin = strings.NewReader("n\n")
		env.IsTerminal = func() bool { return terminal }
		expect(t, 3, env, "run", "--target", target, "--out", filepath.Join(dir, "out"), "--replace")
		if hashes() != original {
			t.Fatal("audit changed target bytes")
		}
	}
}

func TestToolsCommand(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name                 string
		tools                []string
		version, flags, want string
		code                 int
	}{
		{"tested", []string{"npm", "pnpm"}, "", "", "tested", 0},
		{"untested", []string{"npm", "pnpm"}, "99.0.0", "", "untested", 0},
		{"missing flag", []string{"npm", "pnpm"}, "99.0.0", "npm", "unverified", 3},
		{"tested fallback", []string{"npm", "pnpm"}, "12.2.0", "npm", "supported", 0},
		{"missing tool", []string{"pnpm"}, "", "", "missing", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log := fakeTools(t, tc.tools...)
			pythonTool(t, "pip-audit", "2.10.1", "", nil, 0)
			pythonTool(t, "osv-scanner", "2.7.1", "", nil, 0)
			installFakeComposer(t, "", "", "", composerFakePass{}, composerFakePass{})
			setenv(t, "FAKE_NPM_VERSION", tc.version)
			setenv(t, "FAKE_NO_FLAGS", tc.flags)
			got := expect(t, tc.code, testEnv(), "tools")
			if !strings.Contains(got.stdout, tc.want) || !strings.Contains(got.stdout, "may pin a different version") {
				t.Fatal(got.stdout)
			}
			for _, row := range strings.Split(strings.TrimSpace(string(get(t, log))), "\n") {
				if !strings.Contains(row, "\t/"+"\t") && !strings.Contains(row, "\t"+string(os.PathSeparator)+"\t") {
					t.Fatalf("tools was not neutral: %q", row)
				}
			}
		})
	}
}

func TestRunToolPreflight(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name                     string
		missing, noFlags, unsafe bool
		version                  string
		code                     int
	}{
		{name: "tested"}, {name: "untested", version: "99.0.0"},
		{name: "missing", missing: true, code: 3}, {name: "flags", noFlags: true, code: 3}, {name: "unsafe scope", unsafe: true, code: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tools := []string{"npm"}
			if tc.missing {
				tools = nil
			}
			log := fakeTools(t, tools...)
			dir := t.TempDir()
			target := cloneFixture(t, dir, "npm/mixed")
			if tc.noFlags {
				setenv(t, "FAKE_NO_FLAGS", "npm")
				setenv(t, "FAKE_NPM_VERSION", "99.0.0")
			}
			if tc.version != "" {
				setenv(t, "FAKE_NPM_VERSION", tc.version)
			}
			if tc.unsafe {
				put(t, filepath.Join(target, ".npmrc"), []byte("include=dev\n"))
			}
			out := filepath.Join(dir, "out")
			got := expect(t, tc.code, testEnv(), "run", "--target", target, "--out", out)
			data, _ := os.ReadFile(log)
			if tc.code == 3 && strings.Contains(string(data), "audit --json") {
				t.Fatal("audit ran after preflight failure")
			}
			f := findings(t, out)
			if tc.missing || tc.noFlags {
				if !strings.Contains(f.Projects[0].Reason, "docs/audit/install-tools.md") || !strings.Contains(got.stderr, "docs/audit/install-tools.md") {
					t.Fatal("missing install hint")
				}
			}
			if tc.version != "" && !strings.Contains(strings.Join(f.Limits, " "), "untested") {
				t.Fatal("missing untested limit")
			}
		})
	}
}

func TestCLIExitCodes(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	for _, args := range [][]string{
		{"run", "--target", target}, {"run", "--out", "a", "--scope", "bad"},
		{"run", "--out", "a", "--fail-on", "bad"}, {"run", "--out", "a", "--unknown"},
		{"run", "--out", "a", "--ecosystems", ""}, {"run", "--out", "a", "--ecosystems", "not-real"},
		{"run", "--out", "a", "--timeout", "0s"}, {"run", "--out", "a", "--timeout", "never"},
	} {
		expect(t, 2, testEnv(), args...)
	}
	out := filepath.Join(dir, "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
	expect(t, 2, testEnv(), "run", "--target", target, "--out", out)
	expect(t, 3, testEnv(), "run", "--target", t.TempDir(), "--out", filepath.Join(dir, "empty"))
	expect(t, 3, testEnv(), "run", "--target", target, "--ecosystems", "python", "--out", filepath.Join(dir, "excluded"))
}

func TestIndependentNestedProjects(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	npm := cloneFixture(t, target, "npm/mixed")
	data := strings.Replace(string(get(t, filepath.Join(npm, "package.json"))), "{", `{"workspaces":["packages/**"],`, 1)
	put(t, filepath.Join(npm, "package.json"), []byte(data))
	cloneFixture(t, filepath.Join(npm, "independent"), "npm/mixed")
	pnpm := cloneFixture(t, target, "pnpm/vuln-nextjs")
	cloneFixture(t, filepath.Join(pnpm, "independent"), "layouts/monorepo/clients/web")
	out := filepath.Join(dir, "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
	f := findings(t, out)
	if len(f.Projects) != 4 || f.DiscoveryIncomplete {
		t.Fatal("did not recognize independent nested projects")
	}
	for _, p := range f.Projects {
		if p.Status != "audited" {
			t.Fatalf("%s: %s", p.Dir, p.Reason)
		}
	}
}
