// Package reportversion owns the version marks of a saved report: the numbers
// this build writes and reads, the reading of the marks, and the one message
// that Code Scan and the remediation Agent give for a report of another
// schema, presentation or shared code rule. Each reader supports the report
// its own build writes: given another version it names what it found and asks
// for a rescan, and it converts nothing. Both readers use this package, so it
// imports neither of them.
package reportversion

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// The versions this build writes and reads. A change to one is a change of
// both tools.
const (
	// SchemaVersion is the schema_version of findings.json.
	SchemaVersion = 4
	// PresentationVersion is the presentation_version of findings.json.
	PresentationVersion = 7
	// SharedCodeRule is the version of the shared code rule, saved as
	// shared_code.version. Rule 4 (step 06) adds the registered functions;
	// rule 5 (step 07) gives one card to each function that two or more entries
	// stand behind, counts the entries behind a registered definition toward it
	// and names the sources of each card's count.
	// analysis.SharedCodeRuleVersion is its alias in the scanner.
	SharedCodeRule = 5
)

// Header holds the version marks of a saved report: the marks that say
// which build's form the report has. A nil mark is an absent key.
type Header struct {
	SchemaVersion, PresentationVersion *int
	// HasSourceSchemaVersion says that the report has source_schema_version,
	// a mark that no build writes any more. The key is the mark: any value,
	// null or a string included, is another version. SourceSchemaVersion is
	// its value when that is an integer, and nil otherwise.
	HasSourceSchemaVersion bool
	SourceSchemaVersion    *int
	// HasSharedCode says that the report has a shared_code object, and
	// SharedCodeRule is its version, the shared code rule, or nil when the
	// object has no version key. A report without shared code has no rule
	// to check.
	HasSharedCode  bool
	SharedCodeRule *int
}

// OtherVersionError is the one message for a saved report of another version
// than this build writes. A reader never converts such a report: it names the
// version it found and asks for a rescan. Found and Want are integer texts,
// never other text of the file. An empty Want means that this build reads
// reports without the mark; an empty Found is then a mark whose value is not
// an integer, and otherwise an absent mark.
type OtherVersionError struct{ Field, Found, Want string }

func (e *OtherVersionError) Error() string {
	found := "no " + e.Field
	switch {
	case e.Found != "":
		found = e.Field + " " + e.Found
	case e.Want == "":
		found = e.Field
	}
	want := "reports without " + e.Field
	if e.Want != "" {
		want = e.Field + " " + e.Want
	}
	return fmt.Sprintf("this report has %s; this build reads %s: rescan the application with this build", found, want)
}

// OtherRuleError is the one message for a report whose shared code was saved
// under another rule than the one this reader reads. No card, view, notice,
// inspection or packet is derived from such a report. NoRule is shared code
// without a version key: like an absent schema_version it is another
// version, not a malformed report.
type OtherRuleError struct {
	Version, Want int
	NoRule        bool
}

func (e *OtherRuleError) Error() string {
	found := "under rule " + strconv.Itoa(e.Version)
	if e.NoRule {
		found = "without a rule number"
	}
	return fmt.Sprintf("shared code of this report was saved %s; this build reads rule %d: rescan the application with this build", found, e.Want)
}

// Check returns an OtherVersionError for a report whose version marks differ
// from SchemaVersion and PresentationVersion, or that has
// source_schema_version, then an OtherRuleError for shared code of another
// rule or without a rule number, and nil otherwise. Readers call it on the
// header before any other check, so an older report is never refused for a
// detail that hides the reason: the keys of a record are checked only in a
// report whose every version mark is this build's.
func Check(h Header) error {
	for _, mark := range []struct {
		field string
		found *int
		want  int
	}{
		{"schema_version", h.SchemaVersion, SchemaVersion},
		{"presentation_version", h.PresentationVersion, PresentationVersion},
	} {
		if mark.found == nil || *mark.found != mark.want {
			return &OtherVersionError{Field: mark.field, Found: markText(mark.found), Want: strconv.Itoa(mark.want)}
		}
	}
	if h.HasSourceSchemaVersion {
		return &OtherVersionError{Field: "source_schema_version", Found: markText(h.SourceSchemaVersion)}
	}
	if h.HasSharedCode {
		if h.SharedCodeRule == nil {
			return &OtherRuleError{Want: SharedCodeRule, NoRule: true}
		}
		return CheckRule(*h.SharedCodeRule)
	}
	return nil
}

