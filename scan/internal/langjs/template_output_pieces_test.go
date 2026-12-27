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
		{"comment inside opener", "hbs", "'<scr'", "{{{mid}}}{{! note}}ipt>{{q}}", "script"},
		{"long comment inside opener", "hbs", "'<scr'", "{{{mid}}}{{!-- {{{mid}}} --}}ipt>{{q}}", "script"},
		{"comment by itself", "hbs", "''", "<scr{{! note}}ipt>{{q}}", "script"},
		{"lookalike after opener", "hbs", "'<script>'", "{{{mid}}}</scripture>{{q}}", "unknown"},
		{"partial close", "hbs", "'</scr'", "<script>{{{mid}}}ipture>{{q}}", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			src := "const express=require('express');const app=express(); app.set('view engine','" + tc.engine + "');app.get('/v0',(req,res)=>res.render('page',{mid:" + tc.field + ",q:req.query.q}));"
			writeSource(t, root, "app.js", src)
			writeSource(t, root, "views/page."+tc.engine, tc.page)
			r, err := Analyze(root, "app.js")
			if err != nil {
				t.Fatal(err)
			}
			u := xssUses(r)
			if len(u) != 1 || len(u[0].Dependencies) != 1 {
				t.Fatalf("expected a single query field, got %d outputs", len(u))
			}
			out := u[0]
			if out.XSS.Protection != "unknown" || out.XSS.OutputContext != tc.want {
				t.Errorf("got %s in %s, want unknown in %s", out.XSS.Protection, out.XSS.OutputContext, tc.want)
			}
			if !strings.Contains(out.Dependencies[0].Source.Text, "req.query") || !strings.Contains(out.Sink.Text, "q") || tc.page[out.Sink.Span.StartByte:out.Sink.Span.EndByte] != out.Sink.Text {
				t.Error("lost query or original source span")
			}
			if tc.want == "unknown" {
				for _, g := range out.Gaps {
					if g.Kind == "render_protection_unresolved" && g.At == out.Sink.Span {
						return
					}
				}
				t.Error("no reason at the query field")
			}
		})
	}
}
