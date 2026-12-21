package langjs

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// accessOf lists each route with its login.
func accessOf(report *analysis.AnalysisReport, path string) string {
	out := ""
	for _, e := range report.Entries {
		if e.HTTP != nil && e.HTTP.Method != "USE" && e.HTTP.Path == path {
			access, _ := expressEntryAccess(e)
			out += access.Authentication
		}
	}
	return out
}

// TestLoginWithOneReading: a login is credited only when it is written in the call that
// registers the route, and there is exactly one way to read that it runs before the route.
// Everything else is unresolved or none, and the route and its record stay.
func TestLoginWithOneReading(t *testing.T) {
	const router = "import express from 'express'; import { exec } from 'node:child_process'; const r = express.Router(); r.get('/p', (req, res) => { exec('cat ' + req.query.f, () => res.end()); }); export default r;"
	routers := map[string]string{"pub.js": router, "priv.js": strings.ReplaceAll(router, "/p", "/q"), "last.js": "export default (req, res) => res.end();",
		"empty.js": "import express from 'express'; export default express.Router();",
		"auth.js":  "import { expressjwt } from 'express-jwt'; export const mw = [expressjwt({ secret: 'k', algorithms: ['HS256'] })]; export const cfg = { mw };",
		"open.js":  "import { mw, cfg } from './auth.js'; if (process.env.OPEN) { mw.length = 0; Object.assign(cfg, { mw: [] }); }"}
	const imports = "import pub from './pub.js'; import priv from './priv.js'; import last from './last.js'; import empty from './empty.js'; import { mw, cfg } from './auth.js'; import './open.js';\n"
	for _, tt := range []struct{ name, source, path, want string }{
		{"login", "app.get('/x', signedIn, readFirst);", "/x", "required"},
		{"list", "app.get('/x', [signedIn, readFirst]);", "/x", "required"},
		{"list in a list", "app.get('/x', [[signedIn], readFirst]);", "/x", "required"},
		{"concat", "app.get('/x', [signedIn].concat(readFirst));", "/x", "required"},

		// A login that the call reaches through a name: the code can change what the name holds.
		{"spread", "const L = [signedIn]; app.get('/x', ...L, readFirst);", "/x", "unresolved"},
		{"constant", "const L = [signedIn]; app.get('/x', L, readFirst);", "/x", "unresolved"},
		{"spread in a list", "const L = [signedIn]; app.get('/x', [...L, readFirst]);", "/x", "unresolved"},
		{"concat of a constant", "const L = [signedIn]; app.get('/x', L.concat(readFirst));", "/x", "unresolved"},
		{"member written over", "const C = { mw: [signedIn] }; if (process.env.OPEN) C['mw'] = []; app.get('/x', ...C.mw, readFirst);", "/x", "unresolved"},
		{"member given by assign", "const C = { mw: [signedIn] }; Object.assign(C, { mw: [] }); app.get('/x', ...C.mw, readFirst);", "/x", "unresolved"},
		{"list emptied later", "const L = [signedIn]; function off() { L.splice(0); } app.get('/x', ...L, readFirst);", "/x", "none"}, // not read
		{"import emptied in another file", "app.get('/x', ...mw, readFirst);", "/x", "unresolved"},
		{"member of an import", "app.get('/x', ...cfg.mw, readFirst);", "/x", "unresolved"},
		{"part of a row", "for (const r of [{ p: '/x', m: signedIn }]) app.get(r.p, r.m, readFirst);", "/x", "unresolved"},
		{"list of a row", "for (const r of [{ p: '/x', m: [signedIn] }]) app.get(r.p, ...r.m, readFirst);", "/x", "unresolved"},
		{"row changed by assign", "const T = [{ p: '/x', m: [signedIn] }]; if (process.env.OPEN) Object.assign(T[0], { m: [] }); for (const r of T) app.get(r.p, ...r.m, readFirst);", "/x", "unresolved"},

		// Position decides: a login after a part that is not read perhaps does not stand where it is written.
		{"login before a spread of a call", "function more() { return []; } app.get('/x', [signedIn, ...more()], readFirst);", "/x", "required"},
		{"login after a spread of a call", "function more() { return []; } app.get('/x', [...more(), signedIn], readFirst);", "/x", "unresolved"},
		{"login argument after a spread", "function more() { return []; } app.get('/x', ...more(), signedIn, readFirst);", "/x", "unresolved"},
		{"login before a spread of a parameter", "function add(extra) { app.get('/x', [signedIn, ...extra], readFirst); } add([]);", "/x", "required"},

		{"spread by a condition", "app.get('/x', ...(process.env.AUTH ? [signedIn] : []), readFirst);", "/x", "unresolved"},
		{"list with such a spread", "const L = [...(process.env.AUTH ? [signedIn] : []), readFirst]; app.get('/x', L);", "/x", "unresolved"},
		{"constant by a condition", "const L = process.env.AUTH ? [signedIn] : []; app.get('/x', L, readFirst);", "/x", "unresolved"},
		{"constant with a default", "const L = load() || [signedIn]; app.get('/x', ...L, readFirst);", "/x", "unresolved"},
		{"concat behind a condition", "const L = process.env.AUTH ? [signedIn] : []; app.get('/x', L.concat(readFirst));", "/x", "unresolved"},
		{"one or another function", "app.get('/x', process.env.AUTH ? signedIn : mark, readFirst);", "/x", "unresolved"},
		{"constant of a round", "for (const r of [{ p: '/x', auth: false }]) { const L = r.auth ? [signedIn] : []; app.get(r.p, ...L, readFirst); }", "/x", "unresolved"},
		{"list with a second name", "const L = [signedIn]; const K = L; K.pop(); app.get('/x', ...L, readFirst);", "/x", "unresolved"},

		{"pattern behind a path", "app.use('/admin', signedIn); app.get(/admin/, readFirst);", "/admin/", "unresolved"},
		{"pattern behind a middleware without a path", "app.use(signedIn); app.get(/admin/, readFirst);", "/admin/", "required"},
		{"pattern behind the root", "app.use('/', signedIn); app.get(/admin/, readFirst);", "/admin/", "required"},

		// A login in a mounting call counts for a router of another file behind it.
		{"router behind the login", "app.use('/api', signedIn, pub);", "/api/p", "required"},
		{"router before the login", "app.use('/api', pub, signedIn);", "/api/p", "unresolved"},
		{"router, login and a function", "app.use('/api', pub, signedIn, last);", "/api/p", "unresolved"},
		{"first of two routers", "app.use('/api', pub, signedIn, priv);", "/api/p", "unresolved"},
		{"second of two routers", "app.use('/api', pub, signedIn, priv);", "/api/q", "required"},
		{"first behind the login", "app.use('/api', signedIn, pub, priv);", "/api/p", "required"},
		{"second behind the login", "app.use('/api', signedIn, pub, priv);", "/api/q", "required"},
		{"router and an empty one", "app.use('/api', signedIn, pub, empty);", "/api/p", "required"},
		{"required router", "app.use('/api', signedIn, require('./pub.js'));", "/api/p", "unresolved"},
		{"router of the same file", "const own = express.Router(); own.get('/p', readFirst); app.use('/api', signedIn, own);", "/api/p", "unresolved"},
		{"router by a condition", "app.use('/api', signedIn, process.env.X ? pub : priv);", "/api/p", "unresolved"},
		{"other router by a condition", "app.use('/api', signedIn, process.env.X ? pub : priv);", "/api/q", "unresolved"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"server.js": imports + chainHeader + tt.source + "\n"}
			for name, text := range routers {
				files[name] = text
			}
			report := scanSources(t, files)
			if got := accessOf(report, tt.path); got != tt.want {
				t.Errorf("login %q, want %q", got, tt.want)
			}
			if tt.want == "unresolved" && !slices.ContainsFunc(report.Entries, func(e analysis.EntryPoint) bool {
				return e.HTTP.Path == tt.path && e.Access != nil && gapKind(e.Access.Gaps, uncertainGuard)
			}) {
				t.Errorf("no gap %s", uncertainGuard)
			}
			if !strings.Contains(commandRecords(report), " "+tt.path) {
				t.Errorf("no record of %s: %s", tt.path, commandRecords(report))
			}
		})
	}
}

