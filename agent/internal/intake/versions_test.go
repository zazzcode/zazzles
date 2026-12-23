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
		v, _, err := lockVersions(tc.manager, []byte(tc.lock))
		if err != nil || len(v) != 1 || !slices.Equal(v["@scope/p"], []string{"1", "2"}) {
			t.Fatal(v, err)
		}
	}
}

func TestLockVersionsNameUnreadEntries(t *testing.T) {
	for _, tc := range []struct{ manager, lock string }{
		{"npm", `{"packages":{"node_modules/p":{"version":"1"},"node_modules/y/node_modules/p":{"resolved":"vendor/p","link":true},"node_modules/q":{"version":"1"}}}`},
		{"npm", `{"packages":{"node_modules/p":{"version":"1"},"node_modules/y/node_modules/p":{},"node_modules/q":{"version":"1"}}}`},
		{"npm", `{"packages":{"node_modules/p":{"version":"1","resolved":"https://registry.npmjs.org/p/-/p-1.tgz"},"node_modules/y/node_modules/p":{"version":"1","resolved":"git+ssh://git@host/p.git#abc"},"node_modules/q":{"version":"1"}}}`},
		{"npm", `{"packages":{"node_modules/p":{"version":"1"},"node_modules/other":{"resolved":"vendor/p","link":true},"vendor/p":{"version":"1"},"node_modules/q":{"version":"1"}}}`},
		{"npm", `{"packages":{"node_modules/p":{"version":"1"},"node_modules/other":{"resolved":"vendor/x","link":true},"vendor/x":{"name":"p","version":"1"},"node_modules/q":{"version":"1"}}}`},
		{"npm", `{"packages":{"node_modules/p":{"version":"1"},"node_modules/y/node_modules/p":{"version":"1","resolved":"https://codeload.github.com/acme/p/tar.gz/abc"},"node_modules/q":{"version":"1","resolved":"https://npm.example.com/q/-/q-1.tgz"}}}`},
		{"pnpm", "packages:\n  p@1: {}\n  q@1:\n    bundledDependencies:\n      - p\n"},
		{"pnpm", "packages:\n  p@1: {}\n  'p@git+ssh://git@host/p': {}\n  q@1: {}\n"},
	} {
		v, unread, err := lockVersions(tc.manager, []byte(tc.lock))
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
			v, unread, err := lockVersions("yarn", fixtureFile(t, filepath.Join(yarnFixtures, fixture, "yarn.lock")))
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
			// Such an entry is named, so nobody takes the versions for every copy.
			if fixture == "berry-protocols" && (!unread["is-number"] || !unread["file-pkg"] || !unread["link-pkg"] || unread["minimist"]) {
				t.Fatalf("unread %v", unread)
			}
		})
	}
	if _, _, err := lockVersions("yarn", []byte("not a lockfile\n")); err == nil {
		t.Fatal("an unreadable yarn.lock gave versions")
	}
}

// pnpm writes true when a package bundles all its dependencies, and then names none of them.
func TestLockVersionsUnnamedBundledPackages(t *testing.T) {
	for value, want := range map[string]bool{"true": true, "false": false, "[]": false} {
		_, unread, err := lockVersions("pnpm", []byte("packages:\n  q@1:\n    bundledDependencies: "+value+"\n"))
		if err != nil || unread[AnyPackage] != want {
			t.Errorf("%s: unread %v, %v", value, unread, err)
		}
	}
}

// A workspace member or a local directory is a copy of the package its own manifest names. pnpm
// and Yarn 1 write no member name in the lockfile, and Yarn only the name a directory is linked
// under.
func TestLocalPackagesComeFromTheirManifests(t *testing.T) {
	s := &committedSnapshot{objects: map[string]gitTreeObject{}, blobs: map[string]committedBlob{}}
	for dir, name := range map[string]string{"app": "root", "app/packages/a": "member", "app/vendor/x": "vendored"} {
		s.objects[dir+"/package.json"] = gitTreeObject{kind: "blob", id: name}
		s.blobs[name] = committedBlob{data: []byte(`{"name":"` + name + `"}`)}
	}
	s.objects["app/plain"] = gitTreeObject{kind: "tree"}
	s.objects["app/broken/package.json"] = gitTreeObject{kind: "blob", id: "broken"}
	s.blobs["broken"] = committedBlob{data: []byte("{")}
	local := func(dir string) string {
		return "# yarn lockfile v1\n\n\n\"other@file:./" + dir + "\":\n  version \"1.0.0\"\n"
	}
	for _, tc := range []struct {
		manager, lock string
		want          []string
	}{
		{"pnpm", "", []string{"member"}},
		{"yarn", local("vendor/x"), []string{"member", "vendored"}},
		// Without a readable manifest in the commit, the directory may hold any package.
		{"yarn", local("build/x"), []string{"member", AnyPackage}},
		{"yarn", local("broken"), []string{"member", AnyPackage}},
		// A committed folder without a manifest, as a link: path often names, holds none.
		{"yarn", local("plain"), []string{"member"}},
	} {
		got := s.localPackages(Project{Dir: "app", Ecosystem: tc.manager, Members: []string{".", "packages/a"}}, []byte(tc.lock))
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.manager, got, tc.want)
		}
	}
}
