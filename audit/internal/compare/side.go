package compare

import (
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/parse/python"
)

// Side is one validated bundle as the CLI loads it. Every field comes from saved bundle bytes.
type Side struct {
	ID         string
	Provenance string
	// Downgrades lists legacy conditions that weaken this side's evidence, sorted.
	Downgrades []string
	Evidence   []Evidence
	RunSHA256  string

	AuditVersion        string
	Evaluator           int
	Scope               string
	FailOn              string
	EcosystemFilter     []string
	AdvisorySources     []string
	AdvisoryDetails     string
	MinReleaseAge       string
	DiscoveryIncomplete bool
	// DiscoveryUnlocated is set when the search for projects missed a part and the run does not
	// name which one, so any project may have it. Only a clear by a runtime step reads it.
	DiscoveryUnlocated bool
	Capture            *Capture
	// CaptureEvidence is the saved capture file's evidence, nil without a capture.
	CaptureEvidence *Evidence
	Projects        []Project
}

// Project is one audited project of a side.
type Project struct {
	Dir         string
	Ecosystem   string
	Status      string
	Reason      string
	Members     []string
	Tool        string
	ToolVersion string
	// Lock is the saved authoritative lockfile or pin snapshot; LockTarget its target path.
	Lock       *Evidence
	LockTarget string
	Passes     []Pass
	// ReleaseAge and Runtime are canonical encodings of the release-age policy and the
	// environment slice (Python markers, PHP platform); empty when not evidenced.
	ReleaseAge string
	Runtime    string
	// Graph is the complete saved lock graph; nil with GraphReason when unavailable.
	Graph       *facts.Graph
	GraphReason string
	// EdgesAvailable is false for flat pins without complete dependency metadata.
	EdgesAvailable bool
	Records        []Record
	Findings       Evidence
	// Pins lists every pin of the flat Python inputs, also one whose marker leaves it out.
	Pins []python.FlatEntry
	// Unaudited names each "package version" that this side installs and its audit tool left out.
	Unaudited []string
	// Provided lists package names another locked package replaces or provides (Composer).
	Provided []string
	// PublisherClear reports that this side checked the publisher of a package and that its
	// advisory with one of the IDs leaves the version clear. It is nil without such a check.
	PublisherClear func(name, version string, ids []string) bool
	// BranchCommits lists the commits of the packages locked on a branch, whose version stays the
	// same when the branch moves (Composer). Only the first step of a chain reads it.
	BranchCommits []string
}

// Pass is one native detector pass of a project.
type Pass struct {
	Scope  string
	Exit   int
	Reason string
	SHA256 string
}

// Record is one package-version record of a project with the advisories the side's detector
// reported for it.
type Record struct {
	Name       string
	Version    string
	Scope      string
	Advisories []Advisory
	// Index is the record's position in the project's findings, for evidence references.
	Index int
}

// Advisory is one advisory as reported on one side.
type Advisory struct {
	IDs      []string
	Severity string
	// Band is the band Audit itself reports for the advisory (its ordering band, from CVSS when
	// enrichment scored it); empty when Audit recorded none, and the tool severity is used.
	Band        string
	Affected    string
	FixVersions []string
	Source      string
	Title       string
	URL         string
}

// Context is the strict v1 declaration an operator supplies to audit run
// --comparison-context. It cannot carry counts, aliases, matches, success or coverage.
type Context struct {
	Schema           string          `json:"schema"`
	Kind             string          `json:"kind"`
	Lineage          string          `json:"lineage"`
	BaselineRevision string          `json:"baseline_revision"`
	ProjectRoots     []string        `json:"project_roots"`
	Resolver         ContextResolver `json:"resolver"`
	Runtime          []ContextTarget `json:"runtime"`
	EvidenceOrigin   ContextOrigin   `json:"evidence_origin"`
}

// ContextResolver names the resolver the operator expects.
type ContextResolver struct {
	Executable  string `json:"executable"`
	Version     string `json:"version,omitempty"`
	ImageDigest string `json:"image_digest,omitempty"`
}

// ContextTarget is one runtime/platform the operator declares.
type ContextTarget struct {
	Runtime  string `json:"runtime"`
	Platform string `json:"platform"`
}

// ContextOrigin names where advisory evidence came from, with any frozen feed fixture and the
// receipts a read-only fixture service gave for each request.
type ContextOrigin struct {
	Class          string `json:"class"`
	FeedFixture    string `json:"feed_fixture,omitempty"`
	FeedFixtureSHA string `json:"feed_fixture_sha256,omitempty"`
	// FeedFixtureFile names the fixture file in a declaration only. Audit hashes it at capture
	// and saves the digest it observed, never the path.
	FeedFixtureFile string           `json:"feed_fixture_file,omitempty"`
	Receipts        []ContextReceipt `json:"receipts,omitempty"`
}

// ContextReceipt links one request and its response to the fixture that served it.
type ContextReceipt struct {
	RequestSHA256  string `json:"request_sha256"`
	ResponseSHA256 string `json:"response_sha256"`
	FixtureSHA256  string `json:"fixture_sha256"`
}

// Capture is the sanitized snapshot audit run saves with --comparison-context: the operator's
// declaration beside what Audit itself observed.
type Capture struct {
	Schema   string   `json:"schema"`
	Kind     string   `json:"kind"`
	Declared Context  `json:"declared"`
	Observed Observed `json:"observed"`
}

// Observed is what Audit captured itself.
type Observed struct {
	AuditVersion      string            `json:"audit_version"`
	Evaluator         int               `json:"evaluator"`
	AssessedAt        string            `json:"assessed_at"`
	Scope             string            `json:"scope"`
	FailOn            string            `json:"fail_on"`
	EcosystemFilter   []string          `json:"ecosystem_filter"`
	MinReleaseAge     string            `json:"min_release_age"`
	Discovery         string            `json:"discovery"`
	InputsStable      bool              `json:"inputs_stable"`
	Projects          []ObservedProject `json:"projects"`
	SourceLimitations []string          `json:"source_limitations"`
	// FeedFixtureSHA256 is the digest Audit computed itself from the declared fixture file.
	FeedFixtureSHA256 string `json:"feed_fixture_sha256,omitempty"`
}

// ObservedProject is one project's observed capture.
type ObservedProject struct {
	Dir         string          `json:"dir"`
	Ecosystem   string          `json:"ecosystem"`
	Tool        string          `json:"tool"`
	ToolVersion string          `json:"tool_version"`
	Passes      []ObservedPass  `json:"passes"`
	Inputs      []ObservedInput `json:"inputs"`
	Pins        []ObservedPin   `json:"pins,omitempty"`
}

// ObservedPass is one detector pass and the digest of its raw response.
type ObservedPass struct {
	Scope          string `json:"scope"`
	Exit           int    `json:"exit"`
	Reason         string `json:"reason"`
	ResponseSHA256 string `json:"response_sha256"`
}

// ObservedInput is one regular input file used at capture. State is present, absent or
// unsupported; a present file carries its size and SHA-256, never its bytes.
type ObservedInput struct {
	Path   string `json:"path"`
	Role   string `json:"role"`
	State  string `json:"state"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// ObservedPin is one typed pin of a requirements project.
type ObservedPin struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Scope   string `json:"scope"`
}

// ProjectKey is the stable key of a project within a target.
func ProjectKey(dir, ecosystem string) string { return ecosystem + ":" + dir }
