package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// measuredPythonRun audits a Python project that has vulnerable packages, with measured releases.
func measuredPythonRun(t *testing.T, versions ...string) string {
	t.Helper()
	return measuredPythonRunOn(t, nil, versions...)
}

// measuredPythonRunOn does it after edit changed the project.
func measuredPythonRunOn(t *testing.T, edit func(target string), versions ...string) string {
	t.Helper()
	target := runtimeFixtureTarget(t, "python-eol-plan", edit)
	found := get(t, filepath.Join(target, "osv-python.json"))
	if err := os.Remove(filepath.Join(target, "osv-python.json")); err != nil {
		t.Fatal(err)
	}
	fakeAuditTool(t, fakeTool{tool: "osv-scanner", version: "2.7.1", raw: found, exit: 1})
	out := filepath.Join(t.TempDir(), "out")
	env := lifecycleEnv()
	env.publicPyPIDefaults = func(string) bool { return true }
	env.advisoryTransport, env.packageTransport = adviceTransport(noAdvisoryLookup), pythonFixtureRegistry(t, "python-eol-plan", nil)
	expect(t, 0, env, append([]string{"run", "--target", target, "--out", out, "--no-input", "--sources", "osv", "--remediation-facts"},
		measuredFlags(t, "python", versions...)...)...)
	return out
}

var pageTags = regexp.MustCompile(`<[^>]*>`)

// measuredFlags writes one record for each release, in an environment of its own.
func measuredFlags(t *testing.T, runtime string, versions ...string) []string {
	t.Helper()
	var flags []string
	for i, version := range versions {
		environment := []string{"production", "staging"}[i]
		file := observationRecord(t, t.TempDir(), environment+".json", ".", runtime, version)
		put(t, file, []byte(strings.Replace(string(get(t, file)), `"production"`, `"`+environment+`"`, 1)))
		flags = append(flags, "--runtime-evidence", file)
	}
	return flags
}

// TestMeasuredReleaseInARun: a release that somebody measured is the version of today, also beside a pin, in remediation.json,
// the digest and the plan, for the three runtimes. Two that name different lines change nothing. Each run replays to its bytes.
func TestMeasuredReleaseInARun(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name            string
		run             func(t *testing.T, versions ...string) string
		measured, other string
		pin             facts.RuntimeStatement
		without         string
	}{
		{"node", func(t *testing.T, versions ...string) string {
			return nodeFixtureRun(t, "node-ordering", nil, measuredFlags(t, "node", versions...)...)
		}, "24.11.1", "22.11.0", facts.RuntimeStatement{File: ".nvmrc", Text: "18.19.0", Place: "pin"}, "18.19.0"},
		{"php", func(t *testing.T, versions ...string) string {
			return phpFixtureRun(t, "php-conflict", nil, measuredFlags(t, "php", versions...)...)
		}, "8.4.2", "8.3.1", facts.RuntimeStatement{File: "composer.json", Text: "8.1.27", Place: "pin"}, "8.1.27"},
		{"python", measuredPythonRun, "3.13.1", "3.12.7", facts.RuntimeStatement{File: ".python-version", Text: "3.9.18", Place: "pin"}, "3.9.18"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			out := tc.run(t, tc.measured)
			rt := baselineOf(t, out)
			if rt.Current != tc.measured || rt.CurrentBasis != "exact" || rt.CurrentSource != "measured:production" || rt.CurrentStatus != "supported" ||
				rt.Evaluated != rt.Current || rt.Upgrade != "" {
				t.Errorf("baseline %+v", rt)
			}
			if rt.StatedBy == nil || rt.StatedBy.RuntimeStatement != (facts.RuntimeStatement{Text: tc.measured, Place: "measured"}) ||
				!slices.Contains(rt.StatedBy.Others, tc.pin) {
				t.Errorf("stated by %+v", rt.StatedBy)
			}
			if want := "`" + tc.measured + "` (supported), from a measured release"; !strings.Contains(string(get(t, filepath.Join(out, digestName))), want) {
				t.Errorf("the digest does not say %q", want)
			}
			page := string(get(t, filepath.Join(out, planPageName)))
			for _, want := range []string{" " + tc.measured + ", from a measured release.", "Not used, and different: ", tc.pin.Text + " in " + tc.pin.File} {
				if !strings.Contains(pageTags.ReplaceAllString(page, ""), want) {
					t.Errorf("the page does not say %q", want)
				}
			}
			support := savedPlan(t, out).Projects[0].Beside.Support
			at := slices.IndexFunc(support, func(s remediationplan.Support) bool { return s.Name == tc.name })
			if at < 0 || support[at].StatedBy == nil || support[at].StatedBy.Version != tc.measured || support[at].StatedBy.File != "" {
				t.Errorf("the plan has %+v", support)
			}
			replaysExactly(t, out)

			out = tc.run(t, tc.measured, tc.other)
			rt = baselineOf(t, out)
			if rt.Current != tc.without || rt.StatedBy == nil || rt.StatedBy.RuntimeStatement != tc.pin || len(rt.Observed) != 2 ||
				!slices.Contains(rt.StatedBy.Others, facts.RuntimeStatement{Text: tc.other, Place: "measured"}) {
				t.Errorf("two lines were measured: %+v, stated by %+v", rt, rt.StatedBy)
			}
			replaysExactly(t, out)
		})
	}
}

