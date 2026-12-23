package analysis

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/internal/reportversion"
	"github.com/zazzcode/zazzles/internal/sensitivefields"
)

const (
	savedMaxDepth      = 80
	savedMaxReferences = 1_000_000
)

// ReadSaved reads a saved report of this build. The version marks are
// checked first: a report of another version gets one OtherVersionError, one
// of another shared code rule one OtherRuleError, and neither is read at all. A report of this version is checked on its original
// bytes, decoded and validated.
func ReadSaved(data []byte) (*AnalysisReport, error) {
	header, err := reportversion.ReadHeader(data)
	if err != nil {
		return nil, err
	}
	if err := CheckReportVersion(header); err != nil {
		return nil, err
	}
	if err := validateSavedWire(data); err != nil {
		return nil, err
	}
	var r AnalysisReport
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, errors.New("$: invalid analysis record field type")
	}
	if err := ValidateSaved(&r); err != nil {
		return nil, err
	}
	// Validation binds typed callers without changing persisted edges.
	return &r, nil
}

// CheckSavedVersion reads only the version marks of saved bytes. It returns
// an OtherVersionError for a report of another version, an OtherRuleError for
// one of another shared code rule, another error for bytes without a readable
// header, and nil otherwise.
func CheckSavedVersion(data []byte) error {
	header, err := reportversion.ReadHeader(data)
	if err != nil {
		return err
	}
	return CheckReportVersion(header)
}

var (
	savedReportType = reflect.TypeFor[AnalysisReport]()
	savedRawType    = reflect.TypeFor[json.RawMessage]()
)

// Requirements of the persisted projection. Null collections elsewhere retain
// their writer meaning, since many producers omit optional observations.
var savedRequired = map[reflect.Type][]string{
	savedReportType:                            {"schema_version", "presentation_version", "uses"},
	reflect.TypeFor[Finding]():                 {"id", "use_id", "entry_id", "invocation_context_id", "record_type", "status", "assessment_state"},
	reflect.TypeFor[CandidateUse]():            {"id", "entry_id", "invocation_context_id", "kind", "sink", "assessment"},
	reflect.TypeFor[Assessment]():              {"status"},
	reflect.TypeFor[EntryPoint]():              {"id", "kind", "instance_id", "location"},
	reflect.TypeFor[EntryRegistration]():       {"id", "entry_id", "origin"},
	reflect.TypeFor[DispatchBinding]():         {"id", "entry_id", "registration_id", "mechanism", "resolution"},
	reflect.TypeFor[InvocationContext]():       {"id", "entry_id", "dispatch_binding_id"},
	reflect.TypeFor[Callable]():                {"id", "language", "definition"},
	reflect.TypeFor[Evidence]():                {"kind", "text", "span", "sha256"},
	reflect.TypeFor[Span]():                    {"file", "start_line", "end_line", "start_byte", "end_byte"},
	reflect.TypeFor[Dependency]():              {"source"},
	reflect.TypeFor[ControlEdge]():             {"from", "to", "kind"},
	reflect.TypeFor[Gap]():                     {"kind", "detail", "at"},
	reflect.TypeFor[PathGroupResult]():         {"group", "key", "dependencies", "status"},
	reflect.TypeFor[EvidenceOmission]():        {"kind", "span", "bytes"},
	reflect.TypeFor[Resolution]():              {"question", "question_version", "answer", "verified"},
	reflect.TypeFor[PathGuard]():               {"context"},
	reflect.TypeFor[PathExtractor]():           {"context"},
	reflect.TypeFor[UploadControl]():           {"context"},
	reflect.TypeFor[DeserializationControl]():  {"context"},
	reflect.TypeFor[PathFlow]():                {"dependency"},
	reflect.TypeFor[CommandPath]():             {"dependency"},
	reflect.TypeFor[XSSPath]():                 {"dependency"},
	reflect.TypeFor[InputValueFact]():          {"dependency"},
	reflect.TypeFor[SharedCodeReport]():        {"version", "places", "registrations", "objects", "file_digests", "untied_left_out", "untied_without_object"},
	reflect.TypeFor[Registration]():            {"site_kind", "site", "name", "result_handed", "definition", "runs", "object_id", "object_tie", "entry_ids", "placement", "limits", "lines_left_out"},
	reflect.TypeFor[RegistrationPlacement]():   {"source", "runs", "reach", "group", "order"},
	reflect.TypeFor[PlacementGroup]():          {"by", "object_id", "path", "kind"},
	reflect.TypeFor[RegistrationObject]():      {"id", "label", "binding", "entry_ids", "entries_left_out", "entries_outside_selection", "handed_to", "package_values", "unresolved_values"},
	reflect.TypeFor[ObjectHandedTo]():          {"object_id", "line"},
	reflect.TypeFor[PackageValues]():           {"total", "lines"},
	reflect.TypeFor[FileDigest]():              {"file", "sha256"},
	reflect.TypeFor[SharedPlace]():             {"id", "role", "evidence_kind", "location", "sha256", "title", "counts", "entries", "siblings_without"},
	reflect.TypeFor[SharedPlaceCounts]():       {"entries", "entries_to_repair", "vulnerable", "exposed", "poor_practice", "review", "protected", "not_applicable"},
	reflect.TypeFor[SharedPlaceEntry]():        {"entry_id", "use_ids", "statuses", "input_source_here"},
	reflect.TypeFor[SharedCard]():              {"id", "place_ids", "count_sources", "entries_by_source"},
	reflect.TypeFor[SharedIncludedPage]():      {"place_id", "owner_entry_id", "direct_entry_id"},
	reflect.TypeFor[sensitivefields.Summary](): {"source", "entries", "sha256"},
	reflect.TypeFor[SettingScope]():            {"kind"},
	reflect.TypeFor[Application]():             {"id", "root", "entry_ids"},
	reflect.TypeFor[EnclosingFunction]():       {"id", "name", "span", "sha256"},
}

