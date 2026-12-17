package report

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Only a record that the answer closed gets the title; a weakness that the answer does not
// close says why the answer did not decide it.
func TestDescribeFunctionOrigin(t *testing.T) {
	p := .9
	origin := []analysis.Resolution{{Question: analysis.FunctionOriginQuestion, Answer: "operator", Probability: &p}}
	for _, tc := range []struct {
		status, reason, title, uncertainty string
	}{
		{"not_applicable", analysis.NotFromOutside + ": only the person who builds, configures or starts the program sets the values of this function.", analysis.NotFromOutside, ""},
		{"not_applicable", "The insert has no selector.", "family title", "does not decide this result"},
		{"confirmed_vulnerability", "phpinfo() shows the configuration.", "family title", "does not decide this result"},
	} {
		u := analysis.CandidateUse{EntryKind: analysis.FunctionEntryKind, Assessment: analysis.Assessment{Reason: tc.reason, Resolutions: origin}}
		f := analysis.Finding{Status: tc.status, Title: "family title"}
		describeFunctionOrigin(u, &f)
		if f.Title != tc.title || tc.uncertainty != "" && !strings.Contains(f.Uncertainty, tc.uncertainty) || tc.uncertainty == "" && f.Uncertainty != "" {
			t.Errorf("%s %q: title %q, uncertainty %q", tc.status, tc.reason, f.Title, f.Uncertainty)
		}
	}
}
