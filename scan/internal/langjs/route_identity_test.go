package langjs

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The files of a route on a router that another file mounts. The route has one dangerous
// call and one render call; the application knows where its templates are.
var identityFiles = map[string]string{
	"routes/erase.js": "const express = require('express');\nconst { exec } = require('child_process');\nconst router = express.Router();\n" +
		"router.post('/', (req, res) => { exec('rm ' + req.body.name); res.render('erase', { name: req.body.name }); });\nmodule.exports = router;\n",
	"server.js": "const express = require('express');\nconst path = require('path');\nconst erase = require('./routes/erase');\nconst app = express();\n" +
		"app.set('views', path.join(__dirname, 'views'));\napp.set('view engine', 'ejs');\napp.use('/erase', erase);\napp.listen(3000);\n",
	"views/erase.ejs": "<p>Erased <%- name %></p>\n",
}

// identityRecords lists the records of a scan by entry, kind and place.
func identityRecords(report *analysis.AnalysisReport) []string {
	names := map[string]string{}
	for _, e := range report.Entries {
		names[e.ID] = e.Name
	}
	var out []string
	for _, u := range report.Uses {
		out = append(out, fmt.Sprintf("%s|%s|%s:%d", names[u.EntryID], u.Kind, u.Sink.Span.File, u.Sink.Span.StartLine))
	}
	sort.Strings(out)
	return out
}

func scanEntry(t *testing.T, files map[string]string, entry string) *analysis.AnalysisReport {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		writeSource(t, root, name, text)
	}
	report, err := Analyze(root, entry)
	if err != nil {
		t.Fatal(err)
	}
	return report
}

// TestRouteIdentityKeepsRecords: a mount moves the records of a route, it does not remove
// them (rule M4). Each record of the route scanned alone is on the mounted entry, at the
// same place and of the same kind, unless the list of replacements names the records that
// take its place: a render call whose template is found once the application is known.
func TestRouteIdentityKeepsRecords(t *testing.T) {
	replaced := map[string][]string{
		"xss_candidate|routes/erase.js:4": {"xss_candidate|views/erase.ejs:1"},
	}
	alone, mounted := map[string]bool{}, map[string]bool{}
	for _, r := range identityRecords(scanEntry(t, identityFiles, "routes/erase.js")) {
		name, record, _ := strings.Cut(r, "|")
		if name != "POST /" {
			t.Errorf("scanned alone: %s", r)
		}
		alone[record] = true
	}
	for _, r := range identityRecords(scanEntry(t, identityFiles, "")) {
		name, record, _ := strings.Cut(r, "|")
		if name != "POST /erase" {
			t.Errorf("scanned mounted: %s, want only POST /erase", r)
		}
		mounted[record] = true
	}
	if len(alone) == 0 {
		t.Fatal("no record when the route is scanned alone")
	}
	for record := range alone {
		if mounted[record] {
			continue
		}
		by, ok := replaced[record]
		if !ok {
			t.Errorf("%s is lost on the mounted entry", record)
		}
		for _, r := range by {
			if !mounted[r] {
				t.Errorf("%s is replaced by %s, which the mounted entry lacks", record, r)
			}
		}
	}
}

