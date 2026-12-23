package intake

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestLockVersionsRetainNestedCopies(t *testing.T) {
	for _, tc := range []struct{ manager, lock string }{
		{"npm", `{"packages":{"":{"name":"project","version":"9"},"node_modules/@scope/p":{"version":"2"},"node_modules/y/node_modules/@scope/p":{"version":"1"},"node_modules/z":{"name":"@scope/p","version":"1"}}}`},
		{"pnpm", "packages:\n  '@scope/p@2': {}\n  '@scope/p@1': {}\n"},
	} {
		v, _, _, err := lockVersions(tc.manager, []byte(tc.lock))
		if err != nil || len(v) != 1 || !slices.Equal(v["@scope/p"], []string{"1", "2"}) {
			t.Fatal(v, err)
		}
	}
}

func TestLockVersionsNameUnreadEntries(t *testing.T) {
	for _, tc := range []struct{ manager, lock string }{
		{"npm", `{"packages":{"node_modules/p":{"version":"1"},"node_modules/y/node_modules/p":{"resolved":"vendor/p","link":true},"node_modules/q":{"version":"1"}}}`},
		{"npm", `{"packages":{"node_modules/p":{"version":"1"},"node_modules/y/node_modules/p":{},"node_modules/q":{"version":"1"}}}`},
		{"pnpm", "packages:\n  p@1: {}\n  'p@git+ssh://git@host/p': {}\n  q@1: {}\n"},
	} {
		v, unread, _, err := lockVersions(tc.manager, []byte(tc.lock))
		if err != nil || !slices.Equal(v["p"], []string{"1"}) || !unread["p"] || unread["q"] {
			t.Fatal(v, unread, err)
		}
	}
}

// Yarn's locked versions come from internal/yarnlock: every registry entry by its real package
// name, so an alias counts under the package it locks, in v1 and in Berry. Entries that are no
// registry copy (a workspace member, a patch) add no version.
func TestLockVersionsYarn(t *testing.T) {
	for _, fixture := range []string{"v1-basic", "berry-basic", "berry-protocols"} {
		t.Run(fixture, func(t *testing.T) {
			v, _, _, err := lockVersions("yarn", fixtureFile(t, filepath.Join(yarnFixtures, fixture, "yarn.lock")))
			if err != nil {
				t.Fatal(err)
			}
			if v["my-ms"] != nil || v[fixture] != nil || len(v["ms"]) == 0 {
				t.Fatalf("versions %v", v)
			}
			if fixture != "berry-protocols" && (!slices.Equal(v["ms"], []string{"2.0.0", "2.1.2"}) || !slices.Equal(v["@types/ms"], []string{"0.7.31"})) {
				t.Fatalf("versions %v", v)
			}
			// A git, file, link or portal entry is no registry copy, and a patch whose base entry
			// is absent locks no version; a patched copy keeps its base's.
			if fixture == "berry-protocols" && (v["is-number"] != nil || v["file-pkg"] != nil || v["link-pkg"] != nil ||
				v["portal-pkg"] != nil || v["left-pad"] != nil || !slices.Equal(v["minimist"], []string{"1.2.5"})) {
				t.Fatalf("versions %v", v)
			}
		})
	}
	if _, _, _, err := lockVersions("yarn", []byte("not a lockfile\n")); err == nil {
		t.Fatal("an unreadable yarn.lock gave versions")
	}
}

// These locks announce or allow a copy that they do not name.
func TestLockVersionsMayMissACopy(t *testing.T) {
	bundled := func(value string) string { return "packages:\n  q@1:\n    bundledDependencies: " + value + "\n" }
	npm := func(entry string) string { return `{"packages":{"node_modules/q":` + entry + `}}` }
	for _, tc := range []struct {
		manager, lock string
		want          bool
	}{
		{"pnpm", bundled("[p]"), true},
		{"pnpm", bundled("true"), true},
		{"pnpm", bundled("{p: 1}"), true},
		{"pnpm", bundled("false"), false},
		{"pnpm", bundled("[]"), false},
		{"pnpm", "settings:\n  excludeLinksFromLockfile: true\npackages:\n  q@1: {}\n", true},
		{"npm", npm(`{"version":"1","resolved":"git+ssh://git@host/q.git#abc"}`), true},
		{"npm", npm(`{"resolved":"git+ssh://git@host/q.git#abc"}`), true},
		{"npm", npm(`{"version":"1","resolved":"file:q-1.tgz"}`), true},
		{"npm", npm(`{"version":"1","resolved":"https://codeload.github.com/acme/q/tar.gz/abc"}`), true},
		{"npm", npm(`{"version":"1","resolved":"https://npm.example.com/q/-/q-1.tgz"}`), false},
		{"npm", npm(`{"version":"1","inBundle":true}`), false},
	} {
		_, unread, _, err := lockVersions(tc.manager, []byte(tc.lock))
		if err != nil || unread[AnyPackage] != tc.want {
			t.Errorf("%s %s: unread %v, %v", tc.manager, tc.lock, unread, err)
		}
	}
}

// npm locks a directory under the name it had then, and pnpm locks no name for a member.
func TestDirectoryPackagesComeFromTheirManifests(t *testing.T) {
	_, _, dirs, err := lockVersions("npm", []byte(`{"packages":{"":{},"node_modules/q":{"resolved":"dist","link":true},"dist":{"name":"q"},"dist/node_modules/p":{"version":"1"}}}`))
	if err != nil || !slices.Equal(dirs, []string{"dist"}) {
		t.Fatal(dirs, err)
	}
	s := &committedSnapshot{objects: map[string]gitTreeObject{}, blobs: map[string]committedBlob{}}
	for dir, manifest := range map[string]string{"app": `{"name":"root"}`, "app/dist": `{"name":"p"}`, "app/unnamed": "{}", "app/broken": "{"} {
		s.objects[dir+"/package.json"] = gitTreeObject{kind: "blob", id: dir}
		s.blobs[dir] = committedBlob{data: []byte(manifest)}
	}
	for dir, want := range map[string][]string{".": nil, "dist": {"p"}, "unnamed": nil, "broken": {AnyPackage}, "absent": {AnyPackage}, "../outside": {AnyPackage}} {
		if got := s.directoryPackages("app", []string{dir}); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", dir, got, want)
		}
	}
}
