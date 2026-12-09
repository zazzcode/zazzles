package freshness

import (
	"os"
	"path/filepath"
	"testing"
)

// The parsers treat an npm entry without `resolved` and a pnpm integrity-only entry as copies
// from the configured default registry. This gate is what makes that safe: any configured
// registry other than the public npm registry, including a scope registry, holds the project.
func TestPublicRegistryDefaultsHoldsConfiguredRegistries(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	for _, cases := range []struct {
		name, file, content string
		public              bool
	}{
		{"no registry settings", ".npmrc", "save-exact=true\n", true},
		{"explicit public registry", ".npmrc", "registry=https://registry.npmjs.org/\n", true},
		{"private default registry", ".npmrc", "registry=https://npm.example.test/\n", false},
		{"private scope registry", ".npmrc", "@acme:registry=https://npm.example.test/\n", false},
		{"pnpm workspace registry", "pnpm-workspace.yaml", "packages:\n  - apps/*\nregistry: https://npm.example.test/\n", false},
		{"pnpm workspace without registry", "pnpm-workspace.yaml", "packages:\n  - apps/*\n", true},
	} {
		t.Run(cases.name, func(t *testing.T) {
			project := t.TempDir()
			if err := os.WriteFile(filepath.Join(project, cases.file), []byte(cases.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := PublicRegistryDefaults(project); got != cases.public {
				t.Fatalf("PublicRegistryDefaults = %v, want %v", got, cases.public)
			}
		})
	}
}

// TestRegistrySettingsLineEnds is the review of PR 101: a bare CR ends an .npmrc line, as in
// npm's ini parser, so it cannot hide a registry setting.
func TestRegistrySettingsLineEnds(t *testing.T) {
	for content, public := range map[string]bool{
		"save-exact=true\rregistry=https://npm.example.test/\r":     false,
		"save-exact=true\r@acme:registry=https://npm.example.test/": false,
		"save-exact=true\rregistry=https://registry.npmjs.org/\r\n": true,
	} {
		if got := registrySettingsArePublic(content, false); got != public {
			t.Errorf("%q: public %v, want %v", content, got, public)
		}
	}
}

// TestPinSourcesPublicLineEnds checks a bare CR does not hide a source directive from the check.
func TestPinSourcesPublicLineEnds(t *testing.T) {
	for source, want := range map[string]bool{
		"--index-url https://pypi.org/simple\n":                                        true,
		"--index-url https://pypi.org/simple\n--extra-index-url https://x.example/s\n": false,
		"--index-url https://pypi.org/simple\r--extra-index-url https://x.example/s\r": false,
		"flask==1.0\r--find-links ./wheels\r":                                          false,
		"--index-url=https://pypi.org/simple\r--index-url https://x.example/s\r":       false,
		"flask==1.0\rrequests==2.0\r":                                                  true,
	} {
		if got := PinSourcesPublic([][]byte{[]byte(source)}); got != want {
			t.Errorf("PinSourcesPublic(%q) = %t, want %t", source, got, want)
		}
	}
}