// TestRouteIdentityIDs: the identity of an entry is its registration and its way. On the
// same source no ID moves: these are the IDs of the build before 350 M.
func TestRouteIdentityIDs(t *testing.T) {
	files := map[string]string{
		"server.js": mountServers + "a.get('/b', show); c.get('/c', show); app.use('/1', a); app.use('/2', a); b.use('/b', c); app.use('/a', b); app.get('/d', show);\n",
	}
	ids := map[string][]string{}
	report := scanSources(t, files)
	for _, e := range report.Entries {
		ids[e.Name] = append(ids[e.Name], e.ID)
	}
	for _, u := range report.Uses {
		for _, e := range report.Entries {
			if e.ID == u.EntryID {
				ids[e.Name] = append(ids[e.Name], u.ID)
			}
		}
	}
	want := map[string][]string{
		"GET /1/b":   {"entry:v1:19f03c748460e6d27cfca148d499edd6fd9270c1b2807fd8d676b0f92b613fe6", "candidate:v1:c50764d3aae399568374f6238a583b5866e5b64abfb3ed774778f5953d17883a", "candidate:v1:5c759010ed51daf565dd20911d84616214de98bc7677bd5ca1eacdda25e00587"},
		"GET /2/b":   {"entry:v1:0e055cc2c0ea89cbdc44d42e5c5b05caaeb7b01d771a3b2acc1f46bd3f968775", "candidate:v1:d52a2b67daae5b07ae453274d19ec12aeee962865b18361409576d1748fc80cd", "candidate:v1:61217d22da80f13d1c0226e75da1a9f95a161bb419e872befc44772dd7b4aec7"},
		"GET /a/b/c": {"entry:v1:610d0d17cf5856963ee25d99046f0b01aa0fed7359f3233eb2e7c3e623bf22fc", "candidate:v1:ab33cb3b0cf2842fad41955e920c5bec277b92715cd4557946132b759a4092d7", "candidate:v1:b7fcc8165351183ef0e86ba1c4992a208846f7d5e87eb077f0807a167635fa93"},
		"GET /d":     {"entry:v1:09287a0d2cb1298a20afccbc497f1e27f697ba9aa6bb9db0a95c9008c1447d4a", "candidate:v1:a513d739e302a62b82f2d6448a9770cc3c80cb68a292a1561a3d0198304ee7cb", "candidate:v1:5f6c40c1fd94ab17ef9dc6b7fb289fd6021016c7e1f8761b4c2c999aadaa826e"},
		"USE /1":     {"entry:v1:0d11c9e1871fa93860180b32eddadd3aec735633cc1aae64123c7b58e1166a74"},
		"USE /2":     {"entry:v1:54137d200d6b9f6b7437520510a37bdf7898d7a9f329c4d85a9634cb2b079757"},
		"USE /a":     {"entry:v1:978e2d7f3ceefd85521efa42ec136cb7e37ed85016a27feda9aafacd474209cb"},
		"USE /a/b":   {"entry:v1:f0a9615b9636d14915a3e5a8c1fb6bc559db5f99ca65c9e75ccd1b8278ad92a3"},
	}
	if len(ids) != len(want) {
		t.Errorf("entries %q", entryNames(report))
	}
	for name, list := range want {
		got := ids[name]
		sort.Strings(got)
		sort.Strings(list)
		if strings.Join(got, " ") != strings.Join(list, " ") {
			t.Errorf("%s: the IDs moved:\n got %q\nwant %q", name, got, list)
		}
	}
}

