package langjs

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// recordsOf names the entry of each record of a kind, with the limits that say why it was
// read: work_limit and function_origin_unread.
func recordsOf(r *analysis.AnalysisReport, kind string) string {
	names := map[string]string{}
	for _, e := range r.Entries {
		names[e.ID] = e.Name
	}
	var out []string
	for _, u := range r.Uses {
		if u.Kind != kind {
			continue
		}
		name := names[u.EntryID]
		if gapKind(u.Gaps, "work_limit") {
			name += " +work_limit"
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}

// TestFunctionRootRecordedCall: a call that a route records stays a starting point. A
// job that reaches it gets its own record: the route's record does not stand for it.
func TestFunctionRootRecordedCall(t *testing.T) {
	r := scanAll(t, map[string]string{
		"lib.js":    "const { exec } = require('child_process');\nfunction run(cmd) { exec('ls ' + cmd); }\nmodule.exports = { run };\n",
		"app.js":    "const express = require('express');\nconst { run } = require('./lib');\nconst app = express();\napp.get('/a', (req, res) => { run(req.query.d); res.send('ok'); });\napp.listen(3000);\n",
		"worker.js": "const { Worker } = require('jobs');\nconst { run } = require('./lib');\nnew Worker('jobs', async (job) => { run(job.data.dir); });\n",
	})
	if got := commandRecords(r); got != "GET /a, function (no name) (worker.js:3)" {
		t.Errorf("records %q, want the route and the worker", got)
	}
}

// TestFunctionRootRecordCap: each function that reaches a call has its own record, up to
// four; a gap counts the others. A function whose value takes the way through the
// parameter of another one, with the same steps after it, is covered by that one.
func TestFunctionRootRecordCap(t *testing.T) {
	src := "const { exec } = require('child_process');\nconst { on } = require('bus');\nfunction clean(dir) { exec('rm -rf ' + dir); }\n"
	for _, name := range []string{"a", "b", "c", "d", "e", "f"} {
		src += fmt.Sprintf("on('%s', (job) => clean(job.data.%s));\n", name, name)
	}
	r := scanAll(t, map[string]string{"jobs.js": src})
	if got := strings.Count(commandRecords(r), "function"); got != 4 {
		t.Errorf("records %q, want 4", commandRecords(r))
	}
	if !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool {
		return g.Kind == "work_limit" && strings.HasPrefix(g.Detail, "2 more functions")
	}) {
		t.Errorf("no gap that counts the 2 functions left out: %v", r.Gaps)
	}
	// The values of outer pass through the parameter of inner, with the same steps after
	// it: the record of outer carries those of inner too.
	r = scanAll(t, map[string]string{"a.js": runHeader + "export function inner(d) { exec('ls ' + d); }\nexport function outer(d) { inner(d); }\n"})
	if got := commandRecords(r); got != "function outer (a.js:3)" {
		t.Errorf("records %q, want only the one of outer", got)
	}
}

// TestFunctionRootLanguageCallback: a function of the project that the language calls,
// handed over by its name, is read as a call of the function around the hand-over.
func TestFunctionRootLanguageCallback(t *testing.T) {
	src := "const { exec } = require('child_process');\nconst fs = require('fs');\n" +
		"function handle(item) { exec('rm ' + item.path); }\nfunction later(p) { fs.readFileSync(p); }\nfunction done(r) { exec('echo ' + r.name); }\n" +
		"function tick(v) { exec('kill ' + v); }\n" +
		"module.exports.job = function job(data) {\n  data.items.forEach(handle);\n  setTimeout(later, 10, data.file);\n  data.pending.then(done);\n" +
		"  process.nextTick(tick, data.pid);\n};\n" +
		"handle({ path: 'tmp' });\n" // another caller passes fixed text
	r := scanAll(t, map[string]string{"jobs.js": src})
	if got := commandRecords(r); got != "function job (jobs.js:7), function job (jobs.js:7), function job (jobs.js:7)" {
		t.Errorf("command records %q, want handle, done and tick under job", got)
	}
	if got := recordsOf(r, "path_traversal_candidate"); got != "function job (jobs.js:7)" {
		t.Errorf("path records %q, want later under job", got)
	}
}

// TestFunctionRootUnreadWay: a call that a root or an entry leads to, but whose way was
// not read, is recorded in its own function with work_limit.
func TestFunctionRootUnreadWay(t *testing.T) {
	chain := runHeader + "function f0(x) { exec('ls ' + x); }\n"
	for i := 1; i < 12; i++ {
		chain += fmt.Sprintf("function f%d(x) { f%d(x); }\n", i, i-1)
	}
	chain += "process.on('message', (m) => f11(m.cmd));\n"
	many := runHeader + "function run(x) { exec('ls ' + x); }\n"
	for i := range 40 {
		many += fmt.Sprintf("function c%d(v) { run(v); }\n", i)
	}
	for i := range 39 {
		many += fmt.Sprintf("c%d('fixed%d');\n", i, i)
	}
	many += "process.on('message', (m) => c39(m.cmd));\n"
	for _, tt := range []struct{ name, source, want string }{
		{"a way longer than the limit", chain, "function f0 (a.js:2) +work_limit"},
		{"more callers than the limit", many, "function run (a.js:2) +work_limit"},
		{"call and apply", runHeader + "function run(x) { exec('ls ' + x); }\nfunction go(y) { exec('cat ' + y); }\nprocess.on('message', (m) => { run.call(null, m.cmd); });\nprocess.on('exit', (m) => { go.apply(null, [m.cmd]); });\n",
			"function go (a.js:3) +work_limit, function run (a.js:2) +work_limit"},
		{"a helper that is read gives no limit", runHeader + "function run(x) { exec('ls ' + x); }\nprocess.on('message', (m) => { run(m.cmd); });\n", "function (no name) (a.js:3)"},
		{"fixed text gives nothing", runHeader + "function run(x) { exec('ls ' + x); }\nprocess.on('message', () => { run('x'); });\n", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := recordsOf(scanAll(t, map[string]string{"a.js": tt.source}), "command_execution_candidate"); got != tt.want {
				t.Errorf("records %q, want %q", got, tt.want)
			}
		})
	}
}