type savedWireField struct {
	name string
	kind reflect.Type
}

type savedWireReader struct {
	decoder    *json.Decoder
	fields     map[reflect.Type]map[string]savedWireField
	references int
	// The run reader uses this on its error path to finish wire checks
	// after a schema error. Normal saved decoding validates both together.
	wireOnly    bool
	runManifest bool
}

func validateSavedWire(data []byte) error {
	if !utf8.Valid(data) || !validSavedSurrogates(data) {
		return errors.New("$: invalid Unicode in saved analysis JSON")
	}
	reader := savedWireReader{decoder: json.NewDecoder(bytes.NewReader(data)), fields: map[reflect.Type]map[string]savedWireField{}}
	reader.decoder.UseNumber()
	return reader.value("$", savedReportType, 1, true)
}

func (r *savedWireReader) value(path string, ty reflect.Type, depth int, required bool) error {
	token, err := r.decoder.Token()
	if err != nil {
		return fmt.Errorf("%s: malformed JSON value", path)
	}
	if token == nil {
		if required && !r.wireOnly {
			return fmt.Errorf("%s: non-null field is required", path)
		}
		return nil
	}
	for ty != nil && ty.Kind() == reflect.Pointer {
		ty = ty.Elem()
	}
	if ty == savedRawType || ty == reflect.TypeFor[SecretBits]() {
		ty = nil
	}
	if ty == reflect.TypeFor[Location]() {
		// A location of rule 4 is one string of one form (Location).
		text, ok := token.(string)
		if _, valid := parseLocation(text); !r.wireOnly && (!ok || !valid) {
			return fmt.Errorf("%s: a location is a string <file>:<start line>-<end line>@<start byte>-<end byte>", path)
		}
		ty = nil
	}
	if !r.wireOnly && !savedTokenMatches(token, ty) {
		return fmt.Errorf("%s: invalid JSON type", path)
	}
	switch token {
	case json.Delim('{'), json.Delim('['):
		if depth > savedMaxDepth {
			return fmt.Errorf("%s: exceeds JSON depth 80", path)
		}
	case json.Delim('}'), json.Delim(']'):
		return fmt.Errorf("%s: unexpected JSON delimiter", path)
	}
	switch token {
	case json.Delim('{'):
		return r.object(path, ty, depth)
	case json.Delim('['):
		var elem reflect.Type
		indexed := false
		if ty != nil && (ty.Kind() == reflect.Array || ty.Kind() == reflect.Slice) {
			elem = ty.Elem()
			indexed = savedIndexedList(path, elem)
		}
		for i := 0; r.decoder.More(); i++ {
			if indexed {
				if err := r.count(path); err != nil {
					return err
				}
			}
			if err := r.value(path+"["+strconv.Itoa(i)+"]", elem, depth+1, elem != nil); err != nil {
				return err
			}
		}
		if _, err := r.decoder.Token(); err != nil {
			return fmt.Errorf("%s: malformed array", path)
		}
	}
	return nil
}

