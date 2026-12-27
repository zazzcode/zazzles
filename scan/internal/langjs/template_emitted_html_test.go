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
