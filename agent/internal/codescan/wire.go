// Package codescan imports saved Code Scan records without executing their content.
package codescan

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const Schema = "zazzles.agent.scan-intake/v1"

const (
	maxRequest    = 32 << 20
	maxResponse   = 64 << 20
	maxManifest   = 128 << 20 // RunManifestMaxBytes of the scanner
	maxFindings   = 512 << 20
	maxGitOutput  = 16 << 20
	maxCaptures   = 64
	maxPairBytes  = int64(2) << 30
	maxReferences = 1_000_000
)

type Request struct {
	Schema          string         `json:"schema"`
	BundleDir       string         `json:"bundle_dir"`
	Mode            string         `json:"mode"`
	Repository      string         `json:"repository,omitempty"`
	RepositoryID    string         `json:"repository_id,omitempty"`
	Revision        string         `json:"revision,omitempty"`
	Tree            string         `json:"tree,omitempty"`
	FindingsSHA256  string         `json:"findings_sha256,omitempty"`
	ManifestSHA256  string         `json:"manifest_sha256,omitempty"`
	ScannerSHA256   string         `json:"scanner_sha256,omitempty"`
	ScopeSHA256     string         `json:"scope_sha256,omitempty"`
	InputsSHA256    string         `json:"inputs_sha256,omitempty"`
	RunID           string         `json:"run_id,omitempty"`
	ObjectiveSHA256 string         `json:"objective_sha256,omitempty"`
	ExpectedScope   *AppliedScope  `json:"expected_scope,omitempty"`
	CarryForward    []CarryRequest `json:"carry_forward,omitempty"`
}

func checkRequestKeys(raw []byte) error {
	return checkExactKeys(raw, reflect.TypeFor[Request](), true)
}

func readRequestKey(decoder *json.Decoder, key string, mode *string) error {
	token, err := decoder.Token()
	value, ok := token.(string)
	if err != nil || !ok {
		return errors.New("invalid_schema: invalid request mode or repository identity")
	}
	if key == "mode" {
		*mode = value
	} else if !safeLabel(value, 256) {
		return errors.New("invalid_schema: invalid repository identity")
	}
	return nil
}

func validateRequestKeys(mode string, seen map[string]bool) error {
	if mode != "inspect" {
		return nil
	}
	for key := range seen {
		if !oneOf(key, "schema", "bundle_dir", "mode", "repository_id", "carry_forward") {
			return errors.New("invalid_schema: inspect request contains a bind field")
		}
	}
	return nil
}

type ScopePolicy struct {
	Entry          *string      `json:"entry"`
	Route          *string      `json:"route"`
	EntryKind      *string      `json:"entry_kind"`
	EntryID        *string      `json:"entry_id"`
	ChecksSHA256   *string      `json:"checks_sha256"`
	LoggingPrivacy []loggingPin `json:"logging_privacy_checks,omitempty"`
	CheckIDs       []string     `json:"check_ids"`
	OnlyFamilies   []string     `json:"only_families"`
	SkipFamilies   []string     `json:"skip_families"`
	DiscoverRoutes bool         `json:"discover_routes"`
	DiscoveryLimit *int         `json:"discovery_limit"`
}

type AppliedScope struct {
	ScopePolicy
	Runners         []string    `json:"runners"`
	EligibleEntries []string    `json:"eligible_entries"`
	SelectedEntries []string    `json:"selected_entries"`
	Exclusions      []Exclusion `json:"exclusions"`
}

type Exclusion struct {
	Stage   string  `json:"stage"`
	Path    *string `json:"path"`
	EntryID *string `json:"entry_id"`
	Reason  string  `json:"reason"`
}

type Pins struct {
	RunID           *string `json:"run_id"`
	RepositoryID    *string `json:"repository_id"`
	Revision        *string `json:"revision"`
	Tree            *string `json:"tree"`
	FindingsSHA256  string  `json:"findings_sha256"`
	ManifestSHA256  *string `json:"manifest_sha256"`
	ScannerSHA256   *string `json:"scanner_sha256"`
	ScopeSHA256     *string `json:"scope_sha256"`
	InputsSHA256    *string `json:"inputs_sha256"`
	ObjectiveSHA256 *string `json:"objective_sha256"`
}

