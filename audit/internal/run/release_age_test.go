package run

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

func TestParseReleaseAge(t *testing.T) {
	for _, tc := range []struct {
		value string
		unit  int
		want  int
		ok    bool
	}{
		{"1", 1440, 1440, true}, {"0", 1440, 0, true}, {"'2'", 1440, 2880, true}, {`"60"`, 1, 60, true},
		{"0.5", 1440, 720, true}, {"1.25", 1, 1, true}, {"0.0001", 1440, 1, true}, {"0.4", 1, 1, true}, {"0.0", 1, 0, true}, {"3650", 1440, MaxReleaseAgeMinutes, true}, {"5256000", 1, MaxReleaseAgeMinutes, true},
		{"abc", 1440, 0, false}, {"1e3", 1440, 0, false}, {"NaN", 1, 0, false}, {"Inf", 1, 0, false}, {"-1", 1, 0, false},
		{"1.", 1440, 0, false}, {".5", 1440, 0, false}, {"3651", 1440, 0, false}, {"5256001", 1, 0, false}, {"", 1, 0, false},
		{`"60'`, 1, 0, false}, {`""60""`, 1, 0, false}, {"0x10", 1, 0, false}, {"+1", 1, 0, false}, {"1 ", 1, 1, true},
	} {
		got, ok := ParseReleaseAge(tc.value, tc.unit)
		if got != tc.want || ok != tc.ok {
			t.Errorf("ParseReleaseAge(%q, %d) = %d %v, want %d %v", tc.value, tc.unit, got, ok, tc.want, tc.ok)
		}
	}
}

func TestReleaseAgeValue(t *testing.T) {
	for _, tc := range []struct {
		file, data, key, want string
		found, ok             bool
	}{
		{".npmrc", "min-release-age=1\n# min-release-age=9\nmin-release-age = 3\n", "min-release-age", "3", true, true},
		{".npmrc", "registry=https://registry.npmjs.org/\n", "min-release-age", "", false, true},
		{"pnpm-workspace.yaml", "packages:\n  - 'a/*'\nminimumReleaseAge: 60 # an hour\nminimumReleaseAgeExclude:\n  - zz\n", "minimumReleaseAge", "60", true, true},
		{"pnpm-workspace.yaml", "minimumReleaseAge: '60'\n", "minimumReleaseAge", "'60'", true, true},
		{"pnpm-workspace.yaml", "minimumReleaseAge: 1\nminimumReleaseAge: 2\n", "minimumReleaseAge", "", true, false},
		{"pnpm-workspace.yaml", "\"minimumReleaseAge\": 60\n", "minimumReleaseAge", "", true, false},
		{"pnpm-workspace.yaml", "nested:\n  minimumReleaseAge: 60\n", "minimumReleaseAge", "", false, true},
		// Review of PR 101: lines end at runs of CR or LF, as npm's ini parser and YAML split them.
		{".npmrc", "registry=https://registry.npmjs.org/\rmin-release-age=30\rbefore=2020-01-01\n", "min-release-age", "30", true, true},
		{".npmrc", "registry=https://registry.npmjs.org/\r\nmin-release-age=2\r\n", "min-release-age", "2", true, true},
		{"pnpm-workspace.yaml", "packages:\r  - '.'\rminimumReleaseAge: 60\r", "minimumReleaseAge", "60", true, true},
		// A comment or another key naming the key is not the setting.
		{"pnpm-workspace.yaml", "packages: # see minimumReleaseAge\n  - '.'\n", "minimumReleaseAge", "", false, true},
		// npm keys are case-sensitive.
		{".npmrc", "MIN-RELEASE-AGE=3\n", "min-release-age", "", false, true},
		{"pnpm-workspace.yaml", "{minimumReleaseAge: 60}\n", "minimumReleaseAge", "", false, true},
		{"pnpm-workspace.yaml", "'minimumReleaseAge': 60\n", "minimumReleaseAge", "", true, false},
	} {
		value, found, ok := ReleaseAgeValue(tc.file, []byte(tc.data), tc.key)
		if value != tc.want || found != tc.found || ok != tc.ok {
			t.Errorf("%s %q: %q %v %v, want %q %v %v", tc.file, tc.data, value, found, ok, tc.want, tc.found, tc.ok)
		}
	}
	// WorkspaceReleaseAge is the one reading of a pnpm YAML file: the line grammar and the YAML
	// decoder must agree, or the file is unreadable.
	for _, tc := range []struct {
		data    string
		minutes int
		found   bool
		ok      bool
	}{
		{"minimumReleaseAge: 60\n", 60, true, true},
		{"packages:\r  - '.'\rminimumReleaseAge: '90'\r", 90, true, true},
		{"packages: # see minimumReleaseAge\n  - '.'\n", 0, false, true},
		{"{minimumReleaseAge: 60}\n", 0, false, false},
		{"minimumReleaseAge: 60\nminimumReleaseAge: 61\n", 0, false, false},
		{"minimumReleaseAge: 99999999\n", 0, false, false},
		{"minimumReleaseAge:\n", 0, false, false},
		{"minimumReleaseAge: [60]\n", 0, false, false},
		{"packages:\n  - 'a\n", 0, false, false},
	} {
		age, ok := WorkspaceReleaseAge([]byte(tc.data))
		if ok != tc.ok || age.Found != tc.found || age.Minutes != tc.minutes {
			t.Errorf("WorkspaceReleaseAge(%q) = %+v %v", tc.data, age, ok)
		}
	}
	if got := ReleaseAgeDirs("apps/web"); !slices.Equal(got, []string{"apps/web", "apps", "."}) {
		t.Fatalf("dirs %v", got)
	}
	if got := ReleaseAgeDirs("."); !slices.Equal(got, []string{"."}) {
		t.Fatalf("root dirs %v", got)
	}
}

