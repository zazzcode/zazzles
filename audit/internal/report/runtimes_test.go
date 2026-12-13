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
		"abandoned-package": "Abandoned packages", "advisory": "Advisories"}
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
