package langjs

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestPageNamedElsewhere: the call does not name its page, and the one place that does is followed (parse/page_names.go).
// before stands in the file, body in the handler. %s is the package.
func TestPageNamedElsewhere(t *testing.T) {
	const helper = "const at=(n)=>require('path').join(__dirname,'web',n);"
	for name, tt := range map[string]struct{ before, body, want string }{
		"a made function":            {"const list=show.make('list.mst');", "const o = list({ q: req.query.q }); keep(o)", "list({ q: req.query.q }) | web/list.mst | app.js show.make('list.mst')"},
		"named by a project helper":  {helper + "const list=show.make(at('list.mst'));", "const o = list({ q: req.query.q }); keep(o)", "list({ q: req.query.q }) | web/list.mst | app.js show.make(at('list.mst'))"},
		"made from the source":       {"const fs=require('fs');const list=show.make(fs.readFileSync(require('path').join(__dirname,'web','list.mst'),'utf8'));", "const o = list({ q: req.query.q }); keep(o)", "list({ q: req.query.q }) | web/list.mst | app.js show.make(fs.readFileSync(require('path').join(__dirname,'web','list.mst'),'utf8'))"},
		"used by two handlers":       {"const list=show.make('list.mst');app.get('/o',(req,res)=>res.end(list({})));", "const o = list({ q: req.query.q }); keep(o)", "list({ q: req.query.q }) | web/list.mst | app.js show.make('list.mst')"},
		"a whole part":               {"const list=show.make('list.mst');", "const o = list(req.query); keep(o)", "list(req.query) | web/list.mst | app.js show.make('list.mst')"},
		"a constant":                 {"const page='list.mst';", "show(res, page, { q: req.query.q })", "show(res, page, { q: req.query.q }) | web/list.mst | app.js page='list.mst'"},
		"a constant without ending":  {"const page='list';", "show(res, page, { q: req.query.q })", "show(res, page, { q: req.query.q }) | web/list.mst | app.js page='list'"},
		"a helper in the call":       {helper, "show(res, at('list.mst'), { q: req.query.q })", "show(res, at('list.mst'), { q: req.query.q }) | web/list.mst |"},
		"an object on the way":       {"", "show(res, show.file('list.mst').text('utf8'), { q: req.query.q })", "show(res, show.file('list.mst').text('utf8'), { q: req.query.q }) | web/list.mst |"},
		"two texts and a constant":   {"const page='list.mst';", "show(res, 'list.mst', 'mail.mst', page, { q: req.query.q })", ""},
		"two pages in a variable":    {"let list=show.make('list.mst');list=show.make('mail.mst');", "const o = list({ q: req.query.q }); keep(o)", ""},
		"another value later":        {"let page='list.mst';", "page='mail.mst'; show(res, page, { q: req.query.q })", ""},
		"a text that is changed":     {"let page='list.mst';", "page += '.old'; show(res, page, { q: req.query.q })", ""},
		"another text made of it":    {"const page='list.mst';", "show(res, page.replace('list', 'mail'), { q: req.query.q })", ""},
		"a parameter of the name":    {"const list=show.make('list.mst');", "const run=(list)=>{ const o = list({ q: req.query.q }); keep(o) }; run(show)", ""},
		"one of two names":           {"const page=process.env.A?'list.mst':'mail.mst';", "show(res, page, { q: req.query.q })", ""},
		"a key out of a call":        {"", "show(res, show.key('list'), { q: req.query.q })", "show(res, show.key('list'), { q: req.query.q }) | web/list.mst |"},
		"a part that is not read":    {"", "show(res, show.file(show.base(), 'list.mst'), { q: req.query.q })", ""},
		"another name in a call":     {"", "show(res, show.swap('list.mst', 'mail'), { q: req.query.q })", ""},
		"a joined name changed":      {"const page=require('path').join('web', 'list.mst');", "show(res, page.replace('list', 'mail'), { q: req.query.q })", ""},
		"or a fixed name":            {"const page=process.env.A || 'list.mst';", "show(res, page, { q: req.query.q })", "show(res, page, { q: req.query.q }) | web/list.mst | app.js page=process.env.A || 'list.mst'"},
		"or a fixed name, direct":    {"", "show(res, process.env.A || 'list.mst', { q: req.query.q })", "show(res, process.env.A || 'list.mst', { q: req.query.q }) | web/list.mst |"},
		"a key of the request":       {"", "show(res, pick(), { q: req.query.q }, req.get('mail.mst'))", ""},
		"a key in a variable":        {"", "const lang=req.get('mail.mst'); show(res, pick(), { q: req.query.q }, lang)", ""},
		"a parameter of the query":   {"", "show(res, pick(), { q: req.query.q }, req.query.get('mail.mst'))", ""},
		"a function has its own":     {"const page='list.mst'; function a() { const page='mail.mst'; return page }", "show(res, page, { q: req.query.q })", "show(res, page, { q: req.query.q }) | web/list.mst | app.js page='list.mst'"},
		"beside another default":     {"", "show(res, 'list.mst', { q: req.query.q }, process.env.B || 'mail.mst')", "show(res, 'list.mst', { q: req.query.q }, process.env.B || 'mail.mst') | web/list.mst |"},
		"beside another ??":          {"", "show(res, 'list.mst', { q: req.query.q }, process.env.B ?? 'mail.mst')", "show(res, 'list.mst', { q: req.query.q }, process.env.B ?? 'mail.mst') | web/list.mst |"},
		"the request or a file":      {"", "show(res, req.query.v ?? 'list.mst', { q: req.query.q })", "show(res, req.query.v ?? 'list.mst', { q: req.query.q }) | web/list.mst |"},
		"the request or a word":      {"", "show(res, pick(), { q: req.query.q }, req.query.v || 'list')", ""},
		"or a name without ending":   {"", "show(res, process.env.A || 'list', { q: req.query.q })", "show(res, process.env.A || 'list', { q: req.query.q }) | web/list.mst |"},
		"of another function":        {"function a() { const page='list.mst'; return page }", "show(res, page, { q: req.query.q })", ""},
		"set by another function":    {"function init() { page='list.mst' }", "show(res, page, { q: req.query.q })", "show(res, page, { q: req.query.q }) | web/list.mst | app.js page='list.mst'"},
		"a block has its own":        {"const page='list.mst';", "if (req.query.x) { const page='mail.mst'; keep(page) } show(res, page, { q: req.query.q })", ""},
		"a block after the call":     {"const page='list.mst';", "show(res, page, { q: req.query.q }); if (req.query.x) { const page='mail.mst'; keep(page) }", ""},
		"a case has its own":         {"const page='list.mst';", "switch (req.query.x) { case 'a': { let page='mail.mst'; keep(page) } } show(res, page, { q: req.query.q })", ""},
		"a loop has its own":         {"const page='list.mst';", "for (let page='mail.mst'; keep(page);) { } show(res, page, { q: req.query.q })", ""},
		"a block, and an import":     {"import page from './names';", "if (req.query.x) { const page='mail.mst'; keep(page) } show(res, page, { q: req.query.q })", ""},
		"a function of the name":     {"var list=show.make('list.mst'); function list(d) { return show.raw(d) }", "const o = list({ q: req.query.q }); keep(o)", ""},
		"or a name of a module":      {"import { page } from './names'; var page='list.mst';", "show(res, page, { q: req.query.q })", ""},
		"a module on the way":        {"const at=require('./web/mail.mst');", "show(res, at.file('list.mst'), { q: req.query.q })", "show(res, at.file('list.mst'), { q: req.query.q }) | web/list.mst |"},
		"one place, named two times": {"const page='list.mst';", "show(res, page, show.file(page), { q: req.query.q })", "show(res, page, show.file(page), { q: req.query.q }) | web/list.mst | app.js page='list.mst'"},
		"options after a constant":   {"const page='list.mst';", "show(res, page, { layout: 'mail.mst', q: req.query.q })", "show(res, page, { layout: 'mail.mst', q: req.query.q }) | web/list.mst | app.js page='list.mst'"},
		"a call with other values":   {"", "show(res, show.log('list.mst', req.ip), { q: req.query.q })", ""},
		"a module":                   {"const list=require('./web/list.mst');", "const o = list({ q: req.query.q }); keep(o)", ""},
		"a name the page never has":  {"const list=show.make('list.mst');", "const o = list({ other: req.query.q }); keep(o)", ""},
		"the text of the call first": {"const page='mail.mst';", "show(res, 'list.mst', page, { q: req.query.q })", "show(res, 'list.mst', page, { q: req.query.q }) | web/list.mst |"},
	} {
		for _, pkg := range []string{"pug", "handlebars", "made-up-pages"} {
			got, uses := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}} {{ n }}</p>", "web/mail.mst": "<p>{{{ q }}}</p>",
				"app.js": strings.ReplaceAll(strings.Replace(pageApp(tt.body), "\napp.get", tt.before+"\napp.get", 1), "PACKAGE", pkg)})
			if strings.Join(got, "\n") != tt.want {
				t.Errorf("%s/%s: %q, want %q", name, pkg, got, tt.want)
			}
			for _, u := range uses {
				if pageHeld(u) {
					t.Errorf("%s/%s: held", name, pkg)
				}
			}
		}
	}
}

