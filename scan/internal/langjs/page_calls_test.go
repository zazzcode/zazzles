package langjs

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// pageCallTexts are the page calls of a project: the code, the page, and the code that names it.
func pageCallTexts(t *testing.T, files map[string]string) (out []string, uses []analysis.CandidateUse) {
	t.Helper()
	for _, u := range pageUses(t, files) {
		if u.APIModel == nil || u.APIModel.ID != analysispacks.PageCallContract {
			continue
		}
		page := ""
		for _, e := range u.Context {
			if e.Kind == analysis.TemplateSource && page == "" {
				page = e.Span.File
			}
		}
		out = append(out, strings.TrimSpace(u.Sink.Text+" | "+page+" | "+strings.TrimSpace(shown(u, parse.PageCallKind))))
		uses = append(uses, u)
	}
	return out, uses
}

// pageSources are the request values of a record.
func pageSources(u analysis.CandidateUse) string {
	var out []string
	for _, d := range u.Dependencies {
		out = append(out, d.Source.Text)
	}
	slices.Sort(out)
	return strings.Join(slices.Compact(out), " ")
}

func pageApp(body string) string {
	return "const express=require('express');const show=require('PACKAGE');const app=express();\napp.get('/s',async (req,res)=>{ " + body + " });app.listen(1);"
}

// TestPageCallForms: each form gives one record, whatever the package is called.
func TestPageCallForms(t *testing.T) {
	for name, tt := range map[string]struct{ body, want, sources string }{
		"a call":                      {"res.locals.out = await show('list', { q: req.query.q })", "show('list', { q: req.query.q }) | web/list.mst |", "req.query.q"},
		"a method":                    {"res.locals.out = show.fill('list.mst', { 'q': req.query.q })", "show.fill('list.mst', { 'q': req.query.q }) | web/list.mst |", "req.query.q"},
		"values in a variable":        {"const data = { q: req.query.q }; show(res, 'list', data)", "show(res, 'list', data) | web/list.mst |", "req.query.q"},
		"a value alone":               {"res.locals.out = show('list', req.query)", "show('list', req.query) | web/list.mst |", "req.query"},
		"a spread object":             {"res.locals.out = show('list', { ...req.query, n: 1 })", "show('list', { ...req.query, n: 1 }) | web/list.mst |", "req.query"},
		"a computed key":              {"res.locals.out = show('list', { [k]: req.query.q })", "show('list', { [k]: req.query.q }) | web/list.mst |", "req.query.q"},
		"a page in the options":       {"res.locals.out = show({ page: 'list', q: req.query.q })", "show({ page: 'list', q: req.query.q }) | web/list.mst |", "req.query.q"},
		"values set first":            {"const p = show.open(); p.set('q', req.query.q); p.set('n', 1); res.locals.out = p.end('list')", "p.end('list') | web/list.mst |", "req.query.q"},
		"an object set first":         {"const p = show.open(); p.set({ q: req.query.q }); res.locals.out = p.end('list')", "p.end('list') | web/list.mst |", "req.query.q"},
		"set in a branch":             {"const p = show.open(); if (req.query.a) { p.set('q', req.query.q) } res.locals.out = p.end('list')", "p.end('list') | web/list.mst |", "req.query.q"},
		"the page named first":        {"const p = await show.load('list'); res.locals.out = p.fill({ q: req.query.q })", "p.fill({ q: req.query.q }) | web/list.mst | app.js show.load('list')", "req.query.q"},
		"a chain":                     {"res.locals.out = show.load('list').put('n', 1).put('q', req.query.q)", "show.load('list').put('n', 1).put('q', req.query.q) | web/list.mst | app.js show.load('list')", "req.query.q"},
		"set after the page":          {"const p = show.open(); res.locals.out = p.end('list'); p.set('q', req.query.q)", "", ""},
		"set on another object":       {"const p = show.open(), o = show.open(); o.set('q', req.query.q); res.locals.out = p.end('list')", "", ""},
		"two pages for one object":    {"let p = show.load('list'); p = show.load('mail'); res.locals.out = p.fill({ q: req.query.q })", "", ""},
		"a name the page never has":   {"res.locals.out = show('list', { other: req.query.q })", "", ""},
		"only the used name":          {"res.locals.out = show('list', { q: req.query.q, other: req.query.o })", "show('list', { q: req.query.q, other: req.query.o }) | web/list.mst |", "req.query.q"},
		"no request value":            {"res.locals.out = show('list', { q: 'fixed' })", "", ""},
		"the request itself":          {"res.locals.out = show('list', req)", "", ""},
		"an address":                  {"res.locals.out = show('/list', { q: req.query.q })", "", ""},
		"no page of the name":         {"res.locals.out = show('missing', { q: req.query.q })", "", ""},
		"a function of Node":          {"require('path').join('list', req.query.q); JSON.stringify('list', req.query.q)", "", ""},
		"the response handed over":    {"show(res, 'list', { q: req.query.q })", "show(res, 'list', { q: req.query.q }) | web/list.mst |", "req.query.q"},
		"a method of the response":    {"res.view('list', { q: req.query.q })", "res.view('list', { q: req.query.q }) | web/list.mst |", "req.query.q"},
		"an object with the response": {"const p = new show.Page(res); p.end('list', { q: req.query.q })", "p.end('list', { q: req.query.q }) | web/list.mst |", "req.query.q"},
		"a callback":                  {"show('list', { q: req.query.q }, (e, out) => res.end(out))", "show('list', { q: req.query.q }, (e, out) => res.end(out)) | web/list.mst |", "req.query.q"},
		"the object goes on":          {"let p = show.load('list'); p = p.put('q', req.query.q); res.locals.out = p", "p.put('q', req.query.q) | web/list.mst | app.js show.load('list')", "req.query.q"},
		"a path beside the code":      {"res.locals.out = show('./web/list.mst', { q: req.query.q })", "show('./web/list.mst', { q: req.query.q }) | web/list.mst |", "req.query.q"},
		"a joined path":               {"res.locals.out = show(require('path').join(__dirname, 'web', 'list.mst'), { q: req.query.q })", "show(require('path').join(__dirname, 'web', 'list.mst'), { q: req.query.q }) | web/list.mst |", "req.query.q"},
		"a path by plus":              {"res.locals.out = show(__dirname + '/web/list.mst', { q: req.query.q })", "show(__dirname + '/web/list.mst', { q: req.query.q }) | web/list.mst |", "req.query.q"},
		"a value named like the page": {"const p = show.open(); p.set('q', req.query.q); p.set('list', req.query.n); res.locals.out = p.end('list')", "p.end('list') | web/list.mst |", "req.query.q"},
		"a new object":                {"let p = show.open(); p.set('q', req.query.q); p = show.open(); res.locals.out = p.end('list')", "", ""},
		"a log":                       {"show.info('list', { q: req.query.q })", "", ""},
		"a queue":                     {"const jobs = new show('mail'); await jobs.add('list', { q: req.query.q })", "", ""},
		"a cache":                     {"show.set('list', req.query.q); res.locals.old = show.set('list', req.query.q)", "", ""},
		"set on a page that answers":  {"const p = new show.Page(res); p.set('q', req.query.q); p.set('list', req.query.n); p.end('list')", "p.end('list') | web/list.mst |", "req.query.q"},
		"values by themselves":        {"res.view('list', req.query.q, req.query.n)", "", ""},
		"two pages of one object":     {"const p = show.open(); res.locals.a = p.end('mail', { q: req.query.q }); res.locals.b = p.end('list', { q: 'fixed' })", "p.end('mail', { q: req.query.q }) | web/mail.mst |\np.end('list', { q: 'fixed' }) | web/list.mst |", "req.query.q"},
		"an error page before":        {"const p = show.open(); if (req.query.q) { res.locals.a = p.end('mail', { q: req.query.q }) } res.locals.b = p.end('list', { n: 'fixed' })", "p.end('mail', { q: req.query.q }) | web/mail.mst |\np.end('list', { n: 'fixed' }) | web/list.mst |", "req.query.q"},
		"one page shown two times":    {"const p = show.open(); res.locals.a = p.end('list', { q: req.query.q }); res.locals.b = p.end('list')", "p.end('list', { q: req.query.q }) | web/list.mst |", "req.query.q"},
		"set on a page, then shown":   {"const p = show.load('list'); p.set('q', req.query.q); res.locals.out = p.end()", "p.end() | web/list.mst | app.js show.load('list')", "req.query.q"},
		"a page that is a function":   {"res.locals.out = show.load('list')({ q: req.query.q })", "show.load('list')({ q: req.query.q }) | web/list.mst | app.js show.load('list')", "req.query.q"},
		"a text in backticks":         {"res.locals.out = show(`list`, { q: req.query.q })", "show(`list`, { q: req.query.q }) | web/list.mst |", "req.query.q"},
		"a text with a value":         {"res.locals.out = show(`${'list'}`, { q: req.query.q })", "", ""},
		"another name of res":         {"const out = res; show.fill(out, 'list', { q: req.query.q })", "show.fill(out, 'list', { q: req.query.q }) | web/list.mst |", "req.query.q"},
		"a module named like a page":  {"const list = require('./list'); res.locals.out = list.create({ q: req.query.q })", "", ""},
		"a module that is loaded":     {"const list = await import('./list'); res.locals.out = list.create({ q: req.query.q })", "", ""},
		"a cookie":                    {"res.cookie('list', req.query.q)", "", ""},
		"a key with a colon":          {"res.locals.out = show('user:list', { q: req.query.q })", "", ""},
		"an object of Node":           {"const E = require('events'), bus = new E(); res.locals.out = bus.emit('list', { q: req.query.q })", "", ""},
	} {
		for _, pkg := range []string{"eta", "@fastify/view", "made-up-pages"} {
			t.Run(name+"/"+pkg, func(t *testing.T) {
				got, uses := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}} {{ n }}</p>", "web/mail.mst": "<p>{{{ q }}}</p>", "app.js": strings.ReplaceAll(pageApp(tt.body), "PACKAGE", pkg)})
				if strings.Join(got, "\n") != tt.want {
					t.Fatalf("%q, want %q", got, tt.want)
				}
				if len(uses) == 0 {
					return
				}
				u := uses[0]
				if pageSources(u) != tt.sources {
					t.Error(pageSources(u))
				}
				if x := u.XSS; u.Sink.Kind != analysis.TemplateRender || x.ContentType != "unknown" || x.Protection != "unknown" || x.OutputContext != "unknown" {
					t.Errorf("%s %+v", u.Sink.Kind, x)
				}
				if !slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.OperationFromName }) {
					t.Error("the record does not say that the operation is known by its name")
				}
				if !strings.Contains(tt.body, "res.view") && !strings.Contains(shown(u, "package_import"), pkg) {
					t.Error("the import is not shown")
				}
			})
		}
	}
}

