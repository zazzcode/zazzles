package yarnlock

import (
	"maps"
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
		// No declarer: a bound range resolves only when one parent binds it.
		target, gap := test.lock.Resolve("", test.dep, test.rng, test.decl)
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
// parent. With the declarer's locator the key Yarn bound to that parent is found exactly; without
// it, the bare range is not resolved.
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
	if _, gap := lock.Resolve("", "x", "file:./x", d); gap != MissingSnapshot {
		t.Fatalf("ambiguous bound range resolved: %q", gap)
	}
	if _, gap := lock.Resolve("", "x", RangeDigest("x", "file:./x"), d); gap != MissingSnapshot {
		t.Fatalf("ambiguous bound digest resolved: %q", gap)
	}
	if target, gap := lock.Resolve("", "x", "file:./x::locator=b%40workspace%3Ab", d); gap != "" || lock.Entries[target.Entry].Version != "2.0.0" {
		t.Fatalf("exact key: %+v %q", target, gap)
	}
	for _, test := range []struct{ from, rng, want string }{
		{"a@workspace:a", "file:./x", "1.0.0"},
		{"b@workspace:b", "file:./x", "2.0.0"},
		{"b@workspace:b", RangeDigest("x", "file:./x"), "2.0.0"},
		{"c@workspace:c", "file:./x", ""},
	} {
		target, gap := lock.Resolve(test.from, "x", test.rng, d)
		got := ""
		if gap == "" {
			got = lock.Entries[target.Entry].Version
		}
		if got != test.want || test.want == "" && gap != MissingSnapshot {
			t.Errorf("from %s %s: got %q gap %q, want %q", test.from, test.rng, got, gap, test.want)
		}
	}
}

// Yarn 4.19.0 writes one key per parent for a link: and a relative patch: range that two
// members declare, each bound by the member's locator, URL-escaped. Each member's declaration
// resolves to its own key; the patch reaches its base, so neither is a gap.
func TestResolveTwoParents(t *testing.T) {
	lock := read(t, "berry-two-parents", "yarn.lock")
	a := Member{Dir: "packages/a", Name: "a"}
	b := Member{Dir: "packages/b", Name: "@scope/b"}
	d := Declarations{Members: []Member{{Dir: ".", Name: "two-parent"}, a, b}}
	patch := "patch:minimist@npm%3A1.2.5#../../patches/minimist.patch"
	for _, m := range []Member{a, b} {
		if m.Locator() != m.Name+"@workspace:"+m.Dir {
			t.Fatalf("locator %q", m.Locator())
		}
		for _, dep := range []struct{ name, rng string }{{"shared", "link:../../shared"}, {"minimist", RangeDigest("minimist", patch)}, {"minimist", patch}} {
			target, gap := lock.Resolve(m.Locator(), dep.name, dep.rng, d)
			if gap != "" {
				t.Fatalf("%s %s: gap %q", m.Dir, dep.name, gap)
			}
			e := lock.Entries[target.Entry]
			if !strings.Contains(e.Descriptors[0], "locator="+strings.NewReplacer("@", "%40", ":", "%3A", "/", "%2F").Replace(m.Locator())) {
				t.Errorf("%s %s resolved to %q", m.Dir, dep.name, e.Descriptors[0])
			}
		}
	}
	// A member whose name was not kept has no locator: the bare range names two keys.
	if _, gap := lock.Resolve(Member{Dir: "packages/a"}.Locator(), "shared", "link:../../shared", d); gap != MissingSnapshot {
		t.Fatalf("unnamed member resolved a range two parents bind: %q", gap)
	}
	// A package entry's locator is its resolution.
	if i, ok := lock.Entry("minimist@npm:1.2.5"); !ok || lock.Entries[i].Resolution != "minimist@npm:1.2.5" {
		t.Fatalf("entry resolution %+v", lock.Entries[i])
	}
}

// The root manifest's resolutions are read once, for Audit's capture and the Agent's selector
// check: a bare name or **/name with a plain range, npm: allowed, is understood without the
// protocol; a path key, a protocol, a conflicting duplicate or a value keep refuses marks them
// incomplete. nil keeps every value the other rules admit.
func TestReadResolutions(t *testing.T) {
	resolutions, incomplete, present := ReadResolutions(load(t, "berry-resolutions", "package.json"), plain)
	if !present || !incomplete || len(resolutions) != 1 || resolutions["ms"] != "2.1.3" {
		t.Fatalf("berry-resolutions: %v incomplete=%t present=%t", resolutions, incomplete, present)
	}
	for _, tc := range []struct {
		label, manifest     string
		keep                func(string) bool
		want                map[string]string
		incomplete, present bool
	}{
		{"none", `{"name":"a"}`, plain, nil, false, false},
		{"empty", `{"resolutions":{}}`, plain, nil, false, true},
		{"glob and npm", `{"resolutions":{"**/ms":"npm:2.1.3","@scope/x":"^1.0.0"}}`, plain, map[string]string{"ms": "2.1.3", "@scope/x": "^1.0.0"}, false, true},
		{"path key", `{"resolutions":{"a/b":"1.0.0"}}`, plain, nil, true, true},
		{"protocol", `{"resolutions":{"ms":"patch:ms@npm%3A2.1.3#./p.patch"}}`, plain, nil, true, true},
		{"alias", `{"resolutions":{"ms":"npm:other@2.1.3"}}`, plain, nil, true, true},
		{"conflict", `{"resolutions":{"ms":"2.1.3","**/ms":"2.1.2"}}`, plain, map[string]string{"ms": "2.1.2"}, true, true},
		{"not a string", `{"resolutions":{"ms":1}}`, plain, nil, true, true},
		{"refused by keep", `{"resolutions":{"ms":"2.1.3"}}`, func(string) bool { return false }, nil, true, true},
		{"nil keep", `{"resolutions":{"ms":"2.1.3"}}`, nil, map[string]string{"ms": "2.1.3"}, false, true},
	} {
		got, incomplete, present := ReadResolutions([]byte(tc.manifest), tc.keep)
		if !maps.Equal(got, tc.want) || incomplete != tc.incomplete || present != tc.present {
			t.Errorf("%s: %v incomplete=%t present=%t; want %v %t %t", tc.label, got, incomplete, present, tc.want, tc.incomplete, tc.present)
		}
	}
}

// One .yarnrc.yml's defaultProtocol: set when the file names it, changed when it is other than
// npm:. A file that is no YAML mapping is an error, so a caller can treat the setting as unknown.
func TestDefaultProtocol(t *testing.T) {
	for _, tc := range []struct {
		label, settings string
		changed, set    bool
		err             bool
	}{
		{"empty", "", false, false, false},
		{"other settings", "nodeLinker: node-modules\n", false, false, false},
		{"npm", "defaultProtocol: \"npm:\"\n", false, true, false},
		{"changed", "defaultProtocol: \"patch:\"\n", true, true, false},
		{"unreadable", "defaultProtocol: [\n", false, false, true},
		{"not a mapping", "- a\n", false, false, true},
	} {
		changed, set, err := DefaultProtocol([]byte(tc.settings))
		if changed != tc.changed || set != tc.set || (err != nil) != tc.err {
			t.Errorf("%s: changed=%t set=%t err=%v", tc.label, changed, set, err)
		}
	}
}
