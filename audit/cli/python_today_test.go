package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// lockedPackage is a made-up package of a lockfile: its version, the version that fixes its advisory, "" for
// none, its CVSS score, and its releases with their Requires-Python.
type lockedPackage struct {
	name, version, fixed, score string
	releases                    map[string]string
}

// pythonLockfile writes the packages in the form of a tool. Each one is a dependency of the project.
func pythonLockfile(file, requires string, packages []lockedPackage) string {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	stated := func(key string) {
		if requires != "" {
			line("%s = %q", key, requires)
		}
	}
	each := func(table string, fields ...string) {
		for _, p := range packages {
			line("[[%s]]\nname = %q\nversion = %q\n%s", table, p.name, p.version, strings.Join(fields, "\n"))
		}
	}
	switch file {
	case "uv.lock":
		line("version = 1\nrevision = 3")
		stated("requires-python")
		each("package", `source = { registry = "https://pypi.org/simple" }`)
	case "poetry.lock":
		each("package", `groups = ["main"]`)
		line("[metadata]\nlock-version = \"2.1\"")
		stated("python-versions")
	case "pdm.lock":
		line("[metadata]\nlock_version = \"4.6.0\"\ngroups = [\"default\"]\n[[metadata.targets]]")
		stated("requires_python")
		each("package", `groups = ["default"]`, `files = [{url = "https://files.pythonhosted.org/packages/made/up.whl"}]`)
	case "pylock.toml":
		line("lock-version = \"1.0\"\ndefault-groups = [\"default\"]")
		stated("requires-python")
		each("packages", `dependencies = []`, `wheels = [{url = "https://files.pythonhosted.org/packages/made/up.whl"}]`)
	case "Pipfile.lock":
		var rows []string
		for _, p := range packages {
			rows = append(rows, fmt.Sprintf(`%q:{"version":"==%s","index":"pypi"}`, p.name, p.version))
		}
		return strings.Replace(pipfileLockOn(strings.TrimPrefix(requires, "==")), `"default":{}`, `"default":{`+strings.Join(rows, ",")+`}`, 1)
	}
	return b.String()
}

// madePyPI serves the releases of the packages.
func madePyPI(t *testing.T, packages []lockedPackage) adviceTransport {
	return func(req *http.Request) (*http.Response, error) {
		parts := strings.Split(strings.Trim(req.URL.Path, "/"), "/")
		at := slices.IndexFunc(packages, func(p lockedPackage) bool { return len(parts) > 2 && p.name == parts[1] })
		if req.URL.Host != "pypi.org" || at < 0 {
			t.Errorf("unexpected request: %s", req.URL)
			return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
		}
		p := packages[at]
		files := map[string]any{}
		for version, requires := range p.releases {
			files[version] = []map[string]any{{"filename": p.name + "-" + version + "-py3-none-any.whl", "requires_python": requires,
				"yanked": false, "digests": map[string]string{"sha256": strings.Repeat("a", 64)}}}
		}
		doc := map[string]any{"info": map[string]any{"name": p.name}, "releases": files}
		if len(parts) == 4 {
			doc = map[string]any{"urls": files[parts[2]], "info": map[string]any{"name": p.name, "version": parts[2],
				"requires_dist": []string{}, "requires_python": p.releases[parts[2]]}}
		}
		data, err := json.Marshal(doc)
		if err != nil {
			t.Error(err)
		}
		return releaseReply(data)
	}
}

// lockedPythonRun audits a project with one lockfile. python is the .python-version, and requires the
// Requires-Python of the project and of the lockfile. Without both the version is not known.
func lockedPythonRun(t *testing.T, file, python, requires string, packages []lockedPackage) string {
	t.Helper()
	var declared []string
	for _, p := range packages {
		declared = append(declared, p.name+">="+p.version)
	}
	files := map[string]string{"pyproject.toml": projectFile(requires, declared...), file: pythonLockfile(file, requires, packages)}
	if python != "" {
		files[".python-version"] = python + "\n"
	}
	return lockfilesRun(t, files, map[string][]lockedPackage{file: packages})
}

