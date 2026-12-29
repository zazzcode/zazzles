package langjs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The names of modules and members below are written out on purpose: the test must not take
// them from the code under test. The names after the bar of each list are controls: modules
// and members that the reader does not know, which must keep giving what they give today.
var (
	outputShapeLibraries       = strings.Fields(`escape-html he entities sanitize-html dompurify isomorphic-dompurify marked | xss he-fork ./he lodash handlebars`)
	outputShapeLibraryMembers  = strings.Fields(`encode encodeHTML escapeHTML sanitize parse | escape default`)
	outputShapeEngines         = strings.Fields(`ejs handlebars pug nunjucks lodash underscore lodash.template | mustache eta ./ejs hbs`)
	outputShapeEngineMembers   = strings.Fields(`render compile renderString template default | renderFile precompile`)
	outputShapeCompilers       = strings.Fields(`pug ejs handlebars | nunjucks hbs mustache ./pug`)
	outputShapeCompilerMembers = strings.Fields(`compile render | renderFile template`)
	outputShapeViewModules     = strings.Fields(`ejs ejs-locals hbs pug | handlebars express-handlebars consolidate ./ejs`)
	outputShapeViewMembers     = strings.Fields(`__express renderFile | render compile`)
	outputShapeMarkupModules   = strings.Fields(`handlebars hbs | express-handlebars ./handlebars pug`)
	outputShapeVersions        = strings.Fields(`- 0.0.0 0.3.5 0.3.6 1.4.2 1.4.3 2.17.2 2.17.3 2.17.4 4.0.0 ^0.3.5 ~2.17.3 2.17.3-beta.1`)
)

// An outputShapeBinding is one way in which a file binds a module and calls its member K, or
// the binding itself. head has S for the module spelling, NAMES for the members by their own
// names, RENAMED and AS for the members with other local names. member has K for the member
// and is the callee of a call of that member. direct is the callee of a call of the binding
// itself, and empty where the form binds members only.
type outputShapeBinding struct{ name, file, head, member, direct string }

var outputShapeBindings = []outputShapeBinding{
	{"require", "app.js", "const m = require('S');", "m.K", "m"},
	{"require-var", "app.js", "var m = require('S');", "m.K", "m"},
	{"require-destructured", "app.js", "const { NAMES } = require('S');", "K", ""},
	{"require-destructured-renamed", "app.js", "const { RENAMED } = require('S');", "z_K", ""},
	{"import-default", "app.mjs", "import m from 'S';", "m.K", "m"},
	{"import-namespace", "app.mjs", "import * as m from 'S';", "m.K", "m"},
	{"import-named", "app.mjs", "import { NAMES } from 'S';", "K", ""},
	{"import-named-renamed", "app.mjs", "import { AS } from 'S';", "z_K", ""},
	{"typescript-default", "app.ts", "import m from 'S';", "m.K", "m"},
	{"member-chain", "app.js", "const m = require('S');", "m.inner.K", "m.inner"},
	{"reassigned", "app.js", "let m = require('S'); m = other();", "m.K", "m"},
	{"shadowed", "app.js", "const m = require('S');", "((m) => m.K)(other())", "((m) => m)(other())"},
	{"unbound", "app.js", "", "m.K", "m"},
}

// The places of a page at which a value is written. X stands for the value.
var outputShapeContexts = []struct{ name, text string }{
	{"text", "res.send(`<p>${X}</p>`)"},
	{"attribute", "res.send(`<input value=\"${X}\">`)"},
	{"unquoted", "res.send(`<input value=${X}>`)"},
	{"url", "res.send(`<a href=\"${X}\">x</a>`)"},
	{"script", "res.send(`<script>var d=${X}</script>`)"},
	{"style", "res.send(`<style>${X}</style>`)"},
	{"tag", "res.send(`<div ${X}>`)"},
	{"active", "res.send(`<div onclick=\"${X}\">`)"},
	{"concatenated", "res.send('<p>' + X + '</p>')"},
	{"assigned", "const v = X; res.send(`<p>${v}</p>`)"},
	{"assigned-attribute", "const v = X; res.send(`<input value=\"${v}\">`)"},
	{"whole", "res.send(X)"},
}