// TestRouteIdentityPrefixUnread: a prefix exists only where a router is hung on another
// object. A call that is not read and that gets a router with routes and a second object of
// the project that holds routes (another argument, or the object the call is made on) can
// be such a mount: the entries of the router keep their own path and say so with the saved
// fact http.prefix_unread at the first such call. A call that gets one object alone, a
// router with a read way, a router that nothing mounts and a router that the scanner reads
// inside the function it is handed to have no such fact.
func TestRouteIdentityPrefixUnread(t *testing.T) {
	const head = "import http from 'node:http';\nimport mount from 'mounting';\nimport pkg from 'pkg';\n"
	const configure = "function configure(s) { s.get('/e', show); } "
	const twoRouters = "a.get('/b', show); b.get('/own', show); "
	const inClass = "class Site { constructor() { this.app = express(); this.app.get('/d', show); this.r = express.Router(); this.r.get('/b', show); "
	for _, tt := range []struct {
		name, source string
		files        map[string]string
		want         string // GET entries, with the text of the call that the fact cites
	}{
		{"a function of a package that gets the application and the router", "a.get('/b', show); mount(app, a);", nil, "GET /b at mount(app, a)"},
		{"the first call that gets a second object", "a.get('/b', show); console.log(a); pkg.keep(a); mount(app, a); mount(b, a);", nil, "GET /b at mount(app, a)"},
		{"a call that stands in another call", "a.get('/b', show); export const all = [mount(app, a)];", nil, "GET /b at mount(app, a)"},
		{"the object that the call is made on", "a.get('/b', show); app.register('admin', a);", nil, "GET /b at app.register('admin', a)"},
		{"the object that the call is made on, behind a call", "a.get('/b', show); pkg.wrap(app).attach(a);", nil, "GET /b at pkg.wrap(app).attach(a)"},
		{"each of the two objects", "app.get('/d', show); a.get('/b', show); mount(app, a);", nil, "GET /b at mount(app, a), GET /d at mount(app, a)"},
		{"a method of a package that gets the application and the router", "a.get('/b', show); pkg.mount(app, a);", nil, "GET /b at pkg.mount(app, a)"},
		{"a method of a package, and a router below", "c.get('/c', show); b.use('/b', c); pkg.mount(app, b);", nil, "GET /b/c at pkg.mount(app, b)"},
		{"a new expression", "a.get('/b', show); new pkg.Site(app, a);", nil, "GET /b at new pkg.Site(app, a)"},
		// The router counts wherever its name stands inside the arguments.
		{"in an object", "a.get('/b', show); mount(app, { router: a });", nil, "GET /b at mount(app, { router: a })"},
		{"both in one object", "a.get('/b', show); mount({ app, a });", nil, "GET /b at mount({ app, a })"},
		{"in a list", "a.get('/b', show); mount(app, [a]);", nil, "GET /b at mount(app, [a])"},
		{"in a condition", "a.get('/b', show); mount(app, process.env.X ? a : null);", nil, "GET /b at mount(app, process.env.X ? a : null)"},
		{"in a list that a name stands for", "a.get('/b', show); const rs = [a]; mount(app, ...rs);", nil, "GET /b at mount(app, ...rs)"},
		{"by another name", "a.get('/b', show); const t = a; mount(app, t);", nil, "GET /b at mount(app, t)"},
		{"in a call inside the arguments", "function keep(r) { return r; } a.get('/b', show); pkg.mount(app, keep(a));", nil, "GET /b at pkg.mount(app, keep(a))"},
		{"as a member of an object", "const box = { r: a }; a.get('/b', show); mount(app, box.r);", nil, "GET /b at mount(app, box.r)"},
		{"as what a method of it returns", "a.get('/b', show); mount(app, a.routes());", nil, "GET /b at mount(app, a.routes())"},
		{"on a name that a subscript picks", "a.get('/b', show); pkg['mount'](app, a);", nil, "GET /b at pkg['mount'](app, a)"},
		{"a method named as a route method, on an object that holds no routes", "a.get('/b', show); pkg.get(app, a);", nil, "GET /b at pkg.get(app, a)"},
		{"not a name inside a function in the arguments", "a.get('/b', show); b.get('/own', show); mount(app, b, () => a);", nil, "GET /b, GET /own at mount(app, b, () => a)"},
		// A function of the project reads the router only when it does nothing with the
		// parameter but member accesses.
		{"a function of the project that hands the parameter on", "const add = (s, r) => { s.use('/a', r); }; a.get('/b', show); add(app, a);", nil, "GET /b at add(app, a)"},
		{"a function of the project that gives the parameter another name", "function keep(s, r) { const t = r; pkg.mount(s, t); } a.get('/b', show); keep(app, a);", nil, "GET /b at keep(app, a)"},
		{"a function of the project that returns the parameter", "function keep(s, r) { return r; } a.get('/b', show); keep(app, a);", nil, "GET /b at keep(app, a)"},
		{"a function of the project that stores the parameter", "const reg = {}; function keep(s, r) { reg.r = r; } a.get('/b', show); keep(app, a);", nil, "GET /b at keep(app, a)"},
		{"a function of the project that uses the parameter as a key", "const reg = {}; function keep(s, r) { reg[r] = s.name; } a.get('/b', show); keep(app, a);", nil, "GET /b at keep(app, a)"},
		{"a function of the project that takes the parameter apart", "function keep(s, { stack }) { pkg.mount(s, stack); } a.get('/b', show); keep(app, a);", nil, "GET /b at keep(app, a)"},
		{"a function of the project that gets the router inside an object", "function keep(o) { pkg.mount(o.app, o.r); } a.get('/b', show); keep({ app, r: a });", nil, "GET /b at keep({ app, r: a })"},
		// A member counts as a name does: a server written as a class.
		{"members of this, a function of a package", inClass + "mount(this.app, this.r); } }", nil, "GET /b at mount(this.app, this.r), GET /d at mount(this.app, this.r)"},
		{"members of this, a method of a package", inClass + "pkg.mount(this.app, this.r); } }", nil, "GET /b at pkg.mount(this.app, this.r), GET /d at pkg.mount(this.app, this.r)"},
		{"members of this, the object that the call is made on", inClass + "this.app.register('x', this.r); } }", nil, "GET /b at this.app.register('x', this.r), GET /d"},
		{"members of this, in another method, an application without routes of its own", "class Site { constructor() { this.app = express(); this.r = express.Router(); this.r.get('/b', show); } start() { mount(this.app, this.r); } }", nil, "GET /b at mount(this.app, this.r)"},
		{"an application without routes of its own, by another name", "a.get('/b', show); const t = app; mount(t, a);", nil, "GET /b at mount(t, a)"},
		// A name that a loop or a call gives its value stands for the router, as in a mount.
		{"the variable of a loop that stands for the application", "a.get('/b', show); for (const s of [app]) { mount(s, a); }", nil, "GET /b at mount(s, a)"},
		{"the variable of a loop", twoRouters + "for (const r of [a, b]) { mount(app, r); }", nil, "GET /b at mount(app, r), GET /own at mount(app, r)"},
		{"a name taken out of the element of a loop", twoRouters + "for (const [p, r] of [['/a', a], ['/b', b]]) { mount(app, r); }", nil, "GET /b at mount(app, r), GET /own at mount(app, r)"},
		{"the parameter of a function that a list calls", twoRouters + "[a, b].forEach((r) => { mount(app, r); });", nil, "GET /b at mount(app, r), GET /own at mount(app, r)"},
		{"the parameter of a function that a list calls, a method of a package", twoRouters + "[a, b].forEach((r) => { pkg.mount(app, r); });", nil, "GET /b at pkg.mount(app, r), GET /own at pkg.mount(app, r)"},
		{"the parameter of a function that a list calls, the object that the call is made on", twoRouters + "[a, b].forEach((r) => { app.register('x', r); });", nil, "GET /b at app.register('x', r), GET /own at app.register('x', r)"},
		{"a member of the element of a loop", twoRouters + "for (const o of [{ r: a }, { r: b }]) { mount(app, o.r); }", nil, "GET /b at mount(app, o.r), GET /own at mount(app, o.r)"},
		{"a member of the element of a loop, and not its other members", twoRouters + "for (const o of [{ r: a, other: b }]) { mount(app, o.r); }", nil, "GET /b at mount(app, o.r), GET /own"},
		{"a parameter that stands for the application", "function keep(s) { s.register('x', a); } a.get('/b', show); keep(app);", nil, "GET /b at s.register('x', a)"},
		{"the parameter of a function of the project that gets it alone", "function keep(r) { pkg.mount(app, r); } a.get('/b', show); keep(a);", nil, "GET /b at pkg.mount(app, r)"},
		{"the parameter of a function of the project that gets it alone, a function of a package", "function keep(r) { mount(app, r); } a.get('/b', show); keep(a);", nil, "GET /b at mount(app, r)"},
		{"the parameter of a function written as an arrow", "const keep = (r) => app.register('x', r); a.get('/b', show); keep(a);", nil, "GET /b at app.register('x', r)"},
		{"the parameter of a function in a function", "function inner(r) { pkg.mount(app, r); } function keep(r) { inner(r); } a.get('/b', show); keep(a);", nil, "GET /b at pkg.mount(app, r)"},
		{"the parameter of a function that a list calls with each router", "function keep(r) { pkg.mount(app, r); } " + twoRouters + "[a, b].forEach((r) => keep(r));", nil, "GET /b at pkg.mount(app, r), GET /own at pkg.mount(app, r)"},
		{"the parameter of a function that a loop calls with each router", "function keep(r) { pkg.mount(app, r); } " + twoRouters + "for (const r of [a, b]) { keep(r); }", nil, "GET /b at pkg.mount(app, r), GET /own at pkg.mount(app, r)"},
		{"both parameters of a function of the project, with routes written on them", "function setup(s, r) { s.get('/e', show); r.get('/f', show); mount(s, r); } a.get('/b', show); setup(app, a);", nil, "GET /b at setup(app, a), GET /e at mount(s, r), GET /f at mount(s, r)"},
		{"routes of a function of the project only, a method of a package", configure + "configure(a); pkg.mount(app, a);", nil, "GET /e at pkg.mount(app, a)"},
		// A router mounted on a router that is handed over lacks the same prefix (rule M.3).
		{"a router mounted on one that is handed over", "c.get('/c', show); b.get('/own', show); b.use('/b', c); mount(app, b);", nil, "GET /b/c at mount(app, b), GET /own at mount(app, b)"},
		// Inside a function that the scanner reads, the parameter is the router that the call passes.
		{"routes of a function of the project on a router that is handed over", configure + "configure(a); a.get('/b', show); mount(app, a);", nil, "GET /b at mount(app, a), GET /e at mount(app, a)"},
		{"routes of a function of the project on a router below one that is handed over", configure + "configure(c); c.get('/c', show); b.use('/b', c); mount(app, b);", nil, "GET /b/c at mount(app, b), GET /e at mount(app, b)"},
		{"routes of a function in a function", "function outer(s) { configure(s); } " + configure + "outer(a); mount(app, a);", nil, "GET /e at mount(app, a)"},
		{"routes of a function of the project on a member that is handed over", "const box = { app }; " + configure + "configure(box.app); a.get('/b', show); mount(app, a);", nil, "GET /b at mount(app, a), GET /e at mount(app, a)"},
		{"routes of a function of the project only, for a package without a reader", "import { Site } from 'invented'; const top = new Site(), r = new Site(); top.get('/t', show); " + configure + "configure(r); mount(top, r);", nil, "GET /e at mount(top, r), GET /t at mount(top, r)"},
		// An object that the package of an object with routes makes holds routes too, for any
		// package: an application without a route of its own (review pass 3).
		{"an application without routes of its own, of a package without a reader", "import { Site } from 'invented'; const top = new Site(), r = new Site(); r.get('/b', show); mount(top, r);", nil, "GET /b at mount(top, r)"},
		{"an application without routes of its own, the object that the call is made on", "import { Site } from 'invented'; const top = new Site(), r = new Site(); r.get('/b', show); top.register(r, { prefix: '/v1' });", nil, "GET /b at top.register(r, { prefix: '/v1' })"},
		{"an application and a router that two functions of one package make", "import fw, { Router } from 'third'; const top = fw(), r = Router(); r.get('/b', show); mount(top, r);", nil, "GET /b at mount(top, r)"},
		{"an application and a router that two members of one package make", "const third = require('third'); const top = third.create(), r = new third.Router(); r.get('/b', show); mount(top, r);", nil, "GET /b at mount(top, r)"},
		{"an application that a package makes where it is loaded", "const top = require('third')(), r = require('third').Router(); r.get('/b', show); mount(top, r);", nil, "GET /b at mount(top, r)"},
		{"an application without routes of its own, beside a router whose routes a function of the project writes", "import { Site } from 'invented'; const top = new Site(), r = new Site(); " + configure + "configure(r); mount(top, r);", nil, "GET /e at mount(top, r)"},
		{"a read mount of the parameter of a function of the same file", "function keep(r) { app.use('/v', r); } a.get('/b', show); keep(a);", nil, "GET /b at app.use('/v', r)"},
		{"NO: a read mount of the parameter without a path", "function keep(r) { app.use(r); } a.get('/b', show); keep(a);", nil, "GET /b"},
		{"NO: a read mount of the parameter without a path, in an arrow function", "const keep = (r) => { app.use(r); }; a.get('/b', show); keep(a);", nil, "GET /b"},
		// The edges of that rule (review pass 5), all of one cause: a parameter is not bound
		// to the router in its own file, so the form of the call decides. Too wide: the path is
		// whole only when the object of the mount has no prefix itself. Too narrow: two calls
		// that add no prefix say the sentence. The follow-up that binds a parameter closes them.
		{"NO, LIMIT: a read mount of the parameter without a path on a router with a prefix", "function keep(r) { b.use(r); } a.get('/b', show); b.get('/own', show); keep(a); app.use('/api', b);", nil, "GET /api/own, GET /b"},
		{"LIMIT: a function of the project that mounts one parameter on the other without a path", "const add = (s, r) => { s.use(r); }; a.get('/b', show); add(app, a);", nil, "GET /b at add(app, a)"},
		{"LIMIT: a read mount of the parameter behind a function, without a path", "function keep(r) { app.use(mark, r); } a.get('/b', show); keep(a);", nil, "GET /b at app.use(mark, r)"},
		{"a parameter with a default", "function keep(r = null) { mount(app, r); } a.get('/b', show); keep(a);", nil, "GET /b at mount(app, r)"},
		{"routes on a name for one of two routers", "const x = process.env.X ? a : b; x.get('/r', show); b.get('/own', show); mount(app, b);", nil, "GET /own at mount(app, b), GET /r at mount(app, b)"},

		// One object alone: nothing of the project that it could be hung on.
		{"NO: the application handed to a web server", "app.get('/d', show); const server = new http.Server(app); server.listen(80);", nil, "GET /d"},
		{"NO: the application handed to a function of the web server", "app.get('/d', show); http.createServer(app).listen(80);", nil, "GET /d"},
		{"NO: routes of a function of the project on an application handed to a web server", configure + "const server = new http.Server(app); configure(app); app.get('/d', show);", nil, "GET /d, GET /e"},
		{"NO: a call that gets the router alone", "a.get('/b', show); console.log(a);", nil, "GET /b"},
		// The documented limit (issue 424): a package that owns the application mounts the router itself.
		{"NO, LIMIT: a package that gets the router alone and mounts it", "a.get('/b', show); pkg.register(a);", nil, "GET /b"},
		{"NO: a second object that stands only inside a function", "a.get('/b', show); mount(a, () => app);", nil, "GET /b"},
		{"NO: a second object that holds no routes", "const db = pkg.connect(); a.get('/b', show); mount(db, a);", nil, "GET /b"},
		{"NO: a read mount", "a.get('/b', show); app.use('/a', a);", nil, "GET /a/b"},
		{"NO: a method of a package that gets a path and the router is a mount", "a.get('/b', show); pkg.mountUnder('/admin', a); mount(app, a);", nil, "GET /admin/b"},
		{"NO: a read mount and a call that is not read", "a.get('/b', show); app.use('/a', a); mount(app, a);", nil, "GET /a/b"},
		{"NO: mounted nowhere", "a.get('/b', show);", nil, "GET /b"},
		{"NO: a router whose own prefix is not read keeps that gap alone", "import { Site } from 'invented'; const r = new Site({ prefix: process.env.P }); r.get('/b', show); mount(app, r);", nil, "GET /b"},
		{"NO: a route whose handler is a router is read as a route", "a.get('/b', show); app.all('/x', a);", nil, "GET /b"},
		{"NO: a function of another file that the scanner follows", "const add = require('./add.js'); a.get('/b', show); add(app, a);",
			map[string]string{"add.js": "module.exports = (server, r) => { server.use('/a', r); };"}, "GET /a/b"},
		{"NO: routes that a function of another file writes on the application", "const routes = require('./routes.js'); routes(app);",
			map[string]string{"routes.js": "const { exec } = require('child_process');\nmodule.exports = (server) => { server.get('/d', (req, res) => { exec(req.query.f); }); };"}, "GET /d"},
		{"NO: a function of the same file that only uses it", "function configure(s, r) { s.get('/e', show); s.use(mark); r['get']('/f', show); } app.get('/d', show); configure(app, a);", nil, "GET /d, GET /e, GET /f"},
		{"NO: a sibling of a router whose parameter gets the fact", configure + "configure(a); configure(b); b.get('/own', show); mount(app, a);", nil, "GET /e at mount(app, a), GET /own"},
		{"NO: a function of the project that hands its parameter on alone", "function keep(r) { pkg.register(r); } a.get('/b', show); keep(a);", nil, "GET /b"},
		{"NO: a router that the function does not get", "function keep(r) { pkg.mount(app, r); } a.get('/b', show); b.get('/own', show); keep(a);", nil, "GET /b at pkg.mount(app, r), GET /own"},
		{"NO: another object that is passed for the same parameter holds no routes", "const db = pkg.connect(); function keep(r) { pkg.log(r); } a.get('/b', show); c.get('/c', show); keep(a); keep(db); mount(db, c);", nil, "GET /b, GET /c"},
		{"NO: a read mount and a function that hands its parameter on", "function keep(r) { pkg.mount(app, r); } a.get('/b', show); app.use('/a', a); keep(a);", nil, "GET /a/b"},
		{"NO: the application passed for a parameter is no second object beside itself", "function keep(r) { pkg.mount(app, r); } app.get('/d', show); keep(app);", nil, "GET /d"},
		{"NO: two routers that are passed for one parameter are not both in the call", "function keep(r) { pkg.register(r); } a.get('/b', show); b.get('/own', show); keep(a); keep(b);", nil, "GET /b, GET /own"},
		{"NO: a parameter with routes and the router that it stands for are one object", "function keep(r) { r.get('/f', show); pkg.register(r); } a.get('/b', show); keep(a);", nil, "GET /b, GET /f"},
		{"NO: an object that a parameter makes", "function build(make) { const top = make(); const r = make.Router(); r.get('/b', show); mount(top, r); } build(pkg);", nil, "GET /b"},
		{"NO: an object of a package that makes no object with routes", "import { Site } from 'invented'; const db = pkg.connect(), r = new Site(); r.get('/b', show); mount(db, r);", nil, "GET /b"},
		// The package of the application makes no object with routes: two packages, as Koa and its router.
		{"NO, LIMIT: an application without routes of its own, of another package than the router", "import Top from 'top'; import Router from 'top-router'; const top = new Top(), r = new Router(); r.get('/b', show); mount(top, r);", nil, "GET /b"},
		// The object that the call is made on is the second object and never the one that is handed.
		{"NO, LIMIT: the router is the object that the call is made on", "app.get('/d', show); a.get('/b', show); a.attachTo('admin', app);", nil, "GET /b, GET /d at a.attachTo('admin', app)"},
		// A call on a router that gets one object alone is read as a mount without a path, whatever the method is called.
		{"NO: a call on a router that gets the application alone", "app.get('/d', show); a.get('/b', show); a.attachTo(app);", nil, "GET /b, GET /d"},
		// The name is read as far as the scan reads the router of a mount written at the same place.
		{"NO, LIMIT: another name for a parameter", "function keep(r) { const t = r; pkg.mount(app, t); } a.get('/b', show); keep(a);", nil, "GET /b"},
		{"NO, LIMIT: a rest parameter", "function keep(...rs) { mount(app, ...rs); } a.get('/b', show); keep(a);", nil, "GET /b"},
		{"NO, LIMIT: a list made inside the function", "function keep(r) { [r].forEach((x) => mount(app, x)); } a.get('/b', show); keep(a);", nil, "GET /b"},
		{"NO, LIMIT: a function inside a loop that the list does not call", twoRouters + "for (const r of [a, b]) { pkg.later(() => mount(app, r)); }", nil, "GET /b, GET /own"},
		{"NO, LIMIT: a list behind a call", twoRouters + "[a, b].filter(Boolean).forEach((r) => mount(app, r));", nil, "GET /b, GET /own"},
		{"NO, LIMIT: a named function that a list calls", "function keep(r) { mount(app, r); } " + twoRouters + "[a, b].forEach(keep);", nil, "GET /b, GET /own"},
		{"NO, LIMIT: a parameter passed on through five functions", "function f5(r) { pkg.mount(app, r); } function f4(r) { f5(r); } function f3(r) { f4(r); } function f2(r) { f3(r); } function f1(r) { f2(r); } a.get('/b', show); f1(a);", nil, "GET /b"},
		{"a parameter passed on through four functions", "function f4(r) { pkg.mount(app, r); } function f3(r) { f4(r); } function f2(r) { f3(r); } function f1(r) { f2(r); } a.get('/b', show); f1(a);", nil, "GET /b at pkg.mount(app, r)"},
		{"NO, LIMIT: a router past the elements that a loop reads", "a.get('/b', show); for (const r of [" + strings.Repeat("c, ", maxValues+1) + "a]) { mount(app, r); }", nil, "GET /b"},
		{"NO: a loop of read mounts", "a.get('/b', show); b.get('/own', show); for (const r of [a, b]) { app.use('/v', r); }", nil, "GET /v/b, GET /v/own"},
		// A value stored in a member is not followed.
		{"NO, LIMIT: stored by one call and handed over by another", "const reg = {}; function keep(r) { reg.r = r; } a.get('/b', show); keep(a); pkg.mount(app, reg.r);", nil, "GET /b"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"server.js": head + mountServers + tt.source + "\n"}
			for name, text := range tt.files {
				files[name] = text
			}
			report := scanSources(t, files)
			if text := prefixFacts(t, report, false); text != tt.want {
				t.Errorf("entries %q, want %q", text, tt.want)
			}
			if err := report.Catalog().Validate(); err != nil {
				t.Errorf("the report is not valid: %v", err)
			}
		})
	}
}

