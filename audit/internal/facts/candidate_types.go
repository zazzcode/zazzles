package facts

import (
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// CandidateSource supplies normalized evidence. Its implementation may use a saved snapshot.
type CandidateSource interface {
	Releases(node Node) ReleaseSnapshot
	Inspect(node Node, version string) ArchiveSnapshot
}

// ReleaseSnapshot distinguishes a complete search space from a partial registry response.
type ReleaseSnapshot struct {
	Releases map[string]Release
	Complete bool
	Reason   string
	// Fetched is when the list was read from the registry (RFC 3339, UTC), "" when that is not known.
	Fetched string
	// Advisories lists every advisory published for the package. AdvisoriesComplete is false
	// when the list was not captured, so an empty list then means unknown, not none.
	Advisories         []PackageAdvisory
	AdvisoriesComplete bool
}

// PackageAdvisory is one published advisory reduced to its affected entries for the package. Undecided
// are the versions for which its text does not settle the question.
type PackageAdvisory struct {
	ID        string
	Severity  string // "" when its source does not say it
	Affected  []model.OSVAffected
	Undecided []model.OSVAffected
}

// Release keeps omitted metadata distinct from evidenced empty fields.
type Release struct {
	Source, Artifact               string
	Ineligible, EligibilityUnknown string
	DependencyReason               string
	Dependencies                   map[string]string
	OptionalDependencies           map[string]string
	PeerDependencies               map[string]string
	OptionalPeers                  []string
	Conflicts                      map[string]string
	Provides, Replaces             []string
	Overrides                      map[string]string
	Engines                        map[string]string
	Bundled                        []string
	Deprecated                     *bool
	// Published is the registry's publish time (RFC 3339, UTC); empty when not evidenced.
	Published string
}

// ArchiveSnapshot holds the verified inventory of an accepted published archive layout.
type ArchiveSnapshot struct {
	Packages []ArchivePackage
	Complete bool
	// RootVerified ties the packaged root's dependency declarations to the registry release.
	RootVerified bool
	Reason       string
	Integrity    string
}

// ArchivePackage describes one installed path inside a verified archive.
type ArchivePackage struct {
	Path    string
	Name    string
	Version string
	// Terminal means the packaged manifest has no declarations that can select more packages.
	Terminal bool
}

// ProjectCandidates records candidate actions and their evidenced coverage.
type ProjectCandidates struct {
	Tool            string                         `json:"tool,omitempty"`
	Registry        string                         `json:"registry,omitempty"`
	AdvisorySources []model.CandidateSourceSummary `json:"advisory_sources,omitempty"`
	Dir             string                         `json:"dir"`
	Ecosystem       string                         `json:"ecosystem"`
	Status          string                         `json:"status"`
	Reasons         []string                       `json:"reasons,omitempty"`
	Assessments     []CandidateAssessment          `json:"assessments"`
	Groups          []CandidateGroup               `json:"groups"`
	EdgeGaps        *[]EdgeGap                     `json:"edge_gaps,omitempty"`
	Recommendations *[]Recommendation              `json:"recommendations,omitempty"`
	Plan            *ConsolidatedPlan              `json:"plan,omitempty"`
	// Joint lists the joint recommendations tried for the project, successful or not.
	Joint []JointRecommendation `json:"joint,omitempty"`
	// Vendored groups the affected vendored copies by their owner, with each group's route.
	Vendored []VendoredGroup  `json:"vendored,omitempty"`
	Runtime  *RuntimeBaseline `json:"runtime,omitempty"`
	// ReleaseAge records the effective minimum release age that held too-new releases from
	// every target, and which source set it.
	ReleaseAge *ReleaseAgeRecord `json:"release_age,omitempty"`
	// Limits names the run-wide projection limits a projection of this project reached:
	// projection_lookups (the projection lookup allowance, separate from the capture's) and
	// projection_time (the wall-time bound of projection fetches). ProjectionLookups counts the
	// packages outside the lock this project looked up for projection.
	Limits            []string `json:"limits,omitempty"`
	ProjectionLookups int      `json:"projection_lookups,omitempty"`
}

// ReleaseAgeRecord names the effective minimum release age and the source that set it:
// "zazzles-floor", "pnpm-workspace.yaml", ".npmrc", "pnpm-11-default", ".yarnrc.yml" or one of
// Yarn's defaults, "yarn-packagemanager-default", "yarn-yarnpath-default" or
// "yarn-lockfile-default".
type ReleaseAgeRecord struct {
	Minutes int    `json:"minutes"`
	Source  string `json:"source"`
	// NewUnchecked is set when the age of new packages was not checked, because the project sets
	// overrides or they could not be read.
	NewUnchecked bool `json:"new_packages_unchecked,omitempty"`
	// FloorMinutes and Exclude are those of ReleaseAgePolicy, for the texts of the same run.
	FloorMinutes int      `json:"-"`
	Exclude      []string `json:"-"`
}

// MinutesFor is the minimum that applies to one release.
func (r ReleaseAgeRecord) MinutesFor(name, version string) int {
	return ReleaseAgePolicy{Minutes: r.Minutes, FloorMinutes: r.FloorMinutes, Exclude: r.Exclude}.minutesFor(name, version)
}

// RuntimeBaseline is the language runtime a project's recommendations are evaluated on, and the line
// that the rule for the end of life gives as its target (freshness.Snapshot.Target). RecommendedReason
// says why the target is that line: enough_support, or newest_maintained when the support of no line
// ends after the limit. Newest is the newest supported line when that is not the target.
//
// Upgrade says why the plan has an upgrade to the target: ended or within_limit for the end of life of
// today's line, or needed_by_step for a step that needs a newer one. Without it the plan has none, and
// the target is information. With an upgrade, or when today's version is not known, Audit evaluates
// Node.js and PHP candidates on the target. Impact lists the locked packages whose declared runtime
// range excludes it.
//
// CurrentEOL and RecommendedEOL are the first unsupported day (YYYY-MM-DD) or month (YYYY-MM)
// as the schedule states it; the precision fields name which. ScheduleID, ScheduleSHA256 and
// ScheduleRetrieved identify the schedule snapshot the baseline was evaluated on, saved in
// the bundle; ScheduleRetrieved is absent for the legacy snapshot. Limits names what limits
// the schedule's conclusions: schedule_assumed:<id>, schedule_future, schedule_stale:<runtime>,
// recommended_below_locked_minimum when a locked package needs a line newer than the
// recommended one, and runtime_lifecycle_unavailable when the lifecycle object behind Conflicts
// and Observed could not be derived.
//
// CurrentBasis names the kind of the bound value: exact, line, floor (a declared lower bound, never
// the running release) or unbound. StatedBy is the declaration that states the value; the order of the
// places is in internal/lifecycle. Conflicts lists the project's lifecycle rows whose single-valued
// declarations disagree, and Observed the measured releases. Neither changes Current, CurrentBasis or
// Evaluated: a measured release states the version only when StatedBy names it.
type RuntimeBaseline struct {
	Runtime                 string          `json:"runtime"`
	Current                 string          `json:"current,omitempty"`
	CurrentSource           string          `json:"current_source"`
	CurrentBasis            string          `json:"current_basis,omitempty"`
	CurrentStatus           string          `json:"current_status"`
	CurrentEOL              string          `json:"current_eol,omitempty"`
	CurrentEndPrecision     string          `json:"current_end_precision,omitempty"`
	StatedBy                *StatedBy       `json:"stated_by,omitempty"`
	Recommended             string          `json:"recommended,omitempty"`
	RecommendedEOL          string          `json:"recommended_eol,omitempty"`
	RecommendedEndPrecision string          `json:"recommended_end_precision,omitempty"`
	RecommendedReason       string          `json:"recommended_reason,omitempty"`
	Newest                  *RuntimeNewest  `json:"newest,omitempty"`
	Upgrade                 string          `json:"upgrade,omitempty"`
	Evaluated               string          `json:"evaluated,omitempty"`
	Schedule                string          `json:"schedule"`
	ScheduleID              string          `json:"schedule_id,omitempty"`
	ScheduleSHA256          string          `json:"schedule_sha256,omitempty"`
	ScheduleRetrieved       string          `json:"schedule_retrieved,omitempty"`
	Impact                  []RuntimeImpact `json:"impact,omitempty"`
	// ImpactUnavailable marks a lockfile that could not be read for a listed line, the move
	// target or the current one, so an empty Impact is unknown.
	ImpactUnavailable bool              `json:"impact_unavailable,omitempty"`
	Conflicts         []RuntimeConflict `json:"conflicts"`
	Observed          []RuntimeObserved `json:"observed"`
	Limits            []string          `json:"limits,omitempty"`
	// Projections holds, for a Python project, the second assessment on a proposed environment for the
	// recommended line. It is empty when the plan needs no other line than the current one. It never
	// changes the current assessment.
	Projections []RuntimeProjection `json:"projections,omitempty"`
}

// UpgradesRuntime reports whether the plan of the project has the upgrade of its runtime. An older run does
// not say why it has one, only that the plan does.
func (c ProjectCandidates) UpgradesRuntime() bool {
	return c.Runtime != nil && c.Runtime.Upgrade != "" ||
		c.Plan != nil && slices.ContainsFunc(c.Plan.Actions, func(a PlanAction) bool { return a.Action == "runtime-upgrade" })
}

// CurrentRelease is the release that Current stands for when a requirement is compared with it. A line
// counts as its newest release, because a new installation gets that one. A floor counts as the lowest.
func (b RuntimeBaseline) CurrentRelease() string {
	if b.CurrentBasis != "line" {
		return b.Current
	}
	return NewestOfLine(b.Current)
}

// NewestOfLine is a version above every release of a line: 24.99999.0 for 24, 8.3.99999 for 8.3. It is
// used only to compare with requirements. A full release is returned unchanged.
func NewestOfLine(line string) string {
	switch strings.Count(line, ".") {
	case 0:
		return line + ".99999.0"
	case 1:
		return line + ".99999"
	}
	return line
}

// StatedBy is the declaration that states the runtime version of a project, and the declarations beside
// it that name another line or no single one. File is empty for a measured release.
type StatedBy struct {
	RuntimeStatement
	Others     []RuntimeStatement `json:"others"`
	OthersMore int                `json:"others_more,omitempty"`
}

// RuntimeStatement is one declaration of a runtime version. Place is pin, image, ci, floor or
// measured.
type RuntimeStatement struct {
	File  string `json:"file,omitempty"`
	Text  string `json:"text"`
	Place string `json:"place"`
}

// The reasons of RuntimeBaseline.Upgrade.
const (
	UpgradeEnded        = "ended"
	UpgradeWithinLimit  = "within_limit"
	UpgradeNeededByStep = "needed_by_step"
)

// RuntimeNewest is the newest supported line ("26.x") and its security end.
type RuntimeNewest struct {
	Line string `json:"line"`
	End  string `json:"end"`
}

// RuntimeProjection is the projected assessment of one line. Status is compatible (nothing
// changes), conditional (changes hold only after the runtime move, or need regeneration),
// blocked (the project's own Requires-Python excludes the line) or unknown (no recommendation
// could be judged on the line: every outcome is unknown and nothing blocks). Every list is in a
// stable order and never nil.
type RuntimeProjection struct {
	Line         string                   `json:"line"`
	Tested       ProjectionTested         `json:"tested"`
	Status       string                   `json:"status"`
	Changes      []ProjectionChange       `json:"changes"`
	Blockers     []ProjectionBlocker      `json:"blockers"`
	Edges        []ProjectionEdge         `json:"edges"`
	Regeneration []ProjectionRegeneration `json:"regeneration"`
	Limits       []string                 `json:"limits"`
}

// ProjectionTested is the tested range: kind range and the releases of the line the project's
// Requires-Python admits, as a PEP 440 specifier with no invented patch.
type ProjectionTested struct {
	Kind     string `json:"kind"`
	Admitted string `json:"admitted"`
}

// ProjectionChange is a recommendation whose outcome on the projected line differs from its
// current outcome. Recommendation is the current recommendation's ID, so its advisory IDs stay
// the original ones. Newly reached copy evidence has its own ID and an absent current status.
// AdvisoryIDs holds those copies' original advisories, including for blocked or unknown outcomes.
type ProjectionChange struct {
	Recommendation string            `json:"recommendation"`
	Current        ProjectionOutcome `json:"current"`
	Projected      ProjectionOutcome `json:"projected"`
	AdvisoryIDs    []string          `json:"advisory_ids,omitempty"`
}

// ProjectionOutcome is a status, the target release and a reason. A projected status is
// conditional, blocked or unknown.
type ProjectionOutcome struct {
	Status string `json:"status"`
	Target string `json:"target,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// ProjectionBlocker is a Requires-Python that excludes the projected line: the project's
// (project_requires_python), the lock's (lock_requires_python), a locked release's
// (locked_release_requires_python) or a candidate target's (candidate_requires_python).
type ProjectionBlocker struct {
	Kind     string `json:"kind"`
	Package  string `json:"package,omitempty"`
	Version  string `json:"version,omitempty"`
	File     string `json:"file"`
	Requires string `json:"requires"`
}

// ProjectionEdge is a marker-conditioned dependency edge whose state changes on the projected
// line: activated, removed, or unknown when its marker cannot be decided there. Locked says
// whether the dependency has a locked release; Affected whether that release is an affected
// copy, whose finding stays.
type ProjectionEdge struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Marker   string `json:"marker"`
	Change   string `json:"change"`
	Locked   bool   `json:"locked"`
	Affected bool   `json:"affected"`
	Group    string `json:"group,omitempty"`
}

// ProjectionRegeneration is an input file the projected line requires regenerating, and why:
// lock_requires_python_excludes, marker_edges_changed or new_dependency_unlocked.
type ProjectionRegeneration struct {
	File   string `json:"file"`
	Reason string `json:"reason"`
}

// RuntimeImpact is a locked package, the project manifest or its platform pin whose declared
// runtime range excludes a line: the recommended line, or the current one. Line is the line key
// it was evaluated on; Reason is requires_newer when every release the range admits is newer
// than that line, requires_newer_patch when the range admits the current line only from a later
// patch than the bound value, else excludes_line.
type RuntimeImpact struct {
	Package  string `json:"package"`
	Version  string `json:"version"`
	Location string `json:"location"`
	Requires string `json:"requires"`
	Line     string `json:"line,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

// MoveImpact returns the impact rows of the move target: the rows on the evaluated line when the
// evaluation moved, and rows saved before impact carried a line. Rows on the current line are left
// out.
func (r *RuntimeBaseline) MoveImpact() []RuntimeImpact {
	line, moved := strings.CutSuffix(r.Evaluated, ".x")
	var rows []RuntimeImpact
	for _, row := range r.Impact {
		if row.Line == "" || moved && row.Line == line {
			rows = append(rows, row)
		}
	}
	return rows
}

// RuntimeConflict is a lifecycle summary row of the project whose single-valued declarations
// normalize to different lines: its environment, declaration IDs and lines.
type RuntimeConflict struct {
	Environment  string   `json:"environment"`
	Declarations []string `json:"declarations"`
	Lines        []string `json:"lines"`
}

// RuntimeObserved is a measured release of the project's runtime (--runtime-evidence or the
// --php-runtime-evidence alias) and its line's status at the assessment instant.
type RuntimeObserved struct {
	Environment  string `json:"environment"`
	Version      string `json:"version"`
	Line         string `json:"line"`
	Status       string `json:"status"`
	End          string `json:"end,omitempty"`
	EndPrecision string `json:"end_precision,omitempty"`
}

// CandidateAssessment describes the searched actions for an affected copy.
type CandidateAssessment struct {
	Location string            `json:"location"`
	Record   RecordKey         `json:"record"`
	Status   string            `json:"status"`
	Reason   string            `json:"reason,omitempty"`
	Results  []CandidateResult `json:"results"`
	GapIDs   []string          `json:"gap_ids,omitempty"`
}

// CandidateResult keeps an action, change size, and assessment status independent.
type CandidateResult struct {
	Action       string            `json:"action,omitempty"`
	Package      string            `json:"package"`
	Location     string            `json:"location"`
	Current      string            `json:"current"`
	Target       string            `json:"target,omitempty"`
	ChangeSize   string            `json:"change_size,omitempty"`
	Status       string            `json:"status"`
	Reason       string            `json:"reason,omitempty"`
	Basis        string            `json:"basis,omitempty"`
	Declared     bool              `json:"application_declared"`
	ManifestEdit *bool             `json:"manifest_edit,omitempty"`
	MinimumKnown bool              `json:"minimum_known"`
	Engines      map[string]string `json:"engines,omitempty"`
	Peers        map[string]string `json:"peers,omitempty"`
	// Ledger is filled by the evaluator; the bundle writer moves it to the evaluation trace.
	Ledger []CandidateEntry `json:"ledger,omitempty"`
}

// CandidateEntry records the evidence outcome for one release in search order.
type CandidateEntry struct {
	Version   string                `json:"version"`
	Result    string                `json:"result"`
	Reason    string                `json:"reason,omitempty"`
	Basis     string                `json:"basis,omitempty"`
	Integrity string                `json:"integrity,omitempty"`
	Edges     []CandidateEdgeResult `json:"edges,omitempty"`
}

// CandidateEdgeResult preserves outcomes when selecting edges differ.
type CandidateEdgeResult struct {
	Edge   Edge   `json:"edge"`
	Result string `json:"result"`
	Reason string `json:"reason,omitempty"`
}

// CandidateCopy identifies a record's exact locked installation in group coverage.
type CandidateCopy struct {
	Location string    `json:"location"`
	Record   RecordKey `json:"record"`
}

// CandidateGroup combines copies with conclusive evidence for a single concrete change.
type CandidateGroup struct {
	ID           string          `json:"id"`
	Action       string          `json:"action"`
	Package      string          `json:"package"`
	Location     string          `json:"location"`
	Current      string          `json:"current"`
	Target       string          `json:"target"`
	ChangeSize   string          `json:"change_size"`
	Scope        string          `json:"scope"`
	Basis        string          `json:"basis"`
	Declared     bool            `json:"application_declared"`
	ManifestEdit *bool           `json:"manifest_edit,omitempty"`
	Covered      []CandidateCopy `json:"covered"`
	Uncovered    []CandidateCopy `json:"uncovered"`
}

// CompleteRelease and TerminalRelease expose the evaluator's release predicates, so saved
// evidence can be checked to give the evaluator the same answers after a round trip.
func CompleteRelease(release Release) bool { return completeRelease(release) }

// TerminalRelease reports whether a release is known to select no further packages.
func TerminalRelease(release Release) bool { return terminalRelease(release) }