// CheckRule returns an OtherRuleError for shared code saved under another rule
// than SharedCodeRule, and nil otherwise.
func CheckRule(version int) error {
	if version != SharedCodeRule {
		return &OtherRuleError{Version: version, Want: SharedCodeRule}
	}
	return nil
}

// IsRescan reports whether err asks for a rescan: a report of another
// version or of another shared code rule.
func IsRescan(err error) bool {
	var version *OtherVersionError
	var rule *OtherRuleError
	return errors.As(err, &version) || errors.As(err, &rule)
}

func markText(n *int) string {
	if n == nil {
		return ""
	}
	return strconv.Itoa(*n)
}

// ReadHeader reads the version marks of a saved report by their exact names:
// the three marks of the report and the version of its shared_code object.
// It skips other nested values without the limits of a reader's wire check,
// which runs only on a report of this version. A repeated mark, a case alias
// of a mark, or a schema, presentation or shared code mark that is not an
// integer (null included) is an error. A shared_code that is null or not an
// object carries no rule: the reader's wire check decides about it.
func ReadHeader(data []byte) (Header, error) {
	var header Header
	if !json.Valid(data) {
		return header, errors.New("$: malformed saved analysis JSON")
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 || data[0] != '{' {
		return header, errors.New("$: expected saved analysis object")
	}
	seen := map[string]bool{}
	err := eachMember(data, func(key string, raw []byte) error {
		return recordMark(&header, seen, key, raw)
	})
	return header, err
}

// eachMember calls visit with each key and raw value of the JSON object that
// data starts with, in order, and stops at the first error. The caller has
// checked that data is valid JSON.
func eachMember(data []byte, visit func(key string, raw []byte) error) error {
	for i := skipSpace(data, 1); data[i] != '}'; i = skipSpace(data, i+1) {
		end := endString(data, i)
		var key string
		raw := data[i:end]
		if bytes.IndexByte(raw, '\\') >= 0 {
			_ = json.Unmarshal(raw, &key)
		} else {
			key = string(raw[1 : len(raw)-1])
		}
		i = skipSpace(data, skipSpace(data, end)+1)
		end = endValue(data, i)
		if err := visit(key, data[i:end]); err != nil {
			return err
		}
		i = skipSpace(data, end)
		if data[i] == '}' {
			break
		}
	}
	return nil
}

// ReadHeaderFrom is ReadHeader for a reader that does not hold the whole
// report: it reads r to its end and keeps only the marks. For the same bytes
// it returns what ReadHeader returns.
func ReadHeaderFrom(r io.Reader) (Header, error) {
	var header Header
	d := jsontext.NewDecoder(r, jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true))
	// ReadHeader checks the whole document before any mark, so a mark error
	// counts only once the rest has been read as valid JSON.
	markErr, err := streamMarks(d, &header)
	if err == nil {
		if _, err = d.ReadToken(); err == io.EOF {
			return header, markErr
		}
	}
	return Header{}, errors.New("$: malformed saved analysis JSON")
}

// streamMarks is eachMember with recordMark on a stream. It skips every
// value but the marks, and after the first mark error it only reads on.
func streamMarks(d *jsontext.Decoder, h *Header) (markErr, err error) {
	if d.PeekKind() != '{' {
		return errors.New("$: expected saved analysis object"), d.SkipValue()
	}
	if _, err := d.ReadToken(); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for d.PeekKind() != '}' {
		name, err := d.ReadToken()
		if err != nil {
			return nil, err
		}
		key, mark := name.String(), false
		if markErr == nil {
			mark, markErr = checkMark(seen, key)
		}
		switch {
		case !mark || markErr != nil:
			err = d.SkipValue()
		case key == "shared_code":
			markErr, err = streamRule(d, h)
		default:
			var raw jsontext.Value
			if raw, err = d.ReadValue(); err == nil {
				markErr = recordNumber(h, key, raw)
			}
		}
		if err != nil {
			return nil, err
		}
	}
	_, err = d.ReadToken()
	return markErr, err
}