// TestReleaseAgeGateLocations checks the gate on the shared list: the key in an ancestor
// pnpm-workspace.yaml inside the target is validated, and the key above the target fails with
// the scope reason.
func TestReleaseAgeGateLocations(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	write := func(name, content string) {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name, file, content, reason string
	}{
		{name: "ancestor workspace valid", file: "target/pnpm-workspace.yaml", content: "packages:\n  - 'app'\nminimumReleaseAge: 60\n"},
		{name: "ancestor workspace malformed", file: "target/pnpm-workspace.yaml", content: "minimumReleaseAge: 1e3\n", reason: "unsupported package-manager configuration"},
		{name: "ancestor .npmrc valid", file: "target/.npmrc", content: "minimum-release-age=60\n"},
		{name: "ancestor .npmrc malformed", file: "target/.npmrc", content: "minimum-release-age=sixty\n", reason: "unsupported package-manager configuration"},
		{name: ".npmrc above the target", file: ".npmrc", content: "minimum-release-age=60\n", reason: ReleaseAgeScopeUnsupported},
		{name: "npm key above the target", file: ".npmrc", content: "min-release-age=1\n", reason: ReleaseAgeScopeUnsupported},
	} {
		t.Run(tc.name, func(t *testing.T) {
			container := t.TempDir()
			target := filepath.Join(container, "target")
			dir := filepath.Join(target, "app")
			write(filepath.Join(dir, "package.json"), `{"name":"zz-app"}`)
			write(filepath.Join(container, tc.file), tc.content)
			_, _, reason := validatedConfig(sysenv.Vars{}, "pnpm", dir, target, os.Getenv("PATH"), "")
			if tc.reason == "" && reason != "" || !strings.HasPrefix(reason, tc.reason) {
				t.Fatalf("reason %q, want prefix %q", reason, tc.reason)
			}
		})
	}
}