// TestPathLoginOfAWrittenPath: a use call with a path is credited only to a route whose path
// the registering call writes as text. A path that it reaches through a name, a member, an
// import, a row or a route chain can be changed by the code, so such a login perhaps runs.
// A login without a path, or one written in the registering call, still counts.
func TestPathLoginOfAWrittenPath(t *testing.T) {
	const guarded = "app.use('/admin', signedIn);\n"
	for _, tt := range []struct{ name, source, path, want string }{
		{"literal", guarded + "app.post('/admin/x', readFirst);", "/admin/x", "required"},
		{"template without a value", guarded + "app.post(`/admin/x`, readFirst);", "/admin/x", "required"},
		{"list of literals", guarded + "app.post(['/admin/x', '/admin/y'], readFirst);", "/admin/x", "required"},
		{"chain with a literal", guarded + "app.route('/admin/x').post(readFirst);", "/admin/x", "required"},
		{"condition of literals", guarded + "app.post(process.env.X ? '/admin/x' : '/x', readFirst);", "/admin/x", "required"},
		{"other side of the condition", guarded + "app.post(process.env.X ? '/admin/x' : '/x', readFirst);", "/x", "none"},
		{"list in a constant", "const L = ['/admin/x', '/x'];\n" + guarded + "app.post(L, readFirst);", "/admin/x", "unresolved"},

		{"member changed by a function", "const P = { x: '/admin/x' }; function tweak(o) { o.x = '/x'; } tweak(P);\n" + guarded + "app.post(P.x, readFirst);", "/admin/x", "unresolved"},
		{"member changed under another name", "const P = { x: '/admin/x' }; const Q = P; Q.x = '/x';\n" + guarded + "app.post(P.x, readFirst);", "/admin/x", "unresolved"},
		{"constant", "const X = '/admin/x';\n" + guarded + "app.post(X, readFirst);", "/admin/x", "unresolved"},
		{"joined text", "const A = '/admin';\n" + guarded + "app.post(`${A}/x`, readFirst);", "/admin/x", "unresolved"},
		{"import changed in another file", "import { P } from './paths.js'; import './setup.js';\n" + guarded + "app.post(P.x, readFirst);", "/admin/x", "unresolved"},
		{"row changed by a function", "const rows = [{ p: '/admin/x', h: readFirst }]; function fix(r) { r[0].p = '/x'; } fix(rows);\n" + guarded + "for (const r of rows) app.post(r.p, r.h);", "/admin/x", "unresolved"},
		{"chain with a member", "const P = { x: '/admin/x' };\n" + guarded + "app.route(P.x).get(readFirst).post(readSecond);", "/admin/x", "unresolved"},
		{"router with a member", "const r = express.Router(); const P = { x: '/admin/x' };\nr.use('/admin', signedIn); r.get(P.x, readFirst); app.use('/v1', r);", "/v1/admin/x", "unresolved"},
		{"pattern", guarded + "app.post(/admin\\/x/, readFirst);", "/admin\\/x/", "unresolved"},
		// A use path counts only for plain route text behind it: letters, digits, / - _ . ~ %, :name
		// (with ? at the end) and *. Express reads anything else perhaps as a pattern: /admin/?x
		// also matches /adminx.
		{"optional slash", guarded + "app.post('/admin/?x', readFirst);", "/admin/?x", "unresolved"},
		{"two paths in one", guarded + "app.post('/admin/x|/open', readFirst);", "/admin/x|/open", "unresolved"},
		{"group", guarded + "app.post('/admin/(x)?', readFirst);", "/admin/(x)?", "unresolved"},
		{"repeat", guarded + "app.post('/admin/x+', readFirst);", "/admin/x+", "unresolved"},
		{"class", guarded + "app.post('/admin/[x]', readFirst);", "/admin/[x]", "unresolved"},
		{"optional name at the end", guarded + "app.post('/admin/:id?', readFirst);", "/admin/:id?", "required"},
		{"optional name before more text", guarded + "app.post('/admin/:id?/x', readFirst);", "/admin/:id?/x", "unresolved"},
		{"count in braces", guarded + "app.post('/admin/{0}x', readFirst);", "/admin/{0}x", "unresolved"},
		{"open count in braces", guarded + "app.post('/admin/{0,}y', readFirst);", "/admin/{0,}y", "unresolved"},
		{"escaped mark", guarded + "app.post('/admin/\\x3fx', readFirst);", "/admin/\\x3fx", "unresolved"},
		{"optional part of Express 5", guarded + "app.post('/admin/x{/:id}', readFirst);", "/admin/x{/:id}", "unresolved"},
		{"plain marks", guarded + "app.post('/admin/a-b_c.d~e%20f', readFirst);", "/admin/a-b_c.d~e%20f", "required"},
		{"pattern under another use path", "app.use('/api', signedIn);\napp.post('/health/:id?', readFirst);", "/health/:id?", "none"},
		{"name behind the prefix", guarded + "app.post('/admin/:id', readFirst);", "/admin/:id", "required"},
		{"star behind the prefix", guarded + "app.post('/admin/*', readFirst);", "/admin/*", "required"},
		{"pattern under the root", "app.use('/', signedIn);\napp.post('/admin/?x', readFirst);", "/admin/?x", "required"},
		{"pattern under the same pattern", "app.use('/admin/?x', signedIn);\napp.post('/admin/?x', readFirst);", "/admin/?x", "required"},

		{"member under a login without a path", "const P = { x: '/admin/x' };\napp.use(signedIn);\napp.post(P.x, readFirst);", "/admin/x", "required"},
		{"member under the root", "const P = { x: '/admin/x' };\napp.use('/', signedIn);\napp.post(P.x, readFirst);", "/admin/x", "required"},
		{"member with the login in the call", "const P = { x: '/admin/x' };\napp.post(P.x, signedIn, readFirst);", "/admin/x", "required"},
		{"row with the login in the call", "for (const r of [{ p: '/admin/x' }]) app.post(r.p, signedIn, readFirst);", "/admin/x", "required"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			report := scanSources(t, map[string]string{"server.js": chainHeader + tt.source + "\n",
				"paths.js": "export const P = { x: '/admin/x' };", "setup.js": "import { P } from './paths.js'; if (process.env.OPEN) P.x = '/x';"})
			if got := accessOf(report, tt.path); !strings.HasPrefix(got, tt.want) || strings.Trim(got, tt.want) != "" {
				t.Errorf("login %q, want %q: %s", got, tt.want, entryNames(report))
			}
			if tt.want == "unresolved" && !slices.ContainsFunc(report.Entries, func(e analysis.EntryPoint) bool {
				return e.HTTP.Path == tt.path && e.Access != nil && slices.ContainsFunc(e.Access.Gaps, func(g analysis.Gap) bool {
					return g.Kind == uncertainGuard && strings.Contains(g.Detail, "the route's path is not written as text in the call")
				})
			}) {
				t.Errorf("no gap %s that names a path not written as text", uncertainGuard)
			}
			if !strings.Contains(commandRecords(report), " "+tt.path) {
				t.Errorf("no record of %s: %s", tt.path, commandRecords(report))
			}
		})
	}
	// A middleware without a path runs for every path; a login with a path does not cover it.
	report := scanSources(t, map[string]string{"server.js": "import errorhandler from 'errorhandler';\n" + chainHeader + guarded + "app.use(errorhandler());\n"})
	mounts := 0
	for _, e := range report.Entries {
		if e.HTTP != nil && e.HTTP.Method == "USE" && e.HTTP.Path == "/" {
			mounts++
			if e.Access != nil {
				t.Errorf("app.use(errorhandler()) after a login with a path: %+v", *e.Access)
			}
		}
	}
	if mounts != 1 {
		t.Errorf("%d entries of app.use(errorhandler()): %s", mounts, entryNames(report))
	}
}

