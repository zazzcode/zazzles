package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

const (
	nothingFoundComposer = `{"advisories":[],"abandoned":[]}`
)

func cleanNodeRun(t *testing.T, version string) string {
	return nodeFixtureRun(t, "node-ordering", withPythonFiles(t, map[string]string{".nvmrc": version + "\n",
		"all.json": cleanNPM, "prod.json": cleanNPM, "all.exit": "0", "prod.exit": "0"}))
}

func onlyProject(t *testing.T, out string) remediationplan.Project {
	t.Helper()
	var plan remediationplan.Record
	if err := json.Unmarshal(get(t, filepath.Join(out, planName)), &plan); err != nil {
		t.Fatal(err)
	}
	if len(plan.Projects) != 1 {
		t.Fatalf("%d projects", len(plan.Projects))
	}
	return plan.Projects[0]
}

// A project without a vulnerable package gets the upgrade of its ended runtime, as the only change of
// its plan and with a pull request of its own, after the one of the tests. All the views name it.
func TestRuntimeUpgradeWithoutAVulnerablePackage(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		runtime, name, line, target string
		run                         func(t *testing.T) string
	}{
		{"node", "Node", "18.x", "24.x", func(t *testing.T) string { return cleanNodeRun(t, "18.19.0") }},
		{"php", "PHP", "8.1.x", "8.3.x", func(t *testing.T) string {
			fakeTools(t)
			target := runtimeFixtureTarget(t, "php-conflict", nil)
			clean := composerFakePass{stdout: nothingFoundComposer}
			installFakeComposer(t, target, "", target, clean, clean)
			out := filepath.Join(t.TempDir(), "out")
			env := lifecycleEnv()
			env.advisoryTransport, env.packageTransport = adviceTransport(noAdvisoryLookup), runtimeFixtureRegistry(t, "php-conflict")
			recommendationRun(t, env, target, out)
			return out
		}},
		{"python", "Python", "3.9.x", "3.11.x", func(t *testing.T) string {
			return pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil),
				withPythonFiles(t, map[string]string{"osv-python.json": `{"results":[]}`}))
		}},
	} {
		t.Run(tc.runtime, func(t *testing.T) {
			out := tc.run(t)
			entry := readRecommendationCompanion(t, out).Candidates[0]
			if entry.Runtime.Upgrade != facts.UpgradeEnded || entry.Runtime.Recommended != tc.target {
				t.Fatalf("runtime %+v", entry.Runtime)
			}
			if entry.Plan == nil || len(entry.Plan.Actions) != 1 || entry.Plan.Actions[0].Action != "runtime-upgrade" || entry.Plan.Actions[0].Target != tc.target {
				t.Fatalf("plan %+v", entry.Plan)
			}
			p := onlyProject(t, out)
			if p.NoPlan != nil || len(p.Steps) != 0 || len(p.Units) != 2 || p.Units[1].Runtime != tc.runtime || len(p.Runtimes) != 1 || p.Runtimes[0].Line != tc.line || p.Runtimes[0].TargetLine != tc.target {
				t.Errorf("no plan %+v, %d steps, pull requests %+v, runtimes %+v", p.NoPlan, len(p.Steps), p.Units, p.Runtimes)
			}
			expectNoRuntimeAdvice(t, out)
			for _, name := range []string{"digest.md", "summary.md"} {
				if text := string(get(t, filepath.Join(out, name))); !strings.Contains(text, "The plan has the upgrade to "+tc.target+".") {
					t.Errorf("%s does not name the upgrade to %s", name, tc.target)
				}
			}
			again := filepath.Join(t.TempDir(), "again")
			expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", filepath.Join(out, "raw"), "--out", again)
			for _, name := range []string{companionName, planName, "digest.md"} {
				if !bytes.Equal(get(t, filepath.Join(out, name)), get(t, filepath.Join(again, name))) {
					t.Errorf("a replay changes %s", name)
				}
			}
		})
	}
	t.Run("a vulnerable package without a fix", func(t *testing.T) {
		_, out := eolRun(t, lifecycleTime, ">=99", map[string]string{".nvmrc": "18.19.0\n"})
		if p := onlyProject(t, out); p.NoPlan != nil || len(p.Steps) != 0 || len(p.Runtimes) != 1 || *p.Affected.Value != 1 {
			t.Errorf("no plan %+v, %d steps, runtimes %+v, affected %+v", p.NoPlan, len(p.Steps), p.Runtimes, p.Affected)
		}
	})
	t.Run("a runtime with long support", func(t *testing.T) {
		out := cleanNodeRun(t, "24.1.0")
		if p := onlyProject(t, out); p.NoPlan == nil || p.NoPlan.Reason != remediationplan.NoPlanNothingAffected || len(p.Runtimes) != 0 {
			t.Errorf("no plan %+v, runtimes %+v", p.NoPlan, p.Runtimes)
		}
	})
}

