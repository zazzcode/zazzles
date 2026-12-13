package model

// Runtimes is the lifecycle view of every recognized project's runtime declarations:
// findings.runtimes. It is derived only from the bundle's saved declarations, its saved
// schedule snapshot and the assessment instant, and never counts as a finding.
type Runtimes struct {
	Algorithm    string               `json:"algorithm"`
	AssessedAt   string               `json:"assessed_at"`
	Schedule     RuntimeScheduleState `json:"schedule"`
	Summary      []RuntimeRow         `json:"summary"`
	Declarations []RuntimeDeclaration `json:"declarations"`
	Limits       []string             `json:"limits"`
}

// RuntimeScheduleState identifies the schedule snapshot and its age at the assessment instant.
// Retrieved is empty for a snapshot without a retrieval date.
type RuntimeScheduleState struct {
	ID        string `json:"id"`
	SHA256    string `json:"sha256"`
	Retrieved string `json:"retrieved,omitempty"`
	AgeDays   *int   `json:"age_days,omitempty"`
}

// RuntimeRow summarizes one project's runtime in one environment and context.
type RuntimeRow struct {
	Project      string          `json:"project"`
	Ecosystem    string          `json:"ecosystem"`
	Runtime      string          `json:"runtime"`
	Environment  string          `json:"environment"`
	Context      string          `json:"context"`
	Status       string          `json:"status"`
	Reasons      []string        `json:"reasons"`
	Governing    string          `json:"governing"`
	Lines        []RuntimeLine   `json:"lines"`
	Listed       []RuntimeListed `json:"listed"`
	Conflict     bool            `json:"conflict"`
	Suggested    string          `json:"suggested,omitempty"`
	SuggestedEnd string          `json:"suggested_end,omitempty"`
	Declarations []string        `json:"declarations"`
	Limits       []string        `json:"limits"`
}

// RuntimeLine is the support status of one governing line at the assessment instant.
type RuntimeLine struct {
	Line        string `json:"line"`
	Status      string `json:"status"`
	End         string `json:"end,omitempty"`
	Precision   string `json:"precision,omitempty"`
	Provisional bool   `json:"provisional"`
}

// RuntimeListed is a line a row's declarations name without governing the row.
type RuntimeListed struct {
	Line string `json:"line"`
	Kind string `json:"kind"`
}

// RuntimeDeclaration is one runtime declaration with its provenance. File is target-relative
// and empty for a measured release; RecordSHA256 is the digest of a measured-release record.
type RuntimeDeclaration struct {
	ID           string   `json:"id"`
	Project      string   `json:"project"`
	Runtime      string   `json:"runtime"`
	Source       string   `json:"source"`
	File         string   `json:"file"`
	Line         int      `json:"line,omitempty"`
	Field        string   `json:"field"`
	Environment  string   `json:"environment"`
	Context      string   `json:"context"`
	StageRole    string   `json:"stage_role,omitempty"`
	ServerRole   string   `json:"server_role,omitempty"`
	Binding      string   `json:"binding"`
	Declaration  string   `json:"declaration"`
	Kind         string   `json:"kind"`
	Normalized   []string `json:"normalized"`
	Marker       string   `json:"marker,omitempty"`
	Ref          string   `json:"ref,omitempty"`
	RecordSHA256 string   `json:"record_sha256,omitempty"`
	Limits       []string `json:"limits"`
}

// RuntimeObservation is a measured release supplied with --runtime-evidence, or the PHP
// version of a --php-runtime-evidence record. Flag names the option that supplied it.
type RuntimeObservation struct {
	Project, Environment, Runtime, Version, Flag, SHA256 string
}
