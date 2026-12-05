package model

const (
	ImageOSNoReport    = "no-report"
	ImageOSInvalid     = "invalid-association"
	ImageOSUnsupported = "unsupported-distribution"
	ImageOSIncomplete  = "incomplete-scan"
	ImageOSAssessed    = "assessed"
)

// ImageOSReport keeps declaration hints and concrete image assessments separate.
type ImageOSReport struct {
	TableSHA256  string               `json:"lifecycle_table_sha256"`
	TableChecked string               `json:"lifecycle_table_checked"`
	Declarations []ImageOSDeclaration `json:"declarations,omitempty"`
	Subjects     []ImageOSAssessment  `json:"subjects,omitempty"`
	Issues       []ImageOSIssue       `json:"issues,omitempty"`
}

type ImageOSDeclaration struct {
	ImageID  string          `json:"image_id"`
	Declared *ImageOSVersion `json:"declared,omitempty"`
	Status   string          `json:"status,omitempty"` // Present when no subject is available.
	Reason   string          `json:"reason,omitempty"`
}

type ImageOSVersion struct {
	Distribution string           `json:"distribution"`
	Release      string           `json:"release"`
	Lifecycle    ImageOSLifecycle `json:"lifecycle"`
}

type ImageOSLifecycle struct {
	Status      string `json:"status"`
	SupportEnds string `json:"support_ends,omitempty"`
	Source      string `json:"source,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

type ImageOSAssessment struct {
	ManifestDigest string                `json:"manifest_digest"`
	Platform       string                `json:"platform"`
	Status         string                `json:"status"`
	Reasons        []string              `json:"reasons,omitempty"`
	Observed       *ImageOSVersion       `json:"observed,omitempty"`
	Report         ImageOSReportEvidence `json:"report"`
	Associations   []ImageOSAssociation  `json:"associations"`
	Packages       []ImageOSPackage      `json:"packages,omitempty"`
	Findings       []ImageOSFinding      `json:"findings,omitempty"`
	FindingCount   *int                  `json:"finding_count,omitempty"` // Zero is recorded only when assessed.
}

type ImageOSReportEvidence struct {
	SHA256            string `json:"sha256"`
	ScannerVersion    string `json:"scanner_version"`
	ScannedAt         string `json:"scanned_at"`
	DatabaseUpdatedAt string `json:"database_updated_at,omitempty"`
	Complete          bool   `json:"complete"`
}

type ImageOSAssociation struct {
	ImageID       string   `json:"image_id"`
	BindingSHA256 string   `json:"binding_sha256"`
	IndexDigest   string   `json:"index_digest,omitempty"`
	Checks        []string `json:"checks"`
}

type ImageOSPackage struct {
	Name         string `json:"name"`
	Revision     string `json:"revision"`
	Architecture string `json:"architecture,omitempty"`
}

type ImageOSFinding struct {
	Package       ImageOSPackage `json:"package"`
	AdvisoryID    string         `json:"advisory_id"`
	FixedRevision string         `json:"fixed_revision,omitempty"`
	Severity      string         `json:"severity,omitempty"`
	Source        string         `json:"source"`
	SourceURL     string         `json:"source_url,omitempty"`
}

type ImageOSIssue struct {
	ImageID string `json:"image_id,omitempty"`
	Status  string `json:"status"`
	Reason  string `json:"reason"`
}