// TestLoginByConditionKeepsTheRecord: a login that perhaps runs hides no record that asks
// for a route without one.
func TestLoginByConditionKeepsTheRecord(t *testing.T) {
	report := scanSources(t, map[string]string{"server.js": `import express from 'express';
import { expressjwt } from 'express-jwt';
import { Model, DataTypes, Sequelize } from 'sequelize';
class User extends Model {}
User.init({ email: DataTypes.STRING, password: DataTypes.STRING }, { sequelize: new Sequelize('sqlite::memory:') });
const signedIn = expressjwt({ secret: 'k', algorithms: ['HS256'] });
async function look(req, res) { const u = await User.findOne({ where: { email: req.body.email } }); if (!u) { return res.status(404).json({ error: 'no such user' }); } res.json({ ok: true }); }
const app = express();
app.post('/a', ...(process.env.AUTH ? [signedIn] : []), look);
app.post('/b', signedIn, look);
const C = { mw: [signedIn] };
if (process.env.OPEN) C['mw'] = [];
app.post('/c', ...C.mw, look);
`})
	var names []string
	for _, u := range report.Uses {
		for _, e := range report.Entries {
			if e.ID == u.EntryID && u.Kind == "account_enumeration_candidate" {
				names = append(names, e.Name)
			}
		}
	}
	slices.Sort(names)
	if got := strings.Join(names, ", "); got != "POST /a, POST /c" {
		t.Errorf("records of %q, want POST /a and POST /c", got)
	}
}

