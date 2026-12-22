package yarnlock

import (
	"slices"
	"strings"
	"testing"
)

const commitZZ = "0123456789abcdef0123456789abcdef01234567"

// AC1: each entry of the local fixtures is classed by where it resolves: a followed local
// package with its protocol and directory, a git package with its commit, a URL package, or an
// entry that is not read.
func TestLocalKinds(t *testing.T) {
	const at = "::locator=berry-local%40workspace%3A."
	const nested = "zz-nested@file:./nested::locator=zz-file-dir%40file%3A.%2Fvendor%2Fzz-file-dir%23.%2Fvendor%2Fzz-file-dir%3A%3Ahash%3Dabc123%26locator%3Dberry-local%2540workspace%253A."
	for _, test := range []struct{ fixture, descriptor, kind, protocol, path, commit, version string }{
		{"v1-local", "zz-file-dir@file:./vendor/zz-file-dir", Local, "file", "vendor/zz-file-dir", "", "1.2.0"},
		{"v1-local", "zz-dev-dir@file:./tools/zz-dev-dir", Local, "file", "tools/zz-dev-dir", "", "0.1.0"},
		{"v1-local", "zz-link@link:./vendor/zz-link", Local, "link", "vendor/zz-link", "", "0.0.0"},
		{"v1-local", "zz-file-tar@file:./vendor/zz-file-tar-1.0.0.tgz", Other, "", "", "", "1.0.0"},
		{"v1-local", "zz-outside@file:../zz-outside", Other, "", "", "", "1.0.0"},
		{"v1-local", "zz-git@git+https://git.example.test/owner/zz-git.git#v1.0.0", Git, "", "", commitZZ, "1.0.0"},
		{"v1-local", "zz-url@https://downloads.example.test/zz-url-1.0.0.tgz", URL, "", "", "8888888888888888888888888888888888888888", "1.0.0"},
		{"v1-local", "zz-left@^1.0.0", Registry, "", "", "", "1.0.0"},
		{"v1-sources", "gitdep@git+ssh://git@example.com/owner/gitdep.git#v1.0.0", Git, "", "", commitZZ, "1.0.0"},
		{"v1-sources", "tarball-dep@https://example.com/downloads/tarball-dep.tgz", URL, "", "", "89abcdef0123456789abcdef0123456789abcdef", "1.0.0"},
		{"berry-local", "zz-file-dir@file:./vendor/zz-file-dir" + at, Local, "file", "vendor/zz-file-dir", "", "1.2.0"},
		{"berry-local", nested, Local, "file", "vendor/zz-file-dir/nested", "", "1.0.0"},
		{"berry-local", "zz-portal@portal:./vendor/zz-portal" + at, Local, "portal", "vendor/zz-portal", "", "0.0.0-use.local"},
		{"berry-local", "zz-link@link:./vendor/zz-link" + at, Local, "link", "vendor/zz-link", "", "0.0.0-use.local"},
		{"berry-local", "zz-dev-dir@file:./tools/zz-dev-dir" + at, Local, "file", "tools/zz-dev-dir", "", "0.1.0"},
		{"berry-local", "zz-file-tar@file:./vendor/zz-file-tar-1.0.0.tgz" + at, Other, "", "", "", "1.0.0"},
		{"berry-local", "zz-outside@portal:../zz-outside" + at, Other, "", "", "", "0.0.0-use.local"},
		{"berry-local", "zz-abs@link:/opt/zz-abs" + at, Other, "", "", "", "0.0.0-use.local"},
		{"berry-local", "zz-exec@exec:./scripts/zz-exec.js" + at, Other, "", "", "", "1.0.0"},
		{"berry-local", "zz-git@https://git.example.test/owner/zz-git.git#v1.0.0", Git, "", "", commitZZ, "1.0.0"},
		{"berry-local", "zz-url@https://downloads.example.test/zz-url-1.0.0.tgz", URL, "", "", "", "1.0.0"},
		{"berry-local", "zz-left@npm:^1.0.0", Registry, "", "", "", "1.0.0"},
		{"berry-protocols", "file-pkg@file:./local/file-pkg::locator=berry-protocols%40workspace%3A.", Local, "file", "local/file-pkg", "", "1.0.0"},
		{"berry-protocols", "portal-pkg@portal:./local/portal-pkg::locator=berry-protocols%40workspace%3A.", Local, "portal", "local/portal-pkg", "", "0.0.0-use.local"},
		{"berry-protocols", "link-pkg@link:./local/link-pkg::locator=berry-protocols%40workspace%3A.", Local, "link", "local/link-pkg", "", "0.0.0-use.local"},
		{"berry-protocols", "is-number@https://github.com/jonschlinkert/is-number.git#7.0.0", Git, "", "", "98e8ff1da1a89f93d1397a24d7413ed15421c139", "7.0.0"},
	} {
		t.Run(test.fixture+"/"+test.descriptor, func(t *testing.T) {
			e := entry(t, read(t, test.fixture, "yarn.lock"), test.descriptor)
			if e.Kind != test.kind || e.Protocol != test.protocol || e.Path != test.path || e.Commit != test.commit || e.Version != test.version {
				t.Fatalf("kind %q protocol %q path %q commit %q version %q; want %q %q %q %q %q",
					e.Kind, e.Protocol, e.Path, e.Commit, e.Version, test.kind, test.protocol, test.path, test.commit, test.version)
			}
		})
	}
}

