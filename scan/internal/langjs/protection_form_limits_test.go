package langjs

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// limitPin is one statement of a row's limit and the fixture that shows it.
// holds reports whether the scanner still behaves as the sentence says.
type limitPin struct {
	row, phrase string
	files       map[string]string
	entry       string
	holds       func(r *analysis.AnalysisReport) bool
}

func expressApp(handler string) map[string]string {
	return map[string]string{"app.js": formPrelude + "const fs=require('fs');const path=require('path');const he=require('he');const BASE='/srv/files';" + handler}
}

func route(body string) map[string]string {
	return expressApp("app.get('/a',(req,res)=>{" + body + "});")
}

func allXSSProtected(r *analysis.AnalysisReport) bool {
	uses := xssUses(r)
	return len(uses) > 0 && !slices.ContainsFunc(uses, func(u analysis.CandidateUse) bool { return !protectedXSS(u) })
}

func xssIn(context string) func(*analysis.AnalysisReport) bool {
	return func(r *analysis.AnalysisReport) bool {
		uses := xssUses(r)
		return allXSSProtected(r) && uses[0].XSS.OutputContext == context
	}
}

func hasGuard(kind string) func(*analysis.AnalysisReport) bool {
	return func(r *analysis.AnalysisReport) bool { return slices.Contains(pathGuardKinds(r), kind) }
}

func lacksGuard(kind string) func(*analysis.AnalysisReport) bool {
	return func(r *analysis.AnalysisReport) bool { return !slices.Contains(pathGuardKinds(r), kind) }
}

func noRedirectRecord(r *analysis.AnalysisReport) bool {
	return len(usesOf(r, "open_redirect_candidate", "")) == 0
}

func nextRoute(line string) map[string]string {
	return map[string]string{
		"package.json":  `{"dependencies":{"next":"15.2.2","react":"19.2.0"}}`,
		"tsconfig.json": `{"compilerOptions":{"paths":{"@/*":["./*"]}}}`,
		"app/api/up/route.ts": "import { writeFile } from 'fs/promises';\nimport { join } from 'path';\nexport async function POST(request: Request) {\n  const form = await request.formData();\n  const file = form.get('f') as File;\n  " +
			line + "\n}\n",
	}
}

func viewApp(engine, view string) map[string]string {
	return map[string]string{
		"app.js":               formPrelude + "app.set('view engine','" + engine + "');app.get('/x',(req,res)=>{res.render('page',{value:req.query.q})});",
		"views/page." + engine: view,
	}
}

const jsonEscape = `JSON.stringify(req.query.q).replace(/</g,'\\u003c')`

