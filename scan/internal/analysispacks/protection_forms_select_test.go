package analysispacks_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// selectionReport is one entry, dispatch and callable in language, with one
// use per argument bound to it.
func selectionReport(language, entryKind, framework string, uses ...analysis.CandidateUse) *analysis.AnalysisReport {
	e := analysis.EntryPoint{ID: "entry", Kind: entryKind}
	if framework != "" {
		e.HTTP = &analysis.HTTPEntryMetadata{Framework: framework}
	}
	r := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{e},
		DispatchBindings:   []analysis.DispatchBinding{{ID: "dispatch", EntryID: "entry", CallableID: "callable"}},
		Callables:          []analysis.Callable{{ID: "callable", Language: language}},
		InvocationContexts: []analysis.InvocationContext{{ID: "context", EntryID: "entry", DispatchBindingID: "dispatch"}}}
	for i, u := range uses {
		u.ID, u.EntryID, u.InvocationContextID = "use"+string(rune('a'+i)), "entry", "context"
		r.Uses = append(r.Uses, u)
	}
	return r
}

// serverXSSUse writes req.query.q whole into a response's own markup.
func serverXSSUse(context string) analysis.CandidateUse {
	markup := "`<p>${req.query.q}</p>`"
	return analysis.CandidateUse{Kind: "xss_candidate", Sink: analysis.Evidence{Kind: "html_response", Text: "res.send(" + markup + ")", Span: analysis.Span{File: "app.js"}},
		Dependencies: []analysis.Dependency{{Source: analysis.Evidence{Text: "req.query.q"}, Transfers: []analysis.Evidence{{Kind: "expression", Text: markup}}}},
		XSS:          &analysis.XSSFacts{EntryKind: "server", OutputContext: context, Protection: "raw"}}
}

// scriptUse is a response that writes the value as a whole script expression.
func scriptUse() analysis.CandidateUse {
	u := serverXSSUse("script")
	markup := "`<script>const data = ${req.query.q};</script>`"
	u.Sink.Text = "res.send(" + markup + ")"
	u.Dependencies = []analysis.Dependency{{Source: analysis.Evidence{Text: "req.query.q"},
		Transfers: []analysis.Evidence{{Kind: "expression", Text: "${req.query.q}"}, {Kind: "expression", Text: markup}}}}
	return u
}

