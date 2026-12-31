package report

import (
	"html"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// TestReportsSayWhatWasFound checks what report.html and summary.md say of a project without
// counted copies, of a clean one and of one that was not audited, and that the page shows no zero
// for what was not checked. The page says nothing of a plan.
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
		limits        []string
	}{
		{name: "found", project: model.Project{Status: "audited", Libraries: []model.Library{library}},
			page: found + " " + open + " Audit counted no installed copies for Python.", summary: found + " This report has no step-by-step plan for Python. " + open},
		{name: "found, with assessments", project: model.Project{Status: "audited", Libraries: []model.Library{library}},
			candidates: &model.CandidateOverview{Unresolved: []model.CandidateAssessmentSummary{{Project: ".", Ecosystem: "python", Package: "zz-a", Version: "1.0.0", Status: "unknown"}}},
			page:       found + " " + open + " Audit counted no installed copies for Python.", summary: found + " This report has no step-by-step plan for Python. " + open},
		{name: "clean", project: model.Project{Status: "audited"}, page: "No known advisories found.", summary: "No known advisories found."},
		{name: "clean, with two limits", project: model.Project{Status: "audited"},
			limits: []string{". (python): " + model.LimitUnlisted, ". (python): osv-scanner.toml beside uv.lock" + model.LimitSuppressed},
			page: "No known advisories found. Not checked: the packages that the listed ones bring in, if the requirements files do not list them. " +
				`The <a href="#limits">limits in the run conditions</a> give 1 more reason.`,
			summary: "No known advisories found. Not checked: the packages that the listed ones bring in, if the requirements files do not list them. " +
				"The limits in the run conditions give 1 more reason."},
		{name: "not audited", project: model.Project{Status: "failed", Reason: "bad line 47"},
			page: "Not audited: <code>bad line 47</code>. This is not a clean result.", summary: "Not audited: `bad line 47`. This is not a clean result.", unknown: true},
		{name: "not audited, zero copies recorded", project: model.Project{Status: "failed", Reason: "bad line 47"}, zeroCopies: true,
			page: "Not audited: <code>bad line 47</code>. This is not a clean result.", summary: "Not audited: `bad line 47`. This is not a clean result.", unknown: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.project.Dir, tc.project.Ecosystem = ".", "python"
			f := model.Findings{Projects: []model.Project{tc.project}, CandidateReport: tc.candidates, Limits: tc.limits}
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
			// The overview and the saved verdict.
			if n := strings.Count(doc, tc.page); n != 2 {
				t.Errorf("report.html says it %d times, want 2: %s", n, tc.page)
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

// TestCountsNameTheProjectsTheyLeaveOut checks that the page says for which projects the counted
// instances do not speak.
func TestCountsNameTheProjectsTheyLeaveOut(t *testing.T) {
	open := model.Library{Name: "zz-a", Version: "1.0.0", Scope: "prod", Advisories: []model.Advisory{{IDs: []string{"GHSA-zz"}, Severity: "high", Source: "test"}}}
	f := model.Findings{Projects: []model.Project{{Dir: "ml", Ecosystem: "python", Status: "audited", Libraries: []model.Library{open}}, {Dir: "web", Ecosystem: "npm", Status: "audited"}}}
	res := digest.Build(digest.Input{Findings: f})
	for i := range res.Header.Projects {
		if p := &res.Header.Projects[i]; p.Ecosystem == "npm" {
			p.State, p.CopiesComputed, p.Candidates, p.Affected = 1, true, "on", 1
		}
	}
	d := &Digest{Header: res.Header, Copies: []digest.CopyState{{Dir: "web", Ecosystem: "npm", Scope: "prod", Band: "high"}}}
	var page strings.Builder
	if err := WriteHTMLEvidence(&page, f, "", d, nil); err != nil {
		t.Fatal(err)
	}
	if want := "<p>The counts of affected instances do not include <code>ml</code> (python).</p>"; !strings.Contains(page.String(), want) {
		t.Errorf("the page lacks %q", want)
	}
}

// TestPageShowsRequestedScopes checks that the page has no zero for a scope that was not requested.
func TestPageShowsRequestedScopes(t *testing.T) {
	f := model.Findings{Scope: "prod", Projects: []model.Project{{Dir: ".", Ecosystem: "npm", Status: "audited",
		Libraries: []model.Library{{Name: "zz-a", Version: "1.0.0", Scope: "prod", Advisories: []model.Advisory{{IDs: []string{"GHSA-zz"}, Severity: "high", Source: "test"}}}}}}}
	res := digest.Build(digest.Input{Findings: f})
	copies := []digest.CopyState{{Dir: ".", Ecosystem: "npm", Scope: "prod", Band: "high"}}
	for scope, hidden := range map[string]bool{"prod": true, "all": false} {
		f.Scope = scope
		var page strings.Builder
		if err := WriteHTMLEvidence(&page, f, "", &Digest{Header: res.Header, Copies: copies}, nil); err != nil {
			t.Fatal(err)
		}
		for _, text := range []string{"<span>Development</span>", "Development-only records"} {
			if strings.Contains(page.String(), text) == hidden {
				t.Errorf("scope %s: %q shown: %v", scope, text, hidden)
			}
		}
		if !strings.Contains(page.String(), "<span>Production</span>") {
			t.Errorf("scope %s: no production row", scope)
		}
	}
}

// TestThresholdCountsWhatWasCounted checks that the threshold of summary.md has no zero for a
// scope that was not requested and names the projects without counted copies.
func TestThresholdCountsWhatWasCounted(t *testing.T) {
	f := model.Findings{Scope: "prod", FailOn: "high", Projects: []model.Project{
		{Dir: "api", Ecosystem: "python", Status: "audited", Libraries: []model.Library{{Name: "zz-a", Version: "1.0.0", Scope: "prod",
			Advisories: []model.Advisory{{IDs: []string{"GHSA-zz"}, Severity: "high", Source: "test"}}}}},
		{Dir: "web", Ecosystem: "npm", Status: "audited"}}}
	res := digest.Build(digest.Input{Findings: f})
	d := &Digest{Header: res.Header, Copies: []digest.CopyState{{Dir: "web", Ecosystem: "npm", Scope: "prod", Band: "moderate"}}}
	for scope, want := range map[string]string{"prod": "0 production", "all": "0 production, 0 development"} {
		f.Scope = scope
		var summary strings.Builder
		if err := WriteSummaryEvidence(&summary, f, d, nil); err != nil {
			t.Fatal(err)
		}
		line := "Affected copies at or above it: " + want + ", unknown band included. Copies not counted for `api` (python).\n"
		if !strings.Contains(summary.String(), line) {
			t.Errorf("scope %s: summary.md lacks %q:\n%s", scope, line, summary.String())
		}
	}

	// Computed copies of which none is affected are a count of zero; a failed project has none.
	for status, want := range map[string]string{"audited": "0 production, 0 development, unknown band included.\n", "failed": "copies not counted.\n"} {
		f := model.Findings{FailOn: "high", Projects: []model.Project{{Dir: "web", Ecosystem: "npm", Status: status}}}
		d := &Digest{Header: digest.Build(digest.Input{Findings: f}).Header}
		d.Header.Projects[0].State, d.Header.Projects[0].CopiesComputed = 1, true
		var summary strings.Builder
		if err := WriteSummaryEvidence(&summary, f, d, nil); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(summary.String(), "Affected copies at or above it: "+want) {
			t.Errorf("%s project without affected copies: want %q:\n%s", status, want, summary.String())
		}
	}
}
