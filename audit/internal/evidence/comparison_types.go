package evidence

import (
	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Identifiers of the comparison evidence document and the rule set that builds it.
const (
	ComparisonSchema    = "zazzles.audit.comparison-evidence/v1"
	ComparisonAlgorithm = "audit-comparison-evidence-1"
)

// Comparison roles: a pair has one comparison; a chain has three, each computed on its own.
const (
	RolePair       = "pair"
	RoleParentStep = "parent_step"
	RoleImmediate  = "immediate"
	RoleFullStack  = "full_stack"
)

// ComparisonSide is what the builder reads about one compared bundle beyond the comparator's
// own view of it.
type ComparisonSide struct {
	// Evidence is the side's run evidence (18A), nil when it cannot be built.
	Evidence *Evidence
	Findings model.Findings
	// Candidates are the side's saved remediation facts; nil without them.
	Candidates []facts.ProjectCandidates
}

// ComparisonInput is one comparison the existing comparator computed, and both sides' files.
type ComparisonInput struct {
	Role   string
	Pair   *compare.Pair
	Delta  *compare.Delta
	Result *compare.Result
	Before ComparisonSide
	After  ComparisonSide
}

// ComparisonEvidence is the comparison evidence document.
type ComparisonEvidence struct {
	Schema      string           `json:"schema"`
	Kind        string           `json:"kind"`
	Algorithm   string           `json:"algorithm"`
	Comparisons []ComparisonView `json:"comparisons"`
	Complete    bool             `json:"complete"`
	Limits      []string         `json:"limits"`
}

// ComparisonView is one comparison: a pair, or one role of a chain.
type ComparisonView struct {
	Role          string          `json:"role"`
	ComparisonID  string          `json:"comparison_id"`
	Status        string          `json:"status"`
	StatusReasons []string        `json:"status_reasons"`
	Binding       compare.Binding `json:"binding"`
	Sides         Sides           `json:"sides"`
	GraphDelta    []ProjectDelta  `json:"graph_delta"`
	// MovementCounts are the comparator's own movement tallies, counted per package name.
	MovementCounts     compare.MovementCounts `json:"movement_counts"`
	MovementCountsUnit string                 `json:"movement_counts_unit"`
	Associations       Associations           `json:"associations"`
	BasisCounts        BasisCounts            `json:"basis_counts"`
	Units              []UnitResult           `json:"units"`
	// UnitsOmitted counts units beyond the unit cap; UnitsCut units removed to fit the size cap.
	UnitsOmitted          int                 `json:"units_omitted"`
	UnitsCut              int                 `json:"units_cut"`
	Inconclusive          []InconclusiveGroup `json:"inconclusive"`
	InconclusiveRowsTotal int                 `json:"inconclusive_rows_total"`
	SourceDisagreement    SourceDisagreement  `json:"source_disagreement"`
	Claim                 ClearanceClaim      `json:"clearance_claim"`
	Needs                 []Need              `json:"evidence_needs"`
	Tracking              Tracking            `json:"tracking"`
}

// Sides holds both compared sides.
type Sides struct {
	Before SideView `json:"before"`
	After  SideView `json:"after"`
}

// SideView is one compared bundle: its identity, locks, receipts and run evidence.
type SideView struct {
	SideID             string         `json:"side_id"`
	TargetRevision     *string        `json:"target_revision"`
	BaselineRevision   *string        `json:"baseline_revision"`
	LineagePresent     bool           `json:"lineage_present"`
	GeneratedAt        string         `json:"generated_at"`
	FeedFixture        *FeedFixture   `json:"feed_fixture"`
	Locks              []LockView     `json:"locks"`
	Receipts           []Receipt      `json:"receipts"`
	Scopes             *Scopes        `json:"scopes"`
	ExcludedLocks      []ExcludedLock `json:"excluded_locks"`
	SourcesByState     map[string]int `json:"sources_by_state"`
	OpenQualifications []string       `json:"open_qualifications"`
	// EvidenceReason says why the run evidence fields are null or empty; null when built.
	EvidenceReason *string `json:"evidence_reason"`
}

// FeedFixture is the frozen feed fixture a side's saved capture names.
type FeedFixture struct {
	Fixture  string `json:"fixture"`
	SHA256   string `json:"sha256"`
	Observed bool   `json:"observed"`
}

// LockView is one project's saved lock.
type LockView struct {
	Project   string `json:"project"`
	Ecosystem string `json:"ecosystem"`
	Path      string `json:"path"`
	SHA256    string `json:"sha256"`
}

// Receipt is one project × pass scope detector response, never merged with another.
type Receipt struct {
	Project        string  `json:"project"`
	Scope          string  `json:"scope"`
	ResponseSHA256 *string `json:"response_sha256"`
}

// ProjectDelta is one project's graph delta in two labelled tables.
type ProjectDelta struct {
	Project             string         `json:"project"`
	AdvisoryUnits       *AdvisoryUnits `json:"advisory_units"`
	AdvisoryUnitsReason *string        `json:"advisory_units_reason"`
	WholeLock           *WholeLock     `json:"whole_lock"`
	WholeLockReason     *string        `json:"whole_lock_reason"`
}

// AdvisoryUnits counts the comparator's unit correspondences: lineage evidence.
type AdvisoryUnits struct {
	Basis      string              `json:"basis"`
	Precision  string              `json:"precision"`
	Categories map[string]Category `json:"categories"`
}

// WholeLock counts every locked package by placement: movement only, never lineage.
type WholeLock struct {
	Basis      string              `json:"basis"`
	Categories map[string]Category `json:"categories"`
}

// Category is one delta category's count with up to eight example keys.
type Category struct {
	Count    int      `json:"count"`
	Examples []string `json:"examples"`
}

// Associations holds the comparator's advisory transition tallies, whole and selected.
type Associations struct {
	Basis          string               `json:"basis"`
	Whole          compare.Transitions  `json:"whole"`
	Selected       *compare.Transitions `json:"selected"`
	SelectedReason *string              `json:"selected_reason"`
}

// BasisCounts counts cleared rows by clearing basis.
type BasisCounts struct {
	Basis  string         `json:"basis"`
	Counts map[string]int `json:"counts"`
}

// UnitResult is the result for one baseline-affected unit.
type UnitResult struct {
	Project            string         `json:"project"`
	BeforeUnit         UnitRef        `json:"before_unit"`
	AfterUnits         []UnitRef      `json:"after_units"`
	MatchBasis         *string        `json:"match_basis"`
	UnitResult         string         `json:"unit_result"`
	Advisories         []UnitAdvisory `json:"advisories"`
	RuntimeFloor       *RuntimeFloor  `json:"runtime_floor"`
	RuntimeFloorReason *string        `json:"runtime_floor_reason"`
}

// UnitRef names one installed copy or record.
type UnitRef struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Version  string  `json:"version"`
	Location *string `json:"location"`
	Scope    string  `json:"scope"`
}

