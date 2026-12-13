package analysis

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"unicode/utf8"
)

const (
	RunSchemaV1         = "zazzles.scan.run/v1"
	RunReportProfile    = "report"
	RunManifestName     = "scan-run.json"
	RunFindingsName     = "findings.json"
	RunManifestMaxBytes = 16 << 20
	RunFindingsMaxBytes = 512 << 20
)

// RunManifest is the recorded integrity envelope for an opt-in saved run.
// The report profile reserves the later sections as explicit null values.
type RunManifest struct {
	Schema   string          `json:"schema"`
	Profile  string          `json:"profile"`
	Producer RunProducer     `json:"producer"`
	Artifact RunArtifact     `json:"artifact"`
	Target   json.RawMessage `json:"target"`
	Scope    json.RawMessage `json:"scope"`
	Coverage json.RawMessage `json:"coverage"`
	Judgment json.RawMessage `json:"judgment"`
	Claims   json.RawMessage `json:"claims"`
	Limits   []string        `json:"limits"`
}

type RunProducer struct {
	ScannerVersion *string `json:"scanner_version"`
	BuildRevision  *string `json:"build_revision"`
	BinarySHA256   *string `json:"binary_sha256"`
}

type RunArtifact struct {
	Path                string `json:"path"`
	Bytes               int64  `json:"bytes"`
	SHA256              string `json:"sha256"`
	SchemaVersion       int    `json:"schema_version"`
	PresentationVersion int    `json:"presentation_version"`
}

// CheckRunJSON reuses the saved report token pass to check original document
// syntax and presentation types separately from cross-record semantics. A
// caller can therefore check exact bytes before interpreting their references.
func CheckRunJSON(data []byte, findings bool) (code string, err error) {
	if !json.Valid(data) || !utf8.Valid(data) || !validSavedSurrogates(data) {
		return "invalid_json", errors.New("invalid JSON document or Unicode")
	}
	kind := reflect.TypeFor[RunManifest]()
	if findings {
		kind = savedReportType
	}
	if err := runJSONTokens(data, kind, false); err != nil {
		if code := runTokenFailure(err); code != "invalid_schema" {
			return code, err
		}
		// A shape failure can precede a wire error. Keep the declared
		// field context on the fallback walk so aliases and indexed
		// ceilings still take precedence over schema failures.
		if wire := runJSONTokens(data, kind, true); wire != nil {
			return runTokenFailure(wire), wire
		}
		return "invalid_schema", err
	}
	return "", nil
}

func runJSONTokens(data []byte, kind reflect.Type, wireOnly bool) error {
	r := savedWireReader{
		decoder:  json.NewDecoder(bytes.NewReader(data)),
		fields:   map[reflect.Type]map[string]savedWireField{},
		wireOnly: wireOnly,
	}
	r.decoder.UseNumber()
	return r.value("$", kind, 1, true)
}

func runTokenFailure(err error) string {
	switch reason := err.Error(); {
	case strings.Contains(reason, "JSON depth"), strings.Contains(reason, "indexed records or references"):
		return "size_limit"
	case strings.Contains(reason, "case alias"), strings.Contains(reason, "duplicate object member"),
		strings.Contains(reason, "malformed"), strings.Contains(reason, "unexpected JSON delimiter"):
		return "invalid_json"
	default:
		return "invalid_schema"
	}
}

// DecodeRunFindings loads native evidence after CheckRunJSON has checked the
// original wire. Reference validation is deliberately left to ValidateSaved so
// callers can verify the artifact binding first.
func DecodeRunFindings(data []byte) (*AnalysisReport, error) {
	header, err := readSavedHeader(data)
	if err != nil {
		return nil, err
	}
	if header.Schema != ReportSchemaVersion || header.Presentation != savedPresentationVersion || header.Origin != "" {
		return nil, errors.New("findings require native schema 4 and presentation 7")
	}
	var r AnalysisReport
	if err := json.Unmarshal(data, (*reportWire)(&r)); err != nil {
		return nil, errors.New("invalid native analysis record field type")
	}
	return &r, nil
}
