package langjs

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// The tests in this file tie the protection-form catalog to the production
// recognizers in both directions. Every fixture runs through the JS analyzer
// (Analyze: langjs.Run, parse.Assemble and analysispacks.Attach); the only
// direct calls are to verifiedOutputProtection for the module table and to
// xssPathProtection for escaped outputs in contexts no escaping adapter emits.

const formPrelude = "const express=require('express');const ejs=require('ejs');const app=express();"

func formRow(t *testing.T, id string) analysispacks.ProtectionForm {
	t.Helper()
	row, ok := analysispacks.LookupProtectionForm(id)
	if !ok {
		t.Fatalf("no catalog row %s", id)
	}
	return row
}

func analyzeRoot(t *testing.T, files map[string]string, entry string) *analysis.AnalysisReport {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		writeSource(t, root, name, text)
	}
	r, err := Analyze(root, entry)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// onlyXSS returns the single XSS record of a report.
func onlyXSS(t *testing.T, r *analysis.AnalysisReport) analysis.CandidateUse {
	t.Helper()
	uses := xssUses(r)
	if len(uses) != 1 {
		t.Fatalf("want one XSS record, got %d: %v", len(uses), summarize(uses))
	}
	return uses[0]
}

func protectedXSS(u analysis.CandidateUse) bool {
	return u.XSS.Protection == "encoded" || u.XSS.Protection == "sanitized"
}

// serverContextPage places expr in an Express HTML response at each output context.
var serverContextPage = map[string]string{
	"html_text":          "res.send(`<p>${%s}</p>`)",
	"html_attribute":     "res.send(`<input value=\"${%s}\">`)",
	"unquoted_attribute": "res.send(`<input value=${%s}>`)",
	"url":                "res.send(`<a href=\"${%s}\">x</a>`)",
	"script":             "res.send(`<script>var d=${%s}</script>`)",
	"style":              "res.send(`<style>${%s}</style>`)",
	"html_tag":           "res.send(`<div ${%s}>`)",
	"active_attribute":   "res.send(`<div onclick=\"${%s}\">`)",
	"template_code":      "res.send(ejs.render(%s))",
}

// serverForms apply each recognized server-capable XSS row to req.query.q.
var serverForms = map[string]struct{ imports, expr string }{
	"xss.js.escape-html":          {"const escapeHtml=require('escape-html');", "escapeHtml(req.query.q)"},
	"xss.js.he-encode":            {"const he=require('he');", "he.encode(req.query.q)"},
	"xss.js.entities-encode":      {"const entities=require('entities');", "entities.encodeHTML(req.query.q)"},
	"xss.js.sanitize-html":        {"const sanitizeHtml=require('sanitize-html');", "sanitizeHtml(req.query.q)"},
	"xss.js.isomorphic-dompurify": {"const DOMPurify=require('isomorphic-dompurify');", "DOMPurify.sanitize(req.query.q)"},
	"xss.js.dompurify":            {"const DOMPurify=require('dompurify');", "DOMPurify.sanitize(req.query.q)"},
	"xss.js.json-script-escape":   {"", `JSON.stringify(req.query.q).replace(/</g,'\\u003c')`},
	"xss.js.allowlist-replace":    {"", `req.query.q.replace(/[^\w-]/g,'')`},
	"xss.js.delete-angles":        {"", `req.query.q.replace(/[<"']/g,'')`},
}

// serverXSS runs one Express handler and returns its single XSS record.
func serverXSS(t *testing.T, imports, body string, extra map[string]string) analysis.CandidateUse {
	t.Helper()
	files := map[string]string{"app.js": formPrelude + imports + "app.get('/a',(req,res)=>{" + body + "});"}
	for name, text := range extra {
		files[name] = text
	}
	return onlyXSS(t, analyzeRoot(t, files, ""))
}

// templateContextPage places an escaped EJS output at each output context the
// HTML context classifier can give a template position.
var templateContextPage = map[string]string{
	"html_text":          `<p><%= value %></p>`,
	"html_attribute":     `<input value="<%= value %>">`,
	"unquoted_attribute": `<input value=<%= value %>>`,
	"url":                `<a href="<%= value %>">x</a>`,
	"script":             `<script>var d=<%= value %></script>`,
	"style":              `<style><%= value %></style>`,
	"html_tag":           `<div <%= value %>>`,
	"active_attribute":   `<div onclick="<%= value %>">`,
}

