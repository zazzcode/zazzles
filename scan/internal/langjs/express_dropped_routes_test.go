package langjs

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestExpressRegistrationForms holds each form of a registration that is read, and
// each that is not. One that is not read leaves a gap, never silence.
func TestExpressRegistrationForms(t *testing.T) {
	const path, loop = "dynamic_path", "dynamic_registration_unresolved"
	for _, tt := range []struct{ name, source, records, gap string }{
		{"options", "app.options('/a', readFirst);", "OPTIONS /a", ""},
		{"head", "app.head('/a', readFirst);", "HEAD /a", ""},
		{"both in a chain", "app.route('/a').options(readFirst).head(readFirst);", "HEAD /a, OPTIONS /a", ""},
		{"template string without a value", "app.get(`/a`, readFirst);", "GET /a", ""},
		{"use with a template path", "app.use(`/a`, readFirst);", "USE /a", ""},
		{"every path in a list", "app.get(['/a', '*'], readFirst);", "GET *, GET /a", ""},
		{"router made with middleware", "const r = express.Router().use(mark); r.get('/a', readFirst);", "GET /a", ""},
		{"TypeScript: asserted receiver", "(app as any).get('/a', readFirst); app!.post('/b', readSecond);", "GET /a, POST /b", ""},
		{"every path", "app.get('*', readFirst);", "GET *", ""},
		{"comments around the arguments", "app.get(/* path */ '/a', readFirst /* note */);", "GET /a", ""},
		{"handler in parentheses", "app.get('/a', (readFirst));", "GET /a", ""},
		{"TypeScript: asserted handler", "app.get('/a', readFirst as any);", "GET /a", ""},
		{"behind use", "app.use(mark).get('/a', readFirst);", "GET /a", ""},
		{"behind a registration", "app.get('/a', readFirst).post('/b', readSecond);", "GET /a, POST /b", ""},
		{"chain behind use", "app.use(mark).route('/a').get(readFirst).put(readSecond);", "GET /a, PUT /a", ""},

		{"path from a name", "app.get(PATH, readFirst);", "", path},
		{"path from a regular expression", "app.get(/^\\/a/, readFirst);", "GET /^\\/a/", ""},
		{"template string with a value", "app.get(`/a/${NAME}`, readFirst);", "", path},
		{"path without a slash", "app.get('a', readFirst);", "", path},
		{"path from a name behind use", "app.use(mark).get(PATH, readFirst);", "", path},
		{"use with a path from a name", "const BASE = '/a'; app.use(BASE, readFirst);", "USE /a", ""},
		{"use with a regular expression", "app.use(/^\\/a/, readFirst);", "USE /^\\/a/", ""},
		{"use with a template value", "app.use(`${BASE}/a`, readFirst);", "", path},
		{"spread arguments", "app.get(...ROUTE);", "", path},
		{"verb from a value, spread", "app[verb](...ROUTE);", "", loop},
		{"behind a call that is not read", "app.disable('etag').use(mark).get('/a', readFirst);", "GET /a", loop},
		{"router without a name", "express.Router().get('/a', readFirst);", "GET /a", loop},
		{"loop over a call", "for (const r of load()) app.get(r.path, r.handler);", "", loop},
		{"loop with a composed path", "for (const p of ['/a', '/b']) app.get(`/api${p}`, readFirst);", "GET /api/a, GET /api/b", ""},
		{"forEach", "ROUTES.forEach((r) => app.get(r.path, r.handler));", "", loop},
		{"verb from a value", "ROUTES.forEach((r) => app[r.method](r.path, r.handler));", "", loop},
		{"counting loop", "for (let i = 0; i < 2; i++) { app.get(PATHS[i], HANDLERS[i]); }", "", loop},
		{"middleware from a loop", "for (const m of LIST) app.use(m);", "", loop},

		{"a setting", "const title = app.get('title');", "", ""},
		{"a list of middleware", "app.use([mark, mark]);", "", ""},
		{"an object of the application", "app.locals.db.get(KEY, readFirst); app.locals.db().get(KEY, readFirst);", "", ""},
		{"a client with the name of the application", "function f(app) { app.post('/a', { a: 1 }); }", "", ""},
		{"a call on a setting", "app.get('cache').get('a', readFirst);", "", ""},
		{"middleware", "app.use(mark);", "", ""},
		{"middleware in a callback", "connect().then(() => app.use(mark));", "", ""},
		{"another object", "client.get(PATH, readFirst); client.use(mark).get(PATH, readFirst);", "", ""},
		{"shadowed receiver", "function f(app) { app.get(PATH, readFirst); }", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			file := "server.js"
			if strings.HasPrefix(tt.name, "TypeScript") {
				file = "server.ts"
			}
			src := chainHeader + tt.source + "\n"
			report := scanSources(t, map[string]string{file: src})
			if got := commandRecords(report); got != tt.records {
				t.Errorf("records %q, want %q", got, tt.records)
			}
			for _, kind := range []string{path, loop} {
				want := 0
				if kind == tt.gap {
					want = 1
				}
				if got := reportGaps(report, src, kind); len(got) != want {
					t.Errorf("gaps %s at %q, want %d", kind, got, want)
				}
			}
		})
	}
}

