package intake

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"
)

// InspectRepository holds a capture whose comparison context cannot bind to the committed
// inventory, which Inspect alone accepts, and names the declared and the inventory directories.
func TestInspectRepositoryBindsTheCapture(t *testing.T) {
	base, repo := t.TempDir(), t.TempDir()
	fixtureGit(t, repo, "init", "-q")
	request := fixtureRequest(t, base, repo, "1.0.0", true, false)
	for _, tc := range []struct {
		name  string
		roots []string
		want  string
	}{
		{name: "no comparison context"},
		{name: "the inventory's directories", roots: []string{"apps/peer", "."}},
		{name: "a directory the inventory does not have", roots: []string{".", "apps/peer", "apps/peer/member"},
			want: `comparison binding: all binding: comparison capture declared project roots ["." "apps/peer" "apps/peer/member"] differ from the committed inventory's project directories ["." "apps/peer"]; declare the inventory's directories and capture again`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := request
			if tc.roots != nil {
				declaration, err := json.Marshal(map[string]any{
					"schema": comparisonContextSchema, "kind": "declaration", "lineage": "fixture", "baseline_revision": request.Revision,
					"project_roots": tc.roots, "resolver": map[string]string{"executable": "npm", "version": "11.7.0"},
					"runtime":         []map[string]string{{"runtime": "node 24", "platform": "linux-x64"}},
					"evidence_origin": map[string]string{"class": "saved_outputs"},
				})
				if err != nil {
					t.Fatal(err)
				}
				dir := t.TempDir()
				context := filepath.Join(dir, "context.json")
				writeFixture(t, context, string(declaration))
				all := auditCapture(t, repo, filepath.Join(dir, "saved"), 0, "--no-input", "--comparison-context", context)
				prod := all
				prod.Scope = "production"
				request.Bundles = []Bundle{all, prod}
			}
			alone, err := InspectCommitted(repo, request)
			if err != nil || !alone.Qualified {
				t.Fatalf("InspectCommitted: qualified=%t reasons=%v error=%v", alone.Qualified, alone.Reasons, err)
			}
			got, err := InspectRepository(repo, request)
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" {
				if !got.Qualified || got.RecommendationsAvailable != alone.RecommendationsAvailable || len(got.Reasons) != 0 {
					t.Fatalf("qualified=%t recommendations=%t reasons=%v, want the result of InspectCommitted", got.Qualified, got.RecommendationsAvailable, got.Reasons)
				}
				return
			}
			if got.Qualified || got.RecommendationsAvailable || !slices.Equal(got.Reasons, []string{tc.want}) {
				t.Fatalf("qualified=%t recommendations=%t reasons=%q, want a hold with %q", got.Qualified, got.RecommendationsAvailable, got.Reasons, tc.want)
			}
			if !slices.Equal(got.Keys, alone.Keys) || len(got.Coverage) != len(alone.Coverage) {
				t.Errorf("the hold dropped the objective or its coverage")
			}
		})
	}
}
