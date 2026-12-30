package model

import (
	"cmp"
	"slices"
	"strings"
)

// RuntimeOfEcosystem is the runtime of a recognized ecosystem, "" for any other.
func RuntimeOfEcosystem(ecosystem string) string {
	switch {
	case NodeEcosystem(ecosystem):
		return "node"
	case ecosystem == "python" || ecosystem == "php":
		return ecosystem
	case ecosystem == EcosystemMaven || ecosystem == EcosystemGradle || ecosystem == "jvm":
		// jvm is a Gradle project without an inventory: its packages are not audited, its Java is read.
		return "java"
	}
	return ""
}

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
	// SuggestedReason is the target policy's reason for Suggested (newest_maintained, or
	// stepped_down:lts_unrecorded on a snapshot without Node.js LTS starts); Fallback and
	// FallbackEnd name the smallest maintained line with twelve months of support.
	SuggestedReason string `json:"suggested_reason,omitempty"`
	Fallback        string `json:"fallback,omitempty"`
	FallbackEnd     string `json:"fallback_end,omitempty"`
	// Vendor and Sources are Java's: Vendor is not_read while Audit does not look for the
	// publisher of the build, and Sources are the pages that the row's status rests on.
	Vendor       string          `json:"vendor,omitempty"`
	Sources      []RuntimeSource `json:"sources,omitempty"`
	Declarations []string        `json:"declarations"`
	Limits       []string        `json:"limits"`
}

// OpenLevel reports a Java row that names a line while another of its declarations names none that
// is known, so the line is not the whole answer.
func (r RuntimeRow) OpenLevel() bool {
	return r.Runtime == "java" && len(r.Lines) > 0 && slices.Contains(r.Reasons, "unresolved")
}

// RuntimeSource is a page and the day on which the schedule snapshot read it.
type RuntimeSource struct {
	URL       string `json:"url"`
	Retrieved string `json:"retrieved"`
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
	ID          string   `json:"id"`
	Project     string   `json:"project"`
	Runtime     string   `json:"runtime"`
	Source      string   `json:"source"`
	File        string   `json:"file"`
	Line        int      `json:"line,omitempty"`
	Field       string   `json:"field"`
	Environment string   `json:"environment"`
	Context     string   `json:"context"`
	StageRole   string   `json:"stage_role,omitempty"`
	ServerRole  string   `json:"server_role,omitempty"`
	Binding     string   `json:"binding"`
	Declaration string   `json:"declaration"`
	Kind        string   `json:"kind"`
	Normalized  []string `json:"normalized"`
	Marker      string   `json:"marker,omitempty"`
	// ResolvesTo is what a declared name stands for: the image behind the stage that FROM names, or
	// the only version of the matrix key that a setup step names.
	ResolvesTo   string   `json:"resolves_to,omitempty"`
	Ref          string   `json:"ref,omitempty"`
	RecordSHA256 string   `json:"record_sha256,omitempty"`
	Limits       []string `json:"limits"`
}

// Text is what the declaration says about the version: the text that a name stands for, else the
// declared text.
func (d RuntimeDeclaration) Text() string { return cmp.Or(d.ResolvesTo, d.Declaration) }

// RuntimeObservation is a measured release supplied with --runtime-evidence, or the PHP
// version of a --php-runtime-evidence record. Flag names the option that supplied it.
type RuntimeObservation struct {
	Project, Environment, Runtime, Version, Flag, SHA256 string
}

// RuntimeStatusRank orders runtime statuses from the least to the most severe, by their place in
// RuntimeStatuses: a row reports its most severe governing line, and every view states a
// runtime's most severe row. A status outside the list ranks with supported.
func RuntimeStatusRank(status string) int {
	i := slices.Index(RuntimeStatuses, status)
	if i < 0 {
		return 0
	}
	return len(RuntimeStatuses) - 1 - i
}

// RuntimeTally is one runtime's most severe status over the summary rows and the number of rows
// per status. Open counts the rows with an OpenLevel.
type RuntimeTally struct {
	Runtime, Worst string
	Rows, Open     int
	ByStatus       map[string]int
}

// Tallies lists each runtime's tally in runtime name order.
func (r *Runtimes) Tallies() []RuntimeTally {
	if r == nil {
		return nil
	}
	var out []RuntimeTally
	for _, row := range r.Summary {
		i := slices.IndexFunc(out, func(t RuntimeTally) bool { return t.Runtime == row.Runtime })
		if i < 0 {
			out = append(out, RuntimeTally{Runtime: row.Runtime, Worst: row.Status, ByStatus: map[string]int{}})
			i = len(out) - 1
		}
		t := &out[i]
		t.Rows++
		t.ByStatus[row.Status]++
		if row.OpenLevel() {
			t.Open++
		}
		if RuntimeStatusRank(row.Status) > RuntimeStatusRank(t.Worst) {
			t.Worst = row.Status
		}
	}
	slices.SortFunc(out, func(a, b RuntimeTally) int { return strings.Compare(a.Runtime, b.Runtime) })
	return out
}

// RuntimeStatuses lists the runtime statuses from the most to the least severe.
var RuntimeStatuses = []string{"eol", "ending", "unknown", "supported"}

// RuntimeContext is what the report states about a bundle's lifecycle assessment beyond
// findings.runtimes, read from run.json: the command that replayed it, if any, and the time of
// the candidate assessment.
type RuntimeContext struct {
	ReplayedBy, CandidateAssessedAt string
}

// Assessment is the lifecycle assessment marker every view states: "replayed" and the command
// that replayed it when run.json records one, else "fresh". It is never inferred from times.
func (c *RuntimeContext) Assessment() (state, by string) {
	if c != nil && c.ReplayedBy != "" {
		return "replayed", c.ReplayedBy
	}
	return "fresh", ""
}

// DeclarationsByID indexes the declarations by their ID, as summary rows name them.
func (r *Runtimes) DeclarationsByID() map[string]RuntimeDeclaration {
	if r == nil {
		return nil
	}
	out := make(map[string]RuntimeDeclaration, len(r.Declarations))
	for _, d := range r.Declarations {
		out[d.ID] = d
	}
	return out
}
