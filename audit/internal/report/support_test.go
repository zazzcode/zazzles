package report

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestSummarySupport(t *testing.T) {
	list := model.ProjectSupport{AsOf: "2026-12-23", Retrieved: "2026-11-29"}
	for i := range 25 {
		list.Packages = append(list.Packages, model.PackageSupport{Name: fmt.Sprintf("p%d|<b>", i), Version: "1.0.0",
			Support: model.Support{Status: model.SupportEnded, Until: "2024-12-21"}})
	}
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm", Support: &list}}}
	text := summarySupport(f, false)
	if strings.Count(text, "security fixes ended on 2024-12-21") != 20 || !strings.Contains(text, "  - 5 more packages in `report.html`.\n") {
		t.Errorf("summary:\n%s", text)
	}
	if text = summarySupport(f, true); strings.Count(text, "\n") != 2 || !strings.Contains(text, "25 packages with an end within twelve months or in the past. 0 packages with an unknown end") ||
		!strings.Contains(text, "Status on 2026-12-23, from dates read on or after 2026-11-29.") {
		t.Errorf("collapsed: %q", text)
	}
	if html := supportProjects(f.Projects)[0].Lines[0]; !strings.Contains(string(html), "<code>p0|&lt;b&gt;</code>") {
		t.Errorf("a name is not escaped: %s", html)
	}
	for i := range 7 {
		list.Packages = append(list.Packages, model.PackageSupport{Name: fmt.Sprintf("q%d", i), Version: "1.0.0",
			Support: model.Support{Status: model.SupportEnded, Until: "2024-12-21"}})
	}
	var page strings.Builder
	if err := WriteHTML(&page, f); err != nil || !strings.Contains(page.String(), "<summary>2 more packages</summary>") {
		t.Errorf("the page does not count the folded packages: %v", err)
	}
}