// The forms of the call itself. Q stands for the callee, and $A and $B for two request values.
var outputShapeCalls = []struct{ name, text string }{
	{"one", "Q($A)"},
	{"none", "Q()"},
	{"two", "Q($A, $B)"},
	{"options", "Q($A, { strict: true })"},
	{"empty-options", "Q($A, {})"},
	{"comment", "Q($A /* checked */)"},
	{"spread", "Q(...$A)"},
	{"constant", "Q('fixed')"},
	{"twice", "Q(Q($A))"},
	{"then-trim", "Q($A).trim()"},
	{"then-unknown", "other(Q($A))"},
	{"unknown-then", "Q(other($A))"},
	{"then-strip", "Q($A).replace(/<[^>]*>/, '')"},
	{"then-json", "JSON.stringify(Q($A))"},
	{"json-then", "Q(JSON.stringify($A))"},
	{"beside-raw", "Q($A) + $B"},
	{"beside-itself", "Q($A) + Q($B)"},
	{"helper", "clean($A)"},
	{"helper-twice", "wrap($A)"},
	{"awaited", "await Q($A)"},
}

const (
	outputLibraryCallShapesGolden = "testdata/output-library-call-shapes.golden.txt"
	// With this variable set to an absolute path, the test also writes every whole report
	// to that file, so that two commits can be compared byte for byte.
	outputLibraryCallShapesReports = "ZAZZLES_OUTPUT_SHAPES_REPORTS"
)

