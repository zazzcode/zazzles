package intake

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
)

const diagnosticInputLimit = 1024

// CoverageDiagnostic reports replayed source evidence and omissions for one Audit scope.
type CoverageDiagnostic struct {
	Revision            string              `json:"revision"`
	Tree                string              `json:"tree"`
	Scope               string              `json:"scope"`
	CaptureMode         string              `json:"capture_mode"`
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

type diagnosticInput struct {
	Path      string   `json:"path"`
	ProjectID string   `json:"project_id"`
	Kind      string   `json:"kind"`
	SHA256    string   `json:"sha256,omitempty"`
	Status    string   `json:"status"`
	Reasons   []string `json:"reasons,omitempty"`
}

type diagnosticProject struct {
	ID           string              `json:"id"`
	Outcome      string              `json:"outcome"`
	Reason       string              `json:"reason,omitempty"`
	Expected     bool                `json:"expected"`
	Tool         string              `json:"tool,omitempty"`
	ToolVersion  string              `json:"tool_version,omitempty"`
	ScopeRule    string              `json:"scope_rule,omitempty"`
	Markers      *pythonMarkers      `json:"python_markers,omitempty"`
	Passes       []diagnosticPass    `json:"passes"`
	Observations []diagnosticLibrary `json:"observations"`
}

type diagnosticPass struct {
	Source         string `json:"source"`
	Scope          string `json:"scope"`
	Status         string `json:"status"`
	Reason         string `json:"reason,omitempty"`
	Exit           *int   `json:"exit,omitempty"`
	SnapshotSHA256 string `json:"snapshot_sha256,omitempty"`
	ResponseSHA256 string `json:"response_sha256,omitempty"`
	SourcesBound   bool   `json:"sources_bound"`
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
	if saved.manifest.Revision != revision || saved.findings.Revision != revision {
		return CoverageDiagnostic{}, fmt.Errorf("replayed Audit capture does not match the requested Git revision")
	}
	scope := saved.manifest.Scope
	if (scope != "all" && scope != "prod") || scope != saved.findings.Scope {
		return CoverageDiagnostic{}, fmt.Errorf("expected one matching all or prod Audit scope, observed %q and %q", scope, saved.findings.Scope)
	}
	result := CoverageDiagnostic{
		Revision: revision, Tree: tree, Scope: scope, CaptureMode: saved.manifest.Mode,
		ManifestSHA256: bundle.ManifestSHA256, FindingsSHA256: bundle.FindingsSHA256,
		DiscoveryIncomplete: saved.manifest.Incomplete || saved.findings.Incomplete || len(saved.manifest.Selection) != 0,
		Reasons:             []string{"installed dependency graph and deployed groups are unverified"},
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
		var library diagnosticLibrary
		if err := json.Unmarshal(raw, &library); err != nil {
			return out, fmt.Errorf("decode replayed observations for %s: %w", p.id(), err)
		}
		if len(library.Advisories) != 0 {
			out.Observations = append(out.Observations, library)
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