// UnitAdvisory is one advisory of a unit, or of its successor, with the row that decided it.
type UnitAdvisory struct {
	ID            string   `json:"id"`
	Key           string   `json:"key"`
	Aliases       []string `json:"aliases"`
	Outcome       string   `json:"outcome"`
	Basis         *string  `json:"basis"`
	RowID         string   `json:"row_id"`
	SuccessorOnly bool     `json:"successor_only"`
}

// RuntimeFloor is the runtime a remaining fix would raise, beside the declared and observed
// runtimes; Audit never infers compatibility.
type RuntimeFloor struct {
	Controller       string            `json:"controller"`
	CandidateTarget  string            `json:"candidate_target"`
	CandidateEngines map[string]string `json:"candidate_engines"`
	DeclaredRuntime  *DeclaredRuntime  `json:"declared_runtime"`
	ObservedRuntime  *string           `json:"observed_runtime"`
	Compatibility    string            `json:"compatibility"`
}

// DeclaredRuntime is the runtime the project declares and where it was read.
type DeclaredRuntime struct {
	Runtime string `json:"runtime"`
	Value   string `json:"value"`
	Source  string `json:"source"`
}

// InconclusiveGroup is the inconclusive rows of one mapped reason and the evidence that
// would resolve them.
type InconclusiveGroup struct {
	Reason         string   `json:"reason"`
	Count          int      `json:"count"`
	NonAdditive    bool     `json:"non_additive"`
	RowIDs         []string `json:"row_ids"`
	RowIDsOmitted  int      `json:"row_ids_omitted"`
	EvidenceNeeded string   `json:"evidence_needed"`
	NextStep       string   `json:"next_step"`
}

