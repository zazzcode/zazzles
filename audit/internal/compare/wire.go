package compare

// Row kinds and advisory outcomes of the v1 detail stream.
const (
	KindSummary  = "summary"
	KindAdvisory = "advisory"
	KindMovement = "movement"
	KindScope    = "scope"
	KindPolicy   = "policy"
	KindSource   = "source"
	KindCoverage = "coverage"

	OutcomeCleared      = "cleared"
	OutcomeRemaining    = "remaining"
	OutcomeNew          = "new"
	OutcomeInconclusive = "inconclusive"

	PrecisionCopy         = "copy"
	PrecisionRecord       = "record"
	PrecisionInconclusive = "inconclusive"

	AssocObjective    = "objective"
	AssocCollateral   = "collateral"
	AssocUnknown      = "unknown"
	AssocDescriptive  = "descriptive"
	AssocUnattributed = "unattributed"
)

// Summary is the header record: the compact default output and the first JSONL line.
type Summary struct {
	Schema          string           `json:"schema"`
	Kind            string           `json:"kind"`
	Algorithm       string           `json:"algorithm"`
	BeforeID        string           `json:"before_id"`
	AfterID         string           `json:"after_id"`
	ObjectiveID     *string          `json:"objective_id"`
	ComparisonID    string           `json:"comparison_id"`
	Status          string           `json:"status"`
	StatusReasons   []string         `json:"status_reasons"`
	Binding         Binding          `json:"binding"`
	ObjectiveResult *ObjectiveResult `json:"objective_result"`
	Counts          Counts           `json:"counts"`
	Coverage        []Coverage       `json:"coverage"`
	MovementCounts  MovementCounts   `json:"movement_counts"`
	ExampleRowIDs   Examples         `json:"example_row_ids"`
	Projects        []ProjectSummary `json:"projects"`
	// ProjectsOmitted counts per-project entries dropped to keep the summary within its cap.
	ProjectsOmitted int    `json:"projects_omitted"`
	DetailCount     int    `json:"detail_count"`
	DetailSHA256    string `json:"detail_sha256"`
}

// Binding says whether the two sides were proved to describe one project lineage.
type Binding struct {
	Status           string   `json:"status"`
	Reasons          []string `json:"reasons"`
	BeforeProvenance string   `json:"before_provenance"`
	AfterProvenance  string   `json:"after_provenance"`
	BeforeDowngrades []string `json:"before_downgrades"`
	AfterDowngrades  []string `json:"after_downgrades"`
}

// ObjectiveResult is the verdict for a supplied objective in the compared state.
type ObjectiveResult struct {
	Kind        string         `json:"kind"`
	Result      string         `json:"result"`
	Reasons     []string       `json:"reasons"`
	Targets     []TargetResult `json:"targets"`
	Regressions int            `json:"regressions"`
	Collateral  int            `json:"collateral"`
}

// TargetResult maps a bounded target to its outcome and row.
type TargetResult struct {
	Key     string `json:"key"`
	Outcome string `json:"outcome"`
	RowID   string `json:"row_id"`
}

// Counts reconciles both sides to distinct units; copy and record totals are never added.
type Counts struct {
	Copy        UnitCounts      `json:"copy"`
	Record      UnitCounts      `json:"record"`
	Transitions TransitionPair  `json:"advisory_transitions"`
	ByEcosystem []KeyedTally    `json:"by_ecosystem"`
	ByBand      []KeyedTransits `json:"by_band"`
}

// UnitCounts holds whole-scope and selected tallies; a nil tally is unknown, with a reason.
type UnitCounts struct {
	Whole          *Tally `json:"whole"`
	WholeReason    string `json:"whole_reason,omitempty"`
	Selected       *Tally `json:"selected"`
	SelectedReason string `json:"selected_reason,omitempty"`
}

// Tally counts distinct units. Before: BeforeAffected = Cleared + Remaining + Inconclusive.
// After: AfterAffected = Survivors + New + UnresolvedAfter.
type Tally struct {
	BeforeAffected  int `json:"before_affected"`
	AfterAffected   int `json:"after_affected"`
	BeforeUnknown   int `json:"before_unknown"`
	AfterUnknown    int `json:"after_unknown"`
	Cleared         int `json:"cleared"`
	Remaining       int `json:"remaining"`
	Inconclusive    int `json:"inconclusive"`
	Survivors       int `json:"survivors"`
	New             int `json:"new"`
	UnresolvedAfter int `json:"unresolved_after"`
	AmbiguousBefore int `json:"ambiguous_before"`
	AmbiguousAfter  int `json:"ambiguous_after"`
}

// TransitionPair counts advisory transitions whole and selected.
type TransitionPair struct {
	Whole    Transitions  `json:"whole"`
	Selected *Transitions `json:"selected"`
}

