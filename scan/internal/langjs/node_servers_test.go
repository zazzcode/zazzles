package langjs

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const (
	fastifyHeader = `import Fastify from 'fastify';
import fp from 'fastify-plugin';
import { exec } from 'node:child_process';
const read = (request, reply) => exec('cat ' + request.query.f, () => reply.send('ok'));
const check = async (request, reply) => { if (!request.headers.token) return reply.code(401).send(); };
`
	hapiHeader = `const Hapi = require('@hapi/hapi');
const { exec } = require('node:child_process');
const read = (request, h) => exec('cat ' + request.query.f);
const list = { method: 'GET', path: '/x', handler: read };
`
	pluginHeader = `const { exec } = require('node:child_process');
const read = (request, reply) => exec('cat ' + request.query.f);
`
)

// TestNodeServers holds where a server is found and what reads its routes. A
// registration that is not read leaves one gap.
func TestNodeServers(t *testing.T) {
	const pair = "app.register(routes, { prefix: '/a' });"
	for _, tt := range []struct {
		name, source, records string
		gaps                  int
	}{
		{"plugin", "const app = Fastify(); async function routes(f) { f.get('/x', read); } app.register(routes);", "GET /x", 0},
		{"plugin with a callback", "const app = Fastify(); app.register(function (f, o, done) { f.get('/x', read); done(); });", "GET /x", 0},
		{"prefix", "const app = Fastify(); app.register(async (f) => { f.get('/x', read); f.get('/', read); }, { prefix: '/v1' });", "GET /v1, GET /v1/x", 0},
		{"plugin in a plugin", "const app = Fastify(); app.register(async (f) => { f.register(async (g) => { g.get('/x', read); }, { prefix: '/in/' }); }, { prefix: '/v1' });", "GET /v1/in/x", 0},
		{"plugin registered twice", "const app = Fastify(); async function routes(f) { f.get('/x', read); } " + pair + strings.Replace(pair, "/a", "/b", 1), "GET /a/x, GET /b/x", 0},
		{"plugin registered twice, one path", "const app = Fastify(); async function routes(f) { f.get('/x', read); } app.register(routes); app.register(routes);", "GET /x, GET /x", 0},
		{"plugin behind a package function", "const app = Fastify(); app.register(fp(async (f) => { f.get('/x', read); }, { name: 'r' }));", "GET /x", 0},
		{"plugin that registers itself", "const app = Fastify(); async function r(f) { f.get('/x', read); f.register(r, { prefix: '/a' }); } app.register(r);", "GET /x", 0},
		{"route object", "const app = Fastify(); app.register(async (f) => { f.route({ method: ['GET', 'POST'], url: '/x', handler: read }); });", "GET /x, POST /x", 0},
		{"server of a function", "export function build() { const app = Fastify(); app.get('/x', read); return app; }", "GET /x", 0},
		{"server of two functions", "function a() { const app = Fastify(); app.get('/x', read); } function b() { const app = Fastify(); app.get('/x', read); }", "GET /x, GET /x", 0},
		{"server as an argument", "function routes(db, app) { app.get('/x', read); } const app = Fastify(); routes(1, app);", "GET /x", 0},
		{"server that a package gets", "import { setup } from 'p'; const app = Fastify(); setup(app); app.get('/x', read);", "GET /x", 1},

		{"plugin of a package", "import load from '@fastify/autoload'; const app = Fastify(); app.register(load, { dir: 'routes' });", "", 1},
		{"plugin from a loop", "const app = Fastify(); for (const r of ROUTES) app.register(r);", "", 1},
		{"route under a condition", "const app = Fastify(); app.register(async (f) => { if (DEV) f.get('/x', read); });", "GET /x", 0},
		{"route behind a call", "const app = Fastify(); app.get('/y', read).get('/x', read);", "GET /x, GET /y", 0},
		{"server taken apart", "const app = Fastify(); app.register(async ({ get }) => { get('/x', read); });", "", 1},

		{"server in a class field", "class Site { constructor() { this.app = Fastify(); this.app.get('/x', read); } }", "GET /x", 0},
		{"server that is assigned later", "let app; app = Fastify(); app.get('/x', read);", "GET /x", 0},
		{"server that a function returns", "function make() { const app = Fastify(); return app; } const app = make(); app.get('/x', read);", "GET /x", 0},
		{"server that an async function returns", "const make = async () => { const app = Fastify(); return app; }; const start = async () => { const app = await make(); app.get('/x', read); }; start();", "GET /x", 0},

		{"one route is read, the server is passed on in an object", "const app = Fastify(); app.get('/y', read); users({ app, db });", "GET /y", 1},
		{"to a constructor", "const app = Fastify(); app.get('/y', read); new Users(app);", "GET /y", 1},
		{"to a method", "const app = Fastify(); app.get('/y', read); Users.routes(app);", "GET /y", 1},
		{"to functions of a list", "const app = Fastify(); app.get('/y', read); for (const r of LIST) r(app);", "GET /y", 1},
		{"to a file that is missing", "const app = Fastify(); app.get('/y', read); require('./gone')(app);", "GET /y", 1},
		{"to a field", "const app = Fastify(); app.get('/y', read); this.app = app; this.app.get('/x', read);", "GET /x, GET /y", 0},
		{"a verb that is computed", "const app = Fastify(); app.get('/y', read); app[verb]('/x', read);", "GET /y", 1},
		{"a call for all verbs", "const app = Fastify(); app.get('/y', read); app.all('/x', read);", "ALL /x, GET /y", 0},
		{"uses that add nothing", "const app = Fastify(); app.get('/y', read); app.listen({ port: 1 }); app.log.info('up'); app.decorate('a', 1); if (app) console.log(app); export { app }; export default app;", "GET /y", 0},

		{"plugin with two definitions", "const app = Fastify(); let p = async (f) => { f.get('/x', read); }; if (on) p = async (f) => { f.get('/z', read); }; app.register(p);", "GET /x, GET /z", 0},
		{"plugin behind an unknown function", "const app = Fastify(); app.register(traced(async (f) => { f.get('/x', read); }));", "GET /x", 1},
		{"fastify-plugin ignores the prefix", "const app = Fastify(); app.register(fp(async (f) => { f.get('/x', read); }), { prefix: '/v1' });", "GET /x", 0},
		{"handlers of the plugin", "const app = Fastify(); app.register(async (f) => { const show = (request) => exec('a ' + request.query.a); async function list(request) { exec('b ' + request.query.b); } f.get('/x', show); f.get('/z', list); });", "GET /x, GET /z", 0},
		{"the same route twice", "const app = Fastify(); app.register(async (f) => { f.get('/x', read); f.get('/x', read); });", "GET /x, GET /x", 0},

		{"an object of a package", "import axios from 'axios'; const app = Fastify(); app.get('/y', read); const api = axios.create(); const options = { timeout: 1 }; api.get('/x', options); axios.get('/x', read);", "GET /y", 0},
		{"replaced method", "const app = Fastify(); app.get = other; app.get('/x', read);", "GET /x", 1},

		{"Hapi: server of a function", "const init = async () => { const server = Hapi.server({ port: 1 }); server.route(list2); server.route({ method: 'GET', path: '/x', handler: read }); }; init();", "GET /x", 1},
		{"Hapi: plugin object", "const p = { name: 'p', register: async function (server, o) { server.route({ method: 'GET', path: '/x', handler: read }); } }; const server = Hapi.server(); server.register({ plugin: p, options: {}, routes: { prefix: '/v1' } });", "GET /v1/x", 0},
		{"Hapi: new Server", "const server = new Hapi.Server(); server.route({ method: 'GET', path: '/x', handler: read });", "GET /x", 0},
		{"Hapi: one plugin twice in a list", "const p = { name: 'p', register: (server) => { server.route({ method: 'GET', path: '/x', handler: read }); } }; const server = Hapi.server(); server.register([{ plugin: p }, { plugin: p }]);", "GET /x", 0},
		{"Hapi: list of plugins", "const server = Hapi.server(); server.register([{ name: 'p', async register(server, o) { server.route({ method: 'GET', path: '/x', handler: read }); } }, require('@hapi/inert')]);", "GET /x", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			src := fastifyHeader + tt.source + "\n"
			if strings.HasPrefix(tt.name, "Hapi") {
				src = hapiHeader + tt.source + "\n"
			}
			report := scanSources(t, map[string]string{"server.js": src})
			checkNodeServers(t, report, tt.records, tt.gaps)
		})
	}
}

