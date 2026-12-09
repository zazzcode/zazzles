package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// savedBundlesEnv names a directory holding copies of saved audits, each a whole bundle
// directory: nodegoat/ (evaluator 5, earlier layout) and vuln-nextjs/ (evaluator 4), both
// re-evaluated because this build's evaluator refuses them otherwise, and vulnerable-node/
// (first evaluator, no saved assessment time), which replays as a legacy bundle.
const savedBundlesEnv = "ZAZZLES_AUDIT_SAVED_BUNDLES"

func TestSavedBundleBudgets(t *testing.T) {
	root := os.Getenv(savedBundlesEnv)
	if root == "" {
		t.Skip(savedBundlesEnv + " is not set")
	}
	fakeTools(t)
	env := testEnv()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	for _, tc := range []struct {
		name               string
		reevaluate         bool
		bundle, companion  int64
		findings, optional int64
	}{
		{name: "nodegoat", reevaluate: true, bundle: 10_000_000, companion: 2_000_000, findings: 2_000_000},
		{name: "vuln-nextjs", reevaluate: true, bundle: 16_000_000},
		{name: "vulnerable-node", optional: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saved := filepath.Join(root, tc.name)
			if _, err := os.Stat(filepath.Join(saved, "raw", "run.json")); err != nil {
				if tc.optional != 0 {
					t.Skip("not present")
				}
				t.Fatal(err)
			}
			out := filepath.Join(t.TempDir(), "out")
			args := []string{"ingest", "--raw", saved, "--out", out}
			if tc.reevaluate {
				args = append(args, "--reevaluate")
			}
			result := invoke(env, args...)
			if result.code != 0 && result.code != 1 {
				t.Fatalf("replay exited %d: %s", result.code, result.stderr)
			}
			sizes := map[string]int64{"bundle": bundleSize(t, out)}
			for _, name := range []string{"findings.json", companionName, filepath.FromSlash(candidateInputsPath)} {
				if info, err := os.Stat(filepath.Join(out, name)); err == nil {
					sizes[name] = info.Size()
				}
			}
			t.Logf("%s: bundle %d, findings.json %d, remediation.json %d, inputs %d bytes", tc.name, sizes["bundle"],
				sizes["findings.json"], sizes[companionName], sizes[filepath.FromSlash(candidateInputsPath)])
			for name, budget := range map[string]int64{"bundle": tc.bundle, companionName: tc.companion, "findings.json": tc.findings} {
				if budget != 0 && sizes[name] > budget {
					t.Errorf("%s is %d bytes, over its %d-byte budget", name, sizes[name], budget)
				}
			}
		})
	}
}

// TestSavedBundleReleaseAge is Audit 12 AC8: the saved vuln-nextjs bundle, captured before the
// policy record, re-evaluates offline to "Release age: not captured." in the digest, the summary
// and the report, and its candidates' release age stays null: replay infers no policy.
func TestSavedBundleReleaseAge(t *testing.T) {
	root := os.Getenv(savedBundlesEnv)
	if root == "" {
		t.Skip(savedBundlesEnv + " is not set")
	}
	fakeTools(t)
	env := testEnv()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	out := filepath.Join(t.TempDir(), "out")
	result := invoke(env, "ingest", "--raw", filepath.Join(root, "vuln-nextjs"), "--reevaluate", "--out", out)
	if result.code != 0 && result.code != 1 {
		t.Fatalf("replay exited %d: %s", result.code, result.stderr)
	}
	for _, p := range findings(t, out).Projects {
		if p.ReleaseAgePolicy != nil {
			t.Fatalf("%s: inferred policy %+v", p.Dir, p.ReleaseAgePolicy)
		}
	}
	summary, report := runConditions(t, out)
	if !strings.Contains(summary, "Release age: not captured.") || !strings.Contains(report, "Release age: not captured.") ||
		digestReleaseAge(t, out) != "Release age: not captured." {
		t.Fatalf("overview:\n%s\n%s\ndigest: %s", summary, report, digestReleaseAge(t, out))
	}
	candidates := companionCandidates(t, out)
	if len(candidates) == 0 || candidates[0].ReleaseAge != nil {
		t.Fatalf("candidates[0].release_age: %+v", candidates)
	}
}
