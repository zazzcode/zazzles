package langjs

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// routeValueServers are a server that has a reader and an invented one that has none.
// Each form gives the same routes for both; only the second says framework_unknown.
var routeValueServers = []struct{ name, open string }{
	{"express", "import express from 'express'; const site = express();\n"},
	{"invented", "import { Site } from 'invented'; const site = new Site();\n"},
}

const routeValueRun = `import { exec } from 'node:child_process';
function show(req, res) { exec('cat ' + req.query.f, () => res.end()); }
function save(req, res) { exec('tee ' + req.query.g, () => res.end()); }
function mark(req, res, next) { next(); }
`

// TestRouteValues holds where the parts of a route can stand. No form names a framework.
func TestRouteValues(t *testing.T) {
	const other = "import { exec } from 'node:child_process';\n"
	for _, tt := range []struct {
		name, source string
		files        map[string]string
		want         string
	}{
		{"path from a constant", "const P = '/a'; site.get(P, show);", nil, "GET /a"},
		{"path from a member", "const P = { a: { b: '/a' } }; site.get(P.a.b, show);", nil, "GET /a"},
		{"path from another file", "import { P } from './paths.js'; site.get(P.a, show);", map[string]string{"paths.js": "export const P = { a: '/a' };"}, "GET /a"},
		{"path from a template", "const V = '/v1'; site.get(`${V}/a`, show);", nil, "GET /v1/a"},
		{"path that is joined", "const V = '/v' + 1; site.get(V + '/a', show);", nil, "GET /v1/a"},
		{"path by a condition", "site.get(process.env.OLD ? '/a' : '/b', show);", nil, "GET /a, GET /b"},
		{"path that is a pattern", "site.get(/^\\/a/, show);", nil, "GET /^\\/a/"},

		{"handler in an object", "const c = { show }; site.get('/a', c.show);", nil, "GET /a"},
		{"method of an object", "const c = { show(req, res) { exec(req.query.f); } }; site.get('/a', c.show);", nil, "GET /a"},
		{"method of an instance", "class C { show(req, res) { exec(req.query.f); } } const c = new C(); site.get('/a', c.show);", nil, "GET /a"},
		{"field of an instance", "class C { show = (req, res) => { exec(req.query.f); } } const c = new C(); site.get('/a', c.show);", nil, "GET /a"},
		{"instance that a module exports", "const c = require('./c.js'); site.get('/a', c.show);",
			map[string]string{"c.js": "const { exec } = require('node:child_process'); class C { show(req, res) { exec(req.query.f); } }\nmodule.exports = new C();"}, "GET /a"},
		{"instance that is the default export", "import c from './c.js'; site.get('/a', c.show);",
			map[string]string{"c.js": other + "class C { show(req, res) { exec(req.query.f); } }\nexport default new C();"}, "GET /a"},
		{"member behind a spread", "const c = { ...save, show }; site.get('/a', c.show);", nil, "GET /a"},
		{"empty path or another", "site.get(process.env.ROOT ? '' : '/a', show);", nil, "GET /, GET /a"},
		{"path from a list by its number", "const P = ['/x', '/a']; site.get(P[1], show);", nil, "GET /a"},
		{"path by a name in a constant", "const P = { a: '/a' }; const K = 'a'; site.get(P[K], show);", nil, "GET /a"},
		{"frozen constant", "const P = Object.freeze({ a: '/a' }); const C = Object.freeze({ show }); site.get(P.a, C.show);", nil, "GET /a"},
		{"frozen table", "const T = Object.freeze([{ path: '/a', run: show }]); T.forEach((r) => site.get(r.path, r.run));", nil, "GET /a"},

		{"verb as a text", "site['get']('/a', show);", nil, "GET /a"},
		{"verb from a constant", "const V = 'post'; site[V]('/a', show);", nil, "POST /a"},
		{"verbs of a loop", "for (const v of ['get', 'post']) site[v]('/a', show);", nil, "GET /a, POST /a"},
		{"paths in a constant list", "const P = ['/a', '/b']; site.get(P, show);", nil, "GET /a, GET /b"},
		{"paths that are put together", "const P = ['/a']; site.get([...P, '/b'].concat(['/c']), show);", nil, "GET /a, GET /b, GET /c"},
		{"table and forEach", "const T = [{ path: '/a', run: show }, { path: '/b', run: save }]; T.forEach((r) => site.get(r.path, r.run));", nil, "GET /a, GET /b"},
		{"table and forEach with a function", "const T = [{ path: '/a', run: show }]; T.forEach(function (r) { site.get(r.path, r.run); });", nil, "GET /a"},
		{"table and map", "const T = [{ path: '/a', run: show }]; T.map(({ path, run: h }) => site.get(path, h));", nil, "GET /a"},
		{"table and for of", "const T = [{ verb: 'get', path: '/a', run: show }, { verb: 'PUT', path: '/b', run: save }]; for (const r of T) site[r.verb.toLowerCase()](r.path, r.run);", nil, "GET /a, PUT /b"},
		{"table of lists", "const T = [['get', '/a', show], ['post', '/b', save]]; for (const [v, p, h] of T) site[v](p, h);", nil, "GET /a, POST /b"},
		{"names taken out in the loop", "const T = [{ path: '/a', run: show }]; for (const r of T) { const { path, run } = r; site.get(path, run); }", nil, "GET /a"},
		{"table from another file", "import { T } from './table.js'; T.forEach((r) => site.get(r.path, r.run));",
			map[string]string{"table.js": other + "const show = (req, res) => { exec(req.query.f); };\nexport const T = [{ path: '/a', run: show }];"}, "GET /a"},
		{"loop in a loop", "for (const v of ['/v1', '/v2']) for (const r of [{ path: '/a', run: show }]) site.get(v + r.path, r.run);", nil, "GET /v1/a, GET /v2/a"},
		{"handler written in the loop", "for (const p of ['/a', '/b']) site.get(p, (req, res) => { exec(req.query.f); });", nil, "GET /a, GET /b"},
		{"variable with the name of a function", "for (const save of [show]) site.get('/a', save);", nil, "GET /a"},

		{"list of handlers", "site.get('/a', [mark, show]);", nil, "GET /a"},
		{"list of handlers in a constant", "const L = [mark, show]; site.get('/a', L);", nil, "GET /a"},
		{"spread handlers", "const L = [mark, show]; site.get('/a', ...L);", nil, "GET /a"},
		{"lists in a list", "const L = [mark, [show]]; site.get('/a', [L]);", nil, "GET /a"},
		{"handlers of a row", "for (const r of [{ path: '/a', run: [mark, show] }]) site.get(r.path, r.run);", nil, "GET /a"},
		{"handler by a condition", "site.get('/a', process.env.OLD ? show : mark);", nil, "GET /a"},
		{"two handlers by a condition", "site.get('/a', process.env.OLD ? show : save);", nil, "GET /a, GET /a"},
		{"handler from a table by the row", "const H = { one: show }; for (const r of [{ path: '/a', name: 'one' }]) site.get(r.path, H[r.name]);", nil, "GET /a"},
	} {
		for _, server := range routeValueServers {
			t.Run(tt.name+"/"+server.name, func(t *testing.T) {
				files := map[string]string{"server.js": routeValueRun + server.open + tt.source + "\n"}
				for name, text := range tt.files {
					files[name] = text
				}
				report := scanSources(t, files)
				if got := commandRecords(report); got != tt.want {
					t.Errorf("records %q, want %q", got, tt.want)
				}
				for _, kind := range []string{"dynamic_path", "dynamic_registration_unresolved", "node_route_unresolved"} {
					if gapKind(report.Gaps, kind) {
						t.Errorf("a route that is read leaves the note %s", kind)
					}
				}
				for _, e := range report.Entries {
					if got := gapKind(e.Gaps, "framework_unknown"); got != (server.name == "invented") {
						t.Errorf("%s: framework_unknown is %v", e.Name, got)
					}
				}
			})
		}
	}
}

