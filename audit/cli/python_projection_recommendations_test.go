package cli

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

func TestPythonProjectionRecordsNewlyReachedEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, pkg, advisory, outcome string
		transitive                   bool
		registryStatus               map[string]int
	}{
		{"same controller", "zz-web", "ZZ-2026-WEB", "conditional", true, nil},
		{"new blocker", "zz-tool", "ZZ-2026-TOOL", "blocked", false, nil},
		{"unavailable metadata", "zz-web", "ZZ-2026-WEB", "unknown", false, map[string]int{"zz-web/2.0.0": 500}},
		{"only projected judgment", "zz-web", "ZZ-2026-WEB", "conditional", false, map[string]int{"zz-easy/1.0.1": 500}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const marker = "python_full_version >= '3.10'"
			manifestDeps := []string{`"zz-easy>=1.0.0"`}
			lockDeps := []string{`{ name = "zz-easy" }`}
			lockMetadata := []string{`{ name = "zz-easy", specifier = ">=1.0.0" }`}
			var child string
			if tc.transitive {
				child = fmt.Sprintf("dependencies = [{ name = %q, specifier = \">=1.0.0\", marker = %q }]\n", tc.pkg, marker)
			} else {
				manifestDeps = append(manifestDeps, fmt.Sprintf("%q", tc.pkg+">=1.0.0; "+marker))
				lockDeps = append(lockDeps, fmt.Sprintf("{ name = %q, marker = %q }", tc.pkg, marker))
				lockMetadata = append(lockMetadata, fmt.Sprintf("{ name = %q, specifier = \">=1.0.0\", marker = %q }", tc.pkg, marker))
			}
			manifest := "[project]\nname = 'zz-app'\nversion = '0.1.0'\nrequires-python = '>=3.9'\ndependencies = [" +
				strings.Join(manifestDeps, ", ") + "]\n"
			lock := "version = 1\nrevision = 3\nrequires-python = '>=3.9'\n[[package]]\nname = 'zz-app'\n" +
				"version = '0.1.0'\nsource = { virtual = '.' }\ndependencies = [" + strings.Join(lockDeps, ", ") + "]\n" +
				"[package.metadata]\nrequires-dist = [" + strings.Join(lockMetadata, ", ") + "]\n" +
				"[[package]]\nname = 'zz-easy'\nversion = '1.0.0'\nsource = { registry = 'https://pypi.org/simple' }\n" + child +
				"[[package]]\nname = '" + tc.pkg + "'\nversion = '1.0.0'\nsource = { registry = 'https://pypi.org/simple' }\n"
			files := map[string]string{"uv.lock": lock, "pyproject.toml": manifest,
				"osv-python.json": pythonProjectionAdvisories(t, "zz-easy", tc.pkg)}
			registry := pythonFixtureRegistry(t, "python-eol-plan", tc.registryStatus)
			if tc.outcome == "blocked" {
				// No line that Audit tries is enough for the fix.
				registry = cappedPyPI(t, registry, "zz-tool", "3.0.0", ">=3.15")
			}
			out := pythonFixtureRun(t, "python-eol-plan", registry, withPythonFiles(t, files))
			entry, p := projectionOf(t, out)
			var matching []facts.ProjectionChange
			for _, change := range p.Changes {
				if change.Current.Status == "absent" && slices.Contains(change.AdvisoryIDs, tc.advisory) {
					matching = append(matching, change)
				}
			}
			if len(matching) != 1 || matching[0].Projected.Status != tc.outcome || !slices.Equal(matching[0].AdvisoryIDs, []string{tc.advisory}) {
				t.Fatalf("new copy outcomes: %+v; all changes: %+v", matching, p.Changes)
			}
			if tc.transitive {
				change := matching[0]
				if slices.ContainsFunc(*entry.Recommendations, func(r facts.Recommendation) bool { return r.ID == change.Recommendation }) {
					t.Error("new evidence reused an existing recommendation ID")
				}
				if !slices.ContainsFunc(entry.Plan.Actions, func(a facts.PlanAction) bool {
					return a.Basis == "projected" && a.Package == tc.pkg && slices.Contains(a.Recommendations, change.Recommendation)
				}) {
					t.Errorf("no projected action links the newly reached copy: %+v", entry.Plan.Actions)
				}
			}
			if tc.outcome == "blocked" && !slices.ContainsFunc(p.Blockers, func(b facts.ProjectionBlocker) bool { return b.Package == tc.pkg }) {
				t.Errorf("projected blockers: %+v", p.Blockers)
			}
			if tc.outcome == "unknown" && !slices.Contains(p.Limits, "metadata_unavailable:"+tc.pkg) {
				t.Errorf("projected limits: %v", p.Limits)
			}
			if tc.name == "only projected judgment" && p.Status != "conditional" {
				t.Errorf("projection status = %s", p.Status)
			}
		})
	}
}
