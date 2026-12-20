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
	"errors"
	"fmt"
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
	// shared_code.version.
	SharedCodeRule = 3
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
// inspection or packet is derived from such a report.
type OtherRuleError struct{ Version, Want int }

func (e *OtherRuleError) Error() string {
	return fmt.Sprintf("shared code of this report was saved under rule %d; this build reads rule %d: rescan the application with this build",
		e.Version, e.Want)
}

// Check returns an OtherVersionError for a report whose version marks differ
// from SchemaVersion and PresentationVersion, or that has
// source_schema_version, and nil otherwise. Readers call it on the header
// before any other check, so an older report is never refused for a detail
// that hides the reason.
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

// ReadHeader reads the version marks of a saved report by their exact names.
// It skips nested values without the limits of a reader's wire check, which
// runs only on a report of this version. A repeated mark, a case alias of a
// mark, or a schema or presentation mark that is not an integer is an error.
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
		if err := recordMark(&header, seen, key, data[i:end]); err != nil {
			return header, err
		}
		i = skipSpace(data, end)
		if data[i] == '}' {
			break
		}
	}
	return header, nil
}

func recordMark(h *Header, seen map[string]bool, key string, raw []byte) error {
	canonical := FoldKey(key)
	switch canonical {
	case "schema_version", "presentation_version", "source_schema_version":
	default:
		return nil
	}
	if canonical != key || seen[canonical] {
		return fmt.Errorf("%s: duplicate discriminator or case alias", canonical)
	}
	seen[key] = true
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
