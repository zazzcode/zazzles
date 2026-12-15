//go:build cgo

package cli_test

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	scancli "github.com/zazzcode/zazzles/scan/cli"
)

// The tests in this file run the real scanner on synthetic findings, read the
// saved protection_forms, write each listed recognized form at the reported
// operation, rescan, and check that the scanner records the protection the
// saved row names. They also read the scanner's output through the Agent.

type obj = map[string]any

// scanFiles writes files, scans them with a run manifest and returns the bundle
// directory and the parsed findings.
func scanFiles(t *testing.T, files map[string]string) (string, obj) {
	t.Helper()
	root, out := t.TempDir(), t.TempDir()
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var log bytes.Buffer
	if code := scancli.Run([]string{"--analyze", "--run-manifest", "--output-dir", out, root}, &log, &log); code != 0 {
		t.Fatal(log.String())
	}
	found, err := filepath.Glob(filepath.Join(out, "*", "*", "findings.json"))
	if err != nil || len(found) != 1 {
		t.Fatal(err, found)
	}
	dir := filepath.Dir(found[0])
	_, report := savedScanObject(t, dir, "findings.json")
	return dir, report
}

func usesOfKind(report obj, kind string) []obj {
	var out []obj
	for _, u := range report["uses"].([]any) {
		if u.(obj)["kind"] == kind {
			out = append(out, u.(obj))
		}
	}
	return out
}

func stringList(v any) []string {
	out := []string{}
	for _, s := range v.([]any) {
		out = append(out, s.(string))
	}
	return out
}

func savedRow(t *testing.T, report obj, id string) obj {
	t.Helper()
	for _, row := range report["protection_form_catalog"].(obj)["rows"].([]any) {
		if row.(obj)["id"] == id {
			return row.(obj)
		}
	}
	t.Fatalf("no saved row %s", id)
	return nil
}

// recordsProtection checks the rescan of a repair against the saved row: an
// XSS output in one of the row's contexts recorded encoded or sanitized; every
// path flow guarded with the row's guard kind; no open-redirect record.
func recordsProtection(t *testing.T, report obj, kind string, row obj) {
	t.Helper()
	uses := usesOfKind(report, kind)
	switch kind {
	case "xss_candidate":
		if len(uses) == 0 {
			t.Fatal("the repair records no XSS output")
		}
		for _, u := range uses {
			x := u["xss"].(obj)
			if !slices.Contains([]any{"encoded", "sanitized"}, x["protection"]) || !slices.Contains(stringList(row["contexts"]), x["output_context"].(string)) {
				t.Fatalf("%v at %v: %v", x["protection"], x["output_context"], x["protection_reason"])
			}
		}
	case "path_traversal_candidate":
		if len(uses) == 0 {
			t.Fatal("the repair records no file operation")
		}
		guard := strings.TrimPrefix(row["id"].(string), "path.js.")
		for _, u := range uses {
			p := u["path"].(obj)
			for _, f := range p["paths"].([]any) {
				if f.(obj)["protection"] != "guarded" {
					t.Fatalf("flow %v", f)
				}
			}
			kinds := []any{}
			for _, g := range p["guards"].([]any) {
				kinds = append(kinds, g.(obj)["kind"])
			}
			if !slices.Contains(kinds, any(guard)) {
				t.Fatalf("guards %v, want %s", kinds, guard)
			}
		}
	case "open_redirect_candidate":
		if len(uses) != 0 {
			t.Fatalf("%d redirect records remain", len(uses))
		}
	default:
		t.Fatalf("no protection check for %s", kind)
	}
}

// valueForm writes one value-chain row around a request expression.
type valueForm struct {
	server, client string // import line
	pkg            string // package.json the row's form requires
	wrap           func(string) string
}

