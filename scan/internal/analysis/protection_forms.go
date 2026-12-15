package analysis

import (
	"fmt"
	"slices"
)

// Protection-form context sources. A use's contexts come from its single XSS
// output context, from the operand slots its family facts record, or from
// nothing the scanner established.
const (
	ProtectionContextXSS          = "xss_output_context"
	ProtectionContextOperandSlots = "operand_slots"
	ProtectionContextNone         = "none"
)

// UseProtectionForms lists, by basis, the protection-form catalog rows that
// apply to one use: its kind, language, contexts and the place the operation
// sits. It is saved only by a build with the catalog and is never sent to a
// model. A recognized ID is a promise that a rescan records the row's
// protection fact for the form written here, not that the route is safe.
type UseProtectionForms struct {
	Language      string   `json:"language"`
	Contexts      []string `json:"contexts"`
	ContextSource string   `json:"context_source"`
	Recognized    []string `json:"recognized"`
	Judged        []string `json:"judged"`
	NotRecognized []string `json:"not_recognized"`
}

// ProtectionFormRow is one saved catalog row. Its JSON is the catalog's own
// row JSON, so a reader without the scanner reads the row as the catalog wrote it.
type ProtectionFormRow struct {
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

// ProtectionFormCatalog holds exactly the catalog rows the report's uses
// reference, ascending by ID, with the digest of the whole catalog.
type ProtectionFormCatalog struct {
	SHA256 string              `json:"sha256"`
	Rows   []ProtectionFormRow `json:"rows"`
}

// validateSavedProtectionForms checks the saved protection-form lists against
// the saved catalog rows. Reports without either field are valid as before.
func validateSavedProtectionForms(r *AnalysisReport) error {
	referenced := map[string]bool{}
	for i, u := range r.Uses {
		p := u.ProtectionForms
		if p == nil {
			continue
		}
		field := fmt.Sprintf("uses[%d].protection_forms", i)
		switch p.ContextSource {
		case ProtectionContextXSS, ProtectionContextOperandSlots:
			if len(p.Contexts) == 0 {
				return fmt.Errorf("%s.contexts: a context source needs contexts", field)
			}
		case ProtectionContextNone:
			if len(p.Contexts) != 0 {
				return fmt.Errorf("%s.contexts: context source none has no contexts", field)
			}
		default:
			return fmt.Errorf("%s.context_source: unknown source", field)
		}
		if p.Language == "" || p.Contexts == nil || !strictlySorted(p.Contexts) {
			return fmt.Errorf("%s: language and sorted contexts are required", field)
		}
		seen := map[string]bool{}
		for _, list := range [][]string{p.Recognized, p.Judged, p.NotRecognized} {
			if list == nil || !strictlySorted(list) {
				return fmt.Errorf("%s: each basis list must be a sorted set", field)
			}
			for _, id := range list {
				if seen[id] {
					return fmt.Errorf("%s: %s is listed twice", field, id)
				}
				seen[id], referenced[id] = true, true
			}
		}
	}
	c := r.ProtectionFormCatalog
	if c == nil {
		if len(referenced) > 0 {
			return fmt.Errorf("protection_form_catalog: required when a use lists protection forms")
		}
		return nil
	}
	if !validSavedDigest(c.SHA256) {
		return fmt.Errorf("protection_form_catalog.sha256: 64 lowercase hex characters are required")
	}
	rows := map[string]ProtectionFormRow{}
	for i, row := range c.Rows {
		if row.ID == "" || i > 0 && c.Rows[i-1].ID >= row.ID {
			return fmt.Errorf("protection_form_catalog.rows[%d]: rows must be unique and sorted by ID", i)
		}
		if !referenced[row.ID] {
			return fmt.Errorf("protection_form_catalog.rows[%d]: row %s is not referenced by any use", i, row.ID)
		}
		rows[row.ID] = row
	}
	if len(c.Rows) == 0 {
		return fmt.Errorf("protection_form_catalog.rows: omitted when no use references a row")
	}
	for i, u := range r.Uses {
		p := u.ProtectionForms
		if p == nil {
			continue
		}
		for basis, list := range map[string][]string{"recognized": p.Recognized, "judged": p.Judged, "not_recognized": p.NotRecognized} {
			for _, id := range list {
				row, ok := rows[id]
				if !ok {
					return fmt.Errorf("uses[%d].protection_forms.%s: %s is not in protection_form_catalog.rows", i, basis, id)
				}
				if row.Basis != basis || !slices.Contains(row.Kinds, u.Kind) {
					return fmt.Errorf("uses[%d].protection_forms.%s: row %s has another basis or kind", i, basis, id)
				}
			}
		}
	}
	return nil
}

func strictlySorted(list []string) bool {
	for i := range list {
		if list[i] == "" || i > 0 && list[i-1] >= list[i] {
			return false
		}
	}
	return true
}
