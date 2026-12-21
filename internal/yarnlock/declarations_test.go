package yarnlock

import (
	"strings"
	"testing"
)

// plain keeps the ranges a test fixture writes as plain semver ranges and aliases.
func plain(r string) bool { return !strings.ContainsAny(r, ":/") || strings.HasPrefix(r, "npm:") }

func TestDeclarations(t *testing.T) {
	m, err := ReadMember(".", load(t, "v1-sources", "package.json"), plain)
	if err != nil {
		t.Fatal(err)
	}
	git := "git+ssh://git@example.com/owner/gitdep.git#v1.0.0"
	if m.Name != "v1-sources" || m.Dependencies["minimist"] != "1.2.5" || m.Dependencies["my-ms"] != "npm:ms@2.0.0" ||
		m.Dependencies["gitdep"] != RangeDigest("gitdep", git) || m.Optional["is-number"] != "^7.0.0" || m.Development["ms"] != "2.1.2" {
		t.Fatalf("member %+v", m)
	}
	d := Declarations{Members: []Member{{Dir: "packages/b", Name: "b"}, m}, RegistryPublic: true}
	data, err := d.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "example.com") || strings.Contains(string(data), "git+ssh") {
		t.Fatalf("declarations hold a URL: %s", data)
	}
	back, err := ReadDeclarations(data)
	if err != nil || back.Members[0].Dir != "." || back.Members[1].Dir != "packages/b" || !back.RegistryPublic {
		t.Fatalf("round trip: %v %+v", err, back)
	}
	again, _ := back.Encode()
	if string(again) != string(data) {
		t.Fatal("encoding is not stable")
	}
	for _, bad := range []string{
		strings.Replace(string(data), `"registry_public":true`, `"registry_public":true,"extra":1`, 1),
		strings.Replace(string(data), "\n", "", 1),
		" " + string(data),
		`{"members":[],"registry_public":false}` + "\n",
	} {
		if _, err := ReadDeclarations([]byte(bad)); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	for _, bad := range []Declarations{
		{Members: []Member{{Dir: "/abs"}}},
		{Members: []Member{{Dir: "../out"}}},
		{Members: []Member{{Dir: "a"}, {Dir: "a"}}},
		{Members: []Member{{Dir: ".", Dependencies: map[string]string{"x": "https://example.com/x.tgz"}}}},
	} {
		if _, err := bad.Encode(); err == nil {
			t.Fatalf("encoded %+v", bad)
		}
	}
	if _, err := ReadMember(".", []byte(`{"dependencies":{"a":1}}`), plain); err == nil {
		t.Fatal("a range that is not a string is an error")
	}
}

