package analysis

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/internal/reportversion"
)

const (
	RunSchemaV1        = "zazzles.scan.run/v1"
	RunReportProfile   = "report"
	RunInputsProfile   = "inputs"
	RunCoverageProfile = "coverage"
	RunManifestName    = "scan-run.json"
	RunFindingsName    = "findings.json"
	// The manifest has a row for each claim and entry, so it grows with the
	// findings. The Agent reads a pair with the same two limits
	// (agent/internal/codescan/wire.go).
	RunManifestMaxBytes = 128 << 20
	RunFindingsMaxBytes = 512 << 20
)

// RunManifest is the recorded integrity envelope for an opt-in saved run.
// The report profile reserves the later sections as explicit null values.
type RunManifest struct {
	Schema   string      `json:"schema"`
	Profile  string      `json:"profile"`
	Producer RunProducer `json:"producer"`
	Artifact RunArtifact `json:"artifact"`
	Target   *RunTarget  `json:"target"`
	Scope    *RunScope   `json:"scope"`
	Coverage *Coverage   `json:"coverage"`
	Judgment *Judgment   `json:"judgment"`
	Claims   []RunClaim  `json:"claims"`
	Limits   []string    `json:"limits"`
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

// TargetState is a passive observation, separate from the input receipt.
type TargetState struct {
	Revision     *string  `json:"revision"`
	Tree         *string  `json:"tree"`
	ObjectFormat *string  `json:"object_format"`
	Worktree     string   `json:"worktree"`
	Limits       []string `json:"-"`
}

type RunTarget struct {
	RepositoryID *string               `json:"repository_id"`
	Revision     *string               `json:"revision"`
	Tree         *string               `json:"tree"`
	ObjectFormat *string               `json:"object_format"`
	Worktree     string                `json:"worktree"`
	Before       TargetState           `json:"before"`
	After        TargetState           `json:"after"`
	Inputs       []InputObservation    `json:"inputs"`
	InputsSHA256 string                `json:"inputs_sha256"`
	RootChildren []InputDirectoryEntry `json:"root_children"`
}

type RunSelectors struct {
	Entry          *string           `json:"entry"`
	Route          *string           `json:"route"`
	EntryKind      *string           `json:"entry_kind"`
	EntryID        *string           `json:"entry_id"`
	ChecksSHA256   *string           `json:"checks_sha256"`
	CheckIDs       []string          `json:"check_ids"`
	LoggingPrivacy []LoggingCheckPin `json:"logging_privacy_checks,omitempty"`
	OnlyFamilies   []string          `json:"only_families"`
	SkipFamilies   []string          `json:"skip_families"`
	DiscoverRoutes bool              `json:"discover_routes"`
	DiscoveryLimit *int              `json:"discovery_limit"`
}

type RunScope struct {
	Requested       RunSelectors    `json:"requested"`
	RequestedSHA256 string          `json:"requested_sha256"`
	Applied         AppliedRunScope `json:"applied"`
}

type AppliedRunScope struct {
	Entry           *string           `json:"entry"`
	Route           *string           `json:"route"`
	EntryKind       *string           `json:"entry_kind"`
	EntryID         *string           `json:"entry_id"`
	ChecksSHA256    *string           `json:"checks_sha256"`
	CheckIDs        []string          `json:"check_ids"`
	LoggingPrivacy  []LoggingCheckPin `json:"logging_privacy_checks,omitempty"`
	OnlyFamilies    []string          `json:"only_families"`
	SkipFamilies    []string          `json:"skip_families"`
	DiscoverRoutes  bool              `json:"discover_routes"`
	DiscoveryLimit  *int              `json:"discovery_limit"`
	Runners         []string          `json:"runners"`
	EligibleEntries []string          `json:"eligible_entries"`
	SelectedEntries []string          `json:"selected_entries"`
	Exclusions      []InputExclusion  `json:"exclusions"`
}

type InputExclusion struct {
	Stage   string  `json:"stage"`
	Path    *string `json:"path"`
	EntryID *string `json:"entry_id"`
	Reason  string  `json:"reason"`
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
	if err := runJSONTokens(bytes.NewReader(data), kind, false); err != nil {
		if code := runTokenFailure(err); code != "invalid_schema" {
			return code, err
		}
		// A shape failure can precede a wire error. Keep the declared
		// field context on the fallback walk so aliases and indexed
		// ceilings still take precedence over schema failures.
		if wire := runJSONTokens(bytes.NewReader(data), kind, true); wire != nil {
			return runTokenFailure(wire), wire
		}
		return "invalid_schema", err
	}
	return "", nil
}

func runJSONTokens(data io.Reader, kind reflect.Type, wireOnly bool) error {
	r := savedWireReader{
		decoder:     json.NewDecoder(data),
		fields:      map[reflect.Type]map[string]savedWireField{},
		wireOnly:    wireOnly,
		runManifest: kind == reflect.TypeFor[RunManifest](),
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

// DecodeRunFindings loads the evidence of a report of this build after the
// caller has checked its version (CheckSavedVersion) and CheckRunJSON has
// checked the original wire. It reads the bytes once. Reference validation,
// with the decoded version marks, is deliberately left to ValidateSaved so
// callers can verify the artifact binding first.
func DecodeRunFindings(data []byte) (*AnalysisReport, error) {
	var r AnalysisReport
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, errors.New("invalid analysis record field type")
	}
	return &r, nil
}

// The stream checks of a run's findings are for a writer that checks the
// file it has just published without holding its bytes. Each reads one pass
// over the bytes and accepts only what the byte checks accept for the same
// bytes. They give no codes: on any failure the caller reads the bytes and
// runs the byte checks, which give the code and the message.

// RunFindingsHeadFrom reports whether CheckSavedVersion and the document
// checks of CheckRunJSON(data, true) (JSON, UTF-8 and surrogate escapes)
// accept the bytes of r.
func RunFindingsHeadFrom(r io.Reader) bool {
	var text savedText
	tee := io.TeeReader(r, &text)
	header, err := reportversion.ReadHeaderFrom(tee)
	if err != nil || CheckReportVersion(header) != nil {
		return false
	}
	// The header reader reads to the end; this only makes sure.
	if _, err := io.Copy(io.Discard, tee); err != nil {
		return false
	}
	return text.end()
}

// RunFindingsWireFrom reports whether the token checks of
// CheckRunJSON(data, true) accept the bytes of r. RunFindingsHeadFrom checks
// the document.
func RunFindingsWireFrom(r io.Reader) bool {
	return runJSONTokens(r, savedReportType, false) == nil
}

// DecodeRunFindingsFrom is DecodeRunFindings on a stream: the same decoder
// and options, without one buffer of the whole document. Legacy error
// reporting is off because it checks the whole value before decoding it,
// which holds the whole document. Off, it changes only errors: some are
// raised at once instead of after the value, and none is dropped. The
// report types use no option that it changes otherwise (`string` tags).
// Equal strings share one copy: a report repeats the same texts many times.
func DecodeRunFindingsFrom(r io.Reader) (*AnalysisReport, error) {
	var report AnalysisReport
	texts := map[string]string{}
	shared := jsonv2.UnmarshalFromFunc(func(d *jsontext.Decoder, s *string) error {
		if d.PeekKind() != '"' {
			return errors.ErrUnsupported // the default: null and type errors as before
		}
		token, err := d.ReadToken()
		if err != nil {
			return err
		}
		text := token.String()
		if known, ok := texts[text]; ok {
			text = known
		} else {
			texts[text] = text
		}
		*s = text
		return nil
	})
	if err := jsonv2.UnmarshalRead(r, &report, json.DefaultOptionsV1(), json.ReportErrorsWithLegacySemantics(false),
		jsonv2.WithUnmarshalers(shared)); err != nil {
		return nil, errors.New("invalid analysis record field type")
	}
	return &report, nil
}

// RunCanonicalJSON writes compact, key-sorted JSON with a final LF.
func RunCanonicalJSON(value any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return nil, err
	}
	dec := json.NewDecoder(&b)
	dec.UseNumber()
	var mapped any
	if err := dec.Decode(&mapped); err != nil {
		return nil, err
	}
	b.Reset()
	if err := enc.Encode(mapped); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func RunSelectorsDigest(selectors RunSelectors) string {
	data, err := RunCanonicalJSON(selectors)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(bytes.TrimSuffix(data, []byte("\n"))))
}

// SafeInputLabel permits opaque recorded IDs and avoids path or URL syntax.
func SafeInputLabel(value string, limit int) bool {
	if value == "" || len(value) > limit || strings.Contains(value, "..") {
		return false
	}
	for i, b := range []byte(value) {
		if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' {
			continue
		}
		if i == 0 || !strings.ContainsRune("._:-", rune(b)) {
			return false
		}
	}
	return true
}

func SafeInputRoute(value string) bool {
	return len(value) <= 256 && strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") &&
		!strings.ContainsAny(value, "\\?#") && strings.IndexFunc(value, func(c rune) bool { return c < ' ' || c == 127 }) < 0 && utf8.ValidString(value)
}