// SourceDisagreement lists the claims that differ between the sides over identical locks.
type SourceDisagreement struct {
	IdenticalLockProjects []string        `json:"identical_lock_projects"`
	Rows                  []SameLockRow   `json:"rows"`
	RowsCut               int             `json:"rows_cut"`
	SourcesDiffer         []SourcesDiffer `json:"sources_differ"`
	Recovery              *Recovery       `json:"recovery"`
	// LinkedDisagreements are the after side's run-evidence disagreement IDs.
	LinkedDisagreements []string `json:"linked_disagreements"`
}

// SameLockRow is one copy or record × advisory whose affected claim differs over one lock.
type SameLockRow struct {
	Project     string  `json:"project"`
	Package     string  `json:"package"`
	Version     string  `json:"version"`
	Unit        string  `json:"unit"`
	Advisory    string  `json:"advisory"`
	BeforeClaim string  `json:"before_claim"`
	AfterClaim  string  `json:"after_claim"`
	RowID       *string `json:"row_id"`
	Reason      string  `json:"reason"`
}

// SourcesDiffer sets the two sides' detector versions, feeds and receipts side by side.
type SourcesDiffer struct {
	Project string      `json:"project"`
	Before  SourceFacts `json:"before"`
	After   SourceFacts `json:"after"`
}

// SourceFacts is one side's detector versions, feeds and receipts for a project.
type SourceFacts struct {
	DetectorVersions []string  `json:"detector_versions"`
	Feeds            []Feed    `json:"feeds"`
	Receipts         []Receipt `json:"receipts"`
}

// Recovery is how differing claims over one lock can be settled.
type Recovery struct {
	Value string       `json:"value"`
	Sides []FrozenSide `json:"sides"`
}

// FrozenSide names a side whose saved capture names a frozen feed fixture.
type FrozenSide struct {
	Side          string `json:"side"`
	Fixture       string `json:"fixture"`
	FixtureSHA256 string `json:"fixture_sha256"`
}

// ClearanceClaim is the strongest claim the comparison's evidence supports for its scope.
type ClearanceClaim struct {
	Value     string   `json:"value"`
	Scope     string   `json:"scope"`
	Reasons   []string `json:"reasons"`
	Statement *string  `json:"statement"`
}

// Tracking is the per-advisory and per-library remediation status (Audit 18B §4.10). It
// groups the comparator's advisory rows, whole-scope, and decides no outcome.
type Tracking struct {
	Advisories []AdvisoryTrack `json:"advisories"`
	// AdvisoriesCut and LibrariesCut count entries removed to fit the size cap.
	AdvisoriesCut int            `json:"advisories_cut"`
	Libraries     []LibraryTrack `json:"libraries"`
	LibrariesCut  int            `json:"libraries_cut"`
	// AliasesEnriched says which sides carry enrichment aliases; a lookup by CVE needs both.
	AliasesEnriched AliasSides `json:"aliases_enriched"`
}

// AliasSides says, per side, whether its findings carry enriched advisory details.
type AliasSides struct {
	Before bool `json:"before"`
	After  bool `json:"after"`
}

