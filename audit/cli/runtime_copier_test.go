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

// TestRuntimeCaptureAddsNoBundleReference: the inline lifecycle and schedule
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

// TestComparisonContextRolesUnchanged: the comparison capture of projects with runtime
// declarations records the same inputs and roles as before lifecycle capture. The multi target
// holds a Dockerfile, a workflow and a .python-version; none adds an input or a role.
func TestComparisonContextRolesUnchanged(t *testing.T) {
	multi := filepath.Join(t.TempDir(), "multi.json")
	put(t, multi, []byte(`{"schema":"zazzles.audit.comparison-context/v1","kind":"declaration","lineage":"lineage-runtime-multi",`+
		`"baseline_revision":"synthetic-baseline-1","project_roots":[".","apps/web","services/api"],`+
		`"resolver":{"executable":"pnpm","version":"10.0.0"},"runtime":[{"runtime":"node 24","platform":"linux-x64"}],`+
		`"evidence_origin":{"class":"saved_outputs"}}`+"\n"))
	for _, tc := range []struct {
		fixture, context string
		want             []string
	}{
		{"eol-node", "../testdata/compare/contexts/npm.json", []string{".node-version=runtime_pin", ".npmrc=registry_policy", ".nvmrc=runtime_pin",
			"npm-shrinkwrap.json=lock", "package-lock.json=lock", "package.json=root_manifest"}},
		{"multi", multi, []string{
			".node-version=runtime_pin", ".npmrc=registry_policy", ".nvmrc=runtime_pin", ".pnpmfile.cjs=resolver_hook",
			"package.json=root_manifest", "packages/lib/package.json=member_manifest", "pnpm-lock.yaml=lock",
			"pnpm-workspace.yaml=workspace_config", "requirements.txt=pins",
			"apps/web/.node-version=runtime_pin", "apps/web/.npmrc=registry_policy", "apps/web/.nvmrc=runtime_pin",
			"apps/web/npm-shrinkwrap.json=lock", "apps/web/package-lock.json=lock", "apps/web/package.json=root_manifest",
			"services/api/.python-version=runtime_pin", "services/api/Pipfile.lock=lock", "services/api/poetry.lock=lock",
			"services/api/pyproject.toml=root_manifest", "services/api/uv.lock=lock"}},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			_, out := lifecycleRun(t, tc.fixture, 0, "--comparison-context", tc.context)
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
			slices.Sort(got)
			want := slices.Sorted(slices.Values(tc.want))
			if !slices.Equal(got, want) {
				t.Fatalf("comparison inputs %v, want %v", got, want)
			}
		})
	}
}
