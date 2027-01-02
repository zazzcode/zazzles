package cli

import (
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
	target := runtimeFixtureTarget(t, "python-eol-plan", nil)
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

// TestPythonPinsThatDisagree: the next place is asked when .python-version and the lock name different lines, and the limit
// still names both. Without another place the version is not known.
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
		{"the floor", pins(nil), "3.9", "floor", "requires-python"},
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
