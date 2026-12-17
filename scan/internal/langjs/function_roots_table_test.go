package langjs

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

const runHeader = "import { exec } from 'node:child_process';\n"

// TestFunctionRoots holds the ways to hand a function to code that is not read. The
// packages are invented: no name of one may decide.
func TestFunctionRoots(t *testing.T) {
	const show = "function show(d) { exec('ls ' + d); }\n"
	for _, tt := range []struct{ name, source, want string }{
		{"argument", show + "import { on } from 'bus'; on('a', show);", "function show (a.ts:2)"},
		{"written in the argument", "import { on } from 'bus'; on('a', (d) => { exec('ls ' + d); });", "function (no name) (a.ts:2)"},
		{"in an object", "import { Server } from 'calls'; new Server({ tools: { run: async (d) => exec('ls ' + d) } });", "function run (a.ts:2)"},
		{"in a list", show + "import { start } from 'bus'; start([show]);", "function show (a.ts:2)"},
		{"bound", show + "import { on } from 'bus'; on('a', show.bind(null));", "function show (a.ts:2)"},
		{"exported where it is written", "export function show(d) { exec('ls ' + d); }", "function show (a.ts:2)"},
		{"exported by name", show + "export { show };", "function show (a.ts:2)"},
		{"default export by name", show + "export default show;", "function show (a.ts:2)"},
		{"module.exports", show + "module.exports = { show };", "function show (a.ts:2)"},
		{"member of exports", show + "exports.show = show;", "function show (a.ts:2)"},
		{"returned", "export const make = () => (d) => { exec('ls ' + d); };", "function (no name) (a.ts:2)"},
		{"mark on a method", "import { On } from 'bus'; export class Jobs { @On('a') run(d: string) { exec('ls ' + d); } }", "function Jobs.run (a.ts:2)"},
		{"class of a package", "import { Base } from 'bus'; export class Jobs extends Base { run(d) { exec('ls ' + d); } }", "function Jobs.run (a.ts:2)"},
		{"helper of the function", show + "import { on } from 'bus'; on('a', (d) => { show(d); });", "function (no name) (a.ts:3)"},
		{"handed over and called", show + "import { on } from 'bus'; on('a', show); show('src');", "function show (a.ts:2)"},
		{"callback of the language inside", "import { on } from 'bus'; on('a', (all) => { all.forEach((d) => { exec('ls ' + d); }); });", "function (no name) (a.ts:2)"},
		{"calls itself", "export function walk(d) { exec('ls ' + d); if (d.length < 9) walk(d + '/x'); }", "function walk (a.ts:2)"},
		{"two that call each other", "export function a(d) { exec('ls ' + d); b(d); }\nexport function b(d) { if (d) a(d); }", "function a (a.ts:2)"},
		{"method that calls itself", "export class Tree { walk(d) { exec('ls ' + d); this.walk(d); } }", "function Tree.walk (a.ts:2)"},
		{"constructor keeps the value", "export class Job { constructor(d) { this.d = d; } run() { exec('ls ' + this.d); } }", "function Job.run (a.ts:2)"},
		{"constructor with a member parameter", "export class Job { constructor(private readonly d: string) {} run() { exec('ls ' + this.d); } }", "function Job.run (a.ts:2)"},

		// A callback of the language whose call has no record is read in its own function,
		// with the question of its origin: the model sorts out a fixed list (review 5).
		{"callback of the language", "['a'].map((d) => exec('ls ' + d));", "function (no name) (a.ts:2)"},
		{"browser callback", "window.addEventListener('message', (e) => { exec('ls ' + e.data); });", "function (no name) (a.ts:2)"},
		{"nothing uses it", show, ""},
		{"called with fixed text", show + "show('src');", ""},
		{"exported, called with fixed text", "export " + show + "export const list = () => show('src');", ""},
		{"circle that nothing can start", "function a(d) { exec('ls ' + d); b(d); }\nfunction b(d) { a(d); }", ""},
		{"calls itself, started by a script", "function walk(d) { exec('ls ' + d); walk(d); }\nwalk('src');", ""},
		{"class constructed with fixed text", "class Job { constructor(d) { this.d = d; } run() { exec('ls ' + this.d); } }\nnew Job('src').run();", ""},
		{"object that a package passes", "import { Config } from 'settings'; export class Job { constructor(private c: Config) {} run() { exec('ls ' + this.c.dir); } }", ""},
		{"no parameter", "import { on } from 'bus'; on('a', () => { exec('ls'); });", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := commandRecords(scanAll(t, map[string]string{"a.ts": runHeader + tt.source + "\n"})); got != tt.want {
				t.Errorf("records %q, want %q", got, tt.want)
			}
		})
	}
	for _, file := range []string{"a.test.ts", "test/a.ts", "__tests__/a.ts"} {
		if got := commandRecords(scanAll(t, map[string]string{file: runHeader + "export " + show})); got != "" {
			t.Errorf("%s: records %q, want none", file, got)
		}
	}
}

