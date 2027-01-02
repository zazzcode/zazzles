package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// eolRun audits the fixture node-ordering at an instant. Its one affected package has a fix, whose
// release needs the Node versions of requires. files are written into the target.
func eolRun(t *testing.T, at time.Time, requires string, files map[string]string) (target, out string) {
	t.Helper()
	fakeTools(t, "npm")
	target = runtimeFixtureTarget(t, "node-ordering", withPythonFiles(t, files))
	registry := runtimeFixtureRegistry(t, "node-ordering")
	env := lifecycleEnv()
	env.Now = func() time.Time { return at }
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		resp, err := registry(req)
		if err != nil {
			return nil, err
		}
		var doc map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
			t.Fatal(err)
		}
		doc["versions"].(map[string]any)["2.0.0"].(map[string]any)["engines"] = map[string]any{"node": requires}
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return releaseReply(data)
	})
	out = filepath.Join(t.TempDir(), "out")
	expect(t, 0, env, "run", "--target", target, "--out", out, "--no-input", "--sources", "osv", "--remediation-facts", "--min-release-age=0")
	return target, out
}

func plannedRuntimes(t *testing.T, out string) []remediationplan.Runtime {
	t.Helper()
	var plan remediationplan.Record
	if err := json.Unmarshal(get(t, filepath.Join(out, planName)), &plan); err != nil {
		t.Fatal(err)
	}
	var all []remediationplan.Runtime
	for _, p := range plan.Projects {
		all = append(all, p.Runtimes...)
	}
	return all
}

// The plan has an upgrade of the runtime when its line has ended, when it ends within the months of the
// setting, or when a step needs a newer line. The record of the plan says which of the three it is.
func TestRuntimeUpgradeInThePlan(t *testing.T) {
	parallel(t)
	const settings = "version: 1\nruntime:\n  upgrade_months_before_eol: "
	for _, tc := range []struct {
		name, node, requires, months string
		want                         *remediationplan.Runtime
	}{
		{"it has ended", "18.19.0", ">=20", "", &remediationplan.Runtime{Upgrade: "ended", Line: "18.x", LineStatus: "eol", LineEOL: "2025-04-30",
			TargetLine: "24.x", TargetEOL: "2028-04-30", Newest: &remediationplan.RuntimeLine{Line: "26.x", End: "2029-04-30"}}},
		{"it ends within the limit", "22.12.0", ">=20", "", &remediationplan.Runtime{Upgrade: "within_limit", Line: "22.x", LineStatus: "ending", LineEOL: "2027-04-30",
			TargetLine: "24.x", TargetEOL: "2028-04-30", Newest: &remediationplan.RuntimeLine{Line: "26.x", End: "2029-04-30"}}},
		{"it ends after the limit", "22.12.0", ">=20", "3", nil},
		{"a longer limit", "24.1.0", ">=20", "24", &remediationplan.Runtime{Upgrade: "within_limit", Line: "24.x", LineStatus: "supported", LineEOL: "2028-04-30",
			TargetLine: "26.x", TargetEOL: "2029-04-30"}},
		{"a step needs a newer line", "24.1.0", ">=26", "", &remediationplan.Runtime{Upgrade: "needed_by_step", Line: "24.x", LineStatus: "supported", LineEOL: "2028-04-30",
			TargetLine: "26.x", TargetEOL: "2029-04-30"}},
		{"it has ended, and a step needs more than the smallest line", "18.19.0", ">=26", "", &remediationplan.Runtime{Upgrade: "ended", Line: "18.x", LineStatus: "eol", LineEOL: "2025-04-30",
			TargetLine: "26.x", TargetEOL: "2029-04-30"}},
		{"no line is enough for a step", "24.1.0", ">=99", "", nil},
		{"a later release of the same line is enough for a step", "24.1.0", ">=24.2.0", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{".nvmrc": tc.node + "\n"}
			if tc.months != "" {
				files[".zazzles/settings.yaml"] = settings + tc.months + "\n"
			}
			_, out := eolRun(t, lifecycleTime, tc.requires, files)
			got := plannedRuntimes(t, out)
			if tc.want == nil {
				if len(got) != 0 || baselineOf(t, out).Upgrade != "" {
					t.Errorf("planned %+v, upgrade %q", got, baselineOf(t, out).Upgrade)
				}
				return
			}
			if len(got) != 1 {
				t.Fatalf("planned %+v", got)
			}
			r := got[0]
			shown := remediationplan.Runtime{Upgrade: r.Upgrade, Line: r.Line, LineStatus: r.LineStatus, LineEOL: r.LineEOL, TargetLine: r.TargetLine, TargetEOL: r.TargetEOL, Newest: r.Newest}
			same := func(a, b remediationplan.Runtime) bool {
				x, _ := json.Marshal(a)
				y, _ := json.Marshal(b)
				return bytes.Equal(x, y)
			}
			if r.Change != remediationplan.ChangeRaise || !same(shown, *tc.want) {
				t.Errorf("planned %+v (newest %+v), want %+v", r, r.Newest, tc.want)
			}
		})
	}
}

