package report

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// RunSummary describes an internally consistent pair. It gives no evidence
// qualification beyond integrity and recoverability of the recorded report.
type RunSummary struct {
	Schema         string   `json:"schema"`
	ManifestSHA256 string   `json:"manifest_sha256"`
	FindingsSHA256 string   `json:"findings_sha256"`
	Profile        string   `json:"profile"`
	Limits         []string `json:"limits"`
}

func runProblem(code string, reason error) error {
	return fmt.Errorf("%s: %w", code, reason)
}

func runFormat(code, reason string) error {
	return runProblem(code, errors.New(reason))
}

// ValidateRun reads the exact two siblings and validates them as one pair.
func ValidateRun(dir string) (RunSummary, error) {
	files, err := openRunFiles(dir)
	if err != nil {
		return RunSummary{}, err
	}
	defer files.root.Close()
	return validateRunFiles(files, nil)
}

// afterOpen is a per-call test seam for changes during the bounded read.
func validateRunFiles(files runFiles, afterOpen func(name string)) (RunSummary, error) {
	read := func(name string, limit int64) (runFile, error) {
		return files.read(name, limit, func() {
			if afterOpen != nil {
				afterOpen(name)
			}
		})
	}
	manifest, err := read(analysis.RunManifestName, analysis.RunManifestMaxBytes)
	if err != nil {
		return RunSummary{}, err
	}
	findings, err := read(analysis.RunFindingsName, analysis.RunFindingsMaxBytes)
	if err != nil {
		return RunSummary{}, err
	}
	if err := files.checkSnapshots(manifest, findings); err != nil {
		return RunSummary{}, err
	}
	return validateRunBytes(manifest.data, findings.data)
}

func validateRunBytes(manifestBytes, findings []byte) (RunSummary, error) {
	var summary RunSummary
	mCode, mErr := analysis.CheckRunJSON(manifestBytes, false)
	if mErr != nil && mCode != "invalid_schema" {
		return summary, runProblem(mCode, mErr)
	}
	fCode, fErr := analysis.CheckRunJSON(findings, true)
	if fErr != nil && fCode != "invalid_schema" {
		return summary, runProblem(fCode, fErr)
	}
	if mErr != nil {
		return summary, runProblem(mCode, mErr)
	}
	m, err := decodeRunManifest(manifestBytes)
	if err != nil {
		return summary, err
	}
	if fErr != nil {
		return summary, runProblem(fCode, fErr)
	}
	saved, err := analysis.DecodeRunFindings(findings)
	if err != nil {
		return summary, runProblem("invalid_schema", err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(findings))
	if m.Artifact.Bytes != int64(len(findings)) || m.Artifact.SHA256 != digest {
		return summary, runFormat("digest_mismatch", "recorded findings size or digest differs")
	}
	if err := analysis.ValidateSaved(saved); err != nil {
		return summary, runProblem("invalid_reference", err)
	}
	if err := ValidateSavedGroups(saved); err != nil {
		return summary, runProblem("invalid_reference", err)
	}
	return RunSummary{
		Schema: m.Schema, Profile: m.Profile, Limits: m.Limits,
		ManifestSHA256: fmt.Sprintf("%x", sha256.Sum256(manifestBytes)), FindingsSHA256: digest,
	}, nil
}

func decodeRunManifest(data []byte) (analysis.RunManifest, error) {
	var m analysis.RunManifest
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return m, runFormat("invalid_schema", "invalid manifest record")
	}
	if !runExactFields(fields, "schema", "profile", "producer", "artifact", "target", "scope", "coverage", "judgment", "claims", "limits") {
		return m, runFormat("invalid_schema", "manifest keys do not match the contract")
	}
	for _, item := range []struct {
		field string
		keys  []string
	}{
		{"producer", []string{"scanner_version", "build_revision", "binary_sha256"}},
		{"artifact", []string{"path", "bytes", "sha256", "schema_version", "presentation_version"}},
	} {
		var nested map[string]json.RawMessage
		if err := json.Unmarshal(fields[item.field], &nested); err != nil || !runExactFields(nested, item.keys...) {
			return m, runFormat("invalid_schema", item.field+" keys do not match the contract")
		}
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return m, runFormat("invalid_schema", "manifest cannot be decoded")
	}
	if err := validateRunManifest(m); err != nil {
		return m, err
	}
	canonical, err := canonicalRunJSON(m)
	if err != nil || !bytes.Equal(canonical, data) {
		return m, runFormat("invalid_schema", "manifest bytes are not canonical")
	}
	return m, nil
}

