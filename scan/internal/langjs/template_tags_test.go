package langjs

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

type tagCase struct {
	name, engine, setup, locals, page string
	field                             string // the output whose record is checked
	context, protection               string
}

// Each page has the output field with a request value. Its record must be there
// in every case, also when the reader does not know its place.
func TestTemplateTags(t *testing.T) {
	const wrap = "hbs.registerHelper('wrap',()=>new hbs.SafeString('<script>'));"
	for _, tc := range []tagCase{
		// Handlebars comments, with the whitespace marker.
		{"tilde at the end of a long comment", "hbs", "", "", "{{!-- a --~}}<p>{{{q}}}</p>{{!-- b --}}", "{{{q}}}", "html_text", "raw"},
		{"tilde at both ends", "hbs", "", "", "{{~!-- a --~}}<p>{{{q}}}</p>{{~! b ~}}", "{{{q}}}", "html_text", "raw"},
		{"script between two comments", "hbs", "", "", "{{!-- a --~}}<script>{{!-- b --}}{{q}}", "{{q}}", "script", "unknown"},
		{"braces in a long comment", "hbs", "", "", "<script>{{!-- }} </script> --~}}{{q}}", "{{q}}", "script", "unknown"},
		{"short comment ends at the first braces", "hbs", "", "", "{{! a -- }}<p>{{q}}</p>{{! --}}", "{{q}}", "html_text", "encoded"},
		{"empty long comment", "hbs", "", "", "{{!--}}<p>{{{q}}}</p>{{!-- b --}}", "{{{q}}}", "html_text", "raw"},
		{"empty comment", "hbs", "", "", "{{!}}<p>{{{q}}}</p>{{!}}", "{{{q}}}", "html_text", "raw"},
		{"field in a comment", "hbs", "", "", "{{!-- {{{q}}} --}}<p>{{q}}", "{{q}}", "html_text", "encoded"},
		{"long comment without an end", "hbs", "", "", "{{!-- a }}<p>{{q}}</p>{{! b }}", "{{q}}", "unknown", "unknown"},
		{"raw after a comment without an end", "hbs", "", "", "{{!-- a }}<p>{{{q}}}</p>{{! b }}", "{{{q}}}", "html_text", "raw"},
		// A delimiter that is no tag, or no tag that the reader knows.
		{"escaped mustache", "hbs", "", "end:'</script>'", `<script>\{{{end}}}{{q}}`, "{{q}}", "unknown", "unknown"},
		{"escaped comment", "hbs", "", "", `\{{! <script> }}{{q}}`, "{{q}}", "unknown", "unknown"},
		{"field in an escaped comment", "hbs", "", "", `<p>\{{! a {{{q}}} }}`, "{{{q}}}", "html_text", "raw"},
		{"brace in a string", "hbs", wrap, "", "{{wrap '{'}}{{q}}", "{{q}}", "unknown", "unknown"},
		{"comment opener in a string", "hbs", wrap, "", "{{wrap '{{!-- '}}{{{q}}}{{!-- --}}", "{{{q}}}", "html_text", "raw"},
		{"raw block", "hbs", "", "", "<p>{{{{raw}}}}<script>{{{{/raw}}}}{{q}}", "{{q}}", "unknown", "unknown"},
		// Handlebars writes a closing delimiter without an opener. EJS removes it.
		{"closing braces in text", "hbs", "", "", "<p>}}{{q}}", "{{q}}", "html_text", "encoded"},
		{"nested braces in a script", "hbs", "", "", "<script>var a={b:{c:1}};</script><p>{{q}}", "{{q}}", "html_text", "encoded"},
		{"field in that script", "hbs", "", "", "<script>var a={b:{c:1}};var d='{{q}}';</script>", "{{q}}", "script", "unknown"},
		{"nested braces in a style", "hbs", "", "", "<style>@media x{p{color:red}}</style><p>{{q}}</p>", "{{q}}", "html_text", "encoded"},
		{"opening braces in a script", "hbs", "", "", "<script>var a={{b:1},2};</script><p>{{q}}", "{{q}}", "unknown", "unknown"},
		{"closing delimiter in EJS text", "ejs", "", "", "<p>%><%= q %>", "<%= q %>", "unknown", "unknown"},
		{"tag that a removed EJS delimiter joins", "ejs", "", "", "<scr%>ipt><%= q %>", "<%= q %>", "unknown", "unknown"},
		// The whitespace next to a tag, and a split closing tag.
		{"tag opener before a trimmed space", "hbs", "", "", "< {{~q}}><p>", "{{~q}}", "unknown", "unknown"},
		{"split opener, trimmed", "hbs", "", "r:''", "< {{~r}}script>{{q}}", "{{q}}", "unknown", "unknown"},
		{"split end in a quoted value", "ejs", "", "mid:''", "<title><a title=\"</ti<%- mid -%>\ntle><script><%= q %>", "<%= q %>", "unknown", "unknown"},
		// Two readings of the standard.
		{"style in svg", "ejs", "", "", "<svg><style><a title=\"</style><b title='\"><script><%= q %>", "<%= q %>", "unknown", "unknown"},
		{"comment opener in a style", "ejs", "", "", "<style><!-- p{} --></style><p><%= q %>", "<%= q %>", "html_text", "encoded"},
		{"comment in a script", "ejs", "", "", "<script><!-- a --></script><p><%= q %>", "<%= q %>", "html_text", "encoded"},
		// What a field writes.
		{"built-in helper", "hbs", "", "log:'</script>'", "<script>{{{log}}}{{q}}", "{{q}}", "unknown", "unknown"},
		{"escaped literal", "hbs", "", "title:'<script>'", "<h1>{{title}}</h1><p>{{q}}", "{{q}}", "html_text", "encoded"},
		{"escaped name of a helper", "hbs", wrap, "wrap:'a'", "{{wrap}}{{q}}", "{{q}}", "unknown", "unknown"},
		// The field after a value from code that was not read.
		{"value of a call that was not read", "hbs", "", "r:mark(req.query.r)", "{{r}}{{q}}", "{{q}}", "unknown", "unknown"},
		{"other spelling of SafeString", "hbs", "", "r:new hbs.SafeString(req.query.r)", "{{r}}{{q}}", "{{q}}", "unknown", "unknown"},
		{"function as a local", "hbs", "", "r:()=>1", "{{r}}{{q}}", "{{q}}", "unknown", "unknown"},
		// Issue 804: the field itself has the credit that it has without the
		// comment, also before this change. A fix of 804 changes both cases.
		{"issue 804, unread value", "hbs", "", "r:new hbs.SafeString(req.query.r)", "<p>{{r}}</p>", "{{r}}", "html_text", "encoded"},
		{"issue 804, page with a comment", "hbs", "", "r:new hbs.SafeString(req.query.r)", "{{! user bio }}<p>{{r}}</p>", "{{r}}", "html_text", "encoded"},
		// Issue 804 too: a helper of the project wins over the local.
		{"issue 804, helper with the name of a local", "hbs", "hbs.registerHelper('title',function(){return new hbs.SafeString(this.q)});", "title:req.query.t", "{{! user bio }}<p>{{title}}</p>", "{{title}}", "html_text", "encoded"},
		// Issue 791: code joins a literal opener to the encoded value. A fix of
		// 791 changes this case.
		{"issue 791, markup joined to an encoded value", "hbs", "", "body:'<script>'+escapeHtml(req.query.q)", "{{! user bio }}<p>{{{body}}}</p>", "{{{body}}}", "html_text", "sanitized"},
		{"markers inside a tag", "hbs", "", "", "<p>{{~q~}}</p>", "{{~q~}}", "html_text", "encoded"},
		{"select and style", "ejs", "", "", "<select><style><a title=\"</style><b title='\"><script><%= q %>", "<%= q %>", "unknown", "unknown"},
		{"helper call on a request value", "hbs", wrap, "r:req.query.r", "{{wrap (r)}}{{q}}", "{{q}}", "unknown", "unknown"},
		{"escaped request value", "hbs", "", "r:req.query.r", "<b>{{r}}</b>{{q}}", "{{q}}", "html_text", "encoded"},
		// Every space character around an expression.
		{"form feed before a raw output", "ejs", "", "", "<p><%-\f q %></p>", "<%-\f q %>", "html_text", "raw"},
		{"form feed next to a raw output", "ejs", "", "", "<p><%-\fq\f%></p>", "<%-\fq\f%>", "html_text", "raw"},
		{"form feed before an escaped output", "ejs", "", "", "<p><%=\fq %></p>", "<%=\fq %>", "html_text", "encoded"},
		{"vertical tab before a raw output", "ejs", "", "", "<p><%-\vq %></p>", "<%-\vq %>", "html_text", "raw"},
		{"no-break space before a raw output", "ejs", "", "", "<p><%-\u00a0q %></p>", "<%-\u00a0q %>", "html_text", "raw"},
		{"form feed in a mustache", "hbs", "", "", "<p>{{{\fq}}}</p>", "{{{\fq}}}", "html_text", "raw"},
		// EJS comments write nothing. Code can write.
		{"EJS comment", "ejs", "", "", "<%# note %><p><%= q %>", "<%= q %>", "html_text", "encoded"},
		{"EJS comment in a script", "ejs", "", "", "<script><%# </script> -%><%= q %>", "<%= q %>", "script", "unknown"},
		{"EJS comment in a tag name", "ejs", "", "", "<scr<%# note %>ipt><%= q %>", "<%= q %>", "unknown", "unknown"},
		{"include first", "ejs", "", "", "<%- include('header') %><p><%= q %></p>", "<%= q %>", "unknown", "unknown"},
		{"escaped after code", "ejs", "", "", "<% if (a) { %><p><%= q %></p><% } %>", "<%= q %>", "unknown", "unknown"},
		// No place protects a raw output, so it stays raw.
		{"raw after code", "ejs", "", "", "<% if (a) { %><p><%- q %></p><% } %>", "<%- q %>", "html_text", "raw"},
		{"raw after an include", "ejs", "", "", "<%- include('header') %><a title=\"<%- q %>\">", "<%- q %>", "html_attribute", "raw"},
		{"raw in a block", "hbs", "", "", "{{#if a}}<p>{{{q}}}</p>{{/if}}", "{{{q}}}", "html_text", "raw"},
		// A loop body runs again after its own end.
		{"loop that opens a script", "ejs", "", "rows:req.query.rows", "<% rows.forEach(function(r){ %><p><%= r.x %></p><script><% }) %>", "<%= r.x %>", "unknown", "unknown"},
		{"raw in that loop", "ejs", "", "rows:req.query.rows", "<% rows.forEach(function(r){ %><p><%- r.x %></p><script><% }) %>", "<%- r.x %>", "html_text", "raw"},
		{"loop with a raw sibling", "ejs", "", "rows:req.query.rows", "<% rows.forEach(function(r){ %><p><%= r.x %></p><%- r.y %><% }) %>", "<%= r.x %>", "unknown", "unknown"},
		{"loop that ends where it starts", "ejs", "", "rows:req.query.rows", "<ul><% rows.forEach(function(r){ -%>\n<li title=\"<%= r.x %>\">a</li><% }); -%>\n</ul>", "<%= r.x %>", "html_attribute", "encoded"},
		{"raw literal in a loop", "ejs", "", "start:'<a title=\"',rows:req.query.rows", "<% rows.forEach(function(r){ %><%- start %><% }) %><script><%= q %>", "<%= q %>", "unknown", "unknown"},
		{"loop parameter with the name of a literal", "ejs", "", "start:'<p>',rows:req.query.rows", "<% rows.forEach(function(start){ %><%- start %><% }) %><%= q %>", "<%= q %>", "unknown", "unknown"},
		{"raw output alone in a loop", "ejs", "", "rows:req.query.rows", "<% rows.forEach(function(r){ %><p><%- r.x %></p><% }) %>", "<%- r.x %>", "html_text", "raw"},
		{"field after that raw output", "ejs", "", "rows:req.query.rows", "<% rows.forEach(function(r){ %><p><%- r.x %></p><% }) %><%= q %>", "<%= q %>", "unknown", "unknown"},
		{"comment in an output before a loop", "ejs", "", "title:'a',rows:req.query.rows", "<h1><%= /* page heading */ title %></h1><ul><% rows.forEach(function (row) { %><li><%= row.name %></li><% }) %></ul>", "<%= row.name %>", "unknown", "unknown"},
		{"expression that starts with a slash", "ejs", "", "rows:req.query.rows", "<p><%= /a/.test(q) ? 1 : 0 %></p><% rows.forEach(function(r){ %><b><%= r.x %></b><% }) %>", "<%= r.x %>", "unknown", "unknown"},
		{"line comment in code", "ejs", "", "", "<% // note %><p><%- q %></p>", "<%- q %>", "html_text", "raw"},
		{"field after that loop", "ejs", "", "rows:req.query.rows", "<% rows.map((r) => { %><li><%= r.x %></li><% }) %><p><%= q %>", "<%= q %>", "html_text", "encoded"},
		{"code in a loop", "ejs", "", "rows:req.query.rows", "<% rows.forEach(function(r){ %><p><%= r.x %></p><% if (a) { %><script><% } %><% }) %>", "<%= r.x %>", "unknown", "unknown"},
	} {
		for _, lang := range []string{"js", "ts"} {
			t.Run(lang+"/"+tc.engine+"/"+tc.name, func(t *testing.T) {
				out := templateTagUse(t, lang, tc)
				if out.XSS.OutputContext != tc.context || out.XSS.Protection != tc.protection {
					t.Errorf("got %s in %s, want %s in %s", out.XSS.Protection, out.XSS.OutputContext, tc.protection, tc.context)
				}
				if len(out.Dependencies) == 0 || !strings.Contains(out.Dependencies[0].Source.Text, "req.query") {
					t.Error("lost the request value")
				}
				gap := false
				for _, g := range out.Gaps {
					gap = gap || g.Kind == "render_protection_unresolved" && g.At == out.Sink.Span
				}
				if gap != (tc.context == "unknown") {
					t.Errorf("limit at the field: %v", gap)
				}
			})
		}
	}
}