// TestRouteReading holds forms of which a part is not read, or that hand the handler on.
// The route stays, and note says whether something is missing.
func TestRouteReading(t *testing.T) {
	const header = routeValueRun + "const wrap = (fn) => (req, res, next) => Promise.resolve(fn(req, res, next)).catch(next);\n"
	const router = "import { exec } from 'node:child_process'; import { Site } from 'invented'; const r = new Site(); r.get('/x', (req, res) => { exec(req.query.f); }); "
	for _, tt := range []struct {
		name, source string
		want         string
		note         bool
	}{
		{"row without a slash", "const T = [{ p: '/a', h: show }, { p: 'b', h: save }]; for (const r of T) site.get(r.p, r.h);", "GET /a", true},
		{"list with a path without a slash", "site.get(['/a', 'b'], show);", "GET /a", true},
		{"spread that can replace a part", "site.route({ method: 'GET', url: '/a', handler: show, ...load() });", "GET /a", true},
		{"spread that replaces nothing", "const O = { limit: 1 }; site.route({ method: 'GET', url: '/a', handler: show, ...O });", "GET /a", false},
		{"spread that replaces a part", "const O = { url: '/b' }; site.route({ method: 'GET', url: '/a', handler: show, ...O });", "GET /b", false},
		{"row in a spread", "const T = [{ url: '/a', handler: show }]; T.forEach((r) => site.route({ method: 'POST', ...r }));", "POST /a", false},
		{"wrapped handler of a row", "const T = [{ p: '/a', h: show }]; for (const r of T) site.get(r.p, wrap(r.h));", "GET /a", false},
		{"row called by a function", "const T = [{ p: '/a', h: show }]; for (const r of T) site.get(r.p, (req, res) => r.h(req, res));", "GET /a", false},
		{"variable of the loop with the name of a parameter", "for (const req of ['/a']) site.get(req, show);", "GET /a", false},
		{"required router", "site.use('/v', require('./r.js'));", "GET /v/x", false},
		{"required router of a row", "[['/v', require('./r.js')]].forEach(([p, r]) => site.use(p, r));", "GET /v/x", false},
		{"required router or another", "site.use('/v', load() || require('./r.js'));", "GET /v/x", false},
		{"prefix by a call", "const r = new Site(); r.prefix('/v'); r.get('/x', show); site.use('/w', r.routes());", "GET /w/v/x", false},
		{"two prefixes", "const r = new Site(); r.prefix('/v'); r.prefix('/w'); r.get('/x', show); site.use(r.routes());", "GET /x", true},
		{"pattern below a mount", "const r = new Site(); r.get(/x/, show); site.use('/v', r);", "GET /v/x/", false},
		{"router at a pattern", "const r = new Site(); r.get('/x', show); site.use(/v/, r);", "GET /x", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"server.js": header + routeValueServers[1].open + tt.source + "\n"}
			if strings.Contains(tt.source, "r.js") {
				files["r.js"] = router + "module.exports = r;"
			}
			report := scanSources(t, files)
			if got := commandRecords(report); got != tt.want {
				t.Errorf("records %q, want %q", got, tt.want)
			}
			noted := len(report.Gaps) > 0
			for _, e := range report.Entries {
				noted = noted || gapKind(e.Gaps, "dynamic_path")
			}
			if noted != tt.note {
				t.Errorf("note is %v, want %v: %v", noted, tt.note, report.Gaps)
			}
		})
	}
}

// TestRouteLimits: lists, loops and mounts multiply. Each server has one limit for what is
// beyond the first route of a call, and says where it ended.
func TestRouteLimits(t *testing.T) {
	defer func(limit, file int) { maxDerivedRoutes, fileRoutes = limit, file }(maxDerivedRoutes, fileRoutes)
	maxDerivedRoutes, fileRoutes = 6, 0
	rows := "const T = ["
	mounts := ""
	for i := range 5 {
		rows += fmt.Sprintf("{ method: 'GET', url: '/r%d', path: '/r%[1]d', handler: show }, ", i)
		mounts += fmt.Sprintf("site.use('/m%d', r);\n", i)
	}
	rows += "];\n"
	const loop = "for (const t of T) r.get(t.path, t.handler);\n"
	for _, tt := range []struct{ name, source string }{
		{"express", routeValueServers[0].open + rows + "const r = express.Router();\n" + loop + mounts},
		{"invented", routeValueServers[1].open + rows + "const r = new Site();\n" + loop + mounts},
		{"hapi", "const Hapi = require('@hapi/hapi'); const site = Hapi.server();\n" + rows + strings.Repeat("site.route(T);\n", 3)},
	} {
		report := scanSources(t, map[string]string{"server.js": routeValueRun + tt.source})
		made := 0
		for _, e := range report.Entries {
			if e.HTTP.Method == "GET" {
				made++
			}
		}
		if made < 7 || made > 9 { // the first one of each call, and six
			t.Errorf("%s: %d routes", tt.name, made)
		}
		if !gapKind(report.Gaps, "dynamic_registration_unresolved") {
			t.Errorf("%s: the limit leaves no note: %v", tt.name, report.Gaps)
		}
	}
}

// TestRouteLimitOfAFile: a file that makes many routes does not take all those of another
// file. It is read first, by the order of the names.
func TestRouteLimitOfAFile(t *testing.T) {
	defer func(limit, file int) { maxDerivedRoutes, fileRoutes = limit, file }(maxDerivedRoutes, fileRoutes)
	maxDerivedRoutes, fileRoutes = 6, 2
	rows := "const T = ["
	for i := range 20 {
		rows += fmt.Sprintf("{ p: '/r%d' }, ", i)
	}
	report := scanSources(t, map[string]string{
		"a_gen.js": chainHeader + rows + "];\nfor (const r of T) app.get(r.p, readFirst);\n",
		"z_app.js": chainHeader + "const U = [{ p: '/x', m: [signedIn] }, { p: '/y', m: [] }];\nfor (const r of U) app.put(r.p, ...r.m, readSecond);\n",
	})
	if !strings.Contains(entryNames(report), "PUT /y") || !gapKind(report.Gaps, "dynamic_registration_unresolved") {
		t.Errorf("routes %s, notes %v", entryNames(report), report.Gaps)
	}
}