var valueForms = map[string]valueForm{
	"xss.js.escape-html": {"const escapeHtml = require('escape-html');\n", "import escapeHtml from 'escape-html';\n", "",
		func(v string) string { return "escapeHtml(" + v + ")" }},
	"xss.js.he-encode": {"const he = require('he');\n", "import he from 'he';\n", "",
		func(v string) string { return "he.encode(" + v + ")" }},
	"xss.js.entities-encode": {"const { encodeHTML } = require('entities');\n", "import { encodeHTML } from 'entities';\n", "",
		func(v string) string { return "encodeHTML(" + v + ")" }},
	"xss.js.sanitize-html": {"const sanitizeHtml = require('sanitize-html');\n", "import sanitizeHtml from 'sanitize-html';\n", `{"dependencies": {"sanitize-html": "2.17.4"}}`,
		func(v string) string { return "sanitizeHtml(" + v + ")" }},
	"xss.js.dompurify": {"", "import DOMPurify from 'dompurify';\n", `{"dependencies": {"dompurify": "3.2.4"}}`,
		func(v string) string { return "DOMPurify.sanitize(" + v + ")" }},
	"xss.js.isomorphic-dompurify": {"const DOMPurify = require('isomorphic-dompurify');\n", "import DOMPurify from 'isomorphic-dompurify';\n", "",
		func(v string) string { return "DOMPurify.sanitize(" + v + ")" }},
	"xss.js.allowlist-replace": {"", "", "", func(v string) string { return v + ".replace(/[^\\w-]/g, '')" }},
	"xss.js.delete-angles":     {"", "", "", func(v string) string { return v + ".replace(/[<>\"']/g, '')" }},
	"xss.js.json-script-escape": {"", "", "", func(v string) string {
		return "JSON.stringify(" + v + ").replace(/</g, '\\\\u003c')"
	}},
}

// formFixture is one synthetic finding. build writes the operation with the
// given import lines and value expression; raw is the unprotected value.
type formFixture struct {
	kind       string
	client     bool
	raw        string
	build      func(imports, value string) map[string]string
	recognized []string                     // value-chain rows expected, written by build
	place      map[string]map[string]string // place rows expected, with their repaired files
	judged     []string
}

func (f formFixture) files(id string) map[string]string {
	if files, ok := f.place[id]; ok {
		return files
	}
	form := valueForms[id]
	imports := form.server
	if f.client {
		imports = form.client
	}
	files := f.build(imports, form.wrap(f.raw))
	if form.pkg != "" {
		// Add the row's declaration to any dependencies the fixture declares.
		const open = `{"dependencies": {`
		declared, ok := files["package.json"]
		files["package.json"] = form.pkg
		if ok {
			entry := strings.TrimSuffix(strings.TrimPrefix(form.pkg, open), "}}")
			files["package.json"] = open + entry + ", " + strings.TrimPrefix(declared, open)
		}
	}
	return files
}

func expressApp(body string) string {
	return "const express = require('express');\nconst app = express();\n" + body
}

var serverHTMLRows = []string{"xss.js.allowlist-replace", "xss.js.delete-angles", "xss.js.entities-encode", "xss.js.escape-html",
	"xss.js.he-encode", "xss.js.isomorphic-dompurify", "xss.js.sanitize-html"}
var clientHTMLRows = append([]string{"xss.js.dompurify"}, serverHTMLRows...)
var attributeRows = []string{"xss.js.allowlist-replace", "xss.js.delete-angles", "xss.js.entities-encode", "xss.js.escape-html", "xss.js.he-encode"}

func response(markup string) func(string, string) map[string]string {
	return func(imports, value string) map[string]string {
		return map[string]string{"app.js": expressApp(imports + "app.get('/a', (req, res) => {\n  res.send(`" + strings.ReplaceAll(markup, "VALUE", "${"+value+"}") + "`);\n});\n")}
	}
}

func view(engine, markup string) func(string, string) map[string]string {
	return func(imports, value string) map[string]string {
		return map[string]string{
			"app.js":               expressApp(imports + "app.set('view engine', '" + engine + "');\napp.get('/a', (req, res) => res.render('page', { name: " + value + " }));\n"),
			"views/page." + engine: markup,
		}
	}
}

var vueRaw = func(imports, value string) map[string]string {
	return map[string]string{"view.vue": "<script setup>\n" + imports + "const name = " + value + ";\n</script>\n<template><p v-html=\"name\"></p></template>\n"}
}

var reactRaw = func(imports, value string) map[string]string {
	return map[string]string{"browser.jsx": "import React from 'react';\n" + imports + "const name = new URLSearchParams(location.search).get('name');\nexport const Greeting = () => <p dangerouslySetInnerHTML={{ __html: " + strings.ReplaceAll(value, "RAW", "name") + " }}></p>;\n"}
}

const angularComponent = "import { Component, inject } from '@angular/core';\nimport { ActivatedRoute } from '@angular/router';\nimport { DomSanitizer } from '@angular/platform-browser';\n@Component({ templateUrl: './page.html' })\nexport class Page {\n  private route = inject(ActivatedRoute);\n  private sanitizer = inject(DomSanitizer);\n  run() { const q = this.route.snapshot.queryParams.q; this.comment = VALUE; }\n}\n"

func pathApp(handler string) map[string]string {
	return map[string]string{"app.js": expressApp("const fs = require('fs');\nconst path = require('path');\nconst BASE = '/srv/files';\nconst ALLOWED = ['report.pdf', 'terms.pdf'];\n" + handler)}
}

