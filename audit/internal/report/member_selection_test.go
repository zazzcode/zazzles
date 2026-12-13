package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestSelectedReportOmitsWholeProjectCandidatePlans(t *testing.T) {
	f := model.Findings{
		Scope:    "all",
		Projects: []model.Project{{Dir: ".", Ecosystem: "pnpm"}, {Dir: "other", Ecosystem: "npm"}},
		CandidateReport: &model.CandidateOverview{
			Plans: []model.CandidatePlanSummary{
				{Project: ".", Ecosystem: "pnpm", Remaining: []model.CandidateLocationSummary{{Location: "outside-plan-location"}}},
				{Project: "other", Ecosystem: "npm", Remaining: []model.CandidateLocationSummary{{Location: "other-project-location"}}},
			},
			Groups: []model.CandidateGroupSummary{
				{Project: ".", Ecosystem: "pnpm", Package: "outside-candidate-group"},
				{Project: "other", Ecosystem: "npm", Package: "other-project-group"},
			},
		},
	}
	d := &Digest{Header: digest.Header{Selection: &digest.Selection{Projects: []digest.ProjectSelection{
		{Dir: ".", Ecosystem: "pnpm", Members: []string{"apps/a"}, Closure: []string{"apps/a"}},
	}}}}
	var out bytes.Buffer
	if err := WriteHTMLEvidence(&out, f, "", d, nil); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"outside-plan-location", "outside-candidate-group"} {
		if strings.Contains(out.String(), name) {
			t.Errorf("whole-workspace detail %q leaked into selected report", name)
		}
	}
	for _, name := range []string{"other-project-location", "other-project-group"} {
		if !strings.Contains(out.String(), name) {
			t.Errorf("the unselected project lost %q", name)
		}
	}
}
