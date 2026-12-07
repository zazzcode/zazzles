package facts

import "github.com/zazzcode/zazzles/audit/internal/model"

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
	Ledger       []CandidateEntry  `json:"ledger"`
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
