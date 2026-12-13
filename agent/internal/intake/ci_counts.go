package intake

import (
	"errors"
	"strconv"
)

type ciCounts struct {
	Passed  *int64 `json:"passed"`
	Failed  *int64 `json:"failed"`
	Skipped *int64 `json:"skipped,omitempty"`
}

type ciObservedProfile struct {
	Configuration string `json:"configuration"`
	ciCounts
}

// An explicit null cannot erase a selected bound, and zero is a valid ceiling.
type ciCountBound struct {
	value int64
	set   bool
}

func (bound *ciCountBound) UnmarshalJSON(data []byte) error {
	value, err := strconv.ParseInt(string(data), 10, 64)
	if err != nil {
		return errors.New("expected an integer count bound")
	}
	*bound = ciCountBound{value: value, set: true}
	return nil
}

func (job ciExpectedJob) validateCountBounds() error {
	if job.MinPassed.set && (job.Kind != "test" || job.MinPassed.value < 1) {
		return errors.New("min_passed requires a test job and a positive integer")
	}
	if job.MaxSkipped.set && (job.Kind != "test" || job.MaxSkipped.value < 0) {
		return errors.New("max_skipped requires a test job and a nonnegative integer")
	}
	return nil
}

func (counts *ciCounts) passing() bool {
	return counts != nil && counts.Passed != nil && *counts.Passed > 0 && counts.Failed != nil && *counts.Failed == 0
}

func (counts *ciCounts) hasFailures() bool {
	return counts != nil && counts.Failed != nil && *counts.Failed > 0
}

func (r *CIReport) checkTests(expected ciExpectedJob, observed ciObservedJob) {
	key := expected.ciJobKey
	if expected.Kind == "test" {
		r.checkJobCounts(expected, observed.Tests)
	} else if observed.Tests != nil {
		r.add("unexpected_tests", key, "")
	}
	profiles := make(map[string][]ciCounts, len(observed.Profiles))
	hasProfileSkips := false
	for _, profile := range observed.Profiles {
		name := profile.Configuration
		profiles[name] = append(profiles[name], profile.ciCounts)
		hasProfileSkips = hasProfileSkips || profile.Skipped != nil
	}
	required := make(map[string]bool, len(expected.Profiles))
	for _, name := range expected.Profiles {
		required[name] = true
	}
	for name, counts := range profiles {
		if !required[name] {
			r.add("unexpected_profile", key, name)
		}
		if len(counts) > 1 {
			r.add("duplicate_profile", key, name)
		}
	}
	if len(required) != 0 {
		r.checkProfileTotals(key, expected.Profiles, profiles, observed.Tests)
		if hasProfileSkips {
			r.checkProfileSkips(key, expected.Profiles, profiles, observed.Tests)
		}
	}
}

func (r *CIReport) checkJobCounts(job ciExpectedJob, tests *ciCounts) {
	key := job.ciJobKey
	if !tests.passing() {
		r.add("tests_not_passing", key, "")
	}
	if tests.hasFailures() {
		r.add("tests_failed", key, "")
	}
	if job.MinPassed.set && tests != nil && tests.Passed != nil && *tests.Passed < job.MinPassed.value {
		r.add("min_passed_not_met", key, "")
	}
	switch {
	case tests == nil || tests.Skipped == nil:
		if job.MaxSkipped.set {
			r.add("skipped_count_missing", key, "")
		}
	case *tests.Skipped < 0:
		r.add("invalid_skipped_count", key, "")
	case job.MaxSkipped.set && *tests.Skipped > job.MaxSkipped.value:
		r.add("max_skipped_exceeded", key, "")
	}
}

func (r *CIReport) checkProfileTotals(key ciJobKey, required []string, observed map[string][]ciCounts, tests *ciCounts) {
	complete := true
	var remaining int64
	if tests.passing() {
		remaining = *tests.Passed
	}
	// Subtract from the aggregate so summed counts cannot overflow.
	for _, name := range required {
		counts := observed[name]
		switch {
		case len(counts) == 0:
			r.add("missing_profile", key, name)
			complete = false
		case len(counts) > 1:
			complete = false
		case !counts[0].passing():
			r.add("profile_not_passing", key, name)
			if counts[0].hasFailures() {
				r.add("profile_failed", key, name)
			}
			complete = false
		default:
			if remaining >= 0 {
				remaining -= *counts[0].Passed
			}
		}
	}
	if complete && tests.passing() && remaining != 0 {
		r.add("profile_totals_mismatch", key, "")
	}
}

func (r *CIReport) checkProfileSkips(key ciJobKey, required []string, observed map[string][]ciCounts, tests *ciCounts) {
	complete := tests != nil && tests.Skipped != nil
	valid := complete && *tests.Skipped >= 0
	var remaining int64
	if valid {
		remaining = *tests.Skipped
	}
	// Stop subtracting after the first excess to prevent underflow.
	for _, name := range required {
		counts := observed[name]
		switch {
		case len(counts) != 1 || counts[0].Skipped == nil:
			complete = false
		case *counts[0].Skipped < 0:
			r.add("invalid_profile_skipped_count", key, name)
			valid = false
		case remaining >= 0:
			remaining -= *counts[0].Skipped
		}
	}
	switch {
	case !complete:
		r.add("profile_skipped_counts_incomplete", key, "")
	case valid && remaining != 0:
		r.add("profile_skipped_totals_mismatch", key, "")
	}
}
