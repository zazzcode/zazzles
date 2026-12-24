package cli

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
)

// TestPythonWheelNote: a native package without a wheel for the proposed Python is named with the
// first release that has one. The plan stays the same, and a bundle of an earlier build, which
// read no wheels, has no note.
func TestPythonWheelNote(t *testing.T) {
	parallel(t)
	file := func(name string) string {
		return fmt.Sprintf(`{"digests":{"sha256":%q},"filename":%q,"requires_python":"","yanked":false}`, strings.Repeat("a", 64), name)
	}
	for _, tc := range []struct {
		name string
		// chosen are the files of zz-easy 1.0.1, the newest release.
		chosen []string
		want   string
	}{
		{"none for the line", []string{"zz_easy-1.0.1.tar.gz", "zz_easy-1.0.1-cp311-cp311-win32.whl"},
			"- Python wheels, `.` (python): no wheel for Python 3.15: `zz-easy 1.0.1` (no later stable release has one). Without a wheel, pip builds the package from source, which needs a compiler and can fail. Checked 3 packages; not known for 0 other."},
		{"one for the line", []string{"zz_easy-1.0.1.tar.gz", "zz_easy-1.0.1-cp315-cp315-win32.whl"}, ""},
		{"stable ABI", []string{"zz_easy-1.0.1.tar.gz", "zz_easy-1.0.1-cp39-abi3-win32.whl"}, ""},
		{"source only", []string{"zz_easy-1.0.1.tar.gz"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := pythonFixtureRegistry(t, "python-eol-plan", nil)
			registry := adviceTransport(func(req *http.Request) (*http.Response, error) {
				if req.URL.Path != "/pypi/zz-easy/json" {
					return base(req)
				}
				rows := func(names []string) string {
					var out []string
					for _, name := range names {
						out = append(out, file(name))
					}
					return "[" + strings.Join(out, ",") + "]"
				}
				body := `{"info":{"name":"zz-easy"},"releases":{"1.0.0":` + rows([]string{"zz_easy-1.0.0-py3-none-any.whl"}) + `,"1.0.1":` + rows(tc.chosen)
				return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body + "}}"))}, nil
			})
			out := pythonFixtureRun(t, "python-eol-plan", registry, nil)
			text := string(get(t, filepath.Join(out, "digest.md")))
			if tc.want == "" && strings.Contains(text, "Python wheels") || !strings.Contains(text, tc.want) {
				t.Fatalf("digest.md, want %q:\n%s", tc.want, text)
			}
			if page := get(t, filepath.Join(out, "report.html")); bytes.Contains(page, []byte("Python wheels")) != (tc.want != "") {
				t.Error("report.html does not show what digest.md shows")
			}
			replay := filepath.Join(t.TempDir(), "replay")
			env := lifecycleEnv()
			env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
			expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
			if string(get(t, filepath.Join(replay, "digest.md"))) != text {
				t.Error("raw replay changed digest.md")
			}
			// report writes digest.md and the page again from the stored records.
			expect(t, 0, env, "report", "--out", out)
			if string(get(t, filepath.Join(out, "digest.md"))) != text ||
				bytes.Contains(get(t, filepath.Join(out, "report.html")), []byte("Python wheels")) != (tc.want != "") {
				t.Error("report changed the notes")
			}
		})
	}
}

