package model

// Enrichment records advisory-source evidence separately from the audit tool's fields.
type Enrichment struct {
	Aliases   []string     `json:"aliases"`
	OSV       *OSVDetail   `json:"osv,omitempty"`
	NVD       []NVDDetail  `json:"nvd,omitempty"`
	KEV       []KEVEntry   `json:"kev,omitempty"`
	EPSS      []EPSSScore  `json:"epss,omitempty"`
	Status    SourceStatus `json:"status"`
	CVEStatus []CVESources `json:"cve_status,omitempty"`
}

// EnrichedDetails reports whether advisory_details means the findings carry advisory
// enrichment and ordering: "enabled" after lookups, or "cached" and "partial" after an offline
// run the shared cache answered. Every reader of advisory_details uses it.
func EnrichedDetails(details string) bool {
	return details == "enabled" || details == "cached" || details == "partial"
}

// CachedAnswer reports whether an offline run answered any of the advisory's lookups from
// the shared cache.
func (e *Enrichment) CachedAnswer() bool {
	if e == nil {
		return false
	}
	for _, state := range []string{e.Status.OSV, e.Status.NVD, e.Status.KEV, e.Status.EPSS} {
		if state == "cached" {
			return true
		}
	}
	return false
}

type SourceStatus struct {
	OSV     string            `json:"osv"`
	NVD     string            `json:"nvd"`
	KEV     string            `json:"kev"`
	EPSS    string            `json:"epss"`
	Reasons map[string]string `json:"reasons,omitempty"`
}

type CVESources struct {
	CVE  string `json:"cve"`
	NVD  string `json:"nvd"`
	KEV  string `json:"kev"`
	EPSS string `json:"epss"`
}

type Mechanism struct {
	Text        string `json:"text"`
	SourceField string `json:"source_field"`
}

type AffectedSymbol struct {
	Name        string `json:"name"`
	SourceField string `json:"source_field"`
	Provider    string `json:"provider,omitempty"`
}

type CVSSScore struct {
	Version   string   `json:"version"`
	BaseScore *float64 `json:"base_score,omitempty"`
	Severity  string   `json:"severity,omitempty"`
	Vector    string   `json:"vector"`
	Source    string   `json:"source"`
}

type Reference struct {
	URL  string   `json:"url"`
	Type string   `json:"type,omitempty"`
	Tags []string `json:"tags,omitempty"`
}

type OSVRange struct {
	Type   string          `json:"type"`
	Repo   string          `json:"repo,omitempty"`
	Events []OSVRangeEvent `json:"events"`
}

type OSVRangeEvent struct {
	Introduced   string `json:"introduced,omitempty"`
	Fixed        string `json:"fixed,omitempty"`
	LastAffected string `json:"last_affected,omitempty"`
	Limit        string `json:"limit,omitempty"`
}

type OSVAffected struct {
	Ecosystem string     `json:"ecosystem"`
	Package   string     `json:"package"`
	Versions  []string   `json:"versions,omitempty"`
	Ranges    []OSVRange `json:"ranges,omitempty"`
	// Record is the alias whose own OSV record holds the entry; empty for the detail's record.
	Record string `json:"record,omitempty"`
}

type OSVDetail struct {
	ID              string           `json:"id"`
	Mechanism       *Mechanism       `json:"mechanism,omitempty"`
	AffectedSymbols []AffectedSymbol `json:"affected_symbols,omitempty"`
	CWE             []string         `json:"cwe,omitempty"`
	Severity        string           `json:"severity,omitempty"`
	CVSS            []CVSSScore      `json:"cvss,omitempty"`
	Affected        []OSVAffected    `json:"affected,omitempty"`
	// AliasRecords lists the aliases whose own OSV records were looked up. It is set when the
	// detail's record names no fixed release for the installed version.
	AliasRecords []string    `json:"alias_records,omitempty"`
	References   []Reference `json:"references,omitempty"`
}

type FixedRelease struct {
	Version     string `json:"version"`
	SourceField string `json:"source_field"`
}

type NVDDetail struct {
	CVE             string           `json:"cve"`
	URL             string           `json:"url"`
	AnalysisStatus  string           `json:"analysis_status"`
	Published       string           `json:"published"`
	LastModified    string           `json:"last_modified"`
	Mechanism       *Mechanism       `json:"mechanism,omitempty"`
	AffectedSymbols []AffectedSymbol `json:"affected_symbols,omitempty"`
	FixedRelease    *FixedRelease    `json:"fixed_release,omitempty"`
	CWE             []string         `json:"cwe,omitempty"`
	CVSS            []CVSSScore      `json:"cvss,omitempty"`
	References      []Reference      `json:"references,omitempty"`
}

type KEVEntry struct {
	CVE            string `json:"cve"`
	Listed         bool   `json:"listed"`
	CatalogVersion string `json:"catalog_version"`
	DateAdded      string `json:"date_added,omitempty"`
	DueDate        string `json:"due_date,omitempty"`
	RansomwareUse  string `json:"ransomware_use,omitempty"`
	RequiredAction string `json:"required_action,omitempty"`
}

type EPSSScore struct {
	CVE        string  `json:"cve"`
	Score      float64 `json:"score"`
	Percentile float64 `json:"percentile"`
	Date       string  `json:"date"`
}

type Ordering struct {
	Score  *float64 `json:"score,omitempty"`
	Source string   `json:"source"`
	Band   string   `json:"band"`
}
