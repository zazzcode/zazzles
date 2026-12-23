package cli

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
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

// TestMeasuredPythonMarkers: --runtime-evidence binds the markers to the application's Python,
// while pip-audit reads them for its own. A package that only the application installs is named.
func TestMeasuredPythonMarkers(t *testing.T) {
	parallel(t)
	// Nothing here tells whether zz-windows is installed; zz-two has one version per Python.
	const pins = "flask==3.1.3\ntomli==2.0.1; python_version < '3.11'\nzz-new==1.0.0; python_version >= '3.12'\n" +
		"zz-windows==1.0.0; platform_system == 'Windows'\nzz-two==1.0.0; python_version < '3.12'\nzz-two == 2.0.0; python_version >= '3.12'\n"
	const report = `{"dependencies":[{"name":"flask","version":"3.1.3","vulns":[]},{"name":"zz-two","version":"1.0","vulns":[]}],"fixes":[]}`
	for _, tc := range []struct {
		name           string
		versions       []string
		measured, left string
	}{
		{"one release", []string{"3.13.1"}, "3.13.1", "pip-audit ran on Python 3.11.4 and left out packages that the measured Python 3.13.1 installs. They were not audited: zz-new 1.0.0, zz-two 2.0.0"},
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
			if tc.left == "" && strings.Contains(limits, "left out") || tc.left != "" && !slices.Contains(f.Limits, ". (python): "+tc.left) && !slices.Contains(f.Limits, tc.left) {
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

// TestLeftOutSeveralInputs: a release that pip-audit audited in one file is not left out because
// another file lists it for the application's Python only. A skipped package was not audited.
func TestLeftOutSeveralInputs(t *testing.T) {
	const audited = `{"dependencies":[{"name":"zz-lib","version":"2.0","vulns":[]},{"name":"zz-skip","skip_reason":"not on PyPI"},{"name":"zz-private","skip_reason":"not on PyPI"}]}`
	b := bundle{Raw: map[string][]byte{
		"base.txt": []byte("zz-lib==2.0.0\nzz-skip==1.0.0\nzz-private==1.0.0; python_version >= '3.10'\n"), "base.json": []byte(audited),
		"dev.txt":  []byte("zz-lib==2.0.0; python_version >= '3.12'\nzz-lib==3.0.0; python_version >= '3.12'\nzz-skip==2.0.0; python_version >= '3.12'\n"),
		"dev.json": []byte(`{"dependencies":[]}`),
	}}
	input := func(name string) pythonRun {
		return pythonRun{Source: name + ".txt", Snapshot: &model.Input{Path: name + ".txt"}, Pass: &passRun{Input: model.Input{Path: name + ".json"}}}
	}
	p := projectRun{Project: model.Project{Markers: &model.PythonMarkers{Version: "3.11", Measured: "3.13.1"}}, Python: []pythonRun{input("base"), input("dev")}}
	if got, want := b.leftOutForMeasured(p), []string{"zz-lib 3.0.0", "zz-skip 2.0.0"}; !slices.Equal(got, want) {
		t.Errorf("left out %v, want %v", got, want)
	}
}

// TestLeftOutText: a long list is cut with a count, and a name cannot end its code span.
func TestLeftOutText(t *testing.T) {
	var names []string
	for i := range 12 {
		names = append(names, fmt.Sprintf("zz-%02d 1.0.0", i))
	}
	got := leftOutText(&model.PythonMarkers{Version: "3.11.4", Measured: "3.13.1"}, names)
	if !strings.HasSuffix(got, "zz-09 1.0.0; and 2 more") {
		t.Errorf("limit %q", got)
	}
	if got := quoted("zz`[a](b)"); got != "`zz'[a](b)`" {
		t.Errorf("quoted %q", got)
	}
}

// TestCompareMeasuredPythonBundles: saved bundles carry the pins and both Pythons into the
// comparison. No case where pip-audit and the application install different things clears a row.
func TestCompareMeasuredPythonBundles(t *testing.T) {
	parallel(t)
	fakeTools(t)
	const vulnerable = `{"dependencies":[{"name":"requests","version":"2.32.3","vulns":[{"id":"PYSEC-2026-1872","fix_versions":["2.32.4"],"aliases":["CVE-2024-47081"]}]}],"fixes":[]}`
	const fixed = `{"dependencies":[{"name":"requests","version":"2.32.4","vulns":[]}],"fixes":[]}`
	const nothing = `{"dependencies":[],"fixes":[]}`
	const perPython = "requests==2.32.3; python_version < '3.10'\nrequests==2.32.4; python_version >= '3.10'\n"
	const legacy = "requests==2.32.3; python_version < '3.10'\n"
	const spaced = "requests == 2.32.3 ; python_version < '3.10'\n"
	const newOnly = "requests==2.32.4; python_version >= '3.12'\n"
	const onlyTool, onlyApp = "; python_version < '3.12'\n", "; python_version >= '3.12'\n"
	const latePatch = "; python_full_version >= '3.11.3' and python_version < '3.12'\n"
	older := strings.Replace(vulnerable, "2.32.3", "2.32.2", 1)
	bundle := func(tool, measured, pins, report string) string {
		record := filepath.Join(t.TempDir(), "runtime.json")
		put(t, record, fmt.Appendf(nil, `{"schema":"zazzles.audit.runtime-observation/v1","project":".","environment":"app","runtime":"python","version":%q}`, measured))
		return pythonBundleWith(t, tool, pins, report, func(string) []string { return []string{"--runtime-evidence", record} })
	}
	for _, tc := range []struct{ name, before, after, want, reason string }{
		{"the fix clears", bundle("3.9.2", "3.9.2", "requests==2.32.3\n", vulnerable), bundle("3.9.2", "3.13.1", "requests==2.32.4\n", fixed), "cleared", ""},
		{"one version per Python", bundle("3.9.2", "3.9.2", perPython, vulnerable), bundle("3.9.2", "3.13.1", perPython, vulnerable), "remaining", ""},
		{"dropped by its marker", bundle("3.9.2", "3.9.2", legacy, vulnerable), bundle("3.13.1", "3.13.1", legacy, nothing), "inconclusive", compare.ReasonPinDroppedByMarker},
		{"dropped by its marker, written with spaces", bundle("3.9.2", "3.9.2", spaced, vulnerable), bundle("3.13.1", "3.13.1", spaced, nothing), "inconclusive", compare.ReasonPinDroppedByMarker},
		{"left out by pip-audit", bundle("3.11.4", "3.13.1", "requests==2.32.3\n", vulnerable), bundle("3.11.4", "3.13.1", newOnly, nothing), "inconclusive", compare.ReasonAuditPythonDiffers},
		{"left out by pip-audit, written with spaces", bundle("3.11.4", "3.13.1", "requests==2.32.3\n", vulnerable), bundle("3.11.4", "3.13.1", strings.Replace(newOnly, "==", " == ", 1), nothing), "inconclusive", compare.ReasonAfterGraphIncomplete},
		// The audit tool's Python installs these pins and the application's does not.
		{"only the audit tool installs it, still affected", bundle("3.11.4", "3.13.1", "requests==2.32.2"+onlyTool, older), bundle("3.11.4", "3.13.1", "requests==2.32.3"+onlyTool, vulnerable), "inconclusive", compare.ReasonAuditPythonDiffers},
		{"only the audit tool installs it, no file changed", bundle("3.11.4", "3.13.1", "requests==2.32.3"+onlyTool, vulnerable), bundle("3.11.4", "3.13.1", "requests==2.32.3"+onlyTool, nothing), "inconclusive", compare.ReasonAuditPythonDiffers},
		{"only a later patch of the audit tool's line installs it", bundle("3.11", "3.13.1", "requests==2.32.2"+latePatch, older), bundle("3.11", "3.13.1", "requests==2.32.3"+latePatch, vulnerable), "inconclusive", compare.ReasonAuditPythonDiffers},
		{"extras, one version per Python", bundle("3.11.4", "3.13.1", "requests[socks]==2.32.3\n", vulnerable), bundle("3.11.4", "3.13.1", "requests[socks]==2.32.4"+onlyTool+"requests[socks]==2.32.3"+onlyApp, fixed), "inconclusive", ""},
		{"left out before, then audited", bundle("3.11.4", "3.13.1", "requests==2.32.3"+onlyApp, nothing), bundle("3.13.1", "3.13.1", "requests==2.32.3"+onlyApp, vulnerable), "inconclusive", compare.ReasonAuditPythonDiffers},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, rows, _ := compareStream(t, tc.before, tc.after)
			rows = slices.DeleteFunc(rows, func(r compare.Row) bool { return r.Kind != compare.KindAdvisory })
			if len(rows) == 0 || slices.ContainsFunc(rows, func(r compare.Row) bool {
				return r.Outcome != tc.want || tc.reason != "" && !slices.Contains(r.Reasons, tc.reason)
			}) {
				t.Fatalf("rows %+v, want %s %s", rows, tc.want, tc.reason)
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