// TestRouteLimitOfAScan: the routes that each file makes of its own end too. Many generated
// files make no more than the limit of the scan beyond the first route of each call, and each
// file where routes end gets a note.
func TestRouteLimitOfAScan(t *testing.T) {
	defer func(limit, file, scan int) { maxDerivedRoutes, fileRoutes, maxScanRoutes = limit, file, scan }(maxDerivedRoutes, fileRoutes, maxScanRoutes)
	maxDerivedRoutes, fileRoutes, maxScanRoutes = 2, 4, 10
	rows := "const T = ["
	for i := range 20 {
		rows += fmt.Sprintf("{ p: '/r%d' }, ", i)
	}
	files := map[string]string{}
	for i := range 10 {
		files[fmt.Sprintf("g%d.js", i)] = chainHeader + rows + "];\nfor (const r of T) app.get(r.p, readFirst);\n"
	}
	report := scanSources(t, files)
	made, noted := 0, map[string]bool{}
	for _, e := range report.Entries {
		if e.HTTP.Method == "GET" {
			made++
		}
	}
	for _, g := range report.Gaps {
		if g.Kind == "dynamic_registration_unresolved" {
			noted[g.At.File] = true
		}
	}
	if made != 10+10 { // the first route of each call, and ten
		t.Errorf("%d routes, want 20", made)
	}
	if len(noted) != 10 {
		t.Errorf("notes in %d files, want 10: %v", len(noted), report.Gaps)
	}
}

// TestRouteLimitKeepsNoLogin: when a limit stops the routes of a call, a route that the call
// made before has lost a twin, perhaps one without the login. Its login is not credited, and
// the entry says where the routes ended.
func TestRouteLimitKeepsNoLogin(t *testing.T) {
	paths := "'/p0'"
	for i := 1; i < maxValues+2; i++ {
		paths += fmt.Sprintf(", '/p%d'", i)
	}
	report := scanSources(t, map[string]string{"server.js": chainHeader + "app.use('/p0', signedIn);\napp.post([" + paths + "], readFirst);\n"})
	if accessOf(report, "/p0") != "unresolved" || accessOf(report, fmt.Sprintf("/p%d", maxValues)) != "" {
		t.Errorf("a list longer than the limit of a call: /p0 %q", accessOf(report, "/p0"))
	}

	defer func(limit, file, scan int) { maxDerivedRoutes, fileRoutes, maxScanRoutes = limit, file, scan }(maxDerivedRoutes, fileRoutes, maxScanRoutes)
	maxDerivedRoutes, fileRoutes, maxScanRoutes = 2, 0, 2
	const router = "import express from 'express'; import { exec } from 'node:child_process'; const r = express.Router();\n" +
		"r.get('/x0', (req, res) => { exec('cat ' + req.query.f, () => res.end()); });\nr.get('/x1', (req, res) => { exec('cat ' + req.query.g, () => res.end()); });\nexport default r;\n"
	files := map[string]string{}
	app := chainHeader
	for i := range 4 {
		files[fmt.Sprintf("g%d.js", i)] = router
		app += fmt.Sprintf("import g%d from './g%[1]d.js';\napp.use('/admin/g%[1]d', signedIn, g%[1]d);\napp.use('/v1/g%[1]d', g%[1]d);\n", i)
	}
	files["z_app.js"] = app
	report = scanSources(t, files)
	stoppedAt := 0
	for _, e := range report.Entries {
		if e.HTTP == nil || e.HTTP.Method == "USE" || !strings.HasPrefix(e.HTTP.Path, "/admin/") {
			continue
		}
		twin := strings.Replace(e.HTTP.Path, "/admin/", "/v1/", 1)
		if accessOf(report, twin) != "" {
			continue
		}
		stoppedAt++
		if access, _ := expressEntryAccess(e); access.Authentication != "unresolved" || !perhapsOpen(access) || !gapKind(e.Gaps, "dynamic_registration_unresolved") {
			t.Errorf("%s without %s: login %q %v, gaps %v", e.HTTP.Path, twin, access.Authentication, access.Gaps, e.Gaps)
		}
	}
	if stoppedAt == 0 {
		t.Errorf("no route lost its twin: %s", entryNames(report))
	}

	maxScanRoutes = 0
	for _, tt := range []struct{ name, source string }{
		{"list", chainHeader + "app.use('/l1', signedIn);\napp.post(['/l1', '/l2'], readFirst);\n"},
		{"rows", chainHeader + "const T = [{ p: '/l1' }, { p: '/l2' }];\nfor (const t of T) app.post(t.p, signedIn, readFirst);\n"},
	} {
		report := scanSources(t, map[string]string{"server.js": tt.source})
		if accessOf(report, "/l1") != "unresolved" || accessOf(report, "/l2") != "" {
			t.Errorf("%s: /l1 %q, /l2 %q", tt.name, accessOf(report, "/l1"), accessOf(report, "/l2"))
		}
		for _, e := range report.Entries {
			if e.HTTP != nil && e.HTTP.Method != "USE" && e.HTTP.Path == "/l1" && !gapKind(e.Gaps, "dynamic_registration_unresolved") {
				t.Errorf("%s: the entry does not say where the routes ended: %v", tt.name, e.Gaps)
			}
		}
	}
	for _, tt := range []struct{ name, source string }{
		{"invented", routeValueServers[1].open + "site.post(['/l1', '/l2'], show);\n"},
		{"hapi", "const Hapi = require('@hapi/hapi'); const site = Hapi.server();\nsite.route([{ method: 'GET', path: '/l1', handler: show }, { method: 'GET', path: '/l2', handler: show }]);\n"},
	} {
		report := scanSources(t, map[string]string{"server.js": routeValueRun + tt.source})
		if !strings.Contains(entryNames(report), "/l1") {
			t.Errorf("%s: routes %s", tt.name, entryNames(report))
		}
		for _, e := range report.Entries {
			if e.HTTP != nil && e.HTTP.Path == "/l1" && !gapKind(e.Gaps, "dynamic_registration_unresolved") {
				t.Errorf("%s: the entry does not say where the routes ended: %v", tt.name, e.Gaps)
			}
		}
	}
}