// Transitions counts advisory transition rows by outcome.
type Transitions struct {
	Cleared      int `json:"cleared"`
	Remaining    int `json:"remaining"`
	New          int `json:"new"`
	Inconclusive int `json:"inconclusive"`
}

// KeyedTally is a whole-scope unit tally for one ecosystem and unit.
type KeyedTally struct {
	Key   string `json:"key"`
	Unit  string `json:"unit"`
	Tally Tally  `json:"tally"`
}

// KeyedTransits counts transitions for one severity band.
type KeyedTransits struct {
	Key         string      `json:"key"`
	Transitions Transitions `json:"transitions"`
}

// Coverage is the status of one evidence dimension of one project.
type Coverage struct {
	Project   string   `json:"project"`
	Dimension string   `json:"dimension"`
	Status    string   `json:"status"`
	Reasons   []string `json:"reasons"`
}

// MovementCounts counts inventory movement across every compared project.
type MovementCounts struct {
	PackagesAdded   int  `json:"packages_added"`
	PackagesRemoved int  `json:"packages_removed"`
	VersionsChanged int  `json:"versions_changed"`
	PlacementsMoved int  `json:"placements_moved"`
	EdgesAdded      *int `json:"edges_added"`
	EdgesRemoved    *int `json:"edges_removed"`
	ByteOnlyChanges int  `json:"byte_only_changes"`
	InputsChanged   int  `json:"inputs_changed"`
	Objective       int  `json:"objective"`
	Collateral      int  `json:"collateral"`
	Unattributed    int  `json:"unattributed"`
}

// Examples holds at most eight row IDs per category.
type Examples struct {
	Cleared      []string `json:"cleared"`
	Remaining    []string `json:"remaining"`
	New          []string `json:"new"`
	Inconclusive []string `json:"inconclusive"`
	Movement     []string `json:"movement"`
	Scope        []string `json:"scope"`
	Policy       []string `json:"policy"`
	Source       []string `json:"source"`
	Coverage     []string `json:"coverage"`
}

// ProjectSummary is one compared project's status line.
type ProjectSummary struct {
	Project string   `json:"project"`
	Status  string   `json:"status"`
	Reasons []string `json:"reasons"`
	Rows    int      `json:"rows"`
}

// Row is one detail record.
type Row struct {
	Schema        string       `json:"schema"`
	Kind          string       `json:"kind"`
	ID            string       `json:"id"`
	Project       RowProject   `json:"project"`
	Precision     string       `json:"precision"`
	Association   string       `json:"association"`
	ObjectiveKeys []string     `json:"objective_keys"`
	Outcome       string       `json:"outcome,omitempty"`
	MatchBasis    string       `json:"match_basis,omitempty"`
	Subject       string       `json:"subject"`
	Advisory      *RowAdvisory `json:"advisory,omitempty"`
	Before        RowSide      `json:"before"`
	After         RowSide      `json:"after"`
	Reasons       []string     `json:"reasons"`
	Refs          []Ref        `json:"refs"`
}

// RowProject names the project of a row.
type RowProject struct {
	Dir       string `json:"dir"`
	Ecosystem string `json:"ecosystem"`
}

// RowSide is one side of a row: its units, the advisory keys affecting them and, for policy
// and scope rows, the observed value.
type RowSide struct {
	Present  bool      `json:"present"`
	Units    []RowUnit `json:"units"`
	Affected []string  `json:"affected"`
	Value    string    `json:"value,omitempty"`
}

// RowUnit is one installed copy or record.
type RowUnit struct {
	ID             string   `json:"id"`
	Anchor         string   `json:"anchor,omitempty"`
	AnchorFallback bool     `json:"anchor_fallback,omitempty"`
	Location       string   `json:"location,omitempty"`
	Name           string   `json:"name"`
	Version        string   `json:"version"`
	Scope          string   `json:"scope"`
	Members        []string `json:"members"`
}

// RowAdvisory is the advisory of a transition with each side's facts.
type RowAdvisory struct {
	Key    string         `json:"key"`
	IDs    []string       `json:"ids"`
	Before *AdvisoryFacts `json:"before"`
	After  *AdvisoryFacts `json:"after"`
}

// AdvisoryFacts preserves one side's severity, band, predicate and source.
type AdvisoryFacts struct {
	IDs         []string `json:"ids"`
	Severity    string   `json:"severity"`
	Band        string   `json:"band"`
	Affected    string   `json:"affected"`
	FixVersions []string `json:"fix_versions"`
	Source      string   `json:"source"`
}

// Ref binds a row to one validated file of one side and a stable logical key within it.
type Ref struct {
	Side   string `json:"side"`
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
	Key    string `json:"key"`
}
