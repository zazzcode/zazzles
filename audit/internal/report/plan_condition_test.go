package report

import (
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/planpage"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// The page of each saved plan has the condition of its report in the same words.
func TestConditionIsThatOfThePage(t *testing.T) {
	files, _ := filepath.Glob("../../../internal/planpage/testdata/records/*.json")
	same := 0
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		record, err := remediationplan.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		var page strings.Builder
		if err := planpage.Write(&page, record); err != nil {
			t.Fatal(err)
		}
		view := model.NewPlanPage("remediation-plan.html", record)
		if view == nil || !strings.Contains(html.UnescapeString(page.String()), "Nothing of what Audit found, ") {
			continue
		}
		same++
		for _, words := range strings.Split(view.When, ", and ") {
			if !strings.Contains(html.UnescapeString(page.String()), words) {
				t.Errorf("%s: the page does not say %q", filepath.Base(file), words)
			}
		}
	}
	if same < 2 {
		t.Errorf("%d saved plans leave nothing open", same)
	}
}
