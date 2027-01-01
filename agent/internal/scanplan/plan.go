// Package scanplan builds and reads deterministic Code Scan remediation plans
// from validated saved Code Scan reports without network or model calls.
package scanplan

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// PlanSchema is the schema identifier of remediation-plan.json.
const PlanSchema = "zazzles.scan.remediation-plan/v1"

// PlanAlgorithm is bumped whenever the same scan produces different plan bytes.
const PlanAlgorithm = 1

// PlanFileName is the canonical filename inside the Code Scan plans folder.
const PlanFileName = "remediation-plan.json"

// Item kinds in Plan.Items.
const (
	KindEntry      = "entry"
	KindFunction   = "function"
	KindSetting    = "setting"
	KindProtection = "protection"
)

// Rework classifications in PlanItem.Rework.
const (
	ReworkLikely       = "likely"
	ReworkNotKnown     = "not_known"
	ReworkNoneExpected = "none_expected"
)

// Worst outcome labels in PlanEntryPoint.Worst.
const (
	WorstConfirmed    = "confirmed"
	WorstPoorPractice = "poor_practice"
	WorstReview       = "review"
	WorstNone         = "none"
)

// Part sides in PlanPart.Side.
const (
	SideServer  = "server"
	SideBrowser = "browser"
)

// Plan is the immutable Code Scan remediation plan saved to remediation-plan.json.
type Plan struct {
	Schema      string           `json:"schema"`
	Algorithm   int              `json:"algorithm"`
	Application string           `json:"application"`
	Scan        ScanInfo         `json:"scan"`
	Parts       []PlanPart       `json:"parts"`
	EntryPoints []PlanEntryPoint `json:"entry_points"`
	Items       []PlanItem       `json:"items"`
	Files       []PlanFile       `json:"files"`
}

// ScanInfo records the provenance of the saved scan that produced the plan.
type ScanInfo struct {
	FindingsSHA256 string `json:"findings_sha256"`
	Commit         string `json:"commit"`
	PartsRecorded  bool   `json:"parts_recorded"`
}

// PlanPart is one server or browser part of the scanned repository.
type PlanPart struct {
	ID     string `json:"id"`
	Folder string `json:"folder"`
	Side   string `json:"side"`
	Name   string `json:"name"`
}

// PlanEntryPoint is one entry point of the scanned application (including those
// without open findings) for per-part progress counts.
type PlanEntryPoint struct {
	Name  string   `json:"name"`
	Kind  string   `json:"kind"`
	Part  string   `json:"part"`
	Worst string   `json:"worst"`
	Items []string `json:"items"`
}

// PlanItem is one unit of remediation work: a setting group, shared function,
// entry point, standalone function, or offered shared protection.
type PlanItem struct {
	ID             string        `json:"id"`
	Number         int           `json:"number"`
	Kind           string        `json:"kind"`
	Shared         bool          `json:"shared"`
	Part           string        `json:"part"`
	Name           string        `json:"name"`
	Findings       []PlanFinding `json:"findings"`
	AlsoFor        []string      `json:"also_for"`
	Covers         []string      `json:"covers"`
	StandsOn       []string      `json:"stands_on"`
	SameFunction   []string      `json:"same_function"`
	SuggestedPhase int           `json:"suggested_phase,omitempty"`
	Rework         string        `json:"rework"`
}

// PlanFinding is one deduplicated operation+type finding or Review item belonging
// to exactly one PlanItem.
type PlanFinding struct {
	ID          string              `json:"id"`
	ScanIDs     []string            `json:"scan_ids"`
	Type        string              `json:"type"`
	Status      string              `json:"status"`
	Strategy    string              `json:"strategy"`
	File        string              `json:"file"`
	Line        int                 `json:"line"`
	Function    string              `json:"function"`
	CodeSHA256  string              `json:"code_sha256"`
	EntryPoints []FindingEntryPoint `json:"entry_points"`
	Carried     bool                `json:"carried,omitempty"`
}

// FindingEntryPoint names one entry point that reaches a PlanFinding and its
// worst status there.
type FindingEntryPoint struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// PlanFile records one file referenced by a finding in the plan and its digest
// from the scan (empty when the scan recorded none).
type PlanFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// MarshalPlan encodes a Plan as deterministic, human-readable JSON without HTML
// escaping.
func MarshalPlan(p Plan) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(p); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// SHA256 returns the lowercase hex SHA-256 digest of bytes.
func SHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