// TestProtectionFormLimits pins each "also accepted" and "not recognized"
// statement of a limit, so a recognizer change forces the sentence to change.
func TestProtectionFormLimits(t *testing.T) {
	sendParam := func(body string) map[string]string {
		return expressApp("app.get('/f/:name',(req,res)=>{" + body + "});")
	}
	pins := []limitPin{
		{row: "xss.js.json-script-escape", phrase: "single or double quotes", files: route("res.send(`<script>var d='${" + jsonEscape + "}'</script>`)"), holds: allXSSProtected},
		{row: "xss.js.json-script-escape", phrase: "JSON.parse('…')", files: route("res.send(`<script>var d=JSON.parse('${" + jsonEscape + "}')</script>`)"), holds: allXSSProtected},
		{row: "xss.js.json-script-escape", phrase: "template literal", files: route("const d=" + jsonEscape + ";res.send('<script>var d=`'+d+'`</script>')"), holds: allXSSProtected},
		{row: "xss.js.json-script-escape", phrase: "single-backslash", files: route("res.send(`<script>var d=${JSON.stringify(req.query.q).replace(/</g,'" + `\` + "u003c')}</script>`)"), holds: allXSSProtected},
		{row: "xss.js.json-script-escape", phrase: "y (sticky) flag", files: route("res.send(`<script>var d=${JSON.stringify(req.query.q).replace(/</gy,'\\\\u003c')}</script>`)"), holds: allXSSProtected},
		{row: "xss.js.json-script-escape", phrase: ".slice(1, -1)", files: route("res.send(`<script>var d=${JSON.stringify(req.query.q).slice(1,-1).replace(/</g,'\\\\u003c')}</script>`)"), holds: allXSSProtected},
		{row: "xss.js.allowlist-replace", phrase: "y (sticky) flag", files: route("res.send(`<p>${req.query.q.replace(/[^\\w-]/gy,'')}</p>`)"), holds: allXSSProtected},
		{row: "xss.js.delete-angles", phrase: "y (sticky) flag", files: route("res.send(`<p>${req.query.q.replace(/</gy,'')}</p>`)"), holds: allXSSProtected},
		{row: "xss.js.he-encode", phrase: "member chain", files: map[string]string{"app.js": formPrelude + "const {encode}=require('he');app.get('/a',(req,res)=>{res.send(`<p>${encode.bind(null)(req.query.q)}</p>`)});"}, holds: allXSSProtected},
		{row: "xss.js.he-encode", phrase: "`he.encodeHTML`", files: route("res.send(`<p>${he.encodeHTML(req.query.q)}</p>`)"), holds: allXSSProtected},
		{row: "xss.js.he-encode", phrase: "`he.escape`", files: route("res.send(`<p>${he.escape(req.query.q)}</p>`)"), holds: func(r *analysis.AnalysisReport) bool { return !allXSSProtected(r) }},
		{row: "xss.js.he-encode", phrase: "`<object data>`", files: route("res.send(`<object data=\"${he.encode(req.query.q)}\"></object>`)"), holds: xssIn("html_attribute")},
		{row: "xss.js.he-encode", phrase: "SVG `xlink:href`", files: route("res.send(`<svg><a xlink:href=\"${he.encode(req.query.q)}\">x</a></svg>`)"), holds: xssIn("html_attribute")},
		{row: "xss.js.he-encode", phrase: "`<animate values>`", files: route("res.send(`<svg><animate attributeName=\"href\" values=\"${he.encode(req.query.q)}\"/></svg>`)"), holds: xssIn("html_attribute")},
		{row: "xss.js.he-encode", phrase: "`<meta content>`", files: route("res.send(`<meta http-equiv=\"refresh\" content=\"${he.encode(req.query.q)}\">`)"), holds: xssIn("html_attribute")},
		{row: "xss.js.dompurify", phrase: "inside an attribute or other position", files: map[string]string{"browser.js": "import DOMPurify from 'dompurify';document.body.innerHTML=`<input value=\"${DOMPurify.sanitize(location.hash)}\">`"}, holds: xssIn("html_text")},
		{row: "xss.js.sanitize-html", phrase: "a version range", files: map[string]string{"app.js": formPrelude + "const sanitizeHtml=require('sanitize-html');app.get('/a',(req,res)=>{res.send(`<p>${sanitizeHtml(req.query.q)}</p>`)});", "package.json": `{"dependencies":{"express":"4.18.2","sanitize-html":"^1.4.2"}}`}, holds: allXSSProtected},
		{row: "xss.js.ejs-escaped-output", phrase: "`app.engine('html', require('ejs').renderFile)`", files: map[string]string{"app.js": formPrelude + "app.engine('html',require('ejs').renderFile);app.set('view engine','html');app.get('/x',(req,res)=>{res.render('page',{value:req.query.q})});", "views/page.html": "<p><%= value %></p>"}, entry: "app.js", holds: func(r *analysis.AnalysisReport) bool { return !allXSSProtected(r) }},
		{row: "xss.js.handlebars-escaped-output", phrase: "`app.engine('handlebars', engine())`", files: map[string]string{"app.js": formPrelude + "const {engine}=require('express-handlebars');app.engine('handlebars',engine());app.set('view engine','handlebars');app.get('/x',(req,res)=>{res.render('page',{value:req.query.q})});", "views/page.handlebars": "<p>{{value}}</p>"}, entry: "app.js", holds: func(r *analysis.AnalysisReport) bool { return !allXSSProtected(r) }},
		{row: "xss.js.handlebars-escaped-output", phrase: "`app.engine('hbs', engine())`", files: map[string]string{"app.js": formPrelude + "const {engine}=require('express-handlebars');app.engine('hbs',engine());app.set('view engine','hbs');app.get('/x',(req,res)=>{res.render('page',{value:req.query.q})});", "views/page.hbs": "<p>{{value}}</p>"}, entry: "app.js", holds: func(r *analysis.AnalysisReport) bool { return !allXSSProtected(r) }},
		{row: "xss.js.react-text-child", phrase: "a child of `<script>` or `<style>`", files: map[string]string{"browser.jsx": "import React from 'react';const value=location.hash;const V=()=> <script>{value}</script>"}, holds: xssIn("html_text")},
		{row: "xss.js.react-text-child", phrase: "a child of `<script>` or `<style>`", files: map[string]string{"browser.jsx": "import React from 'react';const value=location.hash;const V=()=> <style>{value}</style>"}, holds: xssIn("html_text")},
		{row: "xss.js.dompurify", phrase: "does not read the dompurify version", files: map[string]string{"browser.js": "import DOMPurify from 'dompurify';document.body.innerHTML=DOMPurify.sanitize(location.hash)", "package.json": `{"dependencies":{"dompurify":"2.0.0"}}`}, holds: allXSSProtected},
		{row: "path.js.allowlist", phrase: "does not read the entries", files: expressApp("const ALLOWED=['../secret'];app.get('/a',(req,res)=>{const name=req.query.name;if(!ALLOWED.includes(name))return res.end();res.send(fs.readFileSync(path.join(BASE,name)))});"), holds: hasGuard(analysis.PathGuardAllowlist)},
		{row: "path.js.allowlist", phrase: "`ALLOWED.indexOf(name) === -1`", files: expressApp("const ALLOWED=['a.txt'];app.get('/a',(req,res)=>{const name=req.query.name;if(ALLOWED.indexOf(name)===-1)return res.end();res.send(fs.readFileSync(path.join(BASE,name)))});"), holds: hasGuard(analysis.PathGuardInverted)},
		{row: "path.js.prefix_boundary", phrase: "`startsWith('/')`", files: route("const p=path.resolve(BASE,req.query.name);if(!p.startsWith('/'))return res.end();res.send(fs.readFileSync(p))"), holds: hasGuard(analysis.PathGuardPrefixBoundary)},
		{row: "path.js.prefix_boundary", phrase: "`startsWith(path.sep)` alone", files: route("const p=path.resolve(BASE,req.query.name);if(!p.startsWith(path.sep))return res.end();res.send(fs.readFileSync(p))"), holds: hasGuard(analysis.PathGuardPrefixBoundary)},
		{row: "path.js.prefix_boundary", phrase: "a base chosen by the request", files: route("const b=req.query.base;const p=path.resolve(b,req.query.name);if(!p.startsWith(b+path.sep))return res.end();res.send(fs.readFileSync(p))"), holds: hasGuard(analysis.PathGuardPrefixBoundary)},
		{row: "path.js.prefix_boundary", phrase: "never resolved", files: route("const p=BASE+'/'+req.query.name;if(!p.startsWith(BASE+path.sep))return res.end();res.send(fs.readFileSync(p))"), holds: hasGuard(analysis.PathGuardPrefixBoundary)},
		{row: "path.js.prefix_boundary", phrase: "`startsWith('/srv/files/')`", files: route("const p=path.resolve(BASE,req.query.name);if(!p.startsWith('/srv/files/'))return res.end();res.send(fs.readFileSync(p))"), holds: hasGuard(analysis.PathGuardPrefixBare)},
		{row: "path.js.single_component", phrase: "the `/` test alone", files: sendParam("const name=req.params.name;if(name.includes('/'))return res.end();res.sendFile(path.resolve(BASE,name))"), holds: hasGuard(analysis.PathGuardSingleComponent)},
		{row: "path.js.single_component", phrase: "used inline", files: sendParam("if(req.params.name.includes('/'))return res.end();res.sendFile(path.resolve(BASE,req.params.name))"), holds: lacksGuard(analysis.PathGuardSingleComponent)},
		{row: "path.js.single_component", phrase: "a destructured parameter", files: sendParam("const {name}=req.params;if(name.includes('/'))return res.end();res.sendFile(path.resolve(BASE,name))"), holds: lacksGuard(analysis.PathGuardSingleComponent)},
		{row: "path.js.single_component", phrase: "an `indexOf` or regular-expression test", files: sendParam("const name=req.params.name;if(name.indexOf('/')!==-1)return res.end();res.sendFile(path.resolve(BASE,name))"), holds: lacksGuard(analysis.PathGuardSingleComponent)},
		{row: "path.js.single_component", phrase: "an `indexOf` or regular-expression test", files: sendParam("const name=req.params.name;if(/[\\/]/.test(name))return res.end();res.sendFile(path.resolve(BASE,name))"), holds: lacksGuard(analysis.PathGuardSingleComponent)},
		{row: "path.js.component_sanitizer", phrase: "a class that keeps `.`", files: nextRoute("const safe = file.name.replace(/[^a-zA-Z0-9._-]/g, '_');\n  await writeFile(join('/up', safe), 'x');"), holds: hasGuard(analysis.PathGuardComponentSanitizer)},
		{row: "path.js.component_sanitizer", phrase: "y (sticky) flag", files: nextRoute("const safe = file.name.replace(/[^a-zA-Z0-9_-]/gy, '_');\n  await writeFile(join('/up', safe), 'x');"), holds: hasGuard(analysis.PathGuardComponentSanitizer)},
		{row: "path.js.component_sanitizer", phrase: "decodeURIComponent", files: nextRoute("const safe = file.name.replace(/[^a-zA-Z0-9%_-]/g, '_');\n  await writeFile(join('/up', decodeURIComponent(safe)), 'x');"), holds: hasGuard(analysis.PathGuardComponentSanitizer)},
		{row: "path.js.component_sanitizer", phrase: "`replaceAll` (the guard is recorded but the path stays unknown)", files: nextRoute("const safe = file.name.replaceAll(/[^a-zA-Z0-9_-]/g, '_');\n  await writeFile(join('/up', safe), 'x');"), holds: func(r *analysis.AnalysisReport) bool {
			uses := usesOf(r, "path_traversal_candidate", "")
			return len(uses) == 1 && len(uses[0].Path.Paths) == 1 && uses[0].Path.Paths[0].Protection == "unknown"
		}},
		{row: "path.js.component_sanitizer", phrase: "flags that do not start with `g`", files: nextRoute("const safe = file.name.replace(/[^a-zA-Z0-9_-]/ig, '_');\n  await writeFile(join('/up', safe), 'x');"), holds: lacksGuard(analysis.PathGuardComponentSanitizer)},
		{row: "path.js.component_sanitizer", phrase: "an escape such as `\\w`", files: nextRoute("const safe = file.name.replace(/[^\\w-]/g, '_');\n  await writeFile(join('/up', safe), 'x');"), holds: lacksGuard(analysis.PathGuardComponentSanitizer)},
		{row: "path.js.relative", phrase: "`rel === '..'`", files: route("const p=path.resolve(BASE,req.query.name);const rel=path.relative(BASE,p);if(rel==='..')return res.end();res.send(fs.readFileSync(p))"), holds: hasGuard(analysis.PathGuardRelative)},
		{row: "path.js.relative", phrase: "`rel.endsWith('..')`", files: route("const p=path.resolve(BASE,req.query.name);const rel=path.relative(BASE,p);if(rel.endsWith('..'))return res.end();res.send(fs.readFileSync(p))"), holds: hasGuard(analysis.PathGuardRelative)},
		{row: "path.js.relative", phrase: "`rel.includes('../..')`", files: route("const p=path.resolve(BASE,req.query.name);const rel=path.relative(BASE,p);if(rel.includes('../..'))return res.end();res.send(fs.readFileSync(p))"), holds: hasGuard(analysis.PathGuardRelative)},
		{row: "path.js.relative", phrase: "`path.isAbsolute(rel)` alone", files: route("const p=path.resolve(BASE,req.query.name);const rel=path.relative(BASE,p);if(path.isAbsolute(rel))return res.end();res.send(fs.readFileSync(p))"), holds: hasGuard(analysis.PathGuardRelative)},
		{row: "path.js.framework_root", phrase: "`root: '/'`", files: route("res.sendFile(req.query.name,{root:'/'})"), holds: hasGuard(analysis.PathGuardFrameworkRoot)},
		{row: "path.js.commonpath", phrase: "named `commonpath`", files: pathPositive[analysis.PathGuardCommonPath], holds: hasGuard(analysis.PathGuardCommonPath)},
		{row: "redirect.js.fixed-origin", phrase: "a base chosen by the request", files: route("res.redirect(new URL('/p/'+req.query.to,req.query.base))"), holds: noRedirectRecord},
		{row: "redirect.js.fixed-origin", phrase: "`.href` of the URL object", files: route("res.redirect(new URL('/p/'+req.query.to,'https://site.example').href)"), holds: func(r *analysis.AnalysisReport) bool { return !noRedirectRecord(r) }},
		{row: "redirect.js.fixed-prefix", phrase: "`'javascript://x/' + value`", files: route("res.redirect('javascript://x/'+req.query.to)"), holds: noRedirectRecord},
		{row: "redirect.js.fixed-prefix", phrase: "a tab or line break after a leading `/`", files: route("res.redirect(`/\n${req.query.to}`)"), holds: noRedirectRecord},
		{row: "redirect.js.fixed-prefix", phrase: "A prefix of `?` or `#`", files: route("res.redirect('?next='+req.query.to)"), holds: noRedirectRecord},
	}
	for i, pin := range pins {
		t.Run(fmt.Sprintf("%s/%d", pin.row, i), func(t *testing.T) {
			row := formRow(t, pin.row)
			if !strings.Contains(row.Limit, pin.phrase) {
				t.Fatalf("%s limit does not state %q", row.ID, pin.phrase)
			}
			if !pin.holds(analyzeRoot(t, pin.files, pin.entry)) {
				t.Fatalf("the scanner no longer behaves as %s's limit states (%q)", row.ID, pin.phrase)
			}
		})
	}
}
