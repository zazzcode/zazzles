package report

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestRuntimeChecksWithoutPlan(t *testing.T) {
	for status, label := range map[string]string{"ending": "Support ending", "supported": "Supported", "eol": "End of life", "unknown": "Verification required"} {
		if runtimeStatus(status) != label {
			t.Errorf("wrong label for %s", status)
		}
	}
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}}}
	if p := newResults(f, nil, nil); p.Planned || len(p.Badges)+len(p.Changes)+len(p.Decisions) != 0 {
		t.Fatal("absent evidence became a plan")
	}
	f.Runtimes = &model.Runtimes{Summary: []model.RuntimeRow{
		{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "development", Governing: "floor", Status: "ending"},
	}}
	p := newResults(f, nil, nil)
	if p.Planned || len(p.Badges) != 2 || p.Badges[1].Status != "unknown" {
		t.Fatal("a declared minimum cannot verify deployment")
	}
	f.Runtimes.Summary = append(f.Runtimes.Summary, model.RuntimeRow{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "observed:production", Status: "supported"})
	p = newResults(f, nil, nil)
	if len(p.Badges) != 2 || len(p.Guidance) != 1 || !strings.Contains(p.Guidance[0], "declared floor") {
		t.Fatal("expected only a floor review", p)
	}
	f.Runtimes.Summary[1].Status = "eol"
	p = newResults(f, nil, nil)
	if len(p.Guidance) != 2 || !strings.Contains(p.Guidance[1], "upgrade the measured runtime") {
		t.Fatal("missing independent deployment check", p)
	}
}

func TestRefactorCreditRequiresSelectedMove(t *testing.T) {
	order := 2
	d := &Digest{Records: []digest.Record{{
		ID: "group", Project: digest.ProjectRef{Dir: ".", Ecosystem: "npm"}, Order: &order,
		Action: &digest.Action{Class: digest.ClassOverride}, Clears: &digest.Cleared{Copies: 2},
	}}}
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}}, CandidateReport: &model.CandidateOverview{}}
	for _, loc := range []string{"a", "b"} {
		d.Copies = append(d.Copies, digest.CopyState{Dir: ".", Ecosystem: "npm", Name: "lib", Version: "1", ID: loc, Location: loc, Target: "2", ClearedBy: "group"})
		f.CandidateReport.Recommendations = append(f.CandidateReport.Recommendations, model.CandidateRecommendationSummary{
			Project: ".", Ecosystem: "npm", Remaining: []model.CandidateLocationSummary{{Location: loc, Package: "lib", Version: "1", RefactorTargets: []string{"3"}}},
		})
	}
	if p := newResults(f, d, nil); p.Refactors != 0 || p.Covered != 2 || len(p.Decisions) != 0 {
		t.Fatalf("unselected alternative changed projection %+v", p)
	}
	for i := range d.Copies {
		d.Copies[i].Target = "3"
	}
	p := newResults(f, d, nil)
	if len(p.Changes) != 1 || len(p.Changes[0].Flags) != 2 || p.Phases[2].Flagged != 1 || p.Refactors != 1 || p.Covered != 2 {
		t.Fatalf("two selected members must flag their group once %+v", p)
	}
	d.Mismatch = true
	if p := newResults(f, d, nil); p.Planned || p.Covered != 0 {
		t.Fatal("mismatched records became a plan")
	}
}
