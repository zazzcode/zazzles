package run

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

// TestConfigGateAcceptsPlanOverrides checks that a tree carrying the override set the digest
// recommends passes the read-only configuration gate, while every other pnpm setting and any
// unsafe override value is still rejected.
func TestConfigGateAcceptsPlanOverrides(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	for _, tc := range []struct {
		name      string
		manifest  string
		workspace string
		accepted  bool
	}{
		{name: "no settings", manifest: `{"name":"zz-app"}`, accepted: true},
		// A project's own package.json overrides, a dotted and a scoped name included.
		{name: "plain overrides in package.json", manifest: `{"name":"zz-app","pnpm":{"overrides":{"zz-dot.js":"1.2.3","@zz-scope/pkg":"2.0.0"}}}`, accepted: true},
		{name: "the keys pnpm audit --fix writes", accepted: true,
			workspace: "overrides:\n  zz-a@>=1.0.0 <1.6.0: '>=1.6.0'\n  '@zz-scope/a@>=1.0.0 <1.6.0': ^1.6.0\n  zz-b@<=1.5.0: '>=1.5.1'\n"},
		{name: "the same keys in package.json", manifest: `{"pnpm":{"overrides":{"zz-a@>=1.0.0 <1.6.0":">=1.6.0"}}}`, accepted: true},
		{name: "a long key as pnpm 12 writes it", accepted: true,
			workspace: "overrides:\n  ? zz-a@>=1.0.0 <1.6.0 || >=2.0.0 <2.3.4\n  : '>=2.3.4'\n  ? '@zz-scope/a@>=1.0.0 <1.6.0'\n  : ^1.6.0\n  zz-b: 1.0.0\nregistry: https://registry.npmjs.org/\n"},
		{name: "a long key with other text", workspace: "overrides:\n  ? zz-a@>=1.0.0 zz;zz\n  : 1.6.0\n"},
		{name: "a long key with a link", workspace: "overrides:\n  ? zz-a@>=1.0.0 <1.6.0\n  : link:../zz\n"},
		{name: "a long key without a value", workspace: "overrides:\n  ? zz-a@>=1.0.0 <1.6.0\n"},
		{name: "a long key before a plain entry", workspace: "overrides:\n  ? zz-a@>=1.0.0 <1.6.0\n  zz-b: 1.0.0\n"},
		{name: "a long key before another key", workspace: "overrides:\n  ? zz-a@>=1.0.0 <1.6.0\nregistry: https://registry.npmjs.org/\n"},
		{name: "a long key and a value at another indent", workspace: "overrides:\n  ? zz-a@>=1.0.0 <1.6.0\n    : 1.6.0\n"},
		{name: "a value without its long key", workspace: "overrides:\n  : 1.6.0\n"},
		{name: "a block scalar that hides a link", workspace: "overrides:\n  zz-a: >1\n   link: 1.0.0\n"},
		{name: "the same after a long key", workspace: "overrides:\n  ? zz-a\n  : >1\n   link: 1.0.0\n"},
		{name: "a colon without a space continues the value above", workspace: "overrides:\n  zz-a: 1.0.0\n   link:1\n"},
		{name: "the same after a long key and value", workspace: "overrides:\n  ? zz-a\n  : 1.0.0\n   link:1\n"},
		{name: "a literal block header", workspace: "overrides:\n  zz-a: || 1\n"},
		{name: "the same after a long key, literal", workspace: "overrides:\n  ? zz-a\n  : || 1\n"},
		{name: "an unquoted alias as a value", workspace: "overrides:\n  zz-a: *\n"},
		{name: "the same after a long key, alias", workspace: "overrides:\n  ? zz-a\n  : *\n"},
		{name: "an unquoted scoped name", workspace: "overrides:\n  @zz-scope/a: 1.0.0\n"},
		{name: "the same as a long key", workspace: "overrides:\n  ? @zz-scope/a\n  : 1.0.0\n"},
		{name: "the same values and names quoted", accepted: true,
			workspace: "overrides:\n  zz-a: '>1'\n  zz-b: \"|| 1\"\n  zz-c: '*'\n  '@zz-scope/a': 1.0.0\n  ? '@zz-scope/b'\n  : '>1'\n"},
		{name: "every unquoted start of a range pnpm reads as text", accepted: true,
			workspace: "overrides:\n  zz-a: ~1.0.0\n  zz-b: ^1.0.0\n  zz-c: <2\n  zz-d: =1.0.0\n  zz-e: 1.0.0\n"},
		{name: "a no-break space after a long key", workspace: "overrides:\n  ? zz-a\u00a0\n  : 1.0.0\n"},
		{name: "a no-break space before a long key", workspace: "overrides:\n  ? \u00a0zz-a\n  : 1.0.0\n"},
		{name: "a range key with other text", workspace: "overrides:\n  zz-a@>=1.0.0 zz;zz: 1.6.0\n"},
		{name: "plain selectors and ranges", manifest: `{"pnpm":{"overrides":{"zz-a@<1.2.0":"^1.2.0","zz-parent>zz-child":"~3.1.0"}}}`, accepted: true},
		{name: "workspace overrides and release-age exclusions", manifest: `{"name":"zz-app"}`,
			workspace: "packages:\n  - 'apps/*'\noverrides:\n  zz-a: 1.2.3\n  '@zz-scope/pkg': ^2.0.0\n  \"zz-parent>zz-child\": '3.1.0'\nminimumReleaseAgeExclude:\n  - zz-a\n  - '@zz-scope/pkg'\n", accepted: true},
		{name: "another pnpm key", manifest: `{"pnpm":{"overrides":{"zz-a":"1.0.0"},"patchedDependencies":{}}}`},
		{name: "link value", manifest: `{"pnpm":{"overrides":{"zz-a":"link:../zz-a"}}}`},
		{name: "file value", manifest: `{"pnpm":{"overrides":{"zz-a":"file:../zz-a.tgz"}}}`},
		{name: "workspace value", manifest: `{"pnpm":{"overrides":{"zz-a":"workspace:*"}}}`},
		{name: "alias value", manifest: `{"pnpm":{"overrides":{"zz-a":"npm:zz-b@1.0.0"}}}`},
		{name: "URL value", manifest: `{"pnpm":{"overrides":{"zz-a":"https://example.invalid/zz-a.tgz"}}}`},
		{name: "removal value", manifest: `{"pnpm":{"overrides":{"zz-a":"-"}}}`},
		{name: "nested overrides", manifest: `{"pnpm":{"overrides":{"zz-a":{"zz-b":"1.0.0"}}}}`},
		{name: "workspace link override", manifest: `{"name":"zz-app"}`, workspace: "overrides:\n  zz-a: link:../zz-a\n"},
		{name: "workspace anchor", manifest: `{"name":"zz-app"}`, workspace: "overrides: &shared\n  zz-a: 1.0.0\n"},
		{name: "workspace other key", manifest: `{"name":"zz-app"}`, workspace: "patchedDependencies:\n  zz-a: patches/zz-a.patch\n"},
		{name: "workspace exclusion that is not a name", manifest: `{"name":"zz-app"}`, workspace: "minimumReleaseAgeExclude:\n  - ../zz-a\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(tc.manifest), 0o644); err != nil {
				t.Fatal(err)
			}
			if tc.workspace != "" {
				if err := os.WriteFile(filepath.Join(dir, "pnpm-workspace.yaml"), []byte(tc.workspace), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if got := safeProjectConfig("pnpm", dir, dir); got != tc.accepted {
				t.Fatalf("gate accepted %v, want %v", got, tc.accepted)
			}
			_, _, reason := validatedConfig(sysenv.Vars{}, "pnpm", dir, dir, os.Getenv("PATH"), "")
			if (reason == "") != tc.accepted {
				t.Fatalf("validatedConfig reason %q", reason)
			}
		})
	}
	// The user-level pnpm configuration still rejects overrides: only a project's own
	// workspace file carries the plan.
	if workspaceSettings([]byte("overrides:\n  zz-a: 1.0.0\n"), false) == configSafe {
		t.Fatal("user-level pnpm configuration accepted overrides")
	}
}

