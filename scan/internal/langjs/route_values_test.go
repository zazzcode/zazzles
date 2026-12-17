package langjs

import (
	"strings"
	"testing"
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