func projectFile(requires string, declared ...string) string {
	var quoted []string
	for _, d := range declared {
		quoted = append(quoted, fmt.Sprintf("%q", d))
	}
	manifest := "[project]\nname = \"made-app\"\nversion = \"0.1.0\"\ndependencies = [" + strings.Join(quoted, ", ") + "]\n"
	if requires != "" {
		manifest += fmt.Sprintf("requires-python = %q\n", requires)
	}
	return manifest
}

// lockfilesRun audits a project of these files. vulnerable has the packages with an advisory by lockfile.
func lockfilesRun(t *testing.T, files map[string]string, vulnerable map[string][]lockedPackage) string {
	t.Helper()
	fakeTools(t)
	dir := t.TempDir()
	target, out := filepath.Join(dir, "target"), filepath.Join(dir, "out")
	for name, text := range files {
		put(t, filepath.Join(target, name), []byte(text))
	}
	args := []string{"ingest", "--target", target, "--sources", "osv", "--remediation-facts", "--out", out}
	var all []lockedPackage
	for _, file := range slices.Sorted(maps.Keys(vulnerable)) {
		var found []string
		for _, p := range vulnerable[file] {
			at := slices.IndexFunc(all, func(o lockedPackage) bool { return o.name == p.name && o.version == p.version })
			if at < 0 {
				at, all = len(all), append(all, p)
			}
			end := fmt.Sprintf(`{"fixed":%q}`, p.fixed)
			if p.fixed == "" {
				end = `{"last_affected":"99"}`
			}
			found = append(found, fmt.Sprintf(`{"package":{"name":%[1]q,"version":%[2]q,"ecosystem":"PyPI"},"groups":[{"ids":["PYSEC-2026-%[3]d"],"max_severity":%[4]q}],`+
				`"vulnerabilities":[{"id":"PYSEC-2026-%[3]d","affected":[{"package":{"name":%[1]q,"ecosystem":"PyPI"},"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},%[5]s]}]}]}]}`,
				p.name, p.version, 101+at, p.score, end))
		}
		raw := filepath.Join(dir, file+".osv.json")
		put(t, raw, []byte(`{"results":[{"source":{"type":"lockfile"},"packages":[`+strings.Join(found, ",")+`]}]}`))
		args = append(args, "--osv-python", ".::"+file+"="+raw)
	}
	env := lifecycleEnv()
	env.publicPyPIDefaults = func(string) bool { return true }
	env.advisoryTransport, env.packageTransport = adviceTransport(noAdvisoryLookup), madePyPI(t, all)
	expect(t, 0, env, args...)

	again := filepath.Join(dir, "again")
	expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", filepath.Join(out, "raw"), "--out", again)
	for _, name := range []string{"findings.json", companionName, planName, planPageName, "digest.md"} {
		if !bytes.Equal(get(t, filepath.Join(out, name)), get(t, filepath.Join(again, name))) {
			t.Errorf("a replay changes %s", name)
		}
	}
	return out
}

// planSteps lists the steps of a project as "package version", with the runtime that a step waits for.
func planSteps(p remediationplan.Project) []string {
	var steps []string
	for _, s := range p.Steps {
		step := s.Moves[0].Name + " " + s.Moves[0].To
		if s.Runtime.State != remediationplan.RuntimeMet {
			step += " " + s.Runtime.State
		}
		steps = append(steps, step)
	}
	slices.Sort(steps)
	return steps
}

var rootedLocks = []string{"uv.lock", "poetry.lock", "pdm.lock", "pylock.toml"}

