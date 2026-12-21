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

func TestPackageReviewsAcrossProjects(t *testing.T) {
	f := model.Findings{
		Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}, {Dir: "service", Ecosystem: "python"}},
		CandidateReport: &model.CandidateOverview{Unresolved: []model.CandidateAssessmentSummary{
			{Project: "service", Ecosystem: "python", Package: "unresolved", Version: "1", Status: "unknown"},
		}},
	}
	for _, mixed := range []bool{false, true} {
		d := &Digest{}
		if mixed {
			d.Header.Projects = []digest.ProjectHeader{{Dir: ".", Ecosystem: "npm", CopiesComputed: true, Candidates: "on"}}
			f.CandidateReport.Groups = []model.CandidateGroupSummary{
				{Project: ".", Ecosystem: "npm", Package: "already-projected"},
				{Project: "service", Ecosystem: "python", Package: "proposed", Current: "1", Target: "2"},
			}
		}
		p := newResults(f, d, nil)
		if p.PackagePlan == nil || len(p.PackagePlan.Reviews) != 1 || p.PackagePlan.Reviews[0].Package != "unresolved" || p.Planned != mixed {
			t.Errorf("lost unresolved assessment, mixed=%t", mixed)
			continue
		}
		if mixed && (len(p.PackagePlan.Actions) != 1 || p.PackagePlan.Actions[0].Package != "proposed" || p.Covered != 0) {
			t.Error("package action changed installation credit")
		}
		var page strings.Builder
		if err := WriteHTMLEvidence(&page, f, "", d, nil); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{`id="changes"`, `id="decisions"`, `data-record="review"`} {
			if strings.Count(page.String(), want) != 1 {
				t.Errorf("missing or duplicate %s", want)
			}
		}
		if mixed && strings.Count(page.String(), `data-record="proposal"`) != 1 {
			t.Error("mixed plan dropped package action")
		}
	}
}

func TestInvestigationRetainsEveryRecordedReason(t *testing.T) {
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "python"}}, CandidateReport: &model.CandidateOverview{
		Unresolved: []model.CandidateAssessmentSummary{{Project: ".", Ecosystem: "python", Status: "unknown", Reason: "action_evidence_incomplete", ResultReasons: []string{"metadata_missing", "release_limit", "additional_gap"}}},
	}}
	r := newResults(f, nil, nil).PackagePlan.Reviews[0]
	for _, want := range []string{"Release metadata is missing", "release limit", "additional gap", "saved assessment"} {
		if !strings.Contains(r.Detail, want) {
			t.Errorf("omitted %q from investigation guidance %q", want, r.Detail)
		}
	}
}