// AC2: a local path is followed only when it stays in the project. Yarn 1 records no declarer,
// so its path may not climb with ".."; a Berry path may, as long as the join with its declarer's
// directory stays inside. A tarball is never followed.
func TestLocalPathSafety(t *testing.T) {
	for _, test := range []struct {
		raw    string
		parent bool
		want   string
		ok     bool
	}{
		{"./vendor/zz-lib", false, "vendor/zz-lib", true},
		{"vendor/zz-lib", false, "vendor/zz-lib", true},
		{"vendor//zz-lib/", false, "vendor/zz-lib", true},
		{"./vendor/./zz-lib", false, "vendor/zz-lib", true},
		{"", false, "", false},
		{".", false, "", false},
		{"./", false, "", false},
		{"/opt/zz-lib", false, "", false},
		{"../zz-lib", false, "", false},
		{"vendor/../zz-lib", false, "", false},
		{"vendor/..", false, "", false},
		{"~/zz-lib", false, "", false},
		{`vendor\zz-lib`, false, "", false},
		{"C:/zz-lib", false, "", false},
		{"vendor/zz\x00lib", false, "", false},
		{"vendor/zz\nlib", false, "", false},
		{"vendor/zz-lib-1.0.0.tgz", false, "", false},
		{"vendor/zz-lib-1.0.0.TAR.GZ", false, "", false},
		{"vendor/zz-lib.tar", false, "", false},
		// Berry: ".." is kept for the join; the other rules hold.
		{"../zz-lib", true, "../zz-lib", true},
		{"vendor/../../zz-lib", true, "../zz-lib", true},
		{"vendor/..", true, "", false},
		{"/opt/zz-lib", true, "", false},
		{"~/zz-lib", true, "", false},
		{"../zz\nlib", true, "", false},
		{"../zz-lib.tgz", true, "", false},
	} {
		got, ok := localPath(test.raw, test.parent)
		if got != test.want || ok != test.ok {
			t.Errorf("localPath(%q, %v) = %q %v; want %q %v", test.raw, test.parent, got, ok, test.want, test.ok)
		}
	}
}

