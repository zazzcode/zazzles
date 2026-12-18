package analysis

import (
	"fmt"
	"strings"
)

// JudgeRequestLimitReason is the assessment reason of a record that a judge
// request limit left unjudged.
const JudgeRequestLimitReason = "judge request limit reached"

// LimitedTestRunPrefix begins the limitation a scan saves when a judge request
// limit was set for testing or debugging.
const LimitedTestRunPrefix = "Limited test run:"

// LimitedTestRunLimitation states in plain words that a run was limited and
// how many records the limit left unjudged. A limit that left nothing
// unjudged was never reached: the run is complete and says only that it was
// a test run.
func LimitedTestRunLimitation(limit, unjudged int) string {
	if unjudged == 0 {
		return fmt.Sprintf("Test run with --judge-limit %d; the limit was not reached.", limit)
	}
	return fmt.Sprintf("%s --judge-limit %d capped judged requests for testing or debugging. %s not judged because of it. This report is not complete; scans without the parameter judge every finding that needs it.", LimitedTestRunPrefix, limit, RecordsWere(unjudged))
}

// RecordsWere writes "1 record was" or "N records were".
func RecordsWere(n int) string {
	if n == 1 {
		return "1 record was"
	}
	return fmt.Sprintf("%d records were", n)
}

// CountJudgeRequestLimited counts the records a judge request limit left unjudged.
func CountJudgeRequestLimited(r *AnalysisReport) int {
	n := 0
	for _, u := range r.Uses {
		if u.Assessment.Status == "not_run" && u.Assessment.Reason == JudgeRequestLimitReason {
			n++
		}
	}
	return n
}

// LimitedRunNotice returns the notice a reader must see first when a judge
// request limit applied to the run, or "" for a run without one. A run
// without --judge-limit can still hold records with the request-limit reason:
// the scheduler gives it to a record it did not send before a halt. Those
// records still show the notice.
func LimitedRunNotice(r *AnalysisReport) string {
	for _, text := range r.Limitations {
		if strings.HasPrefix(text, LimitedTestRunPrefix) {
			return text
		}
	}
	if n := CountJudgeRequestLimited(r); n > 0 {
		return fmt.Sprintf("Limited run: %s not judged because a judge request limit was reached. This report is not complete.", RecordsWere(n))
	}
	return ""
}
