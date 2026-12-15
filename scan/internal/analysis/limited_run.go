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
// how many records the limit left unjudged.
func LimitedTestRunLimitation(limit, unjudged int) string {
	return fmt.Sprintf("%s --judge-limit %d capped judged requests for testing or debugging. %d records were not judged because of it. This report is not complete; scans without the parameter judge every finding that needs it.", LimitedTestRunPrefix, limit, unjudged)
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
// request limit applied to the run, or "" for a run without one. Older reports
// carry no limited-test-run limitation; their unjudged records still show it.
func LimitedRunNotice(r *AnalysisReport) string {
	for _, text := range r.Limitations {
		if strings.HasPrefix(text, LimitedTestRunPrefix) {
			return text
		}
	}
	if n := CountJudgeRequestLimited(r); n > 0 {
		return fmt.Sprintf("Limited run: %d records were not judged because a judge request limit was reached. This report is not complete.", n)
	}
	return ""
}
