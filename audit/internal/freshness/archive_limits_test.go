package freshness

import (
	"context"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// deep is a path of exactly n characters with as many folders as it can have, below one or more first folders.
func deep(first string, n int) string {
	path := first + strings.Repeat("/a", (n-len(first))/2)
	return path + strings.Repeat("b", n-len(path))
}

// Each folder of a path costs work, so a path that is too long is refused before one is recorded. The same walk
// reads the archives of every kind.
func TestLongPathsInArchives(t *testing.T) {
	paths := newArchivePaths()
	for _, n := range []int{archivePathLimit + 1, 200_000} {
		if _, ok := paths.add(deep("x", n), false); ok || len(paths.folders)+len(paths.paths) != 0 {
			t.Errorf("a path of %d characters: %t, %d folders recorded", n, ok, len(paths.folders))
		}
	}
	if _, ok := paths.add(deep("x", archivePathLimit), false); !ok || len(paths.folders) == 0 {
		t.Error("a path at the limit is refused")
	}
	needs := packed{name: "a_b-1.0/a_b.egg-info/requires.txt", text: "c\n"}
	manifest := packed{name: "package/package.json", text: `{"name":"x","version":"1.0.0"}`}
	for name, read := range map[string]func(string) string{
		"tar": func(path string) string {
			_, reason := archivedNeeds(t.Context(), tarball(t, needs, packed{name: path}), false, "a-b")
			return reason
		},
		"zip": func(path string) string {
			_, reason := archivedNeeds(t.Context(), zipped(t, needs, packed{name: path}), true, "a-b")
			return reason
		},
		"npm": func(path string) string {
			_, reason := unpackGzip(tarball(t, manifest, packed{name: path}), 1<<20, func(input io.Reader) string {
				_, _, reason := readBundleEntries(input, "x", "1.0.0", 10, 1<<10)
				return reason
			})
			return reason
		},
	} {
		if reason := read(deep("package", archivePathLimit)); reason != "" {
			t.Errorf("%s, a path at the limit: %s", name, reason)
		}
		for _, n := range []int{archivePathLimit + 1, 60_000} {
			if reason := read(deep("package", n)); reason != model.PinSourceUnread && reason != "artifact_layout" {
				t.Errorf("%s, a path of %d characters: %q", name, n, reason)
			}
		}
	}
}

// A folder that is recorded has all folders above it, and none of them can become a file.
func TestFoldersOfAnArchive(t *testing.T) {
	for name, tc := range map[string]struct {
		paths []string // a folder ends with a slash
		want  bool
	}{
		"files beside each other":   {[]string{"a/b/c/d", "a/b/c/e", "a/b/f", "a/b/c/"}, true},
		"a file in place of one":    {[]string{"a/b/c/d", "a/b/c/e", "a/b"}, false},
		"the first of the folders":  {[]string{"a/b/c/d", "a/b/c/e", "a"}, false},
		"a file with a file in it":  {[]string{"a/b", "a/b/c"}, false},
		"such a file further above": {[]string{"a/b", "a/b/c/d/e"}, false},
		"a file twice":              {[]string{"a/b", "a/b"}, false},
		"a folder twice":            {[]string{"a/b/", "a/b/"}, true},
	} {
		paths, all := newArchivePaths(), true
		for _, path := range tc.paths {
			_, ok := paths.add(path, strings.HasSuffix(path, "/"))
			all = all && ok
		}
		if all != tc.want {
			t.Errorf("%s: %t", name, all)
		}
	}
}

// Only the package's own list counts, and no second one is unpacked.
func TestOwnListOfAnArchive(t *testing.T) {
	const root = "a_b-1.0/"
	list := func(path, text string) packed { return packed{name: root + path + "/requires.txt", text: text} }
	tooLong := strings.Repeat("c\n", sourceList)
	for name, tc := range map[string]struct {
		entries []packed
		want    string // the need, or the reason
	}{
		"its own":                      {[]packed{list("a_b.egg-info", "c")}, "c"},
		"below one folder":             {[]packed{list("lib/A.B.egg-info", "c")}, "c"},
		"one of a test beside it":      {[]packed{{name: root + "a_b.egg-info/PKG-INFO"}, list("tests/data/a_b.egg-info", "d")}, model.PinSourceUnclear},
		"the same as a folder":         {[]packed{{name: root + "a_b.egg-info/", kind: '5'}, list("tests/a_b.egg-info", "d")}, model.PinSourceUnclear},
		"only one of a test":           {[]packed{list("tests/data/a_b.egg-info", "d")}, model.PinSourceUnclear},
		"a second one is not unpacked": {[]packed{list("a_b.egg-info", "c"), list("x/a_b.egg-info", tooLong)}, model.PinSourceUnclear},
		"nor one of another package":   {[]packed{list("c.egg-info", tooLong), list("a_b.egg-info", "c")}, model.PinSourceUnclear},
	} {
		for kind, archive := range map[bool][]byte{false: tarball(t, tc.entries...), true: zipped(t, tc.entries...)} {
			needs, reason := archivedNeeds(t.Context(), archive, kind, "a-b")
			if needs != nil {
				reason = strings.Join(*needs, ", ")
			}
			if reason != tc.want {
				t.Errorf("%s, zip %t: %s", name, kind, reason)
			}
		}
	}
}

// Unpacking counts within the time of the search. What did not end is no answer for the next run.
func TestUnpackingHasTheTimeOfTheSet(t *testing.T) {
	ended, stop := context.WithCancel(t.Context())
	stop()
	entry := packed{name: "a_b-1.0/a_b.egg-info/requires.txt", text: "c\n"}
	for kind, archive := range map[bool][]byte{false: tarball(t, entry), true: zipped(t, entry)} {
		if needs, reason := archivedNeeds(ended, archive, kind, "a-b"); needs != nil || reason != model.PinTime {
			t.Errorf("zip %t: %v %s", kind, needs, reason)
		}
	}
	now := time.Now().UTC()
	c := NewCandidateClient(now, false, stubTransport(nil))
	c.UseRegistry(NewRegistry(stubTransport(nil), testStore(t, t.TempDir(), now, time.Hour), now, false, 0))
	c.StartPythonSet()
	reads := 0
	file := releaseFile{digest: shaOf(nil), reasons: []string{model.PinSourceUnclear},
		fetch: func(context.Context) ([]byte, string) { return nil, "" },
		read: func(bounded context.Context, _ []byte) (*[]string, string) {
			reads++
			if _, limited := bounded.Deadline(); !limited {
				t.Error("reading has no limit of time")
			}
			time.Sleep(time.Millisecond)
			return nil, model.PinTime
		}}
	for range 2 {
		if _, reason := c.statedNeeds(t.Context(), "a-b", "1.0", file); reason != model.PinTime {
			t.Error(reason)
		}
	}
	if reads != 2 || c.setTime < 2*time.Millisecond {
		t.Errorf("read %d times in %s", reads, c.setTime)
	}
}

// A saved answer counts only when its kind of file can give it. Otherwise the file is asked again.
func TestChangedAnswersOfTheCache(t *testing.T) {
	now := time.Now().UTC()
	archive := []string{model.PinSourceUnclear, model.PinSourceUnread, model.PinSourceLimit}
	for body, valid := range map[string]bool{
		`{"needs":["c"]}`: true, `{"needs":[]}`: true, `{"reason":"source_unclear"}`: true,
		`{}`: false, `{"needs":["c"],"reason":"foo"}`: false, `{"needs":["c"],"reason":"source_unclear"}`: false,
		`{"reason":"release_identity_unverified"}`: false, `{"reason":"set_time"}`: false, `{"needs":["d","c"]}`: false,
	} {
		store, digest, asked := testStore(t, t.TempDir(), now, time.Hour), shaOf([]byte("file")), 0
		key := neededKey("a-b", "1.0", digest)
		store.Put("needs/"+cachedir.Key("https://"+PyPIFiles, key)+".json", cachedir.Entry{Source: cachedir.ReleaseFiles, Request: key,
			Origin: "https://" + PyPIFiles, FetchedAt: now, Status: 200, Body: []byte(body)})
		c := NewCandidateClient(now, false, stubTransport(nil))
		c.UseRegistry(NewRegistry(stubTransport(nil), store, now, false, 0))
		c.StartPythonSet()
		c.statedNeeds(t.Context(), "a-b", "1.0", releaseFile{digest: digest, reasons: archive,
			fetch: func(context.Context) ([]byte, string) { asked++; return []byte("file"), "" },
			read:  func(context.Context, []byte) (*[]string, string) { return &[]string{}, "" }})
		if (asked == 0) != valid {
			t.Errorf("%s: asked %d times", body, asked)
		}
	}
}

// The run has a total for all documents. When that is used up, the archive is not called too large.
func TestTotalOfTheRunIsUsedUp(t *testing.T) {
	archive := tarball(t, packed{name: "a_b-1.0/a_b.egg-info/requires.txt", text: "c\n"})
	for left, want := range map[int64]string{0: "metadata_limit", 100: "metadata_limit", 1 << 30: ""} {
		c := NewCandidateClient(time.Now(), false, sourceOf("a_b-1.0.tar.gz", archive))
		c.limits.metadata = left
		if _, reason := c.sourceArchive(t.Context(), "https://files.pythonhosted.org/packages/a1/a_b-1.0.tar.gz"); reason != want {
			t.Errorf("%d bytes left: %q", left, reason)
		}
	}
	if !slices.Contains(sourceReasons, "metadata_limit") {
		t.Error("a saved run cannot have the reason")
	}
}

// A condition has to be whole by itself, so that joining it to another one keeps its meaning.
func TestConditionsOfASource(t *testing.T) {
	for text, readable := range map[string]bool{
		"[dev:python_version > \"3\") or (python_version < \"2\"]\nb\n":     false,
		"[:(python_version > \"3\"]\nb\n":                                   false,
		"[:python_version]\nb\n":                                            false,
		"[:os_name == 'nt']\nb; python_version > '3') or (os_name == 'x'\n": false,
		"[dev:(python_version > \"3\" or os_name == 'nt')]\nb\n":            true,
	} {
		if needs, reason := sourceRequirements([]byte(text)); (needs != nil) != readable {
			t.Errorf("%q: %v %s", text, needs, reason)
		}
	}
}