// AC2 (Audit 23, review r1): in Berry the declarer comes from the resolution's locator: a
// workspace entry's directory or a followed local package's is joined, and the join may climb
// with ".." while it stays in the project. A registry entry, a declarer that is no entry of the
// lockfile, no locator at all, or a join that leaves the project is not followed.
func TestBerryLocalDeclarers(t *testing.T) {
	berry := func(entries string) Lock {
		t.Helper()
		lock, err := Read([]byte("__metadata:\n  version: 10\n\n" + entries))
		if err != nil {
			t.Fatal(err)
		}
		return lock
	}
	const lib = "zz-lib%40file%3A.%2Flib%23.%2Flib%3A%3Ahash%3D1%26locator%3Dzz-a%2540workspace%253Apackages%252Fa"
	lock := berry(`"zz-a@workspace:packages/a":
  version: 0.0.0-use.local
  resolution: "zz-a@workspace:packages/a"

"zz-reg@npm:1.0.0":
  version: 1.0.0
  resolution: "zz-reg@npm:1.0.0"

"zz-lib@file:./lib::locator=zz-a%40workspace%3Apackages%2Fa":
  version: 1.0.0
  resolution: "zz-lib@file:./lib#./lib::hash=1&locator=zz-a%40workspace%3Apackages%2Fa"

"zz-in@file:../lib-b::locator=zz-a%40workspace%3Apackages%2Fa":
  version: 1.0.0
  resolution: "zz-in@file:../lib-b#../lib-b::hash=3&locator=zz-a%40workspace%3Apackages%2Fa"

"zz-out@portal:../../../zz-out::locator=zz-a%40workspace%3Apackages%2Fa":
  version: 0.0.0-use.local
  resolution: "zz-out@portal:../../../zz-out::locator=zz-a%40workspace%3Apackages%2Fa"

"zz-sib@file:../sib::locator=` + lib + `":
  version: 1.0.0
  resolution: "zz-sib@file:../sib#../sib::hash=4&locator=` + lib + `"

"zz-far@link:../../../../far::locator=` + lib + `":
  version: 0.0.0-use.local
  resolution: "zz-far@link:../../../../far::locator=` + lib + `"

"zz-under-reg@file:./lib::locator=zz-reg%40npm%3A1.0.0":
  version: 1.0.0
  resolution: "zz-under-reg@file:./lib#./lib::hash=2&locator=zz-reg%40npm%3A1.0.0"

"zz-unknown@portal:./lib::locator=zz-gone%40workspace%3Agone":
  version: 0.0.0-use.local
  resolution: "zz-unknown@portal:./lib::locator=zz-gone%40workspace%3Agone"

"zz-bare@link:./lib":
  version: 0.0.0-use.local
  resolution: "zz-bare@link:./lib"

"zz-up@workspace:..":
  version: 0.0.0-use.local
  resolution: "zz-up@workspace:.."

"zz-escape@link:./lib::locator=zz-up%40workspace%3A..":
  version: 0.0.0-use.local
  resolution: "zz-escape@link:./lib::locator=zz-up%40workspace%3A.."
`)
	for _, test := range []struct{ descriptor, kind, path string }{
		{"zz-lib@file:./lib::locator=zz-a%40workspace%3Apackages%2Fa", Local, "packages/a/lib"},
		{"zz-in@file:../lib-b::locator=zz-a%40workspace%3Apackages%2Fa", Local, "packages/lib-b"},
		{"zz-out@portal:../../../zz-out::locator=zz-a%40workspace%3Apackages%2Fa", Other, ""},
		{"zz-sib@file:../sib::locator=" + lib, Local, "packages/a/sib"},
		{"zz-far@link:../../../../far::locator=" + lib, Other, ""},
		{"zz-under-reg@file:./lib::locator=zz-reg%40npm%3A1.0.0", Other, ""},
		{"zz-unknown@portal:./lib::locator=zz-gone%40workspace%3Agone", Other, ""},
		{"zz-bare@link:./lib", Other, ""},
		{"zz-escape@link:./lib::locator=zz-up%40workspace%3A..", Other, ""},
	} {
		if e := entry(t, lock, test.descriptor); e.Kind != test.kind || e.Path != test.path {
			t.Errorf("%s: kind %q path %q; want %q %q", test.descriptor, e.Kind, e.Path, test.kind, test.path)
		}
	}
	// A local declarer that is no entry of the lockfile is not followed.
	orphan := berry(`"zz-x@file:./x::locator=zz-y%40file%3A.%2Fy%23.%2Fy%3A%3Ahash%3D1%26locator%3Dzz-x%2540file%253A.%252Fx":
  version: 1.0.0
  resolution: "zz-x@file:./x#./x::hash=1&locator=zz-y%40file%3A.%2Fy%23.%2Fy%3A%3Ahash%3D1%26locator%3Dzz-x%2540file%253A.%252Fx"
`)
	if e := orphan.Entries[0]; e.Kind != Other || !strings.HasPrefix(e.Descriptors[0], "zz-x@") {
		t.Fatalf("orphan %+v", e)
	}
}