// TestReleaseAgeGateLineEnds is the review of PR 101 (rocks 1 and 2, key case): the gate splits
// .npmrc and pnpm YAML lines as npm and YAML do, so a bare CR hides no key, and a key in
// another case is not the setting.
func TestReleaseAgeGateLineEnds(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	for _, tc := range []struct {
		name, manager, file, content, reason string
	}{
		{name: "CR hides an unknown key", manager: "npm", file: ".npmrc", content: "registry=https://registry.npmjs.org/\rmin-release-age=30\rbefore=2020-01-01\n", reason: unsupportedConfig},
		{name: "same keys on LF lines", manager: "npm", file: ".npmrc", content: "registry=https://registry.npmjs.org/\nmin-release-age=30\nbefore=2020-01-01\n", reason: unsupportedConfig},
		{name: "CR hides a malformed value", manager: "npm", file: ".npmrc", content: "registry=https://registry.npmjs.org/\rmin-release-age=abc\r", reason: unsupportedConfig},
		{name: "CR with a valid value", manager: "npm", file: ".npmrc", content: "registry=https://registry.npmjs.org/\rmin-release-age=30\r\n"},
		{name: "CR in the user .npmrc", manager: "npm", file: "~/.npmrc", content: "registry=https://registry.npmjs.org/\rmin-release-age=1\r", reason: ReleaseAgeScopeUnsupported},
		{name: "key in another case", manager: "npm", file: ".npmrc", content: "MIN-RELEASE-AGE=3\n", reason: unsupportedConfig},
		{name: "CR workspace out of range", manager: "pnpm", file: "pnpm-workspace.yaml", content: "packages:\r  - '.'\rminimumReleaseAge: 99999999\r", reason: unsupportedConfig},
		{name: "CR workspace unknown key", manager: "pnpm", file: "pnpm-workspace.yaml", content: "packages:\r  - '.'\rpatchedDependencies:\r  zz: x.patch\n", reason: unsupportedConfig},
		{name: "CR workspace valid", manager: "pnpm", file: "pnpm-workspace.yaml", content: "packages:\r  - '.'\rminimumReleaseAge: 60\r"},
		{name: "CR user config.yaml", manager: "pnpm", file: "@/config.yaml", content: "saveExact: true\rminimumReleaseAge: 60\r", reason: ReleaseAgeScopeUnsupported},
		{name: "workspace comment names the key", manager: "pnpm", file: "pnpm-workspace.yaml", content: "packages: # see minimumReleaseAge\n  - '.'\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "target")
			name := filepath.Join(dir, tc.file)
			switch {
			case strings.HasPrefix(tc.file, "~/"):
				name = filepath.Join(home, tc.file[2:])
			case strings.HasPrefix(tc.file, "@/"):
				name = filepath.Join(home, ".config", "pnpm", tc.file[2:])
			}
			for file, content := range map[string]string{filepath.Join(dir, "package.json"): `{"name":"zz-app"}`, name: tc.content} {
				if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			t.Cleanup(func() { os.Remove(name) })
			_, _, reason := validatedConfig(sysenv.Vars{}, tc.manager, dir, dir, os.Getenv("PATH"), "")
			if tc.reason == "" && reason != "" || !strings.HasPrefix(reason, tc.reason) {
				t.Fatalf("reason %q, want prefix %q", reason, tc.reason)
			}
		})
	}
}

