package langjs

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// commentedCalls are the places of a comment beside the argument of a call: the text
// for ‹ before the argument and for › behind it.
var commentedCalls = []struct{ name, before, behind string }{
	{"behind", "", " /* note */"},
	{"before", "/* note */ ", ""},
	{"line comments", " // note\n  ", " // note\n"},
}

const commentedServer = "const express = require('express')\nconst app = express()\n"

// reportFacts counts, for each field of a report, the values of the keys kind, status, path,
// contract and framework, and the items of each list. Places, ids and source texts are not
// in it; kindRoutes gives the source texts.
func reportFacts(t *testing.T, r *analysis.AnalysisReport) map[string]int {
	t.Helper()
	text, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var report any
	if err := json.Unmarshal(text, &report); err != nil {
		t.Fatal(err)
	}
	facts := map[string]int{}
	var walk func(field string, v any)
	walk = func(field string, v any) {
		switch v := v.(type) {
		case map[string]any:
			for key, value := range v {
				if s, ok := value.(string); ok && slices.Contains([]string{"kind", "status", "path", "contract", "framework"}, key) {
					facts[field+"."+key+" "+s]++
				}
				walk(field+"."+key, value)
			}
		case []any:
			facts[field+" items"] += len(v)
			for _, item := range v {
				walk(field, item)
			}
		}
	}
	walk("", report)
	return facts
}

// kindRoutes gives the kind, route and sources of each record.
func kindRoutes(r *analysis.AnalysisReport) (out []string) {
	for _, u := range r.Uses {
		route := "no route"
		if i := slices.IndexFunc(r.Entries, func(e analysis.EntryPoint) bool { return e.ID == u.EntryID && e.HTTP != nil }); i >= 0 {
			route = r.Entries[i].HTTP.Path
		}
		for _, d := range u.Dependencies {
			route += " " + d.Source.Text
		}
		out = append(out, u.Kind+" "+route)
	}
	slices.Sort(out)
	return out
}

func analyzeCommented(t *testing.T, ext string, files map[string]string, marks ...string) *analysis.AnalysisReport {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		writeSource(t, root, name+"."+ext, strings.NewReplacer(marks...).Replace(text))
	}
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// sameReport reports what a comment changed: the records with their route and source
// texts, and the facts.
func sameReport(t *testing.T, without, with *analysis.AnalysisReport) {
	t.Helper()
	if got, want := kindRoutes(with), kindRoutes(without); !slices.Equal(got, want) {
		t.Errorf("records %q, want %q", got, want)
	}
	plain, commented := reportFacts(t, without), reportFacts(t, with)
	for _, fact := range slices.Sorted(maps.Keys(plain)) {
		if commented[fact] != plain[fact] {
			t.Errorf("%s: %d, want %d", fact, commented[fact], plain[fact])
		}
	}
	for _, fact := range slices.Sorted(maps.Keys(commented)) {
		if _, ok := plain[fact]; !ok {
			t.Errorf("%s: %d, want none", fact, commented[fact])
		}
	}
}

// TestExportedHelperWithComment: the handler calls a function that another file exports.
// A comment behind the export (@) leaves the facts of the report as they are.
func TestExportedHelperWithComment(t *testing.T) {
	const run = "const { exec } = require('child_process')\nfunction run(a) {\n  exec('ls ' + a)\n}\n"
	app := func(load, call string) string {
		return commentedServer + load + "\napp.get('/x', (req, res) => { " + call + "(req.query.a); res.end() })\n"
	}
	for _, tt := range []struct {
		name  string
		files map[string]string
	}{
		{"object", map[string]string{"app": app("const { run } = require('./r')", "run"), "r": run + "module.exports = { run }@\n"}},
		{"member of exports", map[string]string{"app": app("const shell = require('./r')", "shell.list"), "r": "const { exec } = require('child_process')\nexports.list = (a) => { exec('ls ' + a) }@\n"}},
		{"function", map[string]string{"app": app("const list = require('./r')", "list"), "r": "const { exec } = require('child_process')\nmodule.exports = (a) => { exec('ls ' + a) }@\n"}},
		{"another module", map[string]string{"app": app("const { run } = require('./r')", "run"), "r": "module.exports = require('./s')@\n", "s": run + "module.exports = { run }\n"}},
		{"object in a constant", map[string]string{"app": app("const shell = require('./r')", "shell.run"), "r": run + "const shell = { run }\nmodule.exports = shell@\n"}},
	} {
		for _, ext := range []string{"js", "ts"} {
			plain := analyzeCommented(t, ext, tt.files, "@", "")
			if got := kindRoutes(plain); !slices.Contains(got, "command_execution_candidate /x req.query.a") {
				t.Errorf("%s/%s without a comment: %q", tt.name, ext, got)
			}
			for _, place := range commentPlaces {
				t.Run(tt.name+"/"+ext+"/"+place.name, func(t *testing.T) {
					sameReport(t, plain, analyzeCommented(t, ext, tt.files, "@", place.behind))
				})
			}
		}
	}
}

