package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

var plannedLine = regexp.MustCompile(`Planned: (\d+) cleared by \d+ rows?\. Left: (\d+) in`)

// TestSavedBundleConsolidatedResidual is Audit 11 AC9: the saved NodeGoat and vuln-nextjs
// audits, re-evaluated offline, carry no plan step at or below a plan action's target, the
// digest drops no step, and the copies whose clearing row differs from the evaluator 5 replay
// are cleared by the rows listed here.
func TestSavedBundleConsolidatedResidual(t *testing.T) {
	root := os.Getenv(savedBundlesEnv)
	if root == "" {
		t.Skip(savedBundlesEnv + " is not set")
	}
	fakeTools(t)
	env := testEnv()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	for _, tc := range []struct {
		name          string
		cleared, left string
		// clearedBy names, by location, the row that clears a copy whose clearing row differs
		// from the evaluator 5 replay.
		clearedBy map[string]string
		// kept names, by location, a selector the consolidated graph keeps on a remaining copy:
		// the declaring location and its range.
		kept map[string][2]string
	}{
		{name: "nodegoat", cleared: "115", left: "74",
			clearedBy: map[string]string{
				// Removed by one pick beside another chosen with resolution: still cleared.
				"node_modules/adm-zip":                    "dep:package.json:selenium-webdriver",
				"node_modules/xml2js":                     "dep:package.json:selenium-webdriver",
				"node_modules/helmet-csp":                 "dep:package.json:helmet",
				"node_modules/connect/node_modules/debug": "dep:package.json:helmet",
				"node_modules/connect/node_modules/ms":    "dep:package.json:helmet",
				// Parent steps leave a selector, so the override set clears them.
				"node_modules/cookie":    "set:.:override",
				"node_modules/fsevents":  "set:.:override",
				"node_modules/braces":    "set:.:override",
				"node_modules/lodash":    "set:.:override",
				"node_modules/minimatch": "set:.:override",
				"node_modules/qs":        "set:.:override",
				// Covered on the consolidated graph by an appended child refresh.
				"node_modules/mocha/node_modules/ms": "set:.:refresh",
				"node_modules/send":                  "set:.:refresh",
			},
			kept: map[string][2]string{
				"node_modules/cookie":   {"node_modules/csurf", "0.3.1"},
				"node_modules/fsevents": {"node_modules/forever-monitor/node_modules/chokidar", "^1.2.7"},
			}},
		// Evaluator 7 (Audit 13.06): both next rows keep 15.5.29; the projected 16.5.1 that clears
		// one more copy crosses a breaking boundary 15.5.29 does not, so it is the full-coverage
		// alternative and the figures are unchanged. Evaluator 10: the one left copy (postcss
		// 8.4.14, `becomes_locked_copy`) is cleared by the row that clears its destination, the
		// override set, so 11 are cleared and none is left.
		{name: "vuln-nextjs", cleared: "11", left: "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saved := filepath.Join(root, tc.name)
			if _, err := os.Stat(filepath.Join(saved, "raw", "run.json")); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(t.TempDir(), "out")
			if r := invoke(env, "ingest", "--raw", saved, "--reevaluate", "--out", out); r.code != 0 && r.code != 1 {
				t.Fatalf("replay exited %d: %s", r.code, r.stderr)
			}
			var companion struct {
				Projects   []facts.ProjectCopies     `json:"projects"`
				Candidates []facts.ProjectCandidates `json:"candidates"`
			}
			if err := json.Unmarshal(get(t, filepath.Join(out, companionName)), &companion); err != nil {
				t.Fatal(err)
			}
			ids := map[string]string{}
			for _, p := range companion.Projects {
				for _, c := range p.Copies {
					ids[c.Location] = c.ID
				}
			}
			for _, cand := range companion.Candidates {
				checkSavedPlanSteps(t, cand.Plan)
			}
			md := string(get(t, filepath.Join(out, digestName)))
			if strings.Contains(md, "Dropped contradicting steps") || strings.Contains(string(get(t, filepath.Join(out, dependenciesName))), "residual_steps_dropped") {
				t.Error("the digest dropped a contradicting step")
			}
			if m := plannedLine.FindStringSubmatch(md); m == nil || m[1] != tc.cleared || m[2] != tc.left {
				t.Errorf("digest verdict %v, want %s cleared and %s left", m, tc.cleared, tc.left)
			}
			for location, row := range tc.clearedBy {
				line := jsonLines(t, queryOK(t, "copy", ids[location], "--bundle", out))
				if len(line) == 0 || line[0]["disposition"] != "cleared" || line[0]["by"] != row {
					t.Errorf("%s: %v, want cleared by %s", location, line, row)
				}
			}
			for location, selector := range tc.kept {
				i := slices.IndexFunc(companion.Candidates[0].Plan.Remaining, func(c facts.RecommendationCopy) bool { return c.Location == location })
				if i < 0 {
					t.Errorf("%s is not remaining", location)
					continue
				}
				entry := companion.Candidates[0].Plan.Remaining[i]
				if !slices.ContainsFunc(entry.Selectors, func(e facts.Edge) bool { return e.From == selector[0] && e.Range == selector[1] }) {
					t.Errorf("%s does not keep %v: %+v", location, selector, entry.Selectors)
				}
				for _, step := range entry.NextSteps {
					if step.Action == "parent-upgrade" && !slices.ContainsFunc(step.RemainingSelectors, func(e facts.Edge) bool { return e.From == selector[0] }) {
						t.Errorf("%s: parent step %s %s does not name the selector it leaves: %+v", location, step.Package, step.Target, step.RemainingSelectors)
					}
				}
			}
		})
	}
}

// checkSavedPlanSteps asserts that no remaining step names, for a package and location a plan
// action moves, a target at or below that action's target, and that a higher one starts from it.
func checkSavedPlanSteps(t *testing.T, plan *facts.ConsolidatedPlan) {
	t.Helper()
	if plan == nil {
		return
	}
	moved := map[[2]string]string{}
	for _, a := range plan.Actions {
		if a.Target != "" {
			moved[[2]string{a.Package, a.Location}] = a.Target
		}
	}
	for _, entry := range plan.Remaining {
		for _, step := range entry.NextSteps {
			target, ok := moved[[2]string{step.Package, step.Location}]
			if !ok || step.Target == "" {
				continue
			}
			if model.CompareVersions(step.Target, target) <= 0 || step.Current != target {
				t.Errorf("%s: step %s %s %s→%s against plan target %s", entry.Location, step.Action, step.Package, step.Current, step.Target, target)
			}
		}
	}
}
