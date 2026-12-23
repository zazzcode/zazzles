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
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.project.Dir, tc.project.Ecosystem = ".", "python"
			f := model.Findings{Projects: []model.Project{tc.project}, CandidateReport: tc.candidates}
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
			if tc.unknown && strings.Contains(doc, "Dependency instances (0)") {
				t.Error("a project that was not audited has a zero count")
			}
		})
	}
}