type CarryRequest struct {
	OriginBundleDir     *string `json:"origin_bundle_dir"`
	Origin              Pins    `json:"origin"`
	WorkID              string  `json:"work_id"`
	FindingID           string  `json:"finding_id"`
	UseID               string  `json:"use_id"`
	EntryID             string  `json:"entry_id"`
	InvocationContextID string  `json:"invocation_context_id"`
	DispatchBindingID   string  `json:"dispatch_binding_id"`
	ClaimKind           string  `json:"claim_kind"`
	TicketRef           *string `json:"ticket_ref"`
}

type Intake struct {
	Schema       string           `json:"schema"`
	Kind         string           `json:"kind"`
	Binding      string           `json:"binding"`
	Pins         Pins             `json:"pins"`
	Items        []Item           `json:"items"`
	Judgments    []intakeJudgment `json:"judgments,omitzero"`
	Counts       Counts           `json:"counts"`
	CarryForward []CarryResult    `json:"carry_forward"`
	Holds        []Hold           `json:"holds"`
	NextSteps    []string         `json:"next_steps"`
}

type Counts struct {
	ContextualUses       int            `json:"contextual_uses"`
	FindingsByStatus     map[string]int `json:"findings_by_status"`
	Representatives      int            `json:"representatives"`
	FoldedMembers        int            `json:"folded_members"`
	PracticeObservations int            `json:"practice_observations"`
	SelectedEntries      int            `json:"selected_entries"`
	ReportGaps           int            `json:"report_gaps"`
	UsesWithGaps         int            `json:"uses_with_gaps"`
	Repair               int            `json:"repair"`
	Investigate          int            `json:"investigate"`
	Preserve             int            `json:"preserve"`
	Context              int            `json:"context"`
}

type Item struct {
	WorkID              string      `json:"work_id"`
	FindingID           string      `json:"finding_id"`
	UseID               string      `json:"use_id"`
	EntryID             string      `json:"entry_id"`
	InvocationContextID string      `json:"invocation_context_id"`
	DispatchBindingID   string      `json:"dispatch_binding_id"`
	CallerID            string      `json:"caller_id"`
	Kind                string      `json:"kind"`
	Status              string      `json:"status"`
	Action              string      `json:"action"`
	AssessmentState     string      `json:"assessment_state"`
	GroupedInto         *string     `json:"grouped_into"`
	LinkedFindingIDs    []string    `json:"linked_finding_ids"`
	Blockers            []Blocker   `json:"blockers"`
	Declaration         *Coordinate `json:"declaration"`
	Caller              *Coordinate `json:"caller"`
	Operation           *Coordinate `json:"operation"`
	Claim               Claim       `json:"claim"`
}

type Claim struct {
	Version         string   `json:"version"`
	Kind            *string  `json:"kind"`
	CheckID         *string  `json:"check_id"`
	ComponentSHA256 *string  `json:"component_sha256"`
	OperationKind   *string  `json:"operation_kind"`
	OperationSHA256 *string  `json:"operation_sha256"`
	OperandRoles    []string `json:"operand_roles"`
	Unknowns        []string `json:"unknowns"`
}