// An upgrade alone is a plan only when the plan names each vulnerable package that stays open. Without that
// the baseline says so in place of the upgrade, and the reports give the date, the target and the reason.
func TestEndingRuntimeWithoutAnOrderedPlan(t *testing.T) {
	const reason = " The plan has no step for the upgrade to 3.13.x, because Audit found no order for the updates of this project."
	const ended, ends = "Python 3.9 has had no security fixes since 2025-10-31.", "Python 3.9 gets security fixes until 2025-10-31."
	open := []model.Library{{Name: "zz-clean", Version: "1.0.0"}, {Name: "zz-open", Version: "1.0.0", Advisories: []model.Advisory{{}}}}
	plan := func(open ...string) *facts.ConsolidatedPlan {
		out := &facts.ConsolidatedPlan{Actions: []facts.PlanAction{{RecommendationAction: facts.RecommendationAction{Action: "runtime-upgrade"}}}}
		for _, version := range open {
			out.Remaining = append(out.Remaining, facts.RecommendationCopy{Record: &facts.RecordKey{Name: "zz-open", Version: version}})
		}
		return out
	}
	for _, tc := range []struct {
		name, status, upgrade, project string
		libraries                      []model.Library
		plan                           *facts.ConsolidatedPlan
		planned                        bool
		note                           string
	}{
		{"nothing is vulnerable", "eol", facts.UpgradeEnded, "audited", open[:1], nil, true, ended + " The plan has the upgrade to 3.13.x."},
		{"a vulnerable package and no plan", "eol", facts.UpgradeEnded, "audited", open, nil, false, ended + reason},
		{"the plan names it", "eol", facts.UpgradeEnded, "audited", open, plan("1.0.0"), true, ended + " The plan has the upgrade to 3.13.x."},
		{"the plan names another version of it", "eol", facts.UpgradeEnded, "audited", open, plan("2.0.0"), false, ended + reason},
		{"it is not due", "ending", "", "audited", open, nil, false, ends + reason},
		{"not audited", "eol", facts.UpgradeEnded, "failed", nil, nil, false, ended + reason},
		{"long support", "supported", "", "audited", open, nil, false, ""},
	} {
		base := &facts.RuntimeBaseline{Runtime: "python", Current: "3.9.10", CurrentStatus: tc.status, CurrentEOL: "2025-10-31",
			Recommended: "3.13.x", Upgrade: tc.upgrade}
		candidates := &facts.ProjectCandidates{Dir: ".", Ecosystem: "python", Runtime: base, Plan: tc.plan}
		planUpgradeAlone(candidates, model.Project{Status: tc.project, Libraries: tc.libraries})
		got := candidates.Runtime
		if planned := candidates.Plan != nil && len(candidates.Plan.Actions) == 1; planned != tc.planned || (got.Upgrade != "") != tc.planned ||
			slices.Contains(got.Limits, limitUpgradeWithoutOrder) != strings.HasSuffix(tc.note, reason) {
			t.Errorf("%s: plan %+v, upgrade %q, limits %v", tc.name, candidates.Plan, got.Upgrade, got.Limits)
		}
		if ends, planned := endOfLifeNote(got, 6); ends+planned != tc.note {
			t.Errorf("%s: %q, want %q", tc.name, ends+planned, tc.note)
		}
		if base.Upgrade != tc.upgrade || len(base.Limits) != 0 {
			t.Errorf("%s: the shared baseline changed", tc.name)
		}
	}
}

// noFix leaves the advisories of zz-easy without a release that fixes them.
func noFix(t *testing.T) string {
	return strings.ReplaceAll(pythonProjectionAdvisories(t, "zz-easy"), `{"fixed":"1.0.1"}`, `{"last_affected":"99"}`)
}

