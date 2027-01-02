package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// calledTarget finds each version that a view calls a target, in the words of the digest, the summary, the
// report, the page of the plan and audit query.
var calledTarget = regexp.MustCompile("(?i)(?:target(?: is|:)?|plan assumes|recommended(?: runtime:)?|the upgrade to|target_line\":|recommended\":)" +
	"(?: ?(?:Node\\.js|Node|PHP|Python))? ?[\"`]*([0-9]+(?:\\.[0-9x]+)*)")

// One project has one line to move to. Where the upgrade is planned, it is the target of the baseline, also when
// the packages are judged on another version, so no view calls another version a target. Where none is planned, no
// view has a target, and each page gives the line for later in the same words. The rows of the lifecycle name none.
func TestOneRuntimeTargetInEveryView(t *testing.T) {
	parallel(t)
	python := func(version string) func(t *testing.T) string {
		return func(t *testing.T) string {
			var edit func(string)
			if version != "" {
				edit = withPythonFiles(t, map[string]string{".python-version": version + "\n"})
			}
			return pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), edit)
		}
	}
	bound := func(t *testing.T) string {
		return pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), func(target string) {
			put(t, filepath.Join(target, ".python-version"), []byte("3.12.4\n"))
			for _, name := range []string{"pyproject.toml", "uv.lock"} {
				file := filepath.Join(target, name)
				put(t, file, bytes.Replace(get(t, file), []byte(`requires-python = ">=3.9"`), []byte(`requires-python = "==3.12.4"`), 1))
			}
		})
	}
	for _, tc := range []struct {
		name, runtime, target, upgrade, until string
		run                                   func(t *testing.T) string
	}{
		{"node", "node", "24.x", "ended", "", func(t *testing.T) string { return nodeFixtureRun(t, "node-ordering", nil) }},
		{"node, not due", "node", "26.x", "", "2029-04-30", func(t *testing.T) string {
			return nodeFixtureRun(t, "node-ordering", withPythonFiles(t, map[string]string{".nvmrc": "24.1.0\n"}))
		}},
		{"php", "php", "8.3.x", "ended", "", func(t *testing.T) string { return phpFixtureRun(t, "php-conflict", nil) }},
		{"python", "python", "3.13.x", "ended", "", python("")},
		{"python, not due", "python", "3.12.x", "", "2028-10", func(t *testing.T) string {
			return pythonFixtureRun(t, "python-eol-plan", pythonReleases(t, ">=3.9", ""), withPythonFiles(t, map[string]string{".python-version": "3.11.4\n"}))
		}},
		{"python, a step needs it and the lockfile names a lowest version", "python", "3.13.x", "needed_by_step", "", python("3.11.4")},
		{"python, a step needs it", "python", "3.13.x", "needed_by_step", "", bound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := tc.run(t)
			base := baselineOf(t, out)
			if base.Recommended != tc.target || base.Upgrade != tc.upgrade {
				t.Fatalf("runtime %+v", base)
			}
			var doc struct{ Runtimes map[string]json.RawMessage }
			if err := json.Unmarshal(get(t, filepath.Join(out, "findings.json")), &doc); err != nil {
				t.Fatal(err)
			}
			if rows := string(doc.Runtimes["summary"]); !strings.Contains(rows, `"status"`) || strings.Contains(rows, "suggested") || strings.Contains(rows, "fallback") {
				t.Errorf("rows %s", rows)
			}
			views := map[string]string{"query": queryOK(t, "runtime", "--runtime", tc.runtime, "--bundle", out)}
			for _, name := range []string{"digest.md", "summary.md", planPageName} {
				views[name] = string(get(t, filepath.Join(out, name)))
				if strings.HasSuffix(name, ".html") {
					views[name] = htmlText(views[name])
				}
			}
			expectNoRuntimeAdvice(t, out)
			for name, text := range views {
				var named []string
				for _, m := range calledTarget.FindAllStringSubmatch(text, -1) {
					// These are the fixed releases of zz-tool, zz-easy and zz-web, and 1 is a number of copies.
					if !slices.Contains([]string{"3.0.0", "1.0.1", "2.0.0", "1"}, m[1]) {
						named = append(named, m[1])
					}
				}
				if tc.upgrade == "" && name != "query" {
					later := "Next line with enough support: " + tc.target + " (until " + tc.until + ")."
					if len(named) > 0 || strings.Contains(text, "Suggested") || !strings.Contains(strings.ReplaceAll(text, "`", ""), later) {
						t.Errorf("%s: calls %q a target, or does not say %q", name, named, later)
					}
					continue
				}
				if slices.ContainsFunc(named, func(version string) bool { return version != tc.target }) {
					t.Errorf("%s: calls %q a target, want only %s", name, named, tc.target)
				}
				if len(named) == 0 && name != planPageName {
					t.Errorf("%s: names no target", name)
				}
				if strings.Contains(text, "fallback") || strings.Contains(text, "uggested line") {
					t.Errorf("%s: names a second line", name)
				}
			}
		})
	}
}

// A run of another build, most often an earlier one, can have fields that this build does not know. The commands that read a saved
// run refuse it and say in one sentence why, and what to do.
func TestRunOfAnEarlierBuildSaysWhatToDo(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	target := runtimeFixtureTarget(t, "node-ordering", nil)
	out := filepath.Join(t.TempDir(), "out")
	env := lifecycleEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	expect(t, 0, env, "run", "--target", target, "--out", out, "--no-input", "--sources", "osv")
	if bytes.Contains(get(t, filepath.Join(out, "raw", "run.json")), []byte("candidate_evaluation_version")) {
		t.Fatal("the run has an evaluator number")
	}
	const algorithm = "audit-lifecycle-1"
	editLifecycle(t, out, func(raw map[string]any) { raw["algorithm"] = algorithm })
	path, manifest := filepath.Join(out, "findings.json"), runManifest(t, out)
	var doc map[string]any
	if err := json.Unmarshal(get(t, path), &doc); err != nil {
		t.Fatal(err)
	}
	doc["runtimes"].(map[string]any)["algorithm"] = algorithm
	doc["runtimes"].(map[string]any)["summary"].([]any)[0].(map[string]any)["fallback"] = "24"
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	put(t, path, data)
	manifest.AdvisoryEvidence.SHA256 = digest(data)
	writeManifest(t, out, manifest)
	for _, args := range [][]string{
		{"query", "runtime", "--bundle", out},
		{"query", "advisories", "--bundle", out},
		{"compare", "--before", out, "--after", out},
		{"report", "--out", out},
	} {
		got := invoke(replayEnv(t, lifecycleTime), args...)
		if text := got.stdout + got.stderr; !strings.Contains(text, "findings.json") || !strings.Contains(text, "unknown property. Another build of Audit made this run: run the audit again, or use audit ingest --raw with --reevaluate.") {
			t.Errorf("%s: %s", strings.Join(args[:2], " "), text)
		}
	}
	again := filepath.Join(t.TempDir(), "again")
	expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", filepath.Join(out, "raw"), "--reevaluate", "--out", again)
	queryOK(t, "runtime", "--bundle", again)
}
