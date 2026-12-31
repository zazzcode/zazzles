package model

import (
	"cmp"
	"slices"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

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
	Unresolved         []CandidateAssessmentSummary
	Groups             []CandidateGroupSummary
	Projects           []RemediationProject
	Unknown            int
	NoneAvailable      int
	UnknownReasons     map[string]int
	NoCandidateReasons map[string]int
	Recommendations    []CandidateRecommendationSummary
	EdgeGaps           []CandidateGapSummary
	Sources            []CandidateProjectSources
	Plans              []CandidatePlanSummary
	Runtimes           []CandidateRuntimeSummary
	Required           []CandidateRequirement
}

// CandidateRequirement is what one package requires of an installed package version, as a saved recommendation has it.
type CandidateRequirement struct {
	Project, Ecosystem, Package, Version string
	From, Range, Kind                    string
	// Moved is set when the recommendation changes the release of From. Range is then that of the proposed release.
	Moved bool
}

// RuntimeBaseline is the companion's runtime baseline of a project's runtime, or nil when the
// candidate assessment holds none.
func (c *CandidateOverview) RuntimeBaseline(project, runtime string) *CandidateRuntimeSummary {
	if c == nil {
		return nil
	}
	for i := range c.Runtimes {
		if c.Runtimes[i].Project == project && c.Runtimes[i].Runtime == runtime {
			return &c.Runtimes[i]
		}
	}
	return nil
}

// CandidateAssessmentSummary preserves the recorded reason for an unresolved package.
type CandidateAssessmentSummary struct {
	Project, Ecosystem, Package, Version, Location, Reason, Status string
	ResultReasons                                                  []string
}

type CandidateGroupSummary struct {
	Scope, Location                                                  string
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
	// ReleaseAgeMinutes is the effective minimum release age the candidates applied, 0 when
	// none, and ReleaseAgeSource the code of what set it, such as "zazzles-floor".
	ReleaseAgeMinutes int
	ReleaseAgeSource  string
	// NewUnchecked is set when the age of new packages was not checked because of overrides.
	NewUnchecked bool
}

type CandidateRecommendationSummary struct {
	Project, Ecosystem, ID, Controller, Location, Manifest, Declaration, Scope string
	Status, Coverage, Eligibility, AdvisoryScope, Reason                       string
	MinimumKnown, RequiresResolution                                           bool
	Actions                                                                    []CandidateActionSummary
	Covered, Remaining                                                         []CandidateLocationSummary
	ConditionalCopies                                                          int
	GapIDs                                                                     []string
	RuntimeOption                                                              *CandidateRuntimeOption
	Minimum                                                                    *CandidateMinimum
	// FullCoverage is the later-major release that covers more copies than the chosen
	// compatible target, the route a refactor specification would take.
	FullCoverage *CandidateMinimum
	// InstalledDeprecated is set when the registry flags the controller's installed release.
	InstalledDeprecated bool
	// HeldBy lists selectors behind held trials the report shows (non-newest, or when no candidate was found).
	HeldBy []string
}

type CandidateActionSummary struct {
	Action, Package, Location, Current, Target, Declaration string
	ManifestEdit                                            bool
	ManifestEdits                                           []string
	Selectors                                               []string
	// ResolvesTo and ResolvesStatus describe what the package manager selects for a refresh.
	ResolvesTo, ResolvesStatus string
	ChangeSize                 string
	RefactorRequired           bool
	UnmetPeers                 []string
	// UndatedDependencies lists new packages whose publish time is unknown.
	UndatedDependencies []string
}

type CandidateLocationSummary struct {
	// RefactorTargets records only flagged moves at this exact location.
	RefactorTargets                            []string
	Location, Package, Version, Target, Reason string
	AdvisoryIDs, Selectors                     []string
	NextSteps                                  []string
	// Becomes is the locked location the copy resolves to once the plan is applied.
	Becomes string
}