func checkNodeServers(t *testing.T, report *analysis.AnalysisReport, records string, gaps int) {
	t.Helper()
	if got := commandRecords(report); got != records {
		t.Errorf("records %q, want %q", got, records)
	}
	count, ids := 0, map[string]bool{}
	for _, g := range report.Gaps {
		if g.Kind == "node_route_unresolved" {
			count++
		}
	}
	if count != gaps {
		t.Errorf("%d gaps, want %d: %+v", count, gaps, report.Gaps)
	}
	for _, e := range report.Entries {
		if ids[e.ID] {
			t.Errorf("entry ID %s is used twice", e.ID)
		}
		ids[e.ID] = true
	}
}

// TestNodeServersAcrossFiles reads plugins and servers of other files.
func TestNodeServersAcrossFiles(t *testing.T) {
	const esm, cjs = "import Fastify from 'fastify'; const app = Fastify(); ", "const app = require('fastify')(); "
	for _, tt := range []struct{ name, server, other, records string }{
		{"two exports of one function", cjs + "app.register(require('./other'));", "module.exports = routes; module.exports.default = routes; async function routes(f) { f.get('/x', read); }", "GET /x"},
		{"server of another file", "const { build } = require('./other'); const app = build(); app.get('/x', (request) => require('node:child_process').exec('a ' + request.query.a));", "exports.build = () => { const app = require('fastify')(); return app; };", "GET /x"},
		{"require", cjs + "app.register(require('./other'), { prefix: '/v1' });", "module.exports = async function (fastify, o) { fastify.get('/x', read); };", "GET /v1/x"},
		{"default import", esm + "import routes from './other.js'; app.register(routes);", "export default async function (fastify, o) { fastify.get('/x', read); }", "GET /x"},
		{"named import", esm + "import { routes } from './other.js'; app.register(routes);", "export const routes = async (fastify) => { fastify.get('/x', read); };", "GET /x"},
		{"import()", esm + "app.register(import('./other.js'));", "export default async (fastify) => { fastify.get('/x', read); };", "GET /x"},
		{"behind a package function", cjs + "app.register(require('./other'));", "const fp = require('fastify-plugin'); async function routes(fastify) { fastify.get('/x', read); } module.exports = fp(routes);", "GET /x"},
		{"imported server", "import Fastify from 'fastify'; export const app = Fastify();", "import { app } from './server.js'; app.get('/x', read);", "GET /x"},
		{"Hapi: exports.plugin", "const Hapi = require('@hapi/hapi'); const server = Hapi.server(); server.register(require('./other'), { routes: { prefix: '/v1' } });", "exports.plugin = { name: 'p', register: async (server) => { server.route({ method: 'GET', path: '/x', handler: read }); } };", "GET /v1/x"},
		{"server of a required object", "const app = require('fastify')(); module.exports = { app };", "const { app } = require('./server'); app.get('/x', read);", "GET /x"},
		{"server of a required file", "const app = require('fastify')(); module.exports = app;", "const app = require('./server'); app.get('/x', read);", "GET /x"},
		{"Hapi: the prefix stands in the options", "const Hapi = require('@hapi/hapi'); const server = Hapi.server(); server.register({ plugin: require('./other') }, { routes: { prefix: '/v1' } });", "exports.plugin = { name: 'p', register: async (server) => { server.route({ method: 'GET', path: '/x', handler: read }); } };", "GET /v1/x"},
		{"missing file", esm + "import routes from './gone.js'; app.register(routes);", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			report := scanSources(t, map[string]string{"server.js": tt.server + "\n", "other.js": pluginHeader + tt.other + "\n"})
			gaps := 0
			if tt.records == "" {
				gaps = 1
			}
			checkNodeServers(t, report, tt.records, gaps)
		})
	}
}