// The plan names a package that has no fix, or whose registry gives no answer, beside the upgrade. For
// pinned packages Audit has no such list, so there is no plan, and the reports give the reason.
func TestUpgradeAloneNamesWhatStaysOpen(t *testing.T) {
	parallel(t)
	down := adviceTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 503, Body: http.NoBody}, nil
	})
	python := func(t *testing.T) adviceTransport { return pythonFixtureRegistry(t, "python-eol-plan", nil) }
	pinned := func(t *testing.T, index, fix string, registry adviceTransport) string {
		fakeTools(t)
		dir := t.TempDir()
		target, out, raw := filepath.Join(dir, "target"), filepath.Join(dir, "out"), filepath.Join(dir, "pip.json")
		put(t, filepath.Join(target, "requirements.txt"), []byte(index+"zz-easy==1.0.0\n"))
		put(t, filepath.Join(target, ".python-version"), []byte("3.9.18\n"))
		put(t, raw, []byte(`{"dependencies":[{"name":"zz-easy","version":"1.0.0","vulns":[{"id":"GHSA-2222-3333-4444","fix_versions":[`+fix+`]}]}],"fixes":[]}`))
		env := lifecycleEnv()
		env.publicPyPIDefaults = func(string) bool { return index == "" }
		env.advisoryTransport, env.packageTransport = adviceTransport(noAdvisoryLookup), registry
		expect(t, 0, env, "ingest", "--target", target, "--sources", "osv", "--remediation-facts", "--pip-all", ".::requirements.txt="+raw, "--out", out)
		return out
	}
	for _, tc := range []struct {
		name, target string
		open         int // 0: no plan
		run          func(t *testing.T) string
	}{
		{"pins, no fix", "3.11.x", 0, func(t *testing.T) string { return pinned(t, "", "", python(t)) }},
		{"pins, a fix", "3.11.x", 0, func(t *testing.T) string { return pinned(t, "", `"1.0.1"`, python(t)) }},
		{"pins, a private index", "3.11.x", 0, func(t *testing.T) string {
			return pinned(t, "--index-url https://pkg.example.test/simple\n", `"1.0.1"`, python(t))
		}},
		{"pins, the registry is down", "3.11.x", 0, func(t *testing.T) string { return pinned(t, "", `"1.0.1"`, down) }},
		{"a Python lockfile, no fix", "3.11.x", 1, func(t *testing.T) string {
			return pythonFixtureRun(t, "python-eol-plan", python(t), withPythonFiles(t, map[string]string{"osv-python.json": noFix(t)}))
		}},
		{"a Python lockfile, the registry is down", "3.11.x", 3, func(t *testing.T) string { return pythonFixtureRun(t, "python-eol-plan", down, nil) }},
		{"Node, no fix", "24.x", 1, func(t *testing.T) string {
			_, out := eolRun(t, lifecycleTime, ">=99", map[string]string{".nvmrc": "18.19.0\n"})
			return out
		}},
		{"PHP, the registry is down", "8.3.x", 2, func(t *testing.T) string { return phpFixtureRunOn(t, "php-conflict", down, nil) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := tc.run(t)
			entry, p := readRecommendationCompanion(t, out).Candidates[0], onlyProject(t, out)
			note := "The plan has the upgrade to " + tc.target + "."
			if tc.open == 0 {
				note = "The plan has no step for the upgrade to " + tc.target + ", because"
				if entry.Plan != nil || entry.Runtime.Upgrade != "" || !slices.Contains(entry.Runtime.Limits, limitUpgradeWithoutOrder) || p.NoPlan == nil || len(p.Runtimes) != 0 {
					t.Errorf("plan %+v, runtime %+v, no plan %+v", entry.Plan, entry.Runtime, p.NoPlan)
				}
			} else if entry.Plan == nil || len(entry.Plan.Actions) != 1 || len(entry.Plan.Remaining) != tc.open || p.NoPlan != nil || len(p.Runtimes) != 1 || *p.Affected.Value != tc.open {
				t.Errorf("plan %+v, no plan %+v, runtimes %+v", entry.Plan, p.NoPlan, p.Runtimes)
			}
			if bytes.Contains(get(t, filepath.Join(out, planName)), []byte("beside_not_balanced")) {
				t.Error("the record does not add up")
			}
			if !bytes.Contains(get(t, filepath.Join(out, "digest.md")), []byte(note)) {
				t.Errorf("the digest does not say %q", note)
			}
		})
	}
}

