package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"runtime/debug"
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
	want, _ := json.Marshal(stripAdvisoryDisplay(f))
	got, _ := json.Marshal(stripAdvisoryDisplay(base))
	migrateLimits := !bytes.Equal(want, got)
	if migrateLimits {
		if !b.reevaluate || !b.matchesLegacyNPMLimits(got) {
			return model.Findings{}, b.replayMismatchError(want, got)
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
	historical, err := json.Marshal(stripAdvisoryDisplay(b.normalize()))
	return err == nil && bytes.Equal(historical, got)
}

// stripAdvisoryDisplay returns a copy of f with strictly display-only advisory fields cleared so
// repairs to text cleaners or advisory link readers do not make an intact bundle fail replay.
func stripAdvisoryDisplay(f model.Findings) model.Findings {
	if len(f.Projects) == 0 {
		return f
	}
	projects := slices.Clone(f.Projects)
	for i := range projects {
		if len(projects[i].Libraries) == 0 {
			continue
		}
		libs := slices.Clone(projects[i].Libraries)
		for j := range libs {
			if len(libs[j].Advisories) == 0 {
				continue
			}
			advisories := slices.Clone(libs[j].Advisories)
			for k := range advisories {
				advisories[k].Title = ""
				advisories[k].URL = ""
			}
			libs[j].Advisories = advisories
		}
		projects[i].Libraries = libs
	}
	f.Projects = projects
	return f
}

func (b *bundle) replayMismatchError(want, got []byte) error {
	return errors.New(b.formatMismatch("enrichment replay evidence does not match the tool evidence", want, got))
}

func (b *bundle) formatMismatch(base string, want, got []byte) string {
	prefix := base
	if path := firstJSONDiff(want, got); path != "" {
		prefix += " at " + path
	}
	var writer *model.RunBuild
	if b.Manifest.Run != nil {
		writer = b.Manifest.Run.Build
	}
	if writer == nil {
		return prefix + otherBuildHelp
	}
	var running model.RunBuild
	if b.runningBuild != nil {
		running = *b.runningBuild
	} else {
		running = runBuild(Env{buildInfo: debug.ReadBuildInfo})
	}
	switch {
	case !sameRunBuild(*writer, running):
		return fmt.Sprintf("%s. Bundle was written by Audit %s; this build is %s. Saved evidence may be intact; run the audit again with this build. For a comparison, make both audits, before and after, with the same build",
			prefix, formatRunBuild(*writer), formatRunBuild(running))
	case knownSameBuild(*writer):
		return fmt.Sprintf("%s. Bundle was written by the same Audit build (%s), so a file of the bundle was changed. Run the audit again with this build",
			prefix, formatRunBuild(*writer))
	default:
		return prefix + otherBuildHelp
	}
}

func sameRunBuild(a, b model.RunBuild) bool {
	return a.AuditVersion == b.AuditVersion &&
		a.VCSRevision == b.VCSRevision &&
		(a.VCSModified != nil && *a.VCSModified) == (b.VCSModified != nil && *b.VCSModified)
}

func knownSameBuild(b model.RunBuild) bool {
	if b.VCSModified != nil && *b.VCSModified {
		return false
	}
	if gitSHA.MatchString(b.VCSRevision) {
		return true
	}
	return b.AuditVersion != "" && b.AuditVersion != "dev"
}

func formatRunBuild(b model.RunBuild) string {
	label := model.CleanText(b.AuditVersion)
	if label == "" {
		label = "unknown"
	}
	var details []string
	if gitSHA.MatchString(b.VCSRevision) {
		rev := b.VCSRevision
		if len(rev) > 12 {
			rev = rev[:12]
		}
		details = append(details, rev)
	}
	if b.VCSModified != nil && *b.VCSModified {
		details = append(details, "modified")
	}
	if len(details) > 0 {
		return label + " (" + strings.Join(details, ", ") + ")"
	}
	return label
}

func firstJSONDiff(want, got []byte) string {
	var a, b any
	decA := json.NewDecoder(bytes.NewReader(want))
	decA.UseNumber()
	decB := json.NewDecoder(bytes.NewReader(got))
	decB.UseNumber()
	if decA.Decode(&a) != nil || decB.Decode(&b) != nil {
		return ""
	}
	path, _ := diffJSONValue("", a, b)
	return path
}

func diffJSONValue(prefix string, a, b any) (string, bool) {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok {
			return prefix, true
		}
		keys := map[string]struct{}{}
		for k := range av {
			keys[k] = struct{}{}
		}
		for k := range bv {
			keys[k] = struct{}{}
		}
		for _, k := range slices.Sorted(maps.Keys(keys)) {
			child := k
			if prefix != "" {
				child = prefix + "." + k
			}
			aVal, aOK := av[k]
			bVal, bOK := bv[k]
			if !aOK || !bOK {
				return child, true
			}
			if path, changed := diffJSONValue(child, aVal, bVal); changed {
				return path, true
			}
		}
		return "", false
	case []any:
		bv, ok := b.([]any)
		if !ok {
			return prefix, true
		}
		n := min(len(av), len(bv))
		for i := range n {
			child := fmt.Sprintf("%s[%d]", prefix, i)
			if path, changed := diffJSONValue(child, av[i], bv[i]); changed {
				return path, true
			}
		}
		if len(av) != len(bv) {
			return fmt.Sprintf("%s[%d]", prefix, n), true
		}
		return "", false
	default:
		if !reflect.DeepEqual(a, b) {
			return prefix, true
		}
		return "", false
	}
}

func hasMaintenance(f model.Findings) bool {
	return slices.ContainsFunc(f.Projects, func(p model.Project) bool { return p.Maintenance != nil })
}
