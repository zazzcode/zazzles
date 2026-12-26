package intake

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
)

const diagnosticInputLimit = 1024

// CoverageDiagnostic reports replayed source evidence and omissions for one Audit scope.
type CoverageDiagnostic struct {
	RecommendationsAvailable bool `json:"recommendations_available"`

	Revision            string              `json:"revision"`
	Tree                string              `json:"tree"`
	Scope               string              `json:"scope"`
	CaptureMode         string              `json:"capture_mode"`
	AuditBuild          *recordedAuditBuild `json:"audit_build"`
	ManifestSHA256      string              `json:"manifest_sha256"`
	FindingsSHA256      string              `json:"findings_sha256"`
	Qualified           bool                `json:"qualified"`
	Complete            bool                `json:"complete"`
	DiscoveryIncomplete bool                `json:"discovery_incomplete"`
	Reasons             []string            `json:"reasons"`
	Limits              []string            `json:"limits"`
	Inputs              []diagnosticInput   `json:"inputs"`
	Projects            []diagnosticProject `json:"projects"`
}

type recordedAuditBuild struct {
	AuditVersion string `json:"audit_version"`
	VCSRevision  string `json:"vcs_revision,omitempty"`
	VCSModified  *bool  `json:"vcs_modified"`
}

type diagnosticInput struct {
	Path      string   `json:"path"`
	ProjectID string   `json:"project_id"`
	Kind      string   `json:"kind"`
	SHA256    string   `json:"sha256,omitempty"`
	Status    string   `json:"status"`
	Reasons   []string `json:"reasons,omitempty"`
}

type diagnosticProject struct {
	incompleteInputs       bool
	RecommendationEvidence RecommendationEvidence `json:"recommendation_evidence"`

	ID           string                  `json:"id"`
	Outcome      string                  `json:"outcome"`
	Reason       string                  `json:"reason,omitempty"`
	Expected     bool                    `json:"expected"`
	Tool         string                  `json:"tool,omitempty"`
	ToolVersion  string                  `json:"tool_version,omitempty"`
	ScopeRule    string                  `json:"scope_rule,omitempty"`
	Markers      *pythonMarkers          `json:"python_markers,omitempty"`
	Passes       []diagnosticPass        `json:"passes"`
	Observations []diagnosticLibrary     `json:"observations"`
	Abandoned    []diagnosticAbandonment `json:"abandoned,omitempty"`
}

type diagnosticPass struct {
	Source         string                `json:"source"`
	Scope          string                `json:"scope"`
	Status         string                `json:"status"`
	Reason         string                `json:"reason,omitempty"`
	Exit           *int                  `json:"exit,omitempty"`
	SnapshotSHA256 string                `json:"snapshot_sha256,omitempty"`
	ResponseSHA256 string                `json:"response_sha256,omitempty"`
	SourcesBound   bool                  `json:"sources_bound"`
	RawSources     []diagnosticRawSource `json:"raw_sources,omitempty"`
}

type diagnosticRawSource struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type diagnosticLibrary struct {
	Name       string                  `json:"name"`
	Version    string                  `json:"version"`
	Scope      string                  `json:"scope"`
	Advisories []diagnosticAssociation `json:"advisories"`
}

type diagnosticAssociation struct {
	IDs    []string `json:"ids"`
	Source string   `json:"source"`
}

type diagnosticAbandonment struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Scope       string `json:"scope"`
	Replacement string `json:"replacement,omitempty"`
}

// ReadCoverage compares an independently inventoried Git revision with one replayed Audit bundle.
func ReadCoverage(repository, revision, directory string) (CoverageDiagnostic, error) {
	snapshot := newSnapshot(repository)
	tree, entries, err := snapshot.revisionTree(revision)
	if err != nil {
		return CoverageDiagnostic{}, err
	}
	if err := snapshot.indexTree(entries); err != nil {
		return CoverageDiagnostic{}, err
	}
	bundle, err := diagnosticBundle(directory)
	if err != nil {
		return CoverageDiagnostic{}, err
	}
	saved, err := loadCapture(bundle)
	if err != nil {
		return CoverageDiagnostic{}, err
	}
	if saved.manifest.Revision == "" && saved.findings.Revision == "" {
		return CoverageDiagnostic{}, fmt.Errorf("the Audit run records no Git revision, so it cannot be compared with the requested one. Audit records it only when --target is the root of a checkout or a clone whose Git directory it can read. A subdirectory of a clone, a clone in the reftable format and a copy made with git archive give none")
	}
	if saved.manifest.Revision != revision || saved.findings.Revision != revision {
		return CoverageDiagnostic{}, fmt.Errorf("replayed Audit capture does not match the requested Git revision")
	}
	scope := saved.manifest.Scope
	if (scope != "all" && scope != "prod") || scope != saved.findings.Scope {
		return CoverageDiagnostic{}, fmt.Errorf("expected one matching all or prod Audit scope, observed %q and %q", scope, saved.findings.Scope)
	}
	result := CoverageDiagnostic{
		Revision: revision, Tree: tree, Scope: scope, CaptureMode: saved.manifest.Mode,
		AuditBuild:     saved.manifest.Run.Build,
		ManifestSHA256: bundle.ManifestSHA256, FindingsSHA256: bundle.FindingsSHA256,
		DiscoveryIncomplete: saved.manifest.Incomplete || saved.findings.Incomplete || len(saved.manifest.Selection) != 0,
		Reasons:             []string{"installed dependency graph and deployed groups are unverified", "Audit executable identity is unverified"},
		Limits:              slices.Compact(slices.Sorted(slices.Values(append(slices.Clone(saved.manifest.Limits), saved.findings.Limits...)))),
		Inputs:              []diagnosticInput{}, Projects: []diagnosticProject{},
	}
	if result.DiscoveryIncomplete {
		result.Reasons = append(result.Reasons, "Audit discovery was incomplete or limited to selected projects")
	}
	if result.CaptureMode != "run" {
		result.Reasons = append(result.Reasons, "Audit capture does not record native detector execution")
	}
	if err := result.reconcilePython(snapshot, saved); err != nil {
		return CoverageDiagnostic{}, err
	}
	if err := result.reconcileComposer(snapshot, saved); err != nil {
		return CoverageDiagnostic{}, err
	}
	mavenHeld, err := result.reconcileMaven(snapshot, saved)
	if err != nil {
		return CoverageDiagnostic{}, err
	}
	result.RecommendationsAvailable = len(result.Projects) > 0 && !result.DiscoveryIncomplete && !mavenHeld
	for i := range result.Projects {
		p := &result.Projects[i]
		bound := p.Expected && !p.incompleteInputs && result.CaptureMode == "run" && len(p.Passes) > 0 && !result.DiscoveryIncomplete && !slices.ContainsFunc(p.Passes, func(pass diagnosticPass) bool {
			return !pass.SourcesBound || pass.Status != "audited" || !saved.finished(p.ID, pass.Exit)
		})
		p.RecommendationEvidence = saved.recommendations(p.ID, bound)
		if !p.RecommendationEvidence.planningReady() {
			result.RecommendationsAvailable = false
		}
	}
	if len(result.Inputs) == 0 {
		result.Reasons = append(result.Reasons, "no recognized committed Python or Composer inputs")
	}
	slices.SortStableFunc(result.Inputs, func(a, b diagnosticInput) int { return cmp.Compare(a.Path, b.Path) })
	slices.SortFunc(result.Projects, func(a, b diagnosticProject) int { return cmp.Compare(a.ID, b.ID) })
	return result, nil
}