// On a Python that is not due, the steps, the counts, what stays open and the severity at the end are one answer. It
// is the same whether the lockfile names that Python or only a lowest one.
func TestPythonCountsAgreeWithTheSteps(t *testing.T) {
	parallel(t)
	kestrel := lockedPackage{"kestrel", "1.0.0", "2.0.0", "7.5", map[string]string{"1.0.0": ">=3.8", "2.0.0": ">=3.9"}}
	plover := lockedPackage{"plover", "1.4.0", "1.4.1", "9.8", map[string]string{"1.4.0": "", "1.4.1": ">=3.12.2"}}
	wren := lockedPackage{"wren", "0.3.0", "", "5.0", map[string]string{"0.3.0": ">=3.8", "0.4.0": ">=3.9"}}
	heron := lockedPackage{"heron", "3.1.0", "4.0.0", "7.5", map[string]string{"3.1.0": "", "4.0.0": ">=3.13"}}
	for _, tc := range []struct {
		name     string
		packages []lockedPackage
		steps    []string
		cleared  int
		end      remediationplan.SeverityRow
		open     []string
		upgrade  string
	}{
		{"each fix runs on it", []lockedPackage{kestrel, plover}, []string{"kestrel 2.0.0", "plover 1.4.1"}, 2, remediationplan.SeverityRow{}, nil, ""},
		{"one has no fix", []lockedPackage{kestrel, plover, wren}, []string{"kestrel 2.0.0", "plover 1.4.1"}, 2, remediationplan.SeverityRow{Moderate: 1}, []string{"wren"}, ""},
		{"a fix needs a newer Python", []lockedPackage{heron, kestrel}, []string{"heron 4.0.0 needed", "kestrel 2.0.0"}, 1, remediationplan.SeverityRow{High: 1}, []string{"heron"},
			facts.UpgradeNeededByStep},
	} {
		for _, file := range rootedLocks {
			t.Run(tc.name+", "+file, func(t *testing.T) {
				var first remediationplan.Project
				for i, requires := range []string{"==3.12.4", ">=3.9"} {
					out := lockedPythonRun(t, file, "3.12.4", requires, tc.packages)
					p := onlyProject(t, out)
					if p.NoPlan != nil || p.Beside == nil || len(p.Ends) == 0 || len(p.Beside.Severity) == 0 {
						t.Fatalf("%s: no plan %+v", requires, p.NoPlan)
					}
					if got := planSteps(p); !slices.Equal(got, tc.steps) {
						t.Errorf("%s: steps %q, want %q", requires, got, tc.steps)
					}
					end := p.Ends[len(p.Ends)-1]
					if end.Cleared.Value == nil || *end.Cleared.Value != tc.cleared || *p.Affected.Value != len(tc.packages) {
						t.Errorf("%s: cleared %+v of %+v, want %d", requires, end.Cleared, p.Affected, tc.cleared)
					}
					severity := p.Beside.Severity[len(p.Beside.Severity)-1]
					severity.At = ""
					if severity != tc.end {
						t.Errorf("%s: severity at the end %+v, want %+v", requires, severity, tc.end)
					}
					var open []string
					for _, s := range p.Beside.StaysOpen {
						open = append(open, s.Packages[0].Name)
					}
					if !slices.Equal(open, tc.open) {
						t.Errorf("%s: open %q, want %q", requires, open, tc.open)
					}
					base := baselineOf(t, out)
					if base.Upgrade != tc.upgrade || (len(base.Projections) > 0) != (tc.upgrade != "") {
						t.Errorf("%s: upgrade %q, projections %+v", requires, base.Upgrade, base.Projections)
					}
					page := htmlText(string(get(t, filepath.Join(out, planPageName))))
					if tc.open == nil && (strings.Contains(page, "is blocked") || strings.Contains(page, "Fixes 0 of")) {
						t.Errorf("%s: the page contradicts the steps", requires)
					}
					if i == 0 {
						first = p
						continue
					}
					// Only the text that states the version differs.
					if !reflect.DeepEqual(p.Steps, first.Steps) || !reflect.DeepEqual(p.Ends, first.Ends) || !reflect.DeepEqual(p.Parts, first.Parts) ||
						!reflect.DeepEqual(p.Units, first.Units) || !reflect.DeepEqual(p.Runtimes, first.Runtimes) ||
						!reflect.DeepEqual(p.Beside.Severity, first.Beside.Severity) || !reflect.DeepEqual(p.Beside.StaysOpen, first.Beside.StaysOpen) {
						t.Errorf("the plan depends on how the lockfile names Python:\n%+v\n%+v", first, p)
					}
				}
			})
		}
	}
}