// A version that nothing states gets no upgrade. A step that was judged on a line of the runtime says that
// today's version is not known.
func TestNoRuntimeUpgradeWithoutAVersion(t *testing.T) {
	parallel(t)
	out := nodeFixtureRun(t, "node-ordering", func(target string) {
		withoutNodeEngines(t)(target)
		withPythonFiles(t, map[string]string{".nvmrc": ""})(target)
	})
	entry := readRecommendationCompanion(t, out).Candidates[0]
	if entry.Runtime.Current != "" || entry.Runtime.Upgrade != "" || entry.Runtime.Recommended != "24.x" || len(plannedRuntimes(t, out)) != 0 {
		t.Errorf("runtime %+v, planned %+v", entry.Runtime, plannedRuntimes(t, out))
	}
	if actions := entry.Plan.Actions; len(actions) != 1 || actions[0].Package != "zz-server" || actions[0].Basis != "runtime" ||
		actions[0].Prerequisite != "" || actions[0].PrerequisiteReason != "current_runtime_unknown" {
		t.Errorf("actions %+v", actions)
	}
}

// The setting is saved with the run. A replay gives the same bytes after the file and the target are
// gone, a run of another evaluator needs --reevaluate, and that keeps the saved number.
func TestReplayKeepsTheUpgradeSetting(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, settings string
		months         int
		target         string
	}{
		{"without a file", "", 6, ""},
		{"with 24", "version: 1\nruntime:\n  upgrade_months_before_eol: 24\n", 24, "26.x"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{".nvmrc": "24.1.0\n"}
			if tc.settings != "" {
				files[".zazzles/settings.yaml"] = tc.settings
			}
			target, out := eolRun(t, lifecycleTime, ">=20", files)
			check := func(t *testing.T, out string, months int, line string) {
				t.Helper()
				if m := runManifest(t, out); m.RuntimeUpgrade == nil || m.RuntimeUpgrade.MonthsBeforeEOL != months {
					t.Errorf("saved %+v, want %d", m.RuntimeUpgrade, months)
				}
				got := ""
				for _, r := range plannedRuntimes(t, out) {
					got += r.TargetLine
				}
				if got != line {
					t.Errorf("the plan goes to %q, want %q", got, line)
				}
			}
			check(t, out, tc.months, tc.target)

			put(t, filepath.Join(target, ".zazzles/settings.yaml"), []byte("version: 1\nruntime:\n  upgrade_months_before_eol: 99\n"))
			raw := filepath.Join(out, "raw")
			replay := filepath.Join(t.TempDir(), "replay")
			later := replayEnv(t, lifecycleTime.AddDate(3, 0, 0))
			expect(t, 0, later, "ingest", "--raw", raw, "--out", replay)
			for _, name := range []string{companionName, planName, "dependencies.jsonl"} {
				if !bytes.Equal(get(t, filepath.Join(out, name)), get(t, filepath.Join(replay, name))) {
					t.Errorf("a replay changes %s", name)
				}
			}

			// A run of the evaluator before this one has no number of its own.
			editJSON(t, filepath.Join(raw, "run.json"), func(doc map[string]any) { delete(doc, "runtime_upgrade") })
			expect(t, 3, later, "ingest", "--raw", raw, "--out", filepath.Join(t.TempDir(), "no-number"))
			for _, months := range []int{0, 24} {
				editJSON(t, filepath.Join(raw, "run.json"), func(doc map[string]any) {
					doc["candidate_evaluation_version"] = 14
					if months != 0 {
						doc["runtime_upgrade"] = map[string]any{"months_before_eol": months}
					}
				})
				if got := expect(t, 3, later, "ingest", "--raw", raw, "--out", filepath.Join(t.TempDir(), "old")); !strings.Contains(got.stderr, "--reevaluate") {
					t.Errorf("a run of evaluator 14: %s", got.stderr)
				}
				again := filepath.Join(t.TempDir(), "again")
				expect(t, 0, later, "ingest", "--raw", raw, "--reevaluate", "--out", again)
				if months == 0 {
					check(t, again, 6, "")
				} else {
					check(t, again, 24, "26.x")
				}
			}
		})
	}
}