// TestRouteValuesNotRead holds the forms that give no record. With note, the call says so.
// A call of an unknown server whose path is not read is not known to be a route, so it
// says nothing.
func TestRouteValuesNotRead(t *testing.T) {
	for _, tt := range []struct {
		name, source string
		note         string
	}{
		{"constant with two assignments", "let P = '/a'; P = '/b'; site.get(P, show);", "express"},
		{"member that is replaced", "const P = { a: '/a' }; P.a = load(); site.get(P.a, show);", "express"},
		{"handler that is replaced", "const c = { show }; c.show = load(); site.get('/a', c.show);", "both"},
		{"spread that can replace the handler", "const c = { show, ...load() }; site.get('/a', c.show);", "both"},
		{"constant that names itself", "const P = '/a' + P; site.get(P, show);", "express"},
		{"list that is extended", "const T = [{ path: '/a', run: show }]; T.push({ path: '/b', run: show }); T.forEach((r) => site.get(r.path, r.run));", "express"},
		{"list that is not read", "for (const r of load()) site.get(r.path, r.run);", "express"},
		{"rows that are data", "const T = [{ path: '/a', body: { f: 1 } }]; T.forEach((r) => api.post(r.path, r.body));", ""},
		{"rows with names", "const T = [{ key: 'name', done: show }]; T.forEach((r) => cache.get(r.key, r.done));", ""},
		{"names that go round in a loop", "for (const r of [1]) { const a = b; const b = a; const { w } = w; site.get(a, w); }", "express"},
		{"store with an empty key", "function done(err, value) { exec(value); } cache.get('', done);", ""},
		{"client with a body", "const url = '/a'; const body = { f: 1 }; api.post(url, body);", ""},
		{"cache with a callback", "const KEY = 'name'; function done(err, value) { exec(value); } cache.get(KEY, done);", ""},
	} {
		for _, server := range routeValueServers {
			t.Run(tt.name+"/"+server.name, func(t *testing.T) {
				report := scanSources(t, map[string]string{"server.js": routeValueRun + "import { api, cache } from 'clients';\n" + server.open + tt.source + "\n"})
				if got := commandRecords(report); got != "" {
					t.Errorf("records %q, want none", got)
				}
				var kinds []string
				for _, g := range report.Gaps {
					kinds = append(kinds, g.Kind)
				}
				for _, e := range report.Entries {
					for _, g := range e.Gaps {
						kinds = append(kinds, g.Kind)
					}
				}
				noted := strings.Contains(strings.Join(kinds, " "), "dynamic_") || strings.Contains(strings.Join(kinds, " "), "node_route_unresolved") || strings.Contains(strings.Join(kinds, " "), "unresolved_handler")
				if want := tt.note == "both" || tt.note == server.name; noted != want {
					t.Errorf("note is %v, want %v: %v", noted, want, kinds)
				}
			})
		}
	}
}

