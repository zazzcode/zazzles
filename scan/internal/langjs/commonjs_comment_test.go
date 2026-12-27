package langjs

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// commentPlaces puts a comment behind a statement written without a semicolon.
var commentPlaces = []struct{ name, behind string }{
	{"line comment", " // note"},
	{"block comment", " /* note */"},
	{"block comment before the semicolon", " /* note */;"},
	{"line comment after the semicolon", "; // note"},
	{"block comment after the semicolon", "; /* note */"},
	{"line comment on the next line", "\n// note"},
}

// commentedRoute is a route in app whose handler is in another file.
type commentedRoute struct {
	name, path, value string
	files             map[string]string
}

// commentedRoutes marks with @ where a comment goes behind the statement.
func commentedRoutes() []commentedRoute {
	app := func(load, handler string) string {
		return "const express = require('express')\nconst server = express()\n" + load + "\nserver.get('/files', " + handler + ")\n"
	}
	const read = "const { exec } = require('child_process')\nfunction read(req, res) {\n  exec('ls ' + req.query.dir)\n}\n"
	const archive = "const { exec } = require('child_process')\nconst archive = (request, reply) => {\n  exec('tar cf x ' + request.body.target)\n  reply.end()\n}\n"
	const named, whole = "const { read } = require('./store')", "const read = require('./store')"
	const dir, target = "req.query.dir", "request.body.target"
	one := func(name, value, load, handler, store string) commentedRoute {
		return commentedRoute{name, "/files", value, map[string]string{"app": app(load, handler), "store": store}}
	}
	return []commentedRoute{
		one("object", dir, named, "read", read+"module.exports = { read }@\n"),
		one("object with two members", target, "const jobs = require('./store')", "jobs.pack", archive+"const other = 1\nmodule.exports = { other, pack: archive }@\n"),
		one("function", dir, whole, "read", read+"module.exports = read@\n"),
		one("function expression", target, "const pack = require('./store')", "pack", "const { exec } = require('child_process')\nmodule.exports = function (request, reply) {\n  exec('tar cf x ' + request.body.target)\n}@\n"),
		one("name of an object", dir, named, "read", read+"const all = { read }\nmodule.exports = all@\n"),
		one("member of exports", dir, named, "read", read+"exports.read = read@\n"),
		one("two members of exports", target, "const jobs = require('./store')", "jobs.pack", "const { exec } = require('child_process')\nfunction archive(request, reply) {\n  exec('tar cf x ' + request.body.target)\n}\nexports.other = () => {}@\nexports.pack = archive@\n"),
		one("member of module.exports", dir, "const store = require('./store')", "store.read", read+"module.exports.read = read@\n"),
		one("constant as a member of exports", target, "const jobs = require('./store')", "jobs.pack", archive+"exports.pack = archive@\n"),
		one("constant as a member of module.exports", target, "const { pack } = require('./store')", "pack", archive+"module.exports.pack = archive@\n"),
		one("constant function", target, "const pack = require('./store')", "pack", archive+"module.exports = archive@\n"),
		one("instance of a class", dir, "const files = require('./store')", "files.list", "const { exec } = require('child_process')\nclass Files {\n  list(req, res) {\n    exec('ls ' + req.query.dir)\n  }\n}\nmodule.exports = new Files()@\n"),
		one("result of a call", target, "const jobs = require('./store')", "jobs.pack", archive+"exports.pack = wrap(archive)@\n"),
		{"another module", "/files", dir, map[string]string{"app": app(named, "read"), "store": "module.exports = require('./impl')@\n", "impl": read + "module.exports = { read }\n"}},
		// The last statement before a brace on the next line: the comment is its child in TypeScript and a sibling in JavaScript.
		one("last statement of the handler", dir, named, "read", strings.Replace(read, "req.query.dir)\n", "req.query.dir)@\n", 1)+"module.exports = { read }\n"),
	}
}

// routeRecords gives each command record with its entry and request values, and the number of entries.
func routeRecords(t *testing.T, ext string, files map[string]string, behind string) []string {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		writeSource(t, root, name+"."+ext, strings.ReplaceAll(text, "@", behind))
	}
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	out := []string{fmt.Sprintf("%d entries", len(r.Entries))}
	for _, u := range r.Uses {
		if u.Kind != "command_execution_candidate" {
			continue
		}
		route := "no route"
		if i := slices.IndexFunc(r.Entries, func(e analysis.EntryPoint) bool { return e.ID == u.EntryID && e.HTTP != nil }); i >= 0 {
			route = r.Entries[i].HTTP.Path
		}
		var values []string
		for _, d := range u.Dependencies {
			values = append(values, d.Source.Text)
		}
		out = append(out, route+" "+strings.Join(values, ","))
	}
	return out
}

// TestCommonJSExportWithComment: with a comment behind the export, the record has the
// route and the request value, as without the comment.
func TestCommonJSExportWithComment(t *testing.T) {
	for _, tt := range commentedRoutes() {
		for _, ext := range []string{"js", "ts", "tsx"} {
			want := []string{"1 entries", tt.path + " " + tt.value}
			if got := routeRecords(t, ext, tt.files, ""); !slices.Equal(got, want) {
				t.Errorf("%s/%s without a comment: %q, want %q", tt.name, ext, got, want)
			}
			for _, place := range commentPlaces {
				t.Run(tt.name+"/"+ext+"/"+place.name, func(t *testing.T) {
					if got := routeRecords(t, ext, tt.files, place.behind); !slices.Equal(got, want) {
						t.Errorf("%q, want %q", got, want)
					}
				})
			}
		}
	}
}

// TestRequireWithComment: a comment beside the argument of require is no second argument.
func TestRequireWithComment(t *testing.T) {
	const store = "const { exec } = require('child_process')\nfunction read(req, res) {\n  exec('ls ' + req.query.dir)\n}\nmodule.exports = { read }\n"
	const route, noRoute = "/files req.query.dir", "no route req"
	for _, tt := range []struct{ name, load, handler, record string }{
		{"no comment", "const { read } = require('./store')", "read", route},
		{"behind the argument", "const { read } = require('./store' /* note */)", "read", route},
		{"before the argument", "const { read } = require(/* note */ './store')", "read", route},
		{"line comments around the argument", "const files = require( // note\n  './store' // note\n)", "files.read", route},
		{"member of the call", "const list = require('./store' /* note */).read", "list", route},
		{"behind the statement", "const { read } = require('./store') // note", "read", route},
		{"in the pattern", "const { read /* note */ } = require('./store')", "read", route},
		{"a second argument stays unread", "const { read } = require('./store', /* note */ 1)", "read", noRoute},
	} {
		for _, ext := range []string{"js", "ts", "tsx"} {
			t.Run(tt.name+"/"+ext, func(t *testing.T) {
				app := "const express = require('express')\nconst server = express()\n" + tt.load + "\nserver.get('/files', " + tt.handler + ")\n"
				got := routeRecords(t, ext, map[string]string{"app": app, "store": store}, "")
				if !slices.Equal(got[1:], []string{tt.record}) {
					t.Errorf("%q, want the record %q", got, tt.record)
				}
			})
		}
	}
}
