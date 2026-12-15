package analysispacks

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Row returns the row as saved in a report.
func (p ProtectionForm) Row() analysis.ProtectionFormRow {
	return analysis.ProtectionFormRow{ID: p.ID, Summary: p.Summary, Kinds: p.Kinds, Languages: p.Languages, Basis: p.Basis,
		Library: p.Library, Methods: p.Methods, Form: p.Form, Example: p.Example, Environment: p.Environment,
		Contexts: p.Contexts, Effect: p.Effect, NeedsModel: p.NeedsModel, Limit: p.Limit, Recognizer: p.Recognizer}
}

// ProtectionProject holds project facts the report does not save. NextManifest
// is true when a package manifest in the scan declares next.
type ProtectionProject struct {
	NextManifest bool
}

// AttachProtectionForms sets protection_forms on every use the catalog has rows
// for and saves exactly the referenced rows on the report. It reads only the
// report's own facts and changes nothing a request or a Use ID is built from.
func AttachProtectionForms(r *analysis.AnalysisReport, project ProtectionProject) {
	r.ProtectionFormCatalog = nil
	referenced := map[string]bool{}
	for i := range r.Uses {
		p := SelectProtectionForms(r, r.Uses[i], project)
		r.Uses[i].ProtectionForms = p
		if p == nil {
			continue
		}
		for _, list := range [][]string{p.Recognized, p.Judged, p.NotRecognized} {
			for _, id := range list {
				referenced[id] = true
			}
		}
	}
	if len(referenced) == 0 {
		return
	}
	c := &analysis.ProtectionFormCatalog{SHA256: ProtectionCatalogDigest(), Rows: []analysis.ProtectionFormRow{}}
	for _, p := range ProtectionForms() {
		if referenced[p.ID] {
			c.Rows = append(c.Rows, p.Row())
		}
	}
	r.ProtectionFormCatalog = c
}

// SelectProtectionForms returns the catalog rows that apply to u, by basis, or
// nil when the catalog has no row for its kind and language. A row is listed
// only when its kind, language, environment and contexts match and, for a
// recognized or judged row, the operation is a place where its recognizer or
// policy reads the form: a recognized ID promises that writing the form at the
// reported operation makes a rescan record the row's protection fact. A row
// with contexts is never listed when the scanner established no context.
func SelectProtectionForms(r *analysis.AnalysisReport, u analysis.CandidateUse, project ProtectionProject) *analysis.UseProtectionForms {
	language := callableLanguage(r, u)
	catalogLanguage := language
	if language == "typescript" {
		catalogLanguage = javascript
	}
	var rows []ProtectionForm
	for _, p := range ProtectionForms() {
		if slices.Contains(p.Kinds, u.Kind) && slices.Contains(p.Languages, catalogLanguage) {
			rows = append(rows, p)
		}
	}
	if len(rows) == 0 {
		return nil
	}
	contexts, source := useContexts(u)
	out := &analysis.UseProtectionForms{Language: language, Contexts: contexts, ContextSource: source,
		Recognized: []string{}, Judged: []string{}, NotRecognized: []string{}}
	environment := useEnvironment(r, u)
	for _, p := range rows {
		if len(p.Contexts) > 0 && !slices.ContainsFunc(p.Contexts, func(c string) bool { return slices.Contains(contexts, c) }) {
			continue
		}
		if p.Environment != "any" && p.Environment != environment {
			continue
		}
		switch p.Basis {
		case ProtectionRecognized:
			if formPlace(r, u, p.ID, project) {
				out.Recognized = append(out.Recognized, p.ID)
			}
		case ProtectionJudged:
			if formPlace(r, u, p.ID, project) {
				out.Judged = append(out.Judged, p.ID)
			}
		case ProtectionNotRecognized:
			out.NotRecognized = append(out.NotRecognized, p.ID)
		}
	}
	return out
}

