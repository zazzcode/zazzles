package yarnlock

import (
	"reflect"
	"strings"
	"testing"
)

func TestReadBerry(t *testing.T) {
	for _, test := range []struct {
		file     string
		version  int
		protocol string // Yarn 3 writes ranges without the default npm: protocol
		patch    string
	}{
		{"yarn.lock", 10, "npm:", "resolve@patch:resolve@npm%3A^1.22.0#optional!builtin<compat/resolve>"},
		{"yarn-metadata-8.lock", 8, "npm:", "resolve@patch:resolve@npm%3A^1.22.0#optional!builtin<compat/resolve>"},
		{"yarn-metadata-6.lock", 6, "", "resolve@patch:resolve@^1.22.0#~builtin<compat/resolve>"},
	} {
		t.Run(test.file, func(t *testing.T) {
			lock := read(t, "berry-basic", test.file)
			if lock.Format != Berry || lock.Version != test.version || len(lock.Limits) != 0 {
				t.Fatalf("format %q version %d limits %q", lock.Format, lock.Version, lock.Limits)
			}
			if len(lock.Entries) != 26 {
				t.Fatalf("%d entries, want 26", len(lock.Entries))
			}
			p := test.protocol
			for _, want := range []Entry{
				{Descriptors: []string{"debug@npm:4.3.4"}, Name: "debug", Version: "4.3.4", Kind: Registry, Source: Unknown,
					Dependencies: map[string]string{"ms": p + "2.1.2"}, OptionalPeers: []string{"supports-color"}},
				// An optional dependency from dependenciesMeta.
				{Descriptors: []string{"jsonfile@npm:6.1.0"}, Name: "jsonfile", Version: "6.1.0", Kind: Registry, Source: Unknown,
					Dependencies: map[string]string{"universalify": p + "^2.0.0"}, Optional: map[string]string{"graceful-fs": p + "^4.1.6"}},
				// The alias names the real package.
				{Descriptors: []string{"my-ms@npm:ms@2.0.0"}, Name: "ms", Version: "2.0.0", Kind: Registry, Source: Unknown},
				// An archive URL on another host; the version has no suffix.
				{Descriptors: []string{"is-number@npm:^7.0.0"}, Name: "is-number", Version: "7.0.0", Kind: Registry, Source: Private},
				// conditions: os and cpu are kept, libc is accepted and dropped.
				{Descriptors: []string{"@parcel/watcher-linux-x64-glibc@npm:2.4.1"}, Name: "@parcel/watcher-linux-x64-glibc", Version: "2.4.1",
					Kind: Registry, Source: Unknown, Platforms: []string{"linux"}, Architectures: []string{"x64"}},
				{Descriptors: []string{"wrappy@npm:1", "wrappy@npm:^1.0.2"}, Name: "wrappy", Version: "1.0.2", Kind: Registry, Source: Unknown},
				// A built-in patch is the same copy as its base.
				{Descriptors: []string{test.patch}, Name: "resolve", Version: "1.22.14", Kind: Patch, Base: "resolve@npm:1.22.14", BuiltinPatch: true, Bins: []string{"resolve"},
					Dependencies: map[string]string{"es-errors": p + "^1.3.0", "is-core-module": p + "^2.18.0", "path-parse": p + "^1.0.7", "supports-preserve-symlinks-flag": p + "^1.0.0"}},
			} {
				// The lockfile states commands since Yarn 4, whose first metadata version is 8.
				want.BinsKnown = test.version >= 8
				got := entry(t, lock, want.Descriptors[0])
				// The resolution is kept as written: it is the locator a bound key names.
				if !strings.HasPrefix(got.Resolution, got.Name+"@") {
					t.Errorf("entry %s: resolution %q", want.Descriptors[0], got.Resolution)
				}
				got.Resolution = ""
				if !reflect.DeepEqual(got, want) {
					t.Errorf("entry %s:\n got  %+v\n want %+v", want.Descriptors[0], got, want)
				}
			}
			root := entry(t, lock, "berry-basic@workspace:.")
			if root.Kind != Workspace || root.Member != "." || root.Name != "berry-basic" ||
				root.Optional["is-number"] != p+"^7.0.0" || root.Dependencies["is-number"] != "" ||
				root.Dependencies["my-ms"] != "npm:ms@2.0.0" || root.Dependencies["debug"] != p+"4.3.4" {
				t.Fatalf("workspace entry %+v", root)
			}
		})
	}
}

