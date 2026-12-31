package run

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/sysenv"
	"github.com/zazzcode/zazzles/internal/testprogram"
)

func yarnFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "yarn", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// AC4: a yarn.lock makes a yarn project read by OSV-Scanner; .yarnrc.yml or a yarn@ pin without
// a lockfile is no_lockfile with the hint; competing lockfiles and another manager's pin fail
// as before, and bun.lock stays unsupported. Only a regular .yarnrc.yml marks a project.
func TestDetectYarn(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"v1/package.json":                    `{"name":"v1","dependencies":{"a":"1.0.0"}}`,
		"v1/yarn.lock":                       string(yarnFixture(t, "v1-basic/yarn.lock")),
		"rc/.yarnrc.yml":                     "enableScripts: false\n",
		"pinned/package.json":                `{"name":"pinned","packageManager":"yarn@4.19.0","dependencies":{"a":"1.0.0"}}`,
		"both/package.json":                  `{"name":"both"}`,
		"both/yarn.lock":                     "",
		"both/pnpm-lock.yaml":                "lockfileVersion: 9\n",
		"conflict/package.json":              `{"packageManager":"pnpm@9.0.0"}`,
		"conflict/yarn.lock":                 "",
		"bun/bun.lock":                       "",
		"berry/package.json":                 `{"name":"berry"}`,
		"berry/yarn.lock":                    string(yarnFixture(t, "berry-workspaces/yarn.lock")),
		"berry/packages/a/x.txt":             "",
		"workspaces/package.json":            `{"name":"w","workspaces":["packages/*"]}`,
		"workspaces/yarn.lock":               string(yarnFixture(t, "v1-workspaces/yarn.lock")),
		"workspaces/packages/a/package.json": `{"name":"@ws/a","dependencies":{"@ws/b":"1.0.0"}}`,
		"workspaces/packages/b/package.json": `{"name":"@ws/b"}`,
		"workspaces/packages/b/yarn.lock":    string(yarnFixture(t, "v1-workspaces/packages/b/yarn.lock")),
	})
	// A .yarnrc.yml that is a directory or a link is no Yarn marker.
	writeTree(t, root, map[string]string{"rcdir/.yarnrc.yml/x": ""})
	if err := os.MkdirAll(filepath.Join(root, "rclink"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "rc", ".yarnrc.yml"), filepath.Join(root, "rclink", ".yarnrc.yml")); err != nil {
		t.Fatal(err)
	}
	d := Detect(root, "")
	got := map[string]string{}
	for _, p := range d.Projects {
		got[p.Dir+":"+p.Ecosystem] = p.Status + "|" + p.Tool.Name + "|" + p.Reason
		if p.Ecosystem == "yarn" && p.Status == "" &&
			(p.Lockfile == nil || p.Lockfile.Path != filepath.ToSlash(filepath.Join(p.Dir, "yarn.lock"))) {
			t.Errorf("%s lockfile %+v", p.Dir, p.Lockfile)
		}
		switch p.Dir {
		case "berry":
			if want := []string{".", "packages/a", "packages/a/sub", "packages/b"}; !slices.Equal(p.Workspaces, want) {
				t.Errorf("berry members %v, want %v", p.Workspaces, want)
			}
		case "workspaces":
			if want := []string{".", "packages/a", "packages/b"}; !slices.Equal(p.Workspaces, want) {
				t.Errorf("v1 members %v, want %v", p.Workspaces, want)
			}
		}
	}
	hint := "missing yarn.lock; in a trusted checkout run yarn install --mode=update-lockfile (Yarn 2 or later) or yarn install --ignore-scripts (Yarn 1); see " + installGuide
	want := map[string]string{
		"v1:yarn":         "|osv-scanner|",
		"rc:yarn":         "no_lockfile|osv-scanner|" + hint,
		"pinned:yarn":     "no_lockfile|osv-scanner|" + hint,
		"both:pnpm":       "failed|pnpm|competing Node lockfiles: pnpm-lock.yaml, yarn.lock",
		"conflict:yarn":   "failed|osv-scanner|packageManager conflicts with yarn.lock",
		"bun:bun":         "unsupported||Bun is not supported yet",
		"berry:yarn":      "|osv-scanner|",
		"workspaces:yarn": "|osv-scanner|",
	}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("%s = %q, want %q", key, got[key], value)
		}
	}
	if len(got) != len(want) {
		t.Errorf("projects %v", got)
	}
	if len(d.MemberLocks) != 1 || d.MemberLocks[0].Path != "workspaces/packages/b/yarn.lock" ||
		!slices.ContainsFunc(d.Limits, func(l string) bool { return strings.Contains(l, "workspace member packages/b keeps its own lockfile") }) {
		t.Errorf("member lockfile: %+v %v", d.MemberLocks, d.Limits)
	}
}