// callableLanguage is the language of the use's dispatch callable.
func callableLanguage(r *analysis.AnalysisReport, u analysis.CandidateUse) string {
	dispatch := ""
	for _, c := range r.InvocationContexts {
		if c.ID == u.InvocationContextID {
			dispatch = c.DispatchBindingID
		}
	}
	callable := ""
	for _, d := range r.DispatchBindings {
		if d.ID == dispatch && dispatch != "" {
			callable = d.CallableID
		}
	}
	for _, c := range r.Callables {
		if c.ID == callable && callable != "" {
			return c.Language
		}
	}
	return ""
}

// useContexts returns the use's single XSS output context, or the operand
// slots its family facts record, or none. An XSS context counts only when the
// request values reach the output whole (wholeXSSValue).
func useContexts(u analysis.CandidateUse) ([]string, string) {
	if u.XSS != nil {
		context := u.XSS.OutputContext
		shown := slices.Contains(XSSOutputContexts(), context) && wholeXSSValue(u)
		// Inside an attribute, a URL or a script, the markup around the value
		// decides what a form protects, so it must be in the saved evidence
		// and match a known good shape.
		switch {
		case !shown:
		case context == "html_attribute" && u.Sink.Kind != "angular_output":
			shown = attributeContextShown(u)
		case context == "script":
			shown = scriptExpressionShown(u)
		case context == "url" && u.Sink.Kind != "angular_output":
			shown = urlContextShown(u)
		case context == "unquoted_attribute":
			shown = unquotedContextShown(u)
		}
		if shown {
			return []string{u.XSS.OutputContext}, analysis.ProtectionContextXSS
		}
		return []string{}, analysis.ProtectionContextNone
	}
	var slots []string
	switch {
	case u.Path != nil:
		for _, p := range u.Path.Paths {
			slots = append(slots, p.Operand)
		}
	case u.Redirect != nil:
		for _, p := range u.Redirect.Paths {
			slots = append(slots, p.Operand)
		}
	case u.Outbound != nil:
		for _, p := range u.Outbound.Paths {
			slots = append(slots, p.Operand)
		}
	case u.APIModel != nil && u.APIModel.ID == SQLTextContract:
		slots = []string{SQLTextParametersSlot, SQLTextSlot}
	}
	slots = slices.DeleteFunc(slots, func(s string) bool { return s == "" })
	slices.Sort(slots)
	slots = slices.Compact(slots)
	if len(slots) == 0 {
		return []string{}, analysis.ProtectionContextNone
	}
	return slots, analysis.ProtectionContextOperandSlots
}

// useEnvironment is client for a browser entry, server for any other known
// entry, and "" when the entry is not in the report.
func useEnvironment(r *analysis.AnalysisReport, u analysis.CandidateUse) string {
	if u.XSS != nil && (u.XSS.EntryKind == "client" || u.XSS.EntryKind == "server") {
		return u.XSS.EntryKind
	}
	for _, e := range r.Entries {
		if e.ID == u.EntryID {
			if e.Kind == "browser" {
				return "client"
			}
			return "server"
		}
	}
	return ""
}

var routeParameter = regexp.MustCompile(`^[A-Za-z_$][\w$]*\.params\.[A-Za-z_$][\w$]*$`)

