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
			for _, name := range []string{"digest.md", "summary.md", "report.html"} {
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

// Audit has no order for pinned packages, so no plan can have a step for the runtime either. The baseline
// says so in place of the upgrade, and the reports give the date, the target and the reason.
func TestEndingRuntimeWithoutAnOrderedPlan(t *testing.T) {
	const reason = " The plan has no step for the upgrade to 3.13.x, because Audit found no order for the updates of this project."
	for _, tc := range []struct {
		name, status, upgrade string
		audited               bool
		groups                []facts.CandidateGroup
		note                  string
	}{
		{"it has ended", "eol", facts.UpgradeEnded, true, []facts.CandidateGroup{{}}, "Python 3.9 has had no security fixes since 2025-10-31." + reason},
		{"it is not due", "ending", "", true, []facts.CandidateGroup{{}}, "Python 3.9 gets security fixes until 2025-10-31." + reason},
		{"not audited", "eol", facts.UpgradeEnded, false, nil, "Python 3.9 has had no security fixes since 2025-10-31." + reason},
		{"long support", "supported", "", true, []facts.CandidateGroup{{}}, ""},
	} {
		base := &facts.RuntimeBaseline{Runtime: "python", Current: "3.9.10", CurrentStatus: tc.status, CurrentEOL: "2025-10-31",
			Recommended: "3.13.x", Upgrade: tc.upgrade}
		candidates := &facts.ProjectCandidates{Dir: ".", Ecosystem: "python", Runtime: base, Groups: tc.groups}
		planUpgradeAlone(candidates, tc.audited)
		if got := candidates.Runtime; candidates.Plan != nil || got.Upgrade != "" || slices.Contains(got.Limits, limitUpgradeWithoutOrder) != (tc.note != "") {
			t.Errorf("%s: plan %+v, upgrade %q, limits %v", tc.name, candidates.Plan, got.Upgrade, got.Limits)
		}
		if got := endOfLifeNote(candidates.Runtime, 6); got != tc.note {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.note)
		}
		if base.Upgrade != tc.upgrade || len(base.Limits) != 0 {
			t.Errorf("%s: the shared baseline changed", tc.name)
		}
	}
}

// A Python line that ends within a year and is not due keeps the ordered plan of the other updates. It
// is judged on today's line.
func TestPythonPlanBeforeTheUpgradeIsDue(t *testing.T) {
	parallel(t)
	out := pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil),
		withPythonFiles(t, map[string]string{".python-version": "3.11.4\n"}))
	entry, projection := projectionOf(t, out)
	if b := entry.Runtime; b.CurrentStatus != "ending" || b.Upgrade != "" || projection.Line != "3.11" {
		t.Errorf("runtime %+v", b)
	}
	if entry.Plan == nil || !slices.ContainsFunc(entry.Plan.Actions, func(a facts.PlanAction) bool { return a.Package == "zz-easy" }) ||
		slices.ContainsFunc(entry.Plan.Actions, func(a facts.PlanAction) bool {
			return a.Action == "runtime-upgrade" || a.Basis == "projected" || a.Prerequisite != ""
		}) {
		t.Errorf("plan %+v", entry.Plan)
	}
	if p := onlyProject(t, out); p.NoPlan != nil || len(p.Steps) == 0 || len(p.Runtimes) != 0 {
		t.Errorf("no plan %+v, %d steps, runtimes %+v", p.NoPlan, len(p.Steps), p.Runtimes)
	}
	if !bytes.Contains(get(t, filepath.Join(out, "digest.md")), []byte("Python 3.11 gets security fixes until 2027-10. The plan has no upgrade yet.")) {
		t.Error("the digest does not say when the upgrade comes")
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
	// Node has two lines, so none is left untried.
	_, out := eolRun(t, lifecycleTime, ">=99", map[string]string{".nvmrc": "18.19.0\n"})
	if b := baselineOf(t, out); slices.Contains(b.Limits, limit) {
		t.Errorf("node: limits %v", b.Limits)
	}
}
