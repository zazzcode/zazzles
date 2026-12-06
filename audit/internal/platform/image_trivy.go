package platform

import (
	"cmp"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type trivyReport struct {
	SchemaVersion int
	ArtifactType  string
	ArtifactName  string
	CreatedAt     string
	Trivy         struct{ Version string }
	Metadata      struct {
		OS struct {
			Family string
			Name   string
		}
		ImageID     string
		RepoDigests []string
		Reference   string
		ImageConfig OCIPlatform
	}
	Results []jsontext.Value
}

type trivyResult struct {
	Packages        []trivyPackage
	Vulnerabilities []trivyVulnerability
}

type trivyPackage struct {
	ID      string
	Name    string
	Version string
	Epoch   int
	Release string
	Arch    string
}

type trivyVulnerability struct {
	VulnerabilityID  string
	PkgID            string
	PkgName          string
	InstalledVersion string
	FixedVersion     string
	Severity         string
	DataSource       struct {
		ID  string
		URL string
	}
}

var (
	osToken      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]{0,127}$`)
	osRevision   = regexp.MustCompile(`^[0-9][A-Za-z0-9._+:~-]{0,191}$`)
	osAdvisoryID = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9._-]{0,127}$`)
)

// AssessImageReport verifies the subject before projecting only needed OS evidence.
// Returned reasons never contain paths or values read from the supplied files.
func AssessImageReport(s ImageSubject, image model.PlatformImage, evidence model.ImageOSReportEvidence,
	reportBytes, manifest, index []byte) (model.ImageOSAssessment, model.ImageOSAssociation, string) {
	var report trivyReport
	if json.Unmarshal(reportBytes, &report) != nil || report.SchemaVersion != 2 || report.ArtifactType != "container_image" {
		return model.ImageOSAssessment{}, model.ImageOSAssociation{}, "unsupported_trivy_report"
	}
	if !matchesTrivyProvenance(report, evidence) {
		return model.ImageOSAssessment{}, model.ImageOSAssociation{}, "report_scanner_provenance_mismatch"
	}
	a, reason := verifyImageSubject(s, image, report, manifest, index)
	if reason != "" {
		return model.ImageOSAssessment{}, model.ImageOSAssociation{}, reason
	}
	result := model.ImageOSAssessment{ManifestDigest: s.ManifestDigest, Platform: s.Platform, Report: evidence}
	projectTrivyImageOS(&result, report, s, a.IndexDigest)
	return result, a, ""
}

func matchesTrivyProvenance(report trivyReport, evidence model.ImageOSReportEvidence) bool {
	if version := report.Trivy.Version; version != "" && strings.TrimPrefix(version, "v") != strings.TrimPrefix(evidence.ScannerVersion, "v") {
		return false
	}
	if report.CreatedAt == "" {
		return true
	}
	createdAt, err := time.Parse(time.RFC3339Nano, report.CreatedAt)
	scannedAt, _ := time.Parse(time.RFC3339Nano, evidence.ScannedAt)
	return err == nil && createdAt.Equal(scannedAt)
}

func projectTrivyImageOS(out *model.ImageOSAssessment, report trivyReport, s ImageSubject, index string) {
	family, release := report.Metadata.OS.Family, report.Metadata.OS.Name
	out.Status = model.ImageOSIncomplete
	if !osToken.MatchString(family) || !osToken.MatchString(release) || family == "none" || family == "unknown" {
		out.Reasons = []string{"missing_os_release"}
		return
	}
	out.Observed = &model.ImageOSVersion{Distribution: family, Release: release}
	if family != "debian" && family != "alpine" {
		out.Status = model.ImageOSUnsupported
		out.Reasons = []string{"distribution_not_supported"}
		return
	}
	if !strings.HasPrefix(out.Platform, "linux/") {
		out.Reasons = []string{"os_platform_conflict"}
		return
	}
	if !out.Report.Complete {
		out.Reasons = append(out.Reasons, "scan_not_confirmed_unfiltered")
	}
	suffix := " (" + family + " " + release + ")"
	matched := false
	for _, raw := range report.Results {
		var header struct{ Class, Type, Target string }
		err := json.Unmarshal(raw, &header)
		if header.Class != "os-pkgs" {
			continue
		}
		if err != nil {
			out.Reasons = append(out.Reasons, "invalid_os_result")
			continue
		}
		if header.Type != family || !strings.HasSuffix(header.Target, suffix) {
			out.Reasons = append(out.Reasons, "os_result_release_mismatch")
			continue
		}
		ref := strings.TrimSuffix(header.Target, suffix)
		if repository, digest, recognized := reportImageReference(ref); recognized &&
			(repository != s.Repository || digest != "" && digest != s.ManifestDigest && digest != index) {
			out.Reasons = append(out.Reasons, "os_result_subject_mismatch")
			continue
		}
		matched = true
		var section trivyResult
		if json.Unmarshal(raw, &section) != nil {
			out.Reasons = append(out.Reasons, "invalid_os_result")
			continue
		}
		projectTrivyPackages(out, section, family)
	}
	if !matched {
		out.Reasons = append(out.Reasons, "missing_matching_os_result")
	}
	slices.Sort(out.Reasons)
	out.Reasons = slices.Compact(out.Reasons)
	slices.SortFunc(out.Packages, compareOSPackage)
	out.Packages = slices.Compact(out.Packages)
	slices.SortFunc(out.Findings, compareOSFinding)
	out.Findings = slices.Compact(out.Findings)
	if len(out.Reasons) == 0 {
		out.Status = model.ImageOSAssessed
	}
	if out.Status == model.ImageOSAssessed || len(out.Findings) != 0 {
		count := len(out.Findings)
		out.FindingCount = &count
	}
}