// TestSelectProtectionForms is AC-1.
func TestSelectProtectionForms(t *testing.T) {
	sel := func(r *analysis.AnalysisReport) *analysis.UseProtectionForms {
		return analysispacks.SelectProtectionForms(r, r.Uses[0], analysispacks.ProtectionProject{})
	}
	notRecognizedXSS := []string{"xss.js.encoder-with-options", "xss.js.script-serializer", "xss.js.unlisted-sanitizer"}

	text := sel(selectionReport("javascript", "http", "express", serverXSSUse("html_text")))
	if text == nil || text.ContextSource != analysis.ProtectionContextXSS || !slices.Equal(text.Contexts, []string{"html_text"}) {
		t.Fatalf("html_text use: %+v", text)
	}
	// Server response: the value-chain rows for HTML text, not the client-only
	// DOMPurify row, the script escape, the view-engine or framework rows.
	want := []string{"xss.js.allowlist-replace", "xss.js.delete-angles", "xss.js.entities-encode", "xss.js.escape-html",
		"xss.js.he-encode", "xss.js.isomorphic-dompurify", "xss.js.sanitize-html"}
	if !slices.Equal(text.Recognized, want) || len(text.Judged) != 0 || !slices.Equal(text.NotRecognized, notRecognizedXSS) {
		t.Fatalf("html_text lists %+v", text)
	}

	script := sel(selectionReport("javascript", "http", "express", scriptUse()))
	if p := sel(selectionReport("javascript", "http", "express", serverXSSUse("script"))); len(p.Recognized) != 0 || p.ContextSource != analysis.ProtectionContextNone {
		t.Fatalf("script without saved markup lists %+v", p)
	}
	if !slices.Equal(script.Recognized, []string{"xss.js.json-script-escape"}) {
		t.Fatalf("script lists %v", script.Recognized)
	}

	// No established context: no row with contexts, only the rows that hold anywhere.
	unknown := sel(selectionReport("typescript", "http", "express", serverXSSUse("unknown")))
	if unknown.ContextSource != analysis.ProtectionContextNone || len(unknown.Contexts) != 0 || unknown.Language != "typescript" ||
		len(unknown.Recognized) != 0 || !slices.Equal(unknown.NotRecognized, notRecognizedXSS) {
		t.Fatalf("unknown context lists %+v", unknown)
	}

	// Markup built around the value before a whole-output sink: no context.
	built := serverXSSUse("html_text")
	built.Sink = analysis.Evidence{Kind: "browser_output", Text: "el.innerHTML = '<a href=\"' + v + '\">x</a>'"}
	built.XSS.EntryKind = "client"
	built.Dependencies = []analysis.Dependency{{Source: analysis.Evidence{Text: "location.search"},
		Transfers: []analysis.Evidence{{Kind: "assignment", Text: "v = location.search"}, {Kind: "expression", Text: "'<a href=\"' + v"}}}}
	if p := sel(selectionReport("javascript", "browser", "", built)); len(p.Recognized) != 0 || p.ContextSource != analysis.ProtectionContextNone {
		t.Fatalf("markup-built value lists %+v", p)
	}

	// Browser output: DOMPurify is listed, server-only rows are not.
	dom := serverXSSUse("html_text")
	dom.Sink.Kind, dom.Sink.Text, dom.XSS.EntryKind = "browser_output", "document.querySelector('.result > p').innerHTML = q", "client"
	dom.Dependencies[0].Transfers = []analysis.Evidence{{Kind: "assignment", Text: "q = new URLSearchParams(location.search).get('q')"}}
	browser := sel(selectionReport("javascript", "browser", "", dom))
	if !slices.Contains(browser.Recognized, "xss.js.dompurify") || slices.Contains(browser.Recognized, "xss.js.ejs-escaped-output") {
		t.Fatalf("browser lists %v", browser.Recognized)
	}
	// A React output gets the text-child row unless the report shows a Next.js project.
	dom.APIModel = &analysis.APIModel{ID: "browser-output-v1", Library: "react"}
	if p := sel(selectionReport("javascript", "browser", "", dom)); !slices.Contains(p.Recognized, "xss.js.react-text-child") {
		t.Fatalf("react lists %v", p.Recognized)
	}
	next := selectionReport("javascript", "browser", "", dom)
	next.Files = []analysis.Evidence{{Kind: "file", Span: analysis.Span{File: "web/next.config.mjs"}}}
	if p := sel(next); slices.Contains(p.Recognized, "xss.js.react-text-child") {
		t.Fatal("React text child listed in a Next.js project")
	}

	// Angular: only its own binding row; a listed encoder there is recorded unknown.
	angular := serverXSSUse("html_text")
	angular.Sink.Kind, angular.XSS.EntryKind = "angular_output", "client"
	if p := sel(selectionReport("javascript", "browser", "", angular)); !slices.Equal(p.Recognized, []string{"xss.js.angular-default-sanitization"}) {
		t.Fatalf("angular lists %v", p.Recognized)
	}

	// Views: the engine's own row and the value-chain rows; Pug lists none.
	for file, row := range map[string]string{"views/a.ejs": "xss.js.ejs-escaped-output", "views/a.hbs": "xss.js.handlebars-escaped-output", "views/a.pug": ""} {
		view := serverXSSUse("html_text")
		view.Sink = analysis.Evidence{Kind: "template_output", Text: "<%- name %>", Span: analysis.Span{File: file}}
		if strings.HasSuffix(file, ".hbs") {
			view.Sink.Text = "{{{name}}}"
		}
		view.Dependencies[0].Transfers = nil
		p := sel(selectionReport("javascript", "http", "express", view))
		if row == "" && len(p.Recognized) != 0 || row != "" && (!slices.Contains(p.Recognized, row) || !slices.Contains(p.Recognized, "xss.js.escape-html")) {
			t.Fatalf("%s lists %v", file, p.Recognized)
		}
	}

	// Path: the slot decides the rows; operation and source decide the place rows.
	path := func(op, slot, source string) analysis.CandidateUse {
		return analysis.CandidateUse{Kind: "path_traversal_candidate", Dependencies: []analysis.Dependency{{Source: analysis.Evidence{Text: source}, SinkSlot: slot}},
			Path: &analysis.PathFacts{Operation: op, Paths: []analysis.PathFlow{{Dependency: 0, Operand: slot, Protection: "raw"}}}}
	}
	read := sel(selectionReport("javascript", "http", "express", path("fs.readFile", "path", "req.query.name")))
	if read.ContextSource != analysis.ProtectionContextOperandSlots || !slices.Equal(read.Recognized, []string{"path.js.allowlist", "path.js.prefix_boundary", "path.js.relative"}) {
		t.Fatalf("readFile lists %+v", read)
	}
	send := sel(selectionReport("javascript", "http", "express", path("res.sendFile", "path", "req.params.name")))
	if !slices.Contains(send.Recognized, "path.js.framework_root") || !slices.Contains(send.Recognized, "path.js.single_component") {
		t.Fatalf("sendFile lists %v", send.Recognized)
	}
	if p := sel(selectionReport("javascript", "http", "express", path("res.sendFile", "path", "req.query.name"))); slices.Contains(p.Recognized, "path.js.single_component") {
		t.Fatal("single_component listed for a query value")
	}
	archive := sel(selectionReport("javascript", "http", "express", path("adm-zip.extractAllTo", "archive", "req.files.archive.data")))
	if !slices.Equal(archive.Recognized, []string{"path.js.library_entry_check"}) {
		t.Fatalf("archive lists %v", archive.Recognized)
	}
	if p := sel(selectionReport("javascript", "http", "nextjs", path("fs.writeFile", "path", "file.name"))); !slices.Contains(p.Recognized, "path.js.component_sanitizer") {
		t.Fatalf("Next.js write lists %v", p.Recognized)
	}

	// Judged rows by contract; a context-free judged row needs no context.
	sql := analysis.CandidateUse{Kind: "sql_query_candidate", APIModel: analysispacks.SQLContract(analysispacks.SQLTextContract)}
	if p := sel(selectionReport("javascript", "http", "express", sql)); !slices.Equal(p.Judged, []string{"sql.js.bound-parameters"}) || !slices.Equal(p.Contexts, []string{"sql_parameters", "sql_text"}) {
		t.Fatalf("sql lists %+v", p)
	}
	if p := sel(selectionReport("javascript", "http", "express", analysis.CandidateUse{Kind: "sql_query_candidate", APIModel: analysispacks.SQLContract("sequelize-raw-query-v1")})); len(p.Judged) != 0 || p.ContextSource != analysis.ProtectionContextNone {
		t.Fatalf("driver sql lists %+v", p)
	}
	command := sel(selectionReport("javascript", "http", "express", analysis.CandidateUse{Kind: "command_execution_candidate", Command: &analysis.CommandFacts{}}))
	if command.ContextSource != analysis.ProtectionContextNone || !slices.Equal(command.Judged, []string{"command.js.guard-contracts"}) {
		t.Fatalf("command lists %+v", command)
	}

	// No row for the language or the kind: no field.
	if p := sel(selectionReport("python", "http", "flask", serverXSSUse("html_text"))); p != nil {
		t.Fatalf("Python use got %+v", p)
	}
	if p := sel(selectionReport("javascript", "http", "express", analysis.CandidateUse{Kind: "log_sink_candidate"})); p != nil {
		t.Fatalf("log use got %+v", p)
	}
}

