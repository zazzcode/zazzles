package report

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// planOf has the words of the plan that the report made itself. None may stand in a report whose projects
// all have their steps on the plan page.
var planOf = []string{"Proposed remediation plan", "Proposed changes", "Suggested remediation sequence", "Covered by proposed plan",
	"Remaining after proposed changes", "Refactor likely", "Phase <b>0</b>", "Upgrade an unsupported runtime first", "Consolidated plan",
	`id="actions"`, `id="changes"`, `id="saved-actions"`, `id="dependency-detail"`, `data-record="change"`, `data-record="proposal"`,
	"Plan coverage", "projected clear", "Planned: ", "Decision set: "}

// twoProjects have one kind of saved assessment each, and a runtime that is at its end. The names mean
// nothing: only the page says which of them has steps.
func twoProjects() (model.Findings, *Digest) {
	f := model.Findings{CandidateReport: &model.CandidateOverview{}, Runtimes: &model.Runtimes{}}
	d := &Digest{}
	for _, dir := range []string{"one", "two"} {
		name := "lib-" + dir
		f.Projects = append(f.Projects, model.Project{Dir: dir, Ecosystem: "python", Status: "audited",
			Libraries: []model.Library{{Name: name, Version: "1.0.0", Scope: "prod", PlanTarget: "1.9.0", Fix: model.Fix{Available: true, Target: "1.5.0"},
				Advisories: []model.Advisory{{IDs: []string{"GHSA-2222-3333-4444"}, Severity: "high"}}}},
			RequiresMoves: []model.TargetNeeds{{Package: name, Version: "1.0.0", Target: "1.5.0", Status: "known", Moves: []model.NeedsMove{{Package: "other-" + dir, Pinned: "2.0", Range: ">=3"}}}}})
		c := f.CandidateReport
		c.Groups = append(c.Groups, model.CandidateGroupSummary{Project: dir, Ecosystem: "python", Package: name, Current: "1.0.0", Target: "1.9.0", Action: "published-fix"})
		c.Unresolved = append(c.Unresolved, model.CandidateAssessmentSummary{Project: dir, Ecosystem: "python", Package: "open-" + dir, Version: "1", Status: "unknown"})
		c.Runtimes = append(c.Runtimes, model.CandidateRuntimeSummary{Project: dir, Ecosystem: "python", Runtime: "python", Current: "3.8", CurrentStatus: "eol", Recommended: "3.14"})
		f.Runtimes.Summary = append(f.Runtimes.Summary, model.RuntimeRow{Project: dir, Ecosystem: "python", Runtime: "python", Environment: "observed:production", Status: "eol"})
		d.Header.Projects = append(d.Header.Projects, digest.ProjectHeader{Dir: dir, Ecosystem: "python"})
	}
	return f, d
}

func pageWith(steps ...model.PlanPageProject) *model.PlanPageView {
	return &model.PlanPageView{File: "remediation-plan.html", Steps: steps, When: remediationplan.WhenMerged(true, false)}
}

func rendered(t *testing.T, f model.Findings, d *Digest) string {
	t.Helper()
	var page strings.Builder
	if err := WriteHTMLEvidence(&page, f, "", d, nil); err != nil {
		t.Fatal(err)
	}
	doc, _, _ := strings.Cut(page.String(), "<script>")
	ids := map[string]bool{}
	for _, m := range regexp.MustCompile(` id="([^"]+)"`).FindAllStringSubmatch(doc, -1) {
		ids[m[1]] = true
	}
	for _, m := range regexp.MustCompile(`href="#([^"]+)"`).FindAllStringSubmatch(doc, -1) {
		if !ids[m[1]] {
			t.Errorf("a link points to #%s, which the page does not have", m[1])
		}
	}
	return doc
}

// A project keeps its recommendations in the report exactly when the plan page has no steps for it. What is
// wrong stays for both, and there is one link for the whole report.
func TestReportLeavesTheStepsToThePlanPage(t *testing.T) {
	one, two := model.PlanPageProject{Dir: "one", Ecosystem: "python"}, model.PlanPageProject{Dir: "two", Ecosystem: "python"}
	for _, tc := range []struct {
		name  string
		page  *model.PlanPageView
		keeps []string
		says  string
	}{
		{"no page", nil, []string{"one", "two"}, ""},
		{"a page without steps", pageWith(), []string{"one", "two"},
			`The <a href="remediation-plan.html">remediation plan</a> has no steps, and says why.`},
		{"steps for one project", pageWith(one), []string{"two"},
			`What to do, and in which order, for <code>one</code> (python): <a href="remediation-plan.html">remediation plan</a>. It also says why there are no steps for the rest.`},
		{"steps for all", pageWith(one, two), nil, `What to do, and in which order: <a href="remediation-plan.html">remediation plan</a>.`},
		{"steps for a project of another name", pageWith(model.PlanPageProject{Dir: "one", Ecosystem: "npm"}), []string{"one", "two"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, d := twoProjects()
			f.PlanPage = tc.page
			doc := rendered(t, f, d)
			if !strings.Contains(doc, tc.says) {
				t.Errorf("the report does not say %q", tc.says)
			}
			if links := strings.Count(doc, `href="remediation-plan.html"`); links > 1 || (links == 1) != (tc.page != nil) {
				t.Errorf("%d links to the plan page", links)
			}
			for _, dir := range []string{"one", "two"} {
				keeps := slices.Contains(tc.keeps, dir)
				_, changes, _ := strings.Cut(doc, `id="changes"`)
				if got := strings.Contains(changes, "<strong>lib-"+dir+" 1.0.0 → 1.9.0</strong>"); got != keeps {
					t.Errorf("project %s has a recommendation: %t, want %t", dir, got, keeps)
				}
				if got := strings.Contains(doc, "open-"+dir); got != keeps {
					t.Errorf("project %s has its package without a release: %t, want %t", dir, got, keeps)
				}
				// The lowest fix, the moves of pins and the state of the runtime are no steps.
				for _, want := range []string{"lib-" + dir, "other-" + dir} {
					if !strings.Contains(doc, want) {
						t.Errorf("project %s lost %s", dir, want)
					}
				}
			}
			if got := strings.Count(doc, "Plan: <code>1.9.0"); got != len(tc.keeps) {
				t.Errorf("%d targets of a plan in the table of packages, want %d", got, len(tc.keeps))
			}
			if strings.Count(doc, "GHSA-2222-3333-4444") == 0 || !strings.Contains(doc, "1.5.0") || !strings.Contains(doc, "End of life") {
				t.Error("a finding, its fixed release or the state of the runtime is missing")
			}
			if len(tc.keeps) == 0 {
				for _, old := range planOf {
					if strings.Contains(doc, old) {
						t.Errorf("the report still has %q", old)
					}
				}
			}
		})
	}
}

// The pins that have to move leave the report only when the steps on the page move them.
func TestPinsLeaveOnlyWithTheirSteps(t *testing.T) {
	for _, pins := range []bool{false, true} {
		f, d := twoProjects()
		f.PlanPage = pageWith(model.PlanPageProject{Dir: "one", Ecosystem: "python", Pins: pins})
		doc := rendered(t, f, d)
		if strings.Contains(doc, "other-one") == pins || !strings.Contains(doc, "other-two") {
			t.Errorf("steps move the pins: %t, and the report has them: %t", pins, strings.Contains(doc, "other-one"))
		}
	}
}