func TestFastifyTypeProvider(t *testing.T) {
	report := scanSources(t, map[string]string{"server.ts": fastifyHeader + `const app = Fastify().withTypeProvider<Zod>();
app.register(async (f: FastifyInstance) => {
  const typed = f.withTypeProvider<Zod>();
  typed.get('/a', read);
  f.withTypeProvider<Zod>().get('/b', read);
});
`})
	checkNodeServers(t, report, "GET /a, GET /b", 0)
}

// TestUnknownRoutes: a call that looks like a route is read when the server is not
// known, however the server came there, or it leaves a gap. An object that is surely something else does not.
func TestUnknownRoutes(t *testing.T) {
	const app = "const app = Fastify(); app.get('/y', read); "
	for _, tt := range []struct {
		name, source string
		gaps         int
		read         string
	}{
		{"parameter", "export const add = (x) => { x.get('/x', read); };", 0, "GET /x, GET /y"},
		{"plugin folder of fastify-cli", "export default async function (fastify, opts) { fastify.route({ method: 'GET', url: '/x', handler: read }); }", 0, "GET /x, GET /y"},
		{"handler of an object", "export const add = (x, c) => { x.post('/x', c.save); };", 1, ""},
		{"computed verb", "export const add = (x) => { x[verb]('/x', read); };", 1, ""},
		{"all verbs", "export const add = (x) => { x.all('/x', read); };", 0, "ALL /x, GET /y"},
		{"default of a parameter", "export function add(x = app) { x.get('/x', read); }", 0, "GET /x, GET /y"},
		{"one of two", "const x = other || app; x.get('/x', read);", 0, "GET /x, GET /y"},
		{"callback", "const build = async () => app; build().then((x) => { x.get('/x', read); });", 0, "GET /x, GET /y"},
		{"this of a plugin", "app.register(async function () { this.get('/x', read); });", 0, "GET /x, GET /y"},
		{"helper of fastify-cli", "import { build } from 'fastify-cli/helper.js'; const x = await build([]); x.get('/x', read);", 0, "GET /x, GET /y"},

		{"a path without a slash", "export const add = (x) => { x.get('name', read); };", 0, ""},
		{"no handler", "export const add = (x) => { x.get('/x'); x.get('/x', { a: 1 }); };", 0, ""},
		{"made by a package", "import axios from 'axios'; const x = axios.create(); const options = { timeout: 1 }; x.get('/x', options); x.post('/x', body);", 0, ""},
		{"made by a package, in a field", "import axios from 'axios'; class Page { constructor() { this.http = axios.create(); } save(body) { return this.http.post('/x', body); } }", 0, ""},
		{"object of the project", "const api = { post(path, body) { return fetch(path, { body }); } }; export const save = (body) => api.post('/x', body);", 0, ""},
		{"class of the project", "class Api { post(path, body) { return fetch(path, { body }); } } const api = new Api(); export const save = (body) => api.post('/x', body);", 0, ""},
		{"router of Express", "import express from 'express'; const router = express.Router(); router.get('/x', (req, res) => res.end());", 0, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			report := scanSources(t, map[string]string{"server.js": fastifyHeader + app + tt.source + "\n"})
			records := "GET /y"
			if tt.read != "" {
				records = tt.read
			}
			checkNodeServers(t, report, records, tt.gaps)
		})
	}
	t.Run("no framework in the project", func(t *testing.T) {
		checkNodeServers(t, scanSources(t, map[string]string{"a.js": pluginHeader + "module.exports = (x) => { x.get('/x', read); };\n"}), "GET /x", 0)
	})
}

