package langjs

import (
	"strings"
	"testing"
)

func TestTemplateEmittedHTML(t *testing.T) {
	for _, lang := range []string{"js", "ts"} {
		setup := "const express=require('express');"
		if lang == "ts" {
			setup = "import express from 'express';"
		}
		for _, engine := range []struct{ ext, raw, escaped, field, conditional string }{
			{"ejs", "<%- start %>", "<%= start %>", "<%= q %>", "<% if (show) { %><%- start %><% } %>"},
			{"hbs", "{{{start}}}", "{{start}}", "{{q}}", "{{#if show}}{{{start}}}{{/if}}"},
		} {
			for _, tc := range []struct{ name, prefix, local, expected, context string }{
				{"literal", "<script>", "'ignored'", "unknown", "script"},
				{"raw opener", engine.raw, "'<script>'", "unknown", "script"},
				{"plain text", engine.raw, "'<p>'", "encoded", "html_text"},
				{"escaped opener", engine.escaped, "'<script>'", "encoded", "html_text"},
				{"unknown opener", engine.raw, "read()", "unknown", "unknown"},
				{"optional opener", engine.conditional, "'<script>'", "unknown", "unknown"},
				{"overridden opener", engine.raw, "'<p>',...other", "unknown", "unknown"},
				{"escaped spelling", engine.raw, "'\\x3cscript>'", "unknown", "unknown"},
			} {
				if engine.ext == "hbs" && strings.HasPrefix(tc.prefix, engine.raw) {
					// A helper of any name wins over the local, so its literal is not read.
					tc.expected, tc.context = "unknown", "unknown"
				}
				t.Run(lang+"/"+engine.ext+"/"+tc.name, func(t *testing.T) {
					root := t.TempDir()
					file := "app." + lang
					src := setup + "const app=express();app.set('view engine','" + engine.ext + "');app.get('/v0',(req,res)=>res.render('page',{start:" + tc.local + ",q:req.query.q}));"
					page := tc.prefix + engine.field + "</script>"
					writeSource(t, root, file, src)
					writeSource(t, root, "views/page."+engine.ext, page)
					r, err := Analyze(root, file)
					if err != nil {
						t.Fatal(err)
					}
					u := xssUses(r)
					if len(u) != 1 || len(u[0].Dependencies) != 1 {
						t.Fatalf("expected the single query field, got %d outputs", len(u))
					}
					if u[0].XSS.Protection != tc.expected || u[0].XSS.OutputContext != tc.context {
						t.Errorf("got %s in %s, want %s in %s", u[0].XSS.Protection, u[0].XSS.OutputContext, tc.expected, tc.context)
					}
					if !strings.Contains(u[0].Dependencies[0].Source.Text, "req.query") || u[0].Sink.Span.StartByte != len(tc.prefix) {
						t.Error("lost the query or field location")
					}
					if tc.context == "unknown" {
						for _, g := range u[0].Gaps {
							if g.Kind == "render_protection_unresolved" {
								return
							}
						}
						t.Error("missing explanation for earlier output")
					}
				})
			}
		}
	}
}

func TestTemplateEmittedHTMLBindings(t *testing.T) {
	for _, tc := range []struct{ name, engine, setup, locals, page, context string }{
		{"wrong closer", "ejs", "", "end:'</scripture>'", "<script><%- end %><%= q %>", "script"},
		{"overwritten key", "ejs", "", "end:'</script>',\\u0065nd:''", "<script><%- end %><%= q %>", "unknown"},
		{"overwritten text", "ejs", "", "end:'<p>',\\u0065nd:'<script>'", "<%- end %><%= q %>", "unknown"},
		{"conditional ejs", "ejs", "", "end:'<script>'", "<%- end %><% if (show) { %></script><% } %><%= q %>", "unknown"},
		{"conditional hbs", "hbs", "", "end:'<script>'", "{{{end}}}{{#if show}}</script>{{/if}}{{q}}", "unknown"},
		{"comment", "hbs", "", "end:'</script>'", "<script>{{!-- {{{end}}} --}}{{q}}", "script"},
		{"helper wins", "hbs", "const hbs=require('hbs');hbs.registerHelper('end',()=> '');", "end:'</script>'", "<script>{{{end}}}{{q}}", "unknown"},
		{"helper opens", "hbs", "const hbs=require('hbs');hbs.registerHelper('end',()=> '<script>');", "end:'<p>'", "{{{end}}}{{q}}", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			src := "const express=require('express');const app=express();" + tc.setup + "app.set('view engine','" + tc.engine + "');app.get('/v0',(req,res)=>res.render('page',{" + tc.locals + ",q:req.query.q}));"
			writeSource(t, root, "app.js", src)
			writeSource(t, root, "views/page."+tc.engine, tc.page)
			r, err := Analyze(root, "app.js")
			if err != nil {
				t.Fatal(err)
			}
			u := xssUses(r)
			if len(u) != 1 || len(u[0].Dependencies) != 1 || u[0].XSS.OutputContext != tc.context || u[0].XSS.Protection != "unknown" {
				t.Fatalf("expected one unresolved query output in %s", tc.context)
			}
			if tc.context == "unknown" {
				for _, g := range u[0].Gaps {
					if g.Kind == "render_protection_unresolved" && g.At == u[0].Sink.Span {
						return
					}
				}
				t.Error("missing gap at the query field")
			}
		})
	}
}
