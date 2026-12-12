// Package evidence builds a bundle's run evidence companion, evidence.json: exposure by labelled
// unit and scope, installed locations and source states, derived from the validated bundle by
// fixed rules alone.
package evidence

import (
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Identifiers of the evidence document and the rule set that builds it.
const (
	Schema    = "zazzles.audit.evidence/v1"
	Algorithm = "audit-evidence-1"
	// FileLimit is the largest evidence.json the builder writes; sections are cut to fit it.
	FileLimit = 2 << 20
)

// Input is the validated bundle; Build reads nothing else.
type Input struct {
	Findings       model.Findings
	FindingsSHA256 string
	// RemediationSHA256 is the companion's digest, "" without a companion.
	RemediationSHA256 string
	// Copies holds the companion's projects in findings order; nil without a companion.
	Copies []facts.ProjectCopies
	// Run is raw/run.json's view, nil for a bundle without one.
	Run *Run
	// RawPass reads a project's saved detector pass of one scope.
	RawPass func(project int, scope string) ([]byte, error)
	// Graph reads a project's saved lockfile graph; nil when it is unavailable.
	Graph func(project int) *facts.Graph
	// RawLock reads a project's saved lockfile, whose declared specs classify the edges the
	// graph cannot check; nil leaves them unclassified.
	RawLock func(project int) ([]byte, error)
	// Overrides names the packages a captured manifest override pins in a project, and false
	// when the bundle holds no declarations file for it.
	Overrides func(project int) ([]string, bool)
	// Policy is an ecosystem's version policy; nil builds neither disagreements nor lock
	// consistency.
	Policy func(ecosystem string) facts.VersionPolicy
	// Project restricts every section to one project directory; "" keeps every project.
	Project string
}

// Run is the part of raw/run.json the builder reads.
type Run struct {
	Mode    string
	Cache   *model.RunCache
	Capture *Capture
	// Projects is index-aligned with the findings projects.
	Projects []RunProject
}

// RunProject is one project's saved detector passes.
type RunProject struct {
	Passes []Pass
	// PerInput marks a project audited once per input file (Python), whose responses have no
	// single digest per pass scope.
	PerInput bool
}

// Pass is one saved detector pass.
type Pass struct {
	Scope  string
	Exit   int
	Reason string
	SHA256 string
}

// Capture is what a saved comparison capture says about the run's inputs and feed.
type Capture struct {
	InputsStable      bool
	FeedFixtureSHA256 string
}

// Evidence is the evidence.json document.
type Evidence struct {
	Schema        string         `json:"schema"`
	Kind          string         `json:"kind"`
	Algorithm     string         `json:"algorithm"`
	Bundle        Bundle         `json:"bundle"`
	Complete      bool           `json:"complete"`
	Limits        []string       `json:"limits"`
	Exposure      Exposure       `json:"exposure"`
	Locations     Locations      `json:"locations"`
	Sources       []SourceRow    `json:"sources"`
	Disagreements []Disagreement `json:"disagreements"`
	// DisagreementsCut counts rows removed to fit the file cap.
	DisagreementsCut int    `json:"disagreements_cut"`
	Graph            Graph  `json:"graph"`
	Needs            []Need `json:"evidence_needs"`
}

// Bundle identifies the bundle the evidence was built from.
type Bundle struct {
	TargetRevision    *string `json:"target_revision"`
	GeneratedAt       string  `json:"generated_at"`
	Mode              *string `json:"mode"`
	AuditVersion      string  `json:"audit_version"`
	FindingsSHA256    string  `json:"findings_sha256"`
	RemediationSHA256 *string `json:"remediation_sha256"`
}

// Exposure holds the counts by unit and scope, never added across units.
type Exposure struct {
	Units                []UnitDefinition `json:"units"`
	AssociationPrecision []Precision      `json:"association_precision"`
	Scopes               Scopes           `json:"scopes"`
	Native               []Native         `json:"native"`
	Overlap              []Overlap        `json:"overlap"`
	NotCovered           []NotCovered     `json:"not_covered"`
	ExcludedLocks        []ExcludedLock   `json:"excluded_locks"`
}

// UnitDefinition names a counting unit and what it counts.
type UnitDefinition struct {
	Unit       string `json:"unit"`
	Definition string `json:"definition"`
}

// Precision labels a project's advisory associations: copy or record.
type Precision struct {
	Project   string `json:"project"`
	Precision string `json:"precision"`
}

// Scopes holds one set of counts per scope.
type Scopes struct {
	All     ScopeCounts `json:"all"`
	Prod    ScopeCounts `json:"prod"`
	Dev     ScopeCounts `json:"dev"`
	Unknown ScopeCounts `json:"unknown"`
}

// ScopeCounts holds one count per unit, the native unit excepted.
type ScopeCounts struct {
	AffectedCopies       Count `json:"affected_copies"`
	AdvisoryAssociations Count `json:"advisory_associations"`
	AffectedRecords      Count `json:"affected_records"`
	DistinctAdvisories   Count `json:"distinct_advisories"`
}

// Count is a measured value, or null with the reason a covered project cannot supply it.
type Count struct {
	Value           *int    `json:"value"`
	Reason          *string `json:"reason"`
	ProjectsCovered int     `json:"projects_covered"`
	ProjectsTotal   int     `json:"projects_total"`
}

// Native is the native tool's own printed total for one project.
type Native struct {
	Project        string          `json:"project"`
	Tool           string          `json:"tool"`
	ToolVersion    *string         `json:"tool_version"`
	PassScope      *string         `json:"pass_scope"`
	Unit           *string         `json:"unit"`
	Value          *int            `json:"value"`
	Reason         *string         `json:"reason"`
	Reconciliation *Reconciliation `json:"reconciliation"`
}

// Reconciliation splits npm's entries into those carrying an advisory and those derived from a
// dependency.
type Reconciliation struct {
	AdvisoryEntries int `json:"advisory_entries"`
	DerivedEntries  int `json:"derived_entries"`
}

// Overlap is one non-additive fact relating units.
type Overlap struct {
	Fact   string   `json:"fact"`
	Units  []string `json:"units"`
	Value  *int     `json:"value"`
	Reason *string  `json:"reason"`
}

// NotCovered names a project a count does not cover, and why.
type NotCovered struct {
	Project string `json:"project"`
	Reason  string `json:"reason"`
}

// ExcludedLock is a workspace member lockfile discovery did not audit.
type ExcludedLock struct {
	Owner         string  `json:"owner"`
	Member        string  `json:"member"`
	Path          string  `json:"path"`
	Size          *int64  `json:"size"`
	SHA256        *string `json:"sha256"`
	Reason        string  `json:"reason"`
	DeploymentGap string  `json:"deployment_gap"`
	NextStep      string  `json:"next_step"`
}

// Locations lists affected and unknown-status copies.
type Locations struct {
	Rows []Location `json:"rows"`
	// Omitted counts rows beyond the row cap; Cut counts rows removed to fit the file cap.
	Omitted int `json:"locations_omitted"`
	Cut     int `json:"cut"`
}

// Location is one installed copy with its roots, parents and advisories.
type Location struct {
	Copy         *string  `json:"copy"`
	Project      string   `json:"project"`
	Package      string   `json:"package"`
	Version      *string  `json:"version"`
	Scope        string   `json:"scope"`
	Status       string   `json:"status"`
	Roots        []Root   `json:"roots"`
	RootsTotal   int      `json:"roots_total"`
	Parents      []Parent `json:"parents"`
	ParentsTotal int      `json:"parents_total"`
	Advisories   []string `json:"advisories"`
	Origin       string   `json:"origin"`
}

// Root is a manifest declaration that starts one of a copy's paths.
type Root struct {
	Manifest string  `json:"manifest"`
	Name     string  `json:"name"`
	Range    *string `json:"range"`
}

// Parent is a package, or a manifest, that declares the copy.
type Parent struct {
	Name    string  `json:"name"`
	Version *string `json:"version"`
	Range   *string `json:"range"`
}

// SourceRow is one project × pass scope × source.
type SourceRow struct {
	Project             string    `json:"project"`
	Scope               string    `json:"scope"`
	Source              string    `json:"source"`
	Role                string    `json:"role"`
	State               string    `json:"state"`
	Reason              *string   `json:"reason"`
	ToolVersion         *string   `json:"tool_version"`
	Acquired            *Acquired `json:"acquired"`
	Feed                Feed      `json:"feed"`
	ResponseSHA256      *string   `json:"response_sha256"`
	ResponseGranularity *string   `json:"response_granularity"`
	Gaps                []string  `json:"gaps"`
	NextStep            *string   `json:"next_step"`
}

// Acquired bounds when a source's data was acquired.
type Acquired struct {
	From  *string `json:"from"`
	To    string  `json:"to"`
	Basis string  `json:"basis"`
}

// Feed names the advisory feed behind a source and its snapshot, when one is evidenced.
type Feed struct {
	Identity       string  `json:"identity"`
	Snapshot       *string `json:"snapshot"`
	SnapshotReason *string `json:"snapshot_reason"`
}

// Disagreement is an installed tuple, a copy or a record, where saved sources do not support
// one claim.
type Disagreement struct {
	ID         string  `json:"id"`
	Project    string  `json:"project"`
	Package    string  `json:"package"`
	Version    *string `json:"version"`
	Copy       *string `json:"copy"`
	Claims     []Claim `json:"claims"`
	AliasBasis string  `json:"alias_basis"`
	Reason     string  `json:"reason"`
	State      string  `json:"state"`
	NextStep   string  `json:"next_step"`
}

// Claim is one source's claim about a tuple.
type Claim struct {
	Source     string   `json:"source"`
	Advisory   string   `json:"advisory"`
	Aliases    []string `json:"aliases"`
	Range      *string  `json:"range"`
	RangeState string   `json:"range_state"`
	Claim      string   `json:"claim"`
}

// Graph holds lock-consistency results.
type Graph struct {
	InconsistentEdges []InconsistentEdge `json:"inconsistent_edges"`
	UncheckedEdges    map[string]int     `json:"unchecked_edges"`
	Gaps              map[string]int     `json:"gaps"`
	// Cut counts inconsistent edges removed to fit the file cap.
	Cut int `json:"cut"`
}

// InconsistentEdge is a lock edge whose resolution contradicts its declaration.
type InconsistentEdge struct {
	Project         string  `json:"project"`
	From            string  `json:"from"`
	Name            string  `json:"name"`
	Range           string  `json:"range"`
	ResolvedVersion *string `json:"resolved_version"`
	Reason          string  `json:"reason"`
}

// Need is evidence Audit does not observe.
type Need struct {
	Need   string `json:"need"`
	Status string `json:"status"`
	Owner  string `json:"owner"`
	Reason string `json:"reason"`
}