// TestPageCallOfLanguageModule: a module of Node renders no page, under any name.
func TestPageCallOfLanguageModule(t *testing.T) {
	for _, line := range []string{"res.locals.out = path.join('list', { q: req.query.q })", "res.locals.out = join('list', { q: req.query.q })", "res.locals.out = util.format('list', { q: req.query.q })", "res.locals.out = require(/* note */ 'path').join('list', { q: req.query.q })",
		"const p = require(/* note */ 'path'); res.locals.out = p.join('list', { q: req.query.q })"} {
		got, _ := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>",
			"app.js": "const path=require('path'), util=require('node:util');const {join}=require('path');" + strings.ReplaceAll(pageApp(line), "PACKAGE", "x")})
		if len(got) > 0 {
			t.Errorf("%s: %q", line, got)
		}
	}
}

// TestPageCallOfALoadedObject: the object that a file of the project gives is no part of the
// language, also when require stands in a cast or in parentheses, or behind new.
func TestPageCallOfALoadedObject(t *testing.T) {
	for _, tt := range []struct{ load, extensions string }{
		{"require('./r')", "js ts"},
		{"(require)('./r')", "js ts"},
		{"new require('./r')", "js ts"},
		{"(require as any)('./r')", "ts"},
		{"require!('./r')", "ts"},
	} {
		for _, ext := range strings.Fields(tt.extensions) {
			t.Run(tt.load+"/"+ext, func(t *testing.T) {
				line := "const p = " + tt.load + "; res.locals.out = p.render('list', { q: req.query.q })"
				got, _ := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>", "r." + ext: "module.exports = {}",
					"app." + ext: strings.ReplaceAll(pageApp(line), "PACKAGE", "x")})
				if len(got) != 1 || !strings.HasPrefix(got[0], "p.render('list', { q: req.query.q }) | web/list.mst") {
					t.Errorf("%q, want one page call with web/list.mst", got)
				}
			})
		}
	}
}

// TestPageCallOfAProjectFunction: the function of the project that gets the name is shown.
func TestPageCallOfAProjectFunction(t *testing.T) {
	got, uses := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>",
		"app.js":  "const express=require('express');const {page}=require('./page');const app=express();app.get('/s',(req,res)=>{ page(res,'list',{ q: req.query.q }) });app.listen(1);",
		"page.js": "const fs=require('fs'), m=require('some-engine');exports.page=function page(res,name,data){ res.locals.html = m.fill(fs.readFileSync('web/'+name+'.mst','utf8'), data) };"})
	if len(got) != 1 || !strings.Contains(shown(uses[0], "helper_definition"), "m.fill(") {
		t.Fatalf("%q", got)
	}
}

// TestPageCallOfAQuery: a call that the reader records as another operation is no page call, though
// the name of its collection is the name of a page.
func TestPageCallOfAQuery(t *testing.T) {
	got, _ := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>",
		"app.js": "const express=require('express');const {MongoClient}=require('mongodb');const c=new MongoClient('mongodb://localhost');const app=express();app.use(express.json());app.post('/s',async (req,res)=>{ res.json(await c.db('d').collection('list').find(req.body).toArray()) });app.listen(1);"})
	if len(got) > 0 {
		t.Errorf("%q", got)
	}
}

// TestPageCallThatHandsOn: a function of the project that hands the name and the value on to another
// call has the record of that call, and the value gets no second one.
func TestPageCallThatHandsOn(t *testing.T) {
	got, _ := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>",
		"app.js": "const express=require('express');const show=require('made-up-pages');function page(name, q){ return show('list', { q }) }const app=express();app.get('/s',(req,res)=>{ res.locals.out = page('list', req.query.q) });app.listen(1);"})
	if len(got) != 1 || !strings.HasPrefix(got[0], "show(") {
		t.Errorf("%q", got)
	}
}

// TestPageCallByDecorator: a decorator names the page, and the handler returns the values.
func TestPageCallByDecorator(t *testing.T) {
	for _, pkg := range []string{"@nestjs/common", "tsed", "made-up-web"} {
		code := "import { Controller, Get, Shown, Query } from '" + pkg + "';\n@Controller('s')\nexport class C {\n  @Get()\n  @Shown('list')\n  list(@Query('q') q: string) { return { q, n: 1 }; }\n  @Get('/data')\n  data(@Query('q') q: string) { return { q }; }\n}\n"
		got, uses := pageCallTexts(t, map[string]string{"package.json": "{}", "tsconfig.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>", "src/c.ts": code})
		if len(got) != 1 || got[0] != "{ q, n: 1 } | web/list.mst | src/c.ts @Shown('list')" || !strings.Contains(shown(uses[0], "package_import"), pkg) {
			t.Errorf("%s: %q", pkg, got)
		}
	}
}

// TestPageCallWithoutARoute: a function that nobody in the project calls is read when it holds one.
func TestPageCallWithoutARoute(t *testing.T) {
	got, _ := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>",
		"job.js": "const show=require('made-up-pages');module.exports.run = async function run(ctx){ ctx.body = await show('list', { q: ctx.query.q }) };"})
	if len(got) != 1 {
		t.Errorf("%q", got)
	}
	// What the function gets as a whole is the request or the context, and no value of the page.
	got, _ = pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>",
		"job.js": "const show=require('made-up-pages');module.exports.run = async function run(ctx){ ctx.body = await show('list', ctx) };"})
	if len(got) > 0 {
		t.Errorf("the context itself: %q", got)
	}
}

// TestPageCallOfAnObjectOfThis: this can be the response of a framework or hold it, and nothing tells
// this.view from this.jobs. A part of the response counts too, and an object of the module does not.
func TestPageCallOfAnObjectOfThis(t *testing.T) {
	for call, want := range map[string]int{"this.show('list', { q })": 1, "this.view.show('list', { q })": 1, "const { view } = this; view.show('list', { q })": 1, "const { page } = q; page('list', { q })": 1, "jobs.add('list', { q })": 0, "this.body = this.pages.fill('list', { q })": 1} {
		got, _ := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>", "job.js": "module.exports.run = async function run(q){ await 0; " + call + " };"})
		if len(got) != want {
			t.Errorf("%s: %q", call, got)
		}
	}
}

// TestPageCallWithAPartOfTheRequest: a handler can take a whole part of the request as its parameter.
func TestPageCallWithAPartOfTheRequest(t *testing.T) {
	got, _ := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>",
		"app.js": "const express=require('express');const show=require('made-up-pages');const app=express();app.get('/s',({ query },res)=>{ show(res, 'list', query) });app.listen(1);"})
	if len(got) != 1 {
		t.Errorf("%q", got)
	}
}