// Audit writes the number with every run, also one without remediation facts, and refuses a number
// out of range.
func TestRunSavesTheUpgradeSetting(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
	put(t, filepath.Join(target, ".zazzles/settings.yaml"), []byte("version: 1\nruntime:\n  upgrade_months_before_eol: 1\n"))
	out := filepath.Join(dir, "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
	if m := runManifest(t, out); m.RuntimeUpgrade == nil || m.RuntimeUpgrade.MonthsBeforeEOL != 1 {
		t.Errorf("saved %+v", m.RuntimeUpgrade)
	}
	for _, months := range []int{0, 25} {
		editJSON(t, filepath.Join(out, "raw", "run.json"), func(doc map[string]any) {
			doc["runtime_upgrade"] = map[string]any{"months_before_eol": months}
		})
		expect(t, 3, testEnv(), "ingest", "--raw", filepath.Join(out, "raw"), "--out", filepath.Join(dir, "again"))
	}
	put(t, filepath.Join(target, ".zazzles/settings.yaml"), []byte("version: 1\nruntime:\n  upgrade_months_before_eol: 25\n"))
	if got := expect(t, 3, testEnv(), "run", "--target", target, "--out", filepath.Join(dir, "refused")); !strings.Contains(got.stderr, "from 1 to 24") {
		t.Errorf("a number out of range: %s", got.stderr)
	}
}

// Between a year and the limit the digest says when Audit adds the upgrade. On the day of the limit the
// plan has it, and the sentence is gone. The report has the end of the support on both days, and nothing of an upgrade.
func TestEndOfLifeSentenceOnTwoDates(t *testing.T) {
	parallel(t)
	const ends = "Node 22 gets security fixes until 2027-04-30."
	const want = ends + " The plan has no upgrade yet. Audit adds it 6 months before that day."
	for day, planned := range map[string]bool{"2026-10-29": false, "2026-10-30": true} {
		at, err := time.Parse(time.DateOnly, day)
		if err != nil {
			t.Fatal(err)
		}
		_, out := eolRun(t, at, ">=20", map[string]string{".nvmrc": "22.12.0\n"})
		if got := len(plannedRuntimes(t, out)) == 1; got != planned {
			t.Errorf("%s: planned %v", day, got)
		}
		if got := bytes.Contains(get(t, filepath.Join(out, "digest.md")), []byte(want)); got == planned {
			t.Errorf("%s: the sentence in digest.md: %v", day, got)
		}
		// The page of the plan says the same, and with an upgrade both dates.
		page := regexp.MustCompile(`<[^>]*>`).ReplaceAllString(string(get(t, filepath.Join(out, planPageName))), "")
		for text, on := range map[string]bool{
			"Node 22.x gets security fixes until 2027-04-30. The plan has no upgrade yet. Audit adds it 6 months before that day.": !planned,
			"Support of Node 22.x ends on 2027-04-30, in 6 months.":                                                                planned,
			"Node 24.x gets security fixes until 2028-04-30.":                                                                      planned,
			"Node 22.x → 24.x, because support of Node 22.x ends on 2027-04-30.":                                                   planned,
		} {
			if strings.Contains(page, text) != on {
				t.Errorf("%s: the page says %q: %v", day, text, !on)
			}
		}
		expectNoRuntimeAdvice(t, out)
		if !strings.Contains(reportDoc(t, out), ends) {
			t.Errorf("%s: report.html does not say %q", day, ends)
		}
	}
}

func TestEndOfLifeNote(t *testing.T) {
	base := func(change func(*facts.RuntimeBaseline)) *facts.RuntimeBaseline {
		b := &facts.RuntimeBaseline{Runtime: "python", Current: "3.11.4", CurrentStatus: "ending", CurrentEOL: "2027-10", CurrentEndPrecision: "month"}
		change(b)
		return b
	}
	const fixes = "Python 3.11 gets security fixes until 2027-10. "
	for _, tc := range []struct {
		name   string
		base   *facts.RuntimeBaseline
		months int
		want   string
	}{
		{"a month", base(func(*facts.RuntimeBaseline) {}), 1, fixes + "The plan has no upgrade yet. Audit adds it 1 month before that month."},
		{"no line has longer support", base(func(b *facts.RuntimeBaseline) { b.Limits = []string{freshness.LimitNoLongerSupport} }), 6,
			fixes + "No supported version line has longer support, so the plan has no upgrade."},
		{"ended, and no line has longer support", base(func(b *facts.RuntimeBaseline) {
			b.CurrentStatus, b.CurrentEOL, b.Limits = "eol", "2025-10-31", []string{freshness.LimitNoMaintainedLine}
		}), 6, "Python 3.11 has had no security fixes since 2025-10-31. No supported version line has longer support, so the plan has no upgrade."},
		{"supported for more than a year", base(func(b *facts.RuntimeBaseline) { b.CurrentStatus = "supported" }), 6, ""},
		{"an upgrade is planned", base(func(b *facts.RuntimeBaseline) { b.Upgrade, b.Recommended = facts.UpgradeWithinLimit, "3.13.x" }), 6,
			fixes + "The plan has the upgrade to 3.13.x."},
		{"a step needs the upgrade", base(func(b *facts.RuntimeBaseline) { b.CurrentStatus, b.Upgrade = "supported", facts.UpgradeNeededByStep }), 6, ""},
		{"a version that is not known", base(func(b *facts.RuntimeBaseline) { b.Current = "" }), 6, ""},
		{"no runtime", nil, 6, ""},
	} {
		ends, planned := endOfLifeNote(tc.base, tc.months)
		if got := ends + planned; got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
		// report.html has the first part, which says when support ends and nothing of a plan.
		if strings.Contains(ends, "plan") || tc.want != "" && !strings.Contains(ends, "security fixes") {
			t.Errorf("%s: the first part is %q", tc.name, ends)
		}
	}
}

// A Python fix that needs a newer line brings the upgrade, although today's line has long support. The
// smallest line that is enough is the target. Audit knows that a fix needs it when the lockfile binds
// the version.
func TestPythonUpgradeNeededByAStep(t *testing.T) {
	parallel(t)
	run := func(version string) facts.ProjectCandidates {
		out := pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), func(target string) {
			put(t, filepath.Join(target, ".python-version"), []byte(version+"\n"))
			for _, name := range []string{"pyproject.toml", "uv.lock"} {
				file := filepath.Join(target, name)
				put(t, file, bytes.Replace(get(t, file), []byte(`requires-python = ">=3.9"`), []byte(`requires-python = "==`+version+`"`), 1))
			}
		})
		return readRecommendationCompanion(t, out).Candidates[0]
	}
	entry := run("3.12.4")
	if got := entry.Runtime; got.Upgrade != facts.UpgradeNeededByStep || got.Recommended != "3.13.x" || entry.Plan == nil || entry.Plan.Actions[0].Action != "runtime-upgrade" ||
		!slices.ContainsFunc(entry.Plan.Actions, func(a facts.PlanAction) bool { return a.Package == "zz-tool" && a.Prerequisite == "runtime-upgrade" }) {
		t.Errorf("a fix needs 3.13: upgrade %q to %s, limits %v, plan %+v", got.Upgrade, got.Recommended, got.Limits, entry.Plan)
	}
	if got := run("3.13.1").Runtime; got.Upgrade != "" {
		t.Errorf("3.13 is enough: upgrade %q to %s", got.Upgrade, got.Recommended)
	}
}