// TestMountLimitKeepsNoLogin: when a limit leaves a mount of a router out, the open way to
// its routes is perhaps the one that is gone. The routes that are kept carry the gap of the
// limit, and their login is not credited.
func TestMountLimitKeepsNoLogin(t *testing.T) {
	const router = "import express from 'express'; import { exec } from 'node:child_process'; const r = express.Router(); r.post('/x', (req, res) => { exec('cat ' + req.query.f, () => res.end()); }); export default r;"
	many := "import r from './r.js';\n"
	for i := range maxValues {
		many += fmt.Sprintf("app.use('/a%d', signedIn, r);\n", i)
	}
	for _, tt := range []struct{ name, source string }{
		{"128 places", many + "app.use('/open', r);\n"},
		{"a circle", "import r from './r.js';\nconst q = express.Router(); q.use('/q', q); q.use('/r', r);\napp.use('/a0', signedIn, r);\napp.use('/v', q);\n"},
	} {
		report := scanSources(t, map[string]string{"server.js": chainHeader + tt.source, "r.js": router})
		kept := 0
		for _, e := range report.Entries {
			if e.HTTP == nil || e.HTTP.Method == "USE" || !strings.HasPrefix(e.HTTP.Path, "/a") {
				continue
			}
			kept++
			if access, _ := expressEntryAccess(e); access.Authentication != "unresolved" || !perhapsOpen(access) || !gapKind(e.Gaps, "router_mount_limit") {
				t.Errorf("%s: %s login %q %v, gaps %v", tt.name, e.HTTP.Path, access.Authentication, access.Gaps, e.Gaps)
			}
		}
		if kept == 0 || !strings.Contains(commandRecords(report), " /a0/x") {
			t.Errorf("%s: routes %s, records %s", tt.name, entryNames(report), commandRecords(report))
		}
	}
	report := scanSources(t, map[string]string{"server.js": chainHeader + "import r from './r.js';\napp.use('/a0', signedIn, r);\napp.use('/open', r);\n", "r.js": router})
	if accessOf(report, "/a0/x") != "required" || accessOf(report, "/open/x") != "none" && accessOf(report, "/open/x") != "" {
		t.Errorf("two mounts: /a0/x %q, /open/x %q", accessOf(report, "/a0/x"), accessOf(report, "/open/x"))
	}
}

// TestMountLimitKeepsLoginsOnEveryWay: a way that a limit left out reaches the router through
// one of its mounts. A login in the route's own call, or in a use of the router, runs on that
// way too and stays required (so does one before every mount, see TestLoginBeforeEveryMount).
// A login of a mount call is perhaps not on it.
func TestMountLimitKeepsLoginsOnEveryWay(t *testing.T) {
	const handler = "(req, res) => { exec('cat ' + req.query.f, () => res.end()); }"
	router := func(body string) string {
		return "import express from 'express'; import { exec } from 'node:child_process'; import { expressjwt } from 'express-jwt';\n" +
			"const signedIn = expressjwt({ secret: 'k', algorithms: ['HS256'] }); const r = express.Router();\n" + body + "\nexport default r;"
	}
	mounts := func(on, prefix string) string {
		out := ""
		for i := range maxValues + 1 {
			out += fmt.Sprintf("%s.use('/%s%d', %s);\n", "app", prefix, i, on)
		}
		return out
	}
	for _, tt := range []struct{ name, router, source, path, want string }{
		{"login in the route's call", router("r.post('/x', signedIn, " + handler + ");"), mounts("r", "a"), "/a0/x", "required"},
		{"login in a use of the router", router("r.use(signedIn); r.post('/x', " + handler + ");"), mounts("r", "a"), "/a0/x", "required"},
		{"login in the only mount", router("r.post('/x', " + handler + ");"), "const mid = express.Router(); mid.use('/m', signedIn, r);\n" + mounts("mid", "a"), "/a0/m/x", "unresolved"},
		{"login in one mount of two", router("r.post('/x', " + handler + ");"), "const mid = express.Router(); mid.use('/m', signedIn, r);\napp.use('/open', r);\n" + mounts("mid", "a"), "/a0/m/x", "unresolved"},
	} {
		report := scanSources(t, map[string]string{"server.js": chainHeader + "import r from './r.js';\n" + tt.source, "r.js": tt.router})
		found := 0
		for _, e := range report.Entries {
			if e.HTTP == nil || e.HTTP.Path != tt.path {
				continue
			}
			found++
			if access, _ := expressEntryAccess(e); access.Authentication != tt.want || !gapKind(e.Gaps, "router_mount_limit") {
				t.Errorf("%s: %s login %q, want %q; %v, gaps %v", tt.name, tt.path, access.Authentication, tt.want, access.Gaps, e.Gaps)
			}
		}
		if found != 1 || !strings.Contains(commandRecords(report), "POST "+tt.path) {
			t.Errorf("%s: %d entries %s, records %s", tt.name, found, tt.path, commandRecords(report))
		}
	}
}

