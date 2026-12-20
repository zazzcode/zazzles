package report

import (
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// classifyExposure gives an established disclosure its final status: a finding
// of one of the three disclosure claims that a completed assessment confirmed,
// or that a scanner rule proves by itself. It is the only place that writes
// confirmed_data_exposure, and the only two ways there start at
// confirmed_vulnerability and poor_practice. It runs when every other step has
// set the status and before anything reads it.
func classifyExposure(u analysis.CandidateUse, f *analysis.Finding) {
	if f.RecordType != "finding" || !disclosureClaim(u) {
		return
	}
	if f.Status == "confirmed_vulnerability" || f.Status == "poor_practice" && provenLogDisclosure(u) {
		f.Status = "confirmed_data_exposure"
	}
}

// disclosureClaim reports a record that claims a disclosure: sensitive content
// in a log, internal state in an output, or a stored credential field in a
// response. An authorization record without such a field is about access, also
// when the record it reads holds sensitive data.
func disclosureClaim(u analysis.CandidateUse) bool {
	return u.Kind == "log_sink_candidate" || u.Exposure != nil ||
		u.Authorization != nil && len(u.Authorization.ResponseFields) > 0
}

// provenLogDisclosure says whether the rule behind a poor practice of a log
// record (describeLog) proves the disclosure without an answer. The rule
// established that the content of a request credential is written. The log call
// must be verified, the code around it read, no gap may block the claim, and no
// completed assessment may have settled it the other way. An assessment that
// did not run, failed or settled nothing takes nothing away from the rule.
func provenLogDisclosure(u analysis.CandidateUse) bool {
	a := u.Assessment
	contradicted := a.Status == "completed" && (a.FindingStatus == "protected_for_claim" || a.FindingStatus == "not_applicable")
	return u.Kind == "log_sink_candidate" && !analysis.ConfiguredLog(u) && !contradicted &&
		slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == "logger_binding" }) &&
		len(analysis.UnreadAround(u)) == 0 && len(a.BlockingGaps) == 0
}