// TestPythonFloorNote: a locked package that does not support the lowest declared Python is named.
// zz-web needs 3.9.2 or later.
func TestPythonFloorNote(t *testing.T) {
	parallel(t)
	base := pythonFixtureRegistry(t, "python-eol-plan", nil)
	registry := adviceTransport(func(req *http.Request) (*http.Response, error) {
		resp, err := base(req)
		if err != nil || !strings.HasPrefix(req.URL.Path, "/pypi/zz-web/") || resp.StatusCode != 200 {
			return resp, err
		}
		data, err := io.ReadAll(resp.Body)
		resp.Body = io.NopCloser(bytes.NewReader(bytes.ReplaceAll(data, []byte(`"requires_python": ""`), []byte(`"requires_python": ">=3.9.2"`))))
		return resp, err
	})
	for _, tc := range []struct{ name, requires, line, floor string }{
		{"a line", `requires-python = ">=3.9"`, "", "3.9"},
		{"a patch below, with an upper bound", `requires-python = ">=3.9.1,<4.0"`, "", "3.9.1"},
		{"a patch that is enough, with an upper bound", `requires-python = ">=3.9.5,<4.0"`, "", ""},
		{"a line file installs the newest patch", "", "3.9\n", ""},
		{"an exact file", "", "3.9.1\n", "3.9.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := pythonFixtureRun(t, "python-eol-plan", registry, func(target string) {
				file := filepath.Join(target, "pyproject.toml")
				put(t, file, bytes.Replace(get(t, file), []byte(`requires-python = ">=3.9"`), []byte(tc.requires), 1))
				if tc.line != "" {
					put(t, filepath.Join(target, ".python-version"), []byte(tc.line))
				}
			})
			text := string(get(t, filepath.Join(out, "digest.md")))
			want := "- Python floor, `.` (python): the project declares Python `" + tc.floor + "`, but locked production packages do not support it: `zz-web 1.0.0` needs `>=3.9.2`."
			if tc.floor == "" && strings.Contains(text, "Python floor") || tc.floor != "" && !strings.Contains(text, want) {
				t.Fatalf("digest.md, want floor %q:\n%s", tc.floor, text)
			}
		})
	}
}

// TestTooNewNoteExclusion: a package that the project excludes from its own minimum waits for
// Audit's floor only.
func TestTooNewNoteExclusion(t *testing.T) {
	entry := &facts.ProjectCandidates{Plan: &facts.ConsolidatedPlan{}}
	for _, name := range []string{"zz-a", "zz-b"} {
		entry.Plan.Remaining = append(entry.Plan.Remaining, facts.RecommendationCopy{NextSteps: []facts.RecommendationStep{
			{Action: "upgrade-blocked", Package: name, Target: "1.0.1", Reason: "release_too_new:2026-12-22T09:00:00Z"}}})
	}
	got := tooNewNote(entry, &facts.ReleaseAgeRecord{Minutes: 3 * 1440, FloorMinutes: 1440, Exclude: []string{"zz-b"}})
	for _, want := range []string{"`zz-a 1.0.1` was published `2026-12-22T09:00:00Z` and can be installed from `2026-12-25T09:00:00Z`",
		"`zz-b 1.0.1` was published `2026-12-22T09:00:00Z` and can be installed from `2026-12-23T09:00:00Z`"} {
		if !strings.Contains(got, want) {
			t.Errorf("note %q lacks %q", got, want)
		}
	}
}