// TestExpressHandlerThatIsNotRead keeps the entry when the path is known.
func TestExpressHandlerThatIsNotRead(t *testing.T) {
	for _, handler := range []string{"on ? readFirst : load()", "...HANDLERS", "HANDLERS[0]"} {
		report := scanSources(t, map[string]string{"server.js": chainHeader + "app.get('/a', " + handler + ");\n"})
		if len(report.Entries) != 1 || report.Entries[0].Name != "GET /a" || !gapKind(report.Entries[0].Gaps, "unresolved_handler") {
			t.Errorf("%s: entries %q, want GET /a with an unresolved handler", handler, entryNames(report))
		}
	}
}

// TestExpressGuardOrder holds which login a route gets. A login that is credited
// where it does not run hides a missing check.
func TestExpressGuardOrder(t *testing.T) {
	const routers = "const a = express.Router(); const b = express.Router(); "
	for source, required := range map[string]bool{
		// in one statement
		"app.use(signedIn).get('/a', readFirst);":                      true,
		"app.use(mark).use(signedIn).get('/a', readFirst);":            true,
		"app.use(mark).use(signedIn); app.get('/a', readFirst);":       true,
		"app.use(signedIn).route('/a').get(readFirst);":                true,
		"app.get('/a', readFirst).use(signedIn);":                      false,
		"app.use(mark).get('/a', readFirst).use(signedIn);":            false,
		"app.use('/b', () => app.use(signedIn)).get('/a', readFirst);": false,

		// the path of the login
		"app.use(`/a`, signedIn); app.get('/a', readFirst);":                        true,
		"app.use(`/admin`, signedIn); app.get('/a', readFirst);":                    false,
		"app.use(/* staff */ '/admin', signedIn); app.get('/a', readFirst);":        false,
		"app.use(`${BASE}/admin`, signedIn); app.get('/a', readFirst);":             false,
		"app.use(/^\\/admin/, signedIn); app.get('/a', readFirst);":                 false,
		"const BASE = '/admin'; app.use(BASE, signedIn); app.get('/a', readFirst);": false,

		// another receiver of the file
		routers + "a.use(signedIn); b.get('/a', readFirst); app.use('/1', a); app.use('/2', b);":   false,
		routers + "a.use(signedIn); app.get('/a', readFirst); app.use('/1', a);":                   false,
		routers + "a.use(mark).use(signedIn); app.get('/a', readFirst);":                           false,
		"const other = express(); other.use(signedIn); app.get('/a', readFirst);":                  false,
		routers + "app.use(signedIn); a.get('/a', readFirst);":                                     false,
		routers + "app.use(signedIn); a.get('/a', readFirst); app.use('/1', a);":                   true,
		routers + "app.use('/1', a); app.use(signedIn); a.get('/a', readFirst);":                   false,
		routers + "app.use(signedIn); a.use('/in', b); app.use('/1', a); b.get('/a', readFirst);":  true,
		routers + "a.use(signedIn); a.use('/in', b); app.use('/1', a); b.get('/a', readFirst);":    true,
		routers + "app.use('/2', a); app.use(signedIn); app.use('/1', a); a.get('/a', readFirst);": false,
		routers + "app.use(signedIn); app.use('/2', a); app.use('/1', a); a.get('/a', readFirst);": true,
		routers + "app.use('/a', signedIn); app.use('/1', a); a.get('/a', readFirst);":             false,
		routers + "app.use('/a', signedIn); app.use(a); a.get('/a', readFirst);":                   true,
		routers + "a.use(b); b.use(a); app.use(signedIn); a.get('/a', readFirst);":                 false,

		// a function that gets the receiver
		"function setup(app) { app.use(signedIn); app.get('/a', readFirst); } setup(app);":                       true,
		"app.use(signedIn); function setup(app) { app.get('/a', readFirst); } setup(app);":                       true,
		"function setup(app) { app.use(signedIn); } setup(app); app.get('/a', readFirst);":                       true,
		"function setup(app) { app.use(signedIn); } app.get('/a', readFirst); setup(app);":                       false,
		routers + "function setup(a) { a.use(signedIn); } setup(b); app.use('/1', a); a.get('/a', readFirst);":   false,
		"function secure() { app.use(signedIn); } secure(); app.get('/a', readFirst);":                           true,
		"function secure() { app.use(signedIn); } function add() { app.get('/a', readFirst); } add(); secure();": false,

		"function secure() { app.use(signedIn); } function add() { app.get('/a', readFirst); } function main() { secure(); add(); } main();":                                   true,
		"const main = async () => { await secure(); add(); }; async function secure() { await db(); app.use(signedIn); } function add() { app.get('/a', readFirst); } main();": true,
		"(() => { app.use(signedIn); })(); app.get('/a', readFirst);":                                                                                                          true,
		"function all(app) { secure(app); add(app); } function secure(app) { app.use(signedIn); } function add(app) { app.get('/a', readFirst); } all(app);":                   true,
		"function add(app) { app.get('/a', readFirst); } function first(app) { add(app); } first(app); app.use(signedIn); add(app);":                                           false,
		"const other = express(); function secure({ app }) { app.use(signedIn); } secure({ app: other }); app.get('/a', readFirst);":                                           false,

		// the name means another receiver
		"const other = express(); const secure = app => { app.use(signedIn); }; secure(other); app.get('/a', readFirst);":        false,
		"function secure(app = other) { app.use(signedIn); } secure(); app.get('/a', readFirst);":                                false,
		"function secure(ctx) { const { app } = ctx; app.use(signedIn); } secure(ctx); app.get('/a', readFirst);":                false,
		"function all({ app }) { secure(app); } function secure(app) { app.use(signedIn); } all(ctx); app.get('/a', readFirst);": false,
		"for (const app of apps) { app.use(signedIn); } app.get('/a', readFirst);":                                               false,

		// an exception before the login also stops what calls the function
		"function secure(app) { if (!process.env.KEY) throw new Error('no key'); app.use(signedIn); } secure(app); app.get('/a', readFirst);": true,

		// in the declaration of the receiver
		"const c = express.Router().use(signedIn); c.get('/a', readFirst); app.use('/1', c);": true,

		// the first argument is middleware, or a path that is not read
		"app.use(mark, signedIn); app.get('/a', readFirst);":                                             true,
		"app.use(express.json(), signedIn); app.get('/a', readFirst);":                                   true,
		"import conf from 'config'; app.use(conf.get('adminPath'), signedIn); app.get('/a', readFirst);": false,
		"function make() { return mark; } app.use(make(), signedIn); app.get('/a', readFirst);":          true,
		"const json = express.json(); app.use(json, signedIn); app.get('/a', readFirst);":                true,
		"app.use([mark, signedIn]); app.get('/a', readFirst);":                                           true,
		"app.use(['/admin', '/staff'], signedIn); app.get('/a', readFirst);":                             false,
		"app.use(config.adminPath, signedIn); app.get('/a', readFirst);":                                 false,
		"const { adminPath } = config; app.use(adminPath, signedIn); app.get('/a', readFirst);":          false,
		"const P = process.env.P; app.use(P, signedIn); app.get('/a', readFirst);":                       false,
		"app.use(prefix('/admin'), signedIn); app.get('/a', readFirst);":                                 false,
		"app.use(on ? '/admin' : '/b', signedIn); app.get('/a', readFirst);":                             false,
		"app.use(new RegExp('^/admin'), signedIn); app.get('/a', readFirst);":                            false,

		// the router stands in another form in its mount
		routers + "app.use(signedIn); a.get('/a', readFirst); app.use('/1', (a));":                     true,
		routers + "app.use(signedIn); a.get('/a', readFirst); app.use('/1', [a]);":                     true,
		routers + "app.use(signedIn); a.get('/a', readFirst); app.use('/1', (q, s, n) => a(q, s, n));": true,
		routers + "app.use('/0', [a]); app.use(signedIn); app.use('/1', a); a.get('/a', readFirst);":   false,
	} {
		report := scanSources(t, map[string]string{"server.js": chainHeader + source + "\n"})
		found := false
		for _, e := range report.Entries {
			if e.HTTP.Method != "GET" || e.HTTP.SourcePath != "/a" {
				continue
			}
			found = true
			if got := e.Access != nil && e.Access.Authentication == analysis.AccessRequired; got != required {
				t.Errorf("%s: login required %t, want %t", source, got, required)
			}
		}
		if !found {
			t.Errorf("%s: no entry GET /a", source)
		}
	}
}

