package cli

import (
	"fmt"
	"net/http"
	"path/filepath"
	"sync/atomic"
	"testing"
)

// TestRecommendationPythonInlineOptions checks whether the first line
// permits a public lookup for the package on the second line.
func TestRecommendationPythonInlineOptions(t *testing.T) {
	parallel(t)
	fakeTools(t)
	for _, tc := range []struct {
		name, line string
		exit       int
		public     bool
	}{
		{"unknown option", "demo==1.0 --new-index https://example.invalid/simple", 3, false},
		{"hash and comment", "demo==1.0 --hash=sha256:abc # --new-index x", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			target, out, raw := filepath.Join(dir, "target"), filepath.Join(dir, "out"), filepath.Join(dir, "pip.json")
			put(t, filepath.Join(target, "requirements.txt"), []byte(tc.line+"\n"+recommendationChild+"==1.0.0\n"))
			put(t, raw, []byte(fmt.Sprintf(`{"dependencies":[{"name":%q,"version":"1.0.0","vulns":[{"id":"FIXTURE-2026-1","fix_versions":["1.1.0"]}]}],"fixes":[]}`, recommendationChild)))
			var calls atomic.Int32
			env := testEnv()
			env.publicPyPIDefaults = func(string) bool { return true }
			env.advisoryTransport = adviceTransport(noAdvisoryLookup)
			env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
				calls.Add(1)
				return pypiFixtureResponse(req)
			})
			expect(t, tc.exit, env, "ingest", "--target", target, "--sources", "osv", "--remediation-facts", "--pip-all", ".::requirements.txt="+raw, "--out", out)
			candidates := readRecommendationCompanion(t, out).Candidates
			if len(candidates) != 1 || len(candidates[0].Assessments) != 1 || len(candidates[0].Assessments[0].Results) == 0 {
				t.Fatal("expected a recommendation assessment for the second pin")
			}
			result := candidates[0].Assessments[0].Results[0]
			if result.Package != recommendationChild {
				t.Fatalf("assessed %q, want %q", result.Package, recommendationChild)
			}
			if tc.public {
				if calls.Load() == 0 || result.Reason == "registry_ineligible" {
					t.Errorf("public pin held, reason=%q requests=%d", result.Reason, calls.Load())
				}
			} else if calls.Load() != 0 || result.Status != "unknown" || result.Reason != "registry_ineligible" {
				t.Errorf("expected no lookup and unknown/registry_ineligible, got %d requests and %s/%s", calls.Load(), result.Status, result.Reason)
			}
		})
	}
}
