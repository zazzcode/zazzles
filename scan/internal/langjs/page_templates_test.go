package langjs

import (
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

// TestPageSettingsOfTheMainFile: the routes are in one file and the settings in another.
func TestPageSettingsOfTheMainFile(t *testing.T) {
	main := "const express=require('express');const app=express();app.set('view engine','ejs');app.set('views','./pages');app.use('/x',require('./r'));"
	raw := map[string]string{"app.js": main, "r.js": pageRoute, "pages/found.ejs": "<p><%- q %></p>\n<b><%= c %></b>"}
	uses := pageUses(t, raw)
	if !slices.ContainsFunc(uses, func(u analysis.CandidateUse) bool {
		return u.Sink.Span.File == "pages/found.ejs" && u.Sink.Span.StartLine == 1 && u.XSS.Protection == "raw"
	}) {
		t.Errorf("the raw output of the page is not found: %+v", uses)
	}
	setup := "const express=require('express');const app=express();app.set('view engine','ejs');app.set('views','./pages');module.exports=app;"
	mount := "const express=require('express');const app=express();app.use('/x',require('./r'));require('./setup').use(app);"
	for name, tt := range map[string]struct {
		files map[string]string
		read  bool
	}{
		"the only file that sets up pages": {map[string]string{"app.js": mount, "setup.js": setup}, true},
		"two files set up pages":           {map[string]string{"app.js": mount, "setup.js": setup, "admin.js": strings.ReplaceAll(setup, "'ejs'", "'pug'")}, false},
		"the render call is replaced":      {map[string]string{"app.js": main + "app.use((req,res,next)=>{const old=res.render;res.render=(n,l)=>old.call(res,n,safe(l));next();});"}, false},
	} {
		tt.files["r.js"], tt.files["pages/found.ejs"] = raw["r.js"], raw["pages/found.ejs"]
		uses := pageUses(t, tt.files)
		if tt.read {
			if len(uses) != 2 || uses[0].Sink.Span.File != "pages/found.ejs" {
				t.Errorf("%s: %+v", name, uses)
			}
			continue
		}
		if len(uses) != 1 || uses[0].Sink.Kind != analysis.TemplateRender || uses[0].XSS.Protection != "unknown" || !strings.Contains(shown(uses[0], analysis.TemplateSource), "<%- q %>") {
			t.Errorf("%s: %+v", name, uses)
		}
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
	files["other.js"] = "exports.filters={ loud(v){ return escape(v) } };"
	if got := shown(pageUses(t, files)[0], "helper_definition"); strings.Contains(got, "loud") {
		t.Errorf("one of two helpers of the name is shown: %s", got)
	}
	files["views/old/found.tpl"] = "{{q}}"
	if got := shown(pageUses(t, files)[0], analysis.TemplateSource); got != "" {
		t.Errorf("one of two pages of the name is shown: %s", got)
	}
}