// TestRouteRowsStayTogether holds that path and handler of one route come from the same
// element, and that a login perhaps runs only for the row and the place that has it: a login
// of a row is not written in the call. A list with a part that is not read gives its handler.
func TestRouteRowsStayTogether(t *testing.T) {
	report := scanSources(t, map[string]string{"server.js": chainHeader + `
const T = [{ path: '/first', run: [signedIn, readFirst] }, { path: '/second', run: [readSecond, signedIn] }, { path: '/third', run: [...load(), signedIn, readFirst] }];
for (const r of T) app.post(r.path, r.run);
` + "\n"})
	sinks := map[string]string{}
	for _, u := range report.Uses {
		for _, e := range report.Entries {
			if e.ID == u.EntryID && u.Kind == "command_execution_candidate" {
				sinks[e.Name] += u.Sink.Text
			}
		}
	}
	if len(sinks) != 3 || !strings.Contains(sinks["POST /third"], "query.first") || !strings.Contains(sinks["POST /first"], "query.first") || !strings.Contains(sinks["POST /second"], "body.second") {
		t.Errorf("records %v", sinks)
	}
	for _, e := range report.Entries {
		if e.HTTP.Path == "/first" && (e.Access == nil || e.Access.Authentication != analysis.AccessUnresolved) {
			t.Errorf("%s: the login before the handler is not there, or credited: %+v", e.ID, e.Access)
		}
		if e.HTTP.Path == "/second" && e.Access != nil || e.Access != nil && e.Access.Authentication == analysis.AccessRequired {
			t.Errorf("%s: a login is credited that does not surely run before the handler: %+v", e.Name, e.Access)
		}
	}
}

// TestRouteRowsInTheContext holds that the functions of a row reach the evidence of a
// record, as the arguments of a call do.
func TestRouteRowsInTheContext(t *testing.T) {
	const limit = "function limit(req, res, next) { if (/^[a-z]+$/.test(req.query.first)) next(); else res.end(); } "
	for _, source := range []string{
		"app.get('/a', limit, readFirst);",
		"for (const r of [{ path: '/a', run: [limit, readFirst] }]) app.get(r.path, r.run);",
	} {
		found := false
		for _, u := range scanSources(t, map[string]string{"server.js": chainHeader + limit + source + "\n"}).Uses {
			if u.Kind == "command_execution_candidate" && u.Completeness != nil {
				for _, list := range u.Completeness.Evidence {
					for _, e := range list {
						found = found || strings.Contains(e.Text, "^[a-z]+$")
					}
				}
			}
		}
		if !found {
			t.Errorf("%s: the function before the handler is not in the evidence", source)
		}
	}
}