// TestMeasuredReleaseThatEqualsThePin: the measured release is the source, also when a file names the same one.
func TestMeasuredReleaseThatEqualsThePin(t *testing.T) {
	parallel(t)
	rt := baselineOf(t, nodeFixtureRun(t, "node-ordering", nil, measuredFlags(t, "node", "18.19.0")...))
	if rt.Current != "18.19.0" || rt.CurrentSource != "measured:production" || rt.StatedBy == nil || rt.StatedBy.Place != "measured" || rt.Upgrade != "ended" {
		t.Errorf("%+v, stated by %+v", rt, rt.StatedBy)
	}
}

// TestMeasuredPHPThatIsTurnedOff: config.platform.php false stays not known, also beside a measured release.
func TestMeasuredPHPThatIsTurnedOff(t *testing.T) {
	parallel(t)
	out := phpFixtureRun(t, "php-conflict", withPHPPlatformDisabled(t), measuredFlags(t, "php", "8.4.2")...)
	if rt := baselineOf(t, out); rt.Current != "" || rt.CurrentSource != "platform-disabled" || rt.StatedBy != nil || len(rt.Observed) != 1 {
		t.Errorf("%+v, stated by %+v", rt, rt.StatedBy)
	}
	replaysExactly(t, out)
}

// TestFilesAheadOfWhatRuns: between a merge and the next deployment the files name a newer version than the one that was
// measured. The plan goes by the files, so it plans no upgrade that is done, and never one to an older line. The release that
// runs stands beside it. Once it is the newer one, it counts. The name of the runtime changes nothing.
func TestFilesAheadOfWhatRuns(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, measured, want, place string
		run                         func(t *testing.T, measured string) string
	}{
		{"node, the line that Audit would plan", "18.19.0", "24.11.1", "pin", func(t *testing.T, measured string) string {
			return nodeFixtureRun(t, "node-ordering", withFiles(t, map[string]string{".nvmrc": "24.11.1\n", "Dockerfile": "FROM node:24.11.1\n"}), measuredFlags(t, "node", measured)...)
		}},
		{"node, a newer line", "18.19.0", "26.1.0", "pin", func(t *testing.T, measured string) string {
			return nodeFixtureRun(t, "node-ordering", withFiles(t, map[string]string{".nvmrc": "26.1.0\n", "Dockerfile": "FROM node:26\n"}), measuredFlags(t, "node", measured)...)
		}},
		{"node, an image alone", "18.19.0", "26", "image", func(t *testing.T, measured string) string {
			return nodeFixtureRun(t, "node-ordering", withFiles(t, map[string]string{".nvmrc": "", "Dockerfile": "FROM node:26\n"}), measuredFlags(t, "node", measured)...)
		}},
		{"php", "8.1.27", "8.5.1", "pin", func(t *testing.T, measured string) string {
			return phpFixtureRun(t, "php-conflict", func(target string) {
				editJSON(t, filepath.Join(target, "composer.json"), func(doc map[string]any) {
					doc["config"] = map[string]any{"platform": map[string]any{"php": "8.5.1"}}
				})
				put(t, filepath.Join(target, "Dockerfile"), []byte("FROM php:8.5\n"))
			}, measuredFlags(t, "php", measured)...)
		}},
		{"python", "3.9.18", "3.14.0", "pin", func(t *testing.T, measured string) string {
			return measuredPythonRunOn(t, withPythonFiles(t, map[string]string{".python-version": "3.14.0\n", "Dockerfile": "FROM python:3.14\n"}), measured)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			out := tc.run(t, tc.measured)
			rt := baselineOf(t, out)
			if rt.Current != tc.want || rt.Upgrade != "" || rt.Evaluated != rt.Current || rt.StatedBy == nil || rt.StatedBy.Place != tc.place ||
				!slices.Contains(rt.StatedBy.Others, facts.RuntimeStatement{Text: tc.measured, Place: "measured"}) {
				t.Errorf("%+v, stated by %+v", rt, rt.StatedBy)
			}
			for _, unit := range savedPlan(t, out).Projects[0].Units {
				if unit.Runtime != "" {
					t.Errorf("the plan changes the runtime: %+v", unit)
				}
			}
			replaysExactly(t, out)
		})
	}
}