// TestHelperOnTheWayIsShown: what a function does with the name is for the model to say, so its code is in the request.
func TestHelperOnTheWayIsShown(t *testing.T) {
	for before, body := range map[string]string{"": "show(res, other('list.mst'), { q: req.query.q })", "const list=show.make(other('list.mst'));": "const o = list({ q: req.query.q }); keep(o)"} {
		_, uses := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>", "names.js": "exports.other=(n)=>n.replace('list','safe');",
			"app.js": strings.ReplaceAll(strings.Replace(pageApp(body), "\napp.get", "const {other}=require('./names');"+before+"\napp.get", 1), "PACKAGE", "made-up-pages")})
		if len(uses) != 1 || !strings.Contains(shown(uses[0], "helper_definition"), "n.replace('list','safe')") || !strings.Contains(shown(uses[0], parse.PageNameCallKind), "other('list.mst')") {
			t.Errorf("%s: %d records without the helper or its call", body, len(uses))
		}
		if len(uses) == 1 && strings.Count(shown(uses[0], "helper_definition"), "n.replace(") != 1 {
			t.Errorf("%s: the helper is shown again", body)
		}
	}
}

// TestOnlyTheWayToThePage: another call in the arguments is no part of the way.
func TestOnlyTheWayToThePage(t *testing.T) {
	for _, body := range []string{"const page='list.mst'; show(res, page, { q: req.query.q }, show.text('hello'), req.get('lang'))", "show(res, 'list.mst', { q: req.query.q }, show.text('list.mst'))"} {
		_, uses := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>", "app.js": strings.ReplaceAll(pageApp(body), "PACKAGE", "made-up-pages")})
		if len(uses) != 1 || shown(uses[0], parse.PageNameCallKind) != "" {
			t.Errorf("%s: %d records, or one with a call that names no page", body, len(uses))
		}
	}
}