var formFixtures = map[string]formFixture{
	"response html text": {kind: "xss_candidate", raw: "req.query.name", build: response("<p>VALUE</p>"), recognized: serverHTMLRows},
	"response destructured": {kind: "xss_candidate", raw: "name", recognized: serverHTMLRows, build: func(imports, value string) map[string]string {
		return map[string]string{"app.js": expressApp(imports + "app.get('/a', (req, res) => {\n  const { name } = req.query;\n  res.send(`<p>${" + value + "}</p>`);\n});\n")}
	}},
	"response default value": {kind: "xss_candidate", raw: "(req.query.name ?? 'guest')", build: response("<p>VALUE</p>"), recognized: serverHTMLRows},
	"script var":             {kind: "xss_candidate", raw: "req.query.q", build: response("<script>var data = VALUE;</script>"), recognized: []string{"xss.js.json-script-escape"}},
	"script window field":    {kind: "xss_candidate", raw: "req.query.q", build: response(`<script type="application/javascript">window.DATA = (VALUE)</script>`), recognized: []string{"xss.js.json-script-escape"}},
	"dom querySelector": {kind: "xss_candidate", client: true, raw: "q", recognized: clientHTMLRows, build: func(imports, value string) map[string]string {
		return map[string]string{"browser.js": imports + "const q = new URLSearchParams(location.search).get('q');\ndocument.querySelector('.result > p').innerHTML = " + value + ";\n"}
	}},
	"dom body": {kind: "xss_candidate", client: true, raw: "new URLSearchParams(location.search).get('q').trim()", recognized: clientHTMLRows, build: func(imports, value string) map[string]string {
		return map[string]string{"browser.js": imports + "document.body.innerHTML = " + value + ";\n"}
	}},
	"dom insertAdjacentHTML": {kind: "xss_candidate", client: true, raw: "q", recognized: clientHTMLRows, build: func(imports, value string) map[string]string {
		return map[string]string{"browser.js": imports + "const q = new URLSearchParams(location.search).get('q');\nconst list = document.getElementById('list');\nlist.insertAdjacentHTML('beforeend', " + value + ");\n"}
	}},
	"response quoted attribute": {kind: "xss_candidate", raw: "req.query.name", build: response(`<p title="VALUE">hi</p>`), recognized: attributeRows},
	"response script":           {kind: "xss_candidate", raw: "req.query.q", build: response("<script>const data = VALUE;</script>"), recognized: []string{"xss.js.json-script-escape"}},
	"response unquoted value":   {kind: "xss_candidate", raw: "req.query.tag", build: response(`<input value=VALUE>`), recognized: []string{"xss.js.allowlist-replace"}},
	"view url":                  {kind: "xss_candidate", raw: "req.query.tag", build: view("ejs", "<a href=\"/tags/<%- name %>\">x</a>\n"), recognized: []string{"xss.js.allowlist-replace"}},
	"response url":              {kind: "xss_candidate", raw: "req.query.tag", build: response(`<a href="/tags/VALUE">x</a>`), recognized: []string{"xss.js.allowlist-replace"}},
	"ejs raw output": {kind: "xss_candidate", raw: "req.query.name", build: view("ejs", "<p><%- name %></p>\n"), recognized: serverHTMLRows,
		place: map[string]map[string]string{"xss.js.ejs-escaped-output": view("ejs", "<p><%= name %></p>\n")("", "req.query.name")}},
	"hbs raw output": {kind: "xss_candidate", raw: "req.query.name", build: view("hbs", "<p>{{{name}}}</p>\n"), recognized: serverHTMLRows,
		place: map[string]map[string]string{"xss.js.handlebars-escaped-output": view("hbs", "<p>{{name}}</p>\n")("", "req.query.name")}},
	"dom innerHTML": {kind: "xss_candidate", client: true, raw: "new URLSearchParams(location.search).get('q')", recognized: clientHTMLRows,
		build: func(imports, value string) map[string]string {
			return map[string]string{"browser.js": imports + "document.getElementById('preview').innerHTML = " + value + ";\n"}
		}},
	"vue v-html": {kind: "xss_candidate", client: true, raw: "new URLSearchParams(location.search).get('name')", build: vueRaw, recognized: clientHTMLRows,
		place: map[string]map[string]string{"xss.js.vue-text-interpolation": {"view.vue": "<script setup>\nconst name = new URLSearchParams(location.search).get('name');\n</script>\n<template><p>{{ name }}</p></template>\n"}}},
	"react dangerouslySetInnerHTML": {kind: "xss_candidate", client: true, raw: "RAW", build: reactRaw, recognized: clientHTMLRows,
		place: map[string]map[string]string{"xss.js.react-text-child": {"browser.jsx": "import React from 'react';\nconst name = new URLSearchParams(location.search).get('name');\nexport const Greeting = () => <p>{name}</p>;\n"}}},
	"angular trust bypass": {kind: "xss_candidate", client: true,
		build: func(string, string) map[string]string {
			return map[string]string{"component.ts": strings.Replace(angularComponent, "VALUE", "this.sanitizer.bypassSecurityTrustHtml(q)", 1), "page.html": "<div [innerHTML]=\"comment\"></div>\n"}
		},
		place: map[string]map[string]string{"xss.js.angular-default-sanitization": {"component.ts": strings.Replace(angularComponent, "VALUE", "q", 1), "page.html": "<div [innerHTML]=\"comment\"></div>\n"}}},
	"file read": {kind: "path_traversal_candidate", build: func(string, string) map[string]string {
		return pathApp("app.get('/file', (req, res) => {\n  fs.readFile(path.join(BASE, req.query.name), () => res.end());\n});\n")
	}, place: map[string]map[string]string{
		"path.js.allowlist":       pathApp("app.get('/file', (req, res) => {\n  const name = req.query.name;\n  if (!ALLOWED.includes(name)) return res.status(404).end();\n  fs.readFile(path.join(BASE, name), () => res.end());\n});\n"),
		"path.js.prefix_boundary": pathApp("app.get('/file', (req, res) => {\n  const p = path.resolve(BASE, req.query.name);\n  if (!p.startsWith(BASE + path.sep)) return res.status(404).end();\n  fs.readFile(p, () => res.end());\n});\n"),
		"path.js.relative":        pathApp("app.get('/file', (req, res) => {\n  const p = path.resolve(BASE, req.query.name);\n  const rel = path.relative(BASE, p);\n  if (rel.startsWith('..') || path.isAbsolute(rel)) return res.status(404).end();\n  fs.readFile(p, () => res.end());\n});\n"),
	}},
	"send file route parameter": {kind: "path_traversal_candidate", build: func(string, string) map[string]string {
		return pathApp("app.get('/files/:name', (req, res) => {\n  res.sendFile(path.join(BASE, req.params.name));\n});\n")
	}, place: map[string]map[string]string{
		"path.js.allowlist":        pathApp("app.get('/files/:name', (req, res) => {\n  const name = req.params.name;\n  if (!ALLOWED.includes(name)) return res.status(404).end();\n  res.sendFile(path.join(BASE, name));\n});\n"),
		"path.js.prefix_boundary":  pathApp("app.get('/files/:name', (req, res) => {\n  const p = path.resolve(BASE, req.params.name);\n  if (!p.startsWith(BASE + path.sep)) return res.status(404).end();\n  res.sendFile(p);\n});\n"),
		"path.js.relative":         pathApp("app.get('/files/:name', (req, res) => {\n  const p = path.resolve(BASE, req.params.name);\n  const rel = path.relative(BASE, p);\n  if (rel.startsWith('..') || path.isAbsolute(rel)) return res.status(404).end();\n  res.sendFile(p);\n});\n"),
		"path.js.single_component": pathApp("app.get('/files/:name', (req, res) => {\n  const name = req.params.name;\n  if (name.includes('/') || name.includes('\\\\') || name.includes('..')) return res.status(404).end();\n  res.sendFile(path.resolve(BASE, name));\n});\n"),
		"path.js.framework_root":   pathApp("app.get('/files/:name', (req, res) => {\n  res.sendFile(req.params.name, { root: '/srv/public' });\n});\n"),
	}},
	"archive extraction": {kind: "path_traversal_candidate", build: func(string, string) map[string]string {
		return admZipApp("0.4.7")
	}, place: map[string]map[string]string{"path.js.library_entry_check": admZipApp("0.5.16")}},
	"next upload": {kind: "path_traversal_candidate", build: func(string, string) map[string]string {
		return nextUploadRoute("  await writeFile(join(BASE, file.name), data);\n")
	}, place: map[string]map[string]string{
		"path.js.component_sanitizer": nextUploadRoute("  const safe = file.name.replace(/[^a-zA-Z0-9_-]/g, '_');\n  await writeFile(join(BASE, safe), data);\n"),
		"path.js.allowlist":           nextUploadRoute("  const name = file.name;\n  if (!ALLOWED.includes(name)) return new Response(null, { status: 404 });\n  await writeFile(join(BASE, name), data);\n"),
		"path.js.prefix_boundary":     nextUploadRoute("  const p = resolve(BASE, file.name);\n  if (!p.startsWith(BASE + sep)) return new Response(null, { status: 404 });\n  await writeFile(p, data);\n"),
		"path.js.relative":            nextUploadRoute("  const p = resolve(BASE, file.name);\n  const rel = path.relative(BASE, p);\n  if (rel.startsWith('..') || path.isAbsolute(rel)) return new Response(null, { status: 404 });\n  await writeFile(p, data);\n"),
	}},
	"next html response": {kind: "xss_candidate", client: true, raw: "name", build: nextHTML, recognized: serverHTMLRows},
	"redirect": {kind: "open_redirect_candidate", build: func(string, string) map[string]string {
		return map[string]string{"app.js": expressApp("app.get('/continue', (req, res) => {\n  res.redirect(req.query.next);\n});\n")}
	}, judged: []string{"redirect.js.parsed-origin-compare"}, place: map[string]map[string]string{
		"redirect.js.fixed-origin": {"app.js": expressApp("app.get('/continue', (req, res) => {\n  res.redirect('/account/' + req.query.next);\n});\n")},
		"redirect.js.fixed-prefix": {"app.js": expressApp("app.get('/continue', (req, res) => {\n  res.redirect('https://site.example/account/' + req.query.next);\n});\n")},
	}},
}

