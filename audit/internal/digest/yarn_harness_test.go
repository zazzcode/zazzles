//go:build unix

package digest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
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
		// Run has reaped the group's leader, so this kill races with the reuse of its pid. POSIX
		// keeps a process-group ID from reuse while any member of the group lives, so the kill
		// reaches only this command's leftovers; once the group is empty it can reach another
		// group only if an unrelated process took the pid in between and made itself a group
		// leader. Killing before the reap would need a wait that leaves the leader unreaped,
		// which os/exec does not offer.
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
// first error line Yarn 1 or npm printed. With always set it gives the exit status of a command
// that succeeded too, as a wrong-line record carries it.
func commandFailures(i int, r yarnRun, root, origin string, always bool) []string {
	if r.code == 0 && !r.timedOut && !always {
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
	home                    string
	yarnVersion             string
	npmVersion              string
	phaseOne                map[string]string // fixture to its phase-one project
	proxied, direct         int
	tunneled                int
	firstCanary, lastCanary string
}

// yarnHarness is one run of the harness: its tools, scratch directory, stub and lines.
type yarnHarness struct {
	tools       yarnTools
	root        string
	stub        *stubRegistry
	lines       map[int]*yarnLineRun
	nodeVersion string
	logForms    func(step string) (proxied, direct, tunneled int)
}

// TestYarnHarness runs every case of the case table on Yarn 1 and Yarn 4 and compares the
// outcome with the committed records, or rewrites them (D-1).
func TestYarnHarness(t *testing.T) {
	mode := os.Getenv(yarnHarnessVar)
	if mode != "1" && mode != "canary" {
		t.Skip("set ZAZZLES_YARN_HARNESS=1 to run Yarn against the local stub registry")
	}
	h := startYarnHarness(t)
	if !t.Run("canary", func(t *testing.T) {
		for _, line := range yarnLines {
			h.lines[line].firstCanary = yarnCanary(t, h.root, line, h.stub, h.tools)
		}
	}) {
		t.FailNow()
	}
	if mode == "canary" {
		return
	}
	h.logForms = stubForms(t, h.stub)
	h.phaseOne(t)
	for _, p := range yarnPhaseTwo {
		h.stub.publish(p.name, stubRelease{version: p.version, deps: p.deps})
	}
	records, lockfiles := h.runCases(t)
	for _, line := range yarnLines {
		lr := h.lines[line]
		t.Logf("Yarn %d: first canary %s; last canary %s; own-origin requests of its cases: %d in proxy form, %d plain, %d CONNECTs tunneled",
			line, lr.firstCanary, lr.lastCanary, lr.proxied, lr.direct, lr.tunneled)
		if !yarnTemplateConfirmed(records, line, TemplateInstall) {
			// The records are still written as measured; the run fails.
			t.Errorf("HALT (5): Yarn %d: a template case of the install template failed", line)
		}
	}
	data, err := encodeYarnConfirmations(records)
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv(yarnUpdateVar) == "1" {
		writeYarnConfirmations(t, data, lockfiles)
		checkYarnConfirmations(t, yarnCommandsDir, data)
		return
	}
	compareYarnConfirmations(t, records, lockfiles)
}

// startYarnHarness checks the preconditions (halt conditions 3 and 4), starts the stub with the
// phase-one registry, builds each line's environment and reads the Yarn and Node versions, every
// process sandboxed. It watches the user's Corepack cache until the test ends (AC2).
func startYarnHarness(t *testing.T) *yarnHarness {
	t.Helper()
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
	h := &yarnHarness{tools: tools, root: root, stub: newStubRegistry(t), lines: map[int]*yarnLineRun{}}
	for _, p := range yarnPhaseOne {
		h.stub.publish(p.name, stubRelease{version: p.version, deps: p.deps})
	}
	origin := h.stub.server.URL
	for _, line := range yarnLines {
		env, home := yarnEnv(t, root, line, origin+"/", origin, tools)
		lr := &yarnLineRun{env: env, home: home, phaseOne: map[string]string{}}
		h.lines[line] = lr
		r := runYarnLine(filepath.Join(home, "tmp"), env, "yarn --version")
		lr.yarnVersion = lastLine(r.output)
		if r.code != 0 || !strings.HasPrefix(lr.yarnVersion, fmt.Sprint(line)+".") || !versionShape.MatchString(lr.yarnVersion) {
			t.Fatalf("HALT (3): Yarn %d: yarn --version gave %q (status %d)", line, lr.yarnVersion, r.code)
		}
		if halt := foreignHalt(h.stub.takeForeign(), false); halt != "" {
			t.Fatal(halt)
		}
	}
	lr := h.lines[yarnLines[0]]
	r := runYarnLine(filepath.Join(lr.home, "tmp"), lr.env, fmt.Sprintf("exec '%s' -f '%s' '%s' --version", tools.sandbox,
		filepath.Join(lr.home, "sandbox.sb"), tools.node))
	h.nodeVersion = strings.TrimPrefix(lastLine(r.output), "v")
	if r.code != 0 || !versionShape.MatchString(h.nodeVersion) {
		t.Fatalf("node --version gave %q (status %d)", h.nodeVersion, r.code)
	}
	return h
}

// phaseOne reads each line's npm version and writes every fixture's before lockfile (D-3).
func (h *yarnHarness) phaseOne(t *testing.T) {
	t.Helper()
	for _, line := range yarnLines {
		lr := h.lines[line]
		r := runYarnLine(filepath.Join(lr.home, "tmp"), lr.env, "npm --version")
		lr.npmVersion = lastLine(r.output)
		if r.code != 0 || !versionShape.MatchString(lr.npmVersion) {
			t.Fatalf("Yarn %d: npm --version gave %q (status %d)", line, lr.npmVersion, r.code)
		}
		for _, fixture := range slices.Sorted(maps.Keys(yarnFixtures)) {
			lr.phaseOne[fixture] = yarnPhaseOneProject(t, h.root, line, fixture, lr.env, h.stub)
		}
		h.logForms(fmt.Sprintf("Yarn %d phase one", line))
	}
}

// runCases runs every case of each line, then the line's last canary, and returns the records
// and the lockfiles to write or compare, by their path under the fixtures.
func (h *yarnHarness) runCases(t *testing.T) ([]yarnRecord, map[string][]byte) {
	t.Helper()
	today := time.Now().UTC().Format(time.DateOnly)
	var records []yarnRecord
	lockfiles := map[string][]byte{}
	for _, line := range yarnLines {
		lr := h.lines[line]
		for fixture, dir := range lr.phaseOne {
			lockfiles[beforeLockPath(fixture, line)] = rewriteOrigin(read(t, filepath.Join(dir, "yarn.lock")), h.stub.server.URL)
		}
		for _, c := range yarnCases {
			kind, ok := c.kinds[line]
			if !ok {
				continue
			}
			r, after := runYarnCase(t, h.root, c, kind, line, h.lines, h.stub)
			r.YarnVersion, r.NodeVersion, r.Date = lr.yarnVersion, h.nodeVersion, today
			if slices.ContainsFunc(r.Commands, func(s string) bool { return strings.HasPrefix(s, "npm ") }) {
				r.NPMVersion = lr.npmVersion
			}
			records = append(records, r)
			lockfiles[afterLockPath(c.fixture, line, c.name)] = after
			t.Logf("Yarn %d %s (%s): %s %q delta %v manifest %v", line, c.name, kind, r.Result, r.Failures, r.LockfileDelta, r.ManifestDelta)
		}
		lr.proxied, lr.direct, lr.tunneled = h.logForms(fmt.Sprintf("Yarn %d cases", line))
		if !t.Run(fmt.Sprintf("last-canary/%d", line), func(t *testing.T) { lr.lastCanary = yarnCanary(t, h.root, line, h.stub, h.tools) }) {
			t.FailNow()
		}
	}
	return records, lockfiles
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
		t.Fatalf("Yarn %d: phase one of %s failed: %q", line, fixture, commandFailures(0, r, root, stub.server.URL, false))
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
		failures = append(failures, commandFailures(i, r, root, origin, kind == kindWrongLine)...)
		if r.code != 0 || r.timedOut {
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

// rewriteOrigin replaces the stub's origin in a v1 lockfile with the public registry's, in
// plain and in URL-encoded form, for every lockfile written to or compared with the records
// (D-3). No Yarn ever runs on a rewritten file.
func rewriteOrigin(lock []byte, origin string) []byte {
	lock = bytes.ReplaceAll(lock, []byte(origin), []byte("https://registry.yarnpkg.com"))
	encoded := strings.NewReplacer(":", "%3A", "/", "%2F").Replace(origin)
	return bytes.ReplaceAll(lock, []byte(encoded), []byte("https%3A%2F%2Fregistry.yarnpkg.com"))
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