const maxProjectionRows = 10_000

func projectTrivyPackages(out *model.ImageOSAssessment, section trivyResult, family string) {
	if len(out.Packages)+len(section.Packages) > maxProjectionRows ||
		len(out.Findings)+len(section.Vulnerabilities) > maxProjectionRows {
		out.Reasons = append(out.Reasons, "os_result_projection_limit")
		return
	}
	if len(section.Packages) == 0 {
		out.Reasons = append(out.Reasons, "missing_os_package_inventory")
		return
	}
	packages := make(map[[2]string][]model.ImageOSPackage)
	byID := make(map[string][]model.ImageOSPackage)
	for _, input := range section.Packages {
		pkg, ok := normalizedTrivyPackage(input)
		if !ok {
			out.Reasons = append(out.Reasons, "invalid_os_package")
			continue
		}
		out.Packages = append(out.Packages, pkg)
		key := [2]string{pkg.Name, pkg.Revision}
		packages[key] = appendDistinctPackage(packages[key], pkg)
		if input.ID != "" {
			byID[input.ID] = appendDistinctPackage(byID[input.ID], pkg)
		}
	}
	for _, vulnerability := range section.Vulnerabilities {
		match := packages[[2]string{vulnerability.PkgName, vulnerability.InstalledVersion}]
		if vulnerability.PkgID != "" {
			match = byID[vulnerability.PkgID]
		}
		if len(match) != 1 || match[0].Name != vulnerability.PkgName || match[0].Revision != vulnerability.InstalledVersion ||
			!osAdvisoryID.MatchString(vulnerability.VulnerabilityID) {
			out.Reasons = append(out.Reasons, "unmatched_os_package_findings")
			continue
		}
		finding := model.ImageOSFinding{Package: match[0], AdvisoryID: vulnerability.VulnerabilityID}
		finding.FixedRevision = vulnerability.FixedVersion
		if finding.FixedRevision != "" && !osRevision.MatchString(finding.FixedRevision) {
			finding.FixedRevision = ""
			out.Reasons = append(out.Reasons, "invalid_fixed_revision")
		}
		finding.Severity = trivySeverity(vulnerability.Severity)
		finding.Source, finding.SourceURL = trivyOSSource(family, vulnerability.DataSource.ID, vulnerability.DataSource.URL)
		if finding.Source == "" {
			finding.Source = "trivy-" + family
			out.Reasons = append(out.Reasons, "missing_vendor_advisory_source")
		}
		out.Findings = append(out.Findings, finding)
	}
}

func appendDistinctPackage(packages []model.ImageOSPackage, pkg model.ImageOSPackage) []model.ImageOSPackage {
	if slices.Contains(packages, pkg) {
		return packages
	}
	return append(packages, pkg)
}

func normalizedTrivyPackage(input trivyPackage) (model.ImageOSPackage, bool) {
	revision := input.Version
	if input.Release != "" {
		revision += "-" + input.Release
	}
	if input.Epoch > 0 {
		revision = strconv.Itoa(input.Epoch) + ":" + revision
	}
	return model.ImageOSPackage{Name: input.Name, Revision: revision, Architecture: input.Arch},
		input.Version != "" && input.Epoch >= 0 && osToken.MatchString(input.Name) && osRevision.MatchString(revision) &&
			(input.Arch == "" || osToken.MatchString(input.Arch))
}

func trivySeverity(value string) string {
	switch severity := strings.ToLower(value); severity {
	case "critical", "high", "medium", "low", "unknown":
		return severity
	default:
		return ""
	}
}

func trivyOSSource(family, id, sourceURL string) (string, string) {
	switch {
	case family == "debian" && (id == "debian" || id == "debian-oval"):
		if slices.Contains([]string{"https://salsa.debian.org/security-tracker-team/security-tracker",
			"https://security-tracker.debian.org/tracker/", "https://www.debian.org/security/oval/"}, sourceURL) {
			return id, sourceURL
		}
		return id, ""
	case family == "alpine" && id == "alpine":
		if sourceURL == "https://secdb.alpinelinux.org/" {
			return id, sourceURL
		}
		return id, ""
	default:
		return "", ""
	}
}

func compareOSPackage(a, b model.ImageOSPackage) int {
	return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Revision, b.Revision), cmp.Compare(a.Architecture, b.Architecture))
}

func compareOSFinding(a, b model.ImageOSFinding) int {
	return cmp.Or(compareOSPackage(a.Package, b.Package), cmp.Compare(a.AdvisoryID, b.AdvisoryID),
		cmp.Compare(a.Source, b.Source), cmp.Compare(a.FixedRevision, b.FixedRevision), cmp.Compare(a.Severity, b.Severity),
		cmp.Compare(a.SourceURL, b.SourceURL))
}
