package langjs

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// generatedPiece is a part of a generated page. After an unread piece no output
// has a known place.
type generatedPiece struct {
	text   string
	unread bool
}

func pieces(unread bool, texts ...string) []generatedPiece {
	out := make([]generatedPiece, len(texts))
	for i, text := range texts {
		out[i] = generatedPiece{text, unread}
	}
	return out
}

var generatedMarkup = pieces(false, "<p>", "</p>", " ", "\n", "a", "<", "< ", "<script>", "</script>", "<scr", "ipt>", "<style>", "</style>",
	"<a title=\"", "\">", "<a href='", "'>", "<a title=", "<a ", "<!--", "-->", "<title>", "</title>", "</ti", "tle>", "<textarea>", "</textarea>",
	"<svg>", "</svg>", "<select>", "</select>", "<script>var a={b:{c:1}};</script>", "<style>@media x{p{color:red}}</style>")

// r is a value from a call that is not read; lit and open are literals.
const generatedLocals = "{lit:'<p>',open:'<script>',rows:req.query.rows,r:mark(req.query.r),q:req.query.q}"

var generatedTags = map[string][]generatedPiece{
	"ejs": append(pieces(false, "<%# note %>", "<%# </script> -%>", "<%= q %>", "<%= q -%>", "<%= r %>", "<%= lit _%>", "<%- lit %>", "<%- open -%>",
		"<%= /* note */ lit %>", "<%= /a/.test(q) ? 1 : 0 %>", "<%= '{{' + q %>"),
		pieces(true, "<%- q %>", "<%- r %>", "<%- /* note */ lit %>", "<%- '</script>' + q %>", "<%- include('part') %>", "<% if (q) { %>b<% } %>", "<% // note %>", "%>", "<%%", "%%>")...),
	"hbs": append(pieces(false, "{{! note }}", "{{!-- }} --}}", "{{!-- note --~}}", "{{!-- {{{q}}} --}}", "{{~! note ~}}", "{{!--}}", "{{q}}", "{{~q}}", "{{q~}}", "{{lit}}", "}}", "}"),
		pieces(true, "{{{q}}}", "{{{lit}}}", "{{r}}", "{{{r}}}", "{{other}}", "{{wrap (q)}}", "{{wrap}}", "{{#if q}}b{{/if}}", "{{else}}", "\\{{q}}", "\\{{! note }}", "{{{{raw}}}}", "{{", "{{'{'}}", "{{'{{!-- '}}")...),
}

// generatedRaw has the raw outputs that carry a request value.
var generatedRaw = []string{"<%- q %>", "<%- r %>", "<%- '</script>' + q %>", "<%- x.v %>", "<%- lit.v %>", "{{{q}}}", "{{{r}}}"}

var generatedComments = map[string][]string{
	"ejs": {"<%# note %>", "<%# </script> -%>"},
	"hbs": {"{{! note }}", "{{!-- }} --}}", "{{!-- note --~}}", "{{~! note ~}}", "{{!-- {{{q}}} --}}"},
}

// generatedPage joins pieces. It returns the offset of the first unread one and
// the offsets of the raw outputs that carry a request value.
func generatedPage(r *rand.Rand, engine string) (page string, unread int, raw []int) {
	page, unread = "a", -1
	add := func(piece generatedPiece) {
		if piece.unread && unread < 0 {
			unread = len(page)
		}
		if slices.Contains(generatedRaw, piece.text) {
			raw = append(raw, len(page))
		}
		page += piece.text
	}
	pick := func() {
		if r.Intn(2) == 0 {
			add(generatedMarkup[r.Intn(len(generatedMarkup))])
		} else {
			add(generatedTags[engine][r.Intn(len(generatedTags[engine]))])
		}
	}
	for range 1 + r.Intn(5) {
		pick()
	}
	if engine == "ejs" && r.Intn(3) == 0 {
		if r.Intn(2) == 0 {
			page, unread, raw = "", -1, nil // a loop has a known place only at the start
		}
		loop := r.Intn(3)
		row := []string{"x", "lit", "x"}[loop] + ".v %>"
		page += []string{"<% rows.forEach(function(x){ %>", "<% rows.forEach(function(lit){ -%>", "<% rows.map((x) => { %>"}[loop]
		for range 1 + r.Intn(3) {
			switch r.Intn(4) {
			case 0:
				add(generatedPiece{"<%= " + row, false})
			case 1:
				add(generatedPiece{[]string{"<%- " + row, "<%- lit %>", "<%- open %>"}[r.Intn(3)], true})
			default:
				add(generatedMarkup[r.Intn(len(generatedMarkup))])
			}
		}
		page += []string{"<% }) %>", "<% }); -%>"}[r.Intn(2)]
	}
	if r.Intn(3) == 0 {
		// A comment ends at its own end, not at the end of a later one.
		comment := func() { add(generatedPiece{generatedComments[engine][r.Intn(len(generatedComments[engine]))], false}) }
		comment()
		pick()
		add(generatedPiece{map[string]string{"ejs": "<%- q %>", "hbs": "{{{q}}}"}[engine], true})
		comment()
	}
	for range r.Intn(4) {
		pick()
	}
	add(pieces(false, map[string]string{"ejs": "<%= q %>", "hbs": "{{q}}"}[engine])[0])
	return page, unread, raw
}

