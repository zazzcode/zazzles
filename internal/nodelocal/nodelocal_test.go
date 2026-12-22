package nodelocal

import (
	"slices"
	"strings"
	"testing"
)

// An npm lockfile lists the linked directories with a package entry of their own, members
// included; a link out of the project, into node_modules, to no entry or to another link, and a
// v1 or unreadable lockfile list none. v2 reads as v3. Only link and resolved are decoded, so a
// wrong-typed field elsewhere in a v2 or v3 entry does not stop the listing.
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
		"node_modules/zz-chain":{"resolved":"tools/zz-chain","link":true},
		"tools/zz-chain":{"resolved":"tools/zz-tool","link":true},
		"node_modules/zz-leaf":{"version":"1.0.0"}}}`
	want := []string{"packages/zz-member", "tools/zz-tool"}
	for _, tc := range []struct {
		name, lock string
		want       []string
	}{
		{"v3", lock, want},
		{"v2", strings.Replace(lock, `"lockfileVersion":3,`, `"lockfileVersion":2,"dependencies":{},`, 1), want},
		{"wrong-typed version field", strings.Replace(lock, `"zz-tool","version":"1.0.0"`, `"zz-tool","version":1`, 1), want},
		{"v1", `{"lockfileVersion":1,"dependencies":{}}`, nil},
		{"v3 without packages", `{"lockfileVersion":3}`, nil},
		{"no version", `{}`, nil},
		{"wrong-typed link", strings.Replace(lock, `"link":true`, `"link":"yes"`, 1), nil},
		{"unreadable", `not json`, nil},
	} {
		if got := Directories("npm", []byte(tc.lock)); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

// Inside and Installation are the npm lockfile location rules that Audit's npm parser also
// calls, so the parser and the local package rule read a location the same way.
func TestLocations(t *testing.T) {
	for location, want := range map[string]bool{
		"tools/zz-tool": true, "node_modules/zz-leaf": true, "a/node_modules/b": true,
		"": false, ".": false, "..": false, "../zz-up": false, "/abs": false, "tools/./zz": false,
		"tools/zz/": false, `tools\zz`: false, "c:zz": false, "tools/zz\x00": false,
	} {
		if got := Inside(location); got != want {
			t.Errorf("Inside(%q) = %v, want %v", location, got, want)
		}
	}
	for _, tc := range []struct {
		location, parent, name string
		ok                     bool
	}{
		{"node_modules/zz-leaf", "", "zz-leaf", true},
		{"node_modules/@zz/leaf", "", "@zz/leaf", true},
		{"node_modules/zz-a/node_modules/zz-b", "node_modules/zz-a", "zz-b", true},
		{"packages/zz-member/node_modules/zz-b", "packages/zz-member", "zz-b", true},
		{"packages/zz-member", "", "packages/zz-member", false},
		{"tools/node_modules", "", "tools/node_modules", false},
	} {
		parent, name, ok := Installation(tc.location)
		if parent != tc.parent || name != tc.name || ok != tc.ok {
			t.Errorf("Installation(%q) = %q, %q, %v, want %q, %q, %v", tc.location, parent, name, ok, tc.parent, tc.name, tc.ok)
		}
	}
}

// Yarn lists the followed file: and portal: directories, once each; link: is not installed. A
// path that leaves the lockfile's directory is listed by no manager: Yarn 1 keys and npm
// locations are relative to the lockfile, and Berry's join with the declarer must stay inside
// it. A member may still declare a sibling, which can sort before "." from the root.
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
	// berryUp: the root declares file:../zz-up; the member pkgs/zz-m declares its sibling
	// file:../../-zz-sib, which joins to -zz-sib.
	const berryUp = `__metadata:
  version: 10
  cacheKey: 10c0

"zz-root@workspace:.":
  version: 0.0.0-use.local
  resolution: "zz-root@workspace:."
  languageName: unknown
  linkType: soft

"zz-m@workspace:pkgs/zz-m":
  version: 0.0.0-use.local
  resolution: "zz-m@workspace:pkgs/zz-m"
  languageName: unknown
  linkType: soft

"zz-up@file:../zz-up::locator=zz-root%40workspace%3A.":
  version: 1.0.0
  resolution: "zz-up@file:../zz-up#../zz-up::hash=abc123&locator=zz-root%40workspace%3A."
  languageName: node
  linkType: hard

"zz-sib@file:../../-zz-sib::locator=zz-m%40workspace%3Apkgs%2Fzz-m":
  version: 1.0.0
  resolution: "zz-sib@file:../../-zz-sib#../../-zz-sib::hash=abc123&locator=zz-m%40workspace%3Apkgs%2Fzz-m"
  languageName: node
  linkType: hard
`
	const v1 = "# yarn lockfile v1\n\n\n\"zz-file@file:./tools/zz-file\":\n  version \"1.0.0\"\n\n\"zz-up@file:../zz-up\":\n  version \"1.0.0\"\n"
	for _, tc := range []struct {
		name, lock string
		want       []string
	}{
		{"berry", berry, []string{"tools/zz-file", "tools/zz-portal"}},
		{"yarn 1", v1, []string{"tools/zz-file"}},
		{"berry climbing path and member sibling", berryUp, []string{"-zz-sib"}},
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
