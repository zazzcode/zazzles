package model

// Platform records static declarations and the version evidence evaluated for them.
type Platform struct {
	AsOf          string                  `json:"as_of"`
	TableSHA256   string                  `json:"table_sha256"`
	Images        []PlatformImage         `json:"images"`
	ImageOS       *ImageOSReport          `json:"image_os,omitempty"`
	Drivers       []PlatformDriver        `json:"drivers"`
	Services      []PlatformService       `json:"services"`
	Compatibility []PlatformCompatibility `json:"compatibility"`
	Connections   []PlatformConnection    `json:"connections,omitempty"`
	PHPRuntimes   []PHPRuntimeEvidence    `json:"php_runtimes,omitempty"`
	Limits        []string                `json:"limits,omitempty"`
}

type PlatformImage struct {
	ID          string `json:"id"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Source      string `json:"source"`
	Environment string `json:"environment"`
	Name        string `json:"name,omitempty"`
	Role        string `json:"role"`
	Reference   string `json:"reference,omitempty"`
	Repository  string `json:"repository,omitempty"`
	Tag         string `json:"tag,omitempty"`
	Digest      string `json:"digest,omitempty"`
	Platform    string `json:"platform,omitempty"`
	State       string `json:"state"`
	Reason      string `json:"reason,omitempty"`
}

type PlatformConnection struct {
	Project     string `json:"project"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Environment string `json:"environment"`
	Product     string `json:"product"`
	ImageID     string `json:"image_id,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

type PlatformDriver struct {
	Project             string `json:"project"`
	Ecosystem           string `json:"ecosystem"`
	Product             string `json:"product"`
	Package             string `json:"package"`
	Version             string `json:"version,omitempty"`
	Scope               string `json:"scope,omitempty"`
	Input               string `json:"input"`
	Marker              string `json:"marker,omitempty"`
	Role                string `json:"role"`
	Runtime             string `json:"runtime,omitempty"`
	RuntimeVersion      string `json:"runtime_version,omitempty"`
	RuntimeInput        string `json:"runtime_input,omitempty"`
	RuntimeConstraint   string `json:"runtime_constraint,omitempty"`
	ExtensionConstraint string `json:"extension_constraint,omitempty"`
	RuntimeOverride     string `json:"runtime_override,omitempty"`
	ExtensionOverride   string `json:"extension_override,omitempty"`
	PublisherStatus     string `json:"publisher_status,omitempty"`
	Published           string `json:"published,omitempty"`
	ReleaseAgeDays      *int   `json:"release_age_days,omitempty"`
	OldLockedRelease    bool   `json:"old_locked_release,omitempty"`
	Reason              string `json:"reason,omitempty"`
}

type PHPRuntimeEvidence struct {
	Project     string `json:"project"`
	Environment string `json:"environment"`
	PHP         string `json:"php,omitempty"`
	ExtMongoDB  string `json:"ext_mongodb,omitempty"`
	SHA256      string `json:"sha256,omitempty"`
}

type PlatformService struct {
	ImageID     string `json:"image_id"`
	Product     string `json:"product"`
	Environment string `json:"environment"`
	Version     string `json:"version,omitempty"`
	Status      string `json:"status"`
	EndOfLife   string `json:"end_of_life,omitempty"`
	Reason      string `json:"reason,omitempty"`
	Source      string `json:"source,omitempty"`
	Checked     string `json:"checked,omitempty"`
}

type PlatformCompatibility struct {
	Project         string `json:"project"`
	Package         string `json:"package"`
	DriverVersion   string `json:"driver_version,omitempty"`
	Candidate       bool   `json:"candidate"`
	ImageID         string `json:"image_id"`
	Environment     string `json:"environment"`
	Server          string `json:"server,omitempty"`
	Association     string `json:"association"`
	Status          string `json:"status"`
	RuntimeStatus   string `json:"runtime_status,omitempty"`
	ExtensionStatus string `json:"extension_status,omitempty"`
	Reason          string `json:"reason,omitempty"`
	Source          string `json:"source,omitempty"`
	RuntimeSource   string `json:"runtime_source,omitempty"`
	RuntimeBasis    string `json:"runtime_basis,omitempty"`
	ExtensionSource string `json:"extension_source,omitempty"`
	Checked         string `json:"checked,omitempty"`
}
