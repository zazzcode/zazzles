package report

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/reportversion"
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

// HTMLRunPair renders the saved report and manifest validated together. Paths
// must name the two fixed siblings explicitly.
func HTMLRunPair(w io.Writer, findingsPath, manifestPath string) error {
	files, err := openExplicitRunFiles(findingsPath, manifestPath)
	if err != nil {
		return err
	}
	defer files.root.Close()
	pair, err := readValidatedRun(files, nil)
	if err != nil {
		return err
	}
	return HTMLSaved(w, pair.saved, &pair.manifest)
}

type validatedRun struct {
	summary  RunSummary
	saved    *analysis.AnalysisReport
	manifest analysis.RunManifest
}

// afterOpen is a per-call test seam for changes during the bounded read.
func validateRunFiles(files runFiles, afterOpen func(name string)) (RunSummary, error) {
	pair, err := readValidatedRun(files, afterOpen)
	return pair.summary, err
}

func readValidatedRun(files runFiles, afterOpen func(name string)) (validatedRun, error) {
	read := func(name string, limit int64) (runFile, error) {
		return files.read(name, limit, func() {
			if afterOpen != nil {
				afterOpen(name)
			}
		})
	}
	manifest, err := read(analysis.RunManifestName, analysis.RunManifestMaxBytes)
	if err != nil {
		return validatedRun{}, err
	}
	findings, err := read(analysis.RunFindingsName, analysis.RunFindingsMaxBytes)
	if err != nil {
		return validatedRun{}, err
	}
	if err := files.checkSnapshots(manifest, findings); err != nil {
		return validatedRun{}, err
	}
	return checkedRunBytes(manifest.data, findings.data)
}

func validateRunBytes(manifestBytes, findings []byte) (RunSummary, error) {
	pair, err := checkedRunBytes(manifestBytes, findings)
	return pair.summary, err
}

func checkedRunBytes(manifestBytes, findings []byte) (validatedRun, error) {
	var pair validatedRun
	// The version comes first: a report of another version or of another
	// shared code rule gets the one message, not a failure on a detail, such
	// as a key the other rule did not write, that hides the reason.
	// Any other header error is kept and returned where the decode of the
	// findings stands, so codes and their order stay; the bytes are read
	// once.
	header := analysis.CheckSavedVersion(findings)
	if reportversion.IsRescan(header) {
		return pair, header
	}
	mCode, mErr := analysis.CheckRunJSON(manifestBytes, false)
	if mErr != nil && mCode != "invalid_schema" {
		return pair, runProblem(mCode, mErr)
	}
	fCode, fErr := analysis.CheckRunJSON(findings, true)
	if fErr != nil && fCode != "invalid_schema" {
		return pair, runProblem(fCode, fErr)
	}
	if mErr != nil {
		return pair, runProblem(mCode, mErr)
	}
	m, err := decodeRunManifest(manifestBytes)
	if err != nil {
		return pair, err
	}
	if fErr != nil {
		return pair, runProblem(fCode, fErr)
	}
	if header != nil {
		return pair, runProblem("invalid_schema", header)
	}
	saved, err := analysis.DecodeRunFindings(findings)
	if err != nil {
		return pair, runProblem("invalid_schema", err)
	}
	return boundRun(manifestBytes, m, saved, int64(len(findings)), fmt.Sprintf("%x", sha256.Sum256(findings)))
}

// boundRun is the rest of checkedRunBytes once the findings are decoded: the
// binding of their size and digest and the checks of the decoded pair.
func boundRun(manifestBytes []byte, m analysis.RunManifest, saved *analysis.AnalysisReport, size int64, digest string) (validatedRun, error) {
	var pair validatedRun
	if m.Artifact.Bytes != size || m.Artifact.SHA256 != digest {
		return pair, runFormat("digest_mismatch", "recorded findings size or digest differs")
	}
	if err := analysis.ValidateSaved(saved); err != nil {
		// A report of another shared code rule is not valid for this build:
		// the one message of the exports names the rule and asks for a
		// rescan.
		if other := (*analysis.OtherRuleError)(nil); errors.As(err, &other) {
			return pair, err
		}
		return pair, runProblem("invalid_reference", err)
	}
	if err := validateInputFindings(m, saved); err != nil {
		return pair, err
	}
	if err := ValidateSavedGroups(saved); err != nil {
		return pair, runProblem("invalid_reference", err)
	}
	if m.Profile == analysis.RunCoverageProfile {
		if err := validateRunCoverage(m, saved); err != nil {
			return pair, runProblem("invalid_reference", err)
		}
	}
	pair.summary = RunSummary{
		Schema: m.Schema, Profile: m.Profile, Limits: m.Limits,
		ManifestSHA256: fmt.Sprintf("%x", sha256.Sum256(manifestBytes)), FindingsSHA256: digest,
	}
	pair.saved, pair.manifest = saved, m
	return pair, nil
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
	if err := analysis.CheckReportVersion(analysis.ReportHeader{SchemaVersion: &a.SchemaVersion, PresentationVersion: &a.PresentationVersion}); err != nil {
		return err
	}
	if a.Path != analysis.RunFindingsName || a.Bytes < 0 || !runDigestValid(a.SHA256) {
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
	case analysis.RunInputsProfile, analysis.RunCoverageProfile:
		return validateInputsProfile(m, false)
	case analysis.RunReportProfile:
	default:
		return runFormat("invalid_schema", "unknown run profile")
	}
	if m.Target != nil || m.Scope != nil {
		return runFormat("invalid_schema", "report profile requires unrecorded target and scope")
	}
	if m.Coverage != nil || m.Judgment != nil || m.Claims != nil {
		return runFormat("invalid_schema", "report profile requires explicit unknown sections")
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
	return analysis.RunCanonicalJSON(m)
}

func runStatError(err error) error {
	if errors.Is(err, os.ErrNotExist) {
		return runFormat("incomplete_pair", "required run directory or artifact is absent")
	}
	return runFormat("unsafe_file", "run directory or artifact cannot be read safely")
}
