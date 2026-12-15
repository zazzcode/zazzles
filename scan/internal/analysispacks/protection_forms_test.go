package analysispacks_test

import (
	"encoding/hex"
	"flag"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

var updateDocs = flag.Bool("update", false, "rewrite docs/scan/protection-forms.md from the catalog")

const protectionFormsDoc = "../../../docs/scan/protection-forms.md"

// TestProtectionCatalogWellFormed is AC-7: unique sorted IDs, closed
// vocabularies, disjoint bases and a one-sentence limit on every row.
func TestProtectionCatalogWellFormed(t *testing.T) {
	forms := analysispacks.ProtectionForms()
	if len(forms) == 0 {
		t.Fatal("empty catalog")
	}
	contexts := analysispacks.XSSOutputContexts()
	effects := []string{"encoded", "sanitized", "contained", "fixed_origin", "bound_parameter", "model_judged", "none"}
	seen := map[string]bool{}
	for i, p := range forms {
		if i > 0 && forms[i-1].ID >= p.ID {
			t.Errorf("IDs not sorted and unique at %s", p.ID)
		}
		if seen[p.ID] {
			t.Errorf("duplicate ID %s", p.ID)
		}
		seen[p.ID] = true
		jsRow := slices.Equal(p.Languages, []string{"javascript"})
		if len(p.Kinds) == 0 || !jsRow && !(len(p.Languages) == 0 && strings.HasPrefix(p.Form, "No JavaScript form")) {
			t.Errorf("%s: kinds %v languages %v (phase A is JS/TS only)", p.ID, p.Kinds, p.Languages)
		}
		if hasExample := len(p.ExampleFiles()) > 0; hasExample != (jsRow && p.Basis == analysispacks.ProtectionRecognized) {
			t.Errorf("%s: a recognized JS row, and only such a row, carries an example", p.ID)
		}
		// A finding's recommendation names each listed row by this phrase.
		if p.Summary == "" || len(p.Summary) > 72 || strings.HasSuffix(p.Summary, ".") || strings.Contains(p.Summary, ". ") {
			t.Errorf("%s: summary must be one short phrase: %q", p.ID, p.Summary)
		}
		// The action lists forms that remove characters last; the summary marks them.
		removes := slices.Contains([]string{"xss.js.allowlist-replace", "xss.js.delete-angles", "path.js.component_sanitizer"}, p.ID)
		if strings.Contains(p.Summary, "removes characters") != removes {
			t.Errorf("%s: only a form that removes characters says so in its summary", p.ID)
		}
		if p.Form == "" || !strings.HasSuffix(p.Form, ".") {
			t.Errorf("%s: form must be a sentence", p.ID)
		}
		if p.Limit == "" || !strings.HasSuffix(p.Limit, ".") {
			t.Errorf("%s: limit must be sentences: %q", p.ID, p.Limit)
		}
		if !slices.Contains([]string{"any", "client", "server"}, p.Environment) {
			t.Errorf("%s: environment %q", p.ID, p.Environment)
		}
		if !slices.Contains(effects, p.Effect) {
			t.Errorf("%s: effect %q", p.ID, p.Effect)
		}
		if p.Methods == nil || p.Contexts == nil {
			t.Errorf("%s: methods and contexts are lists, never null", p.ID)
		}
		if len(p.Methods) > 0 && p.Library == "" {
			t.Errorf("%s: methods without a library", p.ID)
		}
		switch p.Basis {
		case analysispacks.ProtectionRecognized:
			if p.Recognizer == "" || p.Effect == "none" || p.Effect == "model_judged" {
				t.Errorf("%s: a recognized row names its recognizer and a protection effect", p.ID)
			}
		case analysispacks.ProtectionJudged:
			if p.Recognizer == "" || !p.NeedsModel || p.Effect == "none" || p.RecognizerMode() != "" {
				t.Errorf("%s: a judged row names its policy and needs the model", p.ID)
			}
		case analysispacks.ProtectionNotRecognized:
			if p.Recognizer != "" || p.Effect != "none" || p.NeedsModel || len(p.Contexts) != 0 || p.RecognizerMode() != "" {
				t.Errorf("%s: a not-recognized row has no recognizer, context or effect", p.ID)
			}
		default:
			t.Errorf("%s: basis %q", p.ID, p.Basis)
		}
		if slices.Contains(p.Kinds, "xss_candidate") {
			for _, c := range p.Contexts {
				if !slices.Contains(contexts, c) {
					t.Errorf("%s: context %s is not an XSS output context", p.ID, c)
				}
			}
			if p.Basis == analysispacks.ProtectionRecognized && (len(p.Contexts) == 0 || !p.NeedsModel) {
				t.Errorf("%s: XSS protection names its contexts and needs the model's answers", p.ID)
			}
		}
	}
	// A row's lists are copies: changing one changes nothing in the catalog.
	forms[0].Kinds[0] = "changed"
	if analysispacks.ProtectionForms()[0].Kinds[0] == "changed" {
		t.Fatal("ProtectionForms shares its slices")
	}
	digest := analysispacks.ProtectionCatalogDigest()
	if _, err := hex.DecodeString(digest); err != nil || len(digest) != 64 || strings.ToLower(digest) != digest {
		t.Fatalf("digest %q", digest)
	}
	if digest != analysispacks.ProtectionCatalogDigest() {
		t.Fatal("digest is not stable")
	}
	if row, ok := analysispacks.LookupProtectionForm("xss.js.he-encode"); !ok || row.Library != "he" {
		t.Fatal("lookup by ID")
	}
	if _, ok := analysispacks.LookupProtectionForm("absent"); ok {
		t.Fatal("lookup of an absent ID")
	}
}

// TestXSSOutputContextsMatchQuestion keeps the declared contexts equal to the
// single contexts the output_context question offers.
func TestXSSOutputContextsMatchQuestion(t *testing.T) {
	var choices []string
	for _, c := range analysispacks.XSSChoices("output_context") {
		if c["value"] != "unknown" {
			choices = append(choices, c["value"])
		}
	}
	got, want := append([]string{}, analysispacks.XSSOutputContexts()...), choices
	sort.Strings(got)
	sort.Strings(want)
	if !slices.Equal(got, want) {
		t.Fatalf("contexts %v, question choices %v", got, want)
	}
}

// TestProtectionPathRowsMatchEnforcingKinds is the path half of AC-5 at the
// catalog level; langjs runs a fixture for each JS row.
func TestProtectionPathRowsMatchEnforcingKinds(t *testing.T) {
	var kinds []string
	for _, p := range analysispacks.ProtectionForms() {
		if kind, ok := strings.CutPrefix(p.ID, "path.js."); ok {
			kinds = append(kinds, kind)
		}
	}
	want := analysis.EnforcingPathGuardKinds()
	sort.Strings(kinds)
	sort.Strings(want)
	if !slices.Equal(kinds, want) {
		t.Fatalf("path rows %v, enforcing kinds %v", kinds, want)
	}
}

// TestProtectionFormsDocCurrent is AC-7: the user page is the catalog rendered.
func TestProtectionFormsDocCurrent(t *testing.T) {
	want := renderProtectionForms()
	if *updateDocs {
		if err := os.WriteFile(protectionFormsDoc, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(protectionFormsDoc)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatal("docs/scan/protection-forms.md is stale; run go test ./scan/internal/analysispacks -run TestProtectionFormsDocCurrent -update")
	}
}

// sentences splits text at a full stop followed by a space and a capital or a
// backtick, which never occurs inside the catalog's code spans.
func sentences(text string) []string {
	var out []string
	start := 0
	for i := 0; i+2 < len(text); i++ {
		if text[i] == '.' && text[i+1] == ' ' && (text[i+2] >= 'A' && text[i+2] <= 'Z' || text[i+2] == '`') {
			out = append(out, text[start:i+1])
			start = i + 2
		}
	}
	return append(out, text[start:])
}

func renderProtectionForms() string {
	var b strings.Builder
	b.WriteString(`# Protection forms for JavaScript and TypeScript

[Code Scan documentation](README.md) · [Analysis rules](analysis/README.md) · [Interpreting results](interpreting-results.md)

This page lists the JavaScript and TypeScript repair shapes Code Scan knows, by finding kind, and
what a rescan records for each. It is generated from the catalog in
` + "`scan/internal/analysispacks/protection_forms*.go`" + `; do not edit it by hand. Tests run the
rows through the scanner: a row the scanner stops accepting fails the build, and so does a module
added to the XSS encoder table or an enforcing path guard kind added without a row. Python and PHP
have no rows yet.

Each row has one of three bases:

- **Recognized**: write the form exactly as stated, as in its example, and a rescan records the
  protection fact the finding's policy needs. When Needs model is yes, a Protected result also needs the decision
  model's consistent answers.
- **Judged**: the scanner records the evidence and the decision model decides. The form is a
  correct repair, but no scanner fact makes it Protected by itself.
- **Not recognized**: a common repair that no recognizer accepts. A rescan records no protection
  fact for it, even when the repair is correct.

A recognized form is one shape that is safe against the finding's attack and that the scanner
accepts. Its example is tested twice: the scanner records the protection for it, and its logic
resists the attack (by a Go emulation, or by a stated argument where the logic is a library or
framework escaper). Meet every condition in the form. A limit sentence that starts "Also
accepted, but not this form" names a shape the scanner also records as protected although it is
not safe; do not write it. Contexts are XSS output contexts or operand slots.

A report lists, for each finding, the rows that apply at its operation in
` + "`protection_forms`" + ` and saves those rows, with the summary named here, in
` + "`protection_form_catalog`" + `; see [saved findings](findings-schema.md#protection-forms).
A recognized row is listed there only where a rescan records it for the form
written at that operation. A listed form is how a rescan recognizes a repair,
not proof that the route is safe, and an unlisted repair can be correct.

`)
	b.WriteString("Catalog digest: `" + analysispacks.ProtectionCatalogDigest() + "`.\n")
	sections := []struct{ basis, title string }{
		{analysispacks.ProtectionRecognized, "Recognized forms"},
		{analysispacks.ProtectionJudged, "Judged forms"},
		{analysispacks.ProtectionNotRecognized, "Forms not recognized"},
	}
	for _, s := range sections {
		b.WriteString("\n## " + s.title + "\n")
		for _, p := range analysispacks.ProtectionForms() {
			if p.Basis != s.basis {
				continue
			}
			model := "no"
			if p.NeedsModel {
				model = "yes"
			}
			contexts := strings.Join(p.Contexts, ", ")
			if contexts == "" {
				contexts = "not specific"
			}
			b.WriteString("\n### `" + p.ID + "`\n\n")
			b.WriteString("- Summary: " + p.Summary + "\n")
			b.WriteString("- Finding kind: " + strings.Join(p.Kinds, ", ") + "\n")
			b.WriteString("- Environment: " + p.Environment + "; contexts: " + contexts + "\n")
			b.WriteString("- Effect: " + p.Effect + "; needs the decision model: " + model + "\n")
			b.WriteString("- Form:\n")
			for _, sentence := range sentences(p.Form) {
				b.WriteString("  - " + sentence + "\n")
			}
			b.WriteString("- Limit:\n")
			for _, sentence := range sentences(p.Limit) {
				b.WriteString("  - " + sentence + "\n")
			}
			if p.Example != "" {
				b.WriteString("\nExample:\n\n```js\n" + p.Example + "```\n")
			}
		}
	}
	return b.String()
}
