package freshness

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/sysenv"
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

// TestPinSourcesPublicLineEnds checks that neither a bare CR nor another option on the line hides a
// source directive from the check.
func TestPinSourcesPublicLineEnds(t *testing.T) {
	for source, want := range map[string]bool{
		"--index-url https://pypi.org/simple\n":                                        true,
		"--index-url https://pypi.org/simple\n--extra-index-url https://x.example/s\n": false,
		"--index-url https://pypi.org/simple\r--extra-index-url https://x.example/s\r": false,
		"flask==1.0\r--find-links ./wheels\r":                                          false,
		"--index-url=https://pypi.org/simple\r--index-url https://x.example/s\r":       false,
		"--index-url https://pypi.org/simple --extra-index-url https://x.example/s\n":  false,
		"-i https://pypi.org/simple\t-r other.txt\n":                                   false,
		"--index-url https://pypi.org/simple # not -r other.txt\n":                     true,
		"flask==1.0\rrequests==2.0\r":                                                  true,
	} {
		if got := PinSourcesPublic([][]byte{[]byte(source)}); got != want {
			t.Errorf("PinSourcesPublic(%q) = %t, want %t", source, got, want)
		}
	}
}

// AC18: Yarn's registry settings hold the project like npm's: .yarnrc.yml with another
// npmRegistryServer or a scope on another host, a .yarnrc registry on another host, a YARN_
// variable naming another registry, and an unreadable .yarnrc.yml. Yarn's own name for the
// public registry is public.
func TestYarnRegistry(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	for _, tc := range []struct {
		name, file, content, env string
		public                   bool
	}{
		{"no settings", "", "", "", true},
		{"berry public", ".yarnrc.yml", "npmRegistryServer: \"https://registry.yarnpkg.com\"\nenableScripts: false\n", "", true},
		{"berry other host", ".yarnrc.yml", "npmRegistryServer: \"https://npm.example.test\"\n", "", false},
		{"berry scope other host", ".yarnrc.yml", "npmScopes:\n  acme:\n    npmRegistryServer: \"https://npm.example.test\"\n", "", false},
		{"berry registries", ".yarnrc.yml", "npmRegistries:\n  \"//npm.example.test\":\n    npmAlwaysAuth: true\n", "", false},
		{"berry unreadable", ".yarnrc.yml", "npmRegistryServer: [\n", "", false},
		{"v1 public", ".yarnrc", "registry \"https://registry.npmjs.org/\"\nlastUpdateCheck 1\n", "", true},
		{"v1 other host", ".yarnrc", "registry \"https://npm.example.test/\"\n", "", false},
		{"v1 scope other host", ".yarnrc", "\"@acme:registry\" \"https://npm.example.test/\"\n", "", false},
		{"env other host", "", "", "https://npm.example.test", false},
		{"env public", "", "", "https://registry.yarnpkg.com", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := t.TempDir()
			if tc.file != "" {
				if err := os.WriteFile(filepath.Join(project, tc.file), []byte(tc.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.env != "" {
				t.Setenv("YARN_NPM_REGISTRY_SERVER", tc.env)
			}
			if got := PublicRegistryFor(sysenv.Vars{}, project, "yarn"); got != tc.public {
				t.Fatalf("PublicRegistryFor = %v, want %v", got, tc.public)
			}
		})
	}
	t.Run("directory in place of .yarnrc.yml", func(t *testing.T) {
		project := t.TempDir()
		if err := os.Mkdir(filepath.Join(project, ".yarnrc.yml"), 0o700); err != nil {
			t.Fatal(err)
		}
		if PublicRegistryFor(sysenv.Vars{}, project, "yarn") {
			t.Fatal("an unreadable .yarnrc.yml is public")
		}
	})
}

// Yarn's settings gate only a Yarn project: an npm or pnpm project beside a home .yarnrc.yml, a
// project .yarnrc and a YARN_ variable that name another host stays public, as before Yarn.
func TestYarnSettingsIgnoredForNPM(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("YARN_NPM_REGISTRY_SERVER", "https://npm.example.test")
	private := []byte("npmRegistryServer: \"https://npm.example.test\"\n")
	if err := os.WriteFile(filepath.Join(home, ".yarnrc.yml"), private, 0o600); err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, ".yarnrc"), []byte("registry \"https://npm.example.test/\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, ecosystem := range []string{"npm", "pnpm"} {
		if !PublicRegistryFor(sysenv.Vars{}, project, ecosystem) {
			t.Errorf("%s project is not public because of Yarn settings", ecosystem)
		}
	}
	if !PublicRegistryDefaults(project) {
		t.Error("PublicRegistryDefaults reads Yarn settings")
	}
	if PublicRegistryFor(sysenv.Vars{}, project, "yarn") {
		t.Error("a Yarn project ignores its settings")
	}
}
