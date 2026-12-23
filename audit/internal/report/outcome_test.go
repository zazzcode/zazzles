package report

import (
	"html"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// TestReportsSayWhatWasFound checks that report.html and summary.md say the same of a project
// without counted copies, of a clean one and of one that was not audited, and that the page
// shows no zero for what was not checked.
func TestReportsSayWhatWasFound(t *testing.T) {
	library := model.Library{Name: "zz-a", Version: "1.0.0", Scope: "prod", Advisories: []model.Advisory{{IDs: []string{"GHSA-zz"}, Severity: "high", Source: "test"}}}
	const found, open = "1 advisory found in 1 package version: 1 high.", "It is still open."
	for _, tc := range []struct {
		name          string
		project       model.Project
		candidates    *model.CandidateOverview
		page, summary string
		unknown       bool
		zeroCopies    bool
	}{
		{name: "found", project: model.Project{Status: "audited", Libraries: []model.Library{library}},
			page: found + " This report has no step-by-step plan for Python. " + open, summary: found + " This report has no step-by-step plan for Python. " + open},
		{name: "found, with recommendations on the page", project: model.Project{Status: "audited", Libraries: []model.Library{library}},
			candidates: &model.CandidateOverview{Unresolved: []model.CandidateAssessmentSummary{{Project: ".", Ecosystem: "python", Package: "zz-a", Version: "1.0.0", Status: "unknown"}}},
			page:       found + " This page lists Audit's assessment of each package, without a count of installed copies. " + open,
			summary:    found + " This report has no step-by-step plan for Python. " + open},
		{name: "clean", project: model.Project{Status: "audited"}, page: "No known advisories found.", summary: "No known advisories found."},
		{name: "not audited", project: model.Project{Status: "failed", Reason: "bad line 47"},
			page: "Not audited: <code>bad line 47</code>. This is not a clean result.", summary: "Not audited: `bad line 47`. This is not a clean result.", unknown: true},
		{name: "not audited, zero copies recorded", project: model.Project{Status: "failed", Reason: "bad line 47"}, zeroCopies: true,
			page: "Not audited: <code>bad line 47</code>. This is not a clean result.", summary: "Not audited: `bad line 47`. This is not a clean result.", unknown: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.project.Dir, tc.project.Ecosystem = ".", "python"
			f := model.Findings{Projects: []model.Project{tc.project}, CandidateReport: tc.candidates}
			if tc.zeroCopies {
				f.Totals = &model.Totals{Copies: new(int)}
			}
			res := digest.Build(digest.Input{Findings: f})
			d := &Digest{Header: res.Header, Records: res.Records, Copies: res.Copies}
			var page, summary strings.Builder
			if err := WriteHTMLEvidence(&page, f, "", d, nil); err != nil {
				t.Fatal(err)
			}
			if err := WriteSummaryEvidence(&summary, f, d, nil); err != nil {
				t.Fatal(err)
			}
			doc := html.UnescapeString(page.String())
			// The overview, the saved verdict and Left open.
			if n := strings.Count(doc, tc.page); n != 3 {
				t.Errorf("report.html says it %d times, want 3: %s", n, tc.page)
			}
			if n := strings.Count(summary.String(), tc.summary); n != 2 {
				t.Errorf("summary.md says it %d times, want 2:\n%s", n, summary.String())
			}
			for _, text := range []string{"Nothing is left open", "0 affected copies", "<th>Scope</th><th>Critical</th>", "| Scope |"} {
				if strings.Contains(doc+summary.String(), text) {
					t.Errorf("a report holds %q", text)
				}
			}
			for _, metric := range []string{"Affected dependency instances<b>", "Security advisories<b>"} {
				if got := strings.Contains(doc, metric+"Unknown"); got != tc.unknown && (tc.unknown || strings.HasPrefix(metric, "Security")) {
					t.Errorf("%sUnknown shown: %v", metric, got)
				}
			}
			for _, zero := range []string{"<b>0</b>", "Dependency instances (0)", "Affected packages (0)", "Security advisories (0)", "0 distinct advisory", "0 advisories"} {
				if tc.unknown && strings.Contains(doc+summary.String(), zero) {
					t.Errorf("a project that was not audited has the count %q", zero)
				}
			}
		})
	}
}

// TestPageNamesProjectsWithAssessments checks that the page claims package assessments only for
// the projects it lists them for.
func TestPageNamesProjectsWithAssessments(t *testing.T) {
	library := func(name string) model.Library {
		return model.Library{Name: name, Version: "1.0.0", Scope: "prod", Advisories: []model.Advisory{{IDs: []string{"GHSA-" + name}, Severity: "high", Source: "test"}}}
	}
	f := model.Findings{Projects: []model.Project{
		{Dir: "api", Ecosystem: "python", Status: "audited", Libraries: []model.Library{library("zz-a")}},
		{Dir: "web", Ecosystem: "php", Status: "audited", Libraries: []model.Library{library("zz-b")}}},
		CandidateReport: &model.CandidateOverview{Unresolved: []model.CandidateAssessmentSummary{{Project: "api", Ecosystem: "python", Package: "zz-a", Version: "1.0.0", Status: "unknown"}}}}
	res := digest.Build(digest.Input{Findings: f})
	var page strings.Builder
	if err := WriteHTMLEvidence(&page, f, "", &Digest{Header: res.Header, Records: res.Records, Copies: res.Copies}, nil); err != nil {
		t.Fatal(err)
	}
	const want = "This page lists Audit's assessment of each package of <code>api</code> (python), without a count of installed copies. It has no plan for <code>web</code> (php)."
	if n := strings.Count(html.UnescapeString(page.String()), want); n != 3 {
		t.Errorf("the page says it %d times, want 3", n)
	}
}
