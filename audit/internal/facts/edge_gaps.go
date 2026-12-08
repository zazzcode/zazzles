package facts

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// EdgeGap identifies a missing or excluded declaration with its observed scope.
type EdgeGap struct {
	ID       string `json:"id"`
	Edge     Edge   `json:"edge"`
	Scope    string `json:"scope"`
	Reason   string `json:"reason"`
	Excluded bool   `json:"excluded,omitempty"`
	NextStep string `json:"next_step"`
}

func evidenceID(values ...any) string {
	data, _ := json.Marshal(values)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// CopyID is the version-free identifier of an installed copy: "c-" and the first digits hex
// digits of the SHA-256 of the project directory, its ecosystem and the copy's anchor, each
// separated by a newline.
func CopyID(dir, ecosystem, anchor string, digits int) string {
	hash := sha256.Sum256([]byte(dir + "\n" + ecosystem + "\n" + anchor))
	return "c-" + hex.EncodeToString(hash[:])[:digits]
}

func (s *candidateSearch) edgeGaps(project model.Project) []EdgeGap {
	gaps := []EdgeGap{}
	appendGap := func(edge Edge, scope scopeSet) {
		if _, known := s.graph.nodes[edge.To]; known && edge.Reason == "" {
			return
		}
		reason := edgeGap(edge, "unresolved_dependency")
		excluded := edge.ExcludedBy != ""
		step := "resolve-lock-edge"
		switch reason {
		case "manifest_missing", "missing_importer", "manifest_scope_missing", "declarations_unavailable":
			step = "supply-manifest"
		case "marker_unbound", "target_unbound", "extra_unbound", "group_binding_unknown":
			step = "supply-environment-binding"
		case "flat_directness_unknown", "dependency_references_missing":
			step = "supply-rooted-lock-graph"
		case "lockfile_version":
			step = "supply-supported-lockfile"
		case "overrides_incompletely_captured":
			step = "supply-effective-overrides"
		case "virtual_provider_unverified":
			step = "verify-selected-provider"
		case "workspace_declarations_missing", "workspace_identity_unverified", "workspace_declarations_limit":
			step = "supply-workspace-declarations"
		}
		if excluded {
			step = "retain-exclusion-evidence"
		}
		for _, selected := range []scopeSet{production, development} {
			if selected&scope != 0 {
				name := selected.name()
				gaps = append(gaps, EdgeGap{
					ID:   evidenceID(project.Dir, project.Ecosystem, edge, name),
					Edge: edge, Scope: name, Reason: reason, Excluded: excluded, NextStep: step,
				})
			}
		}
	}
	for _, edge := range s.graph.roots {
		scope := rootScope(edge.Kind)
		if scope == 0 {
			scope = production | development
		}
		appendGap(edge, scope)
	}
	for _, from := range slices.Sorted(maps.Keys(s.graph.outgoing)) {
		for _, edge := range s.graph.outgoing[from] {
			if edge.Kind != "dev" {
				appendGap(edge, s.reach.scopes[from])
			}
		}
	}
	return gaps
}

// A missing subtree may select this package. A known target can localize a
// missing selector to its own path.
func (s *candidateSearch) relevantGaps(gaps []EdgeGap, location string, budget *int) []string {
	var ids []string
	for _, gap := range gaps {
		if gap.Excluded || candidateScope(gap.Scope)&s.scope == 0 {
			continue
		}
		if _, known := s.graph.nodes[gap.Edge.To]; known && gap.Edge.To != location {
			reaches, complete := s.reachesTarget([]string{gap.Edge.To}, location, "", budget)
			if complete && !reaches {
				continue
			}
		}
		ids = append(ids, gap.ID)
	}
	return ids
}