// TestOutputLibraryCallShapes pins how the reader reads the calls of an output library and
// of a template engine: which module, in which way of binding, with which member and in which
// form of the call counts, and what the record then says. For an output library that is the
// protection of an XSS record at each place of a page, with the version of the package that
// the project declares. For an engine it is the record of a template source, the page that a
// compiled template gives, the engine that Express is given for a page, and the markup that
// Handlebars does not escape. It was written and green before the names moved into tables,
// and must pass unchanged after.
func TestOutputLibraryCallShapes(t *testing.T) {
	skipUnderRace(t)
	var out []string
	reports := map[string]json.RawMessage{}
	run := func(project string, files map[string]string) {
		root := t.TempDir()
		writeTree(t, root, files)
		r, err := Analyze(root, "")
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, outputShapeLines(project, r)...)
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		reports[project] = json.RawMessage(strings.ReplaceAll(string(raw), root, "<root>"))
	}
	values := strings.NewReplacer("$A", "req.query.a", "$B", "req.query.b").Replace
	express := func(file string) string {
		if file == "app.js" {
			return "const express = require('express');\n"
		}
		return "import express from 'express';\n"
	}
	all := func(list []string) []string {
		return slices.DeleteFunc(slices.Clone(list), func(s string) bool { return s == "|" })
	}
	head := func(b outputShapeBinding, module string, members []string) string {
		var renamed, as []string
		for _, k := range members {
			renamed, as = append(renamed, k+": z_"+k), append(as, k+" as z_"+k)
		}
		return strings.NewReplacer("S", module, "NAMES", strings.Join(members, ", "), "RENAMED", strings.Join(renamed, ", "), "AS", strings.Join(as, ", ")).Replace(b.head)
	}
	// The members that a form can bind by their own names: default is a word of the language.
	bindable := func(members []string) []string {
		return slices.DeleteFunc(all(members), func(k string) bool { return k == "default" })
	}
	// The callee by which a library is usually called.
	usual := func(module string) string {
		switch module {
		case "he", "entities", "he-fork", "./he":
			return "m.encode"
		case "dompurify", "isomorphic-dompurify":
			return "m.sanitize"
		}
		return "m"
	}

	// 1. An output library: every way of binding, for every module and every member.
	for _, module := range all(outputShapeLibraries) {
		for _, b := range outputShapeBindings {
			members := bindable(outputShapeLibraryMembers)
			var src strings.Builder
			src.WriteString(express(b.file) + head(b, module, members) + "\nconst app = express();\n")
			for _, k := range all(outputShapeLibraryMembers) {
				if k == "default" && b.member != "m.K" {
					continue
				}
				fmt.Fprintf(&src, "app.get('/%s', (req, res) => { res.send(`<p>${%s(req.query.a)}</p>`) });\n", k, strings.ReplaceAll(b.member, "K", k))
			}
			if b.direct != "" {
				fmt.Fprintf(&src, "app.get('/direct', (req, res) => { res.send(`<p>${%s(req.query.a)}</p>`) });\n", b.direct)
			}
			run("library binding "+b.name+" "+module, map[string]string{b.file: src.String()})
		}
	}
	// 2. An output library: every place of a page, and every form of the call.
	for _, module := range all(outputShapeLibraries) {
		callees := []string{usual(module)}
		if module == "marked" {
			callees = append(callees, "m.parse")
		}
		for _, callee := range callees {
			var src strings.Builder
			src.WriteString(express("app.js") + "const m = require('" + module + "');\nconst app = express();\n" +
				"function clean(x) { return " + callee + "(x) }\nfunction wrap(x) { return clean(x) }\n")
			for _, context := range outputShapeContexts {
				fmt.Fprintf(&src, "app.get('/context/%s', (req, res) => { %s });\n", context.name, strings.ReplaceAll(context.text, "X", callee+"(req.query.a)"))
			}
			for _, call := range outputShapeCalls {
				text := values(strings.ReplaceAll(call.text, "Q", callee))
				fmt.Fprintf(&src, "app.get('/call/%s', async (req, res) => { res.send(`<p>${%s}</p>`) });\n", call.name, text)
				fmt.Fprintf(&src, "app.get('/call/%s/script', async (req, res) => { res.send(`<script>var d=${%s}</script>`) });\n", call.name, text)
			}
			run("library forms "+module+" "+callee, map[string]string{"app.js": src.String()})

			// The same in code of a browser, where a sanitizer has a window.
			browser := "import m from '" + module + "';\nconst q = new URLSearchParams(location.search).get('q');\n" +
				"document.body.innerHTML = " + callee + "(q);\n" +
				"document.querySelector('a').href = " + callee + "(q);\n" +
				"document.querySelector('p').innerHTML = '<b title=\"' + " + callee + "(q) + '\">';\n" +
				"document.querySelector('i').innerHTML = " + callee + "(q, {});\n" +
				"setTimeout(" + callee + "(q), 1);\n"
			run("library browser "+module+" "+callee, map[string]string{"browser.js": browser})
		}
	}
	// 3. An output library: the version of the package that the project declares.
	for _, module := range []string{"marked", "sanitize-html", "isomorphic-dompurify", "he"} {
		for _, version := range outputShapeVersions {
			callee := usual(module)
			src := express("app.js") + "const m = require('" + module + "');\nconst app = express();\n" +
				"app.get('/text', (req, res) => { res.send(`<p>${" + callee + "(req.query.a)}</p>`) });\n" +
				"app.get('/attribute', (req, res) => { res.send(`<input value=\"${" + callee + "(req.query.a)}\">`) });\n" +
				"app.get('/parse', (req, res) => { res.send(`<p>${m.parse(req.query.a)}</p>`) });\n" +
				"app.get('/unknown-then', (req, res) => { res.send(`<p>${" + callee + "(other(req.query.a))}</p>`) });\n" +
				"app.get('/then-unknown', (req, res) => { res.send(`<p>${other(" + callee + "(req.query.a))}</p>`) });\n" +
				"app.get('/encoded-then', (req, res) => { res.send(`<p>${" + callee + "(require('escape-html')(req.query.a))}</p>`) });\n" +
				"app.get('/beside-raw', (req, res) => { res.send(`<p>${" + callee + "(req.query.a)}${req.query.b}</p>`) });\n"
			files := map[string]string{"app.js": src}
			if version != "-" {
				files["package.json"] = `{"dependencies":{"express":"4.21.2","` + module + `":"` + version + `"}}`
			}
			run("library version "+module+" "+version, files)
		}
	}
	// 4. A setter of a stored field that only strips markup: which library its helper calls.
	for _, module := range []string{"sanitize-html", "isomorphic-dompurify", "he", "marked", "./sanitize-html"} {
		for _, style := range []struct{ name, lib string }{
			{"import-default", "import lib from 'S'\nexport const clean = (h: string) => lib(h)\n"},
			{"import-named", "import { sanitize } from 'S'\nexport const clean = (h: string) => sanitize(h)\n"},
			{"import-namespace-member", "import * as lib from 'S'\nexport const clean = (h: string) => lib.sanitize(h)\n"},
			{"wrapper", "import lib from 'S'\nconst inner = (h: string) => lib(h)\nexport const clean = (h: string) => inner(h)\n"},
			{"wrapper-twice", "import lib from 'S'\nconst a = (h: string) => lib(h)\nconst b = (h: string) => a(h)\nexport const clean = (h: string) => b(h)\n"},
		} {
			for _, version := range []string{"1.4.2", "2.17.4"} {
				run("library setter "+style.name+" "+module+" "+version, map[string]string{
					"package.json": `{"dependencies":{"` + module + `":"` + version + `"}}`,
					"lib.ts":       strings.ReplaceAll(style.lib, "S", module),
					"note.ts":      "import { Model, DataTypes } from 'sequelize'\nimport * as lib from './lib'\nexport class Note extends Model {}\nexport const init = (sequelize: any) => { Note.init({ body: { type: DataTypes.STRING, set (body: string) { body = lib.clean(body); this.setDataValue('body', body) } } }, { tableName: 'Notes', sequelize }) }\n",
					"app.ts":       "import express from 'express'\nimport { Note } from './note'\nconst app = express()\napp.post('/n', async (req, res) => { await Note.create({ body: req.body.b }); res.redirect('/n') })\napp.get('/n', async (_req, res) => { const n = await Note.findByPk(1); res.send(`<p>${n.body}</p>`) })\napp.get('/run', async (_req, res) => { const n = await Note.findByPk(1); res.send(String(eval(n.body))) })\n",
				})
			}
		}
	}
	// 5. Markup that Handlebars does not escape, in a page that escapes.
	for _, module := range all(outputShapeMarkupModules) {
		for _, b := range []struct{ name, file, head string }{
			{"require", "app.js", "const m = require('S');"},
			{"import-default", "app.mjs", "import m from 'S';"},
			{"import-namespace", "app.mjs", "import * as m from 'S';"},
			{"import-named", "app.mjs", "import { SafeString, handlebars } from 'S'; const m = { SafeString, handlebars };"},
			{"reassigned", "app.js", "let m = require('S'); m = other();"},
			{"local", "app.js", "const m = { SafeString: function (v) { this.v = v } };"},
		} {
			var src strings.Builder
			src.WriteString(express(b.file) + strings.ReplaceAll(b.head, "S", module) + "\nconst app = express();\napp.set('view engine', 'hbs');\n")
			for _, form := range []struct{ name, text string }{
				{"plain", "req.query.a"},
				{"class", "new m.SafeString(req.query.a)"},
				{"class-of-member", "new m.handlebars.SafeString(req.query.a)"},
				{"class-of-other-member", "new m.inner.SafeString(req.query.a)"},
				{"class-deeper", "new m.handlebars.inner.SafeString(req.query.a)"},
				{"other-class", "new m.Other(req.query.a)"},
				{"other-class-of-member", "new m.handlebars.Other(req.query.a)"},
				{"lower-case", "new m.safeString(req.query.a)"},
				{"called", "m.SafeString(req.query.a)"},
				{"shadowed", "((m) => new m.SafeString(req.query.a))(other())"},
				{"bare", "new SafeString(req.query.a)"},
			} {
				fmt.Fprintf(&src, "app.get('/%s', (req, res) => { res.render('page', { name: %s }) });\n", form.name, form.text)
				fmt.Fprintf(&src, "app.get('/%s/raw', (req, res) => { res.render('raw', { name: %s }) });\n", form.name, form.text)
				fmt.Fprintf(&src, "app.get('/%s/other-extension', (req, res) => { res.render('page.handlebars', { name: %s }) });\n", form.name, form.text)
			}
			run("markup "+b.name+" "+module, map[string]string{
				b.file:                  src.String(),
				"views/page.hbs":        "<p title=\"{{name}}\">{{name}}</p>\n",
				"views/raw.hbs":         "<p>{{{name}}}</p>\n",
				"views/page.handlebars": "<p>{{name}}</p>\n",
			})
		}
	}
	// 6. A template engine that is given the source of a template.
	for _, module := range all(outputShapeEngines) {
		for _, b := range outputShapeBindings {
			members := bindable(outputShapeEngineMembers)
			var src strings.Builder
			src.WriteString(express(b.file) + head(b, module, members) + "\nconst app = express();\n")
			for _, k := range all(outputShapeEngineMembers) {
				if k == "default" && b.member != "m.K" {
					continue
				}
				q := strings.ReplaceAll(b.member, "K", k)
				fmt.Fprintf(&src, "app.get('/%s', (req, res) => { %s(req.query.a); res.end() });\n", k, q)
				fmt.Fprintf(&src, "app.get('/%s/second', (req, res) => { %s('fixed', req.query.a); res.end() });\n", k, q)
				fmt.Fprintf(&src, "app.get('/%s/text', (req, res) => { %s('<p>' + req.query.a + '</p>', { a: req.query.b }); res.end() });\n", k, q)
			}
			if b.direct != "" {
				fmt.Fprintf(&src, "app.get('/direct', (req, res) => { %s(req.query.a); res.end() });\n", b.direct)
				fmt.Fprintf(&src, "app.get('/direct/second', (req, res) => { %s('fixed', req.query.a); res.end() });\n", b.direct)
			}
			run("engine source "+b.name+" "+module, map[string]string{b.file: src.String()})
		}
		// The same in code of a browser.
		run("engine browser "+module, map[string]string{"browser.js": "import m from '" + module + "';\nconst q = new URLSearchParams(location.search).get('q');\nm.render(q);\nm.compile(q);\nm.renderString(q);\nm.template(q);\nm(q);\n"})
	}
	// 7. A template engine whose compiled template gives a page.
	for _, module := range all(outputShapeCompilers) {
		for _, b := range []struct{ name, file, head string }{
			{"require", "app.js", "const m = require('S');"},
			{"require-alias", "app.js", "const lib = require('S'); const m = lib;"},
			{"require-default", "app.js", "const m = require('S').default;"},
			{"require-member", "app.js", "const m = require('S').inner;"},
			{"import-default", "app.mjs", "import m from 'S';"},
			{"import-namespace", "app.mjs", "import * as m from 'S';"},
			{"import-named", "app.mjs", "import { compile, render, renderFile, template } from 'S'; const m = { compile, render, renderFile, template };"},
			{"dynamic-import", "app.mjs", "const m = (await import('S')).default;"},
			{"reassigned", "app.js", "let m = require('S'); m = other();"},
			{"unbound", "app.js", ""},
		} {
			var src strings.Builder
			src.WriteString(express(b.file) + "const fs = require('fs');\n" + strings.ReplaceAll(b.head, "S", module) + "\nconst app = express();\n")
			for _, k := range all(outputShapeCompilerMembers) {
				fmt.Fprintf(&src, "app.get('/%s/sent', (req, res) => { res.send(m.%s(req.query.a)) });\n", k, k)
				fmt.Fprintf(&src, "app.get('/%s/called', (req, res) => { res.send(m.%s('<p>' + req.query.a + '</p>')()) });\n", k, k)
				fmt.Fprintf(&src, "app.get('/%s/kept', (req, res) => { const show = m.%s('p ' + req.query.a); res.send(show()) });\n", k, k)
				fmt.Fprintf(&src, "app.get('/%s/none', (req, res) => { const show = m.%s(); res.send(show(req.query.a)) });\n", k, k)
				fmt.Fprintf(&src, "app.get('/%s/constant', (req, res) => { const show = m.%s('p hello'); res.send(show({ a: req.query.a })) });\n", k, k)
				fmt.Fprintf(&src, "app.get('/%s/file', (req, res) => { let text = fs.readFileSync('views/page.pug', 'utf8'); text = text.replace('_name_', req.query.a); res.send(m.%s(text)()) });\n", k, k)
				fmt.Fprintf(&src, "app.get('/%s/shadowed', (req, res) => { ((m) => res.send(m.%s(req.query.a)))(other()) });\n", k, k)
			}
			run("engine page "+b.name+" "+module, map[string]string{b.file: src.String(), "views/page.pug": "p _name_\n"})
		}
	}
	// 8. The engine that Express is given for the pages of an extension.
	pages := map[string]string{"ejs": "<p title=\"<%= value %>\"><%= value %></p>\n", "hbs": "<p title=\"{{value}}\">{{value}}</p>\n", "pug": "p #{value}\np !{value}\n", "html": "<p><%= value %></p>\n", "handlebars": "<p>{{value}}</p>\n"}
	for _, extension := range []string{"ejs", "hbs", "pug", "html", "handlebars"} {
		route := "app.set('view engine', '" + extension + "');\napp.get('/page', (req, res) => { res.render('page', { value: req.query.a }) });\n"
		files := func(file, src string) map[string]string {
			return map[string]string{file: src, "views/page." + extension: pages[extension]}
		}
		run("view "+extension+" no engine", files("app.js", express("app.js")+"const app = express();\n"+route))
		for _, module := range all(outputShapeViewModules) {
			for _, b := range []struct{ name, file, head, engine string }{
				{"require", "app.js", "const m = require('S');", "m"},
				{"import-default", "app.mjs", "import m from 'S';", "m"},
				{"import-namespace", "app.mjs", "import * as m from 'S';", "m"},
				{"import-named", "app.mjs", "import { __express, renderFile, render, compile } from 'S';", ""},
				{"reassigned", "app.js", "let m = require('S'); m = other();", "m"},
				{"shadowed", "app.js", "const m = require('S');", ""},
				{"direct", "app.js", "", "require('S')"},
				{"unbound", "app.js", "", "m"},
			} {
				var forms []string
				switch {
				case b.name == "import-named":
					forms = append(forms, all(outputShapeViewMembers)...)
				case b.name == "shadowed":
					forms = append(forms, "((m) => m.__express)(other())", "((m) => m)(other())")
				default:
					forms = append(forms, b.engine, b.engine+"()", b.engine+".inner.__express", b.engine+".inner.renderFile")
					for _, k := range all(outputShapeViewMembers) {
						forms = append(forms, b.engine+"."+k)
					}
				}
				for _, form := range forms {
					src := express(b.file) + strings.ReplaceAll(b.head, "S", module) + "\nconst app = express();\napp.engine('" + extension + "', " + strings.ReplaceAll(form, "S", module) + ");\n" + route
					run("view "+extension+" "+module+" "+b.name+" "+form, files(b.file, src))
				}
			}
		}
		// An engine for another extension says nothing of this one, and two engines are read in turn.
		run("view "+extension+" engine of another extension", files("app.js", express("app.js")+"const app = express();\napp.engine('tpl', require('some-engine'));\n"+route))
		run("view "+extension+" two engines", files("app.js", express("app.js")+"const m = require('"+extension+"');\nconst app = express();\napp.engine('"+extension+"', other);\napp.engine('"+extension+"', m.__express);\n"+route))
		run("view "+extension+" two engines, the other last", files("app.js", express("app.js")+"const m = require('"+extension+"');\nconst app = express();\napp.engine('"+extension+"', m.__express);\napp.engine('"+extension+"', other);\n"+route))
	}

	if path := os.Getenv(outputLibraryCallShapesReports); path != "" {
		raw, err := json.MarshalIndent(reports, "", " ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := strings.Join(out, "\n") + "\n"
	if *update {
		if err := os.WriteFile(filepath.FromSlash(outputLibraryCallShapesGolden), []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(filepath.FromSlash(outputLibraryCallShapesGolden))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(want) != len(out) {
		t.Errorf("%d lines, want %d", len(out), len(want))
	}
	for i := 0; i < len(out) && i < len(want); i++ {
		if out[i] != want[i] {
			t.Errorf("line %d\n got: %s\nwant: %s", i+1, out[i], want[i])
		}
	}
}

// outputShapeLines gives one report as lines, one for each record, with the entry that it
// belongs to. An XSS record is written with its place, its protection, the protection and the
// transfers of each path, and the reason. A record of code that runs, which a template source
// is, is written with its operation, its contract and the transfers of each path. Another
// record is written with its kind. Each line ends with the kinds of the gaps and of the
// blockers. The records of input validation are left out. A project without a record gives
// one line.
func outputShapeLines(project string, r *analysis.AnalysisReport) []string {
	gaps := func(list []analysis.Gap) string {
		var kinds []string
		for _, g := range list {
			kinds = append(kinds, g.Kind)
		}
		sort.Strings(kinds)
		return strings.Join(slices.Compact(kinds), ",")
	}
	// The kinds of the transfers of each path, with the key of a stored value before them.
	transfers := func(u analysis.CandidateUse) string {
		var paths []string
		for _, d := range u.Dependencies {
			var kinds []string
			for _, tr := range d.Transfers {
				kinds = append(kinds, tr.Kind)
			}
			paths = append(paths, d.StorageKey+strings.Join(kinds, ">"))
		}
		return strings.Join(paths, " | ")
	}
	names := map[string]string{}
	for _, e := range r.Entries {
		names[e.ID] = e.Kind + " " + e.Name
	}
	var lines []string
	for _, u := range r.Uses {
		if u.Kind == "input_validation_candidate" {
			continue
		}
		blockers := ""
		if u.Completeness != nil {
			blockers = gaps(u.Completeness.Blockers)
		}
		line := fmt.Sprintf("%s dependencies=%d", u.Kind, len(u.Dependencies))
		switch {
		case u.XSS != nil:
			f := u.XSS
			var paths []string
			for _, p := range f.Paths {
				paths = append(paths, fmt.Sprintf("%d:%s", p.Dependency, p.Protection))
			}
			line = fmt.Sprintf("%s %s place=%s content=%s protection=%s paths=[%s] transfers=[%s] reason=%q", u.Kind, f.Type, f.OutputContext, f.ContentType, f.Protection, strings.Join(paths, " "), transfers(u), f.ProtectionReason)
		case u.Code != nil:
			f := u.Code
			line = fmt.Sprintf("%s %s %s context=%s shape=%s model=%v dependencies=%d transfers=[%s]", u.Kind, f.Operation, f.ContractID, f.ExecutionContext, f.Shape, u.APIModel != nil && u.APIModel.ID == f.ContractID, len(u.Dependencies), transfers(u))
		}
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s [gaps: %s] [blockers: %s]", project, names[u.EntryID], line, gaps(u.Gaps), blockers))
	}
	if len(lines) == 0 {
		return []string{fmt.Sprintf("%s\tno record, in %d entries", project, len(r.Entries))}
	}
	sort.Strings(lines)
	return lines
}
