package intake

import (
	"cmp"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// InspectRepository holds a capture whose comparison context cannot bind to the committed
// inventory, which InspectCommitted alone accepts, and names the declared and the inventory
// directories. A trial declares the original baseline, not its own revision.
func TestInspectRepositoryBindsTheCapture(t *testing.T) {
	base, repo := t.TempDir(), t.TempDir()
	fixtureGit(t, repo, "init", "-q")
	request := fixtureRequest(t, base, repo, "1.0.0", true, false)
	for _, tc := range []struct {
		name     string
		roots    []string
		baseline string
		want     string
	}{
		{name: "no comparison context"},
		{name: "the inventory's directories", roots: []string{"apps/peer", "."}},
		{name: "a trial captured against an older baseline", roots: []string{".", "apps/peer"}, baseline: strings.Repeat("a", 40)},
		{name: "an abbreviated baseline", roots: []string{".", "apps/peer"}, baseline: "abc1234",
			want: "comparison binding: comparison capture binding requires a full baseline revision"},
		{name: "a directory the inventory does not have", roots: []string{".", "apps/peer", "apps/peer/member"},
			want: `comparison binding: all binding: comparison capture declared project roots ["." "apps/peer" "apps/peer/member"] differ from the committed inventory's project directories ["." "apps/peer"]; declare the inventory's directories and capture again`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := request
			if tc.roots != nil {
				request.Bundles = contextCapture(t, repo, cmp.Or(tc.baseline, request.Revision), tc.roots)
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

// contextCapture captures repo with a comparison context that declares the baseline and roots.
func contextCapture(t *testing.T, repo, baseline string, roots []string, extra ...string) []Bundle {
	t.Helper()
	declaration, err := json.Marshal(map[string]any{
		"schema": comparisonContextSchema, "kind": "declaration", "lineage": "fixture", "baseline_revision": baseline,
		"project_roots": roots, "resolver": map[string]string{"executable": "npm", "version": "11.7.0"},
		"runtime":         []map[string]string{{"runtime": "node 24", "platform": "linux-x64"}},
		"evidence_origin": map[string]string{"class": "saved_outputs"},
	})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	context := filepath.Join(dir, "context.json")
	writeFixture(t, context, string(declaration))
	all := auditCapture(t, repo, filepath.Join(dir, "saved"), 0, append([]string{"--no-input", "--comparison-context", context}, extra...)...)
	prod := all
	prod.Scope = "production"
	return []Bundle{all, prod}
}

// The hold clears recommendations that were available, on which strict inspection exits 2. A
// repository failure is a command error and no hold.
func TestInspectRepositoryClearsAvailableRecommendations(t *testing.T) {
	request := lockedMinimumRequest(t)
	repo := filepath.Join(filepath.Dir(request.Bundles[0].Directory), "fixture")
	for _, tc := range []struct {
		roots []string
		want  bool
	}{{[]string{"."}, true}, {[]string{".", "member"}, false}} {
		request.Bundles = contextCapture(t, repo, request.Revision, tc.roots, "--remediation-facts")
		if alone, err := InspectCommitted(repo, request); err != nil || !alone.RecommendationsAvailable {
			t.Fatalf("InspectCommitted: recommendations=%t reasons=%v error=%v", alone.RecommendationsAvailable, alone.Reasons, err)
		}
		got, err := InspectRepository(repo, request)
		if err != nil || got.RecommendationsAvailable != tc.want || got.Qualified != tc.want {
			t.Errorf("roots %v: qualified=%t recommendations=%t reasons=%v error=%v, want %t", tc.roots, got.Qualified, got.RecommendationsAvailable, got.Reasons, err, tc.want)
		}
	}
	other := request
	other.Tree = strings.Repeat("b", 40)
	if _, err := InspectRepository(repo, other); err == nil || !strings.Contains(err.Error(), "differs from the committed revision") {
		t.Errorf("another tree: error %v, want a command error and no hold", err)
	}
	if _, err := InspectRepository(t.TempDir(), request); err == nil {
		t.Error("a directory that is not the repository was inspected")
	}
	// The inventory never reads .nvmrc, so only the binding meets its missing object.
	object := fixtureGit(t, repo, "rev-parse", request.Revision+":.nvmrc")
	if err := os.Remove(filepath.Join(repo, ".git", "objects", object[:2], object[2:])); err != nil {
		t.Fatal(err)
	}
	if got, err := InspectRepository(repo, request); !errors.Is(err, errCommittedRead) {
		t.Errorf("missing object: reasons=%v error=%v, want a command error", got.Reasons, err)
	}
}
