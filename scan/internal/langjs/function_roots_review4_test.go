package langjs

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestFunctionRootBrowserFile: code for the browser is a 'use client' file or a plain
// script of the browser, which uses window or document and loads no module. A server file
// that checks for a window, imports react or next/navigation, or hands a function to a
// headless browser keeps its records.
func TestFunctionRootBrowserFile(t *testing.T) {
	r := scanAll(t, map[string]string{
		"iso.js": "const axios = require('axios');\nconst isServer = typeof window === 'undefined';\n" +
			"exports.fetchFor = async (msg) => { const r = await axios.get(msg.url); return r.data; };\n",
		"scrape.js": "const puppeteer = require('puppeteer');\nconst axios = require('axios');\n" +
			"exports.scrape = async (job) => {\n  const page = await (await puppeteer.launch()).newPage();\n  const title = await page.evaluate(() => document.title);\n" +
			"  const r = await axios.get(job.data.callback);\n  return title + r.data;\n};\n",
		"data.ts":    "import { cache } from 'react';\nimport axios from 'axios';\nexport async function hook(msg: { url: string }) { const r = await axios.get(msg.url); return r.data; }\n",
		"actions.ts": "import { redirect } from 'next/navigation';\nimport axios from 'axios';\nexport async function onMessage(msg: { url: string }) { await axios.get(msg.url); }\n",
		// Code for the browser: the file says so, or it is a plain script of the browser.
		"client.tsx": "'use client'\nimport axios from 'axios';\nexport async function load(msg: { url: string }) { const r = await axios.get(msg.url); return r.data; }\n",
		"page.js":    "function show(msg) { fetch(msg.url).then((r) => r.text()).then((t) => { document.title = t; }); }\nwindow.show = show;\n",
	})
	const want = "function fetchFor (iso.js:3), function hook (data.ts:3), function onMessage (actions.ts:3), function scrape (scrape.js:3)"
	if got := recordsOf(r, "ssrf_candidate"); got != want {
		t.Errorf("SSRF records %q, want %q", got, want)
	}
}

// TestFunctionRootPrivateMethod: #name is indexed like any member name, so this.#run(job)
// resolves. A private method that its class names, but whose call is not resolved, is
// read in its own function with work_limit: it is no dead code.
func TestFunctionRootPrivateMethod(t *testing.T) {
	r := scanAll(t, map[string]string{"jobs.js": runHeader + "import { Worker } from 'bullmq';\n" +
		"export class Jobs {\n  #run(job) { exec('run ' + job.data.cmd); }\n  start() { new Worker('q', (job) => this.#run(job)); }\n}\n" +
		"export class Other {\n  #go(job) { exec('go ' + job.data.cmd); }\n  static start(other) { new Worker('q', (job) => other.#go(job)); }\n}\n" +
		"export class Dead {\n  #never(job) { exec('never ' + job.data.cmd); }\n}\n"})
	if got := commandRecords(r); got != "function (no name) (jobs.js:5), function Other.#go (jobs.js:8)" {
		t.Errorf("records %q, want the worker of Jobs and #go", got)
	}
	if got := recordsOf(r, "command_execution_candidate"); !strings.Contains(got, "function Other.#go (jobs.js:8) +work_limit") {
		t.Errorf("records %q, want #go with work_limit", got)
	}
}

