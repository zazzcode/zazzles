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
		v, err := lockVersions(tc.manager, []byte(tc.lock))
		if err != nil || len(v) != 1 || !slices.Equal(v["@scope/p"], []string{"1", "2"}) {
			t.Fatal(v, err)
		}
	}
}

// Yarn's locked versions come from internal/yarnlock: every registry entry by its real package
// name, so an alias counts under the package it locks, in v1 and in Berry. Entries that are no
// registry copy (a workspace member, a patch) add no version.
func TestLockVersionsYarn(t *testing.T) {
	for _, fixture := range []string{"v1-basic", "berry-basic", "berry-protocols"} {
		t.Run(fixture, func(t *testing.T) {
			v, err := lockVersions("yarn", fixtureFile(t, filepath.Join(yarnFixtures, fixture, "yarn.lock")))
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
	if _, err := lockVersions("yarn", []byte("not a lockfile\n")); err == nil {
		t.Fatal("an unreadable yarn.lock gave versions")
	}
}