func runExactFields(fields map[string]json.RawMessage, keys ...string) bool {
	if len(fields) != len(keys) {
		return false
	}
	for _, key := range keys {
		if _, ok := fields[key]; !ok {
			return false
		}
	}
	return true
}

func validateRunManifest(m analysis.RunManifest) error {
	if m.Schema != analysis.RunSchemaV1 {
		return runFormat("invalid_schema", "unsupported run schema")
	}
	a := m.Artifact
	if a.Path != analysis.RunFindingsName || a.Bytes < 0 || !runDigestValid(a.SHA256) ||
		a.SchemaVersion != analysis.ReportSchemaVersion || a.PresentationVersion != 7 {
		return runFormat("invalid_schema", "artifact metadata is invalid")
	}
	if a.Bytes > analysis.RunFindingsMaxBytes {
		return runFormat("size_limit", "recorded findings size exceeds limit")
	}
	if !runIdentityValid(m.Producer.ScannerVersion) || !runIdentityValid(m.Producer.BuildRevision) ||
		m.Producer.BinarySHA256 != nil && !runDigestValid(*m.Producer.BinarySHA256) {
		return runFormat("invalid_schema", "producer metadata is invalid")
	}
	switch m.Profile {
	case "inputs", "coverage":
		return runFormat("unsupported_profile", "run profile is reserved")
	case analysis.RunReportProfile:
	default:
		return runFormat("invalid_schema", "unknown run profile")
	}
	for _, section := range []json.RawMessage{m.Target, m.Scope, m.Coverage, m.Judgment, m.Claims} {
		if len(section) != 0 && string(section) != "null" {
			return runFormat("invalid_schema", "report profile requires explicit unknown sections")
		}
	}
	if !slices.Equal(m.Limits, reportRunLimits(m.Producer)) {
		return runFormat("invalid_schema", "report profile limits must match recorded unknown sections")
	}
	return nil
}

func reportRunLimits(p analysis.RunProducer) []string {
	limits := make([]string, 0, 5)
	if p.BinarySHA256 == nil {
		limits = append(limits, "binary_sha256_unknown")
	}
	if p.BuildRevision == nil {
		limits = append(limits, "build_revision_unknown")
	}
	limits = append(limits, "coverage_unrecorded", "inputs_unrecorded")
	if p.ScannerVersion == nil {
		limits = append(limits, "scanner_version_unknown")
	}
	return limits
}

func runIdentityValid(value *string) bool {
	if value == nil {
		return true
	}
	s := *value
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for i, c := range []byte(s) {
		if ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9') {
			continue
		}
		if i == 0 || !strings.ContainsRune("._+-", rune(c)) {
			return false
		}
	}
	return true
}

func runDigestValid(digest string) bool {
	if len(digest) != sha256.Size*2 || strings.ToLower(digest) != digest {
		return false
	}
	_, err := hex.DecodeString(digest)
	return err == nil
}

// Encode through ordinary maps so nested object order uses UTF-8 keys even
// when a typed struct declares them in a different order.
func canonicalRunJSON(m analysis.RunManifest) ([]byte, error) {
	var raw bytes.Buffer
	writer := json.NewEncoder(&raw)
	writer.SetEscapeHTML(false)
	if err := writer.Encode(m); err != nil {
		return nil, err
	}
	var value any
	reader := json.NewDecoder(&raw)
	reader.UseNumber()
	if err := reader.Decode(&value); err != nil {
		return nil, err
	}
	raw.Reset()
	if err := writer.Encode(value); err != nil {
		return nil, err
	}
	return raw.Bytes(), nil
}

func runStatError(err error) error {
	if errors.Is(err, os.ErrNotExist) {
		return runFormat("incomplete_pair", "required run directory or artifact is absent")
	}
	return runFormat("unsafe_file", "run directory or artifact cannot be read safely")
}