// TestRouteObjects reads lists of route objects, and the hooks that stand in them.
func TestRouteObjects(t *testing.T) {
	const hapi = "const server = Hapi.server(); "
	for _, tt := range []struct{ name, source, want string }{
		{"list in the call", hapi + "server.route([{ method: 'GET', path: '/a', handler: read }, { method: 'POST', path: '/b', handler: read }]);", "GET /a, POST /b"},
		{"list in a constant", hapi + "const T = [{ method: 'GET', path: '/a', handler: read }]; server.route([...T]);", "GET /a"},
		{"object in a constant", hapi + "const R = { method: '*', path: '/a', handler: read }; server.route(R);", "ALL /a"},
		{"handler in options", hapi + "server.route({ method: ['GET', 'PUT'], path: '/a', options: { handler: read } });", "GET /a, PUT /a"},
		{"loop", hapi + "const T = [{ method: 'GET', path: '/a', handler: read }]; T.forEach((r) => server.route(r));", "GET /a"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			checkNodeServers(t, scanSources(t, map[string]string{"server.js": hapiHeader + tt.source + "\n"}), tt.want, 0)
		})
	}
	// The hooks of an object are found wherever the object stands.
	for _, tt := range []struct{ header, object, call string }{
		{hapiHeader + hapi, "{ method: 'GET', path: '/a', options: { pre: [check], handler: read } }", "server.route(%);"},
		{fastifyHeader + "const app = Fastify(); ", "{ method: 'GET', url: '/a', preHandler: check, handler: read }", "app.route(%);"},
		{fastifyHeader + "const app = Fastify(); ", "{ preHandler: check, handler: read }", "app.get('/a', %);"},
	} {
		var got []string
		for _, src := range []string{strings.Replace(tt.call, "%", tt.object, 1), "const R = " + tt.object + "; " + strings.Replace(tt.call, "%", "R", 1)} {
			text := ""
			for _, u := range scanSources(t, map[string]string{"server.js": tt.header + src + "\n"}).Uses {
				text += u.Kind + " " + gapKinds(u.Gaps)
				if u.Completeness != nil {
					for _, role := range []string{"input_validation", "control_flow"} {
						for _, e := range u.Completeness.Evidence[role] {
							text += " " + e.Kind + " " + e.Text
						}
					}
				}
				text += "\n"
			}
			got = append(got, text)
		}
		if got[0] == "" || got[0] != got[1] {
			t.Errorf("%s: a constant object gives\n%s\nthe literal gives\n%s", tt.call, got[1], got[0])
		}
	}
}

// TestEmptyPath holds that the empty path of a known server is the place it is mounted
// at. It is no evidence that an unknown call is a route.
func TestEmptyPath(t *testing.T) {
	for _, tt := range []struct{ name, source, want string }{
		{"Express", routeValueRun + routeValueServers[0].open + "site.get('', show);", "GET /"},
		{"Fastify", fastifyHeader + "const app = Fastify(); app.register(async (f) => { f.get('', read); }, { prefix: '/v1' });", "GET /v1"},
		{"invented", routeValueRun + routeValueServers[1].open + "site.get('', show);", ""},
	} {
		if got := commandRecords(scanSources(t, map[string]string{"server.js": tt.source + "\n"})); got != tt.want {
			t.Errorf("%s: records %q, want %q", tt.name, got, tt.want)
		}
	}
}

// TestValuesThatGrow ends in a short time: each constant holds the one before it twice.
func TestValuesThatGrow(t *testing.T) {
	skipUnderRace(t)
	src := routeValueRun + routeValueServers[0].open + "const a0 = ['/x'], t0 = '/x', c0 = '/x';\n"
	for i := 1; i < 40; i++ {
		n, p := strconv.Itoa(i), strconv.Itoa(i-1)
		src += "const a" + n + " = [...a" + p + ", ...a" + p + "], t" + n + " = t" + p + " + t" + p + ", c" + n + " = on ? c" + p + " : c" + p + "; site.get(a" + n + ", show); site.get(t" + n + ", show); site.get(c" + n + ", show);\n"
	}
	start := time.Now()
	scanSources(t, map[string]string{"server.js": src})
	if took := time.Since(start); took > 20*time.Second {
		t.Errorf("took %s", took)
	}
}
