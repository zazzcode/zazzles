//go:build unix

package digest

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// The Yarn harness (specification audit/22, D-1 and D-2). It runs only with
// ZAZZLES_YARN_HARNESS=1:
//
//	ZAZZLES_YARN_HARNESS=1 go test -count=1 -run TestYarnHarness -v ./audit/internal/digest/
//	ZAZZLES_YARN_HARNESS=1 ZAZZLES_UPDATE_YARN_CONFIRMATIONS=1 go test -count=1 -run TestYarnHarness ./audit/internal/digest/
//
// ZAZZLES_YARN_HARNESS=canary runs the preconditions and the first canary of each line only.
//
// Every Yarn, Corepack and npm process gets its environment and temporary home from yarnEnv:
// nothing is inherited but PATH, with the shim directory first; every request goes to a local
// stub registry, which refuses any other host. Yarn 1 and Yarn 4 run from a private copy of the
// user's Corepack cache with Corepack's network off; nothing is downloaded. On macOS every
// process also runs under sandbox-exec, which denies network connections other than to the
// loopback address and file writes outside the harness's temporary directory.

const (
	yarnHarnessVar = "ZAZZLES_YARN_HARNESS"
	yarnUpdateVar  = "ZAZZLES_UPDATE_YARN_CONFIRMATIONS"
	canaryRegistry = "https://registry.example.invalid/"
	canaryRequest  = "CONNECT registry.example.invalid:443"
	yarnTimeout    = 5 * time.Minute
)

// yarnTools are the programs the shims start and the Yarn releases they run.
type yarnTools struct {
	corepack, npm, node, sandbox string
	userCache                    string         // the user's Corepack cache, only read
	release                      map[int]string // line to the release folder in the user's cache
	version                      map[int]string // line to the release version
}

// userCorepackCache is COREPACK_HOME when set, else Corepack's default folder.
func userCorepackCache() string {
	if dir := os.Getenv("COREPACK_HOME"); dir != "" {
		return dir
	}
	if dir := os.Getenv("XDG_CACHE_HOME"); dir != "" {
		return filepath.Join(dir, "node", "corepack")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "node", "corepack")
}

// findYarnTools finds the newest cached release of each line and the programs on PATH. It runs
// nothing. A missing line fails the test with its name (AC1, halt condition 3).
func findYarnTools(t *testing.T) yarnTools {
	t.Helper()
	tools := yarnTools{userCache: userCorepackCache(), release: map[int]string{}, version: map[int]string{}}
	entries, _ := os.ReadDir(filepath.Join(tools.userCache, "v1", "yarn"))
	for _, entry := range entries {
		v := entry.Name()
		major, ok := toolMajor(v)
		dir := filepath.Join(tools.userCache, "v1", "yarn", v)
		if _, err := os.Stat(filepath.Join(dir, ".corepack")); err != nil || !ok || !model.IsVersion(v) || !slices.Contains(yarnLines, major) {
			continue
		}
		if tools.version[major] == "" || model.CompareVersions(v, tools.version[major]) > 0 {
			tools.version[major], tools.release[major] = v, dir
		}
	}
	var missing []string
	for _, line := range yarnLines {
		if tools.version[line] == "" {
			missing = append(missing, fmt.Sprintf("Yarn %d: no %d.x release in the Corepack cache", line, line))
		}
	}
	for name, dst := range map[string]*string{"corepack": &tools.corepack, "npm": &tools.npm, "node": &tools.node} {
		found, err := exec.LookPath(name)
		if err != nil {
			missing = append(missing, name+" is not on PATH")
		}
		*dst = found
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		t.Fatalf("HALT (3): %s; nothing is downloaded", strings.Join(missing, "; "))
	}
	if _, err := os.Stat("/usr/bin/sandbox-exec"); err == nil && runtime.GOOS == "darwin" {
		tools.sandbox = "/usr/bin/sandbox-exec"
	}
	return tools
}

// cacheListing lists a folder's files and folders with their sizes, modes and modification
// times, so a change to the user's Corepack cache shows (AC2).
func cacheListing(dir string) string {
	var lines []string
	_ = filepath.WalkDir(dir, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			lines = append(lines, file+" "+err.Error())
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, file)
		lines = append(lines, fmt.Sprintf("%s\t%d\t%v\t%d", rel, info.Size(), info.Mode(), info.ModTime().UnixNano()))
		return nil
	})
	return strings.Join(lines, "\n")
}

// sandboxProfile denies network connections other than to the loopback address and file writes
// outside root.
func sandboxProfile(root string) string {
	return `(version 1)
(allow default)
(deny network-outbound)
(allow network-outbound (remote ip "localhost:*"))
(deny file-write*)
(allow file-write* (subpath "` + root + `") (literal "/dev/null") (literal "/dev/tty") (literal "/dev/dtracehelper") (regex #"^/dev/fd/"))
`
}