// The saved project has the same plan with both ranges, also when one of its fixes needs a newer Python.
func TestPythonPlanOfBothRanges(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name     string
		registry adviceTransport
		cleared  int
		upgrade  string
	}{
		{"each fix runs on 3.12", pythonReleases(t, ">=3.9", ""), 3, ""},
		{"zz-tool needs 3.13", pythonFixtureRegistry(t, "python-eol-plan", nil), 2, facts.UpgradeNeededByStep},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var first remediationplan.Project
			for i, requires := range []string{">=3.9", "==3.12.4"} {
				out := pythonFixtureRun(t, "python-eol-plan", tc.registry, func(target string) {
					put(t, filepath.Join(target, ".python-version"), []byte("3.12.4\n"))
					for _, name := range []string{"pyproject.toml", "uv.lock"} {
						file := filepath.Join(target, name)
						put(t, file, bytes.Replace(get(t, file), []byte(`requires-python = ">=3.9"`), []byte(`requires-python = "`+requires+`"`), 1))
					}
				})
				p := onlyProject(t, out)
				if p.NoPlan != nil || len(p.Ends) == 0 {
					t.Fatalf("%s: no plan %+v", requires, p.NoPlan)
				}
				if end := p.Ends[len(p.Ends)-1].Cleared; len(p.Steps) != 3 || *end.Value != tc.cleared || *p.Affected.Value != 3 ||
					len(p.Beside.StaysOpen) != 3-tc.cleared || baselineOf(t, out).Upgrade != tc.upgrade {
					t.Errorf("%s: steps %q, cleared %d, open %+v", requires, planSteps(p), *end.Value, p.Beside.StaysOpen)
				}
				if by := p.Beside.Support[0].StatedBy; by == nil || by.File != ".python-version" || len(by.Others) > 0 { // both ranges allow 3.12.4
					t.Errorf("%s: the plan names %+v", requires, by)
				}
				if i == 0 {
					first = p
				} else if !reflect.DeepEqual(first.Steps, p.Steps) || !reflect.DeepEqual(first.Ends, p.Ends) || !reflect.DeepEqual(first.Beside, p.Beside) {
					t.Errorf("the plans differ:\n%+v\n%+v", first, p)
				}
			}
		})
	}
}

// A package has one release in the plan, whatever two releases Audit could choose.
func TestPythonPlanHasOneReleaseOfAPackage(t *testing.T) {
	parallel(t)
	bittern := func(fix, later string) []lockedPackage {
		return []lockedPackage{{"bittern", "1.0.0", "2.0.0", "7.5", map[string]string{"1.0.0": "", "2.0.0": fix, "2.1.0": later}}}
	}
	for _, tc := range []struct {
		name, python, requires, fix, later, step string
		cleared                                  int
	}{
		{"3.12, the later release states nothing", "3.12.4", ">=3.9", ">=3.9", "", "bittern 2.0.0", 1},
		{"3.9, the later release states nothing", "3.9.18", ">=3.9", ">=3.9", "", "bittern 2.0.0", 1},
		{"a lowest Python only", "", ">=3.12", ">=3.9", "", "bittern 2.0.0", 1},
		{"a line", "3.12", ">=3.9", ">=3.9", "", "bittern 2.0.0", 1},
		{"3.9, the fix needs a newer one", "3.9.18", ">=3.9", ">=3.10", "", "bittern 2.1.0", 1},
		{"3.12, the fix needs a newer one", "3.12.4", ">=3.9", ">=3.13", "", "bittern 2.1.0", 1},
		{"3.9, both need a newer one", "3.9.18", ">=3.9", ">=3.10", ">=3.10", "bittern 2.0.0 needed", 0},
		{"not known", "", "", ">=3.9", "", "bittern 2.1.0", 1},
		{"not known, both state one", "", "", ">=3.9", ">=3.9", "bittern 2.0.0 not_verified", 0},
	} {
		for _, file := range rootedLocks {
			t.Run(tc.name+", "+file, func(t *testing.T) {
				p := onlyProject(t, lockedPythonRun(t, file, tc.python, tc.requires, bittern(tc.fix, tc.later)))
				if got := planSteps(p); p.NoPlan != nil || !slices.Equal(got, []string{tc.step}) {
					t.Fatalf("no plan %+v, steps %q, want %q", p.NoPlan, got, tc.step)
				}
				if end := p.Ends[len(p.Ends)-1].Cleared; end.Value == nil || *end.Value != tc.cleared {
					t.Errorf("cleared %+v, want %d", end, tc.cleared)
				}
			})
		}
	}
}

