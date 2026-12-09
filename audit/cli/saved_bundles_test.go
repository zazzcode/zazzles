package cli

import (
	"os"
	"path/filepath"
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