func templateXSS(t *testing.T, engine, view string) analysis.CandidateUse {
	t.Helper()
	files := map[string]string{
		"app.js":               formPrelude + "app.set('view engine','" + engine + "');app.get('/x',(req,res)=>{res.render('page',{value:req.query.q})});",
		"views/page." + engine: view,
	}
	return onlyXSS(t, analyzeRoot(t, files, "app.js"))
}

// browserContextSink places a client expression at the browser output contexts
// the DOM adapter records.
var browserContextSink = map[string]string{
	"html_text": "document.body.innerHTML=%s",
	"url":       "const link=document.querySelector('a');link.href=%s",
	"script":    "setTimeout(%s,1)",
}

func browserXSS(t *testing.T, source string) analysis.CandidateUse {
	t.Helper()
	return onlyXSS(t, analyzeRoot(t, map[string]string{"browser.js": source}, ""))
}

func angularXSS(t *testing.T, expression, template string) analysis.CandidateUse {
	t.Helper()
	return onlyXSS(t, analyzeRoot(t, map[string]string{
		"component.ts": "import {Component,inject} from '@angular/core';import {ActivatedRoute} from '@angular/router';import {DomSanitizer} from '@angular/platform-browser';import DOMPurify from 'dompurify';@Component({templateUrl:'./page.html'}) export class Page {private route=inject(ActivatedRoute);private sanitizer=inject(DomSanitizer);run(){const q=this.route.snapshot.queryParams.q;this.value=" + expression + "}}",
		"page.html":    template,
	}, ""))
}

// TestProtectionFormContexts is the AC-2 context matrix: each recognized XSS
// row, applied to a request value, is protected exactly in its row's contexts.
func TestProtectionFormContexts(t *testing.T) {
	contexts := analysispacks.XSSOutputContexts()
	covered := map[string]bool{}
	check := func(t *testing.T, row analysispacks.ProtectionForm, context string, u analysis.CandidateUse) {
		t.Helper()
		if u.XSS.OutputContext != context {
			t.Fatalf("%s: fixture context %s, want %s", row.ID, u.XSS.OutputContext, context)
		}
		if want := slices.Contains(row.Contexts, context); protectedXSS(u) != want {
			t.Fatalf("%s in %s: protection %s (%s), want protected=%v", row.ID, context, u.XSS.Protection, u.XSS.ProtectionReason, want)
		}
	}
	for id, form := range serverForms {
		row := formRow(t, id)
		covered[id] = true
		for _, context := range contexts {
			t.Run(id+"/server/"+context, func(t *testing.T) {
				u := serverXSS(t, form.imports, fmt.Sprintf(serverContextPage[context], form.expr), nil)
				if row.Environment == "client" {
					// A client-only form gives no protection in server code.
					if protectedXSS(u) {
						t.Fatalf("%s in server code: protection %s", id, u.XSS.Protection)
					}
					return
				}
				check(t, row, context, u)
			})
		}
	}
	// Browser rows: the DOM adapter records html_text, url and script.
	for id, expr := range map[string]string{
		"xss.js.dompurify":            "DOMPurify.sanitize(location.hash)",
		"xss.js.isomorphic-dompurify": "DOMPurify.sanitize(location.hash)",
	} {
		row := formRow(t, id)
		for context, sink := range browserContextSink {
			t.Run(id+"/browser/"+context, func(t *testing.T) {
				u := browserXSS(t, "import DOMPurify from '"+row.Library+"';"+fmt.Sprintf(sink, expr))
				check(t, row, context, u)
			})
		}
	}
	// Template autoescape: escaped EJS output at every context a template
	// position can have; template_code is never an escaped template position,
	// so the escaped branch of the production recognizer is called for it.
	row := formRow(t, "xss.js.template-autoescape")
	covered[row.ID] = true
	for context, view := range templateContextPage {
		t.Run(row.ID+"/"+context, func(t *testing.T) {
			check(t, row, context, templateXSS(t, "ejs", view))
		})
	}
	for _, context := range contexts {
		protection, _, _ := (&flow{}).xssPathProtection(value{}, context, true)
		if got, want := protection == "encoded", slices.Contains(row.Contexts, context); got != want {
			t.Errorf("escaped output in %s: %s, want protected=%v", context, protection, want)
		}
	}
	// Angular default sanitization: the adapter records [innerHTML] as
	// html_text and [href]/[src] as url, and no other context.
	row = formRow(t, "xss.js.angular-default-sanitization")
	covered[row.ID] = true
	for context, template := range map[string]string{"html_text": `<div [innerHTML]="value"></div>`, "url": `<a [href]="value">x</a>`} {
		t.Run(row.ID+"/"+context, func(t *testing.T) {
			check(t, row, context, angularXSS(t, "q", template))
		})
	}
	for _, p := range analysispacks.ProtectionForms() {
		if p.Basis == analysispacks.ProtectionRecognized && slices.Contains(p.Kinds, "xss_candidate") && !covered[p.ID] {
			t.Errorf("recognized XSS row %s has no context-matrix fixture", p.ID)
		}
	}
}