func (r *savedWireReader) object(path string, ty reflect.Type, depth int) error {
	fields := r.structFields(ty)
	seen := map[string]bool{}
	for r.decoder.More() {
		keyToken, err := r.decoder.Token()
		if err != nil {
			return fmt.Errorf("%s: malformed object member", path)
		}
		key := keyToken.(string)
		field, known := fields[reportversion.FoldKey(key)]
		child := path
		if known {
			child += "." + field.name
			if key != field.name {
				return fmt.Errorf("%s: case alias of a contract field", child)
			}
		}
		if !known && !r.wireOnly && (ty == reflect.TypeFor[SharedPlaceCounts]() || registrationWireType(ty)) {
			// The counts are a closed list: a rule 3 report never holds the
			// combined numbers of an earlier rule beside its own. The rows of
			// rule 4 are closed too. The key is input, so it is quoted and cut.
			return fmt.Errorf("%s: unknown member %.64q", path, key)
		}
		if seen[key] {
			return fmt.Errorf("%s: duplicate object member", child)
		}
		seen[key] = true
		if ty != nil && ty.Kind() == reflect.Map {
			field.kind = ty.Elem()
		}
		required := savedFieldRequired(ty, key) || ty == reflect.TypeFor[map[string]string]() ||
			ty == reflect.TypeFor[map[string]int64]() || ty == reflect.TypeFor[HTTPEntryMetadata]() && key == "prefix_unread"
		if r.runManifest && runCoverageWirePath(path) {
			required = required || known && field.kind.Kind() != reflect.Pointer || ty == reflect.TypeFor[map[string]int]()
		}
		if !r.wireOnly && ((ty == reflect.TypeFor[CandidateUse]() || ty == reflect.TypeFor[SharedCard]()) && key == "function_id" ||
			ty == reflect.TypeFor[EnclosingFunction]() && key == "parent_id" ||
			ty == reflect.TypeFor[Assessment]() && key == "protection_answer") {
			// A writer leaves the reference, or the answer, out when there is none.
			token, err := r.decoder.Token()
			if err == nil && token == nil {
				return fmt.Errorf("%s: non-null field is required", child)
			}
			if text, ok := token.(string); err != nil || !ok || text == "" {
				if key == "protection_answer" && err == nil && ok {
					// No answer is the empty word, so it differs from the
					// one the assessment gives, like any other wrong word.
					return fmt.Errorf("%s: %s", child, protectionAnswerDiffers)
				}
				return fmt.Errorf("%s: non-empty string is required", child)
			}
			continue
		}
		if err := r.value(child, field.kind, depth+1, required); err != nil {
			return err
		}
	}
	if _, err := r.decoder.Token(); err != nil {
		return fmt.Errorf("%s: malformed object", path)
	}
	if !r.wireOnly {
		for _, key := range savedRequired[ty] {
			if !seen[key] {
				return fmt.Errorf("%s.%s: required field is missing", path, key)
			}
		}
	}
	return nil
}

// registrationWireType reports a saved type of rule 4, whose members are a closed list
// (design 2.4: all keys of a row are required, and no other).
func registrationWireType(ty reflect.Type) bool {
	switch ty {
	case reflect.TypeFor[Registration](), reflect.TypeFor[RegistrationPlacement](), reflect.TypeFor[PlacementGroup](),
		reflect.TypeFor[RegistrationObject](), reflect.TypeFor[ObjectHandedTo](), reflect.TypeFor[PackageValues](), reflect.TypeFor[FileDigest]():
		return true
	}
	return false
}

