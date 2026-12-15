package report

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// maxProtectionForms is the most rows one sentence of the action names.
const maxProtectionForms = 4

// savedProtectionRows indexes the report's saved protection-form catalog rows.
func savedProtectionRows(r *analysis.AnalysisReport) map[string]analysis.ProtectionFormRow {
	if r.ProtectionFormCatalog == nil {
		return nil
	}
	rows := make(map[string]analysis.ProtectionFormRow, len(r.ProtectionFormCatalog.Rows))
	for _, row := range r.ProtectionFormCatalog.Rows {
		rows[row.ID] = row
	}
	return rows
}

// protectionAction is the one generated action that names the forms a rescan
// can record for this operation. It is built only from the use's saved
// protection_forms and the report's saved catalog rows, names each row by its
// summary and ID, and leaves the full form, example and limit to the saved
// rows. A protection record, a record without the field, or a field whose
// rows are not saved gets no action.
func protectionAction(u analysis.CandidateUse, f analysis.Finding, rows map[string]analysis.ProtectionFormRow) string {
	p := u.ProtectionForms
	if p == nil || rows == nil || f.RecordType == "protection" || f.Status == "not_applicable" {
		return ""
	}
	name := func(saved []string) (string, bool) {
		// Forms that keep the value intact come first: encoders, sanitizers,
		// then the others in ID order; forms that remove characters come last.
		ids := slices.Clone(saved)
		slices.SortStableFunc(ids, func(a, b string) int { return formRank(rows[a]) - formRank(rows[b]) })
		var parts []string
		needsModel := false
		for i, id := range ids {
			row, ok := rows[id]
			if !ok {
				return "", false
			}
			needsModel = needsModel || row.NeedsModel
			if i < maxProtectionForms {
				parts = append(parts, row.Summary+" ("+id+")")
			}
		}
		text := strings.Join(parts, "; ")
		if len(ids) > maxProtectionForms {
			text += fmt.Sprintf("; and %d more", len(ids)-maxProtectionForms)
		}
		return text, needsModel
	}
	for _, list := range [][]string{p.Recognized, p.Judged, p.NotRecognized} {
		for _, id := range list {
			if _, ok := rows[id]; !ok {
				return ""
			}
		}
	}
	var sentences []string
	if len(p.Recognized) > 0 {
		where := ""
		if covered := coveredContexts(p, rows); len(covered) > 0 {
			where = " (" + strings.Join(covered, ", ") + ")"
		}
		text, needsModel := name(p.Recognized)
		sentence := "Forms a rescan recognizes here" + where + ", written as stated: " + text + "."
		if needsModel {
			sentence += " Protected also needs complete claim evidence and a consistent assessment."
		}
		sentences = append(sentences, sentence)
	}
	if len(p.Judged) > 0 {
		text, _ := name(p.Judged)
		sentences = append(sentences, "Forms the decision model judges from the evidence: "+text+".")
	}
	// A context no recognized row covers is named, so a form for one slot is
	// not read as covering another.
	if len(p.Recognized) > 0 && len(p.Contexts) > 1 {
		covered := coveredContexts(p, rows)
		var uncovered []string
		for _, c := range p.Contexts {
			if !slices.Contains(covered, c) {
				uncovered = append(uncovered, c)
			}
		}
		if len(uncovered) > 0 {
			sentences = append(sentences, "No recognized form covers "+strings.Join(uncovered, ", ")+".")
		}
	}
	if len(p.Recognized) == 0 && len(p.Judged) == 0 {
		if p.ContextSource == analysis.ProtectionContextNone {
			sentences = append(sentences, "The scanner did not establish this operation's context, so no recognized form is listed; that does not mean a rescan recognizes none.")
		} else {
			sentences = append(sentences, "No recognized form is listed for this operation; that does not mean a rescan recognizes none.")
		}
	}
	if len(p.NotRecognized) > 0 {
		text, _ := name(p.NotRecognized)
		sentences = append(sentences, "Forms a rescan does not record as protection: "+text+".")
	}
	sentences = append(sentences, "Recognition is not proof of safety, and an unlisted repair can be correct. Full forms, examples and limits: protection_form_catalog and the scan packet.")
	return strings.Join(sentences, " ")
}

// coveredContexts are the use's contexts that a listed recognized row names.
func coveredContexts(p *analysis.UseProtectionForms, rows map[string]analysis.ProtectionFormRow) []string {
	var out []string
	for _, c := range p.Contexts {
		for _, id := range p.Recognized {
			if slices.Contains(rows[id].Contexts, c) {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// formRank orders a list for reading: encoders, sanitizers, other forms, and
// last the forms the catalog lists as removing characters.
func formRank(row analysis.ProtectionFormRow) int {
	switch {
	case analysispacks.ProtectionFormRemovesCharacters(row.ID):
		return 3
	case row.Effect == "encoded":
		return 0
	case row.Effect == "sanitized":
		return 1
	}
	return 2
}