type CandidateGapSummary struct {
	Project, Ecosystem, ID, Location, Target, Package, Selector, Kind, Scope, Reason, NextStep string
	Excluded                                                                                   bool
}

// CandidateRuntimeOption is the lowest controller release that clears but needs a newer runtime.
type CandidateRuntimeOption struct {
	Target  string
	Engines []string
}

// CandidateMinimum is the lowest release that clears the controller's own copy.
type CandidateMinimum struct {
	Target, ChangeSize, Coverage string
	Covered                      int
}

// CandidatePlanSummary is one project's consolidated, ordered set of actions.
type CandidatePlanSummary struct {
	Project, Ecosystem string
	Recommendations    []string
	Actions            []CandidatePlanAction
	Conflicts          []CandidatePlanConflict
	Covered            int
	Remaining          []CandidateLocationSummary
	Excluded           []CandidatePlanExclusion
}

// CandidatePlanExclusion is a recommendation the plan leaves out and the reason.
type CandidatePlanExclusion struct{ Recommendation, Reason string }

type CandidatePlanAction struct {
	CandidateActionSummary
	Recommendations []string
	// Joint is the ID of the picked joint recommendation whose actions move together.
	Joint string
}

type CandidatePlanConflict struct {
	Package, Location        string
	Targets, Recommendations []string
}

// CandidateRuntimeSummary is the runtime baseline a project's recommendations were evaluated on.
// The end values carry their precision; ScheduleID and ScheduleSHA256 name the snapshot and Limits
// its limits. Recommended is the target line and RecommendedReason why. Blockers belong to the project's evaluated line.
type CandidateRuntimeSummary struct {
	Project, Ecosystem, Runtime, Current, CurrentSource, CurrentStatus, CurrentEOL string
	Recommended, RecommendedEOL, Evaluated, Schedule                               string
	CurrentEndPrecision, RecommendedEndPrecision, ScheduleID, ScheduleSHA256       string
	CurrentBasis, RecommendedReason                                                string
	Impact                                                                         []CandidateRuntimeImpact
	ImpactUnavailable                                                              bool
	Blockers                                                                       []CandidateRuntimeImpact
	Limits                                                                         []string
	// Stays is set when Recommended is a line for later only: the plan has no upgrade of the runtime.
	Stays bool
}

// Later says which line has enough support for later, for a runtime that stays.
func (r CandidateRuntimeSummary) Later() string {
	return NextRuntimeLine(r.Recommended, r.RecommendedEOL, r.Current, r.CurrentStatus, r.RecommendedReason, r.Limits)
}

// LimitUpgradeWithoutOrder says that the support of the runtime ends and that no plan can have a step for it.
const LimitUpgradeWithoutOrder = "upgrade_without_order"

// NoTarget says in a table that the plan has no upgrade of a runtime that stays.
func (r CandidateRuntimeSummary) NoTarget() string {
	switch r.CurrentStatus {
	case remediationplan.StatusSupported:
		return "no change planned"
	case remediationplan.StatusEOL:
		if slices.Contains(r.Limits, LimitUpgradeWithoutOrder) {
			return "upgrade needed, no order found"
		}
		return "upgrade needed, no step planned"
	}
	return "no upgrade planned"
}

// NextRuntimeLine says in the words of the plan's page which line has enough support for later, and why
// the plan has no upgrade to it. status is the support of the current one. A line has a reason when the rule for
// the end of life chose it, and limits are those of the baseline.
func NextRuntimeLine(line, end, current, status, reason string, limits []string) string {
	return remediationplan.NextLine(line, end, current != "", reason != "") + " " + cmp.Or(remediationplan.NoUpgrade(status, true, slices.Contains(limits, LimitUpgradeWithoutOrder)), "No change is planned.")
}

// CandidateRuntimeImpact is a locked package and the runtime range it requires; Reason is the
// impact reason or the projection blocker kind, empty in Impact.
type CandidateRuntimeImpact struct {
	Package, Version, Location, Requires, Reason string
	ProjectionLine                               string
}