// formPlace reports whether the row's recognizer or policy reads its form at
// the operation u records. Each place below is one an end-to-end test rescans
// after writing the form there; a row without a case here is never listed.
func formPlace(r *analysis.AnalysisReport, u analysis.CandidateUse, id string, project ProtectionProject) bool {
	switch id {
	case "xss.js.escape-html", "xss.js.he-encode", "xss.js.entities-encode", "xss.js.sanitize-html",
		"xss.js.dompurify", "xss.js.isomorphic-dompurify", "xss.js.allowlist-replace", "xss.js.delete-angles":
		// The value's own transfer chain reaches these outputs.
		return slices.Contains([]string{"html_response", "browser_output", "vue_output"}, u.Sink.Kind) || templateOutput(u, ".ejs", ".hbs", ".handlebars")
	case "xss.js.json-script-escape":
		// A script element of a server HTML response.
		return u.Sink.Kind == "html_response"
	case "xss.js.ejs-escaped-output":
		return templateOutput(u, ".ejs")
	case "xss.js.handlebars-escaped-output":
		return templateOutput(u, ".hbs", ".handlebars")
	case "xss.js.vue-text-interpolation":
		return u.Sink.Kind == "vue_output"
	case "xss.js.react-text-child":
		// In a Next.js project a React text child records nothing at all. The
		// scanner's own project rule is not available here, so the row is
		// withheld whenever a manifest declares next or the report shows any
		// other sign of a Next.js project.
		return u.Sink.Kind == "browser_output" && u.APIModel != nil && u.APIModel.Library == "react" && !project.NextManifest && !maybeNextProject(r)
	case "xss.js.angular-default-sanitization":
		return u.Sink.Kind == "angular_output"
	case "path.js.allowlist", "path.js.prefix_boundary", "path.js.relative":
		return u.Path != nil && u.Path.Operation != "hbs.render.layout" && !strings.HasPrefix(u.Path.Operation, "adm-zip.")
	case "path.js.single_component":
		return u.Path != nil && u.Path.Operation == "res.sendFile" && routeParameterOnly(u)
	case "path.js.framework_root":
		return u.Path != nil && u.Path.Operation == "res.sendFile"
	case "path.js.component_sanitizer":
		return u.Path != nil && nextEntry(r, u)
	case "path.js.library_entry_check":
		return u.Path != nil && u.Path.Operation == "adm-zip.extractAllTo"
	case "redirect.js.fixed-origin", "redirect.js.fixed-prefix":
		return u.Redirect != nil && u.Redirect.Operation == "res.redirect"
	case "redirect.js.parsed-origin-compare":
		return u.Redirect != nil
	case "sql.js.bound-parameters":
		return u.APIModel != nil && u.APIModel.ID == SQLTextContract
	case "nosql.js.mongodb-data-only":
		return u.APIModel != nil && u.APIModel.ID == MongoDBDocumentContract
	case "command.js.guard-contracts":
		return u.Command != nil
	case "ssrf.js.host-allowlist":
		return u.Outbound != nil
	}
	return false
}

func templateOutput(u analysis.CandidateUse, extensions ...string) bool {
	return u.Sink.Kind == "template_output" && slices.Contains(extensions, strings.ToLower(filepath.Ext(u.Sink.Span.File)))
}

// routeParameterOnly: every request value reaching the path slot is read as a
// named route parameter.
func routeParameterOnly(u analysis.CandidateUse) bool {
	found := false
	for _, p := range u.Path.Paths {
		if p.Operand != analysis.PathSlotFile {
			continue
		}
		if p.Dependency < 0 || p.Dependency >= len(u.Dependencies) || !routeParameter.MatchString(u.Dependencies[p.Dependency].Source.Text) {
			return false
		}
		found = true
	}
	return found
}

func nextFramework(e analysis.EntryPoint) bool {
	return e.HTTP != nil && strings.HasPrefix(e.HTTP.Framework, "nextjs")
}

func nextEntry(r *analysis.AnalysisReport, u analysis.CandidateUse) bool {
	for _, e := range r.Entries {
		if e.ID == u.EntryID {
			return nextFramework(e)
		}
	}
	return false
}

// maybeNextProject is true when the report has a Next.js entry or a
// next.config file, or when an entry filter may have removed such entries.
func maybeNextProject(r *analysis.AnalysisReport) bool {
	if s := r.SelectedScope; s != nil && (s.Route != "" || s.Kind != "" || s.ID != "") {
		return true
	}
	return slices.ContainsFunc(r.Entries, nextFramework) || slices.ContainsFunc(r.Files, func(e analysis.Evidence) bool {
		return strings.HasPrefix(filepath.Base(e.Span.File), "next.config.")
	})
}
