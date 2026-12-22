package nodelocal

import (
	"slices"
	"testing"
)

// NPM lists the linked directories with a package entry of their own, members included; a link
// out of the project, into node_modules or to no entry, and a v1 or unreadable lockfile list none.
func TestNPM(t *testing.T) {
	lock := `{"lockfileVersion":3,"packages":{
		"":{"name":"zz-root"},
		"node_modules/zz-member":{"resolved":"packages/zz-member","link":true},
		"packages/zz-member":{"name":"zz-member","version":"1.0.0"},
		"node_modules/zz-tool":{"resolved":"tools/zz-tool","link":true},
		"tools/zz-tool":{"name":"zz-tool","version":"1.0.0","dependencies":{"zz-leaf":"^1.0.0"}},
		"node_modules/zz-outside":{"resolved":"../zz-outside","link":true},
		"../zz-outside":{"name":"zz-outside","version":"1.0.0"},
		"node_modules/zz-missing":{"resolved":"tools/zz-missing","link":true},
		"node_modules/zz-nested":{"resolved":"node_modules/zz-leaf","link":true},
		"node_modules/zz-leaf":{"version":"1.0.0"}}}`
	want := []string{"packages/zz-member", "tools/zz-tool"}
	if got := NPM([]byte(lock)); !slices.Equal(got, want) {
		t.Errorf("local directories %v, want %v", got, want)
	}
	if got := Directories("npm", []byte(lock)); !slices.Equal(got, want) {
		t.Errorf("Directories(npm) %v, want %v", got, want)
	}
	for _, data := range []string{`{"lockfileVersion":1,"dependencies":{}}`, `{"lockfileVersion":3}`, `{}`, `not json`} {
		if got := NPM([]byte(data)); got != nil {
			t.Errorf("%s: %v", data, got)
		}
	}
}

// Yarn lists the followed file: and portal: directories, once each; link: is not installed.
func TestYarn(t *testing.T) {
	const berry = `__metadata:
  version: 10
  cacheKey: 10c0

"zz-root@workspace:.":
  version: 0.0.0-use.local
  resolution: "zz-root@workspace:."
  languageName: unknown
  linkType: soft

"zz-file@file:./tools/zz-file::locator=zz-root%40workspace%3A.":
  version: 1.0.0
  resolution: "zz-file@file:./tools/zz-file#./tools/zz-file::hash=abc123&locator=zz-root%40workspace%3A."
  languageName: node
  linkType: hard

"zz-portal@portal:./tools/zz-portal::locator=zz-root%40workspace%3A.":
  version: 0.0.0-use.local
  resolution: "zz-portal@portal:./tools/zz-portal::locator=zz-root%40workspace%3A."
  languageName: node
  linkType: soft

"zz-link@link:./tools/zz-link::locator=zz-root%40workspace%3A.":
  version: 0.0.0-use.local
  resolution: "zz-link@link:./tools/zz-link::locator=zz-root%40workspace%3A."
  languageName: node
  linkType: soft
`
	const v1 = "# yarn lockfile v1\n\n\n\"zz-file@file:./tools/zz-file\":\n  version \"1.0.0\"\n\n\"zz-up@file:../zz-up\":\n  version \"1.0.0\"\n"
	for _, tc := range []struct {
		name, lock string
		want       []string
	}{
		{"berry", berry, []string{"tools/zz-file", "tools/zz-portal"}},
		{"yarn 1", v1, []string{"tools/zz-file"}},
		{"unreadable", "not a lockfile", nil},
	} {
		if got := Directories("yarn", []byte(tc.lock)); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
	if got := Directories("pnpm", []byte(berry)); got != nil {
		t.Errorf("pnpm: %v, want none", got)
	}
}
