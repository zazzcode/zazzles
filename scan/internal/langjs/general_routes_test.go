package langjs

import (
	"strings"
	"testing"
)

// TestGeneralRoutes reads the routes of servers that the scanner has no reader for. No
// name of a framework stands in the rule; the last server is an invented one.
func TestGeneralRoutes(t *testing.T) {
	const run = "import { exec } from 'node:child_process';\n"
	for _, tt := range []struct{ name, source, want string }{
		{"Koa", "import Router from '@koa/router'; const router = new Router(); router.get('/a', async (ctx) => { exec('cat ' + ctx.query.f); });", "GET /a"},
		{"Koa, request body", "import Router from '@koa/router'; const router = new Router(); router.post('/a', async (ctx) => { const { f } = ctx.request.body; exec(`cat ${f}`); });", "POST /a"},
		{"Hono", "import { Hono } from 'hono'; const app = new Hono(); app.get('/a', (c) => { exec('cat ' + c.req.query('f')); return c.text('ok'); });", "GET /a"},
		{"Hono, awaited body", "import { Hono } from 'hono'; const app = new Hono(); app.post('/a', async (c) => { const body = await c.req.json(); exec('cat ' + body.f); });", "POST /a"},
		{"Restify", "import restify from 'restify'; const server = restify.createServer(); server.get('/a', (req, res, next) => { exec('cat ' + req.query.f); next(); });", "GET /a"},
		{"Express application in a field", "import express from 'express'; class Server { constructor() { this.app = express(); this.app.get('/a', (req, res) => { exec('cat ' + req.query.f); }); } }", "GET /a"},
		{"application as a parameter", "export default (app) => { app.get('/a', (req, res) => { exec('cat ' + req.query.f); }); };", "GET /a"},
		{"options object", "export default (server) => { server.route({ method: ['GET', 'POST'], url: '/a', handler: async (request) => { exec('cat ' + request.query.f); } }); };", "GET /a, POST /a"},
		{"named handler", "import { Site } from 'invented'; const site = new Site(); function show({ input }, out) { exec('cat ' + input.f); } site.get('/a', show);", "GET /a"},
		{"path from a constant", "const PATHS = { show: '/a' }; export default (x) => { x.get(PATHS.show, (req, res) => { exec('cat ' + req.query.f); }); };", "GET /a"},
		{"route with a path of its own", "export default (x) => { const show = (req, res) => { exec('cat ' + req.query.f); }; x.route('/a').get(show).post(show); };", "GET /a, POST /a"},
		{"handler that is a method", "import express from 'express'; class S { constructor() { this.app = express(); this.app.get('/a', this.show); this.app.post('/b', this.show.bind(this)); } show(req, res) { exec('cat ' + req.query.f); } }", "GET /a, POST /b"},
		{"handler that stands first", "import { Site } from 'invented'; const site = new Site(); site.get('/a', (x, y, next) => { exec('cat ' + x.f); next(); }, (x, y) => y.end());", "GET /a"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			report := scanSources(t, map[string]string{"server.js": run + tt.source + "\n"})
			if got := commandRecords(report); got != tt.want {
				t.Fatalf("records %q, want %q", got, tt.want)
			}
			for _, e := range report.Entries {
				if e.HTTP.Framework != generalFramework || !gapKind(e.Gaps, "framework_unknown") || e.Access != nil {
					t.Errorf("%s: framework %q, gaps %v, access %v", e.Name, e.HTTP.Framework, e.Gaps, e.Access)
				}
			}
			for _, u := range report.Uses {
				if u.Kind == "command_execution_candidate" && len(u.Dependencies) == 0 {
					t.Error("the command has no input")
				}
				if u.Completeness != nil && !gapKind(u.Completeness.Blockers, "framework_unknown") {
					t.Errorf("%s can be Protected: blockers %v", u.Kind, u.Completeness.Blockers)
				}
			}
		})
	}
}

// TestGeneralRoutesWithoutHandler: a route whose handler is not read leaves a note.
func TestGeneralRoutesWithoutHandler(t *testing.T) {
	for _, source := range []string{
		"export default (app, show) => { app.get('/a', show.list); };",
		"export default (app, show) => app.get('/a', show.list);",
		"export default (app, show) => { app.use(show.check).get('/b', show.one).get('/a', show.list); };",
		"export default (app) => { app.get(`/${NAME}/a`, (req, res) => res.end()); };",
		"import handler from 'invented'; export default (app) => { app.get('/a', handler); };",
		"import { PATH } from 'invented'; export default (app) => { app.get('/b', (req, res) => res.end()); app.get(PATH, (req, res) => res.end()); };",
	} {
		report := scanSources(t, map[string]string{"server.js": source + "\n"})
		if !gapKind(report.Gaps, "node_route_unresolved") {
			t.Errorf("%s: silent", source)
		}
	}
}

// TestGeneralRoutesResponse: the second parameter is also the response, so what a page
// shows is checked where the calls of the response are known ones.
func TestGeneralRoutesResponse(t *testing.T) {
	for _, source := range []string{
		"import express from 'express'; class Server { constructor() { this.app = express(); this.app.get('/a', (req, res) => { res.send('<h1>' + req.query.f + '</h1>'); }); } }",
		"export default (app) => { app.get('/a', (req, res) => { res.send('<h1>' + req.query.f + '</h1>'); }); };",
	} {
		kinds := []string{}
		for _, u := range scanSources(t, map[string]string{"server.js": source + "\n"}).Uses {
			kinds = append(kinds, u.Kind)
		}
		if !strings.Contains(strings.Join(kinds, " "), "xss_candidate") {
			t.Errorf("%s: records %q", source, kinds)
		}
	}
}