// TestNoTargetBelowAPin: version files that name different lines state nothing. What states the version then can be older than
// each of them, and the upgrade still goes to the newest line that they name.
func TestNoTargetBelowAPin(t *testing.T) {
	parallel(t)
	files := map[string]string{".nvmrc": "24.11.1\n", ".node-version": "26.1.0\n"}
	rt := baselineOf(t, nodeFixtureRun(t, "node-ordering", withFiles(t, files), measuredFlags(t, "node", "18.19.0")...))
	if rt.Current != "18.19.0" || rt.Recommended != "26.x" || rt.Upgrade == "" {
		t.Errorf("node, measured: %+v", rt)
	}
	split := nodeFixtureRun(t, "node-ordering", withFiles(t, files))
	rt = baselineOf(t, split)
	if rt.Current != "" || rt.CurrentBasis != "unbound" || rt.Upgrade != "" {
		t.Errorf("node, and only a floor: %+v", rt)
	}
	page := pageTags.ReplaceAllString(string(get(t, filepath.Join(split, "remediation-plan.html"))), "")
	if want := "These files name different versions, and Audit takes none of them: 26.1.0 in .node-version and 24.11.1 in .nvmrc."; !strings.Contains(page, want) {
		t.Errorf("the page does not say %q", want)
	}
	out := measuredPythonRunOn(t, withPythonFiles(t, map[string]string{".python-version": "3.14.1\n", "Pipfile.lock": pipfileLockOn("3.13.7")}), "3.9.18")
	if rt = baselineOf(t, out); rt.Current != "3.9.18" || rt.Recommended != "3.14.x" {
		t.Errorf("python, measured: %+v", rt)
	}
}