// Review r1: the forms Yarn 1 writes for hosted git and bare paths. A hosted shorthand resolves
// to a codeload tarball named by its commit; a GitHub https URL is a repository; a URL tarball
// keeps the 40-hex fragment Yarn writes, for matching only; a "./" range is a file: path.
func TestV1HostedAndBarePaths(t *testing.T) {
	const a, b, c, d = "1111111111111111111111111111111111111111", "2222222222222222222222222222222222222222",
		"3333333333333333333333333333333333333333", "4444444444444444444444444444444444444444"
	lock, err := Read([]byte(`# yarn lockfile v1

"zz-gh@github:owner/zz-gh":
  version "1.0.0"
  resolved "https://codeload.github.com/owner/zz-gh/tar.gz/` + a + `"

"zz-short@owner/zz-short":
  version "1.0.0"
  resolved "https://codeload.github.com/owner/zz-short/tar.gz/` + b + `"

"zz-https@https://github.com/owner/zz-https":
  version "1.0.0"
  resolved "https://github.com/owner/zz-https#` + c + `"

"zz-tgz@https://downloads.example.test/zz-tgz-1.0.0.tgz":
  version "1.0.0"
  resolved "https://downloads.example.test/zz-tgz-1.0.0.tgz#` + d + `"

"zz-bare@./vendor/zz-bare":
  version "1.0.0"

"zz-bare-up@../zz-bare-up":
  version "1.0.0"
`))
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ descriptor, kind, protocol, path, commit string }{
		{"zz-gh@github:owner/zz-gh", Git, "", "", a},
		{"zz-short@owner/zz-short", Git, "", "", b},
		{"zz-https@https://github.com/owner/zz-https", Git, "", "", c},
		{"zz-tgz@https://downloads.example.test/zz-tgz-1.0.0.tgz", URL, "", "", d},
		{"zz-bare@./vendor/zz-bare", Local, "file", "vendor/zz-bare", ""},
		{"zz-bare-up@../zz-bare-up", Other, "", "", ""},
	} {
		e := entry(t, lock, test.descriptor)
		if e.Kind != test.kind || e.Protocol != test.protocol || e.Path != test.path || e.Commit != test.commit {
			t.Errorf("%s: kind %q protocol %q path %q commit %q", test.descriptor, e.Kind, e.Protocol, e.Path, e.Commit)
		}
	}
}