// Encoding outside the page and in a stored write counts only in a known place.
// A value without it stays raw, also when its write is linked later.
func TestTemplateUnplacedValues(t *testing.T) {
	for _, lang := range []string{"js", "ts"} {
		for _, tc := range []struct{ name, engine, value, page, context, protection string }{
			{"encoded in a known place", "ejs", "escapeHtml(req.query.q)", "<p><%- note.body %></p>", "html_text", "sanitized"},
			{"encoded after an include", "ejs", "escapeHtml(req.query.q)", "<%- include('h') %><p><%- note.body %></p>", "unknown", "unknown"},
			{"raw after an include", "ejs", "req.query.q", "<%- include('h') %><p><%- note.body %></p>", "html_text", "raw"},
			{"unknown call after an include", "ejs", "opaque(req.query.q)", "<%- include('h') %><p><%- note.body %></p>", "html_text", "unknown"},
			{"encoded beside another output in a loop", "ejs", "escapeHtml(req.query.q)", "<% rows.forEach(function(r){ %><%- r.x %><p><%- note.body %></p><% }) %>", "unknown", "unknown"},
			{"escaped, no quotes, after a helper", "hbs", "req.query.q", "<h1>{{title}}</h1><input value={{note.body}}>", "unquoted_attribute", "raw"},
			{"escaped in text after a helper", "hbs", "req.query.q", "<h1>{{title}}</h1><p>{{note.body}}", "unknown", "unknown"},
		} {
			setup := "const express=require('express');const mongoose=require('mongoose');const escapeHtml=require('escape-html');"
			if lang == "ts" {
				setup = "import express from 'express';import mongoose from 'mongoose';import escapeHtml from 'escape-html';"
			}
			uses := xssUses(analyzeFiles(t, map[string]string{
				"app." + lang: setup + "const Note=mongoose.model('Note');const app=express();app.set('view engine','" + tc.engine + "');" +
					"app.get('/w',(req,res)=>{new Note({body:" + tc.value + "}).save()});app.get('/r',(req,res)=>{Note.findById(req.params.id,function(err,note){res.render('page',{note,rows:req.query.rows})})});",
				"views/page." + tc.engine: tc.page,
			}))
			found := false
			for _, u := range uses {
				if strings.Contains(u.Sink.Text, "note.body") {
					found = true
					if u.XSS.OutputContext != tc.context || u.XSS.Protection != tc.protection {
						t.Errorf("%s %s: got %s in %s, want %s in %s", lang, tc.name, u.XSS.Protection, u.XSS.OutputContext, tc.protection, tc.context)
					}
				}
			}
			if !found {
				t.Errorf("%s %s: no record", lang, tc.name)
			}
		}
	}
}

