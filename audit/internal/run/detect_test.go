package run

import (
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The CLI package owns the golden files. Accept its flag in the module-wide test command.
var _ = flag.Bool("update", false, "regenerate audit golden outputs")

func TestDetectProjects(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"web/pnpm-lock.yaml":               "lockfileVersion: 9\nimporters:\n  .: {}\n  'targets/client': {}\npackages:\n",
		"web/pnpm-workspace.yaml":          "packages:\n  - targets/*\n",
		"web/package.json":                 `{"name":"web"}`,
		"web/targets/client/package.json":  `{"dependencies":{"web-only":"1.0.0"}}`,
		"web/targets/client/tsconfig.json": "{}",
		"web/.next/package.json":           `{"type":"commonjs"}`,
		"svc/package.json":                 `{"name":"svc","workspaces":{"packages":["apps/**","!apps/excluded"]}}`,
		"svc/package-lock.json":            "{}",
		"svc/apps/a/package.json":          `{"dependencies":{"abc":"1.0.0"}}`,
		"svc/apps/excluded/package.json":   `{"dependencies":{"abc":"1.0.0"}}`,
		"svc/standalone/package-lock.json": "{}",
		"svc/composer.json":                "{}",
		"npm-array/package.json":           `{"workspaces":["p/*"]}`,
		"npm-array/package-lock.json":      "{}",
		"npm-array/p/lib/package.json":     `{"dependencies":{"abc":"1.0.0"}}`,
		"marker/package.json":              `{"type":"commonjs"}`,
		"yarn/yarn.lock":                   "",
		"bun/bun.lock":                     "",
		"ambiguous/package-lock.json":      "{}",
		"ambiguous/pnpm-lock.yaml":         "",
		"bad/pnpm-lock.yaml":               "importers: bad\n",
		"bad/pnpm-workspace.yaml":          "packages:\n  - p/*\n",
	}
	for _, name := range skippedDirs {
		files[filepath.ToSlash(filepath.Join("ignored", name, "package-lock.json"))] = "{}"
	}
	writeTree(t, root, files)
	if err := os.Symlink(filepath.Join(root, "svc"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	d := Detect(root, "")
	keys := []string{}
	for _, p := range d.Projects {
		keys = append(keys, p.Dir+":"+p.Ecosystem+":"+p.Status)
		switch {
		case p.Dir == "web":
			if p.Language != "TypeScript" || !slices.Equal(p.Workspaces, []string{".", "targets/client"}) {
				t.Errorf("workspace: %+v", p)
			}
		case p.Dir == "svc" && p.Ecosystem == "npm":
			if !slices.Equal(p.Workspaces, []string{".", "apps/a"}) {
				t.Errorf("workspaces: %v", p.Workspaces)
			}
		case p.Dir == "ambiguous":
			if !strings.Contains(p.Reason, "competing Node lockfiles") {
				t.Error(p.Reason)
			}
		}
	}
	want := []string{"ambiguous:npm:failed", "bad:pnpm:failed", "bun:bun:unsupported", "npm-array:npm:",
		"svc:npm:", "svc:php:no_lockfile", "svc/apps/excluded:npm:no_lockfile", "svc/standalone:npm:", "web:pnpm:", "yarn:yarn:"}
	if !slices.Equal(keys, want) || !d.Partial || len(d.Limits) != 2 || !strings.Contains(d.Limits[0], "skipped "+strconv.Itoa(len(skippedDirs)+1)) {
		t.Fatalf("projects=%v partial=%v limits=%v", keys, d.Partial, d.Limits)
	}
}

func TestInstallHints(t *testing.T) {
	for _, tc := range []struct{ tool, goos, want string }{
		{Composer, "darwin", "brew install composer"}, {Composer, "linux", "sudo apt install composer"},
		{Composer, "windows", "https://getcomposer.org/download/"},
		{"npm", "darwin", "brew install node"}, {"npm", "linux", "distribution's nodejs package"},
		{"npm", "windows", "nodejs.org"}, {"pnpm", "darwin", "corepack enable pnpm"},
		{"pnpm", "linux", "corepack enable pnpm"}, {"pnpm", "windows", "npm install -g pnpm"},
		{PipAudit, "darwin", "brew install pip-audit"}, {PipAudit, "linux", "pipx install pip-audit"}, {PipAudit, "windows", "python3 -m pip install pip-audit"},
		{OSVScanner, "darwin", "brew install osv-scanner"}, {OSVScanner, "linux", "https://github.com/google/osv-scanner/releases"},
		{OSVScanner, "windows", "go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v" + TestedOSVScanner},
	} {
		hint := InstallHint(tc.tool, tc.goos)
		if !strings.Contains(hint, tc.want) || !strings.HasSuffix(hint, installGuide) || strings.Contains(hint, "|") {
			t.Errorf("%s/%s: %s", tc.tool, tc.goos, hint)
		}
	}
}

// A claimed workspace member that keeps its own lockfile leaves its owner audited from the
// owner's lockfile, with the member lockfile as a named, unaudited limit; a root without a
// lockfile of its own still fails.
func TestDetectMemberLockfile(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"npm/package.json":               `{"workspaces":["api"]}`,
		"npm/package-lock.json":          "{}",
		"npm/api/package.json":           `{"dependencies":{"abc":"1.0.0"}}`,
		"npm/api/package-lock.json":      "{}",
		"pnpm/package.json":              `{"name":"p"}`,
		"pnpm/pnpm-lock.yaml":            "lockfileVersion: 9\nimporters:\n  .: {}\n  svc: {}\npackages:\n",
		"pnpm/pnpm-workspace.yaml":       "packages:\n  - svc\n",
		"pnpm/svc/package.json":          `{"dependencies":{"abc":"1.0.0"}}`,
		"pnpm/svc/pnpm-lock.yaml":        "lockfileVersion: 9\n",
		"free/package.json":              `{"name":"free"}`,
		"free/package-lock.json":         "{}",
		"free/nested/package.json":       `{"dependencies":{"abc":"1.0.0"}}`,
		"free/nested/package-lock.json":  "{}",
		"unlocked/package.json":          `{"workspaces":["api"]}`,
		"unlocked/api/package.json":      `{"dependencies":{"abc":"1.0.0"}}`,
		"unlocked/api/package-lock.json": "{}",
	}
	writeTree(t, root, files)
	d := Detect(root, "")
	keys := []string{}
	for _, p := range d.Projects {
		keys = append(keys, p.Dir+":"+p.Ecosystem+":"+p.Status)
	}
	// Key: npm and pnpm owners audited with their members; the free nested lock stays its own
	// project; a root without a lockfile whose member keeps one still fails, since the member
	// lockfile is the only resolution. Competing lockfiles stay covered by TestDetectProjects.
	want := []string{"free:npm:", "free/nested:npm:", "npm:npm:", "pnpm:pnpm:", "unlocked:npm:failed"}
	if !slices.Equal(keys, want) {
		t.Fatalf("projects %v, want %v", keys, want)
	}
	for _, p := range d.Projects {
		switch p.Dir {
		case "npm", "pnpm":
			member := map[string]string{"npm": "api", "pnpm": "svc"}[p.Dir]
			if !slices.Equal(p.Workspaces, []string{".", member}) {
				t.Errorf("%s members %v: the member that keeps a lockfile is still a member", p.Dir, p.Workspaces)
			}
		case "unlocked":
			if !strings.Contains(p.Reason, "workspace root has none") {
				t.Errorf("unlocked root reason %q", p.Reason)
			}
		}
	}
	wantLimits := []string{
		"npm (npm): workspace member api keeps its own lockfile api/package-lock.json; it is not audited",
		"pnpm (pnpm): workspace member svc keeps its own lockfile svc/pnpm-lock.yaml; it is not audited",
	}
	var memberLimits []string
	for _, l := range d.Limits {
		if strings.Contains(l, "keeps its own lockfile") {
			memberLimits = append(memberLimits, l)
		}
	}
	if !slices.Equal(memberLimits, wantLimits) {
		t.Errorf("member limits %q, want exactly %q", memberLimits, wantLimits)
	}
	if !d.Partial {
		t.Error("a member lockfile left unaudited must keep the run incomplete")
	}
	// The same excluded locks as structured, target-relative records, in limit order.
	wantLocks := []MemberLock{{Owner: "npm", Member: "npm/api", Path: "npm/api/package-lock.json"},
		{Owner: "pnpm", Member: "pnpm/svc", Path: "pnpm/svc/pnpm-lock.yaml"}}
	if !slices.Equal(d.MemberLocks, wantLocks) {
		t.Errorf("member locks %+v, want %+v", d.MemberLocks, wantLocks)
	}
}

// Bun's binary bun.lockb (Bun before 1.2) marks a Bun project as bun.lock does: unsupported,
// never an npm project without a lockfile. Beside another manager's lockfile it competes; beside
// bun.lock, which a Bun 1.2 migration leaves next to it, it is the same Bun project. A member
// that keeps one is a member lockfile. Its binary content is never parsed.
func TestDetectBunLockb(t *testing.T) {
	root := t.TempDir()
	binary := "\x00\x01invented-binary-lockfile\xff\n"
	writeTree(t, root, map[string]string{
		"alone/package.json":        `{"name":"alone","dependencies":{"abc":"1.0.0"}}`,
		"alone/bun.lockb":           binary,
		"bare/bun.lockb":            binary,
		"npm/package.json":          `{"name":"npm"}`,
		"npm/package-lock.json":     "{}",
		"npm/bun.lockb":             binary,
		"migrated/package.json":     `{"name":"migrated"}`,
		"migrated/bun.lock":         "{}",
		"migrated/bun.lockb":        binary,
		"migrated-yarn/yarn.lock":   "",
		"migrated-yarn/bun.lock":    "{}",
		"migrated-yarn/bun.lockb":   binary,
		"pinned/package.json":       `{"packageManager":"pnpm@9.0.0"}`,
		"pinned/bun.lockb":          binary,
		"bun-pin/package.json":      `{"packageManager":"bun@1.1.0"}`,
		"bun-pin/bun.lock":          "{}",
		"bun-pin/bun.lockb":         binary,
		"owner/package.json":        `{"workspaces":["api"]}`,
		"owner/package-lock.json":   "{}",
		"owner/api/package.json":    `{"dependencies":{"abc":"1.0.0"}}`,
		"owner/api/bun.lockb":       binary,
		"unlocked/package.json":     `{"workspaces":["api"]}`,
		"unlocked/api/package.json": `{"dependencies":{"abc":"1.0.0"}}`,
		"unlocked/api/bun.lockb":    binary,
		"linked/bun.lock":           "{}",
	})
	if err := os.Symlink(filepath.Join(root, "alone", "bun.lockb"), filepath.Join(root, "linked", "bun.lockb")); err != nil {
		t.Fatal(err)
	}
	d := Detect(root, "")
	got := map[string]string{}
	for _, p := range d.Projects {
		got[p.Dir] = p.Ecosystem + "|" + p.Status + "|" + p.Reason
		if p.Lockfile != nil && strings.HasSuffix(p.Lockfile.Path, "bun.lockb") {
			t.Errorf("%s: bun.lockb was taken as an audited lockfile", p.Dir)
		}
	}
	want := map[string]string{
		"alone":         "bun|unsupported|Bun is not supported yet",
		"bare":          "bun|unsupported|Bun is not supported yet",
		"npm":           "npm|failed|competing Node lockfiles: package-lock.json, bun.lockb",
		"migrated":      "bun|unsupported|Bun is not supported yet",
		"migrated-yarn": "yarn|failed|competing Node lockfiles: yarn.lock, bun.lock, bun.lockb",
		"pinned":        "bun|failed|packageManager conflicts with bun.lockb",
		"bun-pin":       "bun|unsupported|Bun is not supported yet",
		"owner":         "npm||",
		"unlocked":      "npm|failed|workspace member has its own Node lockfile and the workspace root has none",
		"linked":        "bun|unsupported|symlinked or nonregular project input",
	}
	for dir, value := range want {
		if got[dir] != value {
			t.Errorf("%s = %q, want %q", dir, got[dir], value)
		}
	}
	if len(got) != len(want) {
		t.Errorf("projects %v, want only %v", got, want)
	}
	limit := "owner (npm): workspace member api keeps its own lockfile api/bun.lockb; it is not audited"
	if !slices.Contains(d.Limits, limit) || !d.Partial {
		t.Errorf("limits %q, want %q", d.Limits, limit)
	}
	if want := []MemberLock{{Owner: "owner", Member: "owner/api", Path: "owner/api/bun.lockb"}}; !slices.Equal(d.MemberLocks, want) {
		t.Errorf("member locks %+v, want %+v", d.MemberLocks, want)
	}
}

// After Audit's pnpm override command a single project has a pnpm-workspace.yaml that holds only
// overrides and no packages list. The file is kept here as pnpm 11.25.0 and 12.23.0 wrote it in
// the template check (commands_integration_test.go, build tag pmintegration): discovery still
// finds one pnpm project whose only member is its root, and the configuration gate accepts it.
// The Agent's intake must read the same tree as a single project (agent/internal/intake).
func TestDetectPnpmOverridesOnlyWorkspaceFile(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"package.json":        `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-parent":"^1.0.0"}}` + "\n",
		"pnpm-lock.yaml":      "lockfileVersion: '9.0'\n\noverrides:\n  '@zz-scope/pkg': 1.0.1\n  zz-child: 2.0.0\n  zz-dot.js: 1.0.1\n\nimporters:\n\n  .:\n    dependencies:\n      zz-parent:\n        specifier: ^1.0.0\n        version: 1.0.0\n",
		"pnpm-workspace.yaml": "overrides:\n  '@zz-scope/pkg': 1.0.1\n  zz-child: 2.0.0\n  zz-dot.js: 1.0.1\n",
	})
	found := Detect(root, "").Projects
	if len(found) != 1 || found[0].Dir != "." || found[0].Ecosystem != "pnpm" || found[0].Status != "" || !slices.Equal(found[0].Workspaces, []string{"."}) {
		t.Fatalf("discovery found %+v, want one pnpm project with only its root", found)
	}
	if !safeProjectConfig("pnpm", root, root) {
		t.Fatal("the configuration gate refused the overrides-only pnpm-workspace.yaml")
	}
}

// writeTree writes files, keyed by slash-separated relative path, under root.
func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, data := range files {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
}