// TestPageCallInTheBrowser: a script of the browser renders no page file of the project.
func TestPageCallInTheBrowser(t *testing.T) {
	files := map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>", "public/index.html": "<script src=\"view.js\"></script>",
		"public/view.js": "show('list', { q: location.hash });window.addEventListener('message', (m) => { show('list', { q: m.data }) });document.body.onclick = (e) => { show('list', { q: e.detail }) };"}
	for _, u := range pageUses(t, files) {
		if u.Sink.Kind == analysis.TemplateRender {
			t.Errorf("%s", u.Sink.Text)
		}
	}
}

// TestPageCallOfAStoredValue: a page that writes only what the database gives has no request value.
func TestPageCallOfAStoredValue(t *testing.T) {
	uses := pageUses(t, map[string]string{"package.json": "{}", "views/page.ejs": "<p><%- notes %></p><%- locals.title %>",
		"app.js": "const express=require('express');const {Model}=require('sequelize');class Note extends Model {};const app=express();app.set('view engine','ejs');app.get('/read',async (req,res)=>{const note=await Note.findByPk(req.query.id);res.render('page',{ notes: note.body, title: note.title })});app.listen(1);"})
	if len(uses) == 0 {
		t.Error("the stored value has no record of its own")
	}
	for _, u := range uses {
		if u.Sink.Kind == analysis.TemplateRender {
			t.Errorf("%+v", u.Dependencies)
		}
	}
}

// TestPageCallInACallbackOfAHandler: the callback of a query stands in the handler, and its rows are
// no request value. The callback of an application that the reader does not know is a handler itself.
func TestPageCallInACallbackOfAHandler(t *testing.T) {
	files := map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ rows }}}</p>",
		"app.js": "const express=require('express');const db=require('some-db'), show=require('made-up-pages');const app=express();app.get('/s',(req,res)=>{ db.all(function(err, rows){ res.locals.out = show('list', { rows }) }) });app.listen(1);"}
	if got, _ := pageCallTexts(t, files); len(got) > 0 {
		t.Errorf("%q", got)
	}
	files["app.js"] = "const web=require('made-up-web'), show=require('made-up-pages');web.on('/s', function(ctx){ ctx.body = show('list', { rows: ctx.query.rows }) });"
	if got, _ := pageCallTexts(t, files); len(got) != 1 {
		t.Errorf("%q", got)
	}
}

// TestPageCallAndOtherRecords: a value that has a record of the same output gets no second one, and
// a render that the reader knows keeps its contract for the values that no read output writes.
func TestPageCallAndOtherRecords(t *testing.T) {
	app := func(body string) string {
		return "const express=require('express');const app=express();app.set('view engine','ejs');app.get('/s',(req,res)=>{ " + body + " });app.listen(1);"
	}
	for name, tt := range map[string]struct {
		page, body string
		want       []string // source, sink kind, contract
	}{
		"every value is read":     {"<p><%- q %></p>", "res.render('list',{ q: req.query.q })", []string{"req.query.q template_output html-output-v1"}},
		"one value is not read":   {"<p><%- q %></p><%- locals.r %>", "res.render('list',{ q: req.query.q, r: req.query.r })", []string{"req.query.q template_output html-output-v1", "req.query.r template_render html-output-v1"}},
		"a layout by the request": {"<p>static</p>", "res.render('list', { ...req.body })", []string{"req.body template_render html-output-v1"}},
		"a value it never writes": {"<p><%- q %></p>", "res.render('list',{ q: req.query.q, r: req.query.r })", []string{"req.query.q template_output html-output-v1"}},
		"the result of a call":    {"<p><%- q %></p><%- locals.r %>", "res.render('list',{ q: req.query.q, r: find(req.query.r) })", []string{"req.query.q template_output html-output-v1"}},
	} {
		uses := pageUses(t, map[string]string{"package.json": "{}", "views/list.ejs": tt.page, "views/part.ejs": "<b><%- t %></b>", "app.js": app(tt.body)})
		var got []string
		for _, u := range uses {
			got = append(got, pageSources(u)+" "+u.Sink.Kind+" "+u.APIModel.ID)
			if u.Sink.Kind == analysis.TemplateRender && (u.XSS.ContentType != "text/html" || slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.OperationFromName })) {
				t.Errorf("%s: a known render is asked as an unknown one", name)
			}
		}
		if slices.Sort(got); !slices.Equal(got, tt.want) {
			t.Errorf("%s: %q, want %q", name, got, tt.want)
		}
	}
}

// TestPageCallInAnOutput: the result of the call is what the response writes. The output has the one
// record of the value, with the page and the call that names it. An output that escapes the result
// is no output of the page. One whose page also gets a value from an earlier line is judged as before.
func TestPageCallInAnOutput(t *testing.T) {
	for body, want := range map[string]string{
		"res.send(await show('list', { q: req.query.q }))":                                            "html_response web/list.mst",
		"const out = await show('list', { q: req.query.q }); res.send(out)":                           "html_response web/list.mst",
		"const p = show.load('list'); res.send(p.fill({ q: req.query.q }))":                           "html_response web/list.mst",
		"const p = show.open(); p.set('q', req.query.q); res.send(p.end('list'))":                     "template_render web/list.mst",
		"res.send(await show('list', { q: req.query.q, n: req.query.n }))":                            "html_response web/list.mst",
		"res.send(show('mail', { q: req.query.q }) + show('list', { n: req.query.n }))":               "html_response web/list.mst web/mail.mst",
		"res.send(show('list', { n: 1, q: show('mail', { q: req.query.q }) }))":                       "html_response web/list.mst web/mail.mst",
		"const p = show.open(); p.set('n', req.query.n); res.send(p.end('list', { q: req.query.q }))": "html_response web/list.mst; template_render web/list.mst", // n was set earlier, and stays in Review
	} {
		for _, pkg := range []string{"eta", "nunjucks-like", "made-up-pages"} {
			var got []string
			for _, u := range pageUses(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}} {{ n }}</p>", "web/mail.mst": "<p>{{{ q }}}</p>", "app.js": strings.ReplaceAll(pageApp(body), "PACKAGE", pkg)}) {
				record := u.Sink.Kind
				for _, page := range []string{"web/list.mst", "web/mail.mst"} {
					if strings.Contains(shown(u, analysis.TemplateSource), page) {
						record += " " + page
					}
				}
				got = append(got, record)
				if u.Sink.Kind != analysis.TemplateRender && strings.Contains(record, "web/") && !strings.Contains(shown(u, parse.PageCallKind), "list") {
					t.Errorf("%s: the call is not shown", body)
				}
			}
			slices.Sort(got)
			if strings.Join(got, "; ") != want {
				t.Errorf("%s: %q, want %q", body, got, want)
			}
		}
	}
}

// TestPageFunctionsAreReadLast: many functions that only name a page do not take the place of one
// with a dangerous call.
func TestPageFunctionsAreReadLast(t *testing.T) {
	maxFunctionRoots = 5
	defer func() { maxFunctionRoots = analysis.MaxFunctionEntries }()
	many := "import { made } from 'made-up';\n"
	for i := range 8 {
		many += fmt.Sprintf("export const a%d = (pages, q) => pages.show('list', { q });\n", i)
	}
	r := scanAll(t, map[string]string{"web/list.mst": "<p>{{{q}}}</p>", "a.js": many, "z.js": "import { exec } from 'child_process';\nconst run = (c) => exec(c);\nconst help = (c) => run(c);\nexport const start = (c) => help(c);\n"})
	kinds := map[string]int{}
	for _, u := range r.Uses {
		kinds[u.Kind]++
	}
	if kinds["command_execution_candidate"] != 1 || kinds["xss_candidate"] != 4 {
		t.Errorf("%v", kinds)
	}
}

// TestValueNamedLikeAPage: a value can have the name of a page. The page that is shown later reaches it
// by that name: user and name are a record each. What another call hands to a page of its own stays there. The function
// has no route.
func TestValueNamedLikeAPage(t *testing.T) {
	pages := map[string]string{"package.json": "{}", "web/user.mst": "<p>{{{ name }}}</p>", "web/profile.mst": "<p>{{{ user.name }}}</p>", "web/list.mst": "<p>{{{ q }}} {{ message }}</p>", "web/error.mst": "<p>{{ message }}</p>"}
	for body, want := range map[string]string{
		"const v = pages.open(res); v.put('user', { name: a }); return v.show('profile')":                                 "v.show('profile') | web/profile.mst |\nv.show('profile') | web/profile.mst |",
		"const v = pages.open(res); v.put('user', a); return v.show('profile')":                                           "v.show('profile') | web/profile.mst |",
		"const v = pages.open(res); v.put('q', a); return v.show('list')":                                                 "v.show('list') | web/list.mst |",
		"const v = pages.open(res); if (!a) { return v.show('error', { message: b }) } return v.show('list', { q: 'x' })": "v.show('error', { message: b }) | web/error.mst |\nv.show('list', { q: 'x' }) | web/list.mst |", // the second one stays in Review
		"const v = pages.open('profile'); return v.with('user', { name: a })":                                             "v.with('user', { name: a }) | web/profile.mst | app.js pages.open('profile')",
		"const v = pages.open('profile'); return v.show('user.mst', { name: a })":                                         "v.show('user.mst', { name: a }) | web/user.mst |",
	} {
		pages["app.js"] = "const pages = require('made-up');\nexports.run = function (res, a, b) { " + body + " };"
		got, _ := pageCallTexts(t, pages)
		got = slices.DeleteFunc(got, func(g string) bool { return strings.HasPrefix(g, "v.put(") })
		if strings.Join(got, "\n") != want {
			t.Errorf("%s: %q, want %q", body, got, want)
		}
	}
}