// nextRoute is a Next.js app-router handler in a project that declares next.
func nextRoute(file, body string) map[string]string {
	return map[string]string{
		"package.json":  `{"dependencies": {"next": "15.2.2", "react": "19.2.0"}}`,
		"tsconfig.json": `{"compilerOptions": {"paths": {"@/*": ["./*"]}}}`,
		file:            body,
	}
}

const nextUpload = "import { writeFile } from 'fs/promises';\nimport path, { join, resolve, sep } from 'path';\nconst BASE = '/srv/uploads';\nconst ALLOWED = ['report.pdf', 'terms.pdf'];\nexport async function POST(request: Request) {\n  const form = await request.formData();\n  const file = form.get('file') as File;\n  const data = Buffer.from(await file.arrayBuffer());\nBODY}\n"

func nextUploadRoute(body string) map[string]string {
	return nextRoute("app/api/upload/route.ts", strings.Replace(nextUpload, "BODY", body, 1))
}

func nextHTML(imports, value string) map[string]string {
	return nextRoute("app/api/greet/route.ts", imports+"export async function GET(request: Request) {\n  const name = new URL(request.url).searchParams.get('name');\n  return new Response(`<p>${"+value+"}</p>`, { headers: { 'Content-Type': 'text/html' } });\n}\n")
}

