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

// TestRouteIdentityPrefixUnread: a router that is handed to code that was not read keeps its
// own path, and its entries say so with the saved fact http.prefix_unread at the first such
// call. A router with a read way, a router that nothing mounts and a router that the scanner
// follows into the function it is handed to have no such fact.
func TestRouteIdentityPrefixUnread(t *testing.T) {
	const http = "import http from 'node:http';\nimport mount from 'mounting';\n"
	for _, tt := range []struct {
		name, source string
		files        map[string]string
		want         string // entries with the text of the call that the fact cites
	}{
		{"a function of a package that mounts it", "a.get('/b', show); mount(app, a);", nil, "GET /b at mount(app, a)"},
		{"the first of two calls", "a.get('/b', show); console.log(a); mount(app, a);", nil, "GET /b at console.log(a)"},
		{"a call that stands in another call", "a.get('/b', show); export const all = [mount(app, a)];", nil, "GET /b at mount(app, a)"},
		{"a function of the project that is not followed", "const add = (s, r) => { s.use('/a', r); }; a.get('/b', show); add(app, a);", nil, "GET /b at add(app, a)"},
		{"the application handed to a web server", "app.get('/d', show); const server = new http.Server(app); server.listen(80);", nil, "GET /d at new http.Server(app)"},
		{"routes of a function of the project on an application handed to a web server", "function configure(s) { s.get('/e', show); } const server = new http.Server(app); configure(app); app.get('/d', show);", nil, "GET /d at new http.Server(app), GET /e at new http.Server(app)"},
		{"the application handed to a function of the web server", "app.get('/d', show); http.createServer(app).listen(80);", nil, "GET /d at http.createServer(app)"},

		{"NO: a read mount", "a.get('/b', show); app.use('/a', a);", nil, "GET /a/b"},
		{"NO: a read mount and a call that is not read", "a.get('/b', show); app.use('/a', a); mount(app, a);", nil, "GET /a/b"},
		{"NO: mounted nowhere", "a.get('/b', show);", nil, "GET /b"},
		{"NO: a function of another file that the scanner follows", "const add = require('./add.js'); a.get('/b', show); add(app, a);",
			map[string]string{"add.js": "module.exports = (server, r) => { server.use('/a', r); };"}, "GET /a/b"},
		{"NO: routes that a function of another file writes on the application", "const routes = require('./routes.js'); routes(app);",
			map[string]string{"routes.js": "const { exec } = require('child_process');\nmodule.exports = (server) => { server.get('/d', (req, res) => { exec(req.query.f); }); };"}, "GET /d"},
		{"NO: a function of the same file that only uses it", "function configure(s) { s.get('/e', show); s.use(mark); } app.get('/d', show); configure(app);", nil, "GET /d, GET /e"},
		{"NO: routes of a function of the project on a router with a read mount", "function configure(s) { s.get('/e', show); } configure(a); app.use('/a', a); mount(app, a);", nil, "GET /e"},
		{"NO: a router mounted on one that is handed over", "c.get('/c', show); b.use('/b', c); mount(app, b);", nil, "GET /b/c"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"server.js": http + mountServers + tt.source + "\n"}
			for name, text := range tt.files {
				files[name] = text
			}
			report := scanSources(t, files)
			var got []string
			for _, e := range report.Entries {
				if e.HTTP == nil || e.HTTP.Method != "GET" {
					continue
				}
				name := e.Name
				if f := e.HTTP.PrefixUnread; f != nil {
					name += " at " + f.Text
					if f.Kind != analysis.RouterHandoverEvidence || f.Span.File != "server.js" || f.SHA256 == "" {
						t.Errorf("%s: the fact %+v", e.Name, f)
					}
				}
				got = append(got, name)
			}
			sort.Strings(got)
			if text := strings.Join(got, ", "); text != tt.want {
				t.Errorf("entries %q, want %q", text, tt.want)
			}
			if err := report.Catalog().Validate(); err != nil {
				t.Errorf("the report is not valid: %v", err)
			}
		})
	}
}
