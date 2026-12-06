package report

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

var (
	manifestDigestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	imagePlatformPattern  = regexp.MustCompile(`^[a-z0-9]+/[a-z0-9]+(?:/[a-z0-9]+)?$`)
)

func validImageOS(r *model.ImageOSReport, declarations []model.PlatformImage) bool {
	if r == nil {
		return true
	}
	if _, err := time.Parse(time.DateOnly, r.TableChecked); err != nil || !digestPattern.MatchString(r.TableSHA256) ||
		len(r.Declarations) != len(declarations) {
		return false
	}
	images := make(map[string]model.PlatformImage, len(declarations))
	for _, image := range declarations {
		images[image.ID] = image
	}
	seen := make(map[[2]string]bool, len(r.Subjects))
	associated := make(map[string]bool, len(declarations))
	for _, s := range r.Subjects {
		key := [2]string{s.ManifestDigest, s.Platform}
		if seen[key] || !validImageOSSubject(s, images, associated) {
			return false
		}
		seen[key] = true
	}
	for i, row := range r.Declarations {
		if row.ImageID != declarations[i].ID || !validImageOSVersion(row.Declared) || !safePlatformValue(row.Reason) {
			return false
		}
		if associated[row.ImageID] {
			if row.Status != "" || row.Reason != "" {
				return false
			}
		} else if row.Reason == "" || row.Status != model.ImageOSNoReport && row.Status != model.ImageOSInvalid && row.Status != model.ImageOSIncomplete {
			return false
		}
	}
	for _, issue := range r.Issues {
		if issue.ImageID != "" && images[issue.ImageID].ID == "" || !safePlatformValue(issue.Reason) || issue.Reason == "" ||
			issue.Status != model.ImageOSInvalid && issue.Status != model.ImageOSIncomplete {
			return false
		}
	}
	return true
}

func validImageOSSubject(s model.ImageOSAssessment, images map[string]model.PlatformImage, associated map[string]bool) bool {
	if !manifestDigestPattern.MatchString(s.ManifestDigest) || !imagePlatformPattern.MatchString(s.Platform) || len(s.Platform) > 64 ||
		len(s.Associations) == 0 || !validImageOSVersion(s.Observed) || !validImageOSEvidence(s.Report) ||
		slices.ContainsFunc(s.Reasons, func(r string) bool { return r == "" || !safePlatformValue(r) }) {
		return false
	}
	switch s.Status {
	case model.ImageOSAssessed:
		if s.Observed == nil || len(s.Reasons) > 0 || len(s.Packages) == 0 || !s.Report.Complete || s.FindingCount == nil {
			return false
		}
	case model.ImageOSIncomplete:
		if len(s.Reasons) == 0 {
			return false
		}
	case model.ImageOSUnsupported:
		if s.Observed == nil || len(s.Reasons) == 0 || len(s.Packages) != 0 || len(s.Findings) != 0 {
			return false
		}
	default:
		return false
	}
	if s.FindingCount != nil && (*s.FindingCount != len(s.Findings) || *s.FindingCount == 0 && s.Status != model.ImageOSAssessed) ||
		s.FindingCount == nil && len(s.Findings) != 0 {
		return false
	}
	for _, a := range s.Associations {
		image := images[a.ImageID]
		if image.Repository == "" || !digestPattern.MatchString(a.BindingSHA256) ||
			image.Digest != "" && image.Digest != s.ManifestDigest && image.Digest != a.IndexDigest ||
			image.Platform != "" && image.Platform != s.Platform && !strings.HasPrefix(s.Platform, image.Platform+"/") ||
			!slices.Contains(a.Checks, "caller_supplied") || !slices.Contains(a.Checks, "report_sha256") ||
			!slices.Contains(a.Checks, "manifest_sha256") && !slices.Contains(a.Checks, "index_child_descriptor") ||
			slices.ContainsFunc(a.Checks, func(check string) bool { return check == "" || !safePlatformValue(check) }) {
			return false
		}
		if a.IndexDigest == "" && !slices.Contains(a.Checks, "report_platform") ||
			a.IndexDigest != "" && (!manifestDigestPattern.MatchString(a.IndexDigest) || a.IndexDigest == s.ManifestDigest ||
				!slices.Contains(a.Checks, "index_child_descriptor")) {
			return false
		}
		associated[a.ImageID] = true
	}
	return validImageOSPackages(s)
}