// TestGeneralRoutesOfOtherThings: calls with the shape of a route that are none.
func TestGeneralRoutesOfOtherThings(t *testing.T) {
	for name, source := range map[string]string{
		"HTTP client":             "import axios from 'axios'; const api = axios.create(); export const load = (o) => api.get('/a', o);",
		"import of a client":      "import $ from 'jquery'; $.get('/a', (data) => show(data));",
		"global of the browser":   "$.get('/a', (data) => show(data));",
		"mock of a test":          "import { http } from 'msw'; http.get('/a', ({ request }) => answer(request));",
		"class of the project":    "class Api { get(path, done) { done(path); } } new Api().get('/a', (x) => show(x));",
		"object of the project":   "const api = { get(path, done) { done(path); } }; api.get('/a', (x) => show(x));",
		"request that is awaited": "export const run = async (ctx) => { const token = await ctx.login(); const { res } = await ctx.get('/a', token); return res; };",
		"request of a wrapper":    "import { make } from './make.js'; const api = make(); export const save = (o) => api.post('/a', o); export const load = (o) => api.post('/a', o).then((r) => r.data);",
		"cache with a callback":   "import redis from 'redis'; import { KEY } from 'invented'; const client = redis.createClient(); client.get(KEY, (error, reply) => show(reply));",
		"handler without a value": "export default (cache) => { cache.get('/a'); cache.set('/a', 1); };",
	} {
		t.Run(name, func(t *testing.T) {
			report := scanSources(t, map[string]string{"a.js": source + "\n"})
			if len(report.Entries) > 0 || strings.Contains(gapKinds(report.Gaps), "node_route_unresolved") {
				t.Errorf("entries %q, gaps %q", entryNames(report), gapKinds(report.Gaps))
			}
		})
	}
}

// TestGeneralRoutesAreNeverProtected: each record that makes a claim carries the limit,
// in each family. The decision policy reads it there.
func TestGeneralRoutesAreNeverProtected(t *testing.T) {
	families := map[string]bool{}
	for _, source := range []string{
		"import { execFile } from 'node:child_process'; %execFile('/bin/ls', ['--', q.f]);",
		"import pg from 'pg'; const db = new pg.Pool(); %db.query('SELECT 1 FROM a WHERE b = $1', [q.f]);",
		"import { MongoClient } from 'mongodb'; const col = new MongoClient(process.env.DB).db('a').collection('b'); %col.findOne({ name: String(q.f) });",
		"import fs from 'node:fs'; import path from 'node:path'; %fs.readFileSync(path.join('/data', path.basename(q.f)));",
		"%await fetch('https://api.example.test/items/' + encodeURIComponent(q.f));",
		"import axios from 'axios'; %await axios.get('https://api.example.test/items/' + encodeURIComponent(q.f));",
		"%eval('1 + ' + Number(q.f));",
		"import vm from 'node:vm'; %vm.runInNewContext('a', { a: q.f });",
		"import { load } from 'js-yaml'; %load(q.f);",
		"import _ from 'lodash'; %_.merge({}, JSON.parse(q.f));",
		"import bcrypt from 'bcrypt'; %await bcrypt.hash(q.f, 12);",
		"%console.log('name', q.f);",
	} {
		source = strings.Replace(source, "%", "import { Site } from 'invented'; const site = new Site(); site.post('/a', async (x, y) => { const q = x.body; ", 1) + " });"
		report := scanSources(t, map[string]string{"server.js": source + "\n"})
		if len(report.Entries) != 1 {
			t.Fatalf("%s: entries %q", source, entryNames(report))
		}
		for _, u := range report.Uses {
			families[u.Kind] = true
			if u.Completeness == nil {
				t.Logf("%s: no claim", u.Kind)
			} else if c := u.Completeness; !gapKind(c.Blockers, "framework_unknown") && !gapKind(c.Judged, "framework_unknown") {
				t.Errorf("%s: no limit framework_unknown; blockers %s, judged %s", u.Kind, gapKinds(c.Blockers), gapKinds(c.Judged))
			}
		}
	}
	t.Log(len(families), families)
}

// TestWrappedHandlers reads a handler inside a function that is not read itself.
func TestWrappedHandlers(t *testing.T) {
	const show = "async (req, res) => { exec('cat ' + req.query.f); }"
	for _, source := range []string{
		"import asyncHandler from 'express-async-handler'; app.get('/a', asyncHandler(" + show + "));",
		"import asyncHandler from 'express-async-handler'; const show = " + show + "; app.get('/a', asyncHandler(show));",
		"import { wrap } from './missing.js'; app.get('/a', wrap(" + show + "));",
		"import { validate } from 'invented'; app.get('/a', validate({ f: 'string' }, " + show + "));",
		"import asyncHandler from 'express-async-handler'; export default (x) => { x.get('/a', asyncHandler(" + show + ")); };",
	} {
		report := scanSources(t, map[string]string{"server.js": chainHeader + source + "\n"})
		if got := commandRecords(report); got != "GET /a" {
			t.Errorf("%s: records %q", source, got)
		}
		for _, u := range report.Uses {
			if u.Kind == "command_execution_candidate" && !gapKind(u.Completeness.Blockers, "unresolved_wrapper") {
				t.Errorf("%s: no limit unresolved_wrapper", source)
			}
		}
	}
}

func TestGeneralRoutesLeaveOutTests(t *testing.T) {
	const source = "import { exec } from 'node:child_process'; export default (app) => { app.get('/a', (req, res) => { exec('cat ' + req.query.f); }); };\n"
	report := scanSources(t, map[string]string{"test/a.js": source, "src/a.test.js": source, "src/__tests__/a.js": source, "src/latest.js": source})
	if got := entryNames(report); strings.Count(got, "GET /a") != 1 {
		t.Errorf("entries %q, want the one of src/latest.js", got)
	}
}
