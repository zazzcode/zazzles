package langjs

import (
	"strings"
	"testing"
)

func TestTemplateEmittedHTMLPieces(t *testing.T) {
	for _, tc := range []struct{ name, engine, field, page, want string }{
		{"split end", "ejs", "'ipt'", "<script></scr<%- mid %>ure><%= q %>", "unknown"},
		{"split active end", "hbs", "'yle'", "<style></st{{{mid}}}sheet>{{q}}", "unknown"},
		{"code before query", "ejs", "''", "<% __append('<script>') %><%= q %>", "unknown"},
		{"code before loop", "ejs", "''", "<% __append('<script>'); rows.forEach(function(r){ %><%= q %><% }); %>", "unknown"},
		{"comment inside opener", "hbs", "'<scr'", "{{{mid}}}{{! note}}ipt>{{q}}", "unknown"},
		{"long comment inside opener", "hbs", "'<scr'", "{{{mid}}}{{!-- {{{mid}}} --}}ipt>{{q}}", "unknown"},
		{"comment by itself", "hbs", "''", "<scr{{! note}}ipt>{{q}}", "unknown"},
		{"lookalike after opener", "ejs", "'<script>'", "<%- mid %></scripture><%= q %>", "script"},
		{"literal behind a possible helper", "hbs", "'<script>'", "{{{mid}}}</scripture>{{q}}", "unknown"},
		{"partial close", "hbs", "'</scr'", "<script>{{{mid}}}ipture>{{q}}", "unknown"},
		// An engine can remove the whitespace next to a tag, so a tag or a
		// delimiter that is split over two pieces gives no placement.
		{"trimmed lookalike end", "ejs", "'ipt'", "<script></scr<%- mid -%>\nure><%= q %>", "unknown"},
		{"trimmed lookalike end, CRLF", "ejs", "'ipt'", "<script></scr<%- mid -%>\r\nure><%= q %>", "unknown"},
		{"trimmed opener", "ejs", "'<scr'", "<%- mid -%>\nipt><%= q %>", "unknown"},
		{"trimmed opener, CRLF", "ejs", "'<scr'", "<%- mid -%>\r\nipt><%= q %>", "unknown"},
		{"slurped opener", "ejs", "'<scr'", "<%- mid _%>  ipt><%= q %>", "unknown"},
		{"trimmed attribute", "ejs", "'x'", "<a data-<%- mid _%> href=\"<%= q %>\">", "unknown"},
		{"tilde opener", "hbs", "'<scr'", "{{{mid}}}{{~! note}} ipt>{{q}}", "unknown"},
		{"trimmed complete opener", "ejs", "'<script>'", "<%- mid -%>\n<%= q %>", "script"},
		{"trimmed text", "ejs", "'<p>'", "<%- mid -%>\n<b><%= q %>", "html_text"},
		{"trimmed complete end", "ejs", "'</script>'", "<script><%- mid -%>\n<%= q %>", "html_text"},
		{"complete lookalike end", "ejs", "'</scripture>'", "<script><%- mid -%>\n<%= q %>", "script"},
		{"quoted delimiter in a field", "ejs", "'<a title=\"</script>\">'", "<script><%- mid %><%= q %>", "html_text"},
		{"quoted opener in a field", "ejs", "'<a title=\"<script>\">'", "<%- mid %><%= q %>", "html_text"},
		{"comment opener in a script", "ejs", "'<script>'", "<script><!--<%- mid %></script><%= q %>", "unknown"},
		{"text element", "ejs", "'<textarea>'", "<%- mid %><a title=\"</textarea><script>\"><%= q %>", "unknown"},
	} {
		for _, lang := range []string{"js", "ts"} {
			t.Run(lang+"/"+tc.name, func(t *testing.T) {
				piecesCase(t, lang, tc.engine, tc.field, tc.page, tc.want)
			})
		}
	}
}

func piecesCase(t *testing.T, lang, engine, field, page, want string) {
	setup := "const express=require('express');"
	if lang == "ts" {
		setup = "import express from 'express';"
	}
	root := t.TempDir()
	src := setup + "const app=express(); app.set('view engine','" + engine + "');app.get('/v0',(req,res)=>res.render('page',{mid:" + field + ",q:req.query.q}));"
	writeSource(t, root, "app."+lang, src)
	writeSource(t, root, "views/page."+engine, page)
	r, err := Analyze(root, "app."+lang)
	if err != nil {
		t.Fatal(err)
	}
	u := xssUses(r)
	if len(u) != 1 || len(u[0].Dependencies) != 1 {
		t.Fatalf("expected a single query field, got %d outputs", len(u))
	}
	out := u[0]
	protection := "unknown"
	if want == "html_text" {
		protection = "encoded"
	}
	if out.XSS.Protection != protection || out.XSS.OutputContext != want {
		t.Errorf("got %s in %s, want %s in %s", out.XSS.Protection, out.XSS.OutputContext, protection, want)
	}
	if !strings.Contains(out.Dependencies[0].Source.Text, "req.query") || !strings.Contains(out.Sink.Text, "q") || page[out.Sink.Span.StartByte:out.Sink.Span.EndByte] != out.Sink.Text {
		t.Error("lost query or original source span")
	}
	if want == "unknown" {
		for _, g := range out.Gaps {
			if g.Kind == "render_protection_unresolved" && g.At == out.Sink.Span {
				return
			}
		}
		t.Error("no reason at the query field")
	}
}