func admZipApp(version string) map[string]string {
	return map[string]string{
		"package.json": `{"dependencies": {"express": "4.21.2", "adm-zip": "` + version + `"}}`,
		"app.js":       expressApp("const AdmZip = require('adm-zip');\napp.post('/import', (req, res) => {\n  const zip = new AdmZip(req.files.archive.data);\n  zip.extractAllTo('/srv/imports', true);\n  res.send('ok');\n});\n"),
	}
}

// TestProtectionFormsRescan: for each synthetic finding, the saved list of
// recognized forms is exactly the forms the fixture writes, and each one,
// written at the reported operation, makes a rescan record the protection.
func TestProtectionFormsRescan(t *testing.T) {
	for name, fixture := range formFixtures {
		t.Run(name, func(t *testing.T) {
			_, report := scanFiles(t, fixture.build("", fixture.raw))
			uses := usesOfKind(report, fixture.kind)
			if len(uses) != 1 {
				t.Fatalf("%d %s records", len(uses), fixture.kind)
			}
			if x, ok := uses[0]["xss"].(obj); ok && slices.Contains([]any{"encoded", "sanitized"}, x["protection"]) {
				t.Fatalf("the finding is already protected: %v", x["protection_reason"])
			}
			p := uses[0]["protection_forms"].(obj)
			want := append(slices.Clone(fixture.recognized), slices.Collect(maps.Keys(fixture.place))...)
			slices.Sort(want)
			if got := stringList(p["recognized"]); !slices.Equal(got, want) {
				t.Fatalf("recognized %v, want %v", got, want)
			}
			judged := fixture.judged
			if judged == nil {
				judged = []string{}
			}
			if got := stringList(p["judged"]); !slices.Equal(got, judged) {
				t.Fatalf("judged %v, want %v", got, judged)
			}
			for _, id := range want {
				row := savedRow(t, report, id)
				t.Run(id, func(t *testing.T) {
					_, rescan := scanFiles(t, fixture.files(id))
					recordsProtection(t, rescan, fixture.kind, row)
				})
			}
		})
	}
}

