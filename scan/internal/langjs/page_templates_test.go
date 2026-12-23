package langjs

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const pageRoute = "const {Router}=require('express');const clean=require('some-cleaner');const r=Router();r.get('/s',(req,res)=>{ res.render('found',{q:req.query.q, c:clean(req.query.c)}); });module.exports=r;"

func pageUses(t *testing.T, files map[string]string) []analysis.CandidateUse {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		writeSource(t, root, name, text)
	}
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	return xssUses(r)
}

func shown(u analysis.CandidateUse, kind string) string {
	var out []string
	for _, e := range u.Context {
		if e.Kind == kind {
			out = append(out, e.Span.File+" "+e.Text)
		}
	}
	return strings.Join(out, "\n")
}

// TestPageSettingsOfAnotherFile: settings in another file never decide what the page does. The
// record stays, and it has the page, whatever the page looks like.
func TestPageSettingsOfAnotherFile(t *testing.T) {
	factory := "const express=require('express');function create(){const app=express();app.set('view engine','ENGINE');app.set('views','./pages');app.use('/x',require('./r'));return app}create().listen(1);"
	for _, page := range []struct{ engine, text string }{
		{"ejs", "<p><%- q %></p>"}, {"ejs", "<p><%= q %></p>"}, {"ejs", "<%- include('part') %>"}, {"ejs", "<% const h='<b>'+q+'</b>' %><%- h %>"},
		{"ejs", "<%- locals.q %>"}, {"ejs", "<% __append('<p>'+q+'</p>') %>"}, {"pug", "p!= q"}, {"pug", "each i in q\n  li!= i.n"}, {"hbs", "{{#each q}}{{{n}}}{{/each}}"},
	} {
		uses := pageUses(t, map[string]string{"app.js": strings.ReplaceAll(factory, "ENGINE", page.engine), "r.js": pageRoute,
			"pages/found." + page.engine: page.text, "pages/part.ejs": "<%- q %>"})
		if len(uses) != 1 || uses[0].Sink.Kind != analysis.TemplateRender || uses[0].XSS.Protection != "unknown" || !strings.Contains(shown(uses[0], analysis.TemplateSource), page.text) {
			t.Errorf("%s %s: %+v", page.engine, page.text, uses)
		}
		if strings.Contains(page.text, "part") && len(uses) == 1 && !strings.Contains(shown(uses[0], analysis.TemplateSource), "part.ejs <%- q %>") {
			t.Error("the included part is not shown")
		}
	}
}

// TestPageSettingsOfAnotherApplication: a page that the scanner reads itself keeps its raw
// finding, whatever another application, a test or a browser script sets up.
func TestPageSettingsOfAnotherApplication(t *testing.T) {
	app := "const express=require('express');const app=express();app.get('/s',(req,res)=>{res.render('found.ejs',{q:req.query.q})});app.listen(1);"
	for name, other := range map[string]map[string]string{
		"another application": {"admin/server.js": "const express=require('express');const a=express();a.set('view engine','ejs');a.set('views','./admin/views');a.listen(2);"},
		"a test":              {"test/render.test.js": "const express=require('express');const app=express();app.set('views','./admin/views');res.render = jest.fn();"},
		"a browser script":    {"public/view.js": "function V(){} V.prototype.render = function(){ return 1 };"},
	} {
		other["app.js"], other["views/found.ejs"], other["admin/views/found.ejs"] = app, "<p><%- q %></p>", "<p><%= q %></p>"
		uses := pageUses(t, other)
		if len(uses) != 1 || uses[0].Sink.Span.File != "views/found.ejs" || uses[0].XSS.Protection != "raw" {
			t.Errorf("%s: %+v", name, uses)
		}
	}
}

