package report

import "github.com/zazzcode/zazzles/scan/internal/analysis"

// describeFunctionOrigin says who can set the values of a function that the project does
// not call. A practice that the scanner itself established stays, whoever calls it.
func describeFunctionOrigin(u analysis.CandidateUse, f *analysis.Finding) {
	if u.EntryKind != analysis.FunctionEntryKind {
		return
	}
	switch analysis.FunctionOriginAnswer(u.Assessment) {
	case "outside":
		f.Uncertainty += " The project does not call this function itself. From the source, the model judged that someone outside can set its values."
	case "operator", "project_code_only":
		if f.Status == "not_applicable" {
			f.Title, f.Summary = "Not reachable from outside", u.Assessment.Reason
		}
	default:
		f.Uncertainty += " The project does not call this function itself, and who can set its values is not established."
	}
}