// TestFunctionRootAllKinds: every kind but a field without a check and a log without a
// sensitive value, as in Python. The second parameter can be the response, as in a route
// known by its shape.
func TestFunctionRootAllKinds(t *testing.T) {
	r := scanAll(t, map[string]string{"app.js": "function page(req, res) { res.send('<p>' + req.query.q + '</p>'); }\nfunction go(req, res) { res.redirect(req.query.next); }\nmodule.exports = { page, go };\n"})
	if got := recordsOf(r, "xss_candidate"); got != "function page (app.js:1)" {
		t.Errorf("XSS records %q, want page", got)
	}
	if got := recordsOf(r, "open_redirect_candidate"); got != "function go (app.js:2)" {
		t.Errorf("redirect records %q, want go", got)
	}
}

// TestFunctionRootLimitsInEachRecord: each record of a function entry has the limits of the
// entry in its own gaps, also a SQL text record, whose family judges them apart. A method
// found by its name only has a limit of its own.
func TestFunctionRootLimitsInEachRecord(t *testing.T) {
	r := scanAll(t, map[string]string{"q.js": "const { Pool } = require('pg');\nconst pool = new Pool();\n" +
		"module.exports = { one: (args) => pool.query(\"SELECT * FROM u WHERE id = '\" + args.id + \"'\"), two: (args) => pool.query('SELECT * FROM u WHERE id = $1', [args.id]) };\n"})
	n := 0
	for _, u := range r.Uses {
		if u.Kind == "sql_query_candidate" {
			n++
			if !gapKind(u.Gaps, analysis.FunctionOriginGap) {
				t.Errorf("%s has no %s in its gaps: %s", u.Sink.Text, analysis.FunctionOriginGap, gapKinds(u.Gaps))
			}
		}
	}
	if n != 2 {
		t.Errorf("%d SQL records, want 2", n)
	}
	r = scanAll(t, map[string]string{
		"files.js": runHeader + "class Files { list(d) { exec('ls ' + d); } }\nmodule.exports = new Files();\n",
		"job.js":   "const files = require('./files');\nexport function job(d) { files.list(d); }\n",
	})
	if got := commandRecords(r); got != "function job (job.js:2)" {
		t.Errorf("records %q, want job", got)
	}
	for _, u := range r.Uses {
		if u.Kind == "command_execution_candidate" && (!byName(u) || gapKind(u.Gaps, analysis.FunctionOriginGap) && slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool {
			return strings.Contains(g.Detail, "name of the method") && g.Kind != "callee_by_name"
		})) {
			t.Errorf("record through a method found by its name: gaps %s, want callee_by_name", gapKinds(u.Gaps))
		}
	}
}

