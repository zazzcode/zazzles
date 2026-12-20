package report

import (
	"slices"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// StrategyFor chooses the strategy of a finding from its final status. It
// reads the kind, the saved answers of a completed assessment, the closed
// codes and whether a scanner rule, not the assessment, set a repair status;
// never source text, a path, a language, a package, a contract ID or a confidence.
func StrategyFor(u analysis.CandidateUse, status string) analysis.StrategyChoice {
	a := u.Assessment
	in := analysispacks.StrategyInput{Kind: u.Kind, Status: status, Answers: map[string]string{}, Codes: strategyCodes(u)}
	if a.Status == "completed" {
		for q, v := range a.Answers {
			in.Answers[q] = v
		}
	}
	in.PracticeRule = scanmeaning.RepairStatus(status) && !scanmeaning.StatusFromAssessment(status, a.Status, a.FindingStatus, len(a.BlockingGaps) > 0)
	return analysispacks.SelectStrategy(in)
}

// strategyCodes builds the closed codes from facts already saved on the use.
func strategyCodes(u analysis.CandidateUse) []string {
	codes := []string{}
	if hasGap(u, "query_text_interpolated") {
		codes = append(codes, analysispacks.CodeInterpolatedQueryText)
	}
	if f := u.Authorization; f != nil {
		if len(f.ResponseFields) > 0 {
			codes = append(codes, analysispacks.CodeResponseFields)
		}
		if slices.Contains(f.Facets, analysis.FacetDataExposure) {
			codes = append(codes, analysispacks.CodeDataExposure)
		}
	}
	slices.Sort(codes)
	return codes
}

// strategyTitle names a strategy for the HTML report. An ID this build does
// not know, from a report of another build, is shown as the ID.
func strategyTitle(id any) string {
	var s string
	switch v := id.(type) {
	case string:
		s = v
	case *string:
		if v != nil {
			s = *v
		}
	}
	if known, ok := analysispacks.StrategyByID(s); ok {
		return known.Title
	}
	return s
}