// Two render calls of one page in one route have one record each, and each
// record has its own place.
func TestTemplateFieldPerRenderCall(t *testing.T) {
	for _, lang := range []string{"js", "ts"} {
		setup := "const express=require('express');"
		if lang == "ts" {
			setup = "import express from 'express';"
		}
		uses := xssUses(analyzeFiles(t, map[string]string{
			"app." + lang: setup + "const app=express();app.set('view engine','ejs');app.get('/v0',(req,res)=>{" +
				"if(req.query.a){res.render('page',{start:'<p>',q:req.query.q})}else{res.render('page',{start:load(),q:req.query.q})}});",
			"views/page.ejs": "<%- start %><%= q %>",
		}))
		got := []string{}
		for _, u := range uses {
			got = append(got, u.XSS.OutputContext+" "+u.XSS.Protection)
		}
		slices.Sort(got)
		if !slices.Equal(got, []string{"html_text encoded", "unknown unknown"}) {
			t.Errorf("%s: got %v", lang, got)
		}
	}
}

// An output that is not in the syntax tree keeps the record of the render call.
func TestTemplateOutputWithoutExpression(t *testing.T) {
	uses := xssUses(analyzeFiles(t, map[string]string{
		"app.js":         "const express=require('express');const app=express();app.set('view engine','ejs');app.get('/v0',(req,res)=>res.render('page',{q:req.query.q}));",
		"views/page.ejs": "<p><%- /* note */ q %></p>",
	}))
	if len(uses) != 1 || uses[0].Sink.Kind != analysis.TemplateRender || uses[0].XSS.Protection != "unknown" || len(uses[0].Dependencies) != 1 {
		t.Fatalf("got %d records", len(uses))
	}
}