type Coordinate struct {
	FileID    string `json:"file_id"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
	StartByte int    `json:"start_byte"`
	EndByte   int    `json:"end_byte"`
}

type Blocker struct {
	Ledger string `json:"ledger"`
	Index  int    `json:"index"`
	Kind   string `json:"kind"`
}

type Hold struct {
	Subject string `json:"subject"`
	Reason  string `json:"reason"`
}

type CarryResult struct {
	Origin    Pins    `json:"origin"`
	WorkID    string  `json:"work_id"`
	FindingID string  `json:"finding_id"`
	TicketRef *string `json:"ticket_ref"`
	State     string  `json:"state"`
	Item      *Item   `json:"item"`
}

type budget struct {
	captures   int
	bytes      int64
	references int
}

func (b *budget) add(n int) error {
	if n < 0 || n > maxReferences-b.references {
		return errors.New("size_limit: indexed relations exceed limit")
	}
	b.references += n
	return nil
}

func digest(raw []byte) string { return fmt.Sprintf("%x", sha256.Sum256(raw)) }

func framedDigest(fields ...string) string {
	h := sha256.New()
	for _, field := range fields {
		var size [8]byte
		binary.BigEndian.PutUint64(size[:], uint64(len(field)))
		h.Write(size[:])
		io.WriteString(h, field)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func isHex(v string, n int) bool { return len(v) == n && strings.Trim(v, "0123456789abcdef") == "" }
func nonempty(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}
func str(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func safeLabel(s string, n int) bool {
	if s == "" || len(s) > n || strings.Contains(s, "..") {
		return false
	}
	for i, c := range []byte(s) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
			continue
		}
		if i == 0 || !strings.ContainsRune("._:-", rune(c)) {
			return false
		}
	}
	return true
}

func canonical(v any) ([]byte, error) {
	// Reflecting through JSON enforces sorted object keys even across structs.
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var value any
	if err := d.Decode(&value); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(value); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func foldedKey(v string) string {
	return strings.Map(func(c rune) rune {
		for f := unicode.SimpleFold(c); f != c; f = unicode.SimpleFold(f) {
			if f < c {
				return foldedRune(c, f)
			}
		}
		return c
	}, v)
}

func foldedRune(start, best rune) rune {
	for f := unicode.SimpleFold(best); f != start; f = unicode.SimpleFold(f) {
		if f < best {
			best = f
		}
	}
	return best
}

func uniqueJSON(raw []byte, b *budget) error {
	if !utf8.Valid(raw) || !json.Valid(raw) || !pairedJSONSurrogates(raw) {
		return errors.New("invalid_json: malformed document")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	return jsonValue(d, b, 0)
}

// encoding/json replaces unpaired surrogate escapes. Check the original bytes
// after validating JSON syntax so identifiers retain their exact wire values.
func pairedJSONSurrogates(raw []byte) bool {
	for i := 0; i < len(raw); i++ {
		if raw[i] != '\\' {
			continue
		}
		i++
		if raw[i] != 'u' {
			continue
		}
		n, _ := strconv.ParseUint(string(raw[i+1:i+5]), 16, 16)
		i += 4
		switch {
		case n >= 0xd800 && n <= 0xdbff:
			if i+6 >= len(raw) || raw[i+1] != '\\' || raw[i+2] != 'u' {
				return false
			}
			next, _ := strconv.ParseUint(string(raw[i+3:i+7]), 16, 16)
			if next < 0xdc00 || next > 0xdfff {
				return false
			}
			i += 6
		case n >= 0xdc00 && n <= 0xdfff:
			return false
		}
	}
	return true
}

func jsonValue(d *json.Decoder, b *budget, depth int) error {
	if depth > 80 {
		return errors.New("size_limit: JSON depth exceeds limit")
	}
	t, err := d.Token()
	if err != nil {
		return errors.New("invalid_json: malformed member")
	}
	switch t {
	case json.Delim('{'):
		keys := map[string]bool{}
		for d.More() {
			k, err := d.Token()
			if err != nil {
				return errors.New("invalid_json: malformed key")
			}
			key := foldedKey(k.(string))
			if keys[key] {
				return errors.New("invalid_json: duplicate or aliased key")
			}
			keys[key] = true
			if err := jsonValue(d, b, depth+1); err != nil {
				return err
			}
		}
	case json.Delim('['):
		for d.More() {
			if err := b.add(1); err != nil {
				return err
			}
			if err := jsonValue(d, b, depth+1); err != nil {
				return err
			}
		}
	default:
		return nil
	}
	_, err = d.Token()
	return err
}

func strictJSON(raw []byte, v any, b *budget) error {
	if err := uniqueJSON(raw, b); err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return errors.New("invalid_schema: request fields or types are invalid")
	}
	return nil
}

func sortedSet(s []string) bool {
	for i, v := range s {
		if v == "" || i > 0 && s[i-1] >= v {
			return false
		}
	}
	return s != nil
}

func canonicalSet(s []string) []string { slices.Sort(s); return slices.Compact(s) }