// byName reports a record through a method that was found by its name only. A family can
// judge the limit apart, as SQL text does.
func byName(u analysis.CandidateUse) bool {
	gaps := u.Gaps
	if c := u.Completeness; c != nil {
		gaps = slices.Concat(gaps, c.Blockers, c.Judged, c.Coverage)
	}
	return gapKind(gaps, "callee_by_name")
}

// TestFunctionRootInKnownHandler: a function that the handler of a known entry hands to a
// package is a root of its own: the package calls it with data of its own. The entry keeps
// its own records; the root has a record only for the values of its own parameters.
func TestFunctionRootInKnownHandler(t *testing.T) {
	const app = "const express = require('express'); const { exec } = require('child_process'); const bus = require('bus'); const app = express();\n"
	for _, tt := range []struct{ name, source, want string }{
		{"written in the argument", "app.get('/watch', (req, res) => {\n  bus.on('job', (msg) => { exec('run ' + msg.cmd); });\n  res.send('ok');\n});\n", "function (no name) (a.js:3)"},
		{"named and handed over", "app.get('/watch', (req, res) => {\n  function onJob(msg) { exec('run ' + msg.cmd); }\n  bus.on('job', onJob);\n  res.send('ok');\n});\n", "function onJob (a.js:3)"},
		{"values of the route only", "app.get('/watch', (req, res) => {\n  bus.on('job', (msg) => { exec('run ' + req.query.cmd); });\n  res.send('ok');\n});\n", "GET /watch"},
		{"values of both", "app.get('/watch', (req, res) => {\n  bus.on('job', (msg) => { exec('run ' + req.query.cmd + msg.cmd); });\n  res.send('ok');\n});\n", "GET /watch, function (no name) (a.js:3)"},
		{"a callback of the language stays the route's", "app.get('/watch', (req, res) => {\n  req.query.list.forEach((item) => { exec('run ' + item); });\n  res.send('ok');\n});\n", "GET /watch"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := commandRecords(scanAll(t, map[string]string{"a.js": app + tt.source})); got != tt.want {
				t.Errorf("records %q, want %q", got, tt.want)
			}
		})
	}
	// A resolver of a resolver map is a root itself; a function that it hands to a package
	// is one too.
	r := scanAll(t, map[string]string{"schema.js": "const { exec } = require('child_process');\nconst { ApolloServer, gql } = require('apollo-server');\nconst bus = require('bus');\n" +
		"const typeDefs = gql`type Query { watch(name: String): String }`;\n" +
		"const resolvers = { Query: { watch: (_, args) => {\n  bus.on('job', (msg) => { exec('run ' + msg.cmd); });\n  return args.name;\n} } };\n" +
		"new ApolloServer({ typeDefs, resolvers }).listen();\n"})
	if got := commandRecords(r); !strings.Contains(got, "function (no name) (schema.js:6)") {
		t.Errorf("records %q, want the function handed over in the resolver", got)
	}
}

