package langjs

import (
	"fmt"
	"slices"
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

// TestPageNameFitsOneFile: settings can belong to another application, so they never choose
// between two pages, and a layout counts only in the folder of the page.
func TestPageNameFitsOneFile(t *testing.T) {
	class := "import express from 'express';import r from './r.js';export class App { constructor(){ this.app=express(); this.app.set('views','./src/pages'); this.app.use('/x',r); } }"
	other := "const express=require('express');const a=express();a.engine('tpl',require('some-engine')({defaultLayout:'office'}));a.set('view engine','tpl');a.set('views','./admin/views');a.listen(2);"
	for name, tt := range map[string]struct{ files, want string }{
		"one page":         {"src/pages/found.tpl", "src/pages/found.tpl"},
		"two folders":      {"src/pages/found.tpl admin/views/found.tpl", ""},
		"two engines":      {"src/pages/found.html admin/views/found.tpl", ""},
		"a layout of both": {"src/pages/found.tpl admin/views/layouts/office.tpl", "src/pages/found.tpl"},
		"its own layout":   {"src/pages/found.tpl src/pages/layouts/office.tpl", "src/pages/found.tpl src/pages/layouts/office.tpl"},
	} {
		files := map[string]string{"app.js": class, "r.js": pageRoute, "admin/server.js": other}
		for _, f := range strings.Fields(tt.files) {
			files[f] = "{{q}}"
		}
		uses := pageUses(t, files)
		var got []string
		for _, u := range uses {
			for _, e := range u.Context {
				if e.Kind == analysis.TemplateSource {
					got = append(got, e.Span.File)
				}
			}
		}
		if len(uses) != 1 || strings.Join(got, " ") != tt.want {
			t.Errorf("%s: %d records, pages %v", name, len(uses), got)
		}
	}
}

// TestPageOfTheSettingsOfTheRoute: the folder that the settings of the route itself give decides,
// as it does for a page that the scanner reads.
func TestPageOfTheSettingsOfTheRoute(t *testing.T) {
	app := "const express=require('express');const app=express();app.engine('tpl',require('some-engine')());app.set('view engine','tpl');app.set('views','./views');app.use('/x',require('./r'));"
	uses := pageUses(t, map[string]string{"app.js": app, "r.js": pageRoute, "views/found.tpl": "{{q}}", "mails/found.tpl": "{{{q}}}"})
	if len(uses) != 1 || !strings.HasPrefix(shown(uses[0], analysis.TemplateSource), "views/found.tpl") {
		t.Errorf("%d records, page %q", len(uses), shown(uses[0], analysis.TemplateSource))
	}
}

// TestPageFolderOfTheFile: each way to write a folder from the file with the settings.
func TestPageFolderOfTheFile(t *testing.T) {
	for setting, want := range map[string]string{"__dirname+'/pages'": "web/pages/found.tpl {{q}}", "`${__dirname}/pages`": "web/pages/found.tpl {{q}}", "path.join(__dirname,'pages')": "web/pages/found.tpl {{q}}", "process.env.PAGES": "", "base+'/pages'": ""} {
		uses := pageUses(t, map[string]string{"web/app.js": "const express=require('express');const path=require('path');const app=express();app.set('view engine','tpl');app.set('views'," + setting + ");app.use('/x',require('./r'));app.listen(1);",
			"web/r.js": pageRoute, "web/pages/found.tpl": "{{q}}", "web/pages/a/found.tpl": "{{q}}", "web/found.tpl": "{{{q}}}"})
		if len(uses) != 1 || shown(uses[0], analysis.TemplateSource) != want {
			t.Errorf("%s: %d records, %q", setting, len(uses), shown(uses[0], analysis.TemplateSource))
		}
	}
}

// TestPageFolderOfAnotherDirname: a name of the project is not the folder of the file.
func TestPageFolderOfAnotherDirname(t *testing.T) {
	for _, setting := range []string{"__dirname+'/pages'", "`${__dirname}/pages`", "path.join(__dirname,'pages')"} {
		uses := pageUses(t, map[string]string{"web/app.js": "const express=require('express');const path=require('path');const __dirname=process.env.HOME;const app=express();app.set('view engine','tpl');app.set('views'," + setting + ");app.use('/x',require('./r'));app.listen(1);",
			"web/r.js": pageRoute, "web/pages/found.tpl": "{{q}}", "mails/found.tpl": "{{{q}}}"})
		for _, u := range uses {
			if got := shown(u, analysis.TemplateSource); got != "" {
				t.Errorf("%s: %q", setting, got)
			}
		}
	}
}

// TestJoinedRelativePageFolder: a joined path without the folder of the file starts where the
// application is started, as a relative text does.
func TestJoinedRelativePageFolder(t *testing.T) {
	app := "const express=require('express');const path=require('path');const app=express();app.set('view engine','tpl');app.set('views',path.join('views'));app.use('/x',require('./r'));app.listen(1);"
	uses := pageUses(t, map[string]string{"server/package.json": "{}", "server/app.js": app, "server/r.js": pageRoute, "server/views/found.tpl": "{{q}}", "server/mails/found.tpl": "{{{q}}}", "views/found.tpl": "{{{q}}}"})
	if len(uses) != 1 || shown(uses[0], analysis.TemplateSource) != "server/views/found.tpl {{q}}" {
		t.Errorf("%+v", uses)
	}
}

// TestPageFolderOfTwoApplications: a folder can belong to another application object of the
// file. A router beside the application changes nothing.
func TestPageFolderOfTwoApplications(t *testing.T) {
	for name, tt := range map[string]struct{ second, want string }{
		"an application":         {"const admin=express();admin.set('views',path.join(__dirname,'admin'));app.use('/admin',admin);", ""},
		"a router":               {"const admin=express.Router();app.set('views',path.join(__dirname,'admin'));app.use('/admin',admin);", "admin/found.tpl {{q}}"},
		"a router by its import": {"const {Router:R}=require('express');const admin=R();app.set('views',path.join(__dirname,'admin'));app.use('/admin',admin);", "admin/found.tpl {{q}}"},
	} {
		uses := pageUses(t, map[string]string{"app.js": "const express=require('express');const path=require('path');const app=express();app.set('view engine','tpl');" + tt.second + "app.get('/s',(req,res)=>{res.render('found',{q:req.query.q})});app.listen(1);",
			"views/found.tpl": "{{{q}}}", "admin/found.tpl": "{{q}}"})
		got := ""
		for _, u := range uses {
			got += shown(u, analysis.TemplateSource)
		}
		if got != tt.want {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// TestPageFolderOfTheEngine: an engine that gets the application uses the folder of that call.
// When it can not be read, the name has to fit one file. Other calls change nothing.
func TestPageFolderOfTheEngine(t *testing.T) {
	for name, tt := range map[string]struct{ setup, other, pages, want string }{
		"beside the default folder":    {"engine.configure('pages',{express:app});", "", "views pages", "pages"},
		"a set folder is not used":     {"engine.configure('pages',{express:app});app.set('views',__dirname+'/views');", "", "views pages", "pages"},
		"two set folders do not count": {"engine.configure('pages',{express:app});app.set('views','a');app.set('views','b');", "", "views pages", "pages"},
		"from the folder of the file":  {"configure(__dirname+'/pages',{'express':app});", "", "views pages", "pages"},
		"the folder has no such page":  {"engine.configure('pages',{express:app});", "", "views", ""},
		"the folder of the setting":    {"app.set('views','./pages');engine.configure(app.get('views'),{express:app});", "", "views pages", "pages"},
		"a computed folder":            {"engine.configure(process.env.PAGES,{express:app});", "", "views pages", ""},
		"a computed folder, one page":  {"engine.configure(process.env.PAGES,{express:app});", "", "pages", "pages"},
		"an environment":               {"new engine.Environment(loader).express(app);", "", "views pages", ""},
		"an application in a field":    {"engine.configure('pages',{express:this.app});", "", "views pages", "pages"},
		"two engines":                  {"engine.configure('pages',{express:app});engine.configure('views',{express:app});", "", "views pages", ""},
		"in another file":              {"", "module.exports=(app)=>{require('some-engine').configure('pages',{express:app})};", "views pages", ""},
		"another call":                 {"logger.configure({appenders:{}});", "// engine.configure('pages',{express:app})", "views pages", "views"},
		"the package itself":           {"wrap({express:express});tool.express(express);", "", "views pages", "views"},
	} {
		files := map[string]string{"app.js": "const express=require('express');const engine=require('some-engine');const app=express();app.set('view engine','tpl');" + tt.setup + "app.use('/x',require('./r'));app.listen(1);", "r.js": pageRoute, "setup.js": tt.other}
		for _, dir := range strings.Fields(tt.pages) {
			files[dir+"/found.tpl"] = "{{q}}"
		}
		got := ""
		for _, u := range pageUses(t, files) {
			got += shown(u, analysis.TemplateSource)
		}
		if tt.want != "" {
			tt.want += "/found.tpl {{q}}"
		}
		if got != tt.want {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// TestPageOfARouteMountedByATest: a test that mounts a route of the application has its own
// folder, and it does not take the one of the application away.
func TestPageOfARouteMountedByATest(t *testing.T) {
	app := "const express=require('express');const app=express();app.set('view engine','tpl');app.set('views',__dirname+'/views');app.use('/x',require('R'));app.listen(1);"
	var got []string
	for _, u := range pageUses(t, map[string]string{"app.js": strings.Replace(app, "'R'", "'./r'", 1), "test/server.js": strings.Replace(app, "'R'", "'../r'", 1), "r.js": pageRoute,
		"views/found.tpl": "{{q}}", "test/views/found.tpl": "{{{q}}}"}) {
		got = append(got, shown(u, analysis.TemplateSource))
	}
	slices.Sort(got)
	if want := []string{"test/views/found.tpl {{{q}}}", "views/found.tpl {{q}}"}; !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
}

// TestPageFoldersOfTwoPackages: the settings count in the package of the file with the settings
// and in the one of the route.
func TestPageFoldersOfTwoPackages(t *testing.T) {
	app := "const express=require('express');const app=express();app.set('view engine','tpl');SETapp.use('/x',require('./lib/r'));app.listen(1);"
	for name, tt := range map[string]struct{ set, inner, want string }{
		"one folder":                 {"app.set('views',__dirname+'/a');", "", "a/found.tpl {{q}}"},
		"two of the application":     {"app.set('views',__dirname+'/a');app.set('views',__dirname+'/b');", "", ""},
		"one in the route's package": {"app.set('views',__dirname+'/a');", "const express=require('express');const i=express();i.set('views','./b');module.exports=i;", ""},
	} {
		files := map[string]string{"package.json": "{}", "app.js": strings.Replace(app, "SET", tt.set, 1), "lib/package.json": "{}", "lib/r.js": pageRoute, "a/found.tpl": "{{q}}", "b/found.tpl": "{{{q}}}"}
		if tt.inner != "" {
			files["lib/inner.js"] = tt.inner
		}
		got := ""
		for _, u := range pageUses(t, files) {
			got += shown(u, analysis.TemplateSource)
		}
		if got != tt.want {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// TestSecondPageFolder: an application inside another one has a folder of its own, so none is
// established, and the name has to fit one file.
func TestSecondPageFolder(t *testing.T) {
	app := "const express=require('express');const app=express();app.set('view engine','tpl');SETapp.use('/x',require('./r'));app.listen(1);"
	inner := "const express=require('express');module.exports=()=>{const a=express();a.set('views','./views/admin');return a};"
	for name, tt := range map[string]struct{ set, inner, pages, want string }{
		"one folder":            {"app.set('views','./views');", "", "views/found.tpl views/admin/found.tpl", "views/found.tpl"},
		"two folders":           {"app.set('views','./views');", inner, "views/found.tpl views/admin/found.tpl", ""},
		"the default and one":   {"", inner, "views/found.tpl views/admin/found.tpl", ""},
		"two folders, one page": {"app.set('views','./views');", inner, "views/admin/found.tpl", "views/admin/found.tpl"},
	} {
		files := map[string]string{"app.js": strings.Replace(app, "SET", tt.set, 1), "r.js": pageRoute, "admin/app.js": tt.inner}
		for _, f := range strings.Fields(tt.pages) {
			files[f] = "{{q}}"
		}
		got := ""
		for _, u := range pageUses(t, files) {
			got += shown(u, analysis.TemplateSource)
		}
		if got != strings.TrimSpace(tt.want+" {{q}}") && (tt.want != "" || got != "") {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// TestRelativePageFolder: a relative folder belongs to the package of the application or to a
// folder below it; two of them, or none with the page, show nothing.
func TestRelativePageFolder(t *testing.T) {
	app := "const express=require('express');const app=express();app.set('view engine','tpl');app.set('views','./pages');app.use('/x',require('./r'));app.listen(1);"
	for name, tt := range map[string]struct{ files, want string }{
		"another application":  {"server/package.json server/pages/found.tpl server/mails/found.tpl pages/found.tpl", "server/pages/found.tpl"},
		"the package":          {"package.json pages/found.tpl mails/found.tpl", "pages/found.tpl"},
		"beside the file":      {"package.json server/pages/found.tpl mails/found.tpl", "server/pages/found.tpl"},
		"two":                  {"package.json server/pages/found.tpl pages/found.tpl", ""},
		"only in another one":  {"package.json mails/found.tpl", ""},
		"deeper in the folder": {"package.json pages/found.tpl pages/a/found.tpl", "pages/found.tpl"},
	} {
		files := map[string]string{"server/app.js": app, "server/r.js": pageRoute}
		for _, f := range strings.Fields(tt.files) {
			files[f] = "{}"
			if !strings.HasSuffix(f, "json") {
				files[f] = "{{q}}"
			}
		}
		got := ""
		for _, u := range pageUses(t, files) {
			got += shown(u, analysis.TemplateSource)
		}
		if got != strings.TrimSpace(tt.want+" {{q}}") && (tt.want != "" || got != "") {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// TestDefaultPageFolder: an application without a setting for the folder has it beside its package file.
func TestDefaultPageFolder(t *testing.T) {
	app := "const express=require('express');const app=express();app.set('view engine','tpl');app.use('/x',require('./r'));app.listen(1);"
	uses := pageUses(t, map[string]string{"shop/package.json": "{}", "shop/app.js": app, "shop/r.js": pageRoute, "shop/views/found.tpl": "{{q}}", "shop/mails/found.tpl": "{{{q}}}"})
	if len(uses) != 1 || !strings.HasPrefix(shown(uses[0], analysis.TemplateSource), "shop/views/found.tpl") {
		t.Errorf("%d records, page %q", len(uses), shown(uses[0], analysis.TemplateSource))
	}
}

// TestNoRecordWithoutThePage: an engine without a reader gives a record only with its page.
func TestNoRecordWithoutThePage(t *testing.T) {
	uses := pageUses(t, map[string]string{"app.js": "const express=require('express');const app=express();app.get('/s',(req,res)=>{ res.render('found.html',{q:req.query.q}) });", "views/found.html": "{{q}}", "mails/found.html": "{{q|raw}}"})
	if len(uses) != 0 {
		t.Errorf("%+v", uses)
	}
}

// TestSettingsInsideWrappers: a function around the settings, and words that mean something
// else, neither hide a setting nor cut one.
func TestSettingsInsideWrappers(t *testing.T) {
	filler := strings.Repeat("console.log('x');", 400)
	setup := "const express=require('express');const app=express();app.engine('tpl',require('some-engine')({noEscape:true}));app.use('/x',require('./r'));app.listen(1);"
	for name, text := range map[string]string{
		"called function": "(async()=>{" + setup + filler + "})();",
		"callback":        "start(()=>{" + setup + filler + "});",
		"long options":    strings.Replace(setup, "{noEscape:true}", "{noEscape:true,mark(v){return v},helpers:{a(){"+filler+"}}}", 1),
		"other words":     setup + strings.Repeat("db('posts').increment('views',1);", 20) + "start(/* the autoescape of old */1);chart.configure({a:'" + strings.Repeat("a", maxSettingSource) + "'});",
	} {
		uses := pageUses(t, map[string]string{"app.js": text, "r.js": pageRoute, "views/found.tpl": "{{q}}"})
		if len(uses) == 0 {
			t.Errorf("%s: no record", name)
			continue
		}
		u := uses[0]
		if got := shown(u, analysis.TemplateSetting); !strings.Contains(got, "noEscape:true") || strings.Contains(got, "increment") || strings.Contains(got, "old") || name == "long options" && !strings.Contains(got, "mark(v)") || slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.PageSetupCut }) {
			t.Errorf("%s: %.200q %+v", name, got, u.Gaps)
		}
	}
}

// TestPageNearTheRoute: the file near the route is no better guess than the other one.
func TestPageNearTheRoute(t *testing.T) {
	uses := pageUses(t, map[string]string{"app.js": "const express=require('express');function create(){const app=express();app.use('/x',require('./src/r'));return app}create().listen(1);",
		"src/r.js": pageRoute, "src/mails/found.tpl": "{{{q}}}", "views/found.tpl": "{{q}}"})
	if len(uses) != 1 || shown(uses[0], analysis.TemplateSource) != "" {
		t.Errorf("%d records, page %q", len(uses), shown(uses[0], analysis.TemplateSource))
	}
}

// TestPageSetupOfTestsAndLimits: what a test sets up is not shown, unless the application is in
// such a folder itself, and a record says when a limit cut the setup.
func TestPageSetupOfTestsAndLimits(t *testing.T) {
	app := "const express=require('express');function create(){const app=express();app.engine('tpl',require('some-engine')({noEscape:true}));app.use('/x',require('./r'));return app}create().listen(1);"
	helper := "const h=require('some-engine');h.registerHelper('loud',(v)=>new h.SafeString('<b>'+v+'</b>'));h.configure('x',{autoescape:false});"
	files := map[string]string{"app.js": app, "r.js": pageRoute, "views/found.tpl": "{{loud q}}", "test/h.test.js": helper}
	u := pageUses(t, files)[0]
	if got := shown(u, "helper_definition") + shown(u, analysis.TemplateSetting); strings.Contains(got, "h.test.js") || !strings.Contains(got, "noEscape") {
		t.Errorf("the setup of a test: %s", got)
	}
	inside := map[string]string{}
	for name, text := range files {
		inside["test/shop/"+name] = text
	}
	u = pageUses(t, inside)[0]
	if got := shown(u, "helper_definition") + shown(u, analysis.TemplateSetting); !strings.Contains(got, "noEscape") || !strings.Contains(got, "loud") {
		t.Errorf("an application under a folder of that name: %s", got)
	}
	cut := func(u analysis.CandidateUse) bool {
		return slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.PageSetupCut })
	}
	if cut(u) {
		t.Error("nothing was cut")
	}
	files["many.js"] = strings.Repeat("require('some-engine').configure('x',{autoescape:true});", maxTemplateSettings)
	if !cut(pageUses(t, files)[0]) {
		t.Error("too many settings")
	}
	files["many.js"] = "require('some-engine').configure('x',{ autoescape:true, a:'" + strings.Repeat("a", maxSettingSource) + "' });"
	if !cut(pageUses(t, files)[0]) {
		t.Error("a long setting")
	}
	files["many.js"], files["views/found.tpl"] = "exports.helpers={", "{{q}}"
	for i := range maxPageHelpers + 1 {
		files["many.js"] += fmt.Sprintf("h%d(v){return v},", i)
		files["views/found.tpl"] += fmt.Sprintf("{{h%d q}}", i)
	}
	files["many.js"] += "};"
	if !cut(pageUses(t, files)[0]) {
		t.Error("too many helpers")
	}
}

// TestPageOfAnEngineWithoutAReader: a page in the known folder whose engine the scanner does not
// read gives a record with the page.
func TestPageOfAnEngineWithoutAReader(t *testing.T) {
	uses := pageUses(t, map[string]string{"app.js": "const express=require('express');const app=express();app.get('/s',(req,res)=>{ res.render('found.html',{q:req.query.q}) });", "views/found.html": "<p>{{q|raw}}</p>"})
	if len(uses) != 1 || !strings.Contains(shown(uses[0], analysis.TemplateSource), "q|raw") {
		t.Errorf("%+v", uses)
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
	files["views/old/found.tpl"] = "{{q}}" // the default folder has the other one
	if got := shown(pageUses(t, files)[0], analysis.TemplateSource); !strings.Contains(got, "views/found.tpl") || strings.Contains(got, "old") {
		t.Errorf("a longer name in the same folder: %s", got)
	}
	files["mails/found.tpl"], files["app.js"] = "{{q}}", strings.ReplaceAll(files["app.js"], "app.set('view engine','tpl');", "")
	if got := shown(pageUses(t, files)[0], analysis.TemplateSource); got != "" {
		t.Errorf("one of two pages of the name is shown: %s", got)
	}
}
