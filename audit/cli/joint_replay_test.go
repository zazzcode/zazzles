package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// AC9 (Audit 13.07): a bundle with a picked joint recommendation, the two-controller query
// fixture, replays byte for byte; the previous evaluator's bundle needs --reevaluate and then
// gives the same companion offline.
func TestJointRawReplay(t *testing.T) {
	out := queryTwoControllers(t)
	companion := get(t, filepath.Join(out, companionName))
	var doc projectionCompanion
	if err := json.Unmarshal(companion, &doc); err != nil {
		t.Fatal(err)
	}
	project := doc.Candidates[0]
	if len(project.Joint) != 1 || project.Plan == nil || len(project.Plan.Joint) != 1 || project.Plan.Joint[0] != project.Joint[0].ID {
		t.Fatalf("fixture has no picked joint recommendation: %+v", project.Joint)
	}
	dir := t.TempDir()
	env := testEnv()
	replayExact(t, env, out, filepath.Join(dir, "replay"))
	previous := evaluatorBundle(t, out, filepath.Join(dir, "previous"), recommendationEvaluator-1)
	if result := expect(t, 3, env, "ingest", "--raw", previous, "--out", filepath.Join(dir, "refused")); !strings.Contains(result.stderr, "--reevaluate") {
		t.Fatalf("mismatch error does not name --reevaluate: %s", result.stderr)
	}
	again := filepath.Join(dir, "reevaluated")
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	expect(t, 0, env, "ingest", "--raw", previous, "--reevaluate", "--out", again)
	if !bytes.Equal(get(t, filepath.Join(again, companionName)), companion) {
		t.Fatal("re-evaluation differs from this evaluator's companion on the same inputs")
	}
}