// TestExpressGuardThatPerhapsRuns: a login that is no plain statement before the
// route, or that the code around it can skip, is shown with a gap and not credited.
func TestExpressGuardThatPerhapsRuns(t *testing.T) {
	for _, source := range []string{
		"if (config.auth) app.use(signedIn); app.get('/a', readFirst);",
		"if (dev) { app.use(mark); } else { app.use(signedIn); } app.get('/a', readFirst);",
		"config.auth && app.use(signedIn); app.get('/a', readFirst);",
		"connect().then(() => { app.use(signedIn); }); app.get('/a', readFirst);",
		"function secure() { app.use(signedIn); } app.get('/a', readFirst); secure();",
		"function secure() { app.use(signedIn); } app.get('/a', readFirst);",
		"function secure() { if (off) return; app.use(signedIn); } secure(); app.get('/a', readFirst);",
		"function secure(app) { if (off) return; app.use(signedIn); } secure(app); app.get('/a', readFirst);",
		"function secure(app) { on && app.use(signedIn); } secure(app); app.get('/a', readFirst);",
		"function secure(app) { load(key => { app.use(signedIn); }); } secure(app); app.get('/a', readFirst);",
		"async function secure() { await db(); app.use(signedIn); } secure(); app.get('/a', readFirst);",
		"async function secure() { app.use(mark, signedIn, await make()); } secure(); app.get('/a', readFirst);",
		"try { const key = load(); app.use(signedIn); } catch (e) { warn(e); } app.get('/a', readFirst);",
		"switch (mode) { case 'a': app.use(signedIn); break; case 'b': app.get('/a', readFirst); }",
		"for (const x of list) { app.use(signedIn); } app.get('/a', readFirst);",

		// the function with the route can run from each place that uses its name
		"new Routes(); app.use(signedIn); function Routes() { app.get('/a', readFirst); }",
		"run(add); app.use(signedIn); function add() { app.get('/a', readFirst); }",
		"const all = { add }; all.add(); app.use(signedIn); function add() { app.get('/a', readFirst); }",
		// an async function that fails before the login
		"async function secure() { const key = load(); app.use(signedIn); } secure().catch(warn); app.get('/a', readFirst);",
		"function a() { function init() { app.use(signedIn); } } function init() {} init(); app.get('/a', readFirst);",
	} {
		report := scanSources(t, map[string]string{"server.js": chainHeader + source + "\n"})
		for _, e := range report.Entries {
			if e.Access == nil || e.Access.Authentication != analysis.AccessUnresolved || !gapKind(e.Access.Gaps, uncertainGuard) {
				t.Errorf("%s: %s has access %+v", source, e.Name, e.Access)
			}
		}
		if len(report.Entries) == 0 {
			t.Errorf("%s: no entry", source)
		}
	}
	// Each other use of a router can be one more mount.
	for _, mount := range []string{
		"const open = (app) => { app.use('/open', r); }; open(app);",
		"const server = make(); server.use('/open', r);",
		"http.createServer(r).listen(1);",
		"r.listen(1);",
		"r.post('/z', mark).listen(1);",
		"http.createServer(r.post('/z', mark)).listen(1);",
		"const same = r.post('/z', mark); server.use('/open', same);",
		"const serve = (app) => http.createServer(app).listen(1); serve(r);",
		"function serve(app) { const start = (x) => http.createServer(x); start(app); } serve(r);",
		"app.all('/open', r);",
		"app.route('/open').all(r);",
		"const alias = r; app.use('/open', alias);",
		"export { r };", // another file can mount it (review 1 of PR 311)
		"module.exports = { r };",
	} {
		for other, want := range map[string]string{mount: analysis.AccessUnresolved, "add(r); function add(r) { r.get('/b', readFirst); }": analysis.AccessRequired} {
			source := "const r = express.Router(); " + other + " app.use(signedIn); app.use('/in', r); r.get('/a', readFirst);"
			report := scanSources(t, map[string]string{"server.js": chainHeader + source + "\n"})
			if !strings.Contains(entryNames(report), "GET /in/a") {
				t.Errorf("%s: no entry GET /in/a", source)
			}
			for _, e := range report.Entries {
				if e.HTTP.Method == "GET" && e.HTTP.SourcePath == "/a" && (e.Access == nil || e.Access.Authentication != want) {
					t.Errorf("%s: %s has access %+v, want %s", source, e.Name, e.Access, want)
				}
			}
		}
	}
	same := scanSources(t, map[string]string{"server.js": chainHeader + "if (on) { app.use(signedIn); app.get('/a', readFirst); }\n"})
	if len(same.Entries) != 1 || same.Entries[0].Access == nil || same.Entries[0].Access.Authentication != analysis.AccessRequired {
		t.Errorf("a login and a route in the same branch: %+v", same.Entries)
	}
}