func savedFieldRequired(ty reflect.Type, key string) bool {
	if ty == reflect.TypeFor[SharedPlaceEntry]() && key == "input_source_here" {
		// Present for every entry, and null for every role but a value step.
		return false
	}
	if ty == reflect.TypeFor[Registration]() && (key == "object_id" || key == "placement" || key == "name" || key == "runs") ||
		ty == reflect.TypeFor[RegistrationObject]() && key == "label" ||
		ty == reflect.TypeFor[RegistrationPlacement]() && (key == "group" || key == "order") ||
		ty == reflect.TypeFor[PlacementGroup]() && (key == "object_id" || key == "path") {
		// Present, and null when there is none.
		return false
	}
	for _, required := range savedRequired[ty] {
		if required == key {
			return true
		}
	}
	switch ty {
	case savedReportType:
		return key == "findings" || key == "shared_code" || key == "sensitive_fields" || key == "applications" || key == "functions"
	case reflect.TypeFor[SharedCodeReport]():
		return key == "cards" || key == "included_pages"
	case reflect.TypeFor[CandidateUse]():
		return key == "sensitive_field_entries" || key == "setting_scope" || key == "function_id"
	case reflect.TypeFor[EnclosingFunction]():
		return key == "parent_id" || key == "returned"
	case reflect.TypeFor[SettingScope]():
		return key == "entry_ids" || key == "application_id" || key == "qualifier"
	case reflect.TypeFor[Finding]():
		switch key {
		case "grouped_into", "grouped_use_ids", "linked_use_ids", "related_findings", "strategy":
			return true
		}
	case reflect.TypeFor[Assessment]():
		return key == "deduplicated_from" || key == "request_digest" || key == "finding_status"
	}
	return false
}

func (r *savedWireReader) structFields(ty reflect.Type) map[string]savedWireField {
	if ty == nil || ty.Kind() != reflect.Struct {
		return nil
	}
	if fields := r.fields[ty]; fields != nil {
		return fields
	}
	fields := make(map[string]savedWireField, ty.NumField())
	for i := 0; i < ty.NumField(); i++ {
		field := ty.Field(i)
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" || !field.IsExported() {
			continue
		}
		if name == "" {
			name = field.Name
		}
		fields[reportversion.FoldKey(name)] = savedWireField{name, field.Type}
	}
	r.fields[ty] = fields
	return fields
}

func savedIndexedList(path string, elem reflect.Type) bool {
	for elem.Kind() == reflect.Pointer {
		elem = elem.Elem()
	}
	if elem.Kind() == reflect.Struct {
		return true
	}
	field := path[strings.LastIndexByte(path, '.')+1:]
	switch field {
	case "grouped_use_ids", "linked_use_ids", "related_findings", "server_side_requests",
		"use_ids", "coverage_row_ids", "linked_finding_ids", "resolution_indices", "omission_indices",
		"related_entries", "citation", "cited_ids", "dependencies", "omitted", "controls", "context", "required",
		"eligible_entries", "selected_entries", "check_ids", "siblings_without", "entry_ids", "place_ids", "limits":
		return true
	default:
		return false
	}
}

func (r *savedWireReader) count(path string) error {
	r.references++
	if r.references > savedMaxReferences {
		return fmt.Errorf("%s: exceeds 1000000 indexed records or references", path)
	}
	return nil
}

func savedTokenMatches(token json.Token, ty reflect.Type) bool {
	if ty == nil || ty.Kind() == reflect.Interface {
		return true
	}
	switch value := token.(type) {
	case string:
		return ty.Kind() == reflect.String
	case json.Number:
		kind := ty.Kind()
		switch {
		case kind >= reflect.Int && kind <= reflect.Int64:
			_, err := strconv.ParseInt(string(value), 10, ty.Bits())
			return err == nil
		case kind >= reflect.Uint && kind <= reflect.Uintptr:
			_, err := strconv.ParseUint(string(value), 10, ty.Bits())
			return err == nil
		case kind == reflect.Float32 || kind == reflect.Float64:
			_, err := strconv.ParseFloat(string(value), ty.Bits())
			return err == nil
		default:
			return false
		}
	case bool:
		return ty.Kind() == reflect.Bool
	}
	return token == json.Delim('{') && (ty.Kind() == reflect.Map || ty.Kind() == reflect.Struct) ||
		token == json.Delim('[') && (ty.Kind() == reflect.Slice || ty.Kind() == reflect.Array)
}

// encoding/json replaces malformed surrogate escapes instead of rejecting them.
func validSavedSurrogates(data []byte) bool {
	for i := 0; i < len(data); i++ {
		if data[i] != '\\' {
			continue
		}
		i++
		if i >= len(data) || data[i] != 'u' {
			continue
		}
		// Whole-document syntax was checked by the header decoder.
		n, _ := strconv.ParseUint(string(data[i+1:i+5]), 16, 16)
		i += 4
		switch {
		case n >= 0xd800 && n <= 0xdbff:
			if i+6 >= len(data) || data[i+1] != '\\' || data[i+2] != 'u' {
				return false
			}
			m, _ := strconv.ParseUint(string(data[i+3:i+7]), 16, 16)
			if m < 0xdc00 || m > 0xdfff {
				return false
			}
			i += 6
		case n >= 0xdc00 && n <= 0xdfff:
			return false
		}
	}
	return true
}