// TestConfigGateLeavesNPMOverrides: the gate reads override keys for pnpm only. An npm
// overrides key with a range does not refuse the project.
func TestConfigGateLeavesNPMOverrides(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	manifest := `{"overrides":{"zz-a@>=1.0.0 <1.6.0":">=1.6.0"}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if !safeProjectConfig("npm", dir, dir) {
		t.Fatal("the npm gate refused a range key")
	}
}

func TestWorkspaceSettingsGate(t *testing.T) {
	for _, tc := range []struct {
		data string
		ok   bool
	}{
		{"autoInstallPeers: false\n", true},
		{"autoInstallPeers: true\n", true},
		{"autoInstallPeers: 'true'\n", false},
		{"minimumReleaseAgeExclude:\n  - left-pad@1.3.0\n  - '@scope/pkg@1.0.0 || 1.0.1'\n", true},
		{"shamefullyHoist: true\n", false},
		{"minimumReleaseAgeExclude:\n  - left-pad@file:../x\n", false},
	} {
		t.Run(tc.data, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "pnpm-workspace.yaml"), []byte(tc.data), 0o644); err != nil {
				t.Fatal(err)
			}
			if got := safeProjectConfig("pnpm", dir, dir); got != tc.ok {
				t.Fatalf("gate accepted %t, want %t", got, tc.ok)
			}
		})
	}
}

// TestSafeOverride: the gate's override rule holds for every alternative of a range, also those
// after one that matches anything, in a value and in a name@range key.
func TestSafeOverride(t *testing.T) {
	for _, tc := range []struct {
		selector, value string
		safe            bool
	}{
		{"zz-a", "1.0.0", true}, {"zz-a", "* || ^2", true}, {"zz-a", ">=1.0.0 <2 || 1.0 - 1.2", true}, {"zz-a@* || ^2", "1.0.0", true},
		{"zz-p>zz-a", "~1.2", true},
		{"zz-a@>=1.0.0 <1.6.0", ">=1.6.0", true}, {"@zz-scope/a@>=1.0.0 <1.6.0", "^1.6.0", true}, {"zz-a@>1 <2 || >=3.0.0 <3.1.0", "3.1.0", true},
		{"zz-a@<=1.5.0", "1.6.0", true}, {"zz-p@>=1.0.0 <2>zz-a", "1.0.0", true}, {"zz-p>zz-a@>=1.0.0 <1.6.0", "1.6.0", true},
		{"@zz-scope/p@>=1 <2 || >3>@zz-scope/a@>=1.0.0 <1.6.0", "1.6.0", true},
		{"zz-a@>=1.0.0 zz;zz", "1.0.0", false}, {"zz-a@>=1.0.0 <1.6.0 || $(zz)", "1.0.0", false}, {"zz-a@>`zz`", "1.0.0", false},
		{"zz-p>zz-a@>=1 || zz;zz", "1.0.0", false}, {"zz-p@>=1 zz;zz>zz-a", "1.0.0", false}, {"zz-p>zz-q>zz-a", "1.0.0", false},
		{"zz-a@", "1.0.0", false}, {"zz-a@>", "1.0.0", false}, {"zz-p>", "1.0.0", false}, {">zz-a", "1.0.0", false}, {"zz-p >zz-a", "1.0.0", false},
		{"zz-a@npm:zz-b@1", "1.0.0", false}, {"zz-a@>=1.0.0 <1.6.0", "link:../zz", false},
		{"zz-a", "* || zz;zz", false}, {"zz-a", "zz;zz || *", false}, {"zz-a", "0.0.0 || `zz`", false}, {"zz-a", "* || $(zz)", false},
		{"zz-a@* || zz;zz", "1.0.0", false}, {"zz-p@* || zz;zz>zz-a", "1.0.0", false},
	} {
		if got := SafeOverride(tc.selector, tc.value); got != tc.safe {
			t.Errorf("SafeOverride(%q, %q) = %v", tc.selector, tc.value, got)
		}
	}
}
