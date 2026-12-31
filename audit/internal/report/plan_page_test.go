package report

import (
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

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

// The one sentence at the top leads to the plan page, or says why there is none.
func TestSentenceAboutThePlan(t *testing.T) {
	one, two := model.PlanPageProject{Dir: "one", Ecosystem: "python"}, model.PlanPageProject{Dir: "two", Ecosystem: "python"}
	const link = `<a href="remediation-plan.html">remediation plan</a>`
	options := func(on bool) *model.RunRecord {
		return &model.RunRecord{Options: &model.RunOptions{AdvisoryOptions: model.AdvisoryOptions{RemediationFacts: &on}}}
	}
	enriched := func(on bool) *model.RunRecord { // A later step without the evaluation.
		r := options(on)
		r.Steps = []model.EnrichStep{{Options: options(false).Options.AdvisoryOptions}}
		return r
	}
	inventory := func(f *model.Findings) {
		for i := range f.Projects {
			f.Projects[i].Ecosystem = "maven"
		}
	}
	selected := &digest.Selection{Projects: []digest.ProjectSelection{{Dir: "one", Ecosystem: "python", Members: []string{"."}}}}
	for _, tc := range []struct {
		name      string
		page      *model.PlanPageView
		run       *model.RunRecord
		change    func(*model.Findings)
		selection *digest.Selection
		says      string
	}{
		{name: "steps for all", page: pageWith(one, two), says: "What to do, and in which order: " + link + "."},
		{name: "steps for some", page: pageWith(one), says: "What to do for <code>one</code> (python), and why there are no steps for the rest: " + link + "."},
		{name: "steps for a project of another ecosystem", page: pageWith(model.PlanPageProject{Dir: "one", Ecosystem: "npm"}), says: "Why there are no steps: " + link + "."},
		{name: "no steps", page: pageWith(), says: "Why there are no steps: " + link + "."},
		{name: "no project", page: pageWith(), change: func(f *model.Findings) { f.Projects = nil },
			says: "There are no steps, because this audit has no project: " + link + "."},
		{name: "selected members", page: pageWith(one, two), selection: selected,
			says: "What to do, and in which order: " + link + ", for the whole project and not only for the selected copies."},
		{name: "selected members, no steps", page: pageWith(), selection: selected,
			says: "Why there are no steps: " + link + ", for the whole project and not only for the selected copies."},
		{name: "only an inventory", run: options(true), change: inventory, says: "There is no remediation plan: Audit does not build one for Maven yet."},
		{name: "an inventory beside another project", run: options(true), change: func(f *model.Findings) { f.Projects[0].Ecosystem = "maven" },
			says: "There is no link to a remediation plan: Audit found no plan page of this audit in the folder of this report."},
		{name: "the evaluation was off", run: options(false), says: "There is no remediation plan: this audit ran without <code>--remediation-facts</code>."},
		{name: "the evaluation was off in every step", run: enriched(false), says: "There is no remediation plan: this audit ran without <code>--remediation-facts</code>."},
		{name: "only a later step was without the evaluation", run: enriched(true),
			says: "There is no link to a remediation plan: Audit found no plan page of this audit in the folder of this report."},
		{name: "the evaluation was on", run: options(true),
			says: "There is no link to a remediation plan: Audit found no plan page of this audit in the folder of this report."},
		{name: "no saved options",
			says: "There is no link to a remediation plan: Audit found no plan page of this audit in the folder of this report."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, d := twoProjects()
			f.PlanPage, f.Run, d.Header.Selection = tc.page, tc.run, tc.selection
			if tc.change != nil {
				tc.change(&f)
			}
			doc := rendered(t, f, d)
			if n := strings.Count(doc, "<p>"+tc.says+"</p>"); n != 1 {
				t.Errorf("the report says it %d times: %q", n, tc.says)
			}
			if n := strings.Count(strings.ToLower(doc), "remediation plan"); n != 1 {
				t.Errorf("%d sentences about a plan", n)
			}
		})
	}
}
