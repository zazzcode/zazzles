package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/enrich"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
)

// advisoryEvidencePath is the enriched findings a replay compares against: findings.json
// itself. Builds before Audit 13.02 wrote a copy to enrichmentEvidencePath.
const (
	advisoryEvidencePath   = "findings.json"
	enrichmentEvidencePath = "raw/enrichment.json"
)

// recordAdvisories records the digest of the exact findings.json bytes when they carry
// enrichment or freshness that a replay cannot recompute.
func (b *bundle) recordAdvisories(f model.Findings, encoded []byte) {
	b.Manifest.AdvisoryDetails = f.AdvisoryDetails
	b.Manifest.AdvisoryEvidence = nil
	b.Manifest.PackageFreshness = hasMaintenance(f)
	if !enrich.HasDetails(f.AdvisoryDetails) && !b.Manifest.PackageFreshness {
		return
	}
	b.Manifest.AdvisoryEvidence = &model.File{Path: advisoryEvidencePath, SHA256: digest(encoded)}
}

func (b *bundle) replay() (model.Findings, error) {
	f := b.normalize()
	for i, p := range b.Manifest.Projects {
		if p.Outcome != f.Projects[i].Status || p.OutcomeReason != f.Projects[i].Reason {
			return model.Findings{}, errors.New("run manifest project outcome does not match its evidence")
		}
	}
	if b.Manifest.AdvisoryEvidence == nil {
		f, err := b.restorePlatform(f)
		if err != nil {
			return model.Findings{}, err
		}
		return b.restoreCopies(f)
	}
	data := b.findingsEvidence
	base, err := report.ReadFindings(data)
	if err != nil || base.AdvisoryDetails != f.AdvisoryDetails ||
		hasMaintenance(base) != b.Manifest.PackageFreshness || !reflect.DeepEqual(base.Run, f.Run) {
		return model.Findings{}, errors.New("invalid enrichment replay evidence")
	}
	base.Totals = nil
	base.Remediation = nil
	base.Platform = nil
	stripCopyCounts(&base)
	enrich.Clear(&base)
	for i := range base.Projects {
		base.Projects[i].Maintenance = nil
		// The policy record is derived at publish from the saved declarations and floor.
		base.Projects[i].ReleaseAgePolicy = nil
	}
	want, _ := json.Marshal(f)
	got, _ := json.Marshal(base)
	if !bytes.Equal(want, got) {
		return model.Findings{}, errors.New("enrichment replay evidence does not match the tool evidence")
	}
	final, err := report.ReadFindings(data)
	if err != nil {
		return model.Findings{}, err
	}
	if !reflect.DeepEqual(final.Remediation, b.Manifest.Remediation) {
		return model.Findings{}, errors.New("remediation references differ between the manifest and findings")
	}
	final, err = b.restorePlatform(final)
	if err != nil {
		return model.Findings{}, err
	}
	return b.restoreCopies(final)
}

func hasMaintenance(f model.Findings) bool {
	return slices.ContainsFunc(f.Projects, func(p model.Project) bool { return p.Maintenance != nil })
}
