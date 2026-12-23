package cli

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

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
			"- Python wheels, `.` (python): no wheel for Python 3.15: `zz-easy 1.0.1` (no later release has one). Without a wheel, pip builds the package from source, which needs a compiler and can fail. Checked 3 packages; not known for 0 other."},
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
		})
	}
}

// TestPythonFloorNote: a locked package that does not support the lowest declared Python is named.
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
	out := pythonFixtureRun(t, "python-eol-plan", registry, nil)
	if text := string(get(t, filepath.Join(out, "digest.md"))); !strings.Contains(text, "- Python floor, `.` (python): the project declares Python `3.9`, but locked production packages do not support it: `zz-web 1.0.0` needs `>=3.9.2`.") {
		t.Fatalf("digest.md:\n%s", text)
	}
}

// TestMeasuredPythonMarkers: --runtime-evidence binds the markers to the application's Python,
// while pip-audit reads them for its own. A package that only the application installs is named.
func TestMeasuredPythonMarkers(t *testing.T) {
	parallel(t)
	const pins = "flask==3.1.3\ntomli==2.0.1; python_version < '3.11'\nzz-new==1.0.0; python_version >= '3.12'\n"
	const report = `{"dependencies":[{"name":"flask","version":"3.1.3","vulns":[]}],"fixes":[]}`
	for _, tc := range []struct {
		name           string
		versions       []string
		measured, left string
	}{
		{"one release", []string{"3.13.1"}, "3.13.1", "pip-audit ran on Python 3.11.4 and left out packages that the measured Python 3.13.1 installs. They were not audited: zz-new 1.0.0"},
		{"two releases", []string{"3.13.1", "3.10.2"}, "", ""},
		{"none", nil, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			out := pythonBundleWith(t, "3.11.4", pins, report, func(target string) []string {
				var args []string
				for i, version := range tc.versions {
					record := filepath.Join(dir, fmt.Sprintf("runtime-%d.json", i))
					put(t, record, fmt.Appendf(nil, `{"schema":"zazzles.audit.runtime-observation/v1","project":".","environment":"env%d","runtime":"python","version":%q}`, i, version))
					args = append(args, "--runtime-evidence", record)
				}
				return args
			})
			f := findings(t, out)
			if got := f.Projects[0].Markers; got.Version != "3.11.4" || got.Measured != tc.measured {
				t.Fatalf("markers %+v, want measured %q", got, tc.measured)
			}
			limits := strings.Join(f.Limits, "\n")
			if tc.left == "" && strings.Contains(limits, "left out") || !strings.Contains(limits, tc.left) {
				t.Errorf("limits %q, want %q", limits, tc.left)
			}
			replay := filepath.Join(t.TempDir(), "replay")
			expect(t, 0, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
			if !bytes.Equal(get(t, filepath.Join(out, "findings.json")), get(t, filepath.Join(replay, "findings.json"))) {
				t.Error("raw replay changed findings.json")
			}
		})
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
	if got := note(record); !strings.HasPrefix(got, "no wheel for Python 3.15: `gevent 22.10.2` (first release with one: `26.9.0`).") ||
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