// TestNamesOfServers: a name that means a server is read in its own scope.
func TestNamesOfServers(t *testing.T) {
	const build = "function build() { const app = Fastify(); return app; } "
	for _, tt := range []struct{ name, source, records string }{
		{"a field of the server is written", "const app = Fastify(); app.db = {}; app.get('/x', read);", "GET /x"},
		{"other uses of the name", "const app = Fastify(); const { log } = app; if (typeof app === 'object') log.info(app ? 1 : 2); app.get('/x', read); app.inject('/x', () => {});", "GET /x"},
		{"routes in a start function", "const app = Fastify(); const start = async () => { try { app.get('/x', read); await app.listen({ port: 1 }); } catch (e) { process.exit(1); } }; start();", "GET /x"},
		{"two results of one function", build + "const a = build(); const b = build(); a.get('/x', read); b.get('/x', read);", "GET /x, GET /x"},
		{"another name", "const app = Fastify(); const api = app; api.get('/x', read);", "GET /x"},
		{"a chain from the start", "const app = Fastify().register(async (f) => { f.get('/z', read); }); app.get('/x', read);", "GET /x, GET /z"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			checkNodeServers(t, scanSources(t, map[string]string{"server.js": fastifyHeader + tt.source + "\n"}), tt.records, 0)
		})
	}
}