// yarnEnv builds the whole environment and the temporary home of every Yarn, Corepack and npm
// process of a line (D-2): the canaries and every case. Nothing is inherited but PATH, and the
// shim directory comes first on it. registry is the line's registry, proxy the stub, which every
// line uses as its proxy.
func yarnEnv(t *testing.T, root string, line int, registry, proxy string, tools yarnTools) (env []string, home string) {
	t.Helper()
	home, err := os.MkdirTemp(root, fmt.Sprintf("home-%d-", line))
	if err != nil {
		t.Fatal(err)
	}
	sub := func(parts ...string) string { return filepath.Join(append([]string{home}, parts...)...) }
	for _, dir := range []string{"tmp", "config", "cache", "data", "state", "yarn-cache", "yarn-global", "bin", "corepack/v1/yarn"} {
		if err := os.MkdirAll(sub(dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Yarn runs from a private copy of the cached release; the user's cache is only read.
	if err := os.CopyFS(sub("corepack", "v1", "yarn", tools.version[line]), os.DirFS(tools.release[line])); err != nil {
		t.Fatal(err)
	}
	prefix := ""
	if tools.sandbox != "" {
		if err := os.WriteFile(sub("sandbox.sb"), []byte(sandboxProfile(root)), 0o644); err != nil {
			t.Fatal(err)
		}
		prefix = tools.sandbox + " -f '" + sub("sandbox.sb") + "' "
	}
	shims := map[string]string{
		"yarn": "exec " + prefix + "'" + tools.corepack + "' yarn@" + tools.version[line] + ` "$@"`,
		"npm":  "exec " + prefix + "'" + tools.npm + `' "$@"`,
	}
	for name, body := range shims {
		if err := os.WriteFile(sub("bin", name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if line == 1 {
		// Yarn 1 reads its registry and proxy from the home .yarnrc; Yarn 4 reads neither file.
		yarnrc := fmt.Sprintf("registry %q\nhttps-proxy %q\nproxy %q\ndisable-self-update-check true\nignore-scripts true\n",
			registry, proxy, proxy)
		if err := os.WriteFile(sub(".yarnrc"), []byte(yarnrc), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	env = []string{
		"PATH=" + sub("bin") + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + sub("config"),
		"XDG_CACHE_HOME=" + sub("cache"),
		"XDG_DATA_HOME=" + sub("data"),
		"XDG_STATE_HOME=" + sub("state"),
		"TMPDIR=" + sub("tmp"),
		"TMP=" + sub("tmp"),
		"TEMP=" + sub("tmp"),
		"CI=true",
		"COREPACK_HOME=" + sub("corepack"),
		"COREPACK_ENABLE_NETWORK=0",
		"COREPACK_ENABLE_DOWNLOAD_PROMPT=0",
		"COREPACK_ENABLE_AUTO_PIN=0",
		"COREPACK_ENABLE_STRICT=0",
		"COREPACK_DEFAULT_TO_LATEST=0",
	}
	env = append(env, npmSettings(t, home, registry, proxy)...)
	env = append(env, "npm_config_proxy="+proxy, "HTTPS_PROXY="+proxy, "npm_config_ignore_scripts=true")
	switch line {
	case 1:
		env = append(env, "YARN_CACHE_FOLDER="+sub("yarn-cache"))
	default:
		env = append(env,
			"YARN_GLOBAL_FOLDER="+sub("yarn-global"),
			"YARN_CACHE_FOLDER="+sub("yarn-cache"),
			"YARN_ENABLE_GLOBAL_CACHE=0",
			"YARN_NPM_REGISTRY_SERVER="+strings.TrimSuffix(registry, "/"),
			"YARN_UNSAFE_HTTP_WHITELIST=127.0.0.1",
			"YARN_HTTPS_PROXY="+proxy,
			"YARN_HTTP_PROXY="+proxy,
			"YARN_ENABLE_SCRIPTS=0",
			"YARN_ENABLE_TELEMETRY=0",
		)
	}
	return env, home
}

// yarnRun is what one command line did.
type yarnRun struct {
	code     int
	timedOut bool
	output   string
}

// runYarnLine runs one command line through sh -c, verbatim, with stdin closed, in its own
// process group, which is killed when the command ends or times out.
func runYarnLine(dir string, env []string, line string) yarnRun {
	ctx, cancel := context.WithTimeout(context.Background(), yarnTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", line)
	cmd.Dir, cmd.Env, cmd.Stdin = dir, env, nil
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 10 * time.Second
	err := cmd.Run()
	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	r := yarnRun{output: out.String(), timedOut: ctx.Err() != nil}
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit):
		r.code = exit.ExitCode()
	default:
		r.code = -1
	}
	return r
}

var (
	yarnCode     = regexp.MustCompile(`\bYN\d{4}\b`)
	anyURL       = regexp.MustCompile(`[a-z]+://[^\s"']+`)
	anyPath      = regexp.MustCompile(`(?:^|[\s"'(=])/[^\s"')]+`)
	errorLine    = regexp.MustCompile(`(?m)^(?:error |Usage Error|Unknown Syntax Error|Internal Error|npm error |Error: ).*$`)
	versionShape = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
)

// scrub removes the scratch directory, the stub's origin, URLs and absolute paths from an error
// line, so a record never names this machine or the stub's port.
func scrub(text, root, origin string) string {
	text = strings.ReplaceAll(text, root, "<scratch>")
	text = strings.ReplaceAll(text, origin, "<stub>")
	text = anyURL.ReplaceAllString(text, "<url>")
	text = anyPath.ReplaceAllStringFunc(text, func(s string) string { return s[:len(s)-len(strings.TrimLeft(s, " \t\"'(="))] + "<path>" })
	if len(text) > 200 {
		text = text[:200]
	}
	return strings.TrimSpace(text)
}

// commandFailures describes a failed command: its exit status, then Yarn 4's error codes or the
// first error line Yarn 1 or npm printed.
func commandFailures(i int, r yarnRun, root, origin string) []string {
	if r.code == 0 && !r.timedOut {
		return nil
	}
	out := []string{fmt.Sprintf("%scommand %d exited with status %d", runFailure, i+1, r.code)}
	if r.timedOut {
		out[0] = fmt.Sprintf("%scommand %d timed out", runFailure, i+1)
	}
	codes := slices.DeleteFunc(slices.Compact(slices.Sorted(slices.Values(yarnCode.FindAllString(r.output, -1)))),
		func(c string) bool { return c == "YN0000" })
	switch {
	case len(codes) > 0:
		out = append(out, runFailure+"error codes "+strings.Join(codes, ", "))
	case errorLine.MatchString(r.output):
		out = append(out, runFailure+scrub(errorLine.FindString(r.output), root, origin))
	}
	return out
}

// foreignHalt names the halt condition the refused requests raise: during a canary only the
// canary's CONNECT may appear and it must; during anything else no request may be refused.
func foreignHalt(foreign []string, canary bool) string {
	others := slices.DeleteFunc(slices.Clone(foreign), func(f string) bool { return canary && f == canaryRequest })
	switch {
	case len(others) > 0:
		return fmt.Sprintf("HALT (2): a request for another host reached the stub: %q", others)
	case canary && !slices.Contains(foreign, canaryRequest):
		return "HALT (1): the canary did not reach the stub as a refused CONNECT to registry.example.invalid"
	}
	return ""
}

// checkAncestors fails when an ancestor of the scratch directory holds a Yarn or npm settings
// file, a package.json or a yarn.lock, or Yarn 1's system files exist (halt condition 4).
func checkAncestors(dir string) error {
	dirs := []string{dir}
	if real, err := filepath.EvalSymlinks(dir); err == nil && real != dir {
		dirs = append(dirs, real)
	}
	for _, d := range dirs {
		for p := filepath.Dir(d); ; p = filepath.Dir(p) {
			for _, name := range []string{".yarnrc", ".yarnrc.yml", ".npmrc", "package.json", "yarn.lock"} {
				if _, err := os.Lstat(filepath.Join(p, name)); err == nil {
					return fmt.Errorf("HALT (4): %s holds %s", p, name)
				}
			}
			if p == filepath.Dir(p) {
				break
			}
		}
	}
	for _, file := range []string{"/etc/yarnrc", "/etc/yarn/config"} {
		if _, err := os.Lstat(file); err == nil {
			return fmt.Errorf("HALT (4): %s exists", file)
		}
	}
	return nil
}

// copyProject copies a fixture's manifests, and its lockfile when lockFrom is set, into a new
// directory under root.
func copyProject(t *testing.T, root, pattern, fixture, manifestsFrom, lockFrom string) string {
	t.Helper()
	dir, err := os.MkdirTemp(root, pattern)
	if err != nil {
		t.Fatal(err)
	}
	files := slices.Clone(yarnFixtures[fixture])
	for _, file := range files {
		dst := filepath.Join(dir, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, read(t, filepath.Join(manifestsFrom, filepath.FromSlash(file))), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if lockFrom != "" {
		if err := os.WriteFile(filepath.Join(dir, "yarn.lock"), read(t, filepath.Join(lockFrom, "yarn.lock")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// yarnLineRun is one line's environment and what was learned about it.
type yarnLineRun struct {
	env                     []string
	yarnVersion             string
	npmVersion              string
	phaseOne                map[string]string // fixture to its phase-one project
	proxied, direct         int
	tunneled                int
	firstCanary, lastCanary string
}

// TestYarnHarness runs every case of the case table on Yarn 1 and Yarn 4 and compares the
// outcome with the committed records, or rewrites them (D-1).
func TestYarnHarness(t *testing.T) {
	mode := os.Getenv(yarnHarnessVar)
	if mode != "1" && mode != "canary" {
		t.Skip("set ZAZZLES_YARN_HARNESS=1 to run Yarn against the local stub registry")
	}
	update := os.Getenv(yarnUpdateVar) == "1"
	tools := findYarnTools(t)
	listing := cacheListing(tools.userCache)
	t.Cleanup(func() {
		after := cacheListing(tools.userCache)
		t.Logf("user Corepack cache: %d entries before, %d after, listing sha256 %x before, %x after", strings.Count(listing, "\n")+1,
			strings.Count(after, "\n")+1, sha256.Sum256([]byte(listing)), sha256.Sum256([]byte(after)))
		if after != listing {
			t.Error("the user's Corepack cache changed")
		}
	})
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := checkAncestors(root); err != nil {
		t.Fatal(err)
	}
	t.Logf("Yarn 1 %s and Yarn 4 %s from the Corepack cache; sandbox %q", tools.version[1], tools.version[4], tools.sandbox)
	stub := newStubRegistry(t)
	for _, p := range yarnPhaseOne {
		stub.publish(p.name, stubRelease{version: p.version, deps: p.deps})
	}
	origin := stub.server.URL
	lines := map[int]*yarnLineRun{}
	for _, line := range yarnLines {
		env, home := yarnEnv(t, root, line, origin+"/", origin, tools)
		lr := &yarnLineRun{env: env, phaseOne: map[string]string{}}
		lines[line] = lr
		scratch := filepath.Join(home, "tmp")
		r := runYarnLine(scratch, env, "yarn --version")
		lr.yarnVersion = lastLine(r.output)
		if r.code != 0 || !strings.HasPrefix(lr.yarnVersion, fmt.Sprint(line)+".") || !versionShape.MatchString(lr.yarnVersion) {
			t.Fatalf("HALT (3): Yarn %d: yarn --version gave %q (status %d)", line, lr.yarnVersion, r.code)
		}
		if halt := foreignHalt(stub.takeForeign(), false); halt != "" {
			t.Fatal(halt)
		}
	}
	nodeVersion := ""
	if out, err := (&exec.Cmd{Path: tools.node, Args: []string{"node", "--version"}, Env: lines[1].env}).Output(); err == nil {
		nodeVersion = strings.TrimPrefix(strings.TrimSpace(string(out)), "v")
	}
	if !t.Run("canary", func(t *testing.T) {
		for _, line := range yarnLines {
			lines[line].firstCanary = yarnCanary(t, root, line, stub, tools)
		}
	}) {
		t.FailNow()
	}
	if mode == "canary" {
		return
	}
	logForms := stubForms(t, stub)
	for _, line := range yarnLines {
		lr := lines[line]
		r := runYarnLine(filepath.Join(root), lr.env, "npm --version")
		lr.npmVersion = lastLine(r.output)
		if r.code != 0 || !versionShape.MatchString(lr.npmVersion) {
			t.Fatalf("Yarn %d: npm --version gave %q (status %d)", line, lr.npmVersion, r.code)
		}
		for _, fixture := range slices.Sorted(maps.Keys(yarnFixtures)) {
			lr.phaseOne[fixture] = yarnPhaseOneProject(t, root, line, fixture, lr.env, stub)
		}
		logForms(fmt.Sprintf("Yarn %d phase one", line))
	}
	for _, p := range yarnPhaseTwo {
		stub.publish(p.name, stubRelease{version: p.version, deps: p.deps})
	}
	today := time.Now().UTC().Format(time.DateOnly)
	var records []yarnRecord
	lockfiles := map[string][]byte{}
	for _, line := range yarnLines {
		lr := lines[line]
		for fixture, dir := range lr.phaseOne {
			lockfiles[beforeLockPath(fixture, line)] = rewriteOrigin(read(t, filepath.Join(dir, "yarn.lock")), origin)
		}
		for _, c := range yarnCases {
			kind, ok := c.kinds[line]
			if !ok {
				continue
			}
			r, after := runYarnCase(t, root, c, kind, line, lines, stub)
			r.YarnVersion, r.NodeVersion, r.Date = lr.yarnVersion, nodeVersion, today
			if slices.ContainsFunc(r.Commands, func(s string) bool { return strings.HasPrefix(s, "npm ") }) {
				r.NPMVersion = lr.npmVersion
			}
			records = append(records, r)
			lockfiles[afterLockPath(c.fixture, line, c.name)] = after
			t.Logf("Yarn %d %s (%s): %s %q delta %v manifest %v", line, c.name, kind, r.Result, r.Failures, r.LockfileDelta, r.ManifestDelta)
		}
		lr.proxied, lr.direct, lr.tunneled = logForms(fmt.Sprintf("Yarn %d cases", line))
		if !t.Run(fmt.Sprintf("last-canary/%d", line), func(t *testing.T) { lr.lastCanary = yarnCanary(t, root, line, stub, tools) }) {
			t.FailNow()
		}
	}
	for _, line := range yarnLines {
		lr := lines[line]
		t.Logf("Yarn %d: first canary %s; last canary %s; own-origin requests of its cases: %d in proxy form, %d plain, %d CONNECTs tunneled",
			line, lr.firstCanary, lr.lastCanary, lr.proxied, lr.direct, lr.tunneled)
		if !yarnTemplateConfirmed(records, line, TemplateInstall) {
			t.Logf("HALT (5): Yarn %d: a template case of the install template failed", line)
		}
	}
	data, err := encodeYarnConfirmations(records)
	if err != nil {
		t.Fatal(err)
	}
	if update {
		writeYarnConfirmations(t, data, lockfiles)
		checkYarnConfirmations(t, yarnCommandsDir, data)
		return
	}
	compareYarnConfirmations(t, records, lockfiles)
}

// stubForms returns a function that logs, for one step, how the stub's own-origin requests
// arrived since the previous call, and returns the counts.
func stubForms(t *testing.T, stub *stubRegistry) func(step string) (proxied, direct, tunneled int) {
	var p0, d0, n0 int
	return func(step string) (int, int, int) {
		p, d, n := stub.forms()
		proxied, direct, tunneled := p-p0, d-d0, n-n0
		t.Logf("%s: own-origin requests: %d in proxy form, %d plain, %d CONNECTs tunneled (tunnel agents so far %q)", step, proxied, direct,
			tunneled, stub.agentsTunneled())
		p0, d0, n0 = p, d, n
		return proxied, direct, tunneled
	}
}

func lastLine(output string) string {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// yarnCanary runs one canary: a scratch project whose registry cannot resolve, with the stub as
// the proxy. Its request must reach the stub as a refused CONNECT, and nothing else may.
func yarnCanary(t *testing.T, root string, line int, stub *stubRegistry, tools yarnTools) string {
	t.Helper()
	if halt := foreignHalt(stub.takeForeign(), false); halt != "" {
		t.Fatal(halt)
	}
	env, _ := yarnEnv(t, root, line, canaryRegistry, stub.server.URL, tools)
	dir, err := os.MkdirTemp(root, fmt.Sprintf("canary-%d-", line))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("{\n  \"name\": \"zz-canary-project\",\n  \"version\": \"1.0.0\",\n  \"private\": true\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "yarn.lock"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	command := map[int]string{1: "yarn add --ignore-scripts 'zz-canary@^1.0.0'", 4: "yarn add --mode=update-lockfile 'zz-canary@^1.0.0'"}[line]
	start := time.Now()
	r := runYarnLine(dir, env, command)
	foreign := stub.takeForeign()
	summary := fmt.Sprintf("status %d after %s, refused %q (agents %q)", r.code, time.Since(start).Round(time.Second), foreign,
		slices.Compact(stub.takeAgents()))
	t.Logf("Yarn %d canary: %s", line, summary)
	if halt := foreignHalt(foreign, true); halt != "" || r.code == 0 {
		t.Fatalf("Yarn %d: %s (canary %s); no further case runs", line, halt, summary)
	}
	return summary
}

// yarnPhaseOneProject writes a fixture's before lockfile with the line's Yarn from the phase-one
// registry (D-3). Its manifests must stay as they were.
func yarnPhaseOneProject(t *testing.T, root string, line int, fixture string, env []string, stub *stubRegistry) string {
	t.Helper()
	dir := copyProject(t, root, fmt.Sprintf("phase1-%d-%s-", line, fixture), fixture, filepath.Join(yarnCommandsDir, fixture), "")
	command := "yarn install --ignore-scripts"
	if line == 4 {
		// Berry finds the project by its lockfile; CI=true would refuse to create one.
		if err := os.WriteFile(filepath.Join(dir, "yarn.lock"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		command = "yarn install --mode=update-lockfile --no-immutable"
	}
	r := runYarnLine(dir, env, command)
	if halt := foreignHalt(stub.takeForeign(), false); halt != "" {
		t.Fatalf("Yarn %d phase one of %s: %s (agents %q)", line, fixture, halt, stub.takeAgents())
	}
	if r.code != 0 {
		t.Fatalf("Yarn %d: phase one of %s failed: %q", line, fixture, commandFailures(0, r, root, stub.server.URL))
	}
	for _, file := range yarnFixtures[fixture] {
		if !bytes.Equal(read(t, filepath.Join(dir, filepath.FromSlash(file))), read(t, filepath.Join(yarnCommandsDir, fixture, filepath.FromSlash(file)))) {
			t.Fatalf("Yarn %d: phase one changed %s/%s", line, fixture, file)
		}
	}
	return dir
}

// runYarnCase runs one case on a fresh copy of its phase-one project and records it. It returns
// the record (without versions and date) and the after lockfile with the stub's origin
// rewritten.
func runYarnCase(t *testing.T, root string, c yarnCase, kind string, line int, lines map[int]*yarnLineRun, stub *stubRegistry) (yarnRecord, []byte) {
	t.Helper()
	origin := stub.server.URL
	base := lines[c.lockLine(line)].phaseOne[c.fixture]
	dir := copyProject(t, root, fmt.Sprintf("case-%d-%s-", line, c.name), c.fixture, base, base)
	manifests := func() map[string][]byte {
		out := map[string][]byte{}
		for _, file := range yarnFixtures[c.fixture] {
			out[file] = read(t, filepath.Join(dir, filepath.FromSlash(file)))
		}
		return out
	}
	beforeManifests, beforeLock := manifests(), read(t, filepath.Join(dir, "yarn.lock"))
	if kind == kindProcedure {
		if err := os.WriteFile(filepath.Join(dir, "yarn.lock"), deleteEntries(beforeLock, c.named...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	failures := []string{}
	for i, command := range c.commands[line] {
		r := runYarnLine(dir, lines[line].env, command)
		if halt := foreignHalt(stub.takeForeign(), false); halt != "" {
			t.Fatalf("Yarn %d %s: %s (agents %q)", line, c.name, halt, stub.takeAgents())
		}
		if f := commandFailures(i, r, root, origin); f != nil {
			failures = append(failures, f...)
			if line == 4 && strings.Contains(r.output, "YN0028") {
				t.Logf("HALT (6) candidate: Yarn 4 %s failed with YN0028 (immutable lockfile)", c.name)
			}
			break
		}
	}
	afterManifests, afterLock := manifests(), read(t, filepath.Join(dir, "yarn.lock"))
	beforeDecls, err := readDecls(beforeManifests)
	if err != nil {
		t.Fatal(err)
	}
	afterDecls, err := readDecls(afterManifests)
	if err != nil {
		t.Fatalf("Yarn %d %s: a manifest is no longer JSON: %v", line, c.name, err)
	}
	moves := diffDecls(beforeDecls, afterDecls)
	for _, file := range yarnFixtures[c.fixture] {
		other, reformatted, err := manifestLayout(beforeManifests[file], afterManifests[file])
		if err != nil {
			t.Fatal(err)
		}
		if other {
			failures = append(failures, runFailure+file+" changed outside its declarations")
		}
		if reformatted {
			moves = append(moves, manifestMove{File: file, Reformatted: true})
		}
	}
	before, after := rewriteOrigin(beforeLock, origin), rewriteOrigin(afterLock, origin)
	rules, delta, err := judgeLockfiles(c, beforeDecls, afterDecls, before, after)
	if err != nil {
		t.Fatalf("Yarn %d %s: %v", line, c.name, err)
	}
	result := resultObserved
	if kind != kindWrongLine {
		failures = append(failures, rules...)
		result = resultConfirmed
		if len(failures) > 0 {
			result = resultFailed
		}
	}
	if moves == nil {
		moves = []manifestMove{}
	}
	return yarnRecord{Tool: "yarn", Line: line, Kind: kind, Template: string(c.template), Case: c.name, Fixture: c.fixture, Member: c.member,
		Commands: c.commands[line], Named: c.named, Target: c.target, Result: result, Failures: failures, LockfileDelta: delta,
		ManifestDelta: moves}, after
}

// writeYarnConfirmations rewrites the records and every recorded lockfile (update mode only).
func writeYarnConfirmations(t *testing.T, data []byte, lockfiles map[string][]byte) {
	t.Helper()
	for fixture := range yarnFixtures {
		for _, line := range yarnLines {
			if err := os.RemoveAll(filepath.Join(yarnCommandsDir, fixture, strconv.Itoa(line))); err != nil {
				t.Fatal(err)
			}
		}
	}
	for rel, lock := range lockfiles {
		file := filepath.Join(yarnCommandsDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, lock, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(yarnCommandsDir, "confirmations.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// compareYarnConfirmations compares a run with the committed records and lockfiles. The date and
// the three version fields are ignored; a version that differs is logged.
func compareYarnConfirmations(t *testing.T, records []yarnRecord, lockfiles map[string][]byte) {
	t.Helper()
	var committed yarnConfirmations
	if err := json.Unmarshal(read(t, filepath.Join(yarnCommandsDir, "confirmations.json")), &committed); err != nil {
		t.Fatal(err)
	}
	index := map[string]yarnRecord{}
	for _, r := range committed.Records {
		index[fmt.Sprintf("Yarn %d %s", r.Line, r.Case)] = r
	}
	for _, fresh := range records {
		id := fmt.Sprintf("Yarn %d %s", fresh.Line, fresh.Case)
		old, ok := index[id]
		if !ok {
			t.Errorf("%s: not in the committed records", id)
			continue
		}
		delete(index, id)
		if fresh.YarnVersion != old.YarnVersion || fresh.NodeVersion != old.NodeVersion || fresh.NPMVersion != old.NPMVersion {
			t.Logf("%s: versions %s/%s/%s, recorded %s/%s/%s", id, fresh.YarnVersion, fresh.NodeVersion, fresh.NPMVersion,
				old.YarnVersion, old.NodeVersion, old.NPMVersion)
		}
		for _, r := range []*yarnRecord{&fresh, &old} {
			r.YarnVersion, r.NodeVersion, r.NPMVersion, r.Date = "", "", "", ""
		}
		if !reflect.DeepEqual(fresh, old) {
			a, _ := json.Marshal(fresh)
			b, _ := json.Marshal(old)
			t.Errorf("%s differs from its record:\n run      %s\n recorded %s", id, a, b)
		}
	}
	for id := range index {
		t.Errorf("%s: recorded but not run", id)
	}
	for rel, lock := range lockfiles {
		if saved, err := os.ReadFile(filepath.Join(yarnCommandsDir, filepath.FromSlash(rel))); err != nil || !bytes.Equal(saved, lock) {
			t.Errorf("%s differs from the recorded lockfile", rel)
		}
	}
}

// TestYarnEnv checks the environment of a harness process without starting one (AC2).
func TestYarnEnv(t *testing.T) {
	root := t.TempDir()
	release := filepath.Join(root, "release")
	if err := os.MkdirAll(release, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(release, ".corepack"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	tools := yarnTools{corepack: "/opt/corepack", npm: "/opt/npm", sandbox: "/usr/bin/sandbox-exec",
		release: map[int]string{1: release, 4: release}, version: map[int]string{1: "1.22.22", 4: "4.19.0"}}
	const proxy = "http://127.0.0.1:9"
	for _, line := range yarnLines {
		env, home := yarnEnv(t, root, line, proxy+"/", proxy, tools)
		vars := map[string]string{}
		for _, kv := range env {
			k, v, _ := strings.Cut(kv, "=")
			if _, dup := vars[k]; dup {
				t.Errorf("Yarn %d: %s set twice", line, k)
			}
			vars[k] = v
		}
		for _, k := range []string{"HOME", "TMPDIR", "TMP", "TEMP", "COREPACK_HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "npm_config_userconfig",
			"npm_config_globalconfig", "npm_config_cache"} {
			if v := vars[k]; v != home && !strings.HasPrefix(v, home+string(filepath.Separator)) {
				t.Errorf("Yarn %d: %s=%q is outside the temporary home", line, k, v)
			}
		}
		for _, k := range []string{"npm_config_https_proxy", "npm_config_proxy", "HTTPS_PROXY"} {
			if vars[k] != proxy {
				t.Errorf("Yarn %d: %s=%q", line, k, vars[k])
			}
		}
		if !strings.HasPrefix(vars["PATH"], filepath.Join(home, "bin")+string(os.PathListSeparator)) {
			t.Errorf("Yarn %d: the shims are not first on PATH", line)
		}
		// Every variable is one yarnEnv sets itself: nothing else is inherited.
		keys := []string{"PATH", "HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "TMPDIR", "TMP", "TEMP", "CI",
			"COREPACK_HOME", "COREPACK_ENABLE_NETWORK", "COREPACK_ENABLE_DOWNLOAD_PROMPT", "COREPACK_ENABLE_AUTO_PIN", "COREPACK_ENABLE_STRICT",
			"COREPACK_DEFAULT_TO_LATEST", "npm_config_userconfig", "npm_config_globalconfig", "npm_config_cache", "npm_config_registry",
			"npm_config_https_proxy", "npm_config_update_notifier", "npm_config_audit", "npm_config_fund", "npm_config_prefer_online",
			"npm_config_manage_package_manager_versions", "npm_config_minimum_release_age", "npm_config_proxy", "HTTPS_PROXY",
			"npm_config_ignore_scripts", "YARN_CACHE_FOLDER"}
		if line == 4 {
			keys = append(keys, "YARN_GLOBAL_FOLDER", "YARN_ENABLE_GLOBAL_CACHE", "YARN_NPM_REGISTRY_SERVER", "YARN_UNSAFE_HTTP_WHITELIST",
				"YARN_HTTPS_PROXY", "YARN_HTTP_PROXY", "YARN_ENABLE_SCRIPTS", "YARN_ENABLE_TELEMETRY")
		}
		if got := slices.Sorted(maps.Keys(vars)); !slices.Equal(got, slices.Sorted(slices.Values(keys))) {
			t.Errorf("Yarn %d: environment variables %q, want %q", line, got, slices.Sorted(slices.Values(keys)))
		}
		want := map[string]string{"CI": "true", "COREPACK_ENABLE_NETWORK": "0", "COREPACK_ENABLE_DOWNLOAD_PROMPT": "0",
			"COREPACK_ENABLE_AUTO_PIN": "0", "COREPACK_ENABLE_STRICT": "0", "COREPACK_DEFAULT_TO_LATEST": "0"}
		if line == 4 {
			berry := map[string]string{"YARN_HTTPS_PROXY": proxy, "YARN_HTTP_PROXY": proxy, "YARN_NPM_REGISTRY_SERVER": proxy,
				"YARN_ENABLE_SCRIPTS": "0", "YARN_ENABLE_TELEMETRY": "0", "YARN_ENABLE_GLOBAL_CACHE": "0"}
			for k, v := range berry {
				want[k] = v
			}
		} else {
			yarnrc := string(read(t, filepath.Join(home, ".yarnrc")))
			for _, setting := range []string{`registry "` + proxy + `/"`, `https-proxy "` + proxy + `"`, `proxy "` + proxy + `"`, "ignore-scripts true"} {
				if !strings.Contains(yarnrc, setting) {
					t.Errorf("Yarn 1: .yarnrc lacks %s", setting)
				}
			}
		}
		for k, v := range want {
			if vars[k] != v {
				t.Errorf("Yarn %d: %s=%q, want %q", line, k, vars[k], v)
			}
		}
		shim := string(read(t, filepath.Join(home, "bin", "yarn")))
		if !strings.Contains(shim, "sandbox-exec -f") || !strings.Contains(shim, "yarn@"+tools.version[line]) {
			t.Errorf("Yarn %d: shim %q", line, shim)
		}
		if _, err := os.Stat(filepath.Join(home, "corepack", "v1", "yarn", tools.version[line], ".corepack")); err != nil {
			t.Errorf("Yarn %d: the release is not in the private Corepack home: %v", line, err)
		}
	}
}

// TestYarnStubRefuses sends the stub a CONNECT and a proxy-form request for another host, and a
// proxy-form request for its own origin: only the last is served, and a refused request outside
// a canary halts the line (AC2).
func TestYarnStubRefuses(t *testing.T) {
	stub := newStubRegistry(t)
	stub.publish("zz-child", stubRelease{version: "1.0.0"})
	send := func(request string) string {
		conn, err := net.Dial("tcp", stub.host())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		_, _ = conn.Write([]byte(request))
		status, _ := bufio.NewReader(conn).ReadString('\n')
		return strings.TrimSpace(status)
	}
	if got := send("CONNECT registry.example.invalid:443 HTTP/1.1\r\nHost: registry.example.invalid:443\r\n\r\n"); !strings.Contains(got, "403") {
		t.Errorf("CONNECT: %s", got)
	}
	if got := send("GET http://registry.example.invalid/zz-child HTTP/1.1\r\nHost: registry.example.invalid\r\nConnection: close\r\n\r\n"); !strings.Contains(got, "403") {
		t.Errorf("proxy-form request for another host: %s", got)
	}
	if got := send("GET " + stub.server.URL + "/zz-child HTTP/1.1\r\nHost: " + stub.host() + "\r\nConnection: close\r\n\r\n"); !strings.Contains(got, "200") {
		t.Errorf("proxy-form request for the stub: %s", got)
	}
	foreign := stub.takeForeign()
	if want := []string{canaryRequest, "GET registry.example.invalid"}; !slices.Equal(foreign, want) {
		t.Errorf("refused %q, want %q", foreign, want)
	}
	if proxied, _, _ := stub.forms(); proxied != 1 {
		t.Errorf("%d own-origin requests in proxy form, want 1", proxied)
	}
	// A CONNECT to the stub's own origin is tunneled back to it.
	conn, err := net.Dial("tcp", stub.host())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	reader := bufio.NewReader(conn)
	_, _ = conn.Write([]byte("CONNECT " + stub.host() + " HTTP/1.1\r\nHost: " + stub.host() + "\r\n\r\n"))
	if status, _ := reader.ReadString('\n'); !strings.Contains(status, "200") {
		t.Fatalf("CONNECT to the stub: %s", status)
	}
	_, _ = reader.ReadString('\n')
	_, _ = conn.Write([]byte("GET /zz-child HTTP/1.1\r\nHost: " + stub.host() + "\r\nConnection: close\r\n\r\n"))
	if status, _ := reader.ReadString('\n'); !strings.Contains(status, "200") {
		t.Errorf("a request through the tunnel: %s", status)
	}
	if _, _, tunneled := stub.forms(); tunneled != 1 || len(stub.takeForeign()) != 0 {
		t.Errorf("%d tunneled CONNECTs, want 1 and nothing refused", tunneled)
	}
	if halt := foreignHalt(foreign, false); !strings.HasPrefix(halt, "HALT (2)") {
		t.Errorf("a refused request in a case: %q", halt)
	}
	if halt := foreignHalt(foreign[:1], true); halt != "" {
		t.Errorf("a canary's CONNECT: %q", halt)
	}
	if halt := foreignHalt(nil, true); !strings.HasPrefix(halt, "HALT (1)") {
		t.Errorf("a canary that reached nothing: %q", halt)
	}
	if halt := foreignHalt(foreign, true); !strings.HasPrefix(halt, "HALT (2)") {
		t.Errorf("a canary with another request: %q", halt)
	}
}