// TestPNPMWorkspaceMembersLineEnds checks workspace discovery reads CR line ends as YAML does.
func TestPNPMWorkspaceMembersLineEnds(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"apps/web", "apps/api"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, dir, "package.json"), []byte(`{}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, content := range []string{"packages:\n  - 'apps/*'\n", "packages:\r  - 'apps/*'\r", "packages:\r\n  - 'apps/*'\r\n"} {
		file := filepath.Join(root, "pnpm-workspace.yaml")
		if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		members, ok := pnpmManifestMembers(file, ".", []string{".", "apps/api", "apps/web"})
		if !ok || !slices.Equal(members, []string{".", "apps/api", "apps/web"}) {
			t.Errorf("%q: members %v %v", content, members, ok)
		}
	}
}

// AC26: npmMinimalAgeGate in the forms Yarn 4.19.0 accepts, converted to minutes and rounded up;
// the forms Yarn refuses are invalid. A per-scope gate is read beside the top-level one.
func TestYarnReleaseAge(t *testing.T) {
	for _, tc := range []struct {
		value   string
		minutes int
		ok      bool
	}{
		{"3d", 4320, true}, {`"4320"`, 4320, true}, {"4320", 4320, true}, {"'4320'", 4320, true}, {"1.5d", 2160, true},
		{"45s", 1, true}, {"1.5", 2, true}, {"1w", 10080, true}, {"90m", 90, true}, {"2h", 120, true}, {"500ms", 1, true},
		{"0", 0, true}, {"0d", 0, true}, {"0.1h", 6, true}, {"0.00000000001", 1, true}, {"3650d", MaxReleaseAgeMinutes, true},
		{"-1", 0, false}, {"3D", 0, false}, {`"3 days"`, 0, false}, {"3days", 0, false}, {`"1d 2h"`, 0, false},
		{"abc", 0, false}, {"true", 0, false}, {"null", 0, false}, {"3651d", 0, false}, {"1e3", 0, false}, {"[1]", 0, false},
	} {
		gate, ok := YarnReleaseAge([]byte("npmMinimalAgeGate: " + tc.value + "\n"))
		if ok != tc.ok || ok && (!gate.Found || gate.Minutes != tc.minutes) {
			t.Errorf("npmMinimalAgeGate: %s = %+v %v, want %d %v", tc.value, gate, ok, tc.minutes, tc.ok)
		}
	}
	gate, ok := YarnReleaseAge([]byte("npmRegistryServer: \"https://registry.yarnpkg.com\"\n"))
	if !ok || gate.Found || gate.Scoped {
		t.Errorf("no gate: %+v %v", gate, ok)
	}
	gate, ok = YarnReleaseAge([]byte("npmMinimalAgeGate: 1d\nnpmScopes:\n  acme:\n    npmMinimalAgeGate: 3d\n  other:\n    npmAuthToken: x\n"))
	if !ok || !gate.Found || gate.Minutes != 1440 || !gate.Scoped || gate.ScopedMinutes != 4320 {
		t.Errorf("scoped gate: %+v %v", gate, ok)
	}
	gate, ok = YarnReleaseAge([]byte("npmScopes:\n  acme:\n    npmMinimalAgeGate: 2h\n"))
	if !ok || gate.Found || !gate.Scoped || gate.ScopedMinutes != 120 {
		t.Errorf("scoped gate alone: %+v %v", gate, ok)
	}
	// #402: yarnPath is read with the gate, as written; a value that is not text is set but empty.
	for _, tc := range []struct {
		data, path string
		set        bool
	}{
		{"yarnPath: .yarn/releases/yarn-4.19.0.cjs\n", ".yarn/releases/yarn-4.19.0.cjs", true},
		{"yarnPath: \".yarn/releases/yarn-4.14.0.cjs\"\n", ".yarn/releases/yarn-4.14.0.cjs", true},
		{"yarnPath: [1]\n", "", true},
		{"yarnPath: 4\n", "", true},
		{"enableTelemetry: false\n", "", false},
	} {
		gate, ok := YarnReleaseAge([]byte(tc.data))
		if !ok || gate.YarnPath != tc.path || gate.YarnPathSet != tc.set || gate.Found {
			t.Errorf("%q: %+v %v, want yarnPath %q set %v", tc.data, gate, ok, tc.path, tc.set)
		}
	}
	// An empty file sets nothing; a second document makes the file invalid, as Yarn refuses it.
	if gate, ok := YarnReleaseAge(nil); !ok || gate.Found || gate.Scoped {
		t.Errorf("empty file: %+v %v", gate, ok)
	}
	for _, data := range []string{"npmScopes:\n  acme:\n    npmMinimalAgeGate: 3D\n", "npmMinimalAgeGate: [\n", "npmMinimalAgeGate: 1d\nnpmMinimalAgeGate: 2d\n",
		"npmMinimalAgeGate: 1d\n---\nnpmMinimalAgeGate: 2d\n", "enableTelemetry: false\n---\n"} {
		if _, ok := YarnReleaseAge([]byte(data)); ok {
			t.Errorf("%q was read", data)
		}
	}
}

// #402: Yarn's default release age applies from 4.15.0. Only an exact version is read: a range
// or a partial version is not known. A prerelease is read when its base is past 4.15 (review
// r1); a prerelease of 4.15.0 or earlier is not known.
func TestYarnDefaultGate(t *testing.T) {
	for _, tc := range []struct {
		version        string
		applies, known bool
	}{
		{"4.15.0", true, true}, {"4.19.0", true, true}, {"5.0.0", true, true}, {"4.14.9", false, true}, {"4.10.0", false, true},
		{"3.8.7", false, true}, {"1.22.22", false, true}, {"4.15.0-rc.1", false, false},
		{"4.15.1-rc.1", false, false}, {"4.14.0-rc.1", false, false}, {"4.16.0-rc.1", true, true}, {"5.0.0-rc.1", true, true}, {"4.16.0-", false, false}, {"4", false, false}, {"4.15", false, false},
		{"^4.15.0", false, false}, {"", false, false}, {"v4.19.0", false, false}, {"4.19.0.1", false, false},
	} {
		applies, known := YarnDefaultGate(tc.version)
		if applies != tc.applies || known != tc.known {
			t.Errorf("%q: %v %v, want %v %v", tc.version, applies, known, tc.applies, tc.known)
		}
	}
}