// TestFunctionRootsOverFiles goes up from the dangerous call over files.
func TestFunctionRootsOverFiles(t *testing.T) {
	list := runHeader + "export function list(d) { exec('ls ' + d); }\n"
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"the caller is handed over", map[string]string{"list.js": list, "a.js": "import { list } from './list.js'; import { on } from 'bus';\non('a', (d) => list(d));\n"}, "function (no name) (a.js:2)"},
		{"it is handed over under another name", map[string]string{"list.js": list, "a.js": "import { list as start } from './list.js'; import { on } from 'bus';\non('a', start);\n"}, "function list (list.js:2)"},
		{"the project gives fixed text", map[string]string{"list.js": list, "a.js": "import { list } from './list.js';\nlist('src');\n"}, ""},
		{"a service that a package makes", map[string]string{
			"files.ts": runHeader + "import { Service } from 'parts';\n@Service() export class Files { list(d: string) { exec('ls ' + d); } }\n",
			"a.ts":     "import { On } from 'bus'; import { Files } from './files';\nexport class Jobs { constructor(private files: Files) {} @On('a') run(d: string) { this.files.list(d); } }\n",
		}, "function Jobs.run (a.ts:2)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := commandRecords(scanAll(t, tt.files)); got != tt.want {
				t.Errorf("records %q, want %q", got, tt.want)
			}
		})
	}
}

// TestFunctionInKnownRoute keeps the route when the dangerous call stands in a function
// that the handler passes on, and one record for a call that two functions reach.
func TestFunctionInKnownRoute(t *testing.T) {
	const app = "const { exec } = require('child_process'); const express = require('express'); const { later } = require('bus'); const app = express();\n"
	r := scanAll(t, map[string]string{"a.js": app + "app.get('/a', (req, res) => { later(() => { exec('ls ' + req.query.d); }); });\n"})
	if got := commandRecords(r); got != "GET /a" {
		t.Errorf("records %q, want GET /a", got)
	}
	// Each function that the project does not call has its own callers: each keeps its record.
	r = scanAll(t, map[string]string{"a.js": app + "function list(d) { exec('ls ' + d); }\nlater((d) => list(d));\nlater((d) => list(d));\n"})
	if got := commandRecords(r); got != "function (no name) (a.js:3), function (no name) (a.js:4)" {
		t.Errorf("records %q, want one of each", got)
	}
	// A route's record does not stand for the way of a function that a package calls.
	r = scanAll(t, map[string]string{"a.js": app + "function list(d) { exec('ls ' + d); }\napp.get('/a', (req, res) => list(req.query.d));\nlater(list);\n"})
	if got := commandRecords(r); got != "GET /a, function list (a.js:2)" {
		t.Errorf("records %q, want the one of the route and the one of list", got)
	}
}

// TestFunctionEntryEvidence: the model gets the line that hands the function over and the
// import of the package, and the limit keeps the record from being Protected.
func TestFunctionEntryEvidence(t *testing.T) {
	r := scanAll(t, map[string]string{"a.ts": "import { Pool } from 'pg';\nimport { Queue } from 'bus';\nconst pool = new Pool(); const jobs = new Queue();\n" +
		"async function find(name) { return pool.query('SELECT * FROM t WHERE n = $1', [name]); }\njobs.on('find', find);\n"})
	if len(r.Entries) != 1 || r.Entries[0].Kind != analysis.FunctionEntryKind || r.Entries[0].HTTP != nil {
		t.Fatalf("entries %q, want one function", entryNames(r))
	}
	var lines []string
	for _, e := range r.Entries[0].Function.HandedOver {
		lines = append(lines, e.Text)
	}
	for _, want := range []string{"jobs.on('find', find)", "import { Queue } from 'bus';"} {
		if !slices.Contains(lines, want) {
			t.Errorf("handed over at %q, want %q", lines, want)
		}
	}
	report.Enrich(r)
	for _, f := range r.Findings {
		if strings.HasPrefix(f.Status, "protected") {
			t.Errorf("%s is %s although nobody knows who calls the function", f.Title, f.Status)
		}
	}
	for _, u := range r.Uses {
		if !gapKind(analysis.UnreadAround(u), analysis.FunctionOriginGap) {
			t.Errorf("%s has no limit %s", u.Kind, analysis.FunctionOriginGap)
		}
	}
	if len(r.Uses) == 0 || len(r.Findings) == 0 {
		t.Error("no record")
	}
}

