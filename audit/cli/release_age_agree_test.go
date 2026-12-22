package cli

import (
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/run"
)

// TestReleaseAgeGateReaderAgree is the review of PR 101 (rock 3): for every input, when the
// read-only gate accepts a project the declaration reader never answers "unknown" for a
// reason the gate could have seen, and its answer is the one the gate validated.
func TestReleaseAgeGateReaderAgree(t *testing.T) {
	parallel(t)
	home := t.TempDir()
	setenv(t, "HOME", home)
	setenv(t, "XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	for _, tc := range []struct {
		name, tool, file, content string
		// minutes and source are the reader's answer when the gate accepts; accept is the gate.
		accept  bool
		minutes int
		source  string
	}{
		{"npm days", "npm", ".npmrc", "min-release-age=2\n", true, 2880, ".npmrc"},
		{"npm last wins", "npm", ".npmrc", "min-release-age=1\nmin-release-age=3\n", true, 4320, ".npmrc"},
		{"npm quoted value", "npm", ".npmrc", "min-release-age='1'\n", true, 1440, ".npmrc"},
		{"npm CR", "npm", ".npmrc", "registry=https://registry.npmjs.org/\rmin-release-age=30\r", true, 43200, ".npmrc"},
		{"npm CRLF", "npm", ".npmrc", "min-release-age=1\r\n", true, 1440, ".npmrc"},
		{"npm CR unknown key", "npm", ".npmrc", "registry=https://registry.npmjs.org/\rmin-release-age=30\rbefore=2020-01-01\n", false, 0, ""},
		{"npm CR malformed", "npm", ".npmrc", "registry=https://registry.npmjs.org/\rmin-release-age=1e3\r", false, 0, ""},
		{"npm other case", "npm", ".npmrc", "MIN-RELEASE-AGE=3\n", false, 0, ""},
		{"npm tiny", "npm", ".npmrc", "min-release-age=0.0001\n", true, 1, ".npmrc"},
		{"pnpm workspace", "pnpm", "pnpm-workspace.yaml", "minimumReleaseAge: 60 # an hour\n", true, 60, "pnpm-workspace.yaml"},
		{"pnpm quoted value", "pnpm", "pnpm-workspace.yaml", "minimumReleaseAge: \"60\"\n", true, 60, "pnpm-workspace.yaml"},
		{"pnpm comment names the key", "pnpm", "pnpm-workspace.yaml", "packages: # see minimumReleaseAge\n  - '.'\n", true, 1440, "pnpm-11-default"},
		{"pnpm exclude only", "pnpm", "pnpm-workspace.yaml", "minimumReleaseAgeExclude:\n  - zz-a\n", true, 1440, "pnpm-11-default"},
		{"pnpm CR valid", "pnpm", "pnpm-workspace.yaml", "packages:\r  - '.'\rminimumReleaseAge: 60\r", true, 60, "pnpm-workspace.yaml"},
		{"pnpm CR out of range", "pnpm", "pnpm-workspace.yaml", "packages:\r  - '.'\rminimumReleaseAge: 99999999\r", false, 0, ""},
		{"pnpm CR unknown key", "pnpm", "pnpm-workspace.yaml", "packages:\r  - '.'\rpatchedDependencies:\r  zz: x.patch\n", false, 0, ""},
		{"pnpm flow style", "pnpm", "pnpm-workspace.yaml", "{minimumReleaseAge: 60}\n", false, 0, ""},
		{"pnpm quoted key", "pnpm", "pnpm-workspace.yaml", "'minimumReleaseAge': 60\n", false, 0, ""},
		{"pnpm repeated key", "pnpm", "pnpm-workspace.yaml", "minimumReleaseAge: 60\nminimumReleaseAge: 61\n", false, 0, ""},
		{"pnpm empty value", "pnpm", "pnpm-workspace.yaml", "minimumReleaseAge:\n", false, 0, ""},
		{"pnpm 1e3", "pnpm", "pnpm-workspace.yaml", "minimumReleaseAge: 1e3\n", false, 0, ""},
		{"pnpm invalid YAML", "pnpm", "pnpm-workspace.yaml", "packages:\n  - 'a\n", false, 0, ""},
		{"pnpm 10 .npmrc", "pnpm", ".npmrc", "minimum-release-age=60\n", true, 60, ".npmrc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, filepath.Join(dir, tc.file), []byte(tc.content))
			version := "12.2.0"
			if tc.tool == "pnpm" {
				version = "11.25.0"
				if tc.file == ".npmrc" {
					version = "10.20.0"
				}
			}
			accepted := run.ReadOnlyConfigAccepted(tc.tool, dir)
			if accepted != tc.accept {
				t.Fatalf("gate accepted %v, want %v", accepted, tc.accept)
			}
			files := map[string]string{tc.file: tc.content}
			got := readAgeFixture(t, tc.tool, version, files)
			if !accepted {
				return
			}
			if got == nil || got.Source == "unknown" || got.Minutes != tc.minutes || got.Source != tc.source {
				t.Fatalf("gate accepted but the reader recorded %+v, want {%d %s}", got, tc.minutes, tc.source)
			}
		})
	}
}
