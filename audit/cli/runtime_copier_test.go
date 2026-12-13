package cli

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// gatherBundleRefs collects every {path, sha256} pair whose path starts with raw/, as the
// Agent's intake copier does.
func gatherBundleRefs(value any, refs map[string]string) {
	switch v := value.(type) {
	case map[string]any:
		name, hasPath := v["path"].(string)
		sum, hasSum := v["sha256"].(string)
		if hasPath && hasSum && strings.HasPrefix(name, "raw/") {
			refs[name] = sum
		}
		for _, child := range v {
			gatherBundleRefs(child, refs)
		}
	case []any:
		for _, child := range v {
			gatherBundleRefs(child, refs)
		}
	}
}

// pathDigestObjects counts the objects holding both a path and a sha256 key.
func pathDigestObjects(value any) int {
	count := 0
	switch v := value.(type) {
	case map[string]any:
		_, hasPath := v["path"]
		_, hasSum := v["sha256"]
		if hasPath && hasSum {
			count++
		}
		for _, child := range v {
			count += pathDigestObjects(child)
		}
	case []any:
		for _, child := range v {
			count += pathDigestObjects(child)
		}
	}
	return count
}

// TestRuntimeCaptureAddsNoBundleReference (plan decision 17): the inline lifecycle and schedule
// objects hold no {path, sha256} pair, so the bundle references a copier follows are those of
// run.json without them.
func TestRuntimeCaptureAddsNoBundleReference(t *testing.T) {
	bundles := map[string]string{}
	for _, fixture := range []string{"eol-node", "eol-python", "multi"} {
		_, bundles[fixture] = lifecycleRun(t, fixture, 0)
	}
	bundles["vuln-nextjs"] = goldenBundle(t, "pnpm/vuln-nextjs")
	for name, out := range bundles {
		var run map[string]any
		if err := json.Unmarshal(get(t, filepath.Join(out, "raw", "run.json")), &run); err != nil {
			t.Fatal(err)
		}
		if run["runtime_lifecycle"] == nil || run["runtime_schedules"] == nil {
			t.Fatalf("%s: run.json lacks an inline lifecycle object or schedule", name)
		}
		for _, field := range []string{"runtime_lifecycle", "runtime_schedules"} {
			if n := pathDigestObjects(run[field]); n != 0 {
				t.Errorf("%s: %s holds %d {path, sha256} objects", name, field, n)
			}
		}
		all, without := map[string]string{}, map[string]string{}
		gatherBundleRefs(run, all)
		delete(run, "runtime_lifecycle")
		delete(run, "runtime_schedules")
		gatherBundleRefs(run, without)
		if len(all) != len(without) {
			t.Errorf("%s: references %v, without the inline objects %v", name, all, without)
		}
	}
}

// TestComparisonContextRolesUnchanged (plan decision 17): the comparison capture of a project
// with runtime declarations records the same inputs and roles as before lifecycle capture.
func TestComparisonContextRolesUnchanged(t *testing.T) {
	_, out := lifecycleRun(t, "eol-node", 0, "--comparison-context", "../testdata/compare/contexts/npm.json")
	var capture struct {
		Observed struct {
			Projects []struct {
				Inputs []struct{ Path, Role string } `json:"inputs"`
			} `json:"projects"`
		} `json:"observed"`
	}
	if err := json.Unmarshal(get(t, filepath.Join(out, "raw", "comparison-context.json")), &capture); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range capture.Observed.Projects {
		for _, input := range p.Inputs {
			got = append(got, input.Path+"="+input.Role)
		}
	}
	want := []string{".node-version=runtime_pin", ".npmrc=registry_policy", ".nvmrc=runtime_pin", "npm-shrinkwrap.json=lock",
		"package-lock.json=lock", "package.json=root_manifest"}
	if !slices.Equal(got, want) {
		t.Fatalf("comparison inputs %v, want %v", got, want)
	}
}