// savedText checks a stream as utf8.Valid and validSavedSurrogates check
// whole bytes. It keeps only the bytes of a rune that a write cut and the
// state of an escape that a write cut.
type savedText struct {
	invalid bool
	// rune holds the first n bytes of a rune that the last write cut.
	rune [utf8.UTFMax]byte
	n    int
	// The escape scan of validSavedSurrogates, one byte at a time: the step
	// of the escape it is in, and its hex digits so far.
	step escapeStep
	hex  [4]byte
	hexN int
}

type escapeStep uint8

const (
	escapeNone      escapeStep = iota
	escapeBackslash            // after a backslash
	escapeFirst                // in the hex digits after \u
	escapeNeedSlash            // after a high surrogate: needs \u
	escapeNeedU                // after its backslash: needs u
	escapeSecond               // in the hex digits of the low surrogate
)

func (t *savedText) Write(p []byte) (int, error) {
	if !t.invalid {
		t.utf8(p)
	}
	if !t.invalid {
		t.surrogates(p)
	}
	return len(p), nil
}

// end reports whether the whole stream passed both checks.
func (t *savedText) end() bool {
	// A cut rune at the end is invalid UTF-8. validSavedSurrogates accepts
	// a backslash at the end and rejects an escape that is not finished.
	return !t.invalid && t.n == 0 && (t.step == escapeNone || t.step == escapeBackslash)
}

func (t *savedText) utf8(p []byte) {
	// Finish the rune the last write cut. Its first byte started a rune,
	// so in valid text these bytes are exactly that rune.
	for t.n > 0 && len(p) > 0 {
		t.rune[t.n] = p[0]
		t.n, p = t.n+1, p[1:]
		if utf8.FullRune(t.rune[:t.n]) {
			if !utf8.Valid(t.rune[:t.n]) {
				t.invalid = true
				return
			}
			t.n = 0
		}
	}
	if t.n > 0 {
		return
	}
	// Keep a rune that this write cuts for the next one.
	cut := len(p)
	for i := len(p) - 1; i >= 0 && i >= len(p)-utf8.UTFMax; i-- {
		if utf8.RuneStart(p[i]) {
			if !utf8.FullRune(p[i:]) {
				cut = i
			}
			break
		}
	}
	if !utf8.Valid(p[:cut]) {
		t.invalid = true
		return
	}
	t.n = copy(t.rune[:], p[cut:])
}

func (t *savedText) surrogates(p []byte) {
	for i := 0; i < len(p); i++ {
		c := p[i]
		switch t.step {
		case escapeNone:
			next := bytes.IndexByte(p[i:], '\\')
			if next < 0 {
				return
			}
			i += next
			t.step = escapeBackslash
		case escapeBackslash:
			// The byte after a backslash is consumed whatever it is.
			t.step, t.hexN = escapeNone, 0
			if c == 'u' {
				t.step = escapeFirst
			}
		case escapeFirst, escapeSecond:
			t.hex[t.hexN] = c
			if t.hexN++; t.hexN < len(t.hex) {
				continue
			}
			t.hexN = 0
			n, _ := strconv.ParseUint(string(t.hex[:]), 16, 16)
			switch {
			case t.step == escapeSecond && (n < 0xdc00 || n > 0xdfff):
				t.invalid = true
				return
			case t.step == escapeSecond:
				t.step = escapeNone
			case n >= 0xd800 && n <= 0xdbff:
				t.step = escapeNeedSlash
			case n >= 0xdc00 && n <= 0xdfff:
				t.invalid = true
				return
			default:
				t.step = escapeNone
			}
		case escapeNeedSlash, escapeNeedU:
			if t.step == escapeNeedSlash && c != '\\' || t.step == escapeNeedU && c != 'u' {
				t.invalid = true
				return
			}
			t.step++
		}
	}
}

func runCoverageWirePath(path string) bool {
	return path == "$.coverage" || path == "$.judgment" || strings.HasPrefix(path, "$.coverage.") ||
		strings.HasPrefix(path, "$.judgment.") || strings.HasPrefix(path, "$.claims[")
}
