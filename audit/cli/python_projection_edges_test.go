package cli

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

func TestPythonProjectionEffectiveMarkerEdges(t *testing.T) {
	for _, tc := range []struct {
		name, rootMarker, childMarker, variant, spec, extra, flat string
		duplicateWithoutExtras                                    bool
		check                                                     func(*testing.T, facts.RuntimeProjection)
	}{
		{name: "variant activation", variant: "python_full_version >= '3.12'", check: func(t *testing.T, p facts.RuntimeProjection) {
			edge := projectedEdge(t, p, "pyproject.toml", "activated")
			if !edge.Locked || !edge.Affected || !strings.Contains(edge.Marker, "python_full_version") ||
				!slices.Contains(p.Regeneration, facts.ProjectionRegeneration{File: "uv.lock", Reason: "marker_edges_changed"}) {
				t.Errorf("variant activation: %+v, regeneration %v", edge, p.Regeneration)
			}
		}},
		{name: "variant unresolved", variant: "python_full_version >= '3.12.4'", check: func(t *testing.T, p facts.RuntimeProjection) {
			edge := projectedEdge(t, p, "pyproject.toml", "unknown")
			if !edge.Locked || !slices.Contains(p.Limits, "patch_dependent") || p.Status == "compatible" {
				t.Errorf("variant uncertainty: %+v, limits %v, status %s", edge, p.Limits, p.Status)
			}
		}},
		{name: "extra and unresolved variant", extra: "foo", variant: "python_full_version >= '3.12.4'", check: assertProjectedExtra},
		{name: "extra with excluding marker", extra: "foo", rootMarker: "python_version < '3.11'", check: assertProjectedExtra},
		{name: "plain declaration beside extra", extra: "foo", rootMarker: "python_version >= '3.10'",
			duplicateWithoutExtras: true, check: assertProjectedExtra},
		{name: "affected marker remains unknown", rootMarker: "sys_platform == 'linux'", check: func(t *testing.T, p facts.RuntimeProjection) {
			edge := projectedEdge(t, p, "pyproject.toml", "unknown")
			if !edge.Affected || !slices.Contains(p.Limits, "marker_unbound:sys_platform") {
				t.Errorf("unknown affected edge %+v, limits %v", edge, p.Limits)
			}
		}},
		{name: "separate removals", rootMarker: "python_version < '3.10'", childMarker: "python_version < '3.11'", check: assertTwoProjectedEdges("removed")},
		{name: "separate activations", rootMarker: "python_version >= '3.10'", childMarker: "python_version >= '3.11'", check: assertTwoProjectedEdges("activated")},
		{name: "selector rejects pin", rootMarker: "python_full_version >= '3.10'", spec: ">=2.0.0", check: func(t *testing.T, p facts.RuntimeProjection) {
			edge := projectedEdge(t, p, "pyproject.toml", "activated")
			if edge.Locked || edge.Affected || edge.To != "zz-web" ||
				!slices.Contains(p.Regeneration, facts.ProjectionRegeneration{File: "uv.lock", Reason: "new_dependency_unlocked"}) {
				t.Errorf("unlocked activation: %+v, regeneration %v", edge, p.Regeneration)
			}
		}},
		{name: "empty bound flat graph", flat: "python_version < '3.8'", check: func(t *testing.T, p facts.RuntimeProjection) {
			if slices.ContainsFunc(p.Edges, func(e facts.ProjectionEdge) bool { return e.From == "Pipfile.lock" }) ||
				!slices.ContainsFunc(p.Blockers, func(b facts.ProjectionBlocker) bool { return b.File == "Pipfile.lock" }) {
				t.Errorf("flat input edges %+v, blockers %+v", p.Edges, p.Blockers)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := tc.spec
			if spec == "" {
				spec = ">=1.0.0"
			}
			root := "zz-web" + spec
			lockFields := fmt.Sprintf("name = 'zz-web', specifier = %q", spec)
			if tc.extra != "" {
				root = "zz-web[" + tc.extra + "]" + spec
				lockFields += fmt.Sprintf(", extra = [%q]", tc.extra)
			}
			if tc.rootMarker != "" {
				root += "; " + tc.rootMarker
				lockFields += fmt.Sprintf(", marker = %q", tc.rootMarker)
			}
			requirements := []string{fmt.Sprintf("%q", root)}
			dependencies := []string{"{ " + lockFields + " }"}
			if tc.duplicateWithoutExtras {
				requirements = append(requirements, fmt.Sprintf("%q", "zz-web"+spec+"; "+tc.rootMarker))
				dependencies = append(dependencies,
					fmt.Sprintf("{ name = 'zz-web', specifier = %q, marker = %q }", spec, tc.rootMarker))
			}
			manifest := "[project]\nname = 'zz-app'\nversion = '0.1.0'\nrequires-python = '>=3.9'\ndependencies = ['zz-easy>=1.0.0', " +
				strings.Join(requirements, ", ") + "]\n"
			edgeLists := strings.Join(dependencies, ", ")
			lock := "version = 1\nrevision = 3\nrequires-python = '>=3.9'\n[[package]]\nname = 'zz-app'\n" +
				"version = '0.1.0'\nsource = { virtual = '.' }\ndependencies = [{ name = 'zz-easy' }, " + edgeLists + "]\n" +
				"[package.metadata]\nrequires-dist = [{ name = 'zz-easy', specifier = '>=1.0.0' }, " + edgeLists + "]\n" +
				"[[package]]\nname = 'zz-easy'\nversion = '1.0.0'\nsource = { registry = 'https://pypi.org/simple' }\n"
			if tc.childMarker != "" {
				lock += fmt.Sprintf("dependencies = [{ name = 'zz-web', specifier = '>=1.0.0', marker = %q }]\n", tc.childMarker)
			}
			lock += "[[package]]\nname = 'zz-web'\nversion = '1.0.0'\nsource = { registry = 'https://pypi.org/simple' }\n"
			if tc.variant != "" {
				lock += fmt.Sprintf("resolution-markers = [%q]\n", tc.variant)
			}
			files := map[string]string{"uv.lock": lock, "pyproject.toml": manifest, "osv-python.json": pythonProjectionAdvisories(t, "zz-easy", "zz-web"),
				".zazzles/settings.yaml": twelveMonths}
			if tc.flat != "" {
				files["Pipfile.lock"] = strings.Replace(pipfileLockOn("3.9.18"), `"default":{}`,
					fmt.Sprintf(`"default":{"zz-web":{"version":"==1.0.0","markers":%q}}`, tc.flat), 1)
			}
			out := pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), withPythonFiles(t, files))
			entry, _ := projectionOf(t, out)
			tc.check(t, projectionOn312(t, entry))
		})
	}
}