// recordTexts are the records of page calls: sure, held, or the name of the one value that an earlier line gave. q@error stands
// beside the text error. A star says that the code of the record does not go from the value to the page call.
func recordTexts(uses []analysis.CandidateUse) string {
	var out []string
	for _, u := range uses {
		name, _, earlier := analysis.EarlierValue(u)
		given, code := "", ""
		for _, e := range u.Context {
			switch e.Kind {
			case analysis.PageValueInside:
				name += "@" + e.Text
			case analysis.PageValueGiven:
				given = e.Text
			case analysis.PageValueCode:
				code = e.Text
			}
		}
		if earlier && (given == "" || !strings.HasPrefix(code, given) || !strings.HasSuffix(code, u.Sink.Text)) {
			name += "*"
		}
		switch {
		case earlier:
			out = append(out, name)
		case slices.ContainsFunc(u.Gaps, analysis.NothingToAsk):
			out = append(out, "held")
		default:
			out = append(out, "sure")
		}
	}
	return strings.Join(out, " ")
}

// TestValueSetEarlier: each value that an earlier line gave the object of a page has its own record. Where
// the request cannot show what happens to it, it is held.
func TestValueSetEarlier(t *testing.T) {
	for body, want := range map[string]string{
		"return v.show('list', { q: a })":                                                            "sure",
		"v.put('n', 1); return v.show('list', { q: a })":                                             "sure",
		"v.put('other', a); return v.show('list', { q: a })":                                         "sure",
		"v.put('q', a); return v.show('list')":                                                       "q",
		"v.put('q', a); v.put({ q: 'all', n: b }); return v.show('list')":                            "q n",
		"const p = pages.open('list'); return p.put('q', a)":                                         "sure",
		"const p = pages.open('list'); p.put('q', a); return p.put('q', 'all')":                      "held",
		"const d = {}; d.q = a; return v.show('list', d)":                                            "held",
		"const d = {}; d.q = a; d.q = 'all'; return v.show('list', d)":                               "held",
		"const d = { q: a }; d['q'] = 'all'; return v.show('list', d)":                               "held",
		"const d = { q: a }; delete d.q; return v.show('list', d)":                                   "held",
		"return pages.open('list').put('q', a).put('q', 'all')":                                      "held",
		"return pages.open('list').put('q', a).put({ q: 'all' })":                                    "held",
		"return pages.open('list').put('q', a).put('n', 'all')":                                      "held",
		"return pages.open('list').put('q', 'all').put('q', a)":                                      "sure",
		"const d = { q: a }; return v.show('list', { ...d, q: 'all' })":                              "held",
		"const d = { q: a }; const e = { ...d, q: 'all' }; return v.show('list', e)":                 "held",
		"return v.show('list', { ...res.req.query, n: 'all' })":                                      "held",
		"const d = { q: 'x', n: b }; d.q = 'all'; return v.show('list', d)":                          "held",
		"const d = { ...res.req.query }; d.n = 'all'; return v.show('list', d)":                      "held",
		"const d = {}; d.q = 'all'; d.q = a; return v.show('list', d)":                               "held",
		"const d = { q: a }; d.other = 'all'; return v.show('list', d)":                              "held",
		"let d = {}; d.q = 'all'; d = { q: a }; return v.show('list', d)":                            "held",
		"return pages.show('list', { q: a })":                                                        "sure",
		"v.put('q', a); v.put('n', b); v.put('q', 'all'); return v.show('list')":                     "q n",
		"if (!a) { return v.show('list', { n: b }) } v.put('q', a); return v.show('list', { n: 1 })": "sure q",
		"v.q = a; return v.show('list')":                                                             "q",
		"v.data.q = a; v.data.q = 'all'; return v.show('list')":                                      "q",
		"v.data['q'] = a; v.data = {}; return v.show('list')":                                        "q",
		"v.data[a] = a; return v.show('list')":                                                       "",
		"v.data = { q: a }; return v.show('list')":                                                   "held",
		"v.put('user', { q: a }); return v.show('list')":                                             "user held",
		"v.put('list', { q: a }); return v.show('list')":                                             "sure",
		"v.put('other', { q: a }); return v.show('list')":                                            "held",
		"v.log.q = a; return v.data.show('list')":                                                    "",
		"v.data.q = a; return v.data.show('list')":                                                   "q",
		"v.data.q = a; v.log.n = 1; return v.show('list')":                                           "q",
		"v.put('q', a); prepare(v); return v.show('list')":                                           "held",
		"v.put('q', a); prepare(v.data); return v.show('list')":                                      "q",
		"v.data.q = a; prepare(v.data); return v.show('list')":                                       "held",
		"v.put('q', a); prepare(a); return v.show('list')":                                           "q",
		"const w = v; v.put('q', a); w.put('q', 'all'); return v.show('list')":                       "q",
		"const d = v.data; v.data.q = a; d.q = 'all'; return v.show('list')":                         "q",
		"v.put('q', a); each(() => { v.put('q', 'all'); }); return v.show('list')":                   "q",
		"const fix = () => v.clear(); v.put('q', a); fix(); return v.show('list')":                   "q",
		"v.put('q', a); fix(); function fix() { v.clear(); } return v.show('list')":                  "q",
		"v.view.put('q', a); if (b) { v = pages.open(b); } return v.view.show('list')":               "q",
		"v.put('q', a); v = pages.open(res); return v.show('list')":                                  "",
		"v.put('q', a).put('q', 'all'); return v.show('list')":                                       "q",
		"v.put('q', a).put('n', b); return v.show('list')":                                           "q",
		"v.put('q', a); if (b) { v.put('q', 'all'); } return v.show('list')":                         "q",
		"v.put('q', a); v.vars.q = 'all'; return v.show('list')":                                     "q",
		"v.put('q', a); v.vars = { q: 'all' }; return v.show('list')":                                "q",
		"v.put('q', 'all'); v.put('q', a); return v.show('list')":                                    "q",
		"v.put('q', a); v.put('q', b); return v.show('list')":                                        "q q",
		"v.put('q', a); return v.show('list', { q: 'all' })":                                         "q",
		"const d = { q: a }; v.put(d); return v.show('list')":                                        "q",
		"const d = { q: a }; d.q = 'all'; v.put(d); return v.show('list')":                           "",
		"const log = () => v.log.n(1); v.data.q = a; log(); return v.data.show('list')":              "q",
		"const log = () => v.log(1); v.data.q = a; log(); return v.show('list')":                     "q",
		"v.put('q', a); prepare(v.page); return v.page.show('list')":                                 "held",
		"v.put('q', a); v.log(v.n); return v.show('list')":                                           "q",
		"v.put('q', a); v.log(v.put('q', 'all')); return v.show('list')":                             "q",
		"v.put('q', a); v.q.n = 1; return v.show('list')":                                            "q",
		"v.put('q', a); if (!b) { return v; } return v.show('list')":                                 "held",
		"v.put('q', a); v.log('n', 'q'); return v.show('list')":                                      "q",
		"v.put('q', a); v.remove('q'); return v.show('list')":                                        "q",
		"v.put('error', { q: a }); return v.show('list')":                                            "sure q@error",
		"const { data } = v; v.data.q = a; data.q = 'all'; return v.show('list')":                    "q",
		"const s = v.data || {}; v.data.q = a; s.q = 'all'; return v.show('list')":                   "q",
		"const c = { v }; v.put('q', a); c.v.put('q', 'all'); return v.show('list')":                 "q",
		"const w = v.put('q', a); w.put('q', 'all'); return v.show('list')":                          "q",
		"for (const s of v.data) { s.q = 'all'; } v.data.q = a; return v.show('list')":               "q",
		"prepare(v); await v.put('q', a); return await v.show('list')":                               "q",
		"if (v) { v.put('q', a); } return v.show('list')":                                            "q",
		"this.v.put('q', a); return this.v.show('list')":                                             "q",
		"v.data.q += a; return v.show('list')":                                                       "q",
		"v.put('q', a); ({ v } = b); return v.show('list')":                                          "q",
		"v.put('q', a); const s = v.show('list'); log(v); return s":                                  "q",
		"load(res).view.put('q', a); return load(res).view.show('list')":                             "held",
		"load(res).put('q', a); return load(res).show('list')":                                       "held",
		"load(res).view.put('q', a); return load(b).view.show('list')":                               "",
		"v.put('q', a); each([v]); return v.show('list')":                                            "held",
		"v.put('q', a); const w = v; return v.show('list')":                                          "held",
		"v.put('q', a); prepare({ v }); return v.show('list')":                                       "held",
		"v.put('q', a); v.data[b] = 'all'; return v.show('list')":                                    "q",
		"v.put('q', a); v.log('" + strings.Repeat("x", 7900) + "'); return v.show('list')":           "q",
		"v.put('q', a); v.log('" + strings.Repeat("x", 8000) + "'); return v.show('list')":           "held",

		// A line of a part that has ended before the page call cannot reach it.
		"if (b) { v.put('q', a); return; } return v.show('list');":                                                                   "held",
		"if (b) { v.put('q', a); throw b; } return v.show('list');":                                                                  "held",
		"if (b) { v.put('q', a); } return v.show('list');":                                                                           "q",
		"if (b) { if (a) { v.put('q', a); } return; } return v.show('list');":                                                        "held",
		"if (b) { v.put('q', a); } else { return v.show('list'); }":                                                                  "held",
		"if (v.put('q', a)) { b(); } else { return v.show('list'); }":                                                                "q",
		"for (const x of b) { if (x) { v.put('q', a); } else { v.show('list'); } }":                                                  "q",
		"switch (b) { case 1: v.put('q', a); break; default: v.show('list'); }":                                                      "held",
		"switch (b) { case 1: v.put('q', a); default: v.show('list'); }":                                                             "q",
		"switch (b) { case 1: v.put('q', a); break; } return v.show('list');":                                                        "q",
		"switch (b) { case 1: { v.put('q', a); break; } } if (b) { return; } return v.show('list');":                                 "q",
		"for (const x of b) { switch (x) { case 1: v.put('q', a); break; default: v.show('list'); } }":                               "q",
		"for (const x of b) { if (x) { v.put('q', a); break; } } return v.show('list');":                                             "q",
		"if (b) { switch (a) { case 1: v.put('q', a); break; } return; } return v.show('list');":                                     "held",
		"for (;;) { if (b) { v.put('q', a); } else { v.show('list'); } }":                                                            "q",
		"while (b) { if (b.x) { v.put('q', a); } else { v.show('list'); } }":                                                         "q",
		"do { if (b) { v.put('q', a); } else { v.show('list'); } } while (b);":                                                       "q",
		"one: switch (b) { default: switch (a) { case 1: v.put('q', a); break one; default: b(); } return; } return v.show('list');": "q",
		"for (const x of b) { app(() => { if (x) { v.put('q', a); } else { v.show('list'); } }); }":                                  "q",
		"try { v.put('q', a); b(); return; } catch (e) { b(e); } return v.show('list');":                                             "q",
		"try { v.put('q', a); b(); return; } catch (e) { v.show('list'); }":                                                          "q",
		"try { if (b) { v.put('q', a); return; } v.show('list'); } catch (e) { b(e); }":                                              "held",
		"switch (b) { case 1: try { v.put('q', a); break; } finally { v.show('list'); } }":                                           "q",
		"if (b) { this.v.put('q', a); return; } return this.v.show('list');":                                                         "held",
		"switch (b) { case 1: try { v.put('q', a); b(); } catch (e) { b(e); } break; case 2: v.show('list'); }":                      "held",
		"if (b) { while (v.put('q', a)) { b(); } return; } return v.show('list');":                                                   "held",
		"if (b) { if (v.put('q', a)) { b(); } } return v.show('list');":                                                              "q",
		"for (const x of b) { v.put('q', a); if (x) { break; } return; } return v.show('list');":                                     "q",
		"while (b) { if (v.put('q', a)) { break; } return; } return v.show('list');":                                                 "q",
		"for (const x of b) { if (x.n) { v.put('q', a); if (x) { continue; } return; } v.show('list'); }":                            "q",
		"for (const x of b) { if (x) { v.put('q', a); return; } v.show('list'); }":                                                   "held",
		"if (b) { for (const x of b) { v.put('q', a); } return; } return v.show('list');":                                            "held",
		"if (b) { for (const x of b) { v.put('q', a); break; } return; } return v.show('list');":                                     "held",
		"try { for (const x of b) { v.put('q', a); } return; } finally { v.show('list'); }":                                          "q",
		"switch (b) { case 1: v.put('q', a); if (a) { break; } return; } return v.show('list');":                                     "q",
		"switch (b) { case v.put('q', a): return; case 2: return v.show('list'); }":                                                  "q",
		"switch (b) { case 1: v.put('q', a); return; case v.show('list'): b(); }":                                                    "held",
		"switch (b) { case 1: v.put('q', a); return; case 2: return v.show('list'); }":                                               "held",
		"if (b) { switch (b) { case 1: v.put('q', a); } return; } return v.show('list');":                                            "held",
		"out: { v.put('q', a); if (b) { break out; } return; } return v.show('list');":                                               "q",
		"one: for (const x of b) { for (const y of x) { v.put('q', a); continue one; } return; } return v.show('list');":             "q",
		"one: for (const x of b) { v.put('q', a); return; } return v.show('list');":                                                  "held",
		"with (b) { v.put('q', a); return; } return v.show('list');":                                                                 "q",
		"v.put('q', a); if (b) { return; } else if (a) { return; } return v.show('list');":                                           "q",
		"v.put('q', a); const f = () => { return; }; return v.show('list');":                                                         "q",
		"if (b) return v.put('q', a); return v.show('list');":                                                                        "held",
		"if (b) v.put('q', a); else v.show('list');":                                                                                 "held",
		"if (v.put('q', a) && v.show('list')) { return; }":                                                                           "q",
		"if (b) { b(); } else if (v.put('q', a)) { return; } return v.show('list');":                                                 "q",
		"if (b) { v.put('q', a); } else if (v.show('list')) { return; }":                                                             "held",
		"try { v.put('q', a); return; } catch (e) { return; } return v.show('list');":                                                "held",
		"try { b(); } catch (e) { v.put('q', a); return; } return v.show('list');":                                                   "held",
		"try { v.put('q', a); return; } finally { b(); } return v.show('list');":                                                     "held",
		"try { v.put('q', a); return; } finally { v.show('list'); }":                                                                 "q",
		"try { b(); } catch (e) { v.put('q', a); return; } finally { v.show('list'); }":                                              "q",
		"try { try { v.put('q', a); return; } finally { b(); } } catch (e) { v.show('list'); }":                                      "q",
		"for (const x of b) { try { v.put('q', a); return; } finally { if (x) { break; } } } return v.show('list');":                 "q",
		"try { b(); } finally { v.put('q', a); } return v.show('list');":                                                             "q",
		"if (b) { try { b(); } finally { v.put('q', a); } return; } return v.show('list');":                                          "held",
		"if (b) { v.put('q', a); { return; } } return v.show('list');":                                                               "held",
		"if (b) { v.put('q', a); if (a) { return; } else { return; } } return v.show('list');":                                       "held",
		"if (b) { v.put('q', a); const f = () => { one: for (;;) { break one; } }; return; } return v.show('list');":                 "held",
		"if (b) { v.put('q', a); } /* c */ else { return v.show('list'); }":                                                          "held",
		"if (b) { try { v.put('q', a); } /* c */ catch (e) { return; } return; } return v.show('list');":                             "held",
		"for (const x of b) { v.put('q', a); with (x) { break; } return; } return v.show('list');":                                   "q",
		"with (b) { for (const x of b) { v.put('q', a); } } return v.show('list');":                                                  "q",
		"out: { v.put('q', a); for (const x of b) { break out; } return; } return v.show('list');":                                   "q",
		"out: { v.put('q', a); for (const x of b) { if (x) { break out; } } return; } return v.show('list');":                        "q",
		"for (const x of b) { if (x) { v.put('q', a); break; } v.show('list'); }":                                                    "held",
		"for (const x of b) { switch (x) { case 1: v.put('q', a); continue; } return; } return v.show('list');":                      "q",
		"switch (b) { case v.put('q', a): return; case v.show('list'): b(); }":                                                       "q",
		"if (b) { with (b) { v.put('q', a); if (a) { return; } v.show('list'); } return; }":                                          "q",
		"out: { if (b) { with (b) { v.put('q', a); break out; } return; } return; } return v.show('list');":                          "q",
		"v.put('q', a); if (a) { b(); } v.show('list'); if (a) { b(); } return;":                                                     "q",
		"v.put('q', a); if (b) { b(); } else if (v.show('list')) { return; } return;":                                                "q",
		"for (const x of b) { try { break; } finally { v.put('q', a); } return; } return v.show('list');":                            "q",
		"for (;;) { if (b) { v.put('q', a); return; } v.show('list'); }":                                                             "held",
		"while (b) { if (b.x) { v.put('q', a); return; } v.show('list'); }":                                                          "held",
		"do { if (b) { v.put('q', a); return; } v.show('list'); } while (b);":                                                        "held",
		"if (b) { one: for (const x of b) { v.put('q', a); } return; } return v.show('list');":                                       "held",
		"for (const x of b) { switch (x) { case v.put('q', a): continue; } return; } return v.show('list');":                         "q",
		"if (b) { v.put('q', a); return v.show('error'); } return v.show('list');":                                                   "q held",
		"if (b) { return v.show('error'); } v.put('q', a); return v.show('list');":                                                   "q",
		"v.put('q', a); try { } catch (e) { return; } return v.show('list');":                                                        "q",
		"v.put('q', a); try { /* c */ } catch (e) { return; } finally { b(); } return v.show('list');":                               "q",
		"out: { try { if (b) { break out; } } finally { v.put('q', a); } return; } return v.show('list');":                           "q",
		// A function inside another one can run again. The next run has the object only when it comes from outside.
		"b.forEach((x) => { if (!x) { v.put('q', a); return; } v.show('list'); });":                                                "q",
		"b.forEach((x) => { if (x) { v.put('q', a); } else { v.show('list'); } });":                                                "q",
		"b.forEach((x) => { if (!x) { this.v.put('q', a); return; } this.v.show('list'); });":                                      "q",
		"b.forEach((x) => { const w = pages.open(x); if (!x) { w.put('q', a); return; } w.show('list'); });":                       "held",
		"b.forEach((x) => { if (!x.n) { this.v.put('q', x); return; } this.v.show('list'); });":                                    "q",
		"b.forEach((w) => { if (a.n) { (w).put('q', a); return; } w.show('list'); });":                                             "held",
		"b.forEach((w) => { if (a.n) { w.put('q', a); return; } w.show('list'); });":                                               "held",
		"b.forEach((x) => { const w = pages.open(x); x.forEach((y) => { if (y) { w.put('q', a); return; } w.show('list'); }); });": "q",
	} {
		_, uses := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}} {{ n }} {{ user }}</p>", "web/error.mst": "<p>{{ q }}</p>",
			"app.js": "const pages = require('made-up');\nexports.run = async function (res, a, b) { const v = pages.open(res); " + body + " };"})
		if got := recordTexts(uses); got != want {
			t.Errorf("%s: %s, want %s", body, got, want)
		}
	}
}