// TestModuleLoadWithComment: a comment beside the argument of require or import() (‹ and ›)
// leaves the facts of the report as they are.
func TestModuleLoadWithComment(t *testing.T) {
	const command = "const { exec } = require('child_process')\n"
	const router = "const express = require('express')\n" + command + "const r = express.Router()\nr.get('/x', (req, res) => { exec('ls ' + req.query.a) })\nmodule.exports = r\n"
	const find = "app.get('/x', (req, res) => { db.collection('a').find({ a: req.query.a }) })\n"
	for _, tt := range []struct {
		name, record string
		files        map[string]string
	}{
		{"helper with a query", "sql_query_candidate /x req.query.a", map[string]string{
			"app": commentedServer + "const { q } = require(‹'./r'›)\napp.get('/x', (req, res) => q(req.query.a))\n",
			"r":   "const db = require('mysql').createPool({})\nfunction q(a) { db.query('select * from t where a=' + a) }\nmodule.exports = { q }\n"}},
		{"router in a constant", "command_execution_candidate /a/x req.query.a", map[string]string{
			"app": commentedServer + "const r = require(‹'./r'›)\napp.use('/a', r)\n", "r": router}},
		{"router in the call", "command_execution_candidate /a/x req.query.a", map[string]string{
			"app": commentedServer + "app.use('/a', require(‹'./r'›))\n", "r": router}},
		{"handler in the call", "command_execution_candidate /x req.query.a", map[string]string{
			"app": commentedServer + "app.get('/x', require(‹'./r'›))\n", "r": command + "module.exports = (req, res) => { exec('ls ' + req.query.a) }\n"}},
		{"member in the call", "command_execution_candidate /x req.query.a", map[string]string{
			"app": commentedServer + "app.get('/x', require(‹'./r'›).read)\n", "r": command + "exports.read = (req, res) => { exec('ls ' + req.query.a) }\n"}},
		{"package by a pattern", "nosql_query_candidate /x req.query.a", map[string]string{
			"app": commentedServer + "const { MongoClient } = require(‹'mongodb'›)\nconst db = new MongoClient('x').db()\n" + find}},
		{"package in the call", "nosql_query_candidate /x req.query.a", map[string]string{
			"app": commentedServer + "const db = new (require(‹'mongodb'›).MongoClient)('x').db()\n" + find}},
		{"package of another file", "nosql_query_candidate /x req.query.a", map[string]string{
			"app": commentedServer + "const db = require(‹'./db'›)\n" + find, "db": "const { MongoClient } = require('mongodb')\nmodule.exports = new MongoClient('x').db()\n"}},
		{"template package by import()", "xss_candidate /x req.query.a", map[string]string{
			"app": commentedServer + "app.get('/x', async (req, res) => {\n  const pug = (await import(‹'pug'›)).default\n  const show = pug.compile('p ' + req.query.a)\n  res.send(show())\n})\n"}},
	} {
		for _, ext := range []string{"js", "ts"} {
			plain := analyzeCommented(t, ext, tt.files, "‹", "", "›", "")
			if got := kindRoutes(plain); !slices.Contains(got, tt.record) {
				t.Errorf("%s/%s without a comment: %q, want %q", tt.name, ext, got, tt.record)
			}
			for _, place := range commentedCalls {
				t.Run(tt.name+"/"+ext+"/"+place.name, func(t *testing.T) {
					sameReport(t, plain, analyzeCommented(t, ext, tt.files, "‹", place.before, "›", place.behind))
				})
			}
		}
	}
}

// TestImportersWithComment: the files that import a file, and the files that a file loads.
func TestImportersWithComment(t *testing.T) {
	for _, call := range []string{"require", "import"} {
		for _, place := range append(commentedCalls, struct{ name, before, behind string }{"none", "", ""}) {
			t.Run(call+"/"+place.name, func(t *testing.T) {
				files := map[string]string{"app.js": fmt.Sprintf("const r = %s(%s'./r'%s)\n", call, place.before, place.behind), "r.js": "module.exports = 1\n"}
				root := t.TempDir()
				allowed := map[string]bool{}
				for name, text := range files {
					writeSource(t, root, name, text)
					allowed[name] = true
				}
				set := &moduleSet{root: root, modules: map[string]*sourceModule{}, allowed: allowed}
				for name := range files {
					if _, err := set.load(name); err != nil {
						t.Fatal(err)
					}
				}
				t.Cleanup(set.close)
				if got := set.importersOf([]string{"app.js", "r.js"})("r.js"); !slices.Equal(got, []string{"app.js"}) {
					t.Errorf("importers of r.js: %q", got)
				}
				reached := []string{"app.js"}
				if call == "require" {
					reached = append(reached, "r.js")
				}
				var got []string
				for _, m := range set.reachableModules(set.modules["app.js"]) {
					got = append(got, m.file)
				}
				if !slices.Equal(got, reached) {
					t.Errorf("reached from app.js: %q, want %q", got, reached)
				}
			})
		}
	}
}