// TestExpressGuardFromAnotherModule: two functions of a module get the same application.
func TestExpressGuardFromAnotherModule(t *testing.T) {
	setup := strings.Replace(chainHeader, "const app = express();\n", "", 1) +
		"export function guard(app) { app.use(signedIn); }\nexport function routes(app) { app.get('/a', readFirst); }\n"
	for calls, want := range map[string]string{
		"guard(app); routes(app);":                            analysis.AccessRequired,
		"routes(app); guard(app);":                            analysis.AccessUnresolved,
		"const other = express(); guard(other); routes(app);": analysis.AccessNone,
		"guard(app); routes(app); routes(makeServer());":      analysis.AccessUnresolved,
	} {
		report := scanSources(t, map[string]string{
			"server.js": "import express from 'express';\nimport { guard, routes } from './setup.js';\nconst app = express();\n" + calls + "\n",
			"setup.js":  setup,
		})
		got := ""
		for _, e := range report.Entries {
			if e.Name == "GET /a" {
				got = analysis.AccessNone
				if e.Access != nil {
					got = e.Access.Authentication
				}
			}
		}
		if got != want {
			t.Errorf("%s: access %q, want %q", calls, got, want)
		}
	}
}

// TestExpressRouterPassedInACircle: functions of two modules that pass a router to each
// other are read once. Each use adds routes, so the login before the mount counts.
func TestExpressRouterPassedInACircle(t *testing.T) {
	report := scanSources(t, map[string]string{
		"server.js": chainHeader + "import { group } from './group.js';\nimport { item } from './item.js';\nconst router = express.Router();\n" +
			"app.use(signedIn);\nitem(router, home);\ngroup(router, menu);\nrouter.get('/a', readFirst);\napp.use('/1', router);\n",
		"group.js": "import express from 'express';\nimport { item } from './item.js';\nexport function group(router, g) { for (const x of g.items) item(router, x); }\n",
		"item.js":  "import express from 'express';\nimport { group } from './group.js';\nexport function item(router, x) { if (x.items) return group(router, x); router.get('/p', x.show); }\n",
	})
	for _, e := range report.Entries {
		if e.Name == "GET /1/a" && e.Access != nil && e.Access.Authentication == analysis.AccessRequired {
			return
		}
	}
	t.Errorf("no GET /1/a behind the login: %q", entryNames(report))
}

