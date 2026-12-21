package report

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// categoryPattern matches an element that carries a maintenance category and its text up to the
// next tag.
var categoryPattern = regexp.MustCompile(`data-category="([a-z-]+)"[^>]*>(?:<[^>]+>)*([^<]+)`)

// TestReportMaintenanceCategoriesDistinct: an end-of-life runtime, a deprecated package, an
// abandoned Composer package and an advisory each carry their own category and label.
func TestReportMaintenanceCategoriesDistinct(t *testing.T) {
	f := fixture()
	f.Projects[0].Maintenance = &model.Maintenance{AsOf: "2026-12-12", Packages: []model.PackageHealth{{
		Name: "left-pad", Version: "1.3.0", Scope: "prod", Metadata: "fetched", Deprecated: "use String.prototype.padStart",
	}}, Runtime: []model.RuntimeHealth{}}
	abandoned := model.Library{Name: "vendor/old", Version: "1.0.0", Scope: "prod", Abandoned: &model.Abandoned{Replacement: "vendor/new"}}
	f.Projects = append(f.Projects, model.Project{Dir: "api", Name: "api", Ecosystem: "php", Status: "audited",
		Tool: model.Tool{Name: "composer", Version: "2.9.0"}, Libraries: []model.Library{abandoned}})
	f.Runtimes = &model.Runtimes{Algorithm: "audit-lifecycle-1", AssessedAt: "2026-12-12T00:00:00Z",
		Schedule: model.RuntimeScheduleState{ID: "runtime-schedules", SHA256: strings.Repeat("a", 64)},
		Summary: []model.RuntimeRow{{Project: "client", Ecosystem: "npm", Runtime: "node", Environment: "project", Status: "eol",
			Governing: "floor", Lines: []model.RuntimeLine{{Line: "16", Status: "eol", End: "2023-09-11", Precision: "day"}},
			Reasons: []string{}, Listed: []model.RuntimeListed{}, Declarations: []string{}, Limits: []string{}}},
		Declarations: []model.RuntimeDeclaration{}, Limits: []string{}}
	doc := htmlOutput(t, f)
	labels := map[string]map[string]bool{}
	for _, m := range categoryPattern.FindAllStringSubmatch(doc, -1) {
		if labels[m[1]] == nil {
			labels[m[1]] = map[string]bool{}
		}
		labels[m[1]][strings.TrimSpace(m[2])] = true
	}
	want := map[string]string{"runtime-maintenance": "Runtime lifecycle", "package-deprecation": "Deprecated",
		"abandoned-package": "Abandoned packages", "advisory": "Security advisories"}
	seen := map[string]string{}
	for category, label := range want {
		if !labels[category][label] {
			t.Errorf("category %s lacks the label %q: %v", category, label, labels[category])
		}
		for other := range labels[category] {
			if owner, ok := seen[other]; ok && owner != category {
				t.Errorf("label %q names both %s and %s", other, owner, category)
			}
			seen[other] = category
		}
	}
	if len(labels) != len(want) {
		t.Errorf("categories %v, want %v", labels, want)
	}
	if strings.Contains(fmt.Sprint(labels["runtime-maintenance"]), "Deprecated") {
		t.Error("the runtime category names a package deprecation")
	}
}

// TestSummaryRuntimeAttentionRows: summary.md lists the rows needing attention below the full
// runtime block, skips supported rows, and drops the list when the block collapses to one line.
func TestSummaryRuntimeAttentionRows(t *testing.T) {
	row := func(status string, lines ...model.RuntimeLine) model.RuntimeRow {
		return model.RuntimeRow{Project: "client", Ecosystem: "npm", Runtime: "node", Environment: "ci", Context: "ci.yml#" + status,
			Status: status, Lines: lines, Reasons: []string{}, Listed: []model.RuntimeListed{}, Declarations: []string{}, Limits: []string{}}
	}
	eol := row("eol", model.RuntimeLine{Line: "16", Status: "eol", End: "2023-09-11", Precision: "day"})
	eol.Suggested, eol.SuggestedEnd = "24", "2028-04-30"
	eol.Conflict, eol.Declarations, eol.Limits = true, []string{"rd:1", "rd:2"}, []string{"deployment_unobserved"}
	unknown := row("unknown")
	unknown.Reasons = []string{"floating_alias"}
	unknown.Project = "server"
	f := fixture()
	f.Runtimes = &model.Runtimes{Algorithm: "audit-lifecycle-1", AssessedAt: "2026-12-12T00:00:00Z",
		Schedule: model.RuntimeScheduleState{ID: "runtime-schedules", SHA256: strings.Repeat("a", 64)},
		Summary: []model.RuntimeRow{eol, row("supported", model.RuntimeLine{Line: "24", Status: "supported", End: "2028-04-30", Precision: "day"}),
			unknown}, Declarations: []model.RuntimeDeclaration{
			{ID: "rd:1", Project: "client", Runtime: "node", Source: "workflow", File: "ci.yml", Line: 3, Field: "node-version", Binding: "direct", Declaration: "16"},
			{ID: "rd:2", Project: "client", Runtime: "node", Source: "workflow", File: "ci.yml", Line: 9, Field: "node-version", Binding: "direct", Declaration: "18"},
		}, Limits: []string{}}
	f.CandidateReport = &model.CandidateOverview{Runtimes: []model.CandidateRuntimeSummary{{Project: "client", Runtime: "node",
		Current: "16.20.2", CurrentBasis: "exact", Evaluated: "24.x", Blockers: []model.CandidateRuntimeImpact{
			{Package: "zz-a", Version: "1.0.0", Requires: "<20", Reason: "excludes_line"},
			{Package: "zz-b", Version: "2.0.0", Requires: ">=26", Reason: "requires_newer"}}}}}
	f.CandidateReport.Runtimes = append(f.CandidateReport.Runtimes, model.CandidateRuntimeSummary{
		Project: "scripts", Runtime: "python", Fallback: "3.12.x",
		FallbackProjection: &model.CandidateRuntimeProjection{Status: "unknown"},
	})
	full := summaryRuntime(f, false)
	want := "Rows needing attention (`eol`, `ending` or `unknown`): 2 of 3 rows.\n\n" +
		"- `client` `node` `ci` `ci.yml#eol`: `eol`, conflict; end `16: 2023-09-11`; suggested `24` until `2028-04-30`; " +
		"source `ci.yml:3 node-version (workflow, direct)` and 1 more; evaluated `node 24.x (current 16.20.2, exact)`; target none; " +
		"blockers `zz-a 1.0.0 requires <20 (excludes_line)` and 1 more; missing `deployment_unobserved`.\n" +
		"- `server` `node` `ci` `ci.yml#unknown`: `unknown` (`floating_alias`); end not listed; no suggested line; not evaluated.\n\n"
	if !strings.HasSuffix(full, want) {
		t.Errorf("full block:\n%s", full)
	}
	if !strings.Contains(full, "fallback projection uncertain") {
		t.Errorf("full block lost fallback evidence:\n%s", full)
	}
	if collapsed := summaryRuntime(f, true); strings.Contains(collapsed, "Rows needing attention") ||
		strings.Count(collapsed, "\n") != 2 || !strings.Contains(collapsed, "1 Python fallback projection warning") {
		t.Errorf("collapsed block must summarize the fallback warning on one line:\n%s", collapsed)
	}
}