// streamRule is recordRule on a stream: it reads only the version of the
// shared_code object and skips its other members.
func streamRule(d *jsontext.Decoder, h *Header) (markErr, err error) {
	if d.PeekKind() != '{' {
		return nil, d.SkipValue()
	}
	h.HasSharedCode = true
	if _, err := d.ReadToken(); err != nil {
		return nil, err
	}
	seen := false
	for d.PeekKind() != '}' {
		name, err := d.ReadToken()
		if err != nil {
			return nil, err
		}
		key := name.String()
		if markErr != nil || FoldKey(key) != "version" {
			if err := d.SkipValue(); err != nil {
				return nil, err
			}
			continue
		}
		raw, err := d.ReadValue()
		if err != nil {
			return nil, err
		}
		markErr = recordRuleMember(h, &seen, key, raw)
	}
	_, err = d.ReadToken()
	return markErr, err
}

func recordMark(h *Header, seen map[string]bool, key string, raw []byte) error {
	if mark, err := checkMark(seen, key); !mark || err != nil {
		return err
	}
	if key == "shared_code" {
		return recordRule(h, raw)
	}
	return recordNumber(h, key, raw)
}

// checkMark reports whether key names a mark, with an error for a case alias
// or a repeated mark. It records the mark as seen.
func checkMark(seen map[string]bool, key string) (bool, error) {
	canonical := FoldKey(key)
	switch canonical {
	case "schema_version", "presentation_version", "source_schema_version", "shared_code":
	default:
		return false, nil
	}
	if canonical != key || seen[canonical] {
		return true, fmt.Errorf("%s: duplicate discriminator or case alias", canonical)
	}
	seen[key] = true
	return true, nil
}

// recordNumber records a schema, presentation or source schema mark.
func recordNumber(h *Header, key string, raw []byte) error {
	n, err := strconv.Atoi(string(raw))
	if key == "source_schema_version" {
		// The key is the mark, whatever its value. Only an integer value
		// is named in the message.
		h.HasSourceSchemaVersion = true
		if err == nil {
			h.SourceSchemaVersion = &n
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("%s: expected integer version", key)
	}
	if key == "schema_version" {
		h.SchemaVersion = &n
	} else {
		h.PresentationVersion = &n
	}
	return nil
}

// recordRule reads the version of a shared_code object with the rule of the
// report's own marks: an absent key is a report of another rule, and a
// repeated key, a case alias or a value that is not an integer is an error.
func recordRule(h *Header, raw []byte) error {
	if raw[0] != '{' {
		return nil
	}
	h.HasSharedCode = true
	seen := false
	return eachMember(raw, func(key string, value []byte) error {
		if FoldKey(key) != "version" {
			return nil
		}
		return recordRuleMember(h, &seen, key, value)
	})
}

// recordRuleMember records the version member of a shared_code object.
func recordRuleMember(h *Header, seen *bool, key string, value []byte) error {
	if key != "version" || *seen {
		return errors.New("shared_code.version: duplicate discriminator or case alias")
	}
	*seen = true
	n, err := strconv.Atoi(string(value))
	if err != nil {
		return errors.New("shared_code.version: expected integer version")
	}
	h.SharedCodeRule = &n
	return nil
}

// FoldKey is the key that encoding/json matches a member name to.
func FoldKey(key string) string {
	// encoding/json's fold also maps the Unicode long s and Kelvin sign to
	// their ASCII equivalents. ToLower handles Kelvin but not long s.
	return strings.ReplaceAll(strings.ToLower(key), "ſ", "s")
}

func skipSpace(data []byte, i int) int {
	for i < len(data) && (data[i] == ' ' || data[i] == '\t' || data[i] == '\n' || data[i] == '\r') {
		i++
	}
	return i
}

func endString(data []byte, i int) int {
	for i++; data[i] != '"'; i++ {
		if data[i] == '\\' {
			i++
		}
	}
	return i + 1
}

func endValue(data []byte, i int) int {
	switch data[i] {
	case '"':
		return endString(data, i)
	case '[', '{':
		depth := 1
		for i++; depth > 0; i++ {
			switch data[i] {
			case '"':
				i = endString(data, i) - 1
			case '[', '{':
				depth++
			case ']', '}':
				depth--
			}
		}
		return i
	default:
		for data[i] != ',' && data[i] != '}' && skipSpace(data, i) == i {
			i++
		}
		return i
	}
}
