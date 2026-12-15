package codescan

import (
	"errors"
	"slices"
)

// savedProtectionForms is a use's protection_forms: catalog row IDs by basis.
// Reports written before the catalog have none.
type savedProtectionForms struct {
	Language      string   `json:"language"`
	Contexts      []string `json:"contexts"`
	ContextSource string   `json:"context_source"`
	Recognized    []string `json:"recognized"`
	Judged        []string `json:"judged"`
	NotRecognized []string `json:"not_recognized"`
}

// savedProtectionRow is one saved catalog row, read as the scanner wrote it.
type savedProtectionRow struct {
	ID          string   `json:"id"`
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
}

type savedProtectionCatalog struct {
	SHA256 string               `json:"sha256"`
	Rows   []savedProtectionRow `json:"rows"`
}

// validateProtectionForms applies the scanner's saved-report rules: every
// listed ID is a saved row of that basis and kind, the rows are exactly the
// referenced ones, unique and sorted, and the digest is 64 lowercase hex.
func validateProtectionForms(r report) error {
	invalid := errors.New("invalid_schema: invalid protection forms")
	referenced := map[string]bool{}
	for _, u := range r.Uses {
		p := u.ProtectionForms
		if p == nil {
			continue
		}
		switch p.ContextSource {
		case "xss_output_context", "operand_slots":
			if len(p.Contexts) == 0 {
				return invalid
			}
		case "none":
			if len(p.Contexts) != 0 {
				return invalid
			}
		default:
			return invalid
		}
		if p.Language == "" || p.Contexts == nil || len(p.Contexts) > 0 && !sortedSet(p.Contexts) {
			return invalid
		}
		seen := map[string]bool{}
		for _, list := range [][]string{p.Recognized, p.Judged, p.NotRecognized} {
			if list == nil || len(list) > 0 && !sortedSet(list) {
				return invalid
			}
			for _, id := range list {
				if seen[id] {
					return invalid
				}
				seen[id], referenced[id] = true, true
			}
		}
	}
	c := r.ProtectionFormCatalog
	if c == nil {
		if len(referenced) > 0 {
			return invalid
		}
		return nil
	}
	if !isHex(c.SHA256, 64) || len(c.Rows) == 0 {
		return invalid
	}
	rows := map[string]savedProtectionRow{}
	for i, row := range c.Rows {
		if row.ID == "" || i > 0 && c.Rows[i-1].ID >= row.ID || !referenced[row.ID] {
			return invalid
		}
		rows[row.ID] = row
	}
	for _, u := range r.Uses {
		p := u.ProtectionForms
		if p == nil {
			continue
		}
		for basis, list := range map[string][]string{"recognized": p.Recognized, "judged": p.Judged, "not_recognized": p.NotRecognized} {
			for _, id := range list {
				row, ok := rows[id]
				if !ok || row.Basis != basis || !slices.Contains(row.Kinds, u.Kind) {
					return invalid
				}
			}
		}
	}
	return nil
}

// packetProtectionForms is the packet view of a use's protection forms: each
// listed ID expanded to its saved row, so an implementer can apply a form from
// the packet alone.
type packetProtectionForms struct {
	CatalogSHA256 string                `json:"catalog_sha256"`
	Language      string                `json:"language"`
	Contexts      []string              `json:"contexts"`
	ContextSource string                `json:"context_source"`
	Recognized    []packetProtectionRow `json:"recognized"`
	Judged        []packetProtectionRow `json:"judged"`
	NotRecognized []packetProtectionRow `json:"not_recognized"`
}

type packetProtectionRow struct {
	ID          string   `json:"id"`
	Summary     string   `json:"summary"`
	Form        string   `json:"form"`
	Example     string   `json:"example"`
	Environment string   `json:"environment"`
	Contexts    []string `json:"contexts"`
	Effect      string   `json:"effect"`
	NeedsModel  bool     `json:"needs_model"`
	Limit       string   `json:"limit"`
}

// protectionFormsView expands a validated use field; nil when the use has none.
func protectionFormsView(r report, u scanUse) *packetProtectionForms {
	p := u.ProtectionForms
	if p == nil || r.ProtectionFormCatalog == nil {
		return nil
	}
	rows := map[string]savedProtectionRow{}
	for _, row := range r.ProtectionFormCatalog.Rows {
		rows[row.ID] = row
	}
	expand := func(ids []string) []packetProtectionRow {
		out := []packetProtectionRow{}
		for _, id := range ids {
			row := rows[id]
			out = append(out, packetProtectionRow{ID: row.ID, Summary: row.Summary, Form: row.Form, Example: row.Example,
				Environment: row.Environment, Contexts: append([]string{}, row.Contexts...), Effect: row.Effect, NeedsModel: row.NeedsModel, Limit: row.Limit})
		}
		return out
	}
	return &packetProtectionForms{CatalogSHA256: r.ProtectionFormCatalog.SHA256, Language: p.Language, Contexts: append([]string{}, p.Contexts...),
		ContextSource: p.ContextSource, Recognized: expand(p.Recognized), Judged: expand(p.Judged), NotRecognized: expand(p.NotRecognized)}
}