func TestReadBerryMetadata(t *testing.T) {
	base := string(load(t, "berry-basic", "yarn-metadata-8.lock"))
	for _, test := range []struct {
		version string
		limit   string
	}{
		{"4", "yarn.lock metadata version 4 is untested"},
		{"7", "yarn.lock metadata version 7 is untested"},
		{"9", "yarn.lock metadata version 9 is untested"},
	} {
		lock, err := Read([]byte(strings.Replace(base, "version: 8\n", "version: "+test.version+"\n", 1)))
		if err != nil || !equal(lock.Limits, []string{test.limit}) {
			t.Fatalf("metadata %s: %v, limits %q", test.version, err, lock.Limits)
		}
	}
}

func TestConditions(t *testing.T) {
	for _, test := range []struct {
		in      string
		os, cpu []string
	}{
		{"os=linux & cpu=x64 & libc=glibc", []string{"linux"}, []string{"x64"}},
		{"os=darwin", []string{"darwin"}, nil},
		{"cpu=arm64", nil, []string{"arm64"}},
		{"os=darwin | os=linux", nil, nil},
		{"(os=darwin) & cpu=x64", nil, nil},
		{"os!=win32", nil, nil},
		{"engine=node & os=linux", nil, nil},
		{"", nil, nil},
	} {
		os, cpu := conditions(test.in)
		if !reflect.DeepEqual(os, test.os) || !reflect.DeepEqual(cpu, test.cpu) {
			t.Errorf("conditions(%q) = %q %q; want %q %q", test.in, os, cpu, test.os, test.cpu)
		}
	}
}

func TestBerryKinds(t *testing.T) {
	lock := "__metadata:\n  version: 8\n  cacheKey: 10c0\n\n" +
		"\"a@portal:../a::locator=root%40workspace%3A.\":\n  version: 0.0.0-use.local\n  resolution: \"a@portal:../a::locator=root%40workspace%3A.\"\n" +
		"\"b@https://example.com/b.tgz\":\n  version: 1.0.0\n  resolution: \"b@https://example.com/b.tgz\"\n" +
		"\"c@npm:1.0.0::__archiveUrl=https%3A%2F%2Fregistry.npmjs.org%2Fc%2F-%2Fc-1.0.0.tgz\":\n  version: 1.0.0\n  resolution: \"c@npm:1.0.0::__archiveUrl=https%3A%2F%2Fregistry.npmjs.org%2Fc%2F-%2Fc-1.0.0.tgz\"\n" +
		"\"d@patch:d@npm%3A1.0.0#~/.yarn/patches/d.patch::version=1.0.0&hash=abc\":\n  version: 1.0.0\n  resolution: \"d@patch:d@npm%3A1.0.0#~/.yarn/patches/d.patch::version=1.0.0&hash=abc\"\n" +
		"\"f@https://example.com/owner/f.git#commit=0123456789abcdef0123456789abcdef01234567\":\n  version: 1.0.0\n  resolution: \"f@https://example.com/owner/f.git#commit=0123456789abcdef0123456789abcdef01234567\"\n" +
		"\"e@workspace:packages/e\":\n  version: 0.0.0-use.local\n  resolution: \"e@workspace:packages/e\"\n"
	l, err := Read([]byte(lock))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, e := range l.Entries {
		got[e.Name] = strings.Join([]string{e.Kind, e.Source, e.Member, e.Base, e.Commit}, "|")
	}
	want := map[string]string{
		"a": "other||||",
		"b": "url||||",
		"c": "registry|unknown|||",
		"d": "patch|||d@npm:1.0.0|",
		"e": "workspace||packages/e||",
		"f": "git||||0123456789abcdef0123456789abcdef01234567",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("kinds %q", got)
	}
}