// TestExpressStageOrder checks a handler that is not the last one: what runs after
// it does not guard it.
func TestExpressStageOrder(t *testing.T) {
	for source, want := range map[string]string{
		"app.post('/a', mark, signedIn, readSecond);": "none, required",
		"app.post('/a', signedIn, mark, readSecond);": "required, required",
	} {
		report := scanSources(t, map[string]string{"server.js": chainHeader + source + "\n"})
		access := map[string]string{}
		for _, e := range report.Entries {
			access[e.ID] = analysis.AccessNone
			if e.Access != nil {
				access[e.ID] = e.Access.Authentication
			}
		}
		got := map[string]string{}
		for _, u := range report.Uses {
			if u.Kind == "command_execution_candidate" {
				got[u.Sink.Text[:9]] = access[u.EntryID]
			}
		}
		if have := got["exec('tou"] + ", " + got["exec('cat"]; have != want {
			t.Errorf("%s: access %q, want %q", source, have, want)
		}
	}
}

// TestExpressGuardEvidenceIsItsOwnCall keeps the handler of one route out of the
// evidence of another route of the same statement.
func TestExpressGuardEvidenceIsItsOwnCall(t *testing.T) {
	report := scanSources(t, map[string]string{"server.js": chainHeader +
		"app.get('/secret', (req, res) => exec('cat ' + req.query.hidden)).use(signedIn).get('/a', readFirst);\n"})
	seen := false
	for _, e := range report.Entries {
		if e.Name != "GET /a" {
			continue
		}
		for _, ev := range e.Access.Sources {
			seen = seen || ev.Kind == "access_registration" && ev.Text == "use(signedIn)"
		}
		for _, u := range report.Uses {
			for _, ev := range u.Context {
				if u.EntryID == e.ID && strings.Contains(ev.Text, "hidden") {
					t.Errorf("%s of /a shows the handler of /secret: %s", ev.Kind, ev.Text)
				}
			}
		}
	}
	if !seen {
		t.Error("the login of /a is not shown as its own call")
	}
}