// prefixFacts lists the GET entries with the text of the call that their fact cites, or
// only those that have the fact.
func prefixFacts(t *testing.T, report *analysis.AnalysisReport, only bool) string {
	t.Helper()
	var got []string
	for _, e := range report.Entries {
		if e.HTTP == nil || e.HTTP.Method != "GET" {
			continue
		}
		name := e.Name
		f := e.HTTP.PrefixUnread
		if f != nil {
			name += " at " + f.Text
			if f.Kind != analysis.RouterHandoverEvidence || f.Span.File != "server.js" || f.SHA256 == "" {
				t.Errorf("%s: the fact %+v", e.Name, f)
			}
		}
		if f != nil || !only {
			got = append(got, name)
		}
	}
	sort.Strings(got)
	return strings.Join(got, ", ")
}

// TestRouteIdentityReadCallIsNoHandover: the fact never cites a call that the scanner
// reads for the router, whatever the path of the entry is: a mount of the router, and a
// call of a function of the project that only uses its parameter. A read mount of a
// parameter that stands for the router gives the router no prefix and is cited
// (TestRouteIdentityPrefixUnread), until the parameter is bound in its own file.
func TestRouteIdentityReadCallIsNoHandover(t *testing.T) {
	for _, source := range []string{
		"function configure(s) { s.get('/e', show); } configure(a); app.use('/a', a);",
		"function configure(s, r) { s.use('/a', r); } a.get('/b', show); app.use('/a', a); configure(b, a);",
		"function configure(s, r) { r.get('/e', show); s.get('/f', show); } app.use('/a', a); configure(app, a);",
	} {
		report := scanSources(t, map[string]string{"server.js": mountServers + source + "\n"})
		if got := prefixFacts(t, report, true); got != "" {
			t.Errorf("%s: %s", source, got)
		}
	}
}