// A Berry lockfile without its root workspace entry cannot establish membership; an unreadable
// lockfile leaves the root alone for the run to fail.
func TestYarnMembersFailClosed(t *testing.T) {
	root := t.TempDir()
	noRoot := strings.Replace(string(yarnFixture(t, "berry-workspaces/yarn.lock")), "berry-workspaces@workspace:.", "berry-workspaces@workspace:other", 2)
	writeTree(t, root, map[string]string{
		"noroot/package.json":  `{"name":"x"}`,
		"noroot/yarn.lock":     noRoot,
		"broken/package.json":  `{"name":"y","workspaces":["p/*"]}`,
		"broken/yarn.lock":     "<<<<<<< HEAD\n",
		"badglob/package.json": `{"name":"z","workspaces":["p/[a]"]}`,
		"badglob/yarn.lock":    string(yarnFixture(t, "v1-basic/yarn.lock")),
	})
	for _, p := range Detect(root, "").Projects {
		switch p.Dir {
		case "noroot", "badglob":
			if p.Status != "failed" || p.Reason != errWorkspaceMembership.Error() {
				t.Errorf("%s: %+v", p.Dir, p)
			}
		case "broken":
			if p.Status != "" || !slices.Equal(p.Workspaces, []string{"."}) {
				t.Errorf("broken: %+v", p)
			}
		}
	}
}

func TestPrepareYarn(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"ok/yarn.lock": string(yarnFixture(t, "v1-basic/yarn.lock")),
		"ok/osv-scanner.toml": "# config\n", "bad/yarn.lock": "not a lockfile\n"})
	if err := os.Symlink(filepath.Join(dir, "ok", "yarn.lock"), filepath.Join(dir, "link.lock")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "linked"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "ok", "yarn.lock"), filepath.Join(dir, "linked", "yarn.lock")); err != nil {
		t.Fatal(err)
	}
	ok := PrepareYarn(filepath.Join(dir, "ok"))
	if !ok.Scannable() || string(ok.Config) != "# config\n" || len(ok.Lock) == 0 {
		t.Errorf("ok: %+v", ok)
	}
	bad := PrepareYarn(filepath.Join(dir, "bad"))
	if bad.Scannable() || bad.Status != "" || string(bad.Lock) != "not a lockfile\n" {
		t.Errorf("unreadable format: %+v", bad)
	}
	if linked := PrepareYarn(filepath.Join(dir, "linked")); linked.Status != "failed" || linked.Lock != nil {
		t.Errorf("symlink: %+v", linked)
	}
	if got := AuditYarn(context.Background(), CheckedTool{}, ok); got.Reason != "unsupported Yarn audit invocation" {
		t.Errorf("unchecked tool ran: %+v", got)
	}
}

// AC10, run half: the Yarn check requires --all-packages and the Python check does not; a
// Python-checked tool never runs a Yarn snapshot, and a Yarn-checked one never runs a Python
// lockfile.
func TestOSVScannerCheckByEcosystem(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	script := "#!/bin/sh\ncase \"$*\" in\n  --version) echo 'osv-scanner version: 2.7.1' ;;\n" +
		"  'scan source --help') echo '--lockfile --format --no-resolve' ;;\n  *) exit 9 ;;\nesac\n"
	testprogram.Write(t, filepath.Join(bin, OSVScanner), []byte(script))
	dir := t.TempDir()
	python := CheckPythonTool(context.Background(), sysenv.Vars{}, OSVScanner, "", dir, 10*time.Second)
	yarn := CheckYarnTool(context.Background(), sysenv.Vars{}, "", dir, 10*time.Second)
	if !python.Supports() {
		t.Fatalf("python check: %+v", python)
	}
	if yarn.Supports() || !strings.Contains(yarn.Reason, "osv-scanner audit flag support is unverified") {
		t.Fatalf("yarn check without --all-packages: %+v", yarn)
	}
	writeTree(t, dir, map[string]string{"yarn.lock": string(yarnFixture(t, "v1-basic/yarn.lock")), "uv.lock": "version = 1\n"})
	if got := AuditYarn(context.Background(), python, PrepareYarn(dir)); got.Reason != "unsupported Yarn audit invocation" {
		t.Errorf("python-checked tool ran a Yarn snapshot: %+v", got)
	}
	if got := CheckTool(context.Background(), sysenv.Vars{}, OSVScanner, "", dir, "", 10*time.Second); got.Reason != "unsupported audit tool" || got.Path != "" {
		t.Errorf("OSV-Scanner was checked without an ecosystem: %+v", got)
	}
	yarn.HasFlags, yarn.Reason = true, ""
	if got := AuditPython(context.Background(), yarn, PreparePython(dir, "uv.lock")); got.Reason != "unsupported Python audit invocation" {
		t.Errorf("yarn-checked tool ran a Python lockfile: %+v", got)
	}
}

// A Yarn invocation's failure reasons name Yarn; Python's keep their words.
func TestYarnScratchWording(t *testing.T) {
	parent, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"yarn.lock": string(yarnFixture(t, "v1-basic/yarn.lock")), "uv.lock": "version = 1\n"})
	yarn := CheckedTool{name: OSVScanner, ecosystem: "yarn", target: parent, HasFlags: true}
	if got := AuditYarn(context.Background(), yarn, PrepareYarn(dir)); got.Reason != "Yarn audit scratch directory must be outside the target" {
		t.Errorf("yarn: %q", got.Reason)
	}
	python := CheckedTool{name: OSVScanner, ecosystem: "python", target: parent, HasFlags: true}
	if got := AuditPython(context.Background(), python, PreparePython(dir, "uv.lock")); got.Reason != "Python audit scratch directory must be outside the target" {
		t.Errorf("python: %q", got.Reason)
	}
}