// TestExpressGeneratedEndpointGuards: a generated endpoint of the application has
// the login of the application, not that of a router with the same path.
func TestExpressGeneratedEndpointGuards(t *testing.T) {
	for registration, required := range map[string]bool{
		"app.delete('/parcels/:id', signedIn);":                                              true,
		"const office = express.Router(); office.delete('/parcels/:id', signedIn);":          false,
		"const office = express.Router(); office.use(signedIn); app.use('/office', office);": false,
		"app.use(signedIn);": true,
	} {
		report := scanSources(t, map[string]string{"server.js": chainHeader + `import finale from 'finale-rest';
import { Model, DataTypes } from 'sequelize';
class Parcel extends Model {}
Parcel.init({ label: DataTypes.STRING }, { sequelize });
` + registration + `
finale.initialize({ app, sequelize });
finale.resource({ model: Parcel, endpoints: ['/parcels', '/parcels/:id'] });
`})
		found := false
		for _, e := range report.Entries {
			if e.Name != "DELETE /parcels/:id" || !strings.HasPrefix(e.Location.Text, "finale.") {
				continue
			}
			found = true
			if got := e.Access != nil && e.Access.Authentication == analysis.AccessRequired; got != required {
				t.Errorf("%s: login required %t, want %t", registration, got, required)
			}
		}
		if !found {
			t.Errorf("%s: no generated entry, have %q", registration, entryNames(report))
		}
	}
}

// TestExpressReadersBehindARegistration: a mounted router, a directory listing and
// cookie settings are read behind another registration as well.
func TestExpressReadersBehindARegistration(t *testing.T) {
	module := strings.Replace(chainHeader, "const app = express();\n", "", 1)
	report := scanSources(t, map[string]string{
		"server.js":  "import express from 'express';\nimport session from 'express-session';\nimport parcels from './parcels.js';\nimport serveIndex from 'serve-index';\nconst app = express();\napp.use(express.json()).use(session({ secret: 'k', cookie: { secure: false } })).use('/files', serveIndex('files')).use(`/v1`, parcels);\n",
		"parcels.js": module + "const r = express.Router();\nr.get('/a', readFirst);\nexport default r;\n",
	})
	if got := commandRecords(report); got != "GET /v1/a" {
		t.Errorf("records %q, want GET /v1/a", got)
	}
	if !strings.Contains(entryNames(report), "USE /") {
		t.Errorf("no entry for the cookie setting: %q", entryNames(report))
	}
	if !strings.Contains(entryNames(report), "/files") {
		t.Errorf("no entry for the directory listing: %q", entryNames(report))
	}
}

// TestExpressGapOfAMountedFileIsReportedOnce reads the file as a selected one and
// through the two mounts.
func TestExpressGapOfAMountedFileIsReportedOnce(t *testing.T) {
	module := strings.Replace(chainHeader, "const app = express();\n", "", 1) + "const r = express.Router();\nr.get(PATH, readFirst);\nexport default r;\n"
	report := scanSources(t, map[string]string{
		"server.js":  "import express from 'express';\nimport parcels from './parcels.js';\nconst app = express();\napp.use('/v1', parcels);\napp.use('/v2', parcels);\n",
		"parcels.js": module,
	})
	if got := reportGaps(report, module, "dynamic_path"); len(got) != 1 || got[0] != "r.get(PATH, readFirst)" {
		t.Errorf("gaps at %q", got)
	}
}