// A Pipfile.lock does not say which package brought in which, so it has no steps, whatever its Python is.
func TestPipfileLockHasNoSteps(t *testing.T) {
	parallel(t)
	ibis := []lockedPackage{{"ibis", "1.0.0", "2.0.0", "7.5", map[string]string{"1.0.0": "", "2.0.0": ">=3.9"}}}
	for _, python := range []string{"3.12.4", "3.9.18"} {
		out := lockedPythonRun(t, "Pipfile.lock", python, "=="+python, ibis)
		if p := onlyProject(t, out); p.NoPlan == nil || p.NoPlan.Reason != remediationplan.NoPlanPinsWithoutOrder || len(p.Steps) != 0 {
			t.Errorf("%s: no plan %+v, steps %q", python, p.NoPlan, planSteps(p))
		}
	}
}

// Pinned packages are judged on the Python that pip-audit ran on, not on the one of the project. This run has
// neither, so a need stays open.
func TestPinsAreNotMovedToTheProjectsPython(t *testing.T) {
	parallel(t)
	fakeTools(t)
	dir := t.TempDir()
	target, out, raw := filepath.Join(dir, "target"), filepath.Join(dir, "out"), filepath.Join(dir, "pip.json")
	put(t, filepath.Join(target, "requirements.txt"), []byte("sanderling==1.0.0\n"))
	put(t, filepath.Join(target, ".python-version"), []byte("3.9.18\n"))
	put(t, raw, []byte(`{"dependencies":[{"name":"sanderling","version":"1.0.0","vulns":[{"id":"PYSEC-2026-101","fix_versions":["2.0.0"]}]}],"fixes":[]}`))
	env := lifecycleEnv()
	env.publicPyPIDefaults = func(string) bool { return true }
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	releases := madePyPI(t, []lockedPackage{{name: "sanderling", releases: map[string]string{"1.0.0": "", "2.0.0": ">=3.10"}}})
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		if strings.HasPrefix(req.URL.Path, "/simple/") {
			// The search for a set of versions asks the index. It has no part in this.
			return noAdvisoryLookup(req)
		}
		return releases(req)
	})
	expect(t, 0, env, "ingest", "--target", target, "--sources", "osv", "--remediation-facts", "--pip-all", ".::requirements.txt="+raw, "--out", out)
	entry := readRecommendationCompanion(t, out).Candidates[0]
	if entry.Runtime.Current != "3.9.18" || len(entry.Assessments) != 1 || entry.Assessments[0].Status != "unknown" || entry.Plan != nil {
		t.Errorf("runtime %+v, assessments %+v, plan %+v", entry.Runtime, entry.Assessments, entry.Plan)
	}
}

// A lockfile that names an exact release keeps it when the project states only the line.
func TestLockedPythonReleaseIsKept(t *testing.T) {
	parallel(t)
	for _, file := range rootedLocks {
		dunlin := []lockedPackage{{"dunlin", "1.0.0", "1.0.1", "2.0", map[string]string{"1.0.0": "", "1.0.1": ">=3.12.3"}}}
		if p := onlyProject(t, lockedPythonRun(t, file, "3.12", "==3.12.7", dunlin)); !slices.Equal(planSteps(p), []string{"dunlin 1.0.1"}) {
			t.Errorf("%s on 3.12.7: %q", file, planSteps(p))
		}
		// Any 3.12 can run the project, so nobody knows whether this release runs there.
		if p := onlyProject(t, lockedPythonRun(t, file, "3.12", ">=3.9", dunlin)); len(p.Steps) != 0 {
			t.Errorf("%s on a line: %q", file, planSteps(p))
		}
	}
}