// TestLoginBeforeEveryMount: a use call on a receiver that mounts the router counts only when
// every mount that the scan knows of the router, also one that a limit left out, is one that
// it guards in this file. An export can be mounted elsewhere, so it perhaps runs then.
func TestLoginBeforeEveryMount(t *testing.T) {
	const head = "import express from 'express'; import { exec } from 'node:child_process'; import { expressjwt } from 'express-jwt';\n" +
		"const signedIn = expressjwt({ secret: 'k', algorithms: ['HS256'] }); const show = (req, res) => { exec('cat ' + req.query.f, () => res.end()); };\n"
	const cjs = "const express = require('express'); const { exec } = require('node:child_process'); const { expressjwt } = require('express-jwt');\n" +
		"const signedIn = expressjwt({ secret: 'k', algorithms: ['HS256'] }); const show = (req, res) => { exec('cat ' + req.query.f, () => res.end()); };\n"
	many := func(on, prefix string, n int) string {
		out := ""
		for i := range n {
			out += fmt.Sprintf("app.use('/%s%d', %s);\n", prefix, i, on)
		}
		return out
	}
	const guarded = "export const app = express(); app.use(signedIn);\nexport const r = express.Router(); r.post('/x', show);\napp.use('/a', r);\n"
	const other = "import express from 'express'; import { r } from './app.js';\nexport const admin = express();\n"
	const routes = "export const mid = express.Router(); mid.use(signedIn);\nexport const r = express.Router(); r.post('/x', show);\nmid.use('/m', r);\n"
	const server = "import express from 'express'; import { r, mid } from './routes.js';\nconst app = express(); app.use('/mid', mid);\n"
	const setup = "export function setup(a, r) { a.use(signedIn); r.post('/x', show); a.use('/a', r); }\n"
	const main = "import express from 'express'; import { setup } from './setup.js';\nconst app = express(); const shared = express.Router();\nsetup(app, shared);\nconst admin = express();\n"
	perhaps := []string{"unresolved", "none"}
	for _, tt := range []struct {
		name     string
		files    map[string]string
		path     string
		want     []string // either is right
		open     string   // a route of an open mount, perhaps none
		openWant []string
	}{
		{"one file", map[string]string{"app.js": head + "const app = express(); app.use(signedIn);\nconst r = express.Router(); r.post('/x', show);\napp.use('/a', r);\n"}, "/a/x", []string{"required"}, "", nil},
		{"not exported, open mount here", map[string]string{"app.js": head + "const app = express(); app.use(signedIn);\nconst r = express.Router(); r.post('/x', show);\napp.use('/a', r);\nconst admin = express(); admin.use('/open', r);\n"}, "/a/x", perhaps, "/open/x", []string{"none"}},
		{"exported, open mount elsewhere", map[string]string{"app.js": head + guarded, "other.js": other + "admin.use('/open', r);\n"}, "/a/x", perhaps, "/open/x", perhaps},
		{"module.exports, open mount elsewhere", map[string]string{"app.js": cjs + "const app = express(); app.use(signedIn);\nconst r = express.Router(); r.post('/x', show);\napp.use('/a', r);\nmodule.exports = { r };\n",
			"other.js": "const express = require('express'); const { r } = require('./app');\nconst admin = express(); admin.use('/open', r); admin.listen(81);\n"}, "/a/x", perhaps, "/open/x", perhaps},
		{"export default, open mount elsewhere", map[string]string{"app.js": head + "export const app = express(); app.use(signedIn);\nconst r = express.Router(); r.post('/x', show);\napp.use('/a', r);\nexport default r;\n",
			"other.js": "import express from 'express'; import r from './app.js';\nexport const admin = express(); admin.use('/open', r);\n"}, "/a/x", perhaps, "/open/x", perhaps},
		{"use of the router above, open mount elsewhere", map[string]string{"routes.js": head + routes, "server.js": server + "app.use('/open', r);\n"}, "/mid/m/x", perhaps, "/open/x", perhaps},
		{"router as a parameter, nothing else", map[string]string{"setup.js": head + setup, "main.js": main}, "/a/x", []string{"unresolved"}, "", nil},
		{"router as a parameter, mounted through a function elsewhere", map[string]string{"setup.js": head + setup, "main.js": main + "admin.use('/open', (q, s, n) => shared(q, s, n));\n"}, "/a/x", []string{"unresolved"}, "", nil},
		{"router as a parameter, served elsewhere", map[string]string{"setup.js": head + setup, "main.js": "import http from 'node:http';\n" + main + "http.createServer(shared).listen(81);\n"}, "/a/x", []string{"unresolved"}, "", nil},
		{"router made in the file, mounted in a loop after the login", map[string]string{"app.js": head + "const app = express(); app.use(signedIn);\nconst r = express.Router(); r.post('/x', show);\nfor (const p of ['/a', '/b']) app.use(p, r);\n"}, "/a/x", []string{"required"}, "/b/x", []string{"required"}},
		{"router as a parameter, open mount elsewhere", map[string]string{"setup.js": head + setup, "main.js": main + "admin.use('/open', shared);\n"}, "/a/x", perhaps, "/open/x", perhaps},
		{"limit: open mounts elsewhere", map[string]string{"app.js": head + guarded, "other.js": other + strings.ReplaceAll(many("r", "open", maxValues), "app.use", "admin.use")}, "/a/x", perhaps, "/open0/x", perhaps},
		{"limit: use of the router above", map[string]string{"routes.js": head + routes, "server.js": server + many("r", "a", maxValues)}, "/mid/m/x", perhaps, "/a0/x", perhaps},
		{"limit: router as a parameter", map[string]string{"setup.js": head + setup, "main.js": main + strings.ReplaceAll(many("shared", "open", maxValues), "app.use", "admin.use")}, "", nil, "/open0/x", perhaps},
		{"limit: every mount here after the login", map[string]string{"app.js": head + "const app = express(); app.use(signedIn);\nconst r = express.Router(); r.post('/x', show);\n" + many("r", "b", maxValues+1)}, "/b0/x", []string{"required"}, "", nil},
	} {
		report := scanSources(t, tt.files)
		for _, route := range []struct {
			path string
			want []string
		}{{tt.path, tt.want}, {tt.open, tt.openWant}} {
			if route.path == "" {
				continue
			}
			if got := accessOf(report, route.path); !slices.Contains(route.want, cmp.Or(got, "none")) {
				t.Errorf("%s: %s login %q, want %v: %s", tt.name, route.path, got, route.want, entryNames(report))
			}
			if !strings.Contains(commandRecords(report), "POST "+route.path) {
				t.Errorf("%s: no record of %s: %s", tt.name, route.path, commandRecords(report))
			}
		}
	}
}

// TestManyMountsAfterALogin: whether a use call runs before every mount of a router is
// answered once for each file and router, not again for each route and mount.
func TestManyMountsAfterALogin(t *testing.T) {
	skipUnderRace(t)
	source := "app.use(signedIn);\nconst r = express.Router(); r.post('/x', readFirst);\n"
	for i := range 200 {
		source += fmt.Sprintf("app.use('/b%d', r);\n", i)
	}
	start := time.Now()
	report := scanSources(t, map[string]string{"server.js": chainHeader + source})
	if took := time.Since(start); took > 5*time.Second { // 0.1 s; more than two minutes before
		t.Errorf("the scan took %s", took)
	}
	if accessOf(report, "/b0/x") != "required" {
		t.Errorf("/b0/x login %q", accessOf(report, "/b0/x"))
	}
}