// Audit does not read the packages of an npm lockfile of version 1. The end of the runtime is known without them.
func TestEndedRuntimeWithoutAReadLockfile(t *testing.T) {
	parallel(t)
	out := nodeFixtureRun(t, "node-ordering", withPythonFiles(t, map[string]string{".nvmrc": "18.19.0\n",
		"package-lock.json": `{"name":"zz","version":"1.0.0","lockfileVersion":1,"requires":true,"dependencies":{"zz-server":{"version":"1.0.0"}}}`,
		"all.json":          cleanNPM, "prod.json": cleanNPM, "all.exit": "0", "prod.exit": "0"}))
	if p := onlyProject(t, out); p.NoPlan != nil || len(p.Runtimes) != 1 || p.Runtimes[0].TargetLine != "24.x" {
		t.Errorf("no plan %+v, runtimes %+v", p.NoPlan, p.Runtimes)
	}
	expectNoRuntimeAdvice(t, out)
	for _, name := range []string{"digest.md", "summary.md"} {
		if !bytes.Contains(get(t, filepath.Join(out, name)), []byte("The plan has the upgrade to 24.x.")) {
			t.Errorf("%s does not name the upgrade", name)
		}
	}
	// Such a file states no engines, so nothing is said about what its packages accept.
	if !baselineOf(t, out).ImpactUnavailable || strings.Contains(reportDoc(t, out), "No locked package excludes") {
		t.Error("the report speaks of locked packages that Audit did not read")
	}
	again := filepath.Join(t.TempDir(), "again")
	expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", filepath.Join(out, "raw"), "--out", again)
	if !bytes.Equal(get(t, filepath.Join(out, companionName)), get(t, filepath.Join(again, companionName))) {
		t.Error("a replay changes the companion")
	}
}

// pythonReleases serves the releases of python-eol-plan with one Requires-Python. With needs, the fix of
// zz-easy depends on it.
func pythonReleases(t *testing.T, requires, needs string) adviceTransport {
	registry := pythonFixtureRegistry(t, "python-eol-plan", nil)
	for _, release := range []string{"zz-easy 1.0.0", "zz-easy 1.0.1", "zz-tool 1.0.0", "zz-tool 3.0.0", "zz-web 1.0.0", "zz-web 2.0.0"} {
		name, version, _ := strings.Cut(release, " ")
		registry = cappedPyPI(t, registry, name, version, requires)
	}
	return func(req *http.Request) (*http.Response, error) {
		resp, err := registry(req)
		if err != nil || needs == "" || req.URL.Path != "/pypi/zz-easy/1.0.1/json" {
			return resp, err
		}
		var doc map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
			t.Fatal(err)
		}
		doc["info"].(map[string]any)["requires_dist"] = []string{needs}
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return releaseReply(data)
	}
}