func diagnosticBundle(directory string) (Bundle, error) {
	root, err := os.OpenRoot(bundleBase(directory))
	if err != nil {
		return Bundle{}, fmt.Errorf("open bundle: %w", err)
	}
	defer root.Close()
	run, err := readEvidence(root, manifestPath, manifestLimit)
	if err != nil {
		return Bundle{}, err
	}
	report, err := readEvidence(root, findingsPath, findingsLimit)
	if err != nil {
		return Bundle{}, err
	}
	return Bundle{Directory: directory, ManifestSHA256: digest(run), FindingsSHA256: digest(report)}, nil
}

func diagnosticsForProject(p *projectReport) (diagnosticProject, error) {
	out := diagnosticProject{ID: p.id(), Outcome: p.Status, Reason: p.Reason, ScopeRule: p.ScopeRule, Markers: p.Markers,
		Tool: p.Tool.Name, ToolVersion: p.Tool.Version, Passes: []diagnosticPass{}, Observations: []diagnosticLibrary{}}
	for _, raw := range p.Libraries {
		var row struct {
			diagnosticLibrary
			Abandoned *struct {
				Replacement string `json:"replacement"`
			} `json:"abandoned"`
		}
		if err := json.Unmarshal(raw, &row); err != nil {
			return out, fmt.Errorf("decode replayed observations for %s: %w", p.id(), err)
		}
		if len(row.Advisories) != 0 {
			out.Observations = append(out.Observations, row.diagnosticLibrary)
		}
		if row.Abandoned != nil {
			out.Abandoned = append(out.Abandoned, diagnosticAbandonment{
				Name: row.Name, Version: row.Version, Scope: row.Scope, Replacement: row.Abandoned.Replacement,
			})
		}
	}
	return out, nil
}

func orderedDiagnosticInputs(inputs map[string]*diagnosticInput) []diagnosticInput {
	out := make([]diagnosticInput, 0, len(inputs))
	for _, name := range slices.Sorted(maps.Keys(inputs)) {
		entry := inputs[name]
		if entry.Status != "bound" && len(entry.Reasons) == 0 {
			entry.Reasons = append(entry.Reasons, "no matching raw Audit source in this scope")
		}
		out = append(out, *entry)
	}
	return out
}

func addDiagnosticInput(snapshot *committedSnapshot, inputs map[string]*diagnosticInput, id, name, kind string) error {
	if inputs[name] != nil {
		return nil
	}
	if len(inputs) == diagnosticInputLimit {
		return fmt.Errorf("committed source inventory exceeds %d diagnostic inputs", diagnosticInputLimit)
	}
	entry := &diagnosticInput{Path: name, ProjectID: id, Kind: kind, Status: "held"}
	inputs[name] = entry
	object := snapshot.objects[name]
	switch {
	case object.id == "":
		entry.Reasons = append(entry.Reasons, "input is absent from the committed tree, so matching revision labels cannot bind any observed bytes")
	case !relativePath(name) || object.kind != "blob" || (object.mode != "100644" && object.mode != "100755"):
		entry.Reasons = append(entry.Reasons, "committed source is unsafe or is not a regular blob")
	default:
		blob, err := snapshot.blob(object.id, findingsLimit)
		if err != nil {
			return fmt.Errorf("read committed source %q: %w", name, err)
		}
		entry.SHA256 = blob.sha256
	}
	return nil
}

func holdDiagnosticInput(entry *diagnosticInput, reason string) {
	entry.Status = "held"
	if reason != "" && !slices.Contains(entry.Reasons, reason) {
		entry.Reasons = append(entry.Reasons, reason)
	}
}