// TestNameThroughACallInAnOutput: the output that writes the page has the call too, because it is asked the same question.
func TestNameThroughACallInAnOutput(t *testing.T) {
	uses := pageUses(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>",
		"app.js": strings.ReplaceAll(pageApp("res.type('html').send(show(show.other('list.mst'), { q: req.query.q }))"), "PACKAGE", "made-up-pages")})
	if len(uses) != 1 || !strings.Contains(shown(uses[0], parse.PageNameCallKind), "show.other('list.mst')") {
		t.Errorf("%d records without the call", len(uses))
	}
}

// TestMadePageWithMarks: the page that a method made is found by the marks of its own.
func TestMadePageWithMarks(t *testing.T) {
	for _, body := range []string{"const t=show.make('card'); const o=t({ q: req.query.q }); keep(o)", "const o=show.load('card').fill({ q: req.query.q }); keep(o)"} {
		got, _ := pageCallTexts(t, map[string]string{"package.json": "{}", "web/card.html": "<div><p>[[q]]</p></div>", "app.js": strings.ReplaceAll(pageApp(body), "PACKAGE", "made-up-pages")})
		if len(got) != 1 {
			t.Errorf("%s: %q", body, got)
		}
	}
}

// TestDataFileOfTheSameName: messages.properties is no page, so messages.mst stays the only one.
func TestDataFileOfTheSameName(t *testing.T) {
	got, _ := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>", "i18n/list.properties": "title=Hello {0}\nlabel=Name {1}\n", "mail/list.txt": "title: Hi {q}\nbody\nfooter {q}\n",
		"app.js": strings.ReplaceAll(pageApp("show(res, 'list', { q: req.query.q })"), "PACKAGE", "made-up-pages")})
	if len(got) != 1 || !strings.Contains(got[0], "web/list.mst") {
		t.Errorf("%q", got)
	}
}

// TestPageWithoutKnownMarks: a page without tags, and pages with marks of their own.
func TestPageWithoutKnownMarks(t *testing.T) {
	for file, tt := range map[string]struct{ page, text, want string }{
		"web/list.pug":  {"html\n  body\n    h1 List\n    p!= q\n", "list.pug", "web/list.pug"},
		"web/list.slim": {"html\n  body\n    p == q\n", "list.slim", "web/list.slim"},
		"web/list.haml": {"%html\n  %body\n    %p!= q\n", "list", "web/list.haml"},
		"web/list.html": {"<p>[[q]]</p>", "list", "web/list.html"},
		"web/list.htm":  {"<p>%q%</p>", "list", "web/list.htm"},
		"web/list.tpl":  {"<p>q</p><input name=\"q\">", "list", ""},
		"web/list.txt":  {"title of the list\nq\n", "list.txt", ""},
		"web/list.css":  {"body {\n  color: q;\n}\np .q {\n}\n", "list.css", ""},
	} {
		got, _ := pageCallTexts(t, map[string]string{"package.json": "{}", file: tt.page, "app.js": strings.ReplaceAll(pageApp("show(res, '"+tt.text+"', { q: req.query.q })"), "PACKAGE", "made-up-pages")})
		if found := strings.Join(got, "\n"); tt.want == "" && found != "" || !strings.Contains(found, tt.want) {
			t.Errorf("%s: %q, want %q", file, found, tt.want)
		}
	}
}

// pageHeld reports a record that stays in Review because its page may have another value.
func pageHeld(u analysis.CandidateUse) bool {
	return slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.PageValueUnresolved })
}
