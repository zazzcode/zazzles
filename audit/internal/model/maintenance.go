package model

// Maintenance records evidence outside the vulnerability advisory gate.
type Maintenance struct {
	AsOf     string          `json:"as_of"`
	Packages []PackageHealth `json:"packages"`
	Runtime  []RuntimeHealth `json:"runtime"`
	Notice   string          `json:"notice,omitempty"`
}

// PackageHealth describes one distinct locked dependency version.
type PackageHealth struct {
	Name                 string `json:"name"`
	Version              string `json:"version"`
	Scope                string `json:"scope"`
	Direct               bool   `json:"direct"`
	Metadata             string `json:"metadata"`
	Published            string `json:"published,omitempty"`
	PublicationSource    string `json:"publication_source,omitempty"`
	ReleaseAgeDays       *int   `json:"release_age_days,omitempty"`
	StaleLockedVersion   bool   `json:"stale_locked_version,omitempty"`
	NoRecentRelease      bool   `json:"no_recent_release,omitempty"`
	LastPublished        string `json:"last_published,omitempty"`
	LastPublishedVersion string `json:"last_published_version,omitempty"`
	Latest               string `json:"latest,omitempty"`
	UpdateSince          string `json:"update_since,omitempty"`
	WithinRange          string `json:"within_range,omitempty"`
	UpdateStatus         string `json:"update_status,omitempty"`
	Overdue              bool   `json:"overdue,omitempty"`
	Deprecated           string `json:"deprecated,omitempty"`
}

// RuntimeHealth identifies one Node.js, Python or PHP runtime declaration of the project and the
// status of the line it names: supported, ending (support ends within twelve months), eol,
// missing_minimum or unknown. EOL is the line's first unsupported day (YYYY-MM-DD) or, when the
// schedule states only the month, month (YYYY-MM).
type RuntimeHealth struct {
	File        string `json:"file"`
	Declaration string `json:"declaration"`
	Version     string `json:"version,omitempty"`
	Status      string `json:"status"`
	EOL         string `json:"eol,omitempty"`
	Source      string `json:"source"`
}