// TestProtectionFormsUnknownContext: an output whose context the scanner did
// not establish lists no recognized form and says so in its action.
func TestProtectionFormsUnknownContext(t *testing.T) {
	_, report := scanFiles(t, map[string]string{"app.js": expressApp("app.get('/a', (req, res) => res.render(req.query.view, { name: req.query.name }));\n")})
	uses := usesOfKind(report, "xss_candidate")
	if len(uses) == 0 {
		t.Fatal("no XSS record")
	}
	for i, u := range uses {
		p := u["protection_forms"].(obj)
		if p["context_source"] != "none" || len(p["recognized"].([]any)) != 0 || len(p["not_recognized"].([]any)) == 0 {
			t.Fatalf("unknown context lists %v", p)
		}
		_ = i
	}
	found := false
	for _, f := range report["findings"].([]any) {
		for _, a := range f.(obj)["recommendations"].(obj)["actions"].([]any) {
			found = found || strings.HasPrefix(a.(string), "The scanner did not establish this operation's context")
		}
	}
	if !found {
		t.Fatal("the action does not say that no recognized form is listed")
	}
}

// TestScanPacketProtectionForms is AC-5 over real scanner output: the Agent
// accepts the new fields, expands each listed ID to its saved row, shows null
// for a use without the field, accepts an older report without the fields and
// rejects a report whose rows do not match its lists.
func TestScanPacketProtectionForms(t *testing.T) {
	dir, report := scanFiles(t, map[string]string{"app.js": expressApp("app.get('/greet', (req, res) => {\n  res.send(`<p>${req.query.name}</p>`);\n});\napp.post('/login', (req, res) => {\n  console.log(req.body.password);\n  res.send('ok');\n});\n")})
	ids := intakeWorkIDs(t, dir)
	packets := runScanPacket(t, packetRequest(intakeRequest(dir), "work_ids", sortedValues(ids)...), 0)["packets"].([]any)
	byKind := map[string]obj{}
	for _, p := range packets {
		byKind[p.(obj)["kind"].(string)] = p.(obj)
	}
	xss := byKind["xss_candidate"]
	if xss == nil || byKind["log_sink_candidate"] == nil {
		t.Fatalf("packets %v", slices.Collect(maps.Keys(byKind)))
	}
	if byKind["log_sink_candidate"]["protection_forms"] != nil {
		t.Fatal("a use without the field has a packet value")
	}
	view := xss["protection_forms"].(obj)
	if view["catalog_sha256"] != report["protection_form_catalog"].(obj)["sha256"] || view["context_source"] != "xss_output_context" {
		t.Fatalf("packet view %v", view)
	}
	for _, basis := range []string{"recognized", "judged", "not_recognized"} {
		saved := stringList(usesOfKind(report, "xss_candidate")[0]["protection_forms"].(obj)[basis])
		rows := view[basis].([]any)
		if len(rows) != len(saved) {
			t.Fatalf("%s: %d rows for %v", basis, len(rows), saved)
		}
		for i, r := range rows {
			row, want := r.(obj), savedRow(t, report, saved[i])
			for _, field := range []string{"id", "summary", "form", "example", "environment", "effect", "needs_model", "limit"} {
				if row[field] != want[field] {
					t.Fatalf("%s %s: %v != %v", saved[i], field, row[field], want[field])
				}
			}
			if basis == "recognized" && (row["example"] == "" || row["limit"] == "") {
				t.Fatalf("%s carries no example or limit", saved[i])
			}
		}
	}

	_, m := savedScanObject(t, dir, "scan-run.json")
	older := func(r obj) {
		delete(r, "protection_form_catalog")
		for _, u := range r["uses"].([]any) {
			delete(u.(obj), "protection_forms")
		}
	}
	for name, tc := range map[string]struct {
		mutate func(obj)
		want   int
	}{
		"older report": {older, 0},
		"missing row":  {func(r obj) { c := r["protection_form_catalog"].(obj); c["rows"] = c["rows"].([]any)[1:] }, 1},
		"unsorted rows": {func(r obj) {
			rows := r["protection_form_catalog"].(obj)["rows"].([]any)
			rows[0], rows[1] = rows[1], rows[0]
		}, 1},
		"no catalog":     {func(r obj) { delete(r, "protection_form_catalog") }, 1},
		"null catalog":   {func(r obj) { r["protection_form_catalog"] = nil }, 1},
		"digest":         {func(r obj) { r["protection_form_catalog"].(obj)["sha256"] = "00" }, 1},
		"unknown source": {func(r obj) { usesOfKind(r, "xss_candidate")[0]["protection_forms"].(obj)["context_source"] = "guess" }, 1},
	} {
		t.Run(name, func(t *testing.T) {
			_, r := savedScanObject(t, dir, "findings.json")
			tc.mutate(r)
			pair := writeScanPair(t, scanJSON(t, r), m)
			runScanInspect(t, intakeRequest(pair), tc.want)
			if tc.want == 0 {
				for _, p := range runScanPacket(t, packetRequest(intakeRequest(pair), "work_ids", sortedValues(intakeWorkIDs(t, pair))...), 0)["packets"].([]any) {
					if p.(obj)["protection_forms"] != nil {
						t.Fatal("an older report has a packet value")
					}
				}
			}
		})
	}
}

