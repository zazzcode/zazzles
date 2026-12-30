package cli

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

func TestPythonLockSpecifierBindsRelease(t *testing.T) {
	parallel(t)
	for _, tc := range []struct{ spec, version, basis string }{
		{"==3.9.18", "3.9.18", "exact"},
		{"==3.9.*", "3.9", "line"},
		{"==3.9", "3.9", "exact"},
	} {
		t.Run(tc.spec, func(t *testing.T) {
			target := cloneFixture(t, t.TempDir(), "runtime/python-unbound")
			file := filepath.Join(target, "uv.lock")
			put(t, file, append([]byte("requires-python = '"+tc.spec+"'\n"), get(t, file)...))
			out := filepath.Join(t.TempDir(), "out")
			env := lifecycleEnv()
			env.advisoryTransport = adviceTransport(noAdvisoryLookup)
			env.publicPyPIDefaults = func(string) bool { return true }
			env.packageTransport = unboundPyPI(t)
			expect(t, 0, env, "ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts",
				"--osv-python", ".::uv.lock="+filepath.Join(target, "osv-python.json"))
			base := baselineOf(t, out)
			if base.Current != tc.version || base.CurrentBasis != tc.basis || base.CurrentStatus != "eol" || len(base.Projections) != 1 {
				t.Errorf("baseline for %s: %+v", tc.spec, base)
			}
			row := runtimeRow(t, findings(t, out), ".", "lock", "")
			if d := rowDeclarations(findings(t, out), row); len(d) != 1 || d[0].Declaration != tc.spec || row.Status != "eol" {
				t.Errorf("lost original lock declaration: %+v", d)
			}
		})
	}
}

func TestPythonProjectionConstraintEvidence(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, project, poetry, lock, release string
		status, admitted, limit, blocker     string
	}{
		{name: "control", status: "compatible", admitted: ">=3.12,<3.13"},
		{name: "partial lock", lock: ">=3.9,!=3.12.1", status: "conditional", admitted: ">=3.12,<3.13", limit: "patch_dependent"},
		{name: "partial locked release", release: ">=3.9,!=3.12.1", status: "conditional", admitted: ">=3.12,<3.13", limit: "patch_dependent"},
		{name: "missing artifact", release: "no artifact", status: "conditional", admitted: ">=3.12,<3.13", limit: "artifact_unavailable:zz-easy"},
		{name: "unknown locked selector", release: ">=banana", status: "conditional", admitted: ">=3.12,<3.13", limit: "locked_release_requires_python_unknown:zz-easy"},
		{name: "oversized project", project: ">=3.9" + strings.Repeat(" ", 251) + ",<3.12", status: "conditional", limit: "project_requires_python_unknown"},
		{name: "oversized lock", lock: ">=3.9" + strings.Repeat(" ", 251) + ",<3.12", status: "conditional", admitted: ">=3.12,<3.13", limit: "lock_requires_python_unknown:uv.lock"},
		{name: "intersect project union", poetry: ">=3.9,<3.12 || >=3.12.5", status: "conditional", admitted: ">=3.12.5,<3.13", limit: "patch_dependent"},
		{name: "empty intersection", project: ">=3.9,!=3.12.0,!=3.12.1", poetry: ">=3.9,<3.12.2", status: "blocked", blocker: "project_requires_python"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.project == "" {
				tc.project = ">=3.9"
			}
			if tc.lock == "" {
				tc.lock = ">=3.9"
			}
			manifest := "[project]\nname = 'zz-app'\nversion = '0.1.0'\nrequires-python = '" + tc.project + "'\ndependencies = ['zz-easy>=1.0.0']\n"
			if tc.poetry != "" {
				manifest += "[tool.poetry.dependencies]\npython = '" + tc.poetry + "'\n"
			}
			lock := "version = 1\nrevision = 3\nrequires-python = '" + tc.lock + "'\n" +
				"[[package]]\nname = 'zz-app'\nversion = '0.1.0'\nsource = { virtual = '.' }\n" +
				"dependencies = [{ name = 'zz-easy' }]\n[package.metadata]\nrequires-dist = [{ name = 'zz-easy', specifier = '>=1.0.0' }]\n" +
				"[[package]]\nname = 'zz-easy'\nversion = '1.0.0'\nsource = { registry = 'https://pypi.org/simple' }\n"
			files := map[string]string{"uv.lock": lock, "pyproject.toml": manifest,
				"osv-python.json": pythonProjectionAdvisories(t, "zz-easy"), ".zazzles/settings.yaml": twelveMonths}
			out := pythonFixtureRun(t, "python-eol-plan", pythonLockedReleaseFixture(t, tc.release), withPythonFiles(t, files))
			entry, _ := projectionOf(t, out)
			p := projectionOn312(t, entry)
			if p.Status != tc.status || p.Tested.Admitted != tc.admitted || tc.limit != "" && !slices.Contains(p.Limits, tc.limit) ||
				tc.blocker != "" && !slices.ContainsFunc(p.Blockers, func(b facts.ProjectionBlocker) bool { return b.Kind == tc.blocker }) {
				t.Errorf("projection status=%s admitted=%q limits=%v blockers=%+v", p.Status, p.Tested.Admitted, p.Limits, p.Blockers)
			}
		})
	}
}

func pythonProjectionAdvisories(t *testing.T, packages ...string) string {
	t.Helper()
	raw := get(t, filepath.Join("..", "testdata", "runtime", "python-eol-plan", "osv-python.json"))
	// Keep the detector's source fields and only filter the selected synthetic library rows.
	var wire map[string]any
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	result := wire["results"].([]any)[0].(map[string]any)
	result["packages"] = slices.DeleteFunc(result["packages"].([]any), func(row any) bool {
		name := row.(map[string]any)["package"].(map[string]any)["name"].(string)
		return !slices.Contains(packages, name)
	})
	data, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func pythonLockedReleaseFixture(t *testing.T, requirement string) adviceTransport {
	t.Helper()
	registry := pythonFixtureRegistry(t, "python-eol-plan", nil)
	return func(req *http.Request) (*http.Response, error) {
		if requirement == "" || req.URL.Path != "/pypi/zz-easy/json" {
			return registry(req)
		}
		var wire map[string]any
		path := filepath.Join("..", "testdata", "runtime", "python-eol-plan", "registry", "pypi", "zz-easy.json")
		if err := json.Unmarshal(get(t, path), &wire); err != nil {
			t.Fatal(err)
		}
		releases := wire["releases"].(map[string]any)
		if requirement == "no artifact" {
			releases["1.0.0"] = []any{}
		} else {
			releases["1.0.0"].([]any)[0].(map[string]any)["requires_python"] = requirement
		}
		data, err := json.Marshal(wire)
		if err != nil {
			t.Fatal(err)
		}
		return releaseReply(data)
	}
}