// TestNodeServerHooks: a plugin has its own hooks and those of the servers above it.
// Hooks of a sibling do not reach it, unless a package function wraps the sibling.
func TestNodeServerHooks(t *testing.T) {
	const routes = "app.register(async (f) => { f.get('/x', read); });"
	for _, tt := range []struct {
		name, source string
		hook, gap    bool
	}{
		{"own", "const app = Fastify(); app.register(async (f) => { f.addHook('onRequest', check); f.get('/x', read); });", true, false},
		{"of the server above", "const app = Fastify(); app.addHook('onRequest', check); " + routes, true, false},
		{"of a function that gets the server", "function guard(app) { app.addHook('onRequest', check); } const app = Fastify(); guard(app); app.get('/x', read);", true, false},
		{"of a sibling", "const app = Fastify(); app.register(async (f) => { f.addHook('onRequest', check); }); " + routes, false, false},
		{"of a shared sibling", "const app = Fastify(); app.register(fp(async (f) => { f.addHook('onRequest', check); })); " + routes, true, false},
		{"of a shared sibling under a condition", "const app = Fastify(); if (on) app.register(fp(async (f) => { f.addHook('onRequest', check); })); " + routes, false, true},
		{"of a function under a condition", "function guard(app) { app.addHook('onRequest', check); } const app = Fastify(); if (on) guard(app); " + routes, false, true},
		{"behind an early return", "const app = Fastify(); app.register(fp(async (f, o) => { if (!o.on) return; f.addHook('onRequest', check); })); " + routes, false, true},
		{"of a function with an early return", "function guard(app) { if (off) return; app.addHook('onRequest', check); } const app = Fastify(); guard(app); " + routes, false, true},
		{"of a plugin behind an unknown function", "const app = Fastify(); app.register(once(async (f) => { f.addHook('onRequest', check); })); " + routes, true, true},
		{"of a wrapped plugin that stays apart", "const app = Fastify(); app.register(fp(async (f) => { f.addHook('onRequest', check); }, { encapsulate: true })); " + routes, true, true},
		{"of one of two definitions", "const app = Fastify(); let g = fp(async (f) => {}); if (on) g = fp(async (f) => { f.addHook('onRequest', check); }); app.register(g); " + routes, true, true},
		{"of another file", "const app = Fastify(); new Guard(app); " + routes, false, true},
		{"of a shared sibling that is not read", "const app = Fastify(); app.register(fp(async ({ addHook }) => { addHook('onRequest', check); })); " + routes, false, true},
		{"of a package", "import cors from '@fastify/cors'; const app = Fastify(); app.register(cors); " + routes, false, true},
		{"after the routes", "const app = Fastify(); " + routes + " app.addHook('onRequest', check);", true, true},
		{"of another result of the same function", "function build() { const app = Fastify(); return app; } const admin = build(); admin.addHook('onRequest', check); const app = build(); app.get('/x', read);", false, true},
		{"of the function that makes the server", "function build() { const app = Fastify(); app.addHook('onRequest', check); return app; } const app = build(); app.get('/x', read);", false, true},
		{"of a server that is not known", "const app = Fastify(); app.get('/x', read); export const guard = (x) => { x.addHook('onRequest', check); };", false, true},
		{"of a plugin that sets skip-override", "async function g(f) { f.addHook('onRequest', check); } g[Symbol.for('skip-override')] = true; const app = Fastify(); app.register(g); " + routes, true, true},
		{"of a package that gets the server", "import { setup } from 'p'; const app = Fastify(); setup(app); app.get('/x', read);", false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			report := scanSources(t, map[string]string{"server.js": fastifyHeader + tt.source + "\n"})
			hook, gap, seen := false, false, false
			for _, u := range report.Uses {
				if u.Kind != "command_execution_candidate" {
					continue
				}
				seen = true
				for _, e := range u.Context {
					hook = hook || e.Kind == "http_hook"
				}
				gap = gap || gapKind(u.Gaps, "http_hook_unresolved")
			}
			if !seen || hook != tt.hook || gap != tt.gap {
				t.Errorf("record %t, hook %t, gap %t; want hook %t, gap %t", seen, hook, gap, tt.hook, tt.gap)
			}
		})
	}
}

