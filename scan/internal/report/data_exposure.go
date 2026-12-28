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
// established that the content of a request credential is written. The claim
// must have the evidence that the log policy requires of it, a verified log
// call and a source, from the owner the policy reads. The code around it must
// be read, no gap may block the claim, and no completed assessment may speak
// against it. An assessment that did not run, failed or settled nothing takes
// nothing away from the rule. A completed one blocks with the record's own
// gaps, which bar nothing, with that evidence and with the unread code, which
// are required here. So a record gets the same result without a model and with
// a model that confirms it.
func provenLogDisclosure(u analysis.CandidateUse) bool {
	return u.Kind == "log_sink_candidate" && !analysis.ConfiguredLog(u) && !contradictedLog(u.Assessment) &&
		len(analysis.LogEvidenceMissing(u)) == 0 && !slices.ContainsFunc(analysis.UnreadAround(u), barsDisclosure) && !blockedBeyondRecord(u)
}

// barsDisclosure leaves out ImportUncertain, which bars Protected only. The entry then reads a name
// that can stand for other code. A value that goes through a call of it has its own gap, and the
// rule does not prove it. The name can also be the logger itself, when a file binds it again in a
// way that is not read. Then the rule still holds, because the line can write the data.
func barsDisclosure(g analysis.Gap) bool { return g.Kind != analysis.ImportUncertain }

// contradictedLog reports a completed assessment that speaks against the
// rule's claim, which is that sensitive content is written without redaction.
// Its status settled the claim the other way, or one of its closed answers says
// the opposite: the line is protected or not applicable, the data is not
// sensitive, no content is written, or the content is redacted. The saved
// answer counts also when the policy did not accept it. An answer of unknown
// says nothing against the rule.
func contradictedLog(a analysis.Assessment) bool {
	if a.Status != "completed" {
		return false
	}
	ans := a.Answers
	return a.FindingStatus == "protected_for_claim" || a.FindingStatus == "not_applicable" ||
		ans["log_exposure"] == "protected" || ans["log_exposure"] == "not_applicable" ||
		ans["data_class"] == "other" || ans["content_exposure"] == "no" || ans["redaction"] == "yes"
}

// blockedBeyondRecord reports a blocking gap of the assessment that is not one
// of the record's own gaps. The log policy repeats some scanner gaps of the
// record as blockers. The rule proved the disclosure with those gaps on the
// record, so the repetition bars nothing. Any other blocker is about the
// disclosure and bars the proof.
func blockedBeyondRecord(u analysis.CandidateUse) bool {
	return slices.ContainsFunc(u.Assessment.BlockingGaps, func(g analysis.Gap) bool { return !slices.Contains(u.Gaps, g) })
}
