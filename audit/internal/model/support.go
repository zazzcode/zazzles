package model

// Support statuses. SupportUnknown always has a reason and never reads as supported.
const (
	SupportSupported = "supported"
	SupportEnding    = "ending"
	SupportEnded     = "ended"
	SupportUnknown   = "unknown"
)

// Reasons of an unknown support status.
const (
	SupportNoPolicy        = "no_policy"
	SupportLineNotListed   = "line_not_listed"
	SupportNoEndDate       = "no_end_date"
	SupportPrerelease      = "prerelease"
	SupportNotARelease     = "not_a_release"
	SupportSourceNotPublic = "source_not_public"
	SupportNotPinned       = "not_pinned"
)

// Support says until when a version's line gets security fixes that are free for everyone.
// Until is the last day (YYYY-MM-DD) or month (YYYY-MM) with them, as the source states it. The
// runtime schedules differ: they record the first day without support.
type Support struct {
	Status string `json:"status"`
	// Reason says why the status is unknown.
	Reason string `json:"reason,omitempty"`
	Line   string `json:"line,omitempty"`
	Until  string `json:"until,omitempty"`
	// Source is the page that states the date, and Checked the day it was read.
	Source  string `json:"source,omitempty"`
	Checked string `json:"checked,omitempty"`
}