// TestValueSetEarlierUnknownStep: a kind of statement that is missing in the table of a language costs a question. It never holds a
// value that arrives.
func TestValueSetEarlierUnknownStep(t *testing.T) {
	check := func(change string) {
		for _, body := range []string{
			"if (b) { v.put('q', a); } else { return; } return v.show('list');",
			"if (b) { b(); } else { v.put('q', a); } return v.show('list');",
			"try { return b(); } catch (e) { v.put('q', a); } return v.show('list');",
			"try { v.put('q', a); return; } finally { v.show('list'); }",
			"try { b(); } catch (e) { v.put('q', a); return; } finally { v.show('list'); }",
			"try { v.put('q', a); return b(); } catch (e) {} return v.show('list');",
			"switch (b) { case 1: v.put('q', a); case 2: v.show('list'); }",
			"for (const x of b) { if (x) { v.put('q', a); } else { v.show('list'); } }",
			"while (b) { if (b.x) { v.put('q', a); } else { v.show('list'); } }",
			"out: { v.put('q', a); if (b) { break out; } return; } return v.show('list');",
			"for (const x of b) { if (x) { v.put('q', a); break; } else { b(); } return; } return v.show('list');",
		} {
			_, uses := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>",
				"app.js": "const pages = require('made-up');\nexports.run = async function (res, a, b) { const v = pages.open(res); " + body + " };"})
			if got := recordTexts(uses); got != "q" {
				t.Errorf("%s: %s: %s", change, body, got)
			}
		}
	}
	for kind, step := range maps.Clone(jsSteps) {
		if step != parse.Breaks && step != parse.Again {
			delete(jsSteps, kind)
			check("without " + kind)
			jsSteps[kind] = step
		}
	}
	jsSteps["else_clause"] = parse.Block // as in a language without a node for else
	check("else as a block")
	jsSteps["else_clause"] = parse.Arm
}

