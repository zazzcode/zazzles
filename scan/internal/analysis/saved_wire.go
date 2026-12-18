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

	"github.com/zazzcode/zazzles/internal/sensitivefields"
)

const (
	savedPresentationVersion = 7
	savedMaxDepth            = 80
	savedMaxReferences       = 1_000_000
)

// ReadSaved classifies original wire versions before invoking the historical
// decoder. Only an original v4/p7 report without legacy provenance is native.
func ReadSaved(data []byte) (*AnalysisReport, error) {
	header, err := readSavedHeader(data)
	if err != nil {
		return nil, err
	}
	if header.Schema < 1 || header.Schema > ReportSchemaVersion {
		return nil, errors.New("schema_version: expected saved analysis schema 1, 2, 3 or 4")
	}
	if header.Origin != "" && header.Schema < 3 {
		return nil, errors.New("source_schema_version: expected recorded legacy origin 1 or 2")
	}
	native := header.Schema == ReportSchemaVersion && header.Presentation == savedPresentationVersion && header.Origin == ""
	var r AnalysisReport
	if native {
		if err := validateSavedWire(data); err != nil {
			return nil, err
		}
		// Decode into the wire alias so validation can report a redacted field
		// path before the compatibility decoder can bind caller metadata.
		if err := json.Unmarshal(data, (*reportWire)(&r)); err != nil {
			return nil, errors.New("$: invalid native analysis record field type")
		}
		if err := ValidateSaved(&r); err != nil {
			return nil, err
		}
		// Validation binds typed callers without changing persisted edges.
		return &r, nil
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, errors.New("uses: expected a non-null uses array and valid analysis records")
	}
	return &r, nil
}

type savedHeader struct {
	Schema, Presentation int
	Origin               string
}

// Classify only exact discriminator names. This scan skips nested values
// without imposing the native limits on historical documents.
func readSavedHeader(data []byte) (savedHeader, error) {
	var header savedHeader
	if !json.Valid(data) {
		return header, errors.New("$: malformed saved analysis JSON")
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 || data[0] != '{' {
		return header, errors.New("$: expected saved analysis object")
	}
	seen := map[string]bool{}
	for i := skipSavedSpace(data, 1); data[i] != '}'; i = skipSavedSpace(data, i+1) {
		end := endSavedString(data, i)
		var key string
		raw := data[i:end]
		if bytes.IndexByte(raw, '\\') >= 0 {
			_ = json.Unmarshal(raw, &key)
		} else {
			key = string(raw[1 : len(raw)-1])
		}
		i = skipSavedSpace(data, skipSavedSpace(data, end)+1)
		end = endSavedValue(data, i)
		if err := header.record(seen, key, data[i:end]); err != nil {
			return header, err
		}
		i = skipSavedSpace(data, end)
		if data[i] == '}' {
			break
		}
	}
	return header, nil
}

func (h *savedHeader) record(seen map[string]bool, key string, raw []byte) error {
	var target *int
	switch savedFoldKey(key) {
	case "schema_version":
		target = &h.Schema
	case "presentation_version":
		target = &h.Presentation
	case "source_schema_version":
	default:
		return nil
	}
	if canonical := savedFoldKey(key); canonical != key || seen[canonical] {
		return fmt.Errorf("%s: duplicate discriminator or case alias", canonical)
	}
	seen[key] = true
	if target == nil {
		if len(raw) != 1 || raw[0] != '1' && raw[0] != '2' {
			return errors.New("source_schema_version: expected recorded legacy origin 1 or 2")
		}
		h.Origin = string(raw)
		return nil
	}
	n, err := strconv.Atoi(string(raw))
	if err != nil {
		return fmt.Errorf("%s: expected integer version", key)
	}
	*target = n
	return nil
}

func savedFoldKey(key string) string {
	// encoding/json's fold also maps the Unicode long s and Kelvin sign to
	// their ASCII equivalents. ToLower handles Kelvin but not long s.
	return strings.ReplaceAll(strings.ToLower(key), "ſ", "s")
}

func skipSavedSpace(data []byte, i int) int {
	for i < len(data) && (data[i] == ' ' || data[i] == '\t' || data[i] == '\n' || data[i] == '\r') {
		i++
	}
	return i
}

func endSavedString(data []byte, i int) int {
	for i++; data[i] != '"'; i++ {
		if data[i] == '\\' {
			i++
		}
	}
	return i + 1
}

func endSavedValue(data []byte, i int) int {
	switch data[i] {
	case '"':
		return endSavedString(data, i)
	case '[', '{':
		depth := 1
		for i++; depth > 0; i++ {
			switch data[i] {
			case '"':
				i = endSavedString(data, i) - 1
			case '[', '{':
				depth++
			case ']', '}':
				depth--
			}
		}
		return i
	default:
		for data[i] != ',' && data[i] != '}' && skipSavedSpace(data, i) == i {
			i++
		}
		return i
	}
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
	reflect.TypeFor[SharedCodeReport]():        {"version", "places"},
	reflect.TypeFor[SharedPlace]():             {"id", "role", "evidence_kind", "location", "sha256", "title", "counts", "entries", "siblings_without"},
	reflect.TypeFor[SharedPlaceCounts]():       {"entries", "entries_with_finding", "findings", "review", "protected", "not_applicable"},
	reflect.TypeFor[SharedPlaceEntry]():        {"entry_id", "use_ids", "statuses", "input_source_here"},
	reflect.TypeFor[SharedCard]():              {"id", "place_ids"},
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
		field, known := fields[savedFoldKey(key)]
		child := path
		if known {
			child += "." + field.name
			if key != field.name {
				return fmt.Errorf("%s: case alias of a contract field", child)
			}
		}
		if seen[key] {
			return fmt.Errorf("%s: duplicate object member", child)
		}
		seen[key] = true
		if ty != nil && ty.Kind() == reflect.Map {
			field.kind = ty.Elem()
		}
		if !r.wireOnly && (ty == savedReportType && (key == "practice" || key == "client_entries" || key == "source_schema_version") ||
			ty == reflect.TypeFor[CandidateUse]() && (key == "route_id" || key == "client_id")) {
			return fmt.Errorf("%s: native report includes a legacy field", path)
		}
		required := savedFieldRequired(ty, key) || ty == reflect.TypeFor[map[string]string]() ||
			ty == reflect.TypeFor[map[string]int64]()
		if r.runManifest && runCoverageWirePath(path) {
			required = required || known && field.kind.Kind() != reflect.Pointer || ty == reflect.TypeFor[map[string]int]()
		}
		if !r.wireOnly && (ty == reflect.TypeFor[CandidateUse]() || ty == reflect.TypeFor[SharedCard]()) && key == "function_id" {
			// A writer leaves the reference out when there is none.
			token, err := r.decoder.Token()
			if err == nil && token == nil {
				return fmt.Errorf("%s: non-null field is required", child)
			}
			if text, ok := token.(string); err != nil || !ok || text == "" {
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

func savedFieldRequired(ty reflect.Type, key string) bool {
	if ty == reflect.TypeFor[SharedPlaceEntry]() && key == "input_source_here" {
		// Present for every entry, and null for every role but a value step.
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
		fields[savedFoldKey(name)] = savedWireField{name, field.Type}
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
		"eligible_entries", "selected_entries", "check_ids", "siblings_without", "entry_ids", "place_ids":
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

func runCoverageWirePath(path string) bool {
	return path == "$.coverage" || path == "$.judgment" || strings.HasPrefix(path, "$.coverage.") ||
		strings.HasPrefix(path, "$.judgment.") || strings.HasPrefix(path, "$.claims[")
}
