package parse

import (
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
)

// LogDataClass classifies a logged request container and key as credential,
// personal or container data, with a hint. When a name of the list gave the
// hint, entry is that name. A hint is for judgment, never an established data class.
func LogDataClass(fields *sensitivefields.List, container, key string) (class, hint, entry string) {
	container = strings.ToLower(container)
	if key == "" {
		switch container {
		case "body", "query", "headers", "cookies":
			return "container", "", ""
		}
		return "", "", ""
	}
	// The HTTP standard and the place decide these, not a name of the project.
	if container == "headers" {
		switch strings.ToLower(key) {
		case "authorization", "proxy-authorization", "cookie":
			return "protocol_credential", "", ""
		}
	}
	switch container {
	case "cookies":
		return "hint", "cookie", ""
	case "literal":
		// The text of a constant in the source has an email address.
		return "hint", "personal-data", ""
	}
	if hint, entry := FieldHint(fields, key); hint != "" {
		return "hint", hint, entry
	}
	return "", "", ""
}

// FieldHint classifies a field name as credential or personal data by the
// project's list, with the entry that found it, or returns "".
func FieldHint(fields *sensitivefields.List, name string) (hint, entry string) {
	m, ok := fields.Match(name)
	switch {
	case !ok:
		return "", ""
	case m.Group == sensitivefields.Credentials:
		return "credential", m.Entry
	}
	return "personal-data", m.Entry
}

// AddFieldEntry adds an entry to those of a record, once.
func AddFieldEntry(entries []string, entry string) []string {
	if entry == "" || slices.Contains(entries, entry) {
		return entries
	}
	return append(entries, entry)
}