// TestPageThatTheSettingsName: the known folder and engine choose the page, and two
// applications that can each mean one give none.
func TestPageThatTheSettingsName(t *testing.T) {
	main := "const express=require('express');const app=express();app.engine('tpl',require('some-engine')());app.set('view engine','tpl');app.set('views','./web');app.use('/x',require('./src/admin/r'));"
	route := strings.ReplaceAll(pageRoute, "./", "../../")
	for name, tt := range map[string]struct {
		files map[string]string
		want  string
	}{
		"the folder of the settings":    {map[string]string{"web/found.tpl": "{{q}}", "src/admin/found.tpl": "{{{q}}}"}, "web/found.tpl"},
		"the engine of the settings":    {map[string]string{"web/found.tpl": "{{q}}", "src/admin/mails/found.html": "{{{q}}}"}, "web/found.tpl"},
		"no page of that engine":        {map[string]string{"src/admin/mails/found.html": "{{{q}}}"}, ""},
		"another application may serve": {map[string]string{"web/found.tpl": "{{q}}", "views/found.tpl": "{{{q}}}"}, ""},
		"one page outside the folder":   {map[string]string{"other/found.tpl": "{{q}}"}, "other/found.tpl"},
	} {
		tt.files["app.js"], tt.files["src/admin/r.js"] = main, route
		uses := pageUses(t, tt.files)
		if len(uses) != 1 {
			t.Errorf("%s: %+v", name, uses)
			continue
		}
		if got := shown(uses[0], analysis.TemplateSource); tt.want == "" && got != "" || !strings.HasPrefix(got, tt.want) {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// TestReplacedRenderCall: code that replaces the render function of the response is shown.
func TestReplacedRenderCall(t *testing.T) {
	uses := pageUses(t, map[string]string{"r.js": pageRoute, "pages/found.ejs": "<p><%- q %></p>",
		"app.js": "const express=require('express');function create(){const app=express();app.set('view engine','ejs');app.set('views','./pages');app.use('/x',require('./r'));app.use((req,res,next)=>{const old=res.render;res.render=(n,l)=>old.call(res,n,safe(l));next();});return app}create().listen(1);"})
	if len(uses) != 1 || !strings.Contains(shown(uses[0], analysis.TemplateSetting), "const old=res.render") {
		t.Errorf("%d records, settings %q", len(uses), shown(uses[0], analysis.TemplateSetting))
	}
}

// TestPageOfAnUnreadEngine: the record has the page, its layout, the helper that it calls,
// the settings, and the import of a package function that a value passes.
func TestPageOfAnUnreadEngine(t *testing.T) {
	files := map[string]string{
		"app.js": "const express=require('express');const {engine}=require('some-engine');const helpers=require('./help');const app=express();app.engine('tpl',engine({defaultLayout:'main',helpers}));app.set('view engine','tpl');app.use('/x',require('./r'));",
		"r.js":   pageRoute, "help.js": "module.exports.helpers={ loud(v){ return mark('<b>'+v+'</b>') }, unused(v){ return v } };",
		"views/found.tpl": "{{loud q}}", "views/layouts/main.tpl": "<html>{{{body}}}</html>",
	}
	uses := pageUses(t, files)
	if len(uses) != 1 {
		t.Fatalf("%+v", uses)
	}
	for kind, want := range map[string]string{analysis.TemplateSource: "views/layouts/main.tpl", analysis.TemplateSetting: "defaultLayout", "helper_definition": "help.js loud(v)",
		"package_import": "some-cleaner", "render_binding": "r.js res.render("} {
		if got := shown(uses[0], kind); !strings.Contains(got, want) || strings.Contains(got, "unused") {
			t.Errorf("%s: %q", kind, got)
		}
	}
	files["r.js"] = strings.ReplaceAll(pageRoute, "q:req.query.q", "q:req.query.q, loud:1")
	if got := shown(pageUses(t, files)[0], "helper_definition"); strings.Contains(got, "loud") {
		t.Errorf("a helper is shown for a name that the call hands over: %s", got)
	}
	files["r.js"] = pageRoute
	files["other.js"] = "exports.filters={ loud(v){ return escape(v) } };"
	if got := shown(pageUses(t, files)[0], "helper_definition"); strings.Contains(got, "loud") {
		t.Errorf("one of two helpers of the name is shown: %s", got)
	}
	files["views/old/found.tpl"] = "{{q}}"
	if got := shown(pageUses(t, files)[0], analysis.TemplateSource); got != "" {
		t.Errorf("one of two pages of the name is shown: %s", got)
	}
}
