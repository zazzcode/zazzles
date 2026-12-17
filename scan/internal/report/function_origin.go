package report

import (
	"fmt"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// describeFunctionOrigin says who can set the values of a function that the project does
// not call. A practice that the scanner itself established stays, whoever calls it.
// A route known only by its form says so only when the model was asked: without an answer
// its result reads as before.
func describeFunctionOrigin(u analysis.CandidateUse, f *analysis.Finding) {
	answer := analysis.FunctionOriginAnswer(u.Assessment)
	about := " The project does not call this function itself."
	switch {
	case u.EntryKind == analysis.FunctionEntryKind:
	case answer != "" && analysis.FormRoute(u.EntryFacts):
		about = " The route is known only by the form of its registration, which can also hand a function to something that is no web server."
	default:
		return
	}
	switch answer {
	case "outside":
		f.Uncertainty += about + " From the source, the model judged that someone outside can set its values." + originProbability(u.Assessment)
	case "operator", "project_code_only":
		if f.Status == "not_applicable" && strings.HasPrefix(u.Assessment.Reason, analysis.NotFromOutside) {
			f.Title, f.Summary = analysis.NotFromOutside, u.Assessment.Reason+originProbability(u.Assessment)
		} else {
			// The weakness does not need a value from outside, or the request showed no value.
			f.Uncertainty += about + " From the source, the model judged that nobody outside can set its values; that does not decide this result." + originProbability(u.Assessment)
		}
	default:
		f.Uncertainty += strings.TrimSuffix(about, ".") + ", and who can set its values is not established."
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
