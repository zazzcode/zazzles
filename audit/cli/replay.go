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

const enrichmentEvidencePath = "raw/enrichment.json"

func (b *bundle) recordAdvisories(f model.Findings) error {
	b.Manifest.AdvisoryDetails = f.AdvisoryDetails
	b.Manifest.AdvisoryEvidence = nil
	delete(b.Raw, enrichmentEvidencePath)
	b.Manifest.PackageFreshness = hasMaintenance(f)
	if f.AdvisoryDetails != enrich.DetailsFetched && !b.Manifest.PackageFreshness {
		return nil
	}
	var data bytes.Buffer
	if err := report.WriteFindings(&data, f); err != nil {
		return err
	}
	b.Raw[enrichmentEvidencePath] = data.Bytes()
	b.Manifest.AdvisoryEvidence = &model.File{Path: enrichmentEvidencePath, SHA256: digest(data.Bytes())}
	return nil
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
	data := b.Raw[enrichmentEvidencePath]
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
