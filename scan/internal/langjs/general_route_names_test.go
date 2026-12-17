package langjs

import (
	"maps"
	"strings"
	"testing"
)

// The handler of a route that is known only by its form is its whole function with its
// name, as the question about who calls it shows it: the name that the function has, or
// that of what holds it (review 2 of pull request 315).
func TestGeneralRouteHandlerNames(t *testing.T) {
	report := scanSources(t, map[string]string{
		"app.js": "const { exec } = require('child_process');\nconst Router = require('@koa/router');\nconst router = new Router();\n" +
			"router.get('/arrow', async (ctx) => { exec('ping ' + ctx.query.h); });\n" +
			"router.get('/named', async function namedHandler(ctx) { exec('dig ' + ctx.query.h); });\n" +
			"async function declared(ctx) { exec('host ' + ctx.query.h); }\nrouter.get('/declared', declared);\n" +
			"const arrowConst = async ctx => { exec('whois ' + ctx.query.h); };\nrouter.get('/const', arrowConst);\n" +
			"const ctrl = { show(ctx) { exec('cat ' + ctx.query.f); }, list: async (ctx) => { exec('find ' + ctx.query.f); } };\nrouter.get('/obj', ctrl.show);\nrouter.get('/obj2', ctrl.list);\n" +
			"class Ctl { run(ctx) { exec('nslookup ' + ctx.query.h); } }\nconst c = new Ctl();\nrouter.get('/cls', c.run.bind(c));\n" +
			"const handlers = require('./handlers');\nrouter.get('/ping', handlers.ping);\nmodule.exports = router;\n",
		"handlers.js": "const { exec } = require('child_process');\nexports.ping = async (ctx) => { exec('ping ' + ctx.query.h); };\n",
	})
	callables := map[string][2]string{}
	for _, c := range report.Callables {
		callables[c.ID] = [2]string{c.Name, c.Definition.Text}
	}
	names, heads := map[string]string{}, map[string]string{}
	for _, b := range report.DispatchBindings {
		for _, e := range report.Entries {
			if e.ID == b.EntryID && e.HTTP != nil && e.HTTP.Framework == generalFramework {
				c := callables[b.CallableID]
				names[e.Name] = c[0]
				heads[e.Name], _, _ = strings.Cut(c[1], " {")
			}
		}
	}
	want := map[string]string{"GET /arrow": "", "GET /named": "namedHandler", "GET /declared": "declared", "GET /const": "arrowConst",
		"GET /obj": "ctrl.show", "GET /obj2": "ctrl.list", "GET /cls": "Ctl.run", "GET /ping": "exports.ping"}
	if !maps.Equal(names, want) {
		t.Errorf("names %q, want %q", names, want)
	}
	wantHeads := map[string]string{"GET /arrow": "async (ctx) =>", "GET /named": "async function namedHandler(ctx)", "GET /declared": "async function declared(ctx)",
		"GET /const": "async ctx =>", "GET /obj": "show(ctx)", "GET /obj2": "async (ctx) =>", "GET /cls": "run(ctx)", "GET /ping": "async (ctx) =>"}
	if !maps.Equal(heads, wantHeads) {
		t.Errorf("definitions %q, want %q", heads, wantHeads)
	}
}

// A handler that a route of a known framework also has keeps its body as its definition:
// the readers of that framework look for the body there.
func TestGeneralRouteHandlerSharedWithExpress(t *testing.T) {
	report := scanSources(t, map[string]string{"app.js": "const { exec } = require('child_process');\nconst express = require('express');\nconst Router = require('@koa/router');\n" +
		"const app = express();\nconst router = new Router();\nfunction shared(req, res) { exec('ls ' + req.query.d); }\napp.get('/e', shared);\nrouter.get('/k', shared);\n"})
	definitions := map[string]string{}
	for _, c := range report.Callables {
		definitions[c.ID] = c.Definition.Text
	}
	got := map[string]string{}
	for _, b := range report.DispatchBindings {
		for _, e := range report.Entries {
			if e.ID == b.EntryID && e.HTTP != nil {
				got[e.HTTP.Framework+" "+e.Name] = definitions[b.CallableID]
			}
		}
	}
	body := "{ exec('ls ' + req.query.d); }"
	if want := map[string]string{"express GET /e": body, generalFramework + " GET /k": body}; !maps.Equal(got, want) {
		t.Errorf("definitions %q, want %q", got, want)
	}
}
