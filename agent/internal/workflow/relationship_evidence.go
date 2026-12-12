package workflow

import (
	"context"
	"errors"
	"os"
	"path/filepath"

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
	Candidates []struct {
		Dir, Ecosystem  string
		Recommendations []struct {
			ID, Status, Eligibility string
			Controller              struct{ Manifest, Name string }
			Actions                 []struct{ Action, Package, Target string }
			Covered                 []struct{ Copy, Location string }
		}
	}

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
		Schema      string
		Remediation auditFile
	}
	if r.Manifest != "" && r.Manifest != digest || parseExternal(raw, &manifest) != nil || manifest.Schema != "zazzles.audit.run/v1" {
		return nil, "", errors.New("missing or mismatched Audit relationship manifest")
	}
	if manifest.Remediation.Path == "" && manifest.Remediation.Digest == "" {
		return relationshipIndex{}, digest, nil
	}
	if manifest.Remediation.Path != "remediation.json" {
		return nil, "", errors.New("unexpected graph path")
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
	locations := map[unitID]string{}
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
			locations[u] = c.Location
			for _, path := range c.Paths {
				if len(path.Locations) > 0 && path.Locations[len(path.Locations)-1] == c.Location && safePath(path.Manifest) && label(path.Name) {
					g.link(u, declaration{p.Ecosystem, p.Dir, path.Manifest, path.Name})
				}
			}
		}
	}
	// Digest rows assign credit in plan order and may truncate references.
	// Only full individual recommendations describe a single controller trial.
	for _, project := range file.Candidates {
		for _, rec := range project.Recommendations {
			d := declaration{project.Ecosystem, project.Dir, rec.Controller.Manifest, rec.Controller.Name}
			p := g[d]
			if p == nil || rec.Status != "candidate-found" || rec.Eligibility != "eligible" || !isDigest(rec.ID) {
				continue
			}
			var release string
			for _, action := range rec.Actions {
				if action.Action != "parent-upgrade" && action.Action != "direct-upgrade" {
					continue
				}
				if release != "" || action.Package != d.Name || !label(action.Target) {
					release = ""
					break
				}
				release = action.Target
			}
			if release == "" {
				continue
			}
			if p.Recommendation != "" {
				return nil, "", errors.New("ambiguous Audit recommendation")
			}
			var refs []string
			for _, c := range rec.Covered {
				if c.Location != "" && locations[unitID{d.Ecosystem, d.Dir, "copy", c.Copy}] == c.Location {
					refs = append(refs, c.Copy)
				}
			}
			g.project(d, release, refs)
			if len(p.Projected) > 0 {
				p.Recommendation = rec.ID
			}
		}
	}
	return g, digest, nil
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
	r.Before = comparisonBundleRoot(r.Before)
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
	dir, err := os.MkdirTemp("", "audit-relationships-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	snapshot := filepath.Join(dir, "before")
	if err := nativecandidate.SnapshotBundle(r.Before, snapshot); err != nil {
		return nil, err
	}
	data, err := client.BaselineSummary(ctx, snapshot)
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
	r.Before = snapshot
	graph, digest, err := savedRelationships(r, o)
	if err != nil {
		return nil, err
	}
	return graph.describe(r, o, digest), nil
}