// On a Python line that is not due, Audit judges the releases on that line, and the updates it finds are
// the plan: the same as those of an ended line, without the upgrade and with nothing before them.
func TestPythonPlanBeforeTheUpgradeIsDue(t *testing.T) {
	parallel(t)
	run := func(t *testing.T, version, advisories, needs string) (facts.ProjectCandidates, string) {
		files := map[string]string{".python-version": version + "\n"}
		if advisories != "" {
			files["osv-python.json"] = advisories
		}
		out := pythonFixtureRun(t, "python-eol-plan", pythonReleases(t, ">=3.9", needs), withPythonFiles(t, files))
		return readRecommendationCompanion(t, out).Candidates[0], out
	}
	updates := func(t *testing.T, entry facts.ProjectCandidates, basis, prerequisite string) []string {
		var found []string
		if entry.Plan == nil {
			t.Fatal("no plan")
		}
		for _, a := range entry.Plan.Actions {
			if a.Action == "runtime-upgrade" {
				continue
			}
			found = append(found, a.Action+" "+a.Package+" "+a.Target)
			if a.Basis != basis || a.Prerequisite != prerequisite || a.PrerequisiteReason != "" {
				t.Errorf("%s: basis %q, prerequisite %q %q", a.Package, a.Basis, a.Prerequisite, a.PrerequisiteReason)
			}
		}
		return found
	}
	for name, tc := range map[string]struct {
		advisories, needs string
		steps             int
	}{
		"three packages":            {steps: 3},
		"a fix and what it depends": {pythonProjectionAdvisories(t, "zz-easy"), "zz-web==2.0.0", 1},
	} {
		t.Run(name, func(t *testing.T) {
			ended, _ := run(t, "3.9.18", tc.advisories, tc.needs)
			// Each fix runs on 3.9 too, so none has to wait for the upgrade.
			want := updates(t, ended, "", "")
			if len(want) != tc.steps || ended.Plan.Actions[0].Action != "runtime-upgrade" {
				t.Fatalf("the ended line has %q", want)
			}
			for version, status := range map[string]string{"3.11.4": "ending", "3.12.4": "supported", "3.13.1": "supported"} {
				entry, out := run(t, version, tc.advisories, tc.needs)
				if b := entry.Runtime; b.CurrentStatus != status || b.Upgrade != "" {
					t.Errorf("%s: runtime %+v", version, b)
				}
				if got := updates(t, entry, "", ""); !slices.Equal(got, want) {
					t.Errorf("%s: updates %q, want %q", version, got, want)
				}
				if p := onlyProject(t, out); p.NoPlan != nil || len(p.Steps) != tc.steps || len(p.Runtimes) != 0 || p.Units[len(p.Units)-1].Runtime != "" {
					t.Errorf("%s: no plan %+v, %d steps, pull requests %+v, runtimes %+v", version, p.NoPlan, len(p.Steps), p.Units, p.Runtimes)
				}
				due := bytes.Contains(get(t, filepath.Join(out, "digest.md")), []byte("Python 3.11 gets security fixes until 2027-10. The plan has no upgrade yet."))
				if due != (status == "ending") {
					t.Errorf("%s: the digest says when the upgrade comes: %t", version, due)
				}
			}
		})
	}
}

// Audit tries three lines. When a fix still needs a newer one and there are more, it says that it stopped.
func TestBoundedRuntimeLinesSaySo(t *testing.T) {
	parallel(t)
	const limit = "projection_lines_bounded"
	php := func(requires string) *facts.RuntimeBaseline {
		registry := runtimeFixtureRegistry(t, "php-conflict")
		return baselineOf(t, phpFixtureRunOn(t, "php-conflict", func(req *http.Request) (*http.Response, error) {
			if !strings.Contains(req.URL.Path, "zz/fixable") {
				return registry(req)
			}
			return releaseReply([]byte(`{"minified":"composer/2.0","packages":{"zz/fixable":[{"name":"zz/fixable","version":"1.1.0","require":{"php":"` +
				requires + `"}},{"version":"1.0.0","require":{"php":">=8.1"}}]}}`))
		}, nil))
	}
	// PHP 8.3 to 8.6 have enough support.
	if b := php("^8.6"); b.Recommended != "8.3.x" || !slices.Contains(b.Limits, limit) {
		t.Errorf("a fix for 8.6: %s, limits %v", b.Recommended, b.Limits)
	}
	if b := php("^8.5"); b.Recommended != "8.5.x" || slices.Contains(b.Limits, limit) {
		t.Errorf("a fix for 8.5: %s, limits %v", b.Recommended, b.Limits)
	}
	python := func(requires string) *facts.RuntimeBaseline {
		return baselineOf(t, lockedPythonRun(t, "uv.lock", "3.11.4", ">=3.9", []lockedPackage{
			{"dunlin", "1.0.0", "1.0.1", "7.5", map[string]string{"1.0.0": "", "1.0.1": requires}},
			{"kestrel", "1.0.0", "2.0.0", "5.0", map[string]string{"1.0.0": "", "2.0.0": ">=3.9"}}}))
	}
	// Python 3.12 to 3.14 are tried, and none of them runs the fix. So no upgrade is planned.
	if b := python(">=3.15"); b.Upgrade != "" || len(b.Projections) != 0 || !slices.Contains(b.Limits, limit) {
		t.Errorf("a fix for Python 3.15: upgrade %q, projections %+v, limits %v", b.Upgrade, b.Projections, b.Limits)
	}
	// Node has two lines, so none is left untried.
	_, out := eolRun(t, lifecycleTime, ">=99", map[string]string{".nvmrc": "18.19.0\n"})
	if b := baselineOf(t, out); slices.Contains(b.Limits, limit) {
		t.Errorf("node: limits %v", b.Limits)
	}
}
