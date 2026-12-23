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

// Reasons why a project, or a part of its inputs, has no support rows.
const (
	SupportNoLockfile          = "no_lockfile"
	SupportLockfileNotReadable = "lockfile_not_readable"
)

// Roles of a version Audit proposes.
const (
	ProposedFix         = "fix"
	ProposedRecommended = "recommended"
	ProposedAlternative = "alternative"
)

// Reasons why no newest release is named.
const (
	NewestNotCaptured       = "not_captured"
	NewestListIncomplete    = "list_incomplete"
	NewestNoEligibleRelease = "no_eligible_release"
)

// ProjectSupport lists a project's direct dependencies with the support of their versions.
type ProjectSupport struct {
	// AsOf is the day for which every status was computed, in UTC.
	AsOf string `json:"as_of"`
	// Snapshot, Retrieved and Stale identify the support dates and their age at that day.
	Snapshot  string `json:"snapshot"`
	Retrieved string `json:"retrieved"`
	Stale     bool   `json:"stale,omitempty"`
	// Reason says why dependencies are missing: all of them, or those of the inputs that could
	// not be read when Packages has rows.
	Reason   string           `json:"reason,omitempty"`
	Packages []PackageSupport `json:"packages,omitempty"`
}

// PackageSupport is one direct dependency at one installed version.
type PackageSupport struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	Scope   string `json:"scope"`
	// DirectnessUnknown marks a row of an input that does not say which packages are direct.
	DirectnessUnknown bool              `json:"directness_unknown,omitempty"`
	Support           Support           `json:"support"`
	Proposed          []ProposedVersion `json:"proposed,omitempty"`
	// Newest is the newest eligible release when it is on another line than the target. Without
	// it, NewestReason says why it is not known; with neither, the target is on that line.
	Newest       *NewestRelease `json:"newest,omitempty"`
	NewestReason string         `json:"newest_reason,omitempty"`
}

// ProposedVersion is a version Audit proposes for the package.
type ProposedVersion struct {
	Version string  `json:"version"`
	Role    string  `json:"role"`
	Support Support `json:"support"`
}

// NewestRelease is information, not advice: its line can end before the target's line.
type NewestRelease struct {
	Version string `json:"version"`
	// Published is absent for Python and PHP, where Audit has no release age.
	Published string  `json:"published,omitempty"`
	Support   Support `json:"support"`
	// Affected says whether a known advisory covers it; nil when that was not checked.
	Affected *bool `json:"affected,omitempty"`
}
