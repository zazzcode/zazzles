package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// nodegoatBaseline is each controller's target and covered count on the saved NodeGoat bundle
// re-evaluated by the Audit 11 evaluator (6).
var nodegoatBaseline = []struct {
	controller, target string
	covered            int
}{
	{"node_modules/async", "", 0}, {"node_modules/body-parser", "", 0}, {"node_modules/cross-env", "", 1}, {"node_modules/csurf", "", 0},
	{"node_modules/cypress", "", 2}, {"node_modules/express", "4.22.0", 5}, {"node_modules/express-session", "1.18.2", 1},
	{"node_modules/forever", "", 10}, {"node_modules/grunt", "", 3}, {"node_modules/grunt-cli", "", 7}, {"node_modules/grunt-concurrent", "", 3},
	{"node_modules/grunt-contrib-jshint", "", 1}, {"node_modules/grunt-contrib-watch", "", 1}, {"node_modules/grunt-env", "", 2},
	{"node_modules/grunt-if", "", 3}, {"node_modules/grunt-jsbeautifier", "", 5}, {"node_modules/grunt-mocha-test", "", 0},
	{"node_modules/grunt-npm-install", "", 3}, {"node_modules/grunt-retire", "", 3}, {"node_modules/helmet", "4.6.0", 3},
	{"node_modules/jshint", "", 1}, {"node_modules/marked", "4.3.0", 1}, {"node_modules/mocha", "4.0.0", 2}, {"node_modules/mongodb", "", 1},
	{"node_modules/nodemon", "", 13}, {"node_modules/selenium-webdriver", "4.0.0", 5}, {"node_modules/swig", "", 0},
	{"node_modules/underscore", "1.13.8", 1}, {"node_modules/zaproxy", "", 0},
}

// TestSavedBundleProjection is Audit 13.06 AC12: the saved NodeGoat bundle re-evaluated offline.
// The saved inputs hold only the packages captured before projection existed, so most projected
// trees stop with projection_metadata_incomplete; the counts are recorded here and in the
// specification's change log.
func TestSavedBundleProjection(t *testing.T) {
	root := os.Getenv(savedBundlesEnv)
	if root == "" {
		t.Skip(savedBundlesEnv + " is not set")
	}
	fakeTools(t)
	env := testEnv()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	out := filepath.Join(t.TempDir(), "out")
	if r := invoke(env, "ingest", "--raw", filepath.Join(root, "nodegoat"), "--reevaluate", "--out", out); r.code != 0 && r.code != 1 {
		t.Fatalf("replay exited %d: %s", r.code, r.stderr)
	}
	var companion struct {
		Candidates []facts.ProjectCandidates `json:"candidates"`
	}
	if err := json.Unmarshal(get(t, filepath.Join(out, companionName)), &companion); err != nil {
		t.Fatal(err)
	}
	recs := *companion.Candidates[0].Recommendations
	trials, changedRoute, projected := 0, 0, 0
	reasons, outcomes := map[string]int{}, map[string]int{}
	for _, rec := range recs {
		for _, trial := range rec.Evaluated {
			trials++
			if slices.Contains(trial.Held, "changed_dependency_route") {
				changedRoute++
				if trial.Projected {
					t.Errorf("%s %s: a projected trial still holds changed_dependency_route", rec.Controller.Name, trial.Target)
				}
			}
			if !trial.Projected {
				continue
			}
			projected++
			outcomes[trial.Status]++
			for _, code := range trial.Held {
				if len(code) > len("projection_") && code[:len("projection_")] == "projection_" {
					reasons[code]++
				}
			}
		}
	}
	t.Logf("trials %d, changed_dependency_route %d, projected %d, outcomes %v, stop reasons %v", trials, changedRoute, projected, outcomes, reasons)
	// Baseline (evaluator 6): 707 trials, 246 held changed_dependency_route. Releases that are not
	// projected keep the hold; every projected trial replaces it.
	if trials != 707 || changedRoute != 226 || projected != 24 || reasons["projection_metadata_incomplete"] != 20 || len(reasons) != 1 ||
		outcomes["candidate-found"] != 3 || outcomes["unknown"] != 21 {
		t.Errorf("projection counts changed: trials %d, changed_dependency_route %d, projected %d, outcomes %v, reasons %v",
			trials, changedRoute, projected, outcomes, reasons)
	}
	// A projected alternative's clears and leaves come from the projected trial the evaluator
	// recorded for that release.
	recorded := map[[2]string]facts.RecommendationTrial{}
	for _, rec := range recs {
		for _, trial := range rec.Evaluated {
			recorded[[2]string{rec.Controller.Name, trial.Target}] = trial
		}
	}
	for _, line := range bytes.Split(bytes.TrimSpace(get(t, filepath.Join(out, dependenciesName))), []byte("\n")) {
		var record struct {
			Name         string `json:"name"`
			Alternatives []struct {
				Kind, Target string
				Clears       int  `json:"clears"`
				Leaves       *int `json:"leaves"`
			} `json:"alternatives"`
		}
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatal(err)
		}
		for _, alt := range record.Alternatives {
			trial, ok := recorded[[2]string{record.Name, alt.Target}]
			if ok && trial.Projected && alt.Clears != trial.Covered {
				t.Errorf("%s %s %s: digest clears %d, projected trial covers %d", record.Name, alt.Kind, alt.Target, alt.Clears, trial.Covered)
			}
		}
	}
	if len(recs) != len(nodegoatBaseline) {
		t.Fatalf("%d recommendations, want %d", len(recs), len(nodegoatBaseline))
	}
	for i, want := range nodegoatBaseline {
		rec := recs[i]
		target := ""
		if len(rec.Actions) > 0 {
			target = rec.Actions[0].Target
		}
		// The selected target is unchanged for every controller, so its covered set contains the
		// baseline's: the same count on the same target.
		if rec.Controller.To != want.controller || target != want.target || len(rec.Covered) < want.covered || rec.Projection != nil {
			t.Errorf("%s: target %q covered %d, baseline %s %q %d", rec.Controller.To, target, len(rec.Covered), want.controller, want.target, want.covered)
		}
	}
}