// TestFunctionRootKinds: the families decide what a dangerous call is, not a list here.
func TestFunctionRootKinds(t *testing.T) {
	for kind, source := range map[string]string{
		"path_traversal_candidate":  "import fs from 'node:fs'; on('a', (f) => fs.readFileSync('/data/' + f));",
		"sql_query_candidate":       "import { Pool } from 'pg'; const pool = new Pool(); on('a', (n) => pool.query(`SELECT * FROM t WHERE n = '${n}'`));",
		"ssrf_candidate":            "on('a', (url) => fetch(url));",
		"code_execution_candidate":  "on('a', (code) => eval(code));",
		"prototype_write_candidate": "function merge(a, b) { for (const k in b) { if (typeof b[k] === 'object') merge(a[k], b[k]); else a[k] = b[k]; } return a; } on('a', merge);",
	} {
		r := scanAll(t, map[string]string{"a.js": "import { on } from 'bus';\n" + source + "\n"})
		if len(r.Uses) != 1 || r.Uses[0].Kind != kind || len(r.Entries) != 1 || r.Entries[0].Function == nil {
			t.Errorf("%s: %d records of the entries %q", kind, len(r.Uses), entryNames(r))
		}
	}
}

// TestFunctionLimit says how many calls the limit leaves out. A call that stays open over
// several rounds counts once.
func TestFunctionLimit(t *testing.T) {
	maxFunctionRoots = 5
	defer func() { maxFunctionRoots = analysis.MaxFunctionEntries }()
	for _, form := range []string{
		"export function f%[1]d(d) { exec('ls ' + d); }\n",
		"const run%[1]d = (d) => { exec('ls ' + d); };\nconst help%[1]d = (d) => { run%[1]d(d); };\non('a', (d) => { help%[1]d(d); });\n",
	} {
		src := runHeader + "import { on } from 'bus';\n"
		for i := range 8 {
			src += fmt.Sprintf(form, i)
		}
		r := scanAll(t, map[string]string{"a.js": src})
		if len(r.Entries) != 5 || len(r.Uses) != 5 || !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool { return g.Kind == "work_limit" && strings.HasPrefix(g.Detail, "3 ") }) {
			t.Errorf("%d entries, %d records, gaps %v", len(r.Entries), len(r.Uses), r.Gaps)
		}
	}
}

// TestMarkedRoutes claims a route only for a path in a mark of a method.
func TestMarkedRoutes(t *testing.T) {
	for _, tt := range []struct{ name, source, want string }{
		{"method and class", "import { Area, Get } from 'web'; @Area('files') export class Files { @Get('list') show(d: string) { exec('ls ' + d); } }", "GET /files/list"},
		{"class from another package", "import { Get } from 'web'; import { Tag } from 'manual'; @Tag('files') export class Files { @Get('list') show(d: string) { exec('ls ' + d); } }", "GET /list"},
		{"no verb", "import { On } from 'web'; export class Files { @On('list') show(d: string) { exec('ls ' + d); } }", "function Files.show (a.ts:2)"},
		{"mark on a parameter", "import { On, Arg } from 'web'; export class Files { @On() show(@Arg('dir') d: string) { exec('ls ' + d); } }", "function Files.show (a.ts:2)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := commandRecords(scanAll(t, map[string]string{"a.ts": runHeader + tt.source + "\n"})); got != tt.want {
				t.Errorf("records %q, want %q", got, tt.want)
			}
		})
	}
	r := scanAll(t, map[string]string{"a.ts": runHeader + "import { Area, Get } from 'web'; import { area } from 'names'; @Area(area()) export class Files { @Get('list') show(d: string) { exec('ls ' + d); } }\n"})
	if len(r.Entries) != 1 || !gapKind(r.Entries[0].Gaps, "dynamic_path") {
		t.Errorf("entries %q, want one that says that a part of its path is not read", entryNames(r))
	}
}