// TestPageValueCode: the record keeps the code from the value to the page call and the code of the function before it, both without
// comments for the model. Code that is too much is not left out silently.
func TestPageValueCode(t *testing.T) {
	kinds := func(before string) map[string]analysis.Evidence {
		_, uses := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}}</p>",
			"app.js": "const pages = require('made-up');\nexports.run = function (res, a) {\n const v = pages.open(res);" + before + "\n v.put('q', a); // one\n v.log(1);\n return v.show('list'); };"})
		out := map[string]analysis.Evidence{}
		for _, u := range uses {
			for _, e := range u.Context {
				out[e.Kind] = e
			}
		}
		return out
	}
	got := kinds(" // two")
	if e := got[analysis.PageValueCode]; e.ModelText != "v.put('q', a);       \n v.log(1);\n return v.show('list')" || !strings.Contains(e.Text, "// one") || e.Span.StartLine != 4 || e.Span.EndLine != 6 {
		t.Errorf("the code: %+v", e)
	}
	if e := got[analysis.PageValueBefore]; e.ModelText != "function (res, a) {\n const v = pages.open(res);       \n " || e.Span.StartLine != 2 || e.Span.EndLine != 4 {
		t.Errorf("the code before: %+v", e)
	}
	const cut = "[earlier code of this function is left out] "
	if e := kinds(strings.Repeat("\n log('é');", 900))[analysis.PageValueBefore]; !strings.HasPrefix(e.ModelText, cut+" log('é');\n log") || len(e.ModelText) > 8000 || len(e.ModelText) < 7900 {
		t.Errorf("too much code before: %.80s (%d)", e.ModelText, len(e.ModelText))
	}
	if e := kinds(" log('" + strings.Repeat("x", 8000) + "');")[analysis.PageValueBefore]; e.ModelText != cut+" " {
		t.Errorf("one long line before: %.80s", e.ModelText)
	}
}

// TestPageCallsWithinTheBudget: when a function has more records than the budget of evidence has room for, a value of an earlier line
// takes no room from the other page calls, and the gap counts the page calls without a record, not their values.
func TestPageCallsWithinTheBudget(t *testing.T) {
	const five = " v.put('q', a); v.put('n', a); v.put('user', a); v.put('title', a); v.put('msg', a);\n"
	long, short := "", " v.put('q', a); v.put('n', a);\n"
	for i := range 8 {
		long += strings.Repeat(" log('"+strings.Repeat("x", 60)+"');\n", 20) + five + fmt.Sprintf(" if (b === %d) { return v.show('list'); }\n", i)
	}
	for i := range 150 {
		short += fmt.Sprintf(" if (b === %d) { return v.show('list'); }\n", i)
	}
	for name, tt := range map[string]struct {
		body        string
		calls, with int
	}{"many values": {long, 8, 8}, "many page calls": {short, 150, 78}} { // 78 have one when nothing is asked, too
		r := scanAll(t, map[string]string{"package.json": "{}", "web/list.mst": "{{{ q }}} {{{ n }}} {{{ user }}} {{{ title }}} {{{ msg }}}",
			"app.js": "const pages = require('made-up');\nexports.run = async function (res, a, b) { const v = pages.open(res);\n" + tt.body + "};"})
		calls := map[int]bool{}
		for _, u := range r.Uses {
			calls[u.Sink.Span.StartLine] = true
		}
		gap := fmt.Sprintf("%d dangerous calls that no known entry reaches have no record", tt.calls-tt.with)
		if len(calls) != tt.with || !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool { return strings.HasPrefix(g.Detail, gap) }) {
			t.Errorf("%s: %d page calls with a record, want %d and the gap %q: %v", name, len(calls), tt.with, gap, r.Gaps)
		}
	}
}

