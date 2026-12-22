package cli

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// gatherBundleRefs collects every {path, sha256} pair whose path starts with raw/.
func gatherBundleRefs(t *testing.T, value any, refs map[string]string) {
	t.Helper()
	switch v := value.(type) {
	case map[string]any:
		name, hasPath := v["path"].(string)
		sum, hasSum := v["sha256"].(string)
		if hasPath && hasSum && strings.HasPrefix(name, "raw/") {
			if previous, exists := refs[name]; exists && previous != sum {
				t.Fatalf("conflicting copier references for %s: %s and %s", name, previous, sum)
			}
			refs[name] = sum
		}
		for _, child := range v {
			gatherBundleRefs(t, child, refs)
		}
	case []any:
		for _, child := range v {
			gatherBundleRefs(t, child, refs)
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

// TestRuntimeCaptureAddsNoBundleReference compares complete path/digest pairs against
// independently captured manifests from the pre-discovery slice base.
func TestRuntimeCaptureAddsNoBundleReference(t *testing.T) {
	parallel(t)
	var expected map[string]map[string]string
	if err := json.Unmarshal(get(t, "../testdata/runtime/pre19/copier-refs.json"), &expected); err != nil {
		t.Fatal(err)
	}
	manifests := copierFixtureManifests(t)
	for name, data := range manifests {
		t.Run(name, func(t *testing.T) {
			var run map[string]any
			if err := json.Unmarshal(data, &run); err != nil {
				t.Fatal(err)
			}
			legacy := name == "recommendations/legacy08" || name == "recommendations/legacy10"
			for _, field := range []string{"runtime_lifecycle", "runtime_schedules"} {
				if run[field] == nil && !legacy {
					t.Errorf("run.json lacks %s", field)
				}
				if n := pathDigestObjects(run[field]); n != 0 {
					t.Errorf("%s holds %d {path, sha256} objects", field, n)
				}
			}
			actual := map[string]string{}
			gatherBundleRefs(t, run, actual)
			want, exists := expected[name]
			if !exists {
				t.Fatalf("no pre-discovery control for %s", name)
			}
			if !maps.Equal(actual, want) {
				for path, sha := range actual {
					if want[path] != sha {
						t.Errorf("reference %s has digest %s, pre-discovery digest %q", path, sha, want[path])
					}
				}
				for path, sha := range want {
					if _, exists := actual[path]; !exists {
						t.Errorf("pre-discovery reference missing: %s %s", path, sha)
					}
				}
			}
		})
	}
	for name := range expected {
		if _, exists := manifests[name]; !exists {
			t.Errorf("pre-discovery control %s has no current manifest", name)
		}
	}
}

func copierFixtureManifests(t *testing.T) map[string][]byte {
	t.Helper()
	read := func(out string) []byte { return get(t, filepath.Join(out, "raw", "run.json")) }
	manifests := map[string][]byte{}
	for _, tc := range []struct {
		name string
		exit int
		args []string
	}{
		{"eol-node", 0, nil}, {"eol-python", 0, nil}, {"multi", 0, nil},
		{"hostile", 3, nil}, {"bindings", 3, []string{"--ecosystems", "npm,python,php"}},
	} {
		fakeTools(t, "npm", "pnpm")
		pythonTool(t, "pip-audit", "2.10.1", "", get(t, "../testdata/pip-audit/outputs/clean.json"), 0)
		dir := t.TempDir()
		target := cloneFixture(t, dir, filepath.Join("runtime", tc.name))
		out := filepath.Join(dir, "out")
		expect(t, tc.exit, lifecycleEnv(), append([]string{"run", "--target", target, "--out", out, "--no-input"}, tc.args...)...)
		manifests[tc.name] = read(out)
	}
	for _, fixture := range []string{"pnpm/vuln-nextjs", "layouts/monorepo", "npm/mixed"} {
		manifests[fixture] = read(goldenBundle(t, fixture))
	}
	{
		target := cloneFixture(t, t.TempDir(), "pip-audit/threatbyte")
		out := filepath.Join(t.TempDir(), "out")
		expect(t, 0, testEnv(), "ingest", "--target", target, "--out", out, "--pip-all",
			filepath.Join(target, "audit.json"), "--tool-version", "pip-audit=2.10.1")
		manifests["pip-audit/threatbyte"] = read(out)
	}
	for _, fixture := range []string{"runtime/eol-php", "composer/vuln-symfony"} {
		fakeTools(t)
		dir := t.TempDir()
		target := cloneFixture(t, dir, fixture)
		out := filepath.Join(dir, "out")
		all, prod := composerFakePass{stdout: composerClean}, composerFakePass{stdout: composerClean}
		env := lifecycleEnv()
		if fixture == "composer/vuln-symfony" {
			all = composerFakePass{stdout: string(get(t, filepath.Join(target, "all.json"))), exit: 1}
			prod = composerFakePass{stdout: string(get(t, filepath.Join(target, "prod.json"))), exit: 1}
			env = testEnv()
		}
		installFakeComposer(t, target, "", target, all, prod)
		expect(t, 0, env, "run", "--target", target, "--out", out, "--ecosystems", "php", "--no-input")
		manifests[fixture] = read(out)
	}
	{
		services := fixtureServices(t)
		env := testEnv()
		useServices(&env, services)
		setenv(t, "NVD_API_KEY", "test-capture-key")
		fakeTools(t, "pnpm")
		dir := t.TempDir()
		target := cloneFixture(t, dir, "pnpm/vuln-nextjs")
		out := filepath.Join(dir, "out")
		expect(t, 0, env, "run", "--target", target, "--out", out)
		manifests["pnpm/vuln-nextjs enriched"] = read(out)
	}
	fakeTools(t, "npm", "pnpm")
	for _, fixture := range []string{"npm/base", "npm/fix-one", "npm/feed-drop"} {
		manifests["compare/"+fixture] = read(auditFixture(t, fixture, "npm"))
	}
	manifests["compare/composer/before"] = read(composerBundle(t, "before", 1, 1, false))
	manifests["compare/composer/after"] = read(composerBundle(t, "after", 1, 0, false))
	for _, bundle := range []string{"bundle", "legacy08", "legacy10"} {
		manifests["recommendations/"+bundle] = read(filepath.Join("..", "testdata", "recommendations", bundle))
	}
	return manifests
}

// TestComparisonContextRolesUnchanged: the comparison capture of projects with runtime
// declarations records the same inputs and roles as before lifecycle capture. The multi target
// holds a Dockerfile, a workflow and a .python-version; none adds an input or a role.
func TestComparisonContextRolesUnchanged(t *testing.T) {
	parallel(t)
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
			"pnpm-workspace.yaml=workspace_config", "services/api/requirements.txt=pins",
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
