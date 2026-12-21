package yarnlock

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixtures = "../../audit/testdata/yarn"

func load(t *testing.T, parts ...string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(append([]string{fixtures}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func read(t *testing.T, parts ...string) Lock {
	t.Helper()
	lock, err := Read(load(t, parts...))
	if err != nil {
		t.Fatalf("%s: %v", filepath.Join(parts...), err)
	}
	return lock
}

func entry(t *testing.T, lock Lock, descriptor string) Entry {
	t.Helper()
	i, ok := lock.Entry(descriptor)
	if !ok {
		t.Fatalf("no entry for %q", descriptor)
	}
	return lock.Entries[i]
}

func TestSplitSpecifier(t *testing.T) {
	for _, test := range []struct{ spec, name, selector string }{
		{"left@^1.0.0", "left", "^1.0.0"},
		{"@scope/left@^1.0.0", "@scope/left", "^1.0.0"},
		{"foo@npm:bar@^1.0.0", "foo", "npm:bar@^1.0.0"},
		{"@a/b@npm:@c/d@1", "@a/b", "npm:@c/d@1"},
		{"x@git+ssh://git@host/owner/x.git#v1", "x", "git+ssh://git@host/owner/x.git#v1"},
		{"bare", "bare", ""},
		{"@scope/bare", "@scope/bare", ""},
	} {
		name, selector := SplitSpecifier(test.spec)
		if name != test.name || selector != test.selector {
			t.Errorf("SplitSpecifier(%q) = %q, %q; want %q, %q", test.spec, name, selector, test.name, test.selector)
		}
	}
}

func TestReadRejects(t *testing.T) {
	v1 := "# yarn lockfile v1\n\n\n"
	berry := "__metadata:\n  version: 8\n  cacheKey: 10c0\n\n"
	entryV1 := "left@^1.0.0:\n  version \"1.0.0\"\n  resolved \"https://registry.yarnpkg.com/left/-/left-1.0.0.tgz\"\n"
	entryBerry := "\"left@npm:^1.0.0\":\n  version: 1.0.0\n  resolution: \"left@npm:1.0.0\"\n  languageName: node\n  linkType: hard\n"
	for _, test := range []struct{ name, input, reason string }{
		{"empty", "", "not a v1 or Berry lockfile"},
		{"not a lockfile", "{\"lockfileVersion\": 3}\n", "not a v1 or Berry lockfile"},
		{"v1 merge conflict", v1 + "<<<<<<< HEAD\n" + entryV1, "merge-conflict marker"},
		{"berry merge conflict", berry + entryBerry + "=======\n", "merge-conflict marker"},
		{"tab", v1 + "left@^1.0.0:\n\tversion \"1.0.0\"\n", "tab character"},
		{"v1 duplicate descriptor", v1 + entryV1 + "\n" + entryV1, "duplicate descriptor"},
		{"v1 duplicate field", v1 + entryV1 + "  version \"1.0.0\"\n", "duplicate field"},
		{"v1 odd indentation", v1 + "left@^1.0.0:\n   version \"1.0.0\"\n", "indentation"},
		{"v1 six spaces", v1 + entryV1 + "  dependencies:\n      right \"1\"\n", "indentation"},
		{"v1 unknown block", v1 + entryV1 + "  peerDependencies:\n    right \"1\"\n", "unknown block"},
		{"v1 no version", v1 + "left@^1.0.0:\n  resolved \"https://registry.yarnpkg.com/left/-/left-1.0.0.tgz\"\n", "no version"},
		{"v1 pair outside block", v1 + "left@^1.0.0:\n  version \"1.0.0\"\n    right \"1\"\n", "outside a block"},
		{"v1 unterminated quote", v1 + "\"left@^1.0.0:\n  version \"1.0.0\"\n", "quoted"},
		{"berry duplicate key", berry + entryBerry + entryBerry, "duplicate descriptor"},
		{"berry duplicate field", berry + "\"left@npm:^1.0.0\":\n  version: 1.0.0\n  version: 1.0.0\n  resolution: \"left@npm:1.0.0\"\n", "invalid entry"},
		{"berry duplicate descriptor", berry + entryBerry + "\"left@npm:^1.0.0, left@npm:1\":\n  version: 1.0.0\n  resolution: \"left@npm:1.0.0\"\n", "duplicate descriptor"},
		{"berry no version", berry + "\"left@npm:^1.0.0\":\n  resolution: \"left@npm:1.0.0\"\n", "no version"},
		{"berry no resolution", berry + "\"left@npm:^1.0.0\":\n  version: 1.0.0\n", "no resolution"},
		{"berry version mismatch", berry + "\"left@npm:^1.0.0\":\n  version: 1.0.1\n  resolution: \"left@npm:1.0.0\"\n", "does not match"},
		{"berry metadata 3", strings.Replace(berry, "version: 8", "version: 3", 1) + entryBerry, "metadata version 3"},
		{"berry metadata 11", strings.Replace(berry, "version: 8", "version: 11", 1) + entryBerry, "metadata version 11"},
		{"berry metadata string", strings.Replace(berry, "version: 8", "version: \"8\"", 1) + entryBerry, "metadata version"},
		{"berry no metadata", entryBerry, "not a v1 or Berry lockfile"},
		{"v1 registry version not semantic", v1 + "left@^1.0.0:\n  version \"../../x\"\n", "not a semantic version"},
		{"v1 tarball version not semantic", v1 + "left@^1.0:\n  version \"1.0\"\n  resolved \"https://registry.yarnpkg.com/left/-/left-1.0.tgz\"\n", "not a semantic version"},
		{"berry version not semantic", berry + "\"left@npm:^1.0.0\":\n  version: 1.10\n  resolution: \"left@npm:1.10\"\n", "not a semantic version"},
		{"berry second document", berry + entryBerry + "---\n\"right@npm:^1.0.0\":\n  version: 1.0.0\n  resolution: \"right@npm:1.0.0\"\n", "more than one YAML document"},
		{"berry duplicate metadata", berry + entryBerry + "\n__metadata:\n  version: 6\n", "duplicate __metadata"},
		{"berry descriptors joined without a space", berry + "\"left@npm:^1.0.0,left@npm:^1.0.1\":\n  version: 1.0.0\n  resolution: \"left@npm:1.0.0\"\n", "invalid descriptor list"},
		{"v1 entry names two packages", v1 + "bar@^1.0.0, zed@^1.0.0:\n  version \"1.0.0\"\n", "names both"},
		{"v1 specifier without range", v1 + "left:\n  version \"1.0.0\"\n", "has no range"},
		{"v1 scalar dependencies", v1 + entryV1 + "  dependencies \"right\"\n", "not a block"},
		{"v1 field after a blank line", v1 + entryV1 + "\n  integrity \"sha512-x\"\n", "outside an entry"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := Read([]byte(test.input))
			if err == nil || !strings.Contains(err.Error(), test.reason) {
				t.Fatalf("error = %v, want one containing %q", err, test.reason)
			}
		})
	}
}

func TestSourceClass(t *testing.T) {
	lock := read(t, "v1-sources", "yarn.lock")
	for _, test := range []struct{ descriptor, name, kind, source string }{
		{"is-number@^7.0.0", "is-number", Registry, Private},
		{"inherits@2.0.3", "inherits", Registry, Unknown},
		{"debug@4.3.4", "debug", Registry, Public},
		{"@my/ms-types@npm:@types/ms@0.7.31", "@types/ms", Registry, Public},
		{"gitdep@git+ssh://git@example.com/owner/gitdep.git#v1.0.0", "gitdep", Other, ""},
		{"tarball-dep@https://example.com/downloads/tarball-dep.tgz", "tarball-dep", Other, ""},
	} {
		e := entry(t, lock, test.descriptor)
		if e.Name != test.name || e.Kind != test.kind || e.Source != test.source {
			t.Errorf("%s: name %q kind %q source %q; want %q %q %q", test.descriptor, e.Name, e.Kind, e.Source, test.name, test.kind, test.source)
		}
	}
	if e := entry(t, lock, "gitdep@git+ssh://git@example.com/owner/gitdep.git#v1.0.0"); e.Commit != "0123456789abcdef0123456789abcdef01234567" {
		t.Fatalf("git entry commit %q", e.Commit)
	}
	if want := []string{"1 locked packages have no resolved URL; their registry is not known"}; !equal(lock.Limits, want) {
		t.Fatalf("limits = %q, want %q", lock.Limits, want)
	}

	for _, test := range []struct {
		url               string
		registry, public  bool
		name, wantVersion string
	}{
		{"https://registry.npmjs.org/left/-/left-1.0.0.tgz", true, true, "left", "1.0.0"},
		{"https://registry.yarnpkg.com/@s/left/-/left-1.0.0.tgz#0123abcd", true, true, "@s/left", "1.0.0"},
		{"http://registry.npmjs.org/left/-/left-1.0.0.tgz", true, false, "left", "1.0.0"},
		{"https://user:token@registry.npmjs.org/left/-/left-1.0.0.tgz", true, false, "left", "1.0.0"},
		{"https://registry.npmjs.org/left/-/left-1.0.0.tgz?x=1", true, false, "left", "1.0.0"},
		{"https://host.example/artifactory/api/npm/npm/left/-/left-1.0.0.tgz", true, false, "left", "1.0.0"},
		{"https://registry.npmjs.org/left/-/left-1.0.1.tgz", false, false, "", "1.0.0"},
		{"https://example.com/downloads/left.tgz", false, false, "", "1.0.0"},
		{"git+ssh://git@example.com/owner/left.git#abc", false, false, "", "1.0.0"},
		{"file:../left", false, false, "", "1.0.0"},
	} {
		name, registry, public := tarball(test.url, test.wantVersion)
		if name != test.name || registry != test.registry || public != test.public {
			t.Errorf("tarball(%q) = %q %v %v; want %q %v %v", test.url, name, registry, public, test.name, test.registry, test.public)
		}
	}
}

func equal(a, b []string) bool { return strings.Join(a, "\x00") == strings.Join(b, "\x00") }
