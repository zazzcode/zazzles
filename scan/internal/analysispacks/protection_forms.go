package analysispacks

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Protection-form bases. A recognized form is one a recognizer records as the
// protection fact its family's policy requires; a judged form is one the
// scanner supplies evidence for and the decision model decides; a
// not-recognized form is a common repair no recognizer accepts.
const (
	ProtectionRecognized    = "recognized"
	ProtectionJudged        = "judged"
	ProtectionNotRecognized = "not_recognized"
)

// ProtectionForm is one catalog row: a JS/TS repair shape and what a rescan
// records for it. Summary is a short phrase that names the form; Form states it
// in full. For a recognized row, Form is one canonical shape that is
// safe against the finding's attack and that the recognizer accepts, and
// Example is that shape as code; every other shape the recognizer accepts is
// named in Limit with its danger.
type ProtectionForm struct {
	ID string `json:"id"`
	// Summary names the form in one short phrase for a finding's recommendation.
	Summary     string   `json:"summary"`
	Kinds       []string `json:"kinds"`
	Languages   []string `json:"languages"`
	Basis       string   `json:"basis"`
	Library     string   `json:"library"`
	Methods     []string `json:"methods"`
	Form        string   `json:"form"`
	Example     string   `json:"example"`
	Environment string   `json:"environment"`
	Contexts    []string `json:"contexts"`
	Effect      string   `json:"effect"`
	NeedsModel  bool     `json:"needs_model"`
	Limit       string   `json:"limit"`
	Recognizer  string   `json:"recognizer"`
	// mode is the string verifiedOutputProtection returns for a library row.
	mode string
}

// RecognizerMode returns the mode the JS output-protection recognizer returns
// for a recognized XSS library row, and "" for every other row.
func (p ProtectionForm) RecognizerMode() string { return p.mode }

// ExampleFiles splits Example into files. Each file starts with a line
// "// file: <path>"; the line itself is not part of the file.
func (p ProtectionForm) ExampleFiles() map[string]string {
	files := map[string]string{}
	name := ""
	for _, line := range strings.SplitAfter(p.Example, "\n") {
		if rest, ok := strings.CutPrefix(line, "// file: "); ok {
			name = strings.TrimSpace(rest)
			files[name] = ""
			continue
		}
		if name != "" {
			files[name] += line
		}
	}
	return files
}

// XSSOutputContexts returns the single output contexts the JS XSS adapters
// record. "unknown" and "mixed" are not single contexts.
func XSSOutputContexts() []string {
	return []string{"html_text", "html_attribute", "unquoted_attribute", "url", "script", "style", "html_tag", "active_attribute", "template_code"}
}

const (
	xssKind         = "xss_candidate"
	pathKind        = "path_traversal_candidate"
	redirectKind    = "open_redirect_candidate"
	redirectSlot    = "destination"
	javascript      = "javascript"
	verifiedOutput  = "langjs.verifiedOutputProtection"
	replacementRule = "langjs.replacementMode"
	escapedOutput   = "langjs.xssPathProtection"
	express         = "// file: app.js\nconst express = require('express');\nconst app = express();\n"
)

// js writes a backtick for each ´ so examples can hold template literals.
func js(s string) string { return strings.ReplaceAll(s, "´", "`") }

// protectionForms is the phase A JS/TS catalog; ProtectionForms sorts it by ID.
var protectionForms = append(append(append([]ProtectionForm{}, xssForms...), pathForms...), otherForms...)

// ProtectionForms returns the catalog sorted by ID. The result is a deep copy.
func ProtectionForms() []ProtectionForm {
	out := make([]ProtectionForm, len(protectionForms))
	for i, p := range protectionForms {
		p.Kinds = append([]string{}, p.Kinds...)
		p.Languages = append([]string{}, p.Languages...)
		p.Methods = append([]string{}, p.Methods...)
		p.Contexts = append([]string{}, p.Contexts...)
		out[i] = p
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// removesCharacters are the rows whose form deletes or replaces characters of
// the value; a finding's recommendation names them after the forms that keep
// the value intact.
var removesCharacters = []string{"path.js.component_sanitizer", "xss.js.allowlist-replace", "xss.js.delete-angles"}

// ProtectionFormRemovesCharacters reports whether the row's form deletes or
// replaces characters of the value.
func ProtectionFormRemovesCharacters(id string) bool {
	for _, r := range removesCharacters {
		if r == id {
			return true
		}
	}
	return false
}

// LookupProtectionForm returns the row with id.
func LookupProtectionForm(id string) (ProtectionForm, bool) {
	for _, p := range ProtectionForms() {
		if p.ID == id {
			return p, true
		}
	}
	return ProtectionForm{}, false
}

// ProtectionCatalogDigest is the lowercase hex SHA-256 of the canonical JSON of
// ProtectionForms().
func ProtectionCatalogDigest() string {
	data, err := json.Marshal(ProtectionForms())
	if err != nil {
		panic(fmt.Sprintf("protection catalog: %v", err))
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}