// A page whose tags do not form a script that can be parsed keeps one record
// for the render call.
func TestTemplateTagsNotParsed(t *testing.T) {
	for _, lang := range []string{"js", "ts"} {
		for _, tc := range []struct{ engine, page string }{
			{"ejs", "<%% <script> %><%= q %>"},
			{"hbs", "{{> part}}<p>{{{q}}}</p>"},
		} {
			setup := "const express=require('express');"
			if lang == "ts" {
				setup = "import express from 'express';"
			}
			uses := xssUses(analyzeFiles(t, map[string]string{
				"app." + lang:             setup + "const app=express();app.set('view engine','" + tc.engine + "');app.get('/v0',(req,res)=>res.render('page',{q:req.query.q}));",
				"views/page." + tc.engine: tc.page,
			}))
			if len(uses) != 1 || uses[0].XSS.Protection != "unknown" || len(uses[0].Dependencies) != 1 {
				t.Errorf("%s %s: %d records", lang, tc.page, len(uses))
			}
		}
	}
}

func templateTagUse(t *testing.T, lang string, tc tagCase) analysis.CandidateUse {
	t.Helper()
	setup := "const express=require('express');const hbs=require('hbs');const escapeHtml=require('escape-html');"
	if lang == "ts" {
		setup = "import express from 'express';import hbs from 'hbs';import escapeHtml from 'escape-html';"
	}
	locals := "q:req.query.q"
	if tc.locals != "" {
		locals = tc.locals + "," + locals
	}
	root := t.TempDir()
	writeSource(t, root, "app."+lang, setup+tc.setup+"const app=express();app.set('view engine','"+tc.engine+"');app.get('/v0',(req,res)=>res.render('page',{"+locals+"}));")
	writeSource(t, root, "views/page."+tc.engine, tc.page)
	r, err := Analyze(root, "app."+lang)
	if err != nil {
		t.Fatal(err)
	}
	at := strings.LastIndex(tc.page, tc.field)
	for _, u := range xssUses(r) {
		if u.Sink.Span.StartByte == at && u.Sink.Text == tc.field {
			return u
		}
	}
	t.Fatalf("no record of %s", tc.field)
	return analysis.CandidateUse{}
}