// TestFunctionRootNodeModuleCallback: only a one-shot callback of fs, zlib, crypto or timers
// is a callback of the language, read under the function around it, in a route or anywhere
// else. Every other callback of Node, one of a package and one of a value of the project
// stays a root.
func TestFunctionRootNodeModuleCallback(t *testing.T) {
	const app = "const express = require('express'); const { exec } = require('child_process'); const app = express();\n"
	for _, tt := range []struct{ name, source, want string }{
		{"fs in a route", "const fs = require('fs');\napp.get('/w', (req, res) => {\n  fs.writeFile('/tmp/x', 'd', (err) => { exec('echo ' + req.query.n + err); });\n});\n", "GET /w"},
		{"node:fs, imported by name", "const { writeFile } = require('node:fs');\napp.get('/w', (req, res) => {\n  writeFile('/tmp/x', 'd', (err) => { exec('echo ' + req.query.n + err); });\n});\n", "GET /w"},
		{"require on the spot", "app.get('/w', (req, res) => {\n  require('fs').readFile('/tmp/x', (err, data) => { exec('echo ' + req.query.n + data); });\n});\n", "GET /w"},
		{"fs outside of all routes", "const fs = require('fs');\nfs.readFile('/tmp/x', (err, data) => { exec('echo ' + data); });\n", "function (no name) (a.js:3)"},
		{"an emitter of events", "const EventEmitter = require('events');\nconst bus = new EventEmitter();\nbus.on('job', (msg) => { exec('run ' + msg.cmd); });\n", "function (no name) (a.js:4)"},
		{"an emitter of node:events in a route", "const { EventEmitter } = require('node:events');\nconst bus = new EventEmitter();\napp.get('/w', (req, res) => {\n  bus.on('job', (msg) => { exec('run ' + msg.cmd); });\n});\n", "function (no name) (a.js:5)"},
		{"an emitter made on the spot", "const bus = new (require('events'))();\nbus.on('job', (msg) => { exec('run ' + msg.cmd); });\n", "function (no name) (a.js:3)"},
		{"a subclass of the project", "const EventEmitter = require('events');\nclass Bus extends EventEmitter {}\nconst bus = new Bus();\nbus.on('job', (msg) => { exec('run ' + msg.cmd); });\n", "function (no name) (a.js:5)"},
		{"an emitter of a package", "const bus = require('bus');\napp.get('/w', (req, res) => {\n  bus.on('job', (msg) => { exec('run ' + msg.cmd); });\n});\n", "function (no name) (a.js:4)"},
		{"a server of http", "const http = require('http');\nhttp.createServer((req, res) => { exec('ls ' + req.url); }).listen(3000);\n", "function (no name) (a.js:3)"},
		{"a socket of node:dgram", "const dgram = require('node:dgram');\nconst udp = dgram.createSocket('udp4');\nudp.on('message', (msg) => { exec('udp ' + msg); });\n", "function (no name) (a.js:4)"},
		{"an emitter of another file", "const bus = require('./bus');\nbus.on('job', (msg) => { exec('run ' + msg.cmd); });\n", "function (no name) (a.js:3)"},
		// Review 3: what Node calls with data that the project does not give it stays a root.
		{"util.deprecate, exported", "const util = require('util');\nexports.clean = util.deprecate(function clean(dir) { exec('rm -rf ' + dir); }, 'old');\n", "function clean (a.js:3)"},
		{"promisify, exported", "const { promisify } = require('node:util');\nconst runAsync = promisify(function run(cmd, cb) { exec('sh -c ' + cmd, cb); });\nmodule.exports = { runAsync };\n", "function run (a.js:3)"},
		{"process of require, on message", "const process = require('process');\nprocess.on('message', (m) => { exec('run ' + m.cmd); });\n", "function (no name) (a.js:3)"},
		{"readline, on line", "const readline = require('readline');\nconst rl = readline.createInterface({ input: process.stdin });\nrl.on('line', (line) => { exec('ls ' + line); });\n", "function (no name) (a.js:4)"},
		{"a stream fed by req.pipe", "const { PassThrough } = require('stream');\napp.post('/p', (req, res) => {\n  const pass = new PassThrough();\n  req.pipe(pass);\n  pass.on('data', (c) => { exec('p ' + c); });\n  res.send('ok');\n});\n", "function (no name) (a.js:6)"},
		{"fs.watch", "const fs = require('fs');\nfs.watch('/uploads', (event, name) => { exec('scan ' + name); });\n", "function (no name) (a.js:3)"},
		{"a stream of fs", "const fs = require('fs');\nfs.createReadStream('/var/q').on('data', (chunk) => { exec('do ' + chunk); });\n", "function (no name) (a.js:3)"},
		{"fs result kept", "const fs = require('fs');\nconst w = fs.watchFile('/q', (cur) => { exec('do ' + cur.size); });\n", "function (no name) (a.js:3)"},
		// An inline callback of the language gets the receiver and the other arguments, as a
		// named one does.
		{"setTimeout inline", "module.exports = function c(file) { setTimeout((f) => { exec('c ' + f); }, 10, file); };\n", "function c (a.js:2)"},
		{"timers inline", "const timers = require('node:timers');\nmodule.exports = function c(file) { timers.setTimeout((f) => { exec('c ' + f); }, 10, file); };\n", "function c (a.js:3)"},
		{"zlib inline", "const zlib = require('zlib');\nmodule.exports = function a(buf) { zlib.inflate(buf, (err, out) => { exec('a ' + out); }); };\n", "function a (a.js:3)"},
		{"crypto inline, awaited", "const crypto = require('crypto');\nmodule.exports = async function b(buf) { await crypto.pbkdf2(buf, 's', 1, 32, 'sha256', (err, key) => { exec('b ' + key); }); };\n", "function b (a.js:3)"},
		{"zlib inline in a route", "const zlib = require('zlib');\napp.post('/z', (req, res) => {\n  zlib.gunzip(req.body.blob, (err, out) => { exec('z ' + out); res.send('ok'); });\n});\n", "POST /z"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := scanAll(t, map[string]string{"a.js": app + tt.source, "bus.js": "const EventEmitter = require('events');\nmodule.exports = new EventEmitter();\n"})
			if got := commandRecords(r); got != tt.want {
				t.Errorf("records %q, want %q", got, tt.want)
			}
		})
	}
	// The form of the golden fixture: the callback answers with the route's response. It is
	// read as part of the route and gets no record of its own.
	r := scanAll(t, map[string]string{"a.ts": "import express, { Request, Response } from 'express';\nimport fs from 'fs';\nconst app = express();\n" +
		"app.post('/v/write', (req: Request, res: Response) => {\n  fs.writeFile('/tmp/' + req.body.name, req.body.data, (err) => res.json({ ok: !err }));\n});\n"})
	for _, e := range r.Entries {
		if e.Kind == analysis.FunctionEntryKind {
			t.Errorf("function entry %q for a callback of fs", e.Name)
		}
	}
	if got := recordsOf(r, "xss_data_candidate"); got != "" {
		t.Errorf("xss records %q for a callback of fs", got)
	}
}

