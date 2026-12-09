package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
)

// savedDigestsOut, when set, names a directory where TestSavedBundleDigests writes each saved
// bundle's digest.md and dependencies.jsonl for reading.
const savedDigestsOut = "ZAZZLES_AUDIT_SAVED_DIGESTS"

// TestSavedBundleDigests replays the saved bundles of ZAZZLES_AUDIT_SAVED_BUNDLES and checks
// their digests: the accounting balances, every record validates and fits its cap, and
// digest.md fits its cap. The measured figures are logged.
func TestSavedBundleDigests(t *testing.T) {
	root := os.Getenv(savedBundlesEnv)
	if root == "" {
		t.Skip(savedBundlesEnv + " is not set")
	}
	fakeTools(t)
	env := testEnv()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	for _, tc := range []struct {
		name       string
		reevaluate bool
		affected   int
		optional   bool
		// dependencies and refresh are the expected dependency rows and the least refresh-set
		// size; ids must all be present.
		dependencies, runtime, refresh int
		ids                            []string
	}{
		{name: "nodegoat", reevaluate: true, affected: 189, dependencies: 29, runtime: 1, refresh: 24},
		{name: "vuln-nextjs", reevaluate: true, affected: 11, ids: []string{"dep:package.json:next", "dep:targets/react2shell/package.json:next"}},
		{name: "vulnerable-node", optional: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saved := filepath.Join(root, tc.name)
			if _, err := os.Stat(filepath.Join(saved, "raw", "run.json")); err != nil {
				if tc.optional {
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
			md, jsonl := get(t, filepath.Join(out, digestName)), get(t, filepath.Join(out, dependenciesName))
			records, err := depdigest.Decode(jsonl)
			if err != nil {
				t.Fatal(err)
			}
			kinds := map[string]int{}
			cleared, left, largest, decision := 0, 0, 0, 0
			refresh := 0
			for _, line := range bytes.Split(bytes.TrimSuffix(jsonl, []byte("\n")), []byte("\n")) {
				largest = max(largest, len(line))
			}
			runtimeOrder := map[string]int{}
			var runtime *depdigest.Record
			for i, r := range records {
				if r.Kind == depdigest.KindRuntime {
					runtimeOrder[r.ID] = *r.Order
					runtime = &records[i]
				}
			}
			for _, r := range records {
				kinds[r.Kind]++
				if r.Order != nil && r.Clears != nil {
					cleared += r.Clears.Copies
				}
				for _, c := range r.Residual {
					left += c.Copies
				}
				if r.Kind == depdigest.KindResidual {
					left += r.Affected.Copies
				}
				if r.Kind == depdigest.KindSet && strings.HasSuffix(r.ID, ":refresh") {
					refresh = r.Set.Packages
				}
				if (r.Order != nil || r.Kind == depdigest.KindResidual) && depdigest.InDecisionSet(r, runtimeOrder, runtime) {
					decision++
				}
			}
			t.Logf("%s: rows by kind %v; refresh set %d names; sum(clears) %d + left %d = %d; digest.md %d bytes (target 20480, cap 32768); dependencies.jsonl %d bytes; largest record %d bytes; decision set %d records",
				tc.name, kinds, refresh, cleared, left, cleared+left, len(md), len(jsonl), largest, decision)
			if dir := os.Getenv(savedDigestsOut); dir != "" {
				put(t, filepath.Join(dir, tc.name, digestName), md)
				put(t, filepath.Join(dir, tc.name, dependenciesName), jsonl)
			}
			if tc.affected != 0 && cleared+left != tc.affected {
				t.Errorf("sum(clears) %d + left %d != %d", cleared, left, tc.affected)
			}
			if tc.dependencies != 0 && (kinds[depdigest.KindDependency] != tc.dependencies || kinds[depdigest.KindRuntime] != tc.runtime || refresh < tc.refresh) {
				t.Errorf("dependency rows %d (want %d), runtime rows %d (want %d), refresh set %d (want at least %d)",
					kinds[depdigest.KindDependency], tc.dependencies, kinds[depdigest.KindRuntime], tc.runtime, refresh, tc.refresh)
			}
			ids := map[string]bool{}
			for _, r := range records {
				ids[r.ID] = true
			}
			for _, id := range tc.ids {
				if !ids[id] {
					t.Errorf("no record %s", id)
				}
			}
			if len(md) > depdigest.DigestLimit {
				t.Errorf("digest.md is %d bytes", len(md))
			}
			if largest > depdigest.RecordLimit {
				t.Errorf("largest record %d bytes", largest)
			}
		})
	}
}
