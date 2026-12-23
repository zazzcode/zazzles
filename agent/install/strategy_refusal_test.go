package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInstallRefusesOtherReferenceDirectories is AC-11 of the strategy cards:
// references/strategies/ and references/ecosystems/ are the only directories
// below references. Another directory, a deeper path, a link or an invalid name is refused, and the
// target is untouched.
func TestInstallRefusesOtherReferenceDirectories(t *testing.T) {
	const refs = "agent/assets/remediate/references"
	for _, tc := range []struct {
		name, want string
		prepare    func(t *testing.T, source string)
	}{
		{"other directory", "references/other", func(t *testing.T, source string) {
			writeFixture(t, source, refs+"/other/card.md", "# Other\n", 0o644)
		}},
		{"deeper path", "references/strategies/deeper", func(t *testing.T, source string) {
			writeFixture(t, source, refs+"/strategies/deeper/card.md", "# Deeper\n", 0o644)
		}},
		{"deeper ecosystem path", "references/ecosystems/deeper", func(t *testing.T, source string) {
			writeFixture(t, source, refs+"/ecosystems/deeper/card.md", "# Deeper\n", 0o644)
		}},
		{"linked ecosystem directory", "references/ecosystems", func(t *testing.T, source string) {
			if err := os.RemoveAll(filepath.Join(source, refs, "ecosystems")); err != nil {
				t.Fatal(err)
			}
			outside := t.TempDir()
			writeFixture(t, outside, "card.md", "# Outside\n", 0o644)
			symlink(t, outside, filepath.Join(source, refs, "ecosystems"))
		}},
		{"linked card", "references/strategies/linked.md", func(t *testing.T, source string) {
			outside := filepath.Join(t.TempDir(), "outside.md")
			if err := os.WriteFile(outside, []byte("# Outside\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			symlink(t, outside, filepath.Join(source, refs, "strategies", "linked.md"))
		}},
		{"linked directory", "references/strategies", func(t *testing.T, source string) {
			if err := os.RemoveAll(filepath.Join(source, refs, "strategies")); err != nil {
				t.Fatal(err)
			}
			outside := t.TempDir()
			writeFixture(t, outside, "card.md", "# Outside\n", 0o644)
			symlink(t, outside, filepath.Join(source, refs, "strategies"))
		}},
		{"invalid name", "references/strategies/Bad Name.md", func(t *testing.T, source string) {
			writeFixture(t, source, refs+"/strategies/Bad Name.md", "# Bad\n", 0o644)
		}},
		{"name without the Markdown extension", "references/strategies/card.txt", func(t *testing.T, source string) {
			writeFixture(t, source, refs+"/strategies/card.txt", "# Text\n", 0o644)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source, target := strategySource(t), fixtureTarget(t)
			tc.prepare(t, source)
			invokeFailure(t, source, target, tc.want, "install", "--detected")
			entries, err := os.ReadDir(target)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 || entries[0].Name() != ".git" {
				t.Fatalf("target changed: %v", entries)
			}
		})
	}
	t.Run("accepted directory", func(t *testing.T) {
		source, target := strategySource(t), fixtureTarget(t)
		invoke(t, source, target, "install", "--detected")
		for _, dir := range []string{skillDir, guidesDir} {
			assertContents(t, target, dir+"/references/strategies/fixture-card.md", "# Fixture card\n")
			assertContents(t, target, dir+"/references/ecosystems/fixture-card.md", "# Fixture card\n")
		}
		invoke(t, source, target, "verify", "--detected")
	})
}

// TestManagedStrategyPaths holds the allowlist itself, so that a saved release
// record that lists a path outside it is refused on read as well.
func TestManagedStrategyPaths(t *testing.T) {
	for _, dir := range []string{skillDir, guidesDir} {
		for name, ok := range map[string]bool{
			"references/strategies/bind-values.md": true,
			"references/strategies/index.md":       true,
			"references/strategies.md":             true,
			"references/strategies/a/b.md":         false,
			"references/strategies/":               false,
			"references/strategies/Bad.md":         false,
			"references/ecosystems/pnpm.md":        true,
			"references/ecosystems/index.md":       true,
			"references/ecosystems/a/b.md":         false,
			"references/ecosystems/":               false,
			"references/ecosystems/../sources.md":  false,
			"ecosystems/pnpm.md":                   false,
			"references/other/card.md":             false,
			"strategies/bind-values.md":            false,
			"references/strategies/../sources.md":  false,
		} {
			_, paired, err := managedFile(dir + "/" + name)
			if (err == nil) != ok {
				t.Errorf("%s/%s accepted = %v, want %v (%v)", dir, name, err == nil, ok, err)
			}
			if ok && !strings.HasSuffix(paired, "/"+name) {
				t.Errorf("%s/%s pairs with %s", dir, name, paired)
			}
		}
	}
	r := &release{Executables: executables(), Files: map[string]fingerprint{}}
	file := fingerprint{Digest: digest([]byte("x")), Mode: 0o644}
	for _, name := range []string{setupPath, skillDir + "/SKILL.md", guidesDir + "/SKILL.md",
		skillDir + "/references/strategies/deeper/card.md", guidesDir + "/references/strategies/deeper/card.md"} {
		r.Files[name] = file
	}
	for _, name := range executables() {
		r.Files[name] = fingerprint{Digest: file.Digest, Mode: 0o700}
	}
	r.ID = r.fileID()
	if err := r.validate(); err == nil || !strings.Contains(err.Error(), "outside the bundle allowlist") {
		t.Fatalf("release with a deeper card path: %v", err)
	}
}

// strategySource is the fixture source with one card in each card directory.
func strategySource(t *testing.T) string {
	t.Helper()
	source := fixtureSource(t)
	writeFixture(t, source, "agent/assets/remediate/references/strategies/fixture-card.md", "# Fixture card\n", 0o644)
	writeFixture(t, source, "agent/assets/remediate/references/ecosystems/fixture-card.md", "# Fixture card\n", 0o644)
	return source
}

func symlink(t *testing.T, oldname, newname string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(newname), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(oldname, newname); err != nil {
		t.Fatal(err)
	}
}