func validImageOSPackages(s model.ImageOSAssessment) bool {
	inventory := make(map[model.ImageOSPackage]bool, len(s.Packages))
	for _, p := range s.Packages {
		if !safePlatformValue(p.Name) || p.Name == "" || !safePlatformValue(p.Revision) || p.Revision == "" ||
			!safePlatformValue(p.Architecture) || inventory[p] {
			return false
		}
		inventory[p] = true
	}
	for _, finding := range s.Findings {
		if !inventory[finding.Package] || !safePlatformValue(finding.AdvisoryID) || finding.AdvisoryID == "" ||
			!safePlatformValue(finding.FixedRevision) || !safePlatformValue(finding.Severity) ||
			!safePlatformValue(finding.Source) || finding.Source == "" || !safePlatformSource(finding.SourceURL) {
			return false
		}
	}
	return true
}

func validImageOSVersion(v *model.ImageOSVersion) bool {
	if v == nil {
		return true
	}
	if v.Distribution == "" || !safePlatformValue(v.Distribution) || v.Release == "" || !safePlatformValue(v.Release) ||
		!safePlatformValue(v.Lifecycle.Status) || v.Lifecycle.Status == "" || !safePlatformValue(v.Lifecycle.Reason) || !safePlatformSource(v.Lifecycle.Source) {
		return false
	}
	if v.Lifecycle.SupportEnds != "" {
		_, err := time.Parse(time.DateOnly, v.Lifecycle.SupportEnds)
		return err == nil
	}
	return true
}

func validImageOSEvidence(e model.ImageOSReportEvidence) bool {
	scan, err := time.Parse(time.RFC3339Nano, e.ScannedAt)
	if err != nil || scan.IsZero() || !digestPattern.MatchString(e.SHA256) || !model.IsVersion(e.ScannerVersion) {
		return false
	}
	if e.DatabaseUpdatedAt == "" {
		return true
	}
	updated, err := time.Parse(time.RFC3339Nano, e.DatabaseUpdatedAt)
	return err == nil && !updated.IsZero() && !updated.After(scan)
}

func summarizeImageOS(b *strings.Builder, r *model.ImageOSReport, images []model.PlatformImage) {
	if r == nil {
		return
	}
	fmt.Fprintf(b, "\n## Image OS and packages\n\n%s.\n", quantity(len(r.Subjects), "digest- and platform-bound image assessment"))
	for _, subject := range r.Subjects {
		fmt.Fprintf(b, "\n- %s · %s · %s", markdown(subject.ManifestDigest), markdown(subject.Platform), markdown(subject.Status))
		if os := subject.Observed; os != nil {
			fmt.Fprintf(b, " · %s %s · %s", markdown(os.Distribution), markdown(os.Release), markdown(os.Lifecycle.Status))
		}
		if subject.FindingCount != nil {
			fmt.Fprintf(b, " · %s", quantity(*subject.FindingCount, "OS package finding"))
		}
		for _, reason := range subject.Reasons {
			fmt.Fprintf(b, " · %s", markdown(statusLabel(reason)))
		}
	}
	for i, row := range r.Declarations {
		if row.Status != "" {
			fmt.Fprintf(b, "\n- %s:%d · %s · %s", markdown(images[i].File), images[i].Line, markdown(row.Status), markdown(statusLabel(row.Reason)))
		}
	}
	for _, issue := range r.Issues {
		if issue.ImageID == "" {
			fmt.Fprintf(b, "\n- %s · %s", markdown(issue.Status), markdown(statusLabel(issue.Reason)))
		}
	}
	b.WriteString("\n")
}
