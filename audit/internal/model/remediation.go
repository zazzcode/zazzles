package model

// RemediationSchema identifies the dependency remediation evidence companion.
const RemediationSchema = "zazzles.audit.remediation/v1"

// Remediation records project coverage and optionally identifies the companion.
type Remediation struct {
	Path     string               `json:"path,omitempty"`
	SHA256   string               `json:"sha256,omitempty"`
	Schema   string               `json:"schema,omitempty"`
	Projects []RemediationProject `json:"projects"`
}

type RemediationProject struct {
	Dir        string   `json:"dir"`
	Ecosystem  string   `json:"ecosystem"`
	Copies     string   `json:"copies"`
	Reasons    []string `json:"reasons,omitempty"`
	Candidates string   `json:"candidates,omitempty"`
}

// CandidateOverview is derived from the validated companion for report rendering.
type CandidateOverview struct {
	Groups             []CandidateGroupSummary
	Projects           []RemediationProject
	Unknown            int
	NoneAvailable      int
	UnknownReasons     map[string]int
	NoCandidateReasons map[string]int
	Recommendations    []CandidateRecommendationSummary
	EdgeGaps           []CandidateGapSummary
	Sources            []CandidateProjectSources
}

type CandidateGroupSummary struct {
	Project, Ecosystem, Action, Package, Current, Target, ChangeSize string
	Declared                                                         bool
	Covered, Uncovered                                               int
}

type CandidateSourceSummary struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type CandidateProjectSources struct {
	Project, Ecosystem, Tool, Registry string
	Advisories                         []CandidateSourceSummary
}

type CandidateRecommendationSummary struct {
	Project, Ecosystem, ID, Controller, Location, Manifest, Declaration, Scope string
	Status, Coverage, Eligibility, AdvisoryScope, Reason                       string
	MinimumKnown, RequiresResolution                                           bool
	Actions                                                                    []CandidateActionSummary
	Covered, Remaining                                                         []CandidateLocationSummary
	ConditionalCopies                                                          int
	GapIDs                                                                     []string
}

type CandidateActionSummary struct {
	Action, Package, Location, Current, Target, Declaration string
	ManifestEdit                                            bool
	ManifestEdits                                           []string
	Selectors                                               []string
}

type CandidateLocationSummary struct {
	Location, Package, Version, Target, Reason string
	AdvisoryIDs, Selectors                     []string
}

type CandidateGapSummary struct {
	Project, Ecosystem, ID, Location, Target, Package, Selector, Kind, Scope, Reason, NextStep string
	Excluded                                                                                   bool
}
