package report

import (
	"fmt"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// describeFunctionOrigin says who can set the values of a function that the project does
// not call. A practice that the scanner itself established stays, whoever calls it.
func describeFunctionOrigin(u analysis.CandidateUse, f *analysis.Finding) {
	if u.EntryKind != analysis.FunctionEntryKind {
		return
	}
	switch analysis.FunctionOriginAnswer(u.Assessment) {
	case "outside":
		f.Uncertainty += " The project does not call this function itself. From the source, the model judged that someone outside can set its values." + originProbability(u.Assessment)
	case "operator", "project_code_only":
		if f.Status == "not_applicable" && strings.HasPrefix(u.Assessment.Reason, analysis.NotFromOutside) {
			f.Title, f.Summary = analysis.NotFromOutside, u.Assessment.Reason+originProbability(u.Assessment)
		} else {
			// The weakness does not need a value from outside, or the request showed no value.
			f.Uncertainty += " The project does not call this function itself. From the source, the model judged that nobody outside can set its values; that does not decide this result." + originProbability(u.Assessment)
		}
	default:
		f.Uncertainty += " The project does not call this function itself, and who can set its values is not established."
	}
}

// originProbability shows how sure the model was, so that a close call can be seen.
func originProbability(a analysis.Assessment) string {
	for _, r := range a.Resolutions {
		if r.Question == analysis.FunctionOriginQuestion && r.Probability != nil {
			return fmt.Sprintf(" The model gave this answer a probability of %.2f.", *r.Probability)
		}
	}
	return ""
}
