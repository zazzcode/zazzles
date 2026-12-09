package run

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParseReleaseAge(t *testing.T) {
	for _, tc := range []struct {
		value string
		unit  int
		want  int
		ok    bool
	}{
		{"1", 1440, 1440, true}, {"0", 1440, 0, true}, {"'2'", 1440, 2880, true}, {`"60"`, 1, 60, true},
		{"0.5", 1440, 720, true}, {"1.25", 1, 1, true}, {"3650", 1440, MaxReleaseAgeMinutes, true}, {"5256000", 1, MaxReleaseAgeMinutes, true},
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
		{"pnpm-workspace.yaml", "nested:\n  minimumReleaseAge: 60\n", "minimumReleaseAge", "", true, false},
	} {
		value, found, ok := ReleaseAgeValue(tc.file, []byte(tc.data), tc.key)
		if value != tc.want || found != tc.found || ok != tc.ok {
			t.Errorf("%s %q: %q %v %v, want %q %v %v", tc.file, tc.data, value, found, ok, tc.want, tc.found, tc.ok)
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
			_, _, reason := validatedConfig("pnpm", dir, target, os.Getenv("PATH"))
			if tc.reason == "" && reason != "" || !strings.HasPrefix(reason, tc.reason) {
				t.Fatalf("reason %q, want prefix %q", reason, tc.reason)
			}
		})
	}
}