// TestProtectionFormNegativeShapes is AC-3: the nearest shapes each recognized
// XSS row does not accept give no protection.
func TestProtectionFormNegativeShapes(t *testing.T) {
	text := serverContextPage["html_text"]
	for _, tt := range []struct{ name, imports, expr string }{
		{"two-argument encoder", "const he=require('he');", "he.encode(req.query.q,{useNamedReferences:true})"},
		{"two-argument escape-html", "const escapeHtml=require('escape-html');", "escapeHtml(req.query.q,1)"},
		{"comment between the parentheses", "const he=require('he');", "he.encode(req.query.q /* note */)"},
		{"local alias of the method", "const he=require('he');const enc=he.encode;", "enc(req.query.q)"},
		{"reassigned import binding", "let he=require('he');he={encode:v=>v};", "he.encode(req.query.q)"},
		{"shadowed import binding", "const he=require('he');", "((he)=>he.encode(req.query.q))({encode:v=>v})"},
		{"inline require", "", "require('he').encode(req.query.q)"},
		{"require inside the handler", "", "(()=>{const he=require('he');return he.encode(req.query.q)})()"},
		{"destructured from the default binding", "const he=require('he');const {encode}=he;", "encode(req.query.q)"},
		{"bracket member access", "const he=require('he');", "he['encode'](req.query.q)"},
		{"unlisted method", "const he=require('he');", "he.escape(req.query.q)"},
		{"member call on a direct-call binding", "const escapeHtml=require('escape-html');", "escapeHtml.call(req.query.q)"},
		{"later unknown transform", "const he=require('he');", "he.encode(req.query.q).toUpperCase()"},
		{"wrapper class method", "const he=require('he');class Text{static esc(v){return he.encode(v)}}", "Text.esc(req.query.q)"},
		{"server-side dompurify", "const DOMPurify=require('dompurify');", "DOMPurify.sanitize(req.query.q)"},
		{"non-empty allow-list replacement", "", `req.query.q.replace(/[^\w-]/g,'_')`},
		{"non-global deletion", "", `req.query.q.replace('<','')`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if u := serverXSS(t, tt.imports, fmt.Sprintf(text, tt.expr), nil); protectedXSS(u) {
				t.Fatalf("protection %s (%s)", u.XSS.Protection, u.XSS.ProtectionReason)
			}
		})
	}
	for _, tt := range []struct{ name, context, expr string }{
		{"angle deletion without quotes in an attribute", "html_attribute", `req.query.q.replace(/</g,'')`},
		{"JSON without the angle escape", "script", `JSON.stringify(req.query.q)`},
		{"angle escape without JSON", "script", `req.query.q.replace(/</g,'\\u003c')`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if u := serverXSS(t, "", fmt.Sprintf(serverContextPage[tt.context], tt.expr), nil); protectedXSS(u) {
				t.Fatalf("protection %s", u.XSS.Protection)
			}
		})
	}
	t.Run("sanitize-html pinned to an advisory version", func(t *testing.T) {
		u := serverXSS(t, "const sanitizeHtml=require('sanitize-html');", fmt.Sprintf(text, "sanitizeHtml(req.query.q)"),
			map[string]string{"package.json": `{"dependencies":{"express":"4.18.2","sanitize-html":"1.4.2"}}`})
		if u.XSS.Protection != "ineffective" {
			t.Fatalf("protection %s", u.XSS.Protection)
		}
	})
	for _, tt := range []struct{ name, engine, view string }{
		{"raw EJS output", "ejs", `<p><%- value %></p>`},
		{"Handlebars triple braces", "hbs", `<p>{{{value}}}</p>`},
		{"raw Pug output", "pug", `p !{value}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if u := templateXSS(t, tt.engine, tt.view); protectedXSS(u) {
				t.Fatalf("protection %s", u.XSS.Protection)
			}
		})
	}
	for _, tt := range []struct{ name, expression string }{
		{"Angular trust bypass", "this.sanitizer.bypassSecurityTrustHtml(q)"},
		{"Angular field through a listed sanitizer", "DOMPurify.sanitize(q)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if u := angularXSS(t, tt.expression, `<div [innerHTML]="value"></div>`); protectedXSS(u) {
				t.Fatalf("protection %s", u.XSS.Protection)
			}
		})
	}
}

// TestProtectionFormAcceptedShapes runs the accepted variants each XSS row's
// form names, so a narrowed recognizer fails here.
func TestProtectionFormAcceptedShapes(t *testing.T) {
	text := serverContextPage["html_text"]
	for _, tt := range []struct{ name, imports, expr string }{
		{"he namespace import", "import * as he from 'he';", "he.encode(req.query.q)"},
		{"he default import", "import he from 'he';", "he.escapeHTML(req.query.q)"},
		{"he named import with a local rename", "import {encode as enc} from 'he';", "enc(req.query.q)"},
		{"he destructured require", "const {encodeHTML}=require('he');", "encodeHTML(req.query.q)"},
		{"he require member", "const enc=require('he').encode;", "enc(req.query.q)"},
		{"entities named import", "import {encode} from 'entities';", "encode(req.query.q)"},
		{"escape-html any local name", "import esc from 'escape-html';", "esc(req.query.q)"},
		{"sanitize-html default import", "import clean from 'sanitize-html';", "clean(req.query.q)"},
		{"isomorphic-dompurify named import", "import {sanitize} from 'isomorphic-dompurify';", "sanitize(req.query.q)"},
		{"encoder in a followed helper", "const he=require('he');function esc(v){return he.encode(v)}", "esc(req.query.q)"},
		{"replaceAll allow-list", "", `req.query.q.replaceAll(/[^a-zA-Z0-9]+/g,'')`},
		{"angle replacement with an entity", "", `req.query.q.replace(/</g,'&lt;')`},
		{"replaceAll of the angle literal", "", `req.query.q.replaceAll('<','')`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if u := serverXSS(t, tt.imports, fmt.Sprintf(text, tt.expr), nil); !protectedXSS(u) {
				t.Fatalf("protection %s (%s)", u.XSS.Protection, u.XSS.ProtectionReason)
			}
		})
	}
	t.Run("JSON then x3c escape", func(t *testing.T) {
		if u := serverXSS(t, "", fmt.Sprintf(serverContextPage["script"], `JSON.stringify(req.query.q).replace(/</g,'\\x3c')`), nil); !protectedXSS(u) {
			t.Fatalf("protection %s", u.XSS.Protection)
		}
	})
	for _, tt := range []struct{ name, engine, view string }{
		{"Handlebars double braces", "hbs", `<p>{{value}}</p>`},
		{"Pug escaped interpolation", "pug", `p #{value}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if u := templateXSS(t, tt.engine, tt.view); u.XSS.Protection != "encoded" {
				t.Fatalf("protection %s", u.XSS.Protection)
			}
		})
	}
	for _, tt := range []struct{ name, file, source string }{
		{"Vue text interpolation", "view.vue", `<script setup>const value=location.hash</script><template><div>{{value}}</div></template>`},
		{"React JSX text child", "browser.jsx", "import React from 'react';const value=location.hash;const View=()=> <p>{value}</p>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if u := onlyXSS(t, analyzeRoot(t, map[string]string{tt.file: tt.source}, "")); u.XSS.Protection != "encoded" {
				t.Fatalf("protection %s", u.XSS.Protection)
			}
		})
	}
}