// TestRouteIdentityParameterInItsOwnFile is a known gap, found in review pass 1 of 350 M
// and older than it: routes written on the parameter of a function of the same file do not
// get the prefix of the router that the call passes, and nothing says so. A function of
// another file gives GET /a/e. Its own pull request binds the parameter as the reader of
// other files does; entry names and IDs of such routes change, so it needs the comparison
// of the sample applications.
func TestRouteIdentityParameterInItsOwnFile(t *testing.T) {
	t.Skip("known gap: the parameter of a function of the same file is not bound to the router that the call passes (follow-up pull request of 350 M)")
	report := scanSources(t, map[string]string{"server.js": mountServers + "function configure(s) { s.get('/e', show); } configure(a); app.use('/a', a);\n"})
	if got := prefixFacts(t, report, false); got != "GET /a/e" {
		t.Errorf("entries %q, want GET /a/e", got)
	}
}

// TestRouteIdentityMountLimitsAsBefore: the search for calls that are not read leaves the
// ways of a router as the routes find them. Where a limit cuts the ways (routers mounted in
// a circle, or deeper than 32 levels), what is kept depends on which router is asked first,
// so a pass that asks before the routes do would move entries, uses and the mount that the
// limit cites. These are the entries, uses and limits of the build before 350 M.
func TestRouteIdentityMountLimitsAsBefore(t *testing.T) {
	var deep strings.Builder
	deep.WriteString("const r0 = express.Router(); r0.get('/x', show); ")
	for i := 1; i < 40; i++ {
		fmt.Fprintf(&deep, "const r%d = express.Router(); r%d.use('/p%d', r%d); ", i, i, i, i-1)
	}
	deep.WriteString("app.use('/top', r39);")
	for _, tt := range []struct {
		name, source, entries string
		uses                  int
		limit                 string // the mount that the limit of the report cites, with the count
	}{
		{"a circle", "b.get('/own', show); a.get('/b', show); a.use('/x', b); b.use('/y', a); app.use('/v', a);",
			"GET /v/b, GET /v/x/own, GET /v/x/y/b", 6, "a.use('/x', b)"},
		{"a circle, the other router first", "a.get('/b', show); b.get('/own', show); b.use('/y', a); a.use('/x', b); app.use('/v', a);",
			"GET /v/b, GET /v/x/own", 4, "b.use('/y', a)"},
		{"deeper than 32 levels", deep.String(), "GET /x", 2, "r33.use('/p33', r32) (8 mounts in this file)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := mountServers + tt.source + "\n"
			report := scanSources(t, map[string]string{"server.js": source})
			if got := prefixFacts(t, report, false); got != tt.entries {
				t.Errorf("entries %q, want %q", got, tt.entries)
			}
			if len(report.Uses) != tt.uses {
				t.Errorf("%d uses, want %d", len(report.Uses), tt.uses)
			}
			var limits []string
			for _, g := range report.Gaps {
				if g.Kind == "router_mount_limit" {
					_, count, _ := strings.Cut(g.Detail, mountLimitDetail)
					limits = append(limits, source[g.At.StartByte:g.At.EndByte]+count)
				}
			}
			if got := strings.Join(limits, ", "); got != tt.limit {
				t.Errorf("the limit cites %q, want %q", got, tt.limit)
			}
		})
	}
}