// TestProtectionFormsMarkupBuiltValue: where a request value is placed inside
// markup built from strings before it reaches an output the scanner labels as
// a whole, the context is not established, so no recognized form is listed.
// The whole-value twins of each place list forms (TestProtectionFormsRescan).
func TestProtectionFormsMarkupBuiltValue(t *testing.T) {
	q := "new URLSearchParams(location.search).get('q')"
	dom := func(body string) map[string]string {
		return map[string]string{"browser.js": "const v = " + q + ";\n" + body}
	}
	for name, files := range map[string]map[string]string{
		"concatenated href":                 dom("document.getElementById('p').innerHTML = '<a href=\"' + v + '\">x</a>';\n"),
		"concatenated attribute":            dom("document.getElementById('p').innerHTML = '<a title=\"' + v + '\">x</a>';\n"),
		"concatenated handler":              dom("document.querySelector('#p').innerHTML = '<b onclick=\"' + v + '\">x</b>';\n"),
		"template attribute":                dom("document.getElementById('p').innerHTML = `<a title=\"${v}\">x</a>`;\n"),
		"template url":                      dom("document.getElementById('p').outerHTML = `<a href=\"${v}\">x</a>`;\n"),
		"local built":                       dom("const h = '<a href=\"' + v + '\">x</a>';\ndocument.getElementById('p').innerHTML = h;\n"),
		"local built by +=":                 dom("let h = '<a href=\"';\nh += v;\nh += '\">x</a>';\ndocument.getElementById('p').innerHTML = h;\n"),
		"helper builds markup":              dom("const link = (u) => '<a href=\"' + u + '\">x</a>';\ndocument.getElementById('p').innerHTML = link(v);\n"),
		"insertAdjacentHTML":                dom("document.body.insertAdjacentHTML('beforeend', '<b onclick=\"' + v + '\">x</b>');\n"),
		"document.write":                    dom("document.write('<a href=\"' + v + '\">x</a>');\n"),
		"response prefix in a variable":     {"app.js": expressApp("app.get('/a', (req, res) => {\n  const pre = '<a href=\"';\n  res.send(pre + req.query.q + '\">x</a>');\n});\n")},
		"response template prefix variable": {"app.js": expressApp("app.get('/a', (req, res) => {\n  const pre = '<a href=\"';\n  res.send(`${pre}${req.query.q}\">x</a>`);\n});\n")},
		"response local built":              {"app.js": expressApp("app.get('/a', (req, res) => {\n  const h = '<a href=\"' + req.query.q + '\">x</a>';\n  res.send(`<div>${h}</div>`);\n});\n")},
		"ejs locals built":                  view("ejs", "<p><%- name %></p>\n")("", "'<a href=\"' + req.query.q + '\">x</a>'"),
		"hbs locals built":                  view("hbs", "<p>{{{name}}}</p>\n")("", "`<a href=\"${req.query.q}\">x</a>`"),
		"vue value built":                   vueRaw("", "'<a href=\"' + "+q+" + '\">x</a>'"),
		"react value built":                 reactRaw("", "'<a href=\"' + RAW + '\">x</a>'"),
	} {
		t.Run(name, func(t *testing.T) {
			_, report := scanFiles(t, files)
			uses := usesOfKind(report, "xss_candidate")
			if len(uses) == 0 {
				t.Fatal("no XSS record")
			}
			for _, u := range uses {
				p := u["protection_forms"].(obj)
				if len(p["recognized"].([]any)) != 0 || p["context_source"] != "none" {
					t.Fatalf("%v at %v lists %v from %v", u["sink"].(obj)["text"], u["xss"].(obj)["output_context"], p["recognized"], p["context_source"])
				}
			}
		})
	}
}