// TestAttachProtectionForms: the report saves exactly the referenced rows,
// each equal to the catalog row's JSON, and the result validates.
func TestAttachProtectionForms(t *testing.T) {
	r := selectionReport("javascript", "http", "express", scriptUse(), analysis.CandidateUse{Kind: "log_sink_candidate"})
	analysispacks.AttachProtectionForms(r, analysispacks.ProtectionProject{})
	c := r.ProtectionFormCatalog
	if c == nil || c.SHA256 != analysispacks.ProtectionCatalogDigest() || r.Uses[1].ProtectionForms != nil {
		t.Fatalf("catalog %+v", c)
	}
	var ids []string
	for _, row := range c.Rows {
		ids = append(ids, row.ID)
		p, _ := analysispacks.LookupProtectionForm(row.ID)
		a, _ := json.Marshal(p)
		b, _ := json.Marshal(row)
		if string(a) != string(b) {
			t.Fatalf("saved row %s differs from the catalog row", row.ID)
		}
	}
	if !slices.Equal(ids, []string{"xss.js.encoder-with-options", "xss.js.json-script-escape", "xss.js.script-serializer", "xss.js.unlisted-sanitizer"}) {
		t.Fatalf("rows %v", ids)
	}
	empty := selectionReport("javascript", "http", "express", analysis.CandidateUse{Kind: "log_sink_candidate"})
	analysispacks.AttachProtectionForms(empty, analysispacks.ProtectionProject{})
	if empty.ProtectionFormCatalog != nil {
		t.Fatal("catalog saved with no referenced row")
	}
}
