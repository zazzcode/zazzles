package report

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func protectionRow(id, basis string, needsModel bool) analysis.ProtectionFormRow {
	return analysis.ProtectionFormRow{ID: id, Summary: "summary of " + id, Kinds: []string{"xss_candidate"}, Basis: basis, NeedsModel: needsModel,
		Contexts: []string{"html_text"}, Effect: "encoded"}
}

// TestProtectionGuidance is AC-3: the action is built from the saved rows only.
func TestProtectionGuidance(t *testing.T) {
	var recognized []string
	report := &analysis.AnalysisReport{ProtectionFormCatalog: &analysis.ProtectionFormCatalog{SHA256: strings.Repeat("a", 64)}}
	for i := range 6 {
		id := fmt.Sprintf("r%d", i)
		if i == 0 {
			id = "xss.js.delete-angles" // a form the catalog lists as removing characters
		}
		recognized = append(recognized, id)
		report.ProtectionFormCatalog.Rows = append(report.ProtectionFormCatalog.Rows, protectionRow(id, "recognized", i == 5))
	}
	// Sentence order: encoders, sanitizers, other forms, forms that remove characters.
	saved := report.ProtectionFormCatalog.Rows
	saved[0].Effect = "sanitized"
	saved[1].Effect, saved[2].Effect, saved[3].Effect = "sanitized", "contained", "sanitized"
	report.ProtectionFormCatalog.Rows = append(report.ProtectionFormCatalog.Rows, protectionRow("x.judged", "judged", true), protectionRow("y.not", "not_recognized", false))
	use := analysis.CandidateUse{ID: "u", Kind: "xss_candidate", XSS: &analysis.XSSFacts{OutputContext: "html_text", Protection: "raw"},
		ProtectionForms: &analysis.UseProtectionForms{Language: "javascript", Contexts: []string{"html_text"}, ContextSource: analysis.ProtectionContextXSS,
			Recognized: recognized, Judged: []string{"x.judged"}, NotRecognized: []string{"y.not"}}}
	report.Uses = []analysis.CandidateUse{use}
	Enrich(report)
	actions := report.Findings[0].Recommendations.Actions
	got := actions[len(actions)-1]
	want := "Forms a rescan recognizes here (html_text), written as stated: summary of r4 (r4); summary of r5 (r5); summary of r1 (r1); summary of r3 (r3); and 2 more." +
		" Protected also needs complete claim evidence and a consistent assessment." +
		" Forms the decision model judges from the evidence: summary of x.judged (x.judged)." +
		" Forms a rescan does not record as protection: summary of y.not (y.not)." +
		" Recognition is not proof of safety, and an unlisted repair can be correct. Full forms, examples and limits: protection_form_catalog and the scan packet."
	if got != want {
		t.Fatalf("action\n%s\nwant\n%s", got, want)
	}

	// The bracket follows the listed rows' needs_model, read from the saved rows.
	report.ProtectionFormCatalog.Rows[5].NeedsModel = false
	report.ProtectionFormCatalog.Rows[4].Summary = "saved text"
	Enrich(report)
	actions = report.Findings[0].Recommendations.Actions
	if got := actions[len(actions)-1]; strings.Contains(got, "Protected also needs") || !strings.Contains(got, "saved text (r4)") {
		t.Fatalf("action not built from the saved rows: %s", got)
	}

	// No context: the action says no recognized form is listed.
	report.Uses[0].ProtectionForms = &analysis.UseProtectionForms{Language: "javascript", Contexts: []string{}, ContextSource: analysis.ProtectionContextNone,
		Recognized: []string{}, Judged: []string{}, NotRecognized: []string{"y.not"}}
	Enrich(report)
	actions = report.Findings[0].Recommendations.Actions
	if got := actions[len(actions)-1]; !strings.HasPrefix(got, "The scanner did not establish this operation's context, so no recognized form is listed; that does not mean a rescan recognizes none.") {
		t.Fatalf("no-context action %q", got)
	}

	// Two slots, one covered: the other is named.
	report.ProtectionFormCatalog.Rows[0].Contexts = []string{"path"}
	// An empty recognized list with an established context.
	report.Uses[0].ProtectionForms = &analysis.UseProtectionForms{Language: "javascript", Contexts: []string{"path"}, ContextSource: analysis.ProtectionContextOperandSlots,
		Recognized: []string{}, Judged: []string{}, NotRecognized: []string{}}
	Enrich(report)
	actions = report.Findings[0].Recommendations.Actions
	if got := actions[len(actions)-1]; !strings.HasPrefix(got, "No recognized form is listed for this operation; that does not mean a rescan recognizes none.") {
		t.Fatalf("empty list action %q", got)
	}
	report.Uses[0].ProtectionForms = &analysis.UseProtectionForms{Language: "javascript", Contexts: []string{"destination", "path"}, ContextSource: analysis.ProtectionContextOperandSlots,
		Recognized: []string{"xss.js.delete-angles"}, Judged: []string{}, NotRecognized: []string{}}
	Enrich(report)
	actions = report.Findings[0].Recommendations.Actions
	if got := actions[len(actions)-1]; !strings.Contains(got, "here (path),") || !strings.Contains(got, " No recognized form covers destination. ") {
		t.Fatalf("uncovered slot action %q", got)
	}

	without := func(u analysis.CandidateUse, rows map[string]analysis.ProtectionFormRow) bool {
		for _, a := range describeWith(u, rows).Recommendations.Actions {
			if strings.Contains(a, "protection_form_catalog") {
				return false
			}
		}
		return true
	}
	rows := savedProtectionRows(report)
	// A protection record gets no action.
	protected := report.Uses[0]
	protected.XSS = &analysis.XSSFacts{OutputContext: "html_text", Protection: "encoded", OriginResolved: true}
	protected.Assessment = analysis.Assessment{Status: "completed", FindingStatus: "protected_for_claim", Protection: "sufficient"}
	if f := describeWith(protected, rows); f.RecordType != "protection" || !without(protected, rows) {
		t.Fatalf("protection record %s got the action", f.RecordType)
	}
	// No field, no saved rows, or a row missing from the saved rows: no action.
	plain := report.Uses[0]
	plain.ProtectionForms = nil
	missing := report.Uses[0]
	missing.ProtectionForms = &analysis.UseProtectionForms{Recognized: []string{"absent"}, Judged: []string{}, NotRecognized: []string{}}
	if !without(plain, rows) || !without(report.Uses[0], nil) || !without(missing, rows) {
		t.Fatal("action without a field or its saved rows")
	}
}