// TestExportedRouterLosesPerhapsMiddleware: the middleware of a use call that perhaps runs
// before an exported router is not shown with its records: a body parser and a check of the
// input before the mount are then not read for the route.
func TestExportedRouterLosesPerhapsMiddleware(t *testing.T) {
	const source = "import express from 'express'; import { exec } from 'node:child_process';\nexport const app = express();\napp.use(express.json());\n" +
		"app.use((req, res, next) => { if (!/^[a-z]+$/.test(req.body.cmd)) return res.status(400).end(); next(); });\n" +
		"%sconst r = express.Router();\nr.post('/x', (req, res) => { exec('ls ' + req.body.cmd, () => res.end()); });\napp.use('/a', r);\n"
	for _, exported := range []bool{false, true} {
		report := scanSources(t, map[string]string{"app.js": fmt.Sprintf(source, map[bool]string{true: "export ", false: ""}[exported])})
		found := false
		for _, u := range report.Uses {
			if u.Kind != "command_execution_candidate" || u.Completeness == nil {
				continue
			}
			found = true
			if got := len(u.Completeness.Evidence["middleware_registration"]) > 0; got == exported {
				t.Errorf("exported %v: middleware with the record %v", exported, got)
			}
		}
		if !found {
			t.Errorf("exported %v: no command record: %s", exported, commandRecords(report))
		}
	}
}

// TestDeepMountKeepsTheLostWay: a router mounted with a login, and also at the end of a chain
// of routers that is too long, keeps the gap of the limit whichever file is read first. The
// routers of the chain have routes of their own, so their ways are known before its own:
// the last ones have no way left, and that a way was lost is kept for the routers below them.
func TestDeepMountKeepsTheLostWay(t *testing.T) {
	const router = "import express from 'express'; import { exec } from 'node:child_process'; const r = express.Router(); r.post('/x', (req, res) => { exec('cat ' + req.query.f, () => res.end()); }); export default r;"
	for _, file := range []string{"zz.js", "aa.js"} {
		for _, loginFirst := range []bool{true, false} {
			source := fmt.Sprintf("import r from './%s';\n", file)
			for i := range 40 {
				source += fmt.Sprintf("const c%d = express.Router(); c%[1]d.get('/h%[1]d', readSecond);\n", i)
			}
			chain := "app.use('/c', c0);\n"
			for i := range 39 {
				chain += fmt.Sprintf("c%d.use('/n', c%d);\n", i, i+1)
			}
			chain += "c39.use('/deep', r);\n"
			if loginFirst {
				source += "app.use('/a', signedIn, r);\n" + chain
			} else {
				source += chain + "app.use('/a', signedIn, r);\n"
			}
			report := scanSources(t, map[string]string{"server.js": chainHeader + source, file: router})
			found := 0
			for _, e := range report.Entries {
				if e.HTTP == nil || e.HTTP.Path != "/a/x" {
					continue
				}
				found++
				if access, _ := expressEntryAccess(e); access.Authentication != "unresolved" || !perhapsOpen(access) || !gapKind(e.Gaps, "router_mount_limit") {
					t.Errorf("%s, login first %v: /a/x login %q %v, gaps %v", file, loginFirst, access.Authentication, access.Gaps, e.Gaps)
				}
			}
			if found != 1 || !strings.Contains(commandRecords(report), "POST /a/x") || !gapKind(report.Gaps, "router_mount_limit") {
				t.Errorf("%s, login first %v: %d entries /a/x, records %s, notes %v", file, loginFirst, found, commandRecords(report), report.Gaps)
			}
		}
	}
}

// TestHandlerLimit: a list of handlers that is too long is one that is not read. A list
// that holds another one twice, and so on, ends there too.
func TestHandlerLimit(t *testing.T) {
	skipUnderRace(t)
	doubled := "const a0 = [mark, mark];\n"
	for i := 1; i < 30; i++ {
		doubled += fmt.Sprintf("const a%d = [...a%d, ...a%[2]d];\n", i, i-1)
	}
	start := time.Now()
	report := scanSources(t, map[string]string{"server.js": chainHeader + doubled + "app.get('/a', signedIn, ...a29, readFirst);\n"})
	if !strings.Contains(commandRecords(report), "GET /a") || accessOf(report, "/a") != "required" || !gapKind(report.Gaps, "dynamic_registration_unresolved") {
		t.Errorf("records %q, login %q, notes %v", commandRecords(report), accessOf(report, "/a"), report.Gaps)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("the scan took %s", took)
	}
}

// TestManyFunctions: the time for a name does not grow with the number of functions around it.
func TestManyFunctions(t *testing.T) {
	skipUnderRace(t)
	source := chainHeader + "const other = require('./other.js');\n"
	for i := range 3000 {
		source += fmt.Sprintf("function f%d(e, t) { var r = e.x; t.a = r; e.get(t, function () { return r; }); return g.use(e, t); }\n", i)
	}
	start := time.Now()
	scanSources(t, map[string]string{"server.js": source + "app.get('/a', readFirst);\n", "other.js": "module.exports = {};"})
	if took := time.Since(start); took > 20*time.Second { // it took more than a minute
		t.Errorf("the scan took %s", took)
	}
}

// TestDeepMounts: a chain of routers that is too long ends with a note, and the route stays.
func TestDeepMounts(t *testing.T) {
	source := ""
	for i := range 41 {
		source += fmt.Sprintf("const r%d = express.Router();\n", i)
	}
	for i := range 40 {
		source += fmt.Sprintf("r%d.use('/%[1]d', r%d);\n", i, i+1)
	}
	report := scanSources(t, map[string]string{"server.js": chainHeader + source + "r40.get('/x', readFirst); app.use('/a', r0);\n"})
	if commandRecords(report) == "" || !gapKind(report.Gaps, "router_mount_limit") {
		t.Errorf("records %q, notes %v", commandRecords(report), report.Gaps)
	}
	if notes := slices.DeleteFunc(slices.Clone(report.Gaps), func(g analysis.Gap) bool { return g.Kind != "router_mount_limit" }); len(notes) != 1 {
		t.Errorf("%d notes of the limit, want one for the file: %v", len(notes), notes)
	}
}