func TestResolve(t *testing.T) {
	v1 := read(t, "v1-sources", "yarn.lock")
	berry := read(t, "berry-basic", "yarn.lock")
	yarn3 := read(t, "berry-basic", "yarn-metadata-6.lock")
	protocols := read(t, "berry-protocols", "yarn.lock")
	members := []Member{{Dir: ".", Name: "root"}, {Dir: "packages/b", Name: "b"}}
	plainDecl := Declarations{Members: members}
	name := func(l Lock, target Target) string {
		if target.Entry < 0 {
			return "member:" + target.Member
		}
		return l.Entries[target.Entry].Name + "@" + l.Entries[target.Entry].Version
	}
	for _, test := range []struct {
		label     string
		lock      Lock
		dep, rng  string
		decl      Declarations
		want, gap string
	}{
		{"v1 key", v1, "wrappy", "^1.0.2", plainDecl, "wrappy@1.0.2", ""},
		{"v1 alias key", v1, "my-ms", "npm:ms@2.0.0", plainDecl, "ms@2.0.0", ""},
		{"v1 digest", v1, "gitdep", RangeDigest("gitdep", "git+ssh://git@example.com/owner/gitdep.git#v1.0.0"), plainDecl, "gitdep@1.0.0", ""},
		{"v1 member", v1, "b", "1.0.0", plainDecl, "member:packages/b", ""},
		{"v1 missing", v1, "absent", "^1.0.0", plainDecl, "", MissingSnapshot},
		{"v1 resolution", v1, "minimist", "^0.2.0", Declarations{Members: members, Resolutions: map[string]string{"minimist": "1.2.5"}}, "minimist@1.2.5", ""},
		{"v1 incomplete resolutions", v1, "absent", "^1.0.0", Declarations{Members: members, ResolutionsIncomplete: true}, "", OverridesIncomplete},
		{"berry key", berry, "debug", "npm:4.3.4", plainDecl, "debug@4.3.4", ""},
		{"berry default protocol", berry, "debug", "4.3.4", plainDecl, "debug@4.3.4", ""},
		{"berry protocol changed", berry, "debug", "4.3.4", Declarations{Members: members, DefaultProtocolChanged: true}, "", MissingSnapshot},
		{"berry no member fallback", berry, "b", "1.0.0", plainDecl, "", MissingSnapshot},
		{"berry resolution", berry, "minimist", "^0.2.0", Declarations{Members: members, Resolutions: map[string]string{"minimist": "1.2.5"}}, "minimist@1.2.5", ""},
		{"yarn 3 range", yarn3, "ms", "2.1.2", plainDecl, "ms@2.1.2", ""},
		// Yarn binds a relative range to its parent with "::locator="; the parent declares it bare.
		{"berry bound patch", protocols, "minimist", RangeDigest("minimist", "patch:minimist@npm%3A1.2.5#./patches/minimist.patch"), plainDecl, "minimist@1.2.5", ""},
		{"berry bound portal", protocols, "portal-pkg", RangeDigest("portal-pkg", "portal:./local/portal-pkg"), plainDecl, "portal-pkg@0.0.0-use.local", ""},
		{"berry bound file", protocols, "file-pkg", "file:./local/file-pkg", plainDecl, "file-pkg@1.0.0", ""},
		{"berry bound key itself", protocols, "link-pkg", "link:./local/link-pkg::locator=berry-protocols%40workspace%3A.", plainDecl, "link-pkg@0.0.0-use.local", ""},
		{"berry resolution with protocol", protocols, "ms", "npm:2.1.2", Declarations{Members: members, Resolutions: map[string]string{"ms": "2.1.3"}}, "ms@2.1.3", ""},
	} {
		target, gap := test.lock.Resolve(test.dep, test.rng, test.decl)
		got := ""
		if gap == "" {
			got = name(test.lock, target)
		}
		if got != test.want || gap != test.gap {
			t.Errorf("%s: got %q gap %q; want %q gap %q", test.label, got, gap, test.want, test.gap)
		}
	}
}

// A relative range that two parents bind to different entries names no entry without its
// parent, so it is not resolved by the bare range.
func TestResolveBoundAmbiguous(t *testing.T) {
	data := []byte(`__metadata:
  version: 10
  cacheKey: 10c0

"x@file:./x::locator=a%40workspace%3Aa":
  version: 1.0.0
  resolution: "x@file:./x#./x::hash=aaaaaa&locator=a%40workspace%3Aa"
  languageName: node
  linkType: hard

"x@file:./x::locator=b%40workspace%3Ab":
  version: 2.0.0
  resolution: "x@file:./x#./x::hash=bbbbbb&locator=b%40workspace%3Ab"
  languageName: node
  linkType: hard
`)
	lock, err := Read(data)
	if err != nil {
		t.Fatal(err)
	}
	d := Declarations{Members: []Member{{Dir: "."}}}
	if _, gap := lock.Resolve("x", "file:./x", d); gap != MissingSnapshot {
		t.Fatalf("ambiguous bound range resolved: %q", gap)
	}
	if _, gap := lock.Resolve("x", RangeDigest("x", "file:./x"), d); gap != MissingSnapshot {
		t.Fatalf("ambiguous bound digest resolved: %q", gap)
	}
	if target, gap := lock.Resolve("x", "file:./x::locator=b%40workspace%3Ab", d); gap != "" || lock.Entries[target.Entry].Version != "2.0.0" {
		t.Fatalf("exact key: %+v %q", target, gap)
	}
}