// TestTemplateGeneratedPages checks what must hold for any page, without the
// template engines: no page stops the reader, each record has its request value
// and its tag, each raw output outside a comment has its own record, nothing after an unread piece is credited, a raw output is never
// credited and stays raw, and JavaScript and TypeScript agree.
func TestTemplateGeneratedPages(t *testing.T) {
	const batches, size = 120, 5
	for _, engine := range []string{"ejs", "hbs"} {
		r := rand.New(rand.NewSource(784))
		credited, failed := 0, 0
		for range batches {
			pages, unread, raw := make([]string, size), make([]int, size), make([][]int, size)
			for i := range pages {
				pages[i], unread[i], raw[i] = generatedPage(r, engine)
			}
			js, ts := generatedUses(t, engine, "js", pages), generatedUses(t, engine, "ts", pages)
			for i, page := range pages {
				problems := generatedProblems(page, unread[i], raw[i], js[i])
				if generatedSummary(js[i]) != generatedSummary(ts[i]) {
					problems = append(problems, "JavaScript and TypeScript differ")
				}
				for _, u := range js[i] {
					if u.XSS.Protection == "encoded" {
						credited++
					}
				}
				if len(problems) > 0 {
					if failed++; failed <= 5 {
						t.Errorf("%s %q: %s", engine, page, strings.Join(problems, "; "))
					}
				}
			}
		}
		if failed > 0 || credited < batches*size/10 {
			t.Errorf("%s: %d of %d pages fail, %d outputs credited", engine, failed, batches*size, credited)
		}
	}
}

func generatedProblems(page string, unread int, raws []int, uses []analysis.CandidateUse) (problems []string) {
	if len(uses) == 0 {
		return []string{"no record"}
	}
	// A page that was not read as fields has only the record of the render call.
	fields := map[int]bool{}
	for _, u := range uses {
		if u.Sink.Kind == "template_output" {
			fields[u.Sink.Span.StartByte] = true
		}
	}
	for _, at := range raws {
		if len(fields) > 0 && !fields[at] {
			problems = append(problems, fmt.Sprintf("the raw output at %d has no record", at))
		}
	}
	for _, u := range uses {
		credit := u.XSS.Protection == "encoded" || u.XSS.Protection == "sanitized"
		if len(u.Dependencies) == 0 || !strings.HasPrefix(u.Dependencies[0].Source.Text, "req.query.") {
			problems = append(problems, "no request value at "+u.Sink.Text)
		}
		if u.Sink.Kind != "template_output" {
			if credit {
				problems = append(problems, "the render call is credited")
			}
			continue
		}
		at := u.Sink.Span.StartByte
		if u.Sink.Span.EndByte > len(page) || page[at:u.Sink.Span.EndByte] != u.Sink.Text {
			problems = append(problems, "wrong span of "+u.Sink.Text)
		}
		if credit && unread >= 0 && at > unread {
			problems = append(problems, fmt.Sprintf("%s at %d is credited after an unread piece at %d", u.Sink.Text, at, unread))
		}
		raw := strings.HasPrefix(u.Sink.Text, "<%-") || strings.HasPrefix(u.Sink.Text, "{{{")
		if raw && credit {
			problems = append(problems, u.Sink.Text+" is credited")
		}
		if (u.Sink.Text == "<%- q %>" || u.Sink.Text == "{{{q}}}") && u.XSS.Protection != "raw" {
			problems = append(problems, u.Sink.Text+" is not raw")
		}
	}
	return problems
}

func generatedSummary(uses []analysis.CandidateUse) string {
	out := ""
	for _, u := range uses {
		out += fmt.Sprintln(u.Sink.Text, u.XSS.OutputContext, u.XSS.Protection, len(u.Dependencies))
	}
	return out
}

// generatedUses reads all pages in one application, with one route for each.
func generatedUses(t *testing.T, engine, lang string, pages []string) [][]analysis.CandidateUse {
	t.Helper()
	src := "const express=require('express');const hbs=require('hbs');"
	if lang == "ts" {
		src = "import express from 'express';import hbs from 'hbs';"
	}
	src += "hbs.registerHelper('wrap',()=>new hbs.SafeString('<script>'));const app=express();app.set('view engine','" + engine + "');\n"
	files := map[string]string{}
	for i, page := range pages {
		src += fmt.Sprintf("app.get('/p%d',(req,res)=>res.render('p%d',%s));\n", i, i, generatedLocals)
		files[fmt.Sprintf("views/p%d.%s", i, engine)] = page
	}
	files["app."+lang] = src
	report := func() *analysis.AnalysisReport {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("%s: the reader stopped: %v", engine, r)
			}
		}()
		return analyzeFiles(t, files)
	}()
	out := make([][]analysis.CandidateUse, len(pages))
	if report == nil {
		return out
	}
	route := map[string]int{}
	for _, e := range report.Entries {
		var i int
		if _, err := fmt.Sscanf(testEntryPath(report, e.ID), "/p%d", &i); err == nil {
			route[e.ID] = i
		}
	}
	for _, u := range xssUses(report) {
		i := route[u.EntryID]
		out[i] = append(out[i], u)
	}
	return out
}