// Yarn 1 rewrites a file: or link: range relative to the lockfile's folder before it forms the
// key (resolve-relative.js). The first six rows are what Yarn 1.22.22 wrote for invented
// manifests; the rest follow the same code: "." for the folder itself, "./" kept only when the
// range had it and the path does not climb, a backslash read as a slash, a tarball rewritten as
// any path, no rewrite of a bare path, an absolute path or another protocol, and no key from a
// directory outside the project.
func TestV1PathKey(t *testing.T) {
	for _, test := range []struct{ dir, rng, want string }{
		{".", "file:./tools/x/", "file:./tools/x"},
		{".", "file:vendor/zz-plain", "file:vendor/zz-plain"},
		{"packages/a", "file:./libs/x", "file:./packages/a/libs/x"},
		{"packages/a", "file:../shared", "file:packages/shared"},
		{"packages/a", "link:../../shared-link", "link:shared-link"},
		{"packages/a", "file:../../../outside", "file:../outside"},
		{"packages/a", "file:./../shared", "file:./packages/shared"},
		{"packages/a", "file:./../../../outside", "file:../outside"},
		{"packages/a", "file:../..", "file:."},
		{".", "file:.", "file:."},
		{".", "link:./x", "link:./x"},
		{"packages/a", "link:./x", "link:./packages/a/x"},
		{"packages/a", "file:./../../..", "file:./.."},
		{"packages/a", `file:..\shared`, "file:packages/shared"},
		{"packages/a", "file:../x.tgz", "file:packages/x.tgz"},
		{"../a", "file:./x", ""},
		{"packages/a", "file:/opt/zz", ""},
		{"packages/a", "./libs/x", ""},
		{"packages/a", "portal:./libs/x", ""},
		{"packages/a", "^1.0.0", ""},
	} {
		got, ok := v1PathKey(test.dir, test.rng)
		if got != test.want || ok != (test.want != "") {
			t.Errorf("%s %s: %q %v, want %q", test.dir, test.rng, got, ok, test.want)
		}
		// A digest of the declared range is matched through the ranges that form the key, which
		// are written with slashes.
		if ok && !strings.Contains(test.rng, `\`) && !slices.Contains(v1PathRanges(test.dir, got), test.rng) {
			t.Errorf("%s %s: not among %q", test.dir, test.rng, v1PathRanges(test.dir, got))
		}
	}
}

// A member's file: and link: declarations, kept as written or saved as digests, resolve to the
// key Yarn 1 formed from the member's directory, never to a key another manifest formed from the
// same text. A lockfile entry's local dependency, which Yarn 1 records relative to its cache
// copy, resolves to the one local entry of that name.
func TestV1ResolveFromDeclarer(t *testing.T) {
	lock, err := Read([]byte(`# yarn lockfile v1


"zz-lib@file:./libs/x":
  version "1.0.0"

"zz-lib@file:./packages/a/libs/x":
  version "2.0.0"

"zz-nested@file:./tools/x/nested":
  version "1.0.0"

"zz-shared@file:packages/shared":
  version "1.0.0"

"zz-tools@file:./tools/x":
  version "1.0.0"
  dependencies:
    zz-lib "file:../cache/v6/npm-zz-tools-1.0.0-0000/node_modules/zz-tools/libs/x"
    zz-nested "file:../cache/v6/npm-zz-tools-1.0.0-0000/node_modules/zz-tools/nested"
`))
	if err != nil {
		t.Fatal(err)
	}
	root, a := Member{Dir: "."}, Member{Dir: "packages/a", Name: "zz-a"}
	d := Declarations{Members: []Member{root, a}}
	version := func(target Target, gap string) string {
		if gap != "" {
			return gap
		}
		return lock.Entries[target.Entry].Name + "@" + lock.Entries[target.Entry].Version
	}
	for _, test := range []struct {
		m               Member
		name, rng, want string
	}{
		{root, "zz-lib", "file:./libs/x", "zz-lib@1.0.0"},
		{a, "zz-lib", "file:./libs/x", "zz-lib@2.0.0"},
		{a, "zz-lib", "file:./libs/x/", "zz-lib@2.0.0"},
		{a, "zz-lib", "file:libs/x", MissingSnapshot},
		{a, "zz-shared", "file:../shared", "zz-shared@1.0.0"},
		{a, "zz-shared", "file:./../shared", MissingSnapshot},
		{a, "zz-nested", "file:../../tools/x/nested", MissingSnapshot},
		{a, "zz-nested", "file:./../../tools/x/nested", "zz-nested@1.0.0"},
	} {
		for _, rng := range []string{test.rng, RangeDigest(test.name, test.rng)} {
			if got := version(lock.ResolveMember(test.m, test.name, rng, d)); got != test.want {
				t.Errorf("%s %s %s: %s, want %s", test.m.Dir, test.name, rng, got, test.want)
			}
		}
	}
	tools, _ := lock.Entry("zz-tools@file:./tools/x")
	deps := lock.Entries[tools].Dependencies
	if got := version(lock.ResolveDependency("", "zz-nested", deps["zz-nested"], d)); got != "zz-nested@1.0.0" {
		t.Errorf("nested dependency: %s", got)
	}
	// Two local entries of the name: the cache path names neither.
	if got := version(lock.ResolveDependency("", "zz-lib", deps["zz-lib"], d)); got != MissingSnapshot {
		t.Errorf("ambiguous nested dependency: %s", got)
	}
	// A member's declaration is never matched by name.
	if got := version(lock.ResolveMember(a, "zz-nested", "file:./nested", d)); got != MissingSnapshot {
		t.Errorf("member matched by name: %s", got)
	}
	// A member whose package name was not kept has no locator; its directory still forms the key,
	// so the root's key of the same text is not taken for its declaration.
	unnamed := Member{Dir: "packages/a"}
	for _, test := range []struct{ name, rng, want string }{
		{"zz-tools", "file:./tools/x", MissingSnapshot},
		{"zz-lib", "file:./libs/x", "zz-lib@2.0.0"},
	} {
		for _, rng := range []string{test.rng, RangeDigest(test.name, test.rng)} {
			if got := version(lock.ResolveMember(unnamed, test.name, rng, d)); got != test.want {
				t.Errorf("unnamed member %s %s: %s, want %s", test.name, rng, got, test.want)
			}
		}
	}
}

// Yarn 1 resolves a file: or link: range by its path alone, never to the workspace member of the
// name (package-request.js tries the exotic resolvers first); any other range that names no key
// resolves to the member whose package name it is.
func TestV1PathRangeNotMember(t *testing.T) {
	lock, err := Read([]byte(`# yarn lockfile v1


"zz-other@file:./packages/a/vendor":
  version "1.0.0"
`))
	if err != nil {
		t.Fatal(err)
	}
	a, b := Member{Dir: "packages/a", Name: "zz-a"}, Member{Dir: "packages/b", Name: "zz-b"}
	d := Declarations{Members: []Member{{Dir: "."}, a, b}}
	for _, test := range []struct{ rng, want string }{
		{"file:./missing", MissingSnapshot},
		{"link:../b", MissingSnapshot},
		{"file:/opt/zz-b", MissingSnapshot},
		{"^1.0.0", "packages/b"},
		{"*", "packages/b"},
	} {
		target, gap := lock.ResolveMember(a, "zz-b", test.rng, d)
		got := gap
		if gap == "" {
			got = target.Member
		}
		if got != test.want {
			t.Errorf("%s: %q, want %q", test.rng, got, test.want)
		}
	}
	if target, gap := lock.ResolveDependency("zz-other@file:./packages/a/vendor", "zz-b", "link:../b", d); gap != MissingSnapshot {
		t.Errorf("entry's link: range: %+v %q", target, gap)
	}
}
