package intake

import (
	"path"
	"path/filepath"
	"strings"
	"testing"
)

func TestPnpmLockSelectors(t *testing.T) {
	const lock = `lockfileVersion: '9.0'
importers:
  .:
    dependencies:
      root-lib: {specifier: ^1, version: 1.2.3}
  workspace/a:
    devDependencies:
      member-lib: {specifier: ~2, version: 2.0.0}
    optionalDependencies:
      optional-lib: {specifier: 3, version: 3.0.0}
`
	manifests := map[string][]byte{
		".":           []byte(`{"dependencies":{"root-lib":"^1"}}`),
		"workspace/a": []byte(`{"devDependencies":{"member-lib":"~2"},"optionalDependencies":{"optional-lib":"3"}}`),
	}
	for _, tc := range []struct {
		name, from, to, want string
	}{
		{"matched v9 importers", "", "", ""},
		{"absent member dev dependency", "      member-lib: {specifier: ~2, version: 2.0.0}\n", "", "member-lib"},
		{"stale optional selector", "specifier: 3", "specifier: 2", "optional-lib"},
		{"unresolved importer selector", "{specifier: ^1, version: 1.2.3}", "{specifier: ^1}", "root-lib"},
		{"legacy unsupported format", "'9.0'", "'5.4'", "unsupported pnpm lockfile"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var data = lock
			if tc.from != "" {
				data = strings.Replace(data, tc.from, tc.to, 1)
			}
			err := verifyLockedSelectors("pnpm", []byte(data), manifests)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

// Yarn selectors reconcile through internal/yarnlock: every declared selector of every member
// resolves to a lockfile key (v1 may resolve one to a member), and in Berry, which records each
// member's declarations in its workspace entry, that entry declares the same names and ranges
// (Yarn adds the default npm: protocol). v1 records no member declarations, so a declaration
// removed from a v1 manifest is not seen.
func TestYarnLockSelectors(t *testing.T) {
	fixture := func(name, file string) string {
		return string(fixtureFile(t, filepath.Join(yarnFixtures, name, file)))
	}
	for _, tc := range []struct {
		name, fixture, file, from, to, want string
	}{
		{"v1 matched", "v1-basic", "", "", "", ""},
		{"berry matched", "berry-basic", "", "", "", ""},
		{"berry protocols matched", "berry-protocols", "", "", "", ""},
		{"v1 members matched", "v1-workspaces", "", "", "", ""},
		{"berry members matched", "berry-workspaces", "", "", "", ""},
		{"v1 declaration not locked", "v1-basic", "package.json", `"jsonfile": "6.1.0"`, `"jsonfile": "6.2.0"`, `"jsonfile"`},
		{"berry declaration not locked", "berry-basic", "package.json", `"jsonfile": "6.1.0"`, `"jsonfile": "6.2.0"`, `"jsonfile"`},
		{"berry range changed", "berry-basic", "package.json", `"once": "^1.4.0"`, `"once": "^1.3.0"`, `"once"`},
		{"berry dev declaration removed", "berry-basic", "package.json", `"inherits": "2.0.3",`, "", `"inherits"`},
		{"berry member declaration not locked", "berry-workspaces", "packages/b/package.json", `"1.2.5"`, `"1.2.6"`, "packages/b"},
		{"v1 declaration removed", "v1-basic", "package.json", `"inherits": "2.0.3",`, "", ""},
		{"unreadable lockfile", "v1-basic", "yarn.lock", "# yarn lockfile v1", "# yarn lockfile v9", "yarn.lock could not be read"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lock := fixture(tc.fixture, "yarn.lock")
			manifests := map[string][]byte{}
			members := []string{"."}
			switch tc.fixture {
			case "v1-workspaces":
				members = append(members, "packages/a", "packages/b")
			case "berry-workspaces":
				members = append(members, "packages/a", "packages/a/sub", "packages/b")
			}
			for _, member := range members {
				manifests[member] = []byte(fixture(tc.fixture, path.Join(member, "package.json")))
			}
			if tc.file == "yarn.lock" {
				lock = strings.Replace(lock, tc.from, tc.to, 1)
			} else if tc.file != "" {
				member := path.Dir(tc.file)
				edited := strings.Replace(string(manifests[member]), tc.from, tc.to, 1)
				if edited == string(manifests[member]) {
					t.Fatalf("%s has no %q", tc.file, tc.from)
				}
				manifests[member] = []byte(edited)
			}
			err := verifyLockedSelectors("yarn", []byte(lock), manifests)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

// Berry keys a package a root resolutions entry pins by the resolution's value, so the root
// manifest's resolutions are read as Audit's capture reads them (internal/yarnlock): a direct
// declaration pinned that way binds, and the workspace entry still catches real drift. When the
// project's .yarnrc.yml changes defaultProtocol, a failure names that cause.
func TestYarnLockSelectorsSettings(t *testing.T) {
	lock := string(fixtureFile(t, filepath.Join(yarnFixtures, "berry-resolutions", "yarn.lock")))
	manifest := string(fixtureFile(t, filepath.Join(yarnFixtures, "berry-resolutions", "package.json")))
	edit := func(t *testing.T, body, from, to string) string {
		t.Helper()
		edited := strings.Replace(body, from, to, 1)
		if edited == body {
			t.Fatalf("no %q", from)
		}
		return edited
	}
	// Undo the fixture's deliberate drift and declare the pinned ms directly.
	pinned := edit(t, manifest, `"is-number": "^7.0.0"`, `"ms": "2.1.2", "node-fetch": "2.6.0"`)
	pinnedLock := edit(t, lock, "    mkdirp: \"npm:0.5.1\"\n", "    mkdirp: \"npm:0.5.1\"\n    ms: \"npm:2.1.2\"\n")
	basic := string(fixtureFile(t, filepath.Join(yarnFixtures, "berry-basic", "yarn.lock")))
	basicManifest := fixtureFile(t, filepath.Join(yarnFixtures, "berry-basic", "package.json"))
	for _, tc := range []struct {
		name, lock, manifest, settings, want string
	}{
		{"resolution pins a direct dependency", pinnedLock, pinned, "", ""},
		{"fixture drift is refused", lock, manifest, "", `"is-number"`},
		{"pinned but not in the workspace entry", lock, pinned, "", `"ms"`},
		{"resolution removed", pinnedLock, edit(t, pinned, `"ms": "2.1.3",`, ""), "", `"ms"`},
		{"settings without defaultProtocol", basic, string(basicManifest), "nodeLinker: node-modules\n", ""},
		{"default protocol npm", basic, string(basicManifest), "defaultProtocol: \"npm:\"\n", ""},
		{"default protocol changed", basic, string(basicManifest), "defaultProtocol: \"custom:\"\n", "defaultProtocol"},
		{"default protocol unreadable", basic, string(basicManifest), "defaultProtocol: [\n", "defaultProtocol"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var settings []byte
			if tc.settings != "" {
				settings = []byte(tc.settings)
			}
			err := verifySelectors("yarn", []byte(tc.lock), map[string][]byte{".": []byte(tc.manifest)}, settings)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}
