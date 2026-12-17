package report

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A record of a route known only by its form says what the model answered. Without an
// answer it reads as before.
func TestDescribeTheOriginOfAFormRoute(t *testing.T) {
	route := &analysis.EntryPoint{Kind: "http", HTTP: &analysis.HTTPEntryMetadata{Framework: "unknown"}, Gaps: []analysis.Gap{{Kind: "framework_unknown"}}}
	closed := analysis.Assessment{Reason: analysis.NotFromOutside + ": only code of the project sets the values of this function.",
		Resolutions: []analysis.Resolution{{Question: analysis.FunctionOriginQuestion, Answer: "project_code_only"}}}
	f := analysis.Finding{Status: "not_applicable", Title: "family title"}
	describeFunctionOrigin(analysis.CandidateUse{EntryKind: "http", EntryFacts: route, Assessment: closed}, &f)
	if f.Title != analysis.NotFromOutside {
		t.Errorf("closed: %+v", f)
	}
	f = analysis.Finding{Status: "confirmed_vulnerability", Title: "family title"}
	describeFunctionOrigin(analysis.CandidateUse{EntryKind: "http", EntryFacts: route, Assessment: analysis.Assessment{Resolutions: []analysis.Resolution{{Question: analysis.FunctionOriginQuestion, Answer: "outside"}}}}, &f)
	if !strings.Contains(f.Uncertainty, "known only by the form of its registration") || strings.Contains(f.Uncertainty, "does not call this function") {
		t.Errorf("outside: %q", f.Uncertainty)
	}
	f = analysis.Finding{Status: "needs_evidence", Title: "family title"}
	if describeFunctionOrigin(analysis.CandidateUse{EntryKind: "http", EntryFacts: route}, &f); f.Uncertainty != "" || f.Title != "family title" {
		t.Errorf("without an answer: %+v", f)
	}
}