// TestNoTargetBelowTheProject: an upgrade never goes below a range, an image or a version file of the project, wherever it stands in
// the order. A newer file does not hide the upgrade when another one still names the release that runs.
func TestNoTargetBelowTheProject(t *testing.T) {
	parallel(t)
	node := func(engines string, files map[string]string) func(*testing.T, string) string {
		return func(t *testing.T, measured string) string {
			return nodeFixtureRun(t, "node-ordering", func(target string) {
				withFiles(t, files)(target)
				if engines != "" {
					editJSON(t, filepath.Join(target, "package.json"), func(doc map[string]any) { doc["engines"] = map[string]any{"node": engines} })
				}
			}, measuredFlags(t, "node", measured)...)
		}
	}
	php := func(require, platform string, files map[string]string) func(*testing.T, string) string {
		return func(t *testing.T, measured string) string {
			return phpFixtureRun(t, "php-conflict", func(target string) {
				for name, content := range files {
					put(t, filepath.Join(target, name), []byte(content))
				}
				editJSON(t, filepath.Join(target, "composer.json"), func(doc map[string]any) {
					delete(doc, "config")
					if platform != "" {
						doc["config"] = map[string]any{"platform": map[string]any{"php": platform}}
					}
					if require != "" {
						doc["require"].(map[string]any)["php"] = require
					}
				})
				editJSON(t, filepath.Join(target, "composer.lock"), func(doc map[string]any) { delete(doc, "platform-overrides") })
			}, measuredFlags(t, "php", measured)...)
		}
	}
	python := func(files map[string]string) func(*testing.T, string) string {
		return func(t *testing.T, measured string) string {
			return measuredPythonRunOn(t, withPythonFiles(t, files), measured)
		}
	}
	const requires = "[project]\nname = \"zz-app\"\nversion = \"0.1.0\"\nrequires-python = \">=3.14\"\ndependencies = [\"zz-tool>=1.0.0\", \"zz-web>=1.0.0\"]\n"
	for _, tc := range []struct {
		name, measured, target string
		run                    func(*testing.T, string) string
	}{
		{"node, a range", "18.19.0", "26.x", node(">=26", nil)},
		{"node, an image", "18.19.0", "26.x", node("", map[string]string{".nvmrc": "18.19.0\n", "Dockerfile": "FROM node:26\n"})},
		{"node, an old image beside a newer file", "18.19.0", "26.x", node("", map[string]string{".nvmrc": "26.1.0\n", "Dockerfile": "FROM node:18\n"})},
		{"node, a file with an unknown line", "18.19.0", "26.x", node("", map[string]string{".nvmrc": "26.1.0\n", ".node-version": "99.0.0\n"})},
		{"node, only an unknown line", "18.19.0", "24.x", node("", map[string]string{".nvmrc": "99.0.0\n", "Dockerfile": "FROM node:18\n"})},
		{"php, a range", "8.1.27", "8.5.x", php(">=8.5", "", nil)},
		{"php, an image", "8.1.27", "8.5.x", php("", "8.1.27", map[string]string{"Dockerfile": "FROM php:8.5\n"})},
		{"php, a version file", "8.1.27", "8.5.x", php("", "8.1.27", map[string]string{".php-version": "8.5\n"})},
		{"php, an old image beside a newer setting", "8.1.27", "8.5.x", php("", "8.5.1", map[string]string{"Dockerfile": "FROM php:8.1\n"})},
		{"python, a range", "3.9.18", "3.14.x", python(map[string]string{".python-version": "", "pyproject.toml": requires})},
		{"python, an old image beside a newer file", "3.9.18", "3.14.x", python(map[string]string{".python-version": "3.14.0\n", "Dockerfile": "FROM python:3.9\n"})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			out := tc.run(t, tc.measured)
			if rt := baselineOf(t, out); rt.Current != tc.measured || rt.Recommended != tc.target || rt.Upgrade == "" {
				t.Errorf("%+v", rt)
			}
			replaysExactly(t, out)
		})
	}
}

// TestVersionFilesThatAllEnded: version files name different lines, and each of them has ended. An upgrade is needed whichever file is
// right, so the plan has it, from the oldest one. The page names both files.
func TestVersionFilesThatAllEnded(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, current, target, other string
		run                          func(*testing.T) string
	}{
		{"node", "16.20.0", "24.x", "18.19.0 in .node-version", func(t *testing.T) string {
			return nodeFixtureRun(t, "node-ordering", withFiles(t, map[string]string{".nvmrc": "16.20.0\n", ".node-version": "18.19.0\n"}))
		}},
		{"node, the other way round", "18.19.0", "24.x", "20.1.0 in .nvmrc", func(t *testing.T) string {
			return nodeFixtureRun(t, "node-ordering", withFiles(t, map[string]string{".nvmrc": "20.1.0\n", ".node-version": "18.19.0\n"}))
		}},
		{"python", "3.8.9", "3.13.x", "3.9.7 in Pipfile.lock", func(t *testing.T) string {
			return pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil),
				withPythonFiles(t, map[string]string{".python-version": "3.8.9\n", "Pipfile.lock": pipfileLockOn("3.9.7")}))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			out := tc.run(t)
			if rt := baselineOf(t, out); rt.Current != tc.current || rt.CurrentStatus != "eol" || rt.Upgrade != "ended" || rt.StatedBy == nil || rt.Recommended != tc.target {
				t.Errorf("%+v", rt)
			}
			if page := pageTags.ReplaceAllString(string(get(t, filepath.Join(out, "remediation-plan.html"))), ""); !strings.Contains(page, tc.other) {
				t.Errorf("the page does not say %q", tc.other)
			}
			replaysExactly(t, out)
		})
	}
}

