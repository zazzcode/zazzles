package workflow

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/zazzcode/zazzles/agent/internal/nativecandidate"
)

// RelationshipReport describes paths and predictions for a bounded selection.
// It has no authority to assign a route or attest that a candidate cleared it.
type RelationshipReport struct {
	Before    string              `json:"before_id"`
	Objective string              `json:"objective_id"`
	Manifest  string              `json:"before_manifest_sha256"`
	Parents   []ParentOpportunity `json:"parents"`
	Unmapped  int                 `json:"unmapped_targets"`
}

type graphFile struct {
	Schema   string
	Projects []struct {
		Dir, Ecosystem, Status string
		Copies                 []struct {
			ID, Location, Status string
			Paths                []struct {
				Manifest, Name string
				Locations      []string
			}
		}
	}
}

func savedRelationships(r CompareRequest, o boundedObjective) (relationshipIndex, string, error) {
	root, err := os.OpenRoot(r.Before)
	if err != nil {
		return nil, "", err
	}
	defer root.Close()
	raw, err := readDocumentBytes(root.FS(), "raw/run.json", maxDocument)
	if err != nil {
		return nil, "", err
	}
	digest := hash(raw)
	var manifest struct {
		Schema                    string
		Remediation, Dependencies auditFile
	}
	if r.Manifest != "" && r.Manifest != digest || parseExternal(raw, &manifest) != nil || manifest.Schema != "zazzles.audit.run/v1" || manifest.Remediation.Path != "remediation.json" {
		return nil, "", errors.New("missing or mismatched Audit relationship manifest")
	}
	var file graphFile
	if parseExternal(auditBytes(root, manifest.Remediation), &file) != nil || file.Schema != "zazzles.audit.remediation/v1" {
		return nil, "", errors.New("invalid Audit copy graph")
	}
	selected := map[unitID]bool{}
	for _, t := range o.Targets {
		selected[t.unitID()] = true
	}
	seen := map[unitID]bool{}
	g := relationshipIndex{}
	for _, p := range file.Projects {
		if p.Status != "computed" {
			continue
		}
		for _, c := range p.Copies {
			u := unitID{p.Ecosystem, p.Dir, "copy", c.ID}
			if !selected[u] {
				continue
			}
			if seen[u] {
				return nil, "", errors.New("duplicate Audit copy")
			}
			seen[u] = true
			if c.Status != "affected" || c.Location == "" {
				continue
			}
			for _, path := range c.Paths {
				if len(path.Locations) > 0 && path.Locations[len(path.Locations)-1] == c.Location && safePath(path.Manifest) && label(path.Name) {
					g.link(u, declaration{p.Ecosystem, p.Dir, path.Manifest, path.Name})
				}
			}
		}
	}
	if manifest.Dependencies.Path != "" {
		if manifest.Dependencies.Path != "dependencies.jsonl" {
			return nil, "", errors.New("unexpected Audit projections path")
		}
		if err := g.projections(auditBytes(root, manifest.Dependencies)); err != nil {
			return nil, "", err
		}
	}
	return g, digest, nil
}

func (g relationshipIndex) projections(data []byte) error {
	if data == nil {
		return errors.New("invalid Audit projections digest")
	}
	seen := map[declaration]bool{}
	for line := range bytes.Lines(data) {
		var row struct {
			Schema, Kind, Name string
			Project            struct{ Dir, Ecosystem, Manifest string }
			Action             struct{ Class, Target string }
			Clears             struct{ Refs []string }
		}
		if parseExternal(line, &row) != nil || row.Schema != "zazzles.audit.dependency/v1" {
			return errors.New("invalid Audit projection")
		}
		if row.Kind != "dependency" || !slices.Contains([]string{"bump", "major"}, row.Action.Class) || !label(row.Action.Target) {
			continue
		}
		d := declaration{row.Project.Ecosystem, row.Project.Dir, row.Project.Manifest, row.Name}
		if g[d] == nil {
			continue
		}
		if seen[d] {
			return errors.New("ambiguous Audit declaration recommendation")
		}
		seen[d] = true
		g.project(d, row.Action.Target, row.Clears.Refs)
	}
	return nil
}

func (g relationshipIndex) describe(r CompareRequest, o boundedObjective, digest string) *RelationshipReport {
	report := &RelationshipReport{Before: r.BeforeID, Objective: r.ObjectiveID, Manifest: digest, Parents: g.report()}
	mapped := map[unitID]bool{}
	for _, p := range report.Parents {
		for _, id := range p.Reachable {
			mapped[unitID{p.Ecosystem, p.Dir, "copy", id}] = true
		}
	}
	for _, t := range o.Targets {
		if !mapped[t.unitID()] {
			report.Unmapped++
		}
	}
	return report
}

func discoverRelationships(ctx context.Context, tool AuditTool, r CompareRequest) (*RelationshipReport, error) {
	if !filepath.IsAbs(r.Before) || !filepath.IsAbs(r.Objective) || !isDigest(r.Manifest) {
		return nil, errors.New("relationship discovery requires absolute baseline and objective paths and the intake manifest digest")
	}
	raw, err := objectiveBytes(r.Objective)
	if err != nil {
		return nil, err
	}
	o, err := pinnedObjective(raw, r)
	if err != nil {
		return nil, err
	}
	client, err := (nativecandidate.AuditClient{Binary: tool.Path}).VerifyBinary(tool.Digest, r.Before)
	if err != nil {
		return nil, err
	}
	data, err := client.BaselineSummary(ctx, r.Before)
	if err != nil {
		return nil, err
	}
	var s comparisonSummary
	if parseExternal(data, &s) != nil || s.Schema != comparisonSchema || s.Kind != "summary" || s.Algorithm != "audit-compare-1" || s.Before != r.BeforeID || s.After != r.BeforeID || s.Binding.Status != "bound" {
		return nil, errors.New("Audit baseline differs from objective")
	}
	if _, err := client.VerifyBinary(tool.Digest, r.Before); err != nil {
		return nil, err
	}
	graph, digest, err := savedRelationships(r, o)
	if err != nil {
		return nil, err
	}
	return graph.describe(r, o, digest), nil
}
