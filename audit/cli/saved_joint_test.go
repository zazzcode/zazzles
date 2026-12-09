package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// TestSavedBundleJoint is Audit 13.07 AC11: the saved vuln-nextjs bundle re-evaluated offline
// tries the linter and its shared configuration package together, as a shared residual
// (glob 7.2.3 is reached by both). The outcome and reason are recorded, not required to
// succeed; the specification's change log keeps them.
func TestSavedBundleJoint(t *testing.T) {
	root := os.Getenv(savedBundlesEnv)
	if root == "" {
		t.Skip(savedBundlesEnv + " is not set")
	}
	fakeTools(t)
	env := testEnv()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	out := filepath.Join(t.TempDir(), "out")
	if r := invoke(env, "ingest", "--raw", filepath.Join(root, "vuln-nextjs"), "--reevaluate", "--out", out); r.code != 0 && r.code != 1 {
		t.Fatalf("replay exited %d: %s", r.code, r.stderr)
	}
	var companion struct {
		Candidates []facts.ProjectCandidates `json:"candidates"`
	}
	if err := json.Unmarshal(get(t, filepath.Join(out, companionName)), &companion); err != nil {
		t.Fatal(err)
	}
	project := companion.Candidates[0]
	i := slices.IndexFunc(project.Joint, func(j facts.JointRecommendation) bool {
		names := []string{}
		for _, c := range j.Controllers {
			names = append(names, c.Name)
		}
		slices.Sort(names)
		return slices.Equal(names, []string{"eslint", "eslint-config-next"})
	})
	if i < 0 {
		t.Fatalf("the linter set was not tried: %+v", project.Joint)
	}
	linter := project.Joint[i]
	if linter.Origin != "shared_residual" {
		t.Fatalf("linter set origin %s", linter.Origin)
	}
	t.Logf("linter set: status %s, reason %s, trials %d, added %d; plan.joint %v", linter.Status, linter.Reason, linter.Trials,
		linter.Added, project.Plan.Joint)
}