// TestTheLowestMeasuredReleaseDecides: two servers of one line have exactly the releases that were measured, and not the newest of
// the line. So a second measurement never makes a step possible that the first one refuses.
func TestTheLowestMeasuredReleaseDecides(t *testing.T) {
	parallel(t)
	for _, versions := range [][]string{{"24.1.0", "24.4.1"}, {"24.4.1", "24.1.0"}, {"24.1.0"}} {
		rt := baselineOf(t, nodeFixtureRun(t, "node-ordering", nil, measuredFlags(t, "node", versions...)...))
		if rt.Current != "24.1.0" || rt.CurrentBasis != "exact" || rt.CurrentRelease() != "24.1.0" {
			t.Errorf("%q: %+v", versions, rt)
		}
	}
}

// TestPythonPinsThatDisagree: the next place is asked when .python-version and the lock name different lines, and the limit
// still names both. Without another place the version is not known, also when requires-python gives a floor.
func TestPythonPinsThatDisagree(t *testing.T) {
	parallel(t)
	pins := func(more map[string]string) map[string]string {
		files := map[string]string{".python-version": "3.11.9\n", "Pipfile.lock": pipfileLockOn("3.12.7")}
		for name, content := range more {
			files[name] = content
		}
		return files
	}
	without := "[project]\nname = \"zz-app\"\nversion = \"0.1.0\"\ndependencies = [\"zz-tool>=1.0.0\", \"zz-web>=1.0.0\"]\n"
	for _, tc := range []struct {
		name                   string
		files                  map[string]string
		current, basis, source string
	}{
		{"an image", pins(map[string]string{"Dockerfile": "FROM python:3.13.1\n"}), "3.13.1", "exact", "Dockerfile"},
		{"only a floor", pins(nil), "", "unbound", "unbound"},
		{"nothing", pins(map[string]string{"pyproject.toml": without}), "", "unbound", "unbound"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), withPythonFiles(t, tc.files))
			rt := baselineOf(t, out)
			if rt.Current != tc.current || rt.CurrentBasis != tc.basis || rt.CurrentSource != tc.source ||
				!slices.Contains(rt.Limits, "python_current_conflict:3.11.9|3.12.7") {
				t.Errorf("%q %s from %s, limits %q", rt.Current, rt.CurrentBasis, rt.CurrentSource, rt.Limits)
			}
			if rt.StatedBy != nil && len(rt.StatedBy.Others) < 2 {
				t.Errorf("the two pins do not stand beside it: %+v", rt.StatedBy)
			}
			replaysExactly(t, out)
		})
	}
}

// TestARangeWithoutALowestVersion: "*" and "<8.3" name no lowest version. The oldest version that Audit knows is then none of the
// project, so the version of today is not known, for each runtime.
func TestARangeWithoutALowestVersion(t *testing.T) {
	parallel(t)
	node := func(text string) string {
		return nodeFixtureRun(t, "node-ordering", func(target string) {
			withPythonFiles(t, map[string]string{".nvmrc": ""})(target)
			for _, name := range []string{"package.json", "package-lock.json"} {
				file := filepath.Join(target, name)
				put(t, file, bytes.ReplaceAll(get(t, file), []byte(`"node": ">=18"`), []byte(`"node": "`+text+`"`)))
			}
		})
	}
	php := func(text string) string { return phpPageRun(t, `"config"`, `"extra"`, ">=8.1 <8.3", text) }
	python := func(text string) string {
		return pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), func(target string) {
			withPythonFiles(t, map[string]string{".python-version": ""})(target)
			for _, name := range []string{"pyproject.toml", "uv.lock"} {
				file := filepath.Join(target, name)
				put(t, file, bytes.Replace(get(t, file), []byte(`requires-python = ">=3.9"`), []byte(`requires-python = "`+text+`"`), 1))
			}
		})
	}
	for _, tc := range []struct {
		runtime string
		run     func(string) string
		ranges  []string
	}{{"Node", node, []string{"*", "<21"}}, {"PHP", php, []string{"*", "<8.3"}}, {"Python", python, []string{"<3.13", "!=3.10.*"}}} {
		for _, text := range tc.ranges {
			out := tc.run(text)
			base := baselineOf(t, out)
			if base.Current != "" || base.CurrentBasis != "unbound" || base.StatedBy != nil {
				t.Errorf("%s %s: %+v", tc.runtime, text, base)
			}
			pageSays(t, out, []string{"Which " + tc.runtime + " version the project uses today is not known."}, []string{"is the lowest version that", "because the project allows"})
		}
	}
}