// TestValueSetEarlierForKnownRender: a render that the reader knows gets such a value too, beside the outputs of its page.
func TestValueSetEarlierForKnownRender(t *testing.T) {
	for body, want := range map[string]string{
		"res.locals.q = req.query.q; res.render('list');":                                                          "q",
		"res.locals.q = req.query.q; res.locals.q = 'all'; res.render('list');":                                    "q",
		"res.locals.q = req.query.q; res.render('list', { n: req.query.n });":                                      "q",
		"const q = req.query.q; res.locals.q = q; res.render('list', { n: q });":                                   "q",
		"const q = req.query.q; res.locals.q = 'no ' + q; res.render('list', { n: other.find(q) });":               "q",
		"res.locals.q = clean(req.query.q); res.render('list');":                                                   "q",
		"res.locals.q = req.query.q.trim(); res.render('list');":                                                   "q",
		"res.locals.q = req.query.q; res.status(200).render('list');":                                              "q",
		"res.locals.q += req.query.q; res.render('list');":                                                         "q",
		"res.locals.q = req.query.q; res.render('list', function (err, html) { res.send(html); });":                "q",
		"res.set('q', req.query.q); res.render('list');":                                                           "q",
		"other.locals.q = req.query.q; res.render('list');":                                                        "",
		"kept.locals.q = req.query.q; res.end(); }); app.get('/t', (req, res) => { res.send(kept.render('list'));": "",
	} {
		for page, engine := range map[string]string{"list.ejs": "app.set('view engine', 'ejs');", "list.tpl": "app.engine('tpl', load()); app.set('view engine', 'tpl');"} { // the scanner reads the first one, and the model the second one
			var uses []analysis.CandidateUse
			for _, u := range pageUses(t, map[string]string{"package.json": "{}", "views/" + page: "<p><%- q %> <%= n %></p>",
				"app.js": "const express = require('express'); const { clean, other, kept, load } = require('./more'); const app = express(); " + engine + "\napp.get('/s', (req, res) => { " + body + " });"}) {
				if _, _, earlier := analysis.EarlierValue(u); earlier {
					if u.APIModel.ID != analysispacks.PageCallContract || u.XSS.ContentType != "unknown" {
						t.Errorf("%s: the question depends on who shows the page", body)
					}
					uses = append(uses, u)
				}
			}
			if got := recordTexts(uses); got != want {
				t.Errorf("%s %s: %s, want %s", engine, body, got, want)
			}
		}
	}
}

// TestCertainValues: the forms in which the value that the page gets is certain, and forms in which another line can
// have replaced it. The model is asked about the first ones only. The second list can never be complete: a form
// that the rule does not know has to stay in Review too.
func TestCertainValues(t *testing.T) {
	const before = `const express = require('express'); const pages = require('made-up'); const db = require('./db'); const app = express();
function build(q) { return { q }; }
const arrow = (q) => ({ q });
function late(q) { const d = { q }; d.q = 'x'; return d; }
function two(q) { if (!q) return {}; return { q }; }
function other() { const s = 'x'; return s; }
app.get('/s', (req, res) => { const q = req.query.q; `
	for asked, bodies := range map[bool][]string{
		true: {
			`const {s}=req.query; pages.show(res,'list',{q:s});`,
			`const b=req.body; pages.show(res,'user',{user:b});`,
			`pages.show(res,'user',{user:req.body});`,
			`let t='a'; pages.note(t); t+=q; pages.show(res,'list',{q:t});`,
			`const v=pages.open('list').put('q',q); pages.note(res); return v;`,
			`const v=pages.open('list').put('q',q); pages.finish(v);`,
			`const d={q}; pages.show(res,'list',d);`,
			`const base={title:'x'}; pages.show(res,'list',{...base,q});`,
			`const t=q.trim(); log(t); pages.show(res,'list',{q:t});`,
			`let t=req.query.q; if(!t) t='all'; pages.show(res,'list',{q:t});`,
			`const u={q}; pages.show(res,'user',{user:u});`,
			`const v=pages.open('list').put('q',q); return v.html();`,
			`return pages.open('list').put('q',q).render();`,
			`db.find(1,(err,row)=>{ const d={q,row}; pages.show(res,'list',d); });`,
			`const d={q:req.query.q||'all'}; pages.show(res,'list',d);`,
		},
		false: {
			// The value arrives here, and the rule does not see it: a finding in Review.
			`const e=req.query; pages.show(res,'list',{...pages.more(), ...e});`,
			`const d={q}; if (!q) return pages.note(d); db.find(() => pages.show(res,'list',d));`,
			`const d={q}; db.find(() => pages.show(res,'list',d)); d.title='x';`,
			`const d={q}; if (q) { const d={q:'x'}; d.q='y'; pages.note(d); } pages.show(res,'list',d);`,
			`let d=req.query; d={...d, title:'x'}; pages.show(res,'list',d);`,
			`pages.show(res,'list',{...pages.more(), ...req.query});`,
			`pages.show(res,'list',{q:'x', ...req.query});`,
			`const d={q}; if (!q) { return pages.note(d); } pages.show(res,'list',d);`,
			`const d={q}; pages.show(res,'list',d); d.q='x';`,
			`let d={}; d={...d, q}; pages.show(res,'list',d);`,
			`let d={}; pages.note(d); d={q}; pages.show(res,'list',d);`,
			`pages.show(res,'list',build(q));`,
			`const d=arrow(q); pages.show(res,'list',d);`,
			`const d={}; d.q=q; pages.show(res,'list',d);`,
			`const d={q:'x'}; if(q) d.q=q; pages.show(res,'list',d);`,
			`const d={q}; d.title='x'; console.log(d); pages.show(res,'list',d);`,
			`const d={q}; if(!d.q) return res.json(d); pages.show(res,'list',d);`,
			`const d={q}; pages.show(res,'list',{...d,title:'x'});`,
			`const d={q}; const e={title:'x',...d}; pages.show(res,'list',e);`,
			`const d={q}; pages.show(res,'list',Object.assign({},d,{title:'x'}));`,
			`let d={}; d={q}; pages.show(res,'list',d);`,
			`const d={q}; if(q.length>5){ return pages.show(res,'empty',d); } pages.show(res,'list',d);`,
			`const u={}; u.q=q; pages.show(res,'user',{user:u});`,
			`{ const d={q:'x'}; pages.show(res,'empty',d); } { const d={q}; pages.show(res,'list',d); }`,
			`pages.show(res,'list',req.query);`,
			`pages.show(res,'list',{...req.query});`,
			`const d={q}; db.find(1,(err,row)=>{ d.row=row; pages.show(res,'list',d); });`,
			// Another line replaces the value, or can.
			`pages.show(res,'list',{q, 'q':'x'});`,
			`pages.show(res,'list',pages.merge(req.body,{q:'x'}));`,
			`pages.show(res,'list',pages.merge(req.body,pages.defaults));`,
			`const b=req.body; b.q='x'; pages.show(res,'user',{user:b});`,
			`req.body.q='x'; pages.show(res,'user',{user:req.body});`,
			`const v=pages.open('list',{q}); return v.put('q','x');`,
			`let t=q; db.each(() => { t='x'; }); pages.show(res,'list',{q:t});`,
			`const d=req.query; pages.fill(d); pages.show(res,'list',{...d});`,
			`pages.show(res,'list',{...req.query, [res.k]:'x'});`,
			`const u={q}; const d={}; d.user=u; db.fill(u); pages.show(res,'user',d);`,
			`const d={q}; pages.fill(d); pages.show(res,'list',{q:d.q});`,
			`pages.show(res,'list',{...pages.more(q)});`,
			`let v; const a=()=>v.put('q','x'); v=pages.open('list').put('q',q); a(); return v;`,
			`const d={}; const a=()=>{ d.q='x'; }; d.q=q; a(); pages.show(res,'list',d);`,
			`let d; const a=()=>{ d.q='x'; }; d={q}; a(); pages.show(res,'list',d);`,
			`pages.show(res,'list',{...req.query, ...pages.more()});`,
			`pages.show(res,'list',{...req.query, q:db.name()});`,
			`const d={q}; pages.show(res,'list',{...d, get q() { return 'x'; }});`,
			`const u={n:q}; db.fill(u); pages.show(res,'list',{...req.query, q:u});`,
			`const e=pages.more(); pages.show(res,'list',{q, ...e});`,
			`pages.show(res,'list',{q, [res.k]:'x'});`,
			`const d={q:'x'}; const later=()=>{ d.q=q; }; pages.show(res,'list',d);`,
			`const d={q}; setTimeout(()=>pages.show(res,'list',d)); d.q='x';`,
			`let d={q}; if (q) d={q:db.name()}; pages.show(res,'list',d);`,
			`const d=build(q); d.q='x'; pages.show(res,'list',d);`,
			`pages.show(res,'list',late(q));`,
			`pages.show(res,'list',two(q));`,
			`const d={q}; const e=d; e.q='x'; pages.show(res,'list',d);`,
			`const d={q}; const e=d; d.q='x'; pages.show(res,'list',e);`,
			`const d={q}; clean(d); pages.show(res,'list',d);`,
			`const d={q}; const k='q'; d[k]='x'; pages.show(res,'list',d);`,
			`const d={q}; [d.q]=['x']; pages.show(res,'list',d);`,
			`const d={q}; ({a:d.q}=other); pages.show(res,'list',d);`,
			`const d={q}; const f=()=>{d.q='x'}; f(); pages.show(res,'list',d);`,
			`const d={q}; Object.defineProperty(d,'q',{value:'x'}); pages.show(res,'list',d);`,
			`const d={q}; for (const k of Object.keys(d)) d[k]='x'; pages.show(res,'list',d);`,
			`const d={q}; for (const k in d) { delete d[k]; } pages.show(res,'list',d);`,
			`const d={q}; with_(()=>pages.show(res,'list',d)); d.q='x';`,
			`const d={user:{q}}; d.user.q='x'; pages.show(res,'user',d);`,
			`const u={q}; u.q='x'; pages.show(res,'user',{user:u});`,
			`const u={q}; const d={user:u}; u.q='x'; pages.show(res,'user',d);`,
			`const u={q}; clean(u); pages.show(res,'user',{user:u});`,
			`pages.show(res,'list',{q, ...defaults});`,
			`const d={q}; const o={q:'x'}; pages.show(res,'list',{...d, ...o});`,
			`const d={q}; pages.show(res,'list',Object.assign({},d,{q:'x'}));`,
			`const d={q}; pages.show(res,'list',{...d,['q']:'x'});`,
			`let d={q}; if(cond) d={q:'x'}; pages.show(res,'list',d);`,
			`let d={q}; d={...d,q:'x'}; pages.show(res,'list',d);`,
			`const d={q}; try { d.q='x'; } finally {} pages.show(res,'list',d);`,
			`const v=pages.open('list').put('q',q); reset(v); res.send(v.html());`,
			`const v=pages.open('list'); v.put('q',q); v.put({q:'x'}); return v.html();`,
			`const v=pages.open('list').put('q',q); const w=v; w.put('q','x'); return v.html();`,
			`const v=pages.open('list').put('q',q); v.put(name,'x'); return v.html();`,
			`const v=pages.open('list').put('q',q); v.vars.q='x'; return v.html();`,
			`const v=pages.open('list').put('q',q); [1].forEach(()=>v.put('q','x')); return v.html();`,
			`return pages.open('list').put('q',q).clear().put('n',1);`,
			`const v=pages.open('list').put('q',q); v.reset(); return v.html();`,
		},
	} {
		for _, body := range bodies {
			_, uses := pageCallTexts(t, map[string]string{"package.json": "{}", "v/list.mst": "<p>{{{ q }}}</p>", "v/user.mst": "<p>{{{ user.q }}}</p>", "v/empty.mst": "<p>none</p>", "app.js": before + body + " });"})
			if got := slices.ContainsFunc(uses, func(u analysis.CandidateUse) bool { return !slices.ContainsFunc(u.Gaps, analysis.NothingToAsk) }); got != asked {
				t.Errorf("%s: asked %v, want %v", body, got, asked)
			}
		}
	}
}