// AdvisoryTrack is one project and advisory key's remediation status.
type AdvisoryTrack struct {
	Project   string `json:"project"`
	Key       string `json:"key"`
	Ecosystem string `json:"ecosystem"`
	Package   string `json:"package"`
	// IDs are both sides' tool IDs; Aliases the enrichment aliases, display and lookup only.
	IDs        []string `json:"ids"`
	Aliases    []string `json:"aliases"`
	BandBefore *string  `json:"band_before"`
	BandAfter  *string  `json:"band_after"`
	// ScopeBefore and ScopeAfter are each side's audited scope, all or prod: a copy outside a
	// prod run was not audited, which the unknown unit counts show.
	ScopeBefore        string              `json:"scope_before"`
	ScopeAfter         string              `json:"scope_after"`
	UnitsBasis         string              `json:"units_basis"`
	UnitsBefore        int                 `json:"units_before"`
	UnitsAfter         int                 `json:"units_after"`
	UnitsUnknownBefore int                 `json:"units_unknown_before"`
	UnitsUnknownAfter  int                 `json:"units_unknown_after"`
	OutcomesBasis      string              `json:"outcomes_basis"`
	Outcomes           compare.Transitions `json:"outcomes"`
	RowsTotal          int                 `json:"rows_total"`
	BasisCounts        map[string]int      `json:"basis_counts"`
	Status             string              `json:"status"`
	Strength           *string             `json:"strength"`
	Reasons            []string            `json:"reasons"`
	RowIDs             []string            `json:"row_ids"`
	RowIDsOmitted      int                 `json:"row_ids_omitted"`
}

// LibraryTrack is one project and package's remediation status.
type LibraryTrack struct {
	Project            string            `json:"project"`
	Ecosystem          string            `json:"ecosystem"`
	Package            string            `json:"package"`
	VersionsBefore     []string          `json:"versions_before"`
	VersionsAfter      []string          `json:"versions_after"`
	UnitsBasis         string            `json:"units_basis"`
	UnitsBefore        int               `json:"units_before"`
	UnitsAfter         int               `json:"units_after"`
	UnitsUnknownBefore int               `json:"units_unknown_before"`
	UnitsUnknownAfter  int               `json:"units_unknown_after"`
	Advisories         []LibraryAdvisory `json:"advisories"`
	Status             string            `json:"status"`
	Strength           *string           `json:"strength"`
}

// LibraryAdvisory is one advisory entry of a library.
type LibraryAdvisory struct {
	Key      string  `json:"key"`
	Status   string  `json:"status"`
	Strength *string `json:"strength"`
}

// TrackingLookup is the answer to --advisory or --library: the matching tracking entries of
// each comparison, computed from uncut data.
type TrackingLookup struct {
	Schema        string               `json:"schema"`
	Kind          string               `json:"kind"`
	Algorithm     string               `json:"algorithm"`
	Query         TrackingQuery        `json:"query"`
	AliasCoverage string               `json:"alias_coverage"`
	Comparisons   []TrackingComparison `json:"comparisons"`
}

// TrackingQuery echoes the query: an advisory ID, or a library name and optional ecosystem.
type TrackingQuery struct {
	Advisory  *string `json:"advisory"`
	Library   *string `json:"library"`
	Ecosystem *string `json:"ecosystem"`
}

// TrackingComparison is one comparison's matches; a chain reports every role separately.
type TrackingComparison struct {
	Role         string          `json:"role"`
	ComparisonID string          `json:"comparison_id"`
	Status       string          `json:"status"`
	Binding      compare.Binding `json:"binding"`
	Claim        ClearanceClaim  `json:"clearance_claim"`
	Advisories   []AdvisoryMatch `json:"advisories"`
	Libraries    []LibraryTrack  `json:"libraries"`
	// Units are the per-unit results that hold a matched advisory.
	Units []UnitResult `json:"units"`
	// Rows list the rows of matched advisories that are new, which have no baseline unit.
	Rows []TrackedRows `json:"rows"`
}

// AdvisoryMatch is a matched advisory entry and how it matched: id, alias or library.
type AdvisoryMatch struct {
	AdvisoryTrack
	MatchedBy string `json:"matched_by"`
}

// TrackedRows are the detail rows of one new advisory, retrievable with --row.
type TrackedRows struct {
	Project       string   `json:"project"`
	Key           string   `json:"key"`
	RowIDs        []string `json:"row_ids"`
	RowIDsOmitted int      `json:"row_ids_omitted"`
}