// TestNodePrefixThatIsNotRead keeps the entry and says that its path is incomplete.
func TestNodePrefixThatIsNotRead(t *testing.T) {
	report := scanSources(t, map[string]string{"server.js": fastifyHeader + "const app = Fastify(); app.register(async (f) => { f.get('/x', read); }, { prefix: BASE });\n"})
	if len(report.Entries) != 1 || report.Entries[0].Name != "GET /x" || !gapKind(report.Entries[0].Gaps, "dynamic_path") {
		t.Errorf("entries %q %+v", entryNames(report), report.Entries)
	}
}

// TestHapiPluginsTogether: plugins of Hapi share the extensions of the server. Two
// plugins that add only routes do not disturb each other.
func TestHapiPluginsTogether(t *testing.T) {
	const two = `const a = { name: 'a', register: async (server) => { server.route({ method: 'GET', path: '/a', handler: read }); } };
const b = { name: 'b', register: async (server) => { %s server.route({ method: 'GET', path: '/b', handler: read }); } };
const start = async () => { const server = Hapi.server(); await server.register(a); await server.register(b); };
start();
`
	for extension, want := range map[string]bool{"": false, "server.ext('onPreAuth', check);": true} {
		report := scanSources(t, map[string]string{"server.js": hapiHeader + strings.Replace(two, "%s", extension, 1)})
		if got := commandRecords(report); got != "GET /a, GET /b" {
			t.Errorf("records %q", got)
		}
		for _, u := range report.Uses {
			if got := gapKind(u.Gaps, "http_hook_unresolved"); u.Kind == "command_execution_candidate" && got != want {
				t.Errorf("extension %q: gap %t, want %t", extension, got, want)
			}
		}
	}
}

// TestNodeServerLocalNames: a name in a plugin means the function of that plugin,
// also when the file has one of the same name at the top.
func TestNodeServerLocalNames(t *testing.T) {
	for source, want := range map[string]string{
		"app.register(async (f) => { async function check(request, reply) { weak(); } f.addHook('onRequest', check); f.get('/x', read); });": "weak",
		"app.register(async (f, { check }) => { f.addHook('onRequest', check); f.get('/x', read); });":                                       "gap",
		"app.register(async (f) => { f.addHook('onRequest', check); f.get('/x', read); });":                                                  "token",
	} {
		report := scanSources(t, map[string]string{"server.js": fastifyHeader + "const app = Fastify(); " + source + "\n"})
		for _, u := range report.Uses {
			if u.Kind != "command_execution_candidate" {
				continue
			}
			got := ""
			for _, e := range u.Context {
				if e.Kind == "http_hook" {
					got += e.Text
				}
			}
			if gapKind(u.Gaps, "http_hook_unresolved") {
				got += "gap"
			}
			if !strings.Contains(got, want) || want != "token" && strings.Contains(got, "token") {
				t.Errorf("%s: hook %q, want %q", source, got, want)
			}
		}
	}
}

// TestNodeServerOptionsOfThePlugin: the options that a plugin gets are not those of
// a variable with the same name at the top.
func TestNodeServerOptionsOfThePlugin(t *testing.T) {
	report := scanSources(t, map[string]string{"server.js": fastifyHeader + "const opts = { prefix: '/wrong' }; const app = Fastify(); app.register(async (f, opts) => { f.register(async (g) => { g.get('/x', read); }, opts); }, { prefix: '/v1' });\n"})
	if len(report.Entries) != 1 || report.Entries[0].Name != "GET /v1/x" || !gapKind(report.Entries[0].Gaps, "dynamic_path") {
		t.Errorf("entries %q", entryNames(report))
	}
}