// TestFunctionRootAroundEvidence: a record of a root shows of the function around it only
// its head and the statements that declare names the root uses, within 40 lines (aroundLines);
// the root itself is whole. The record of the route that the root stands in keeps its
// whole handler.
func TestFunctionRootAroundEvidence(t *testing.T) {
	src := runHeader + "import bus from 'bus';\nexport function setup(prefix) {\n  const tool = 'tool ' + prefix;\n  const unused = 1;\n"
	for i := range 60 {
		src += fmt.Sprintf("  bus.on('e%d', (m) => { exec(tool + m.cmd%d); });\n", i, i)
	}
	src += "}\n"
	r := scanAll(t, map[string]string{"a.js": src})
	if len(r.Uses) != 60 {
		t.Fatalf("%d records, want 60", len(r.Uses))
	}
	for _, u := range r.Uses {
		lines, texts := 0, []string{}
		for _, e := range u.Context {
			if strings.HasSuffix(e.Kind, "invoked_callable") && e.Span.StartLine <= 3 {
				lines += e.Span.EndLine - e.Span.StartLine + 1
				texts = append(texts, e.Text)
			}
		}
		for _, e := range u.Context {
			if strings.HasSuffix(e.Kind, "invoked_callable") && e.Span.StartLine >= 4 && e.Span.EndLine <= 5 {
				lines += e.Span.EndLine - e.Span.StartLine + 1
				texts = append(texts, e.Text)
			}
		}
		if lines > 40 || !slices.Contains(texts, "export function setup(prefix) {") && !slices.Contains(texts, "function setup(prefix) {") ||
			!slices.Contains(texts, "const tool = 'tool ' + prefix;") || slices.Contains(texts, "const unused = 1;") {
			t.Fatalf("evidence of the function around the root: %d lines %q", lines, texts)
		}
		for _, e := range u.Context {
			if e.Span.EndLine-e.Span.StartLine > 40 {
				t.Fatalf("evidence %s of lines %d-%d", e.Kind, e.Span.StartLine, e.Span.EndLine)
			}
		}
	}
	// A route reads a root in its handler with its own values: its record shows the
	// whole handler.
	const app = "const express = require('express'); const { exec } = require('child_process'); const bus = require('bus'); const app = express();\n"
	r = scanAll(t, map[string]string{"a.js": app + "app.get('/watch', (req, res) => {\n  const c = req.query.c;\n  bus.on('job', (msg) => { exec('run ' + c + msg.cmd); });\n  res.send('ok');\n});\n"})
	for _, u := range r.Uses {
		whole := slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
			return strings.HasSuffix(e.Kind, "invoked_callable") && e.Span.StartLine == 2 && e.Span.EndLine == 6
		})
		if function := u.EntryID != "" && slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool { return e.ID == u.EntryID && e.Kind == analysis.FunctionEntryKind }); u.Kind == "command_execution_candidate" && whole == function {
			t.Errorf("record of %s: whole handler %v", u.EntryID, whole)
		}
	}
}

// TestFunctionLimitRecordsLeftOut: records that the limit of function entries leaves out
// at the end are counted in its gap, also when all of them stand in one function.
func TestFunctionLimitRecordsLeftOut(t *testing.T) {
	maxFunctionRoots = 5
	defer func() { maxFunctionRoots = analysis.MaxFunctionEntries }()
	src := runHeader + "import bus from 'bus';\nfunction setup() {\n"
	for i := range 8 {
		src += fmt.Sprintf("  bus.on('e%d', (m) => { exec('x%d ' + m.cmd); });\n", i, i)
	}
	src += "}\nsetup();\n"
	r := scanAll(t, map[string]string{"a.js": src})
	if len(r.Entries) != 5 || len(r.Uses) != 5 || !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool {
		return g.Kind == "work_limit" && strings.HasPrefix(g.Detail, "3 dangerous calls")
	}) {
		t.Errorf("%d entries, %d records, gaps %v", len(r.Entries), len(r.Uses), r.Gaps)
	}
}

// TestFunctionRootCallerCount: the gap of the cap counts the callers that the limit of
// callers left out, and names routes or functions. The record of the call's own function,
// which says that it has 40 callers, stays outside the cap of 4 and is not counted with the
// functions left out: 32 callers read, 4 with a record, 28 left out (review 5).
func TestFunctionRootCallerCount(t *testing.T) {
	src := runHeader + "import { on } from 'bus';\nfunction clean(dir) { exec('rm -rf ' + dir); }\n"
	for i := range 40 {
		src += fmt.Sprintf("on('e%d', (job) => clean(job.data.d%d));\n", i, i)
	}
	r := scanAll(t, map[string]string{"a.js": src})
	if !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool {
		return g.Kind == "work_limit" && g.Detail == "28 more functions that the project does not call reach this dangerous call, and 8 more callers on its way up were not read; each of 4 other routes or functions has a record"
	}) {
		t.Errorf("no gap that counts 28 functions and the 8 callers left out: %v", r.Gaps)
	}
	if got := recordsOf(r, "command_execution_candidate"); !strings.Contains(got, "function clean (a.js:3) +work_limit") {
		t.Fatalf("records %q, want the record of clean", got)
	}
	for _, u := range r.Uses {
		if gapKind(u.Gaps, "work_limit") && !slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return strings.Contains(g.Detail, "has 40 callers") }) {
			t.Errorf("record of clean: gaps %v, want the number of its callers", u.Gaps)
		}
	}
}

