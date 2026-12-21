package yarnlock

import (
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
		{"v1-local", "zz-url@https://downloads.example.test/zz-url-1.0.0.tgz", URL, "", "", "", "1.0.0"},
		{"v1-local", "zz-left@^1.0.0", Registry, "", "", "", "1.0.0"},
		{"v1-sources", "gitdep@git+ssh://git@example.com/owner/gitdep.git#v1.0.0", Git, "", "", commitZZ, "1.0.0"},
		{"v1-sources", "tarball-dep@https://example.com/downloads/tarball-dep.tgz", URL, "", "", "", "1.0.0"},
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

// AC2: a local path is followed only when it is relative and stays in the directory that
// declares it; a tarball is never followed.
func TestLocalPathSafety(t *testing.T) {
	for _, test := range []struct {
		raw, want string
		ok        bool
	}{
		{"./vendor/zz-lib", "vendor/zz-lib", true},
		{"vendor/zz-lib", "vendor/zz-lib", true},
		{"vendor//zz-lib/", "vendor/zz-lib", true},
		{"./vendor/./zz-lib", "vendor/zz-lib", true},
		{"", "", false},
		{".", "", false},
		{"./", "", false},
		{"/opt/zz-lib", "", false},
		{"../zz-lib", "", false},
		{"vendor/../zz-lib", "", false},
		{"vendor/..", "", false},
		{"~/zz-lib", "", false},
		{`vendor\zz-lib`, "", false},
		{"C:/zz-lib", "", false},
		{"vendor/zz\x00lib", "", false},
		{"vendor/zz\nlib", "", false},
		{"vendor/zz-lib-1.0.0.tgz", "", false},
		{"vendor/zz-lib-1.0.0.TAR.GZ", "", false},
		{"vendor/zz-lib.tar", "", false},
	} {
		got, ok := localPath(test.raw)
		if got != test.want || ok != test.ok {
			t.Errorf("localPath(%q) = %q %v; want %q %v", test.raw, got, ok, test.want, test.ok)
		}
	}

	// In Berry the declarer comes from the resolution's locator: a member directory is joined;
	// a registry entry, an unknown declarer or no locator at all is not followed.
	berry := func(entries string) Lock {
		t.Helper()
		lock, err := Read([]byte("__metadata:\n  version: 10\n\n" + entries))
		if err != nil {
			t.Fatal(err)
		}
		return lock
	}
	lock := berry(`"zz-a@workspace:packages/a":
  version: 0.0.0-use.local
  resolution: "zz-a@workspace:packages/a"

"zz-reg@npm:1.0.0":
  version: 1.0.0
  resolution: "zz-reg@npm:1.0.0"

"zz-lib@file:./lib::locator=zz-a%40workspace%3Apackages%2Fa":
  version: 1.0.0
  resolution: "zz-lib@file:./lib#./lib::hash=1&locator=zz-a%40workspace%3Apackages%2Fa"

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
		{"zz-under-reg@file:./lib::locator=zz-reg%40npm%3A1.0.0", Other, ""},
		{"zz-unknown@portal:./lib::locator=zz-gone%40workspace%3Agone", Local, "gone/lib"},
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