// TestHeldNextToAsked: a value that was set earlier has a record of its own next to the one that the call hands over.
func TestHeldNextToAsked(t *testing.T) {
	_, uses := pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}} {{ n }}</p>",
		"app.js": "const pages = require('made-up');\nexports.run = function (res, a, b) { const v = pages.open(res); v.put('n', b); return v.show('list', { q: a }); };"})
	held := func(u analysis.CandidateUse) bool { return slices.ContainsFunc(u.Gaps, analysis.NothingToAsk) }
	if len(uses) != 2 || recordTexts(uses) != "sure n" || uses[0].ID == uses[1].ID || uses[0].Dependencies[0].Source.Span == uses[1].Dependencies[0].Source.Span {
		t.Errorf("%d records: %+v", len(uses), uses)
	} // Two values that start with the same part of the request: the one that is certain does not take the place of the other.
	_, uses = pageCallTexts(t, map[string]string{"package.json": "{}", "web/list.mst": "<p>{{{ q }}} {{{ rows }}}</p>",
		"app.js": "const pages = require('made-up');\nexports.run = function (res, a) { const rows = { n: a }; pages.fill(rows); return pages.show('list', { q: a, rows }); };"})
	if len(uses) != 2 || held(uses[0]) == held(uses[1]) {
		t.Errorf("one source: %d records: %+v", len(uses), uses)
	}

}

// TestEveryChange puts each way to replace a value together with each way to hand it over. No pair may be asked about.
func TestEveryChange(t *testing.T) {
	changes := []string{"d.q='x'", "d['q']='x'", "d[k]='x'", "delete d.q", "d={q:'x'}", "d={...d,q:'x'}", "Object.assign(d,{q:'x'})", "clean(d)", "pages.clean(d)", "const e=d; e.q='x'", "[d.q]=['x']", "({a:d.q}={a:'x'})", "for (const n in d) d[n]='x'", "[1].forEach(()=>{ d.q='x'; })", "fix(); function fix(){ d.q='x'; }", "d.q&&=''", "d.clear()"}
	maps := []string{"{q}", "{q,name}", "{...pages.more(),q,name}"}
	hands := []string{"d", "{...d}", "{...d,n:1}", "{q:d.q,name}", "Object.assign({},d)"}
	outs := []string{"pages.show(res,'list',%s)", "res.send(pages.show('list',%s))", "const html=await pages.show('list',%s); res.send(html)", "return pages.open('list').fill(%s)", "const v=pages.open('list'); return v.fill(%s)", "db.find(()=>pages.show(res,'list',%s))"}
	var code []string
	add := func(line string) { code = append(code, line) }
	for _, m := range maps {
		for _, hand := range hands {
			for o, out := range outs {
				if o > 0 && hand != hands[0] {
					continue // each change with each hand-over, and with each output
				}
				show := fmt.Sprintf(out, hand)
				for _, change := range changes {
					add("let d=" + m + "; " + change + "; " + show + ";")
				}
				add("let d=" + m + "; for (const i of [1,2]) { " + show + "; d.q='x'; }")
				if hand == "d" { // the control: the same code without a change is asked about
					add("let d=" + m + "; " + show + "; // weak")
				}
			}
		}
	}
	for _, change := range []string{"v.put('q','x')", "v.put({q:'x'})", "v.clear()", "v.vars={}", "v.q='x'", "const w=v; w.put('q','x')", "clean(v)"} {
		add("const v=pages.open('list',{q,name}); " + change + "; return v.html();")
		add("const v=pages.open('list').fill({q,name}); " + change + "; return v.html();")
	}
	add("res.locals.v=pages.open('list',{q,name}); res.locals.v.put('q','x'); return res.locals.v.html();")
	add("const {v}=pages.open('list',{q,name}); v.put('q','x'); return v.html();")
	add("return pages.open('list',{q,name}).put('q','x').html();")
	add("return pages.open('list').fill({q,name}).put('q','x').html();")
	for _, change := range []string{"req.query.q='x'", "delete req.query.q", "req.query=clean(req.query)", "const b=req.query; b.q='x'", "for (const n in req.query) req.query[n]='x'"} {
		for _, out := range []string{"pages.show(res,'list',%s)", "db.find(1,()=>{ pages.show(res,'list',%s); })", "db.find(1).then(function (rows) { pages.show(res,'list',%s); })", "(()=>pages.show(res,'list',%s))()"} {
			add(change + "; " + fmt.Sprintf(out, "req.query") + ";")
			add(change + "; " + fmt.Sprintf(out, "{...req.query,n:1}") + ";")
			add(change + "; " + fmt.Sprintf(out, "{rows:req.query}") + ";")
		}
	}
	add("const b=req.query; b.q='x'; db.find(1,()=>{ pages.show(res,'list',b); });")
	add("db.find(1,()=>{ pages.show(res,'list',req.query); }); // weak")
	// Two calls for one output: the certain one does not bring the held value of the other one back.
	add("res.send(pages.open('list',{q}).put('q','x').put('name',name).html());")
	add("const d={q}; d.q='x'; res.send(pages.show('list',d)+pages.show('list',{name}));")
	app := "const express=require('express'); const pages=require('made-up'); const db=require('./db'); const app=express();\n"
	for i, line := range code {
		start := "const q=req.query.q; const name=req.query.name; const k='q'; "
		if strings.Contains(line, "req.query") {
			start = ""
		}
		app += fmt.Sprintf("app.get('/%d', async (req,res) => { %s%s\n});\n", i, start, line)
	}
	asked := map[int]bool{}
	for _, u := range pageUses(t, map[string]string{"package.json": "{}", "v/list.mst": "<p>{{{ q }}} {{ name }} {{{ rows }}}</p>", "app.js": app}) {
		if u.Kind == "xss_candidate" && shown(u, analysis.TemplateSource) != "" && !slices.ContainsFunc(u.Gaps, analysis.NothingToAsk) && slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return !strings.HasSuffix(d.Source.Text, ".name") }) {
			asked[(u.Sink.Span.StartLine-2)/2] = true
		}
	}
	for i, line := range code {
		if want := strings.HasSuffix(line, "// weak"); asked[i] != want {
			t.Errorf("%s: asked %v, want %v", line, asked[i], want)
		}
	}
}