// TestFunctionRootNamedFsCompletion: a function handed by its name to a one-shot fs call
// that the template model reads whole is read under the route or root around it, with the
// other arguments.
func TestFunctionRootNamedFsCompletion(t *testing.T) {
	const app = "const express = require('express'); const fs = require('fs'); const { exec } = require('child_process'); const app = express();\n"
	r := scanAll(t, map[string]string{"a.js": app + "function after(err, data) { exec('p14 ' + data); }\napp.get('/m', (req, res) => { fs.readFile(req.query.p, after); res.end(); });\n" +
		"function after2(err, data) { exec('c14 ' + data); }\nexports.c14 = (p) => { fs.readFile(p, after2); };\n"})
	if got := commandRecords(r); got != "GET /m, function c14 (a.js:5)" {
		t.Errorf("records %q, want the route and c14", got)
	}
	if got := recordsOf(r, "command_execution_candidate"); strings.Contains(got, "work_limit") {
		t.Errorf("records %q, want no work_limit", got)
	}
}

// TestFunctionRootPackageNamedLikeLanguage: a method named like a callback of the
// language is the language's first, whatever it is called on (review 5 of pull request 284
// replaced the receiver rule of review 4). A dangerous call in the callback gets the record
// of the function around it when that has one; else the callback is read in its own
// function, with the question of its origin: the model sorts out a stream of a package from
// a fixed list or a folder that fs lists (JS-PATH-N01, juice-shop routes/languages.ts).
func TestFunctionRootPackageNamedLikeLanguage(t *testing.T) {
	for _, tt := range []struct{ name, source, want string }{
		{"a stream of a package", "const stream = require('kafka-streams').getKStream('topic');\nstream.forEach((msg) => { exec('k ' + msg.value); });\n", "function (no name) (a.js:3)"},
		{"a package by its name", "const bot = require('telegraf');\nbot.catch((err, ctx) => { exec('k ' + ctx.message.text); });\n", "function (no name) (a.js:3)"},
		{"fixed arguments", "const agenda = require('agenda');\nagenda.every('5 minutes', (job) => { exec('k ' + job.attrs.data.cmd); });\n", "function (no name) (a.js:3)"},
		{"a promise of a package", "const client = require('redis').createClient();\nclient.get('cmd').then((v) => { exec('k ' + v); });\n", "function (no name) (a.js:3)"},
		{"a literal", "exports.c = (job) => { [job.a, job.b].forEach((k) => exec('c ' + k)); };\n", "function c (a.js:2)"},
		{"a parameter", "exports.c = (job) => { job.items.map((k) => exec('c ' + k)); };\n", "function c (a.js:2)"},
		{"the runtime", "exports.c = (job) => { Object.keys(job).forEach((k) => exec('c ' + job[k])); };\n", "function c (a.js:2)"},
		{"a value made from a value", "const { readdir } = require('fs/promises');\nexports.c = async (dir) => { (await readdir(dir)).map((f) => exec('c ' + f)); };\n", "function c (a.js:3)"},
		{"a value of fs", "const { readdir } = require('fs/promises');\nexports.c = async () => { const files = await readdir('fixed'); files.map((f) => exec('c ' + f)); };\n", "function (no name) (a.js:3)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := recordsOf(scanAll(t, map[string]string{"a.js": runHeader + tt.source}), "command_execution_candidate"); got != tt.want {
				t.Errorf("records %q, want %q", got, tt.want)
			}
		})
	}
}