// TestProtectionFormLimits pins the recognizer behaviour each limit sentence
// states, so a change to the recognizer forces the row to be rewritten.
func TestProtectionFormLimits(t *testing.T) {
	script := serverContextPage["script"]
	for _, tt := range []struct{ name, row, keyword, page, expr string }{
		{"sticky allow-list is still accepted", "xss.js.allowlist-replace", "y (sticky) flag", serverContextPage["html_text"], `req.query.q.replace(/[^\w-]/gy,'')`},
		{"sticky angle deletion is still accepted", "xss.js.delete-angles", "y (sticky) flag", serverContextPage["html_text"], `req.query.q.replace(/</gy,'')`},
		{"sticky script escape is still accepted", "xss.js.json-script-escape", "y flag", script, `JSON.stringify(req.query.q).replace(/</gy,'\\u003c')`},
		// One backslash in the JS source: the replacement is the character '<'.
		{"single-backslash escape is still accepted", "xss.js.json-script-escape", "single-backslash", script, "JSON.stringify(req.query.q).replace(/</g,'" + `\` + "u003c')"},
		{"a call between JSON and the escape is still accepted", "xss.js.json-script-escape", "unchanged", script, `JSON.stringify(req.query.q).slice(1,-1).replace(/</g,'\\u003c')`},
		{"a named binding's member chain is still accepted", "xss.js.he-encode", "member chain", serverContextPage["html_text"], `encode.bind(null)(req.query.q)`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			row := formRow(t, tt.row)
			if !strings.Contains(row.Limit, tt.keyword) {
				t.Fatalf("%s limit does not state %q", row.ID, tt.keyword)
			}
			if u := serverXSS(t, "const {encode}=require('he');", fmt.Sprintf(tt.page, tt.expr), nil); !protectedXSS(u) {
				t.Fatalf("protection %s: the limit sentence of %s is stale", u.XSS.Protection, row.ID)
			}
		})
	}
	t.Run("browser innerHTML ignores the template position", func(t *testing.T) {
		u := browserXSS(t, "import DOMPurify from 'dompurify';document.body.innerHTML=`<input value=\"${DOMPurify.sanitize(location.hash)}\">`")
		if u.XSS.OutputContext != "html_text" || !protectedXSS(u) {
			t.Fatalf("%s/%s: the dompurify limit sentence is stale", u.XSS.OutputContext, u.XSS.Protection)
		}
	})
	t.Run("new URL with a request base is suppressed", func(t *testing.T) {
		r := analyzeRoot(t, map[string]string{"app.js": formPrelude + "app.get('/a',(req,res)=>{res.redirect(new URL('/p/'+req.query.to,req.query.base))});"}, "")
		if n := len(usesOf(r, "open_redirect_candidate", "")); n != 0 {
			t.Fatalf("%d redirect records: the fixed-origin limit sentence is stale", n)
		}
	})
	t.Run("a separator alone is classified as a bounded prefix", func(t *testing.T) {
		row := formRow(t, "path.js.prefix_boundary")
		r := analyzeRoot(t, map[string]string{"app.js": formPrelude + "const fs=require('fs');const path=require('path');" +
			"app.get('/a',(req,res)=>{const p=path.resolve('/srv',req.query.name);if(!p.startsWith(path.sep))return res.end();res.send(fs.readFileSync(p))});"}, "")
		if !strings.Contains(row.Limit, "startsWith(path.sep)") || !slices.Contains(pathGuardKinds(r), analysis.PathGuardPrefixBoundary) {
			t.Fatalf("guards %v: the prefix_boundary limit sentence is stale", pathGuardKinds(r))
		}
	})
	t.Run("a line break after the leading slash is accepted as a fixed prefix", func(t *testing.T) {
		row := formRow(t, "redirect.js.fixed-prefix")
		r := analyzeRoot(t, map[string]string{"app.js": formPrelude + "app.get('/a',(req,res)=>{res.redirect(`/\n${req.query.to}`)});"}, "")
		if !strings.Contains(row.Limit, "line break") || len(usesOf(r, "open_redirect_candidate", "")) != 0 {
			t.Fatal("the fixed-prefix limit sentence is stale")
		}
	})
	t.Run("sanitize-html version range is not matched", func(t *testing.T) {
		u := serverXSS(t, "const sanitizeHtml=require('sanitize-html');", fmt.Sprintf(serverContextPage["html_text"], "sanitizeHtml(req.query.q)"),
			map[string]string{"package.json": `{"dependencies":{"express":"4.18.2","sanitize-html":"^1.4.2"}}`})
		if u.XSS.Protection != "sanitized" {
			t.Fatalf("protection %s", u.XSS.Protection)
		}
	})
}
