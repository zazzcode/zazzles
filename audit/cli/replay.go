package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"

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

// otherBuildHelp says what helps when saved results cannot be derived again: a changed file, or a
// bundle that another build of Audit made and that this one reads differently.
const otherBuildHelp = ". A file of the bundle was changed, or another Audit build made it. Run the audit again with this build. " +
	"For a comparison, make both audits, before and after, with the same build"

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
			text := "run manifest project outcome does not match its evidence"
			if p.Inventory != nil && f.Projects[i].Reason != "" {
				text += ": " + f.Projects[i].Reason
			}
			return model.Findings{}, errors.New(text)
		}
	}
	if b.Manifest.AdvisoryEvidence == nil {
		f, err := b.restorePlatform(f)
		if err != nil {
			return model.Findings{}, err
		}
		if f, err = b.replayRuntimes(f, nil, false); err != nil {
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
	base.Runtimes = nil
	stripCopyCounts(&base)
	stripPublisherStatus(f, &base)
	enrich.Clear(&base)
	for i := range base.Projects {
		base.Projects[i].Maintenance = nil
		// The policy record is derived at publish from the saved declarations and floor.
		base.Projects[i].ReleaseAgePolicy = nil
		// The support dates are derived at publish from the saved snapshot and assessment time.
		base.Projects[i].Support = nil
		// The pins to move are derived at publish from the saved answers.
		base.Projects[i].RequiresMoves, base.Projects[i].PinSet = nil, nil
	}
	want, _ := json.Marshal(f)
	got, _ := json.Marshal(base)
	migrateLimits := !bytes.Equal(want, got)
	if migrateLimits {
		if !b.reevaluate || !b.matchesLegacyNPMLimits(got) {
			return model.Findings{}, errors.New("enrichment replay evidence does not match the tool evidence" + otherBuildHelp)
		}
	}
	final, err := report.ReadFindings(data)
	if err != nil {
		return model.Findings{}, err
	}
	keepToolRanges(f, &final)
	if migrateLimits {
		limits := slices.Clone(f.Limits)
		for _, limit := range final.Limits {
			if strings.HasPrefix(limit, "advisory enrichment: ") {
				limits = append(limits, limit)
			}
		}
		final.Limits = limits
	}
	if !reflect.DeepEqual(final.Remediation, b.Manifest.Remediation) {
		return model.Findings{}, errors.New("remediation references differ between the manifest and findings")
	}
	final, err = b.restorePlatform(final)
	if err != nil {
		return model.Findings{}, err
	}
	if final, err = b.replayRuntimes(final, final.Runtimes, true); err != nil {
		return model.Findings{}, err
	}
	return b.restoreCopies(final)
}

// keepToolRanges gives saved findings the ranges the audit tool reported. They are read from its
// raw output, because findings.json does not hold all of them.
func keepToolRanges(raw model.Findings, saved *model.Findings) {
	for i, p := range saved.Projects {
		for _, l := range p.Libraries {
			for j := range l.Advisories {
				a := &l.Advisories[j]
				// Two copies can share a name and version, such as a registry and a git copy.
				var records []model.Advisory
				for _, from := range raw.Projects[i].Libraries {
					if from.Name != l.Name || from.Version != l.Version {
						continue
					}
					for _, record := range from.Advisories {
						if slices.Equal(record.IDs, a.IDs) {
							a.PythonFix = record.PythonFix
							records = append(records, record)
						}
					}
				}
				model.JoinToolRanges(l.Advisories[j:j+1], records)
			}
		}
	}
}

// Recompute the entire historical base from the saved tool and lockfile bytes.
func (b bundle) matchesLegacyNPMLimits(got []byte) bool {
	b.legacyNPMGraphLimits = true
	historical, err := json.Marshal(b.normalize())
	return err == nil && bytes.Equal(historical, got)
}

func hasMaintenance(f model.Findings) bool {
	return slices.ContainsFunc(f.Projects, func(p model.Project) bool { return p.Maintenance != nil })
}