// TestProtectionFormsReactInNextManifest: a manifest that declares next
// withholds the React text-child row even without a Next.js entry.
func TestProtectionFormsReactInNextManifest(t *testing.T) {
	files := reactRaw("", "RAW")
	files["package.json"] = `{"dependencies": {"next": "15.2.2", "react": "19.2.0"}}`
	_, report := scanFiles(t, files)
	for _, u := range usesOfKind(report, "xss_candidate") {
		if slices.Contains(stringList(u["protection_forms"].(obj)["recognized"]), "xss.js.react-text-child") {
			t.Fatal("React text child listed in a project whose manifest declares next")
		}
	}
}

// TestProtectionFormsUnsafePositions: inside an attribute that holds a URL or
// script, or inside a string or comment of a script, an encoder or the script
// escape is recorded as protection but is not safe, so nothing is listed.
func TestProtectionFormsUnsafePositions(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"object data":                 response(`<object data="VALUE"></object>`)("", "req.query.u"),
		"svg xlink:href":              response(`<svg><a xlink:href="VALUE">x</a></svg>`)("", "req.query.u"),
		"meta refresh":                response(`<meta http-equiv="refresh" content="0;url=VALUE">`)("", "req.query.u"),
		"concatenated data":           {"app.js": expressApp("app.get('/a', (req, res) => {\n  res.send('<object data=\"' + req.query.u + '\"></object>');\n});\n")},
		"view object data":            view("ejs", "<object data=\"<%- name %>\"></object>\n")("", "req.query.u"),
		"script double quotes":        response(`<script>const data = "VALUE";</script>`)("", "req.query.q"),
		"script single quotes":        response(`<script>const data = 'VALUE';</script>`)("", "req.query.q"),
		"script line comment":         response("<script>// VALUE\n</script>")("", "req.query.q"),
		"script inside JSON.parse":    response(`<script>const data = JSON.parse('VALUE');</script>`)("", "req.query.q"),
		"script template literal":     {"app.js": expressApp("app.get('/a', (req, res) => {\n  res.send('<script>var s = `(' + req.query.q + ')`;</script>');\n});\n")},
		"script regex literal":        {"app.js": expressApp("app.get('/a', (req, res) => {\n  res.send('<script>var r = /^(' + req.query.q + ')$/;</script>');\n});\n")},
		"script earlier statement":    response(`<script>init(); var data = VALUE;</script>`)("", "req.query.q"),
		"script earlier value":        {"app.js": expressApp("app.get('/a', (req, res) => {\n  res.send(`<script>var a = ${req.query.a}; var b = ${req.query.b};</script>`);\n});\n")},
		"script call argument":        response(`<script>render(VALUE);</script>`)("", "req.query.q"),
		"template replace":            {"app.js": expressApp("const T = '<a href=\"VALUE\">x</a>';\napp.get('/a', (req, res) => {\n  res.send(`<div>${T.replace('VALUE', req.query.q)}</div>`);\n});\n")},
		"browser template replace":    {"browser.js": "const T = '<a href=\"VALUE\">x</a>';\ndocument.body.innerHTML = T.replace('VALUE', new URLSearchParams(location.search).get('q'));\n"},
		"browser innerHTML +=":        {"browser.js": "document.body.innerHTML += new URLSearchParams(location.search).get('q');\n"},
		"url after javascript scheme": response(`<a href="javascript:VALUE">x</a>`)("", "req.query.q"),
		"url before a colon":          response(`<a href="VALUE:x">x</a>`)("", "req.query.q"),
		"url after an entity":         response(`<a href="javascript&#58;VALUE">x</a>`)("", "req.query.q"),
		"unquoted href scheme":        response(`<a href=javascript:VALUE>x</a>`)("", "req.query.q"),
		"view url after scheme":       view("ejs", "<a href=\"javascript:<%- name %>\">x</a>\n")("", "req.query.q"),
		"array join":                  {"app.js": expressApp("app.get('/a', (req, res) => {\n  res.send(`<div>${['<a href=\"', req.query.q, '\">x</a>'].join('')}</div>`);\n});\n")},
	} {
		t.Run(name, func(t *testing.T) {
			_, report := scanFiles(t, files)
			uses := usesOfKind(report, "xss_candidate")
			if len(uses) == 0 {
				t.Fatal("no XSS record")
			}
			for _, u := range uses {
				if got := stringList(u["protection_forms"].(obj)["recognized"]); len(got) != 0 {
					t.Fatalf("%v at %v lists %v", u["sink"].(obj)["text"], u["xss"].(obj)["output_context"], got)
				}
			}
		})
	}
}