// TestTooNewNoteDependency: a fix that waits for a new package is in the list, with the time from
// which that package can be installed, in digest.md, the report and a raw replay.
func TestTooNewNoteDependency(t *testing.T) {
	entry := &facts.ProjectCandidates{Plan: &facts.ConsolidatedPlan{Remaining: []facts.RecommendationCopy{{NextSteps: []facts.RecommendationStep{
		{Action: "upgrade-blocked", Package: "zz-a", Target: "2.0.0", Reason: "dependency_too_new:zz-new 1.0.0 2026-12-22T09:00:00Z"},
		{Action: "upgrade-blocked", Package: "zz-c", Target: "2.0.0", Reason: "peer_incompatible"}}}}}}
	// The exclusion is of the package that waits, not of the fix.
	got := tooNewNote(entry, &facts.ReleaseAgeRecord{Minutes: 3 * 1440, FloorMinutes: 1440, Exclude: []string{"zz-new"}})
	want := "`zz-a 2.0.0` needs `zz-new 1.0.0`, which was published `2026-12-22T09:00:00Z` and can be installed from `2026-12-23T09:00:00Z`."
	if !strings.HasSuffix(got, " age. "+want) {
		t.Fatalf("note %q lacks %q", got, want)
	}

	fakeTools(t)
	project := ageProject{root: map[string]string{"zz-run": "^1.0.0"}, locked: map[string]map[string]string{"zz-run@1.0.0": nil},
		affected: [2]string{"zz-run", "<2.0.0"}}
	out := project.run(t, ageReleases{"zz-run": {"1.0.0": {}, "2.0.0": {deps: map[string]string{"zz-new": "^1.0.0"}}}, "zz-new": {"1.0.0": {age: "young"}}})
	replay := filepath.Join(t.TempDir(), "replay")
	expect(t, 0, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	published := fixedTime.Add(-2 * time.Hour)
	want = "`zz-run 2.0.0` needs `zz-new 1.0.0`, which was published `" + published.Format(time.RFC3339) + "` and can be installed from `" +
		published.Add(24*time.Hour).Format(time.RFC3339) + "`"
	for _, dir := range []string{out, replay} {
		if text := string(get(t, filepath.Join(dir, "digest.md"))); strings.Count(text, want) != 1 {
			t.Errorf("digest.md lacks %q:\n%s", want, text)
		}
		page := string(get(t, filepath.Join(dir, "report.html")))
		if !strings.Contains(page, "Fixes too new to install") || !strings.Contains(page, "<code>zz-run 2.0.0</code> needs <code>zz-new 1.0.0</code>, which was published") {
			t.Error("report.html does not list the fix")
		}
	}
}

// TestQuotedName: a package name in a note cannot end its code span.
func TestQuotedName(t *testing.T) {
	if got, want := quoted("zz`[a](b)"), "`zz'[a](b)`"; got != want {
		t.Errorf("name %q, want %q", got, want)
	}
}

// TestWheelNoteVersions: the note reads the installed version when nothing moves it, names the
// first later release with a wheel, and counts what it could not check.
func TestWheelNoteVersions(t *testing.T) {
	record := freshness.CandidatePackage{Complete: true, WheelsRead: true, Releases: map[string]freshness.CandidateRelease{
		"22.10.2":  {Wheels: []string{"cp310-cp310", "cp311-cp311"}},
		"24.2.1":   {Wheels: []string{"cp313-cp313"}},
		"26.1.0":   {Wheels: []string{"cp315-cp315"}, Ineligible: "release_yanked"},
		"26.8.0b1": {Wheels: []string{"cp315-cp315"}},
		"26.9.0":   {Wheels: []string{"cp314-cp314", "cp315-cp315"}},
		"27.1.0":   {Wheels: []string{"cp315-cp315"}},
	}}
	old := record
	old.WheelsRead = false
	entry := &facts.ProjectCandidates{Runtime: &facts.RuntimeBaseline{Recommended: "3.15.x", Projections: []facts.RuntimeProjection{{Line: "3.15"}}}}
	installed := []publisher.Installed{{Name: "gevent", Version: "22.10.2"}, {Name: "zz-unread", Version: "1.0.0"}}
	note := func(record freshness.CandidatePackage) string {
		b := bundle{candidates: &candidateEvidence{}}
		b.candidates.snapshot.Registries = map[string]freshness.CandidatePackage{freshness.RegistryCandidateKey("python", "gevent"): record}
		return b.wheelNote(entry, installed)
	}
	if got := note(record); !strings.HasPrefix(got, "no wheel for Python 3.15: `gevent 22.10.2` (first stable release with one: `26.9.0`).") ||
		!strings.HasSuffix(got, "Checked 1 package; not known for 1 other.") {
		t.Errorf("note %q", got)
	}
	if got := note(old); got != "" {
		t.Errorf("a record of an earlier build gives %q", got)
	}
	entry.Runtime.Projections = nil
	if got := note(record); got != "" {
		t.Errorf("without a proposed Python: %q", got)
	}
}