func projectedEdge(t *testing.T, p facts.RuntimeProjection, from, change string) facts.ProjectionEdge {
	t.Helper()
	for _, e := range p.Edges {
		if strings.HasPrefix(e.From, from) && e.Change == change && strings.Contains(e.To, "zz-web") {
			return e
		}
	}
	t.Fatalf("no %s edge from %s in %+v", change, from, p.Edges)
	return facts.ProjectionEdge{}
}

func assertProjectedExtra(t *testing.T, p facts.RuntimeProjection) {
	t.Helper()
	projectedEdge(t, p, "pyproject.toml", "unknown")
	if !slices.Contains(p.Limits, "extras_unbound:zz-web") || p.Status == "compatible" {
		t.Errorf("extras limits %v, status %s", p.Limits, p.Status)
	}
}

func assertTwoProjectedEdges(change string) func(*testing.T, facts.RuntimeProjection) {
	return func(t *testing.T, p facts.RuntimeProjection) {
		t.Helper()
		root := projectedEdge(t, p, "pyproject.toml", change)
		child := projectedEdge(t, p, "uv.lock#zz-easy", change)
		count := 0
		for _, e := range p.Edges {
			if e.To == root.To && e.Change == change {
				count++
			}
		}
		if root.Marker == child.Marker || root.To != child.To || !root.Affected || !child.Affected || count != 2 {
			t.Errorf("root and independent transitive edge should each occur once: %+v", p.Edges)
		}
	}
}