// TestSQLTextOnlyThroughPush: SQL text that only push calls give is read in the function
// roots' scan as in the readers of the routes: the per-scope list keeps every node.
func TestSQLTextOnlyThroughPush(t *testing.T) {
	for name, tc := range map[string]struct{ body, slot string }{
		"bound value":     {"const parts = []\nparts.push('SELECT * FROM users WHERE id = ?')\nawait db.run(parts.join(' '), [req.query.id])", "sql_parameters"},
		"text of a value": {"const parts = []\nparts.push('SELECT * FROM users')\nparts.push('WHERE id = ' + req.query.id)\nawait db.run(parts.join(' '))", "sql_text"},
	} {
		t.Run(name, func(t *testing.T) {
			expectOne(t, followRecords(t, "", tc.body), tc.slot)
		})
	}
}

// TestFunctionRootBrowserCallers: a function that only code for the browser uses is code
// for the browser, as the shared fetch wrappers that only 'use client' files call. A
// function that other code uses too, or that nothing uses, keeps the rule of its file; a
// command counts in code for the browser too.
func TestFunctionRootBrowserCallers(t *testing.T) {
	api := "async function request(endpoint, options) {\n  const res = await fetch('http://localhost:3000' + endpoint, options);\n  return res.json();\n}\n" +
		"export const api = {\n  get: (endpoint) => request(endpoint, { method: 'GET' }),\n  post: (endpoint, body) => request(endpoint, { method: 'POST', body }),\n  put: (endpoint, body) => request(endpoint, { method: 'PUT', body }),\n};\n" +
		"export async function load(url) { return fetch(url); }\n"
	client := "'use client'\nimport { api } from '../../lib/api';\nimport { run } from '../../lib/run';\nexport default function Page({ id }) {\n  const go = async () => { await api.get('/items/' + id); await api.post('/items', id); await run(id); };\n  return <button onClick={go}>go</button>;\n}\n"
	files := map[string]string{
		"lib/api.ts":       api,
		"lib/run.ts":       "import { exec } from 'child_process';\nexport async function run(name) { exec('tool ' + name); }\n",
		"app/a/Client.tsx": client,
		"app/b/Other.tsx":  strings.ReplaceAll(client, "Page", "Other"),
	}
	r := scanAll(t, files)
	// put and load: nothing in the project uses them, so they keep the rule of their file.
	if got := recordsOf(r, "ssrf_candidate"); got != "function load (lib/api.ts:10), function put (lib/api.ts:8)" {
		t.Errorf("SSRF records %q, want put and load, which nothing uses", got)
	}
	if got := commandRecords(r); got != "function run (lib/run.ts:2)" {
		t.Errorf("command records %q, want run", got)
	}
	files["worker.ts"] = "import { api } from './lib/api';\nimport { on } from 'bus';\non('job', (job) => api.get(job.data.path));\n"
	// The worker runs on the server: get is no browser code, post still is. The record of
	// get covers the worker's way through its parameter.
	if got := recordsOf(scanAll(t, files), "ssrf_candidate"); got != "function get (lib/api.ts:6), function load (lib/api.ts:10), function put (lib/api.ts:8)" {
		t.Errorf("SSRF records %q, want get, put and load", got)
	}
}

// TestFunctionRootRepeatScan: many imports of one function give the same records, in the
// same order, scan after scan: the first callers in the file keep the records under the cap.
func TestFunctionRootRepeatScan(t *testing.T) {
	w := "import { on } from 'bus';\n"
	for i := 1; i <= 7; i++ {
		w += fmt.Sprintf("import go%d from './lib.js';\n", i)
	}
	for i := 1; i <= 7; i++ {
		w += fmt.Sprintf("on('e%d', (m) => go%d(m.d%d));\n", i, i, i)
	}
	files := map[string]string{"w.js": w, "lib.js": "const { exec } = require('child_process');\nexport default function run(x) { exec('ls ' + x); }\n"}
	const want = "function (no name) (w.js:10), function (no name) (w.js:11), function (no name) (w.js:12), function (no name) (w.js:9)"
	for range 5 {
		if got := commandRecords(scanAll(t, files)); got != want {
			t.Fatalf("records %q, want %q", got, want)
		}
	}
}
