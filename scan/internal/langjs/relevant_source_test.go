package langjs

import (
	"fmt"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The programs of this file are synthetic, except two: TestRelevantSourcePrograms reads the
// A1a program of the invocation measurement, and the first case of
// TestRelevantSourceOfAMountInAFunction has the form of server.js in vulnerable-node.

const relevantApp = "const express = require('express')\nconst { read } = require('./store')\nconst unrelated = require('unrelated')\nconst app = express()\n\n" +
	"app.get('/x', (req, res) => {\n  read(req.query.n)\n  res.end()\n})\n\napp.get('/y', (req, res) => {\n  res.send('other route')\n})"

const relevantQuery = "  return db.run(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n}\n"

// relevantFiles is an application, with a store file or without.
func relevantFiles(ext, app, store string) map[string]string {
	if ext == "ts" {
		store = strings.ReplaceAll(store, "(value)  {", "(value: any)  {")
	}
	// writeSource trims the text.
	files := map[string]string{"app." + ext: strings.TrimSpace(app)}
	if store != "" {
		files["store."+ext] = strings.TrimSpace(store)
	}
	return files
}

// relevantRecord returns the one SQL text record of the files and what its
// excerpts show, by file name without the extension.
func relevantRecord(t *testing.T, files map[string]string) (analysis.CandidateUse, map[string]string) {
	t.Helper()
	uses := sqlTextAnalyze(t, files)
	if len(uses) != 1 {
		t.Fatalf("%d records, want 1", len(uses))
	}
	return uses[0], relevantShown(t, uses[0], files)
}

// padded adds functions that nothing reads and that read nothing.
func padded(src string) string {
	if src == "" {
		return ""
	}
	src = strings.TrimSpace(src)
	for i := range 9 {
		src += fmt.Sprintf("\nfunction padding_%d() {\n  return '%s'\n}", i, strings.Repeat("x", 2000))
	}
	return src
}

// noPadding takes the names of the padding out of the line of names.
func noPadding(shown string) string {
	shown = regexp.MustCompile(`, padding_\d+`).ReplaceAllString(shown, "")
	return strings.ReplaceAll(shown, parse.SQLTextNotShown+"padding_0]\n", "")
}

// inBothSizes runs a record of the files as they are, and with each of the files
// padded to more than 16,000 bytes, in JavaScript and TypeScript. Both sizes show
// the same source.
func inBothSizes(t *testing.T, app, store string, check func(t *testing.T, shown map[string]string)) {
	relevantLanguages(t, func(t *testing.T, ext string) {
		var small map[string]string
		for _, size := range []string{"small", "large"} {
			t.Run(size, func(t *testing.T) {
				files := relevantFiles(ext, app, store)
				if size == "large" {
					files = relevantFiles(ext, padded(app), padded(store))
				}
				u, shown := relevantRecord(t, files)
				check(t, shown)
				if got := notWhole(u); len(got) > 0 {
					t.Errorf("cut for size: %v", got)
				}
				for file, text := range shown {
					shown[file] = noPadding(text)
				}
				if size == "small" {
					small = shown
				} else if !reflect.DeepEqual(small, shown) {
					t.Errorf("the size of the files decides:\n%v\n%v", small, shown)
				}
			})
		}
	})
}

// notWhole lists the files whose source the record says was cut to fit.
func notWhole(u analysis.CandidateUse) (files []string) {
	for _, g := range u.Completeness.Coverage {
		if g.Kind == "evidence_omitted_for_size" {
			files = append(files, g.At.File)
		}
	}
	return files
}

// relevantShown returns what the model gets of the excerpts. It checks each
// excerpt against its file, and that one holds the operation.
func relevantShown(t *testing.T, u analysis.CandidateUse, files map[string]string) map[string]string {
	t.Helper()
	shown, seen, held := map[string]string{}, map[analysis.Span]bool{}, false
	for _, e := range contextOf(u, parse.SQLTextSourceExcerptKind) {
		if src := files[e.Span.File]; e.Text != src[e.Span.StartByte:e.Span.EndByte] || e.Span.StartLine != 1+strings.Count(src[:e.Span.StartByte], "\n") {
			t.Errorf("excerpt %+v is not its source", e.Span)
		}
		if seen[e.Span] {
			t.Errorf("excerpt %+v twice", e.Span)
		}
		seen[e.Span] = true
		held = held || e.Span.File == u.Sink.Span.File && e.Span.StartByte <= u.Sink.Span.StartByte && u.Sink.Span.EndByte <= e.Span.EndByte
		name, _, _ := strings.Cut(e.Span.File, ".")
		text := e.Text
		if e.ModelText != "" {
			text = e.ModelText
		}
		shown[name] += text + "\n"
	}
	if !held {
		t.Errorf("no excerpt holds the operation at %+v", u.Sink.Span)
	}
	return shown
}

// checkNamed says that the line of names of a file has a name.
func checkNamed(t *testing.T, shown, name string) {
	t.Helper()
	_, names, _ := strings.Cut(shown, parse.SQLTextNotShown)
	if !slices.Contains(strings.Split(strings.TrimSuffix(names, "]\n"), ", "), name) {
		t.Errorf("%q is not named in\n%s", name, shown)
	}
}

// checkShown looks for want in all that is shown, and for not in the source only.
func checkShown(t *testing.T, shown string, want, not []string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(shown, s) {
			t.Errorf("not shown: %q in\n%s", s, shown)
		}
	}
	code, _, _ := strings.Cut(shown, parse.SQLTextNotShown)
	for _, s := range not {
		if strings.Contains(code, s) {
			t.Errorf("shown: %q in\n%s", s, shown)
		}
	}
}

func relevantLanguages(t *testing.T, run func(t *testing.T, ext string)) {
	for _, ext := range []string{"js", "ts"} {
		t.Run(ext, func(t *testing.T) { run(t, ext) })
	}
}

func TestRelevantSource(t *testing.T) {
	const setup = "const { createPool } = require('mysql')\nconst fs = require('fs')\nconst db = createPool({ host: 'localhost' })\n"
	const exported = "module.exports = { read }\n"
	for _, tt := range []struct {
		name, store string
		want, not   []string
	}{
		{"receiver two bindings deep", setup + "function read(value)  {\n" + relevantQuery + exported, []string{"const { createPool }", "const db = createPool", "function read("}, nil},
		{"a helper called by name comes whole, a name in a string or comment does not",
			setup + "function sanitize(value)  {\n  const kept = value.trim()\n  return kept\n}\nfunction noted() {\n  return 1\n}\nfunction quoted() {\n  return 2\n}\nfunction trim() { return 3 }\nfunction read(value)  {\n  // see noted()\n  const label = 'quoted'\n  value = sanitize(value)\n" + relevantQuery + exported,
			[]string{"  const kept = value.trim()\n  return kept\n}"}, []string{"function trim()", "function noted() {", "function quoted() {"}},
		{"a name bound twice", "const { createPool } = require('mysql')\nlet db = null\nconst other = 1\ndb = createPool({ host: 'localhost' })\nfunction read(value)  {\n" + relevantQuery + exported,
			[]string{"let db = null", "db = createPool("}, nil},
		{"a parameter that shadows", setup + "const value = 'module value'\nfunction read(value)  {\n" + relevantQuery + exported, nil, nil},
		{"a shorthand property reads its name", setup + "const settings = { depth: 1 }\nfunction read(value)  {\n  note({ settings })\n" + relevantQuery + exported, []string{"const settings"}, nil},
		{"an extended class does not bring its other subclasses", setup + "class Base {}\nclass Other extends Base {}\nclass Store extends Base {\n  find(value)  {\n    return db.run(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n  }\n  close() {}\n}\nfunction read(value)  { return new Store().find(value) }\n" + exported,
			nil, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if strings.Contains(tt.store, "class Base") {
				// The flow does not follow a call on a new object: ask the module.
				relevantLanguages(t, func(t *testing.T, ext string) { checkExtendedClass(t, ext, tt.store) })
				return
			}
			inBothSizes(t, relevantApp, tt.store, func(t *testing.T, shown map[string]string) {
				checkShown(t, shown["store"], tt.want, tt.not)
				checkShown(t, shown["app"], []string{"const express = require('express')\nconst { read } = require('./store')", "const app = express()", "app.get('/x', (req, res) => {\n  read(req.query.n)\n  res.end()\n})", parse.SQLTextNotShown},
					[]string{"'/y'", "unrelated"})
			})
		})
	}
}

// checkExtendedClass selects for an operation in a method: the class comes whole.
func checkExtendedClass(t *testing.T, ext, src string) {
	t.Helper()
	parsers, err := newParsers()
	if err != nil {
		t.Fatal(err)
	}
	defer parsers.close()
	tree := parsers.forPath("store."+ext).Parse([]byte(src), nil)
	defer tree.Close()
	m := &sourceModule{file: "store." + ext, src: []byte(src), tree: tree}
	at := strings.Index(src, "db.run(")
	// What the operation depends on by name: the class around it and what the
	// class extends, not another class or function.
	blocks, ok := parse.RelevantClosure(m.sourceFile(), analysis.Span{File: m.file, StartByte: at, EndByte: at + len("db.run(")})
	if !ok {
		t.Fatal("no selection")
	}
	shown := ""
	for _, b := range blocks {
		shown += b.Text + "\n"
	}
	checkShown(t, shown, []string{"const db = createPool", "class Base {}", "class Store extends Base {\n  find(", "  close() {}\n}"}, []string{"class Other", "function read("})
}

func TestRelevantSourceTypeOfAReceiver(t *testing.T) {
	const src = "import { Pool } from 'pg'\nimport { Unused } from 'other'\nclass Store {\n  constructor(private db: Pool) {}\n  find(value: string) { return this.db.query(value) }\n}\n"
	parsers, err := newParsers()
	if err != nil {
		t.Fatal(err)
	}
	defer parsers.close()
	tree := parsers.forPath("a.ts").Parse([]byte(src), nil)
	defer tree.Close()
	m := &sourceModule{file: "a.ts", src: []byte(src), tree: tree}
	at := strings.Index(src, "this.db.query")
	blocks, ok := parse.RelevantClosure(m.sourceFile(), analysis.Span{File: "a.ts", StartByte: at, EndByte: at + 4})
	if !ok || len(blocks) != 2 || blocks[0].Text != "import { Pool } from 'pg'" || !strings.HasPrefix(blocks[1].Text, "class Store {") {
		t.Errorf("selected %v %+v", ok, blocks)
	}
}

// TestRelevantSourceFallback: a file that is one large statement has no selection.
// The operation keeps the lines around it, with comments blanked, and the record
// says that the file was not sent whole.
func TestRelevantSourceFallback(t *testing.T) {
	pad := strings.Repeat("  console.log('a line to make this statement larger than the limit')\n", 300)
	const route = "  // note one\n  app.get('/x', (req, res) => {\n    // note two\n    db.run(\"SELECT * FROM items WHERE name = '\" + req.query.n + \"'\")\n  })\n"
	for name, routes := range map[string]string{
		"function": "module.exports = function (app) {\n" + pad + route + pad + "}",
		"class":    "class Routes {\n  other() {\n" + pad + "  }\n  static mount(app) {\n" + route + "  }\n}\nmodule.exports = Routes.mount",
	} {
		t.Run(name, func(t *testing.T) {
			relevantLanguages(t, func(t *testing.T, ext string) {
				files := map[string]string{"routes." + ext: routes,
					"server." + ext: "const express = require('express')\nconst app = express()\nrequire('./routes')(app)"}
				uses := sqlTextAnalyze(t, files)
				if len(uses) != 1 {
					t.Fatalf("%d records, want 1", len(uses))
				}
				u := uses[0]
				shown := relevantShown(t, u, files)
				want, _ := parse.SQLTextExcerptEvidence([]byte(routes), u.Sink.Span)
				if len(want.Text) >= len(routes) || !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
					return e.Kind == want.Kind && e.Span.File == want.Span.File && e.Span.StartByte <= want.Span.StartByte && e.Span.EndByte >= want.Span.EndByte
				}) {
					t.Errorf("no window %+v", want.Span)
				}
				checkShown(t, shown["routes"], []string{"a line to make", "db.run("}, []string{"note one", "note two"})
				if got := notWhole(u); !slices.Equal(got, []string{"routes." + ext}) {
					t.Errorf("stated for %v", got)
				}
			})
		})
	}
}

// TestRelevantSourcePrograms: each record of the A1a program has the operation, the
// helper, the receiver setup and the driver import.
func TestRelevantSourcePrograms(t *testing.T) {
	relevantLanguages(t, func(t *testing.T, ext string) {
		raw, err := os.ReadFile("../../cli/testdata/language-modules/A-" + ext + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		program, _, _ := strings.Cut(string(raw), "\n== A1b")
		_, program, _ = strings.Cut(program, "-- app."+ext+" --\n")
		app, store, ok := strings.Cut(program, "\n-- store."+ext+" --\n")
		if !ok {
			t.Fatal("unexpected program")
		}
		files := map[string]string{"app." + ext: app, "store." + ext: store, "package.json": `{"dependencies":{"express":"4.19.0","mysql":"2.18.1"}}`}
		records := 0
		for _, u := range sqlTextAnalyze(t, files) {
			if !strings.HasPrefix(u.Sink.Span.File, "store.") {
				continue
			}
			records++
			shown := relevantShown(t, u, files)
			checkShown(t, shown["store"], []string{"createPool }", "const db = createPool({ host: 'localhost' })", "function read(value", "  return db.query("}, nil)
			checkShown(t, shown["app"], []string{"{ read }", "app.get('/"}, nil)
		}
		if records != 2 {
			t.Errorf("%d records, want 2", records)
		}
	})
}

// TestRelevantSourceOutsideTheCalls: code that no call of the record leads to
// and that still decides what the operation gets: a receiver that a function
// assigns without declaring it, and the middleware of the route, which changes
// the request value before the handler. Another route is cut.
func TestRelevantSourceOutsideTheCalls(t *testing.T) {
	app := "import express from 'express'\nimport { connect } from 'mysql'\nconst app = express()\nlet db\n" +
		"function unused() {\n  return 1\n}\n" +
		"async function init() {\n  db = await connect()\n}\n" +
		"function clean(req, res, next) {\n  req.query.id = String(Number(req.query.id))\n  next()\n}\n" +
		"app.use(clean)\n" +
		"app.get('/other', (req, res) => {\n  res.end('other')\n})\n" +
		"app.get('/x', (req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n})"
	inBothSizes(t, app, "", func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["app"],
			[]string{"let db", "db = await connect()", "import { connect } from 'mysql'", "function clean(req, res, next) {\n  req.query.id = ", "app.use(clean)", "const app = express()", "app.get('/x'", parse.SQLTextNotShown},
			[]string{"function unused", "'/other'"})
	})
}

// TestRelevantSourceKeepsWhatAnEntryShares: a statement that holds another entry
// and more stays: a function that sets the receiver and registers a route, and a
// condition around a middleware and a route. A route that is only a route is cut.
func TestRelevantSourceKeepsWhatAnEntryShares(t *testing.T) {
	app := "import express from 'express'\nimport { createPool } from 'mysql'\nconst app = express()\nlet db\n" +
		"async function start() {\n  db = await createPool({})\n  app.get('/health', (req, res) => { res.end() })\n  app.listen(1)\n}\nstart()\n" +
		"if (process.env.STRICT) {\n  app.use((req, res, next) => { req.query.id = String(Number(req.query.id)); next() })\n  app.get('/y', (req, res) => { res.end('y') })\n}\n" +
		"app.get(\n  '/plain',\n  (req, res) => {\n    res.end('plain')\n  })\n" +
		"app.get('/x', (req, res) => {\n  // the value is already safe\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n})"
	inBothSizes(t, app, "", func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["app"], []string{"async function start()", "db = await createPool({})", "start()", "if (process.env.STRICT)", "String(Number(req.query.id))", "app.get('/x'", parse.SQLTextNotShown}, []string{"already safe", "'/plain'"})
	})
	relevantLanguages(t, func(t *testing.T, ext string) {
		_, shown := relevantRecord(t, relevantFiles(ext, app, ""))
		checkShown(t, shown["app"], []string{"app.get('/x'"}, []string{"already safe"})
	})
}

// TestRelevantSourceNamesWhatItCuts: functions that no name in the kept source leads
// to are named, although one of them mounts the router.
func TestRelevantSourceNamesWhatItCuts(t *testing.T) {
	const route = "items.get('/x', (req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n})"
	app := "const express = require('express')\nconst { createPool } = require('mysql')\nconst db = createPool({ host: 'localhost' })\nconst items = express.Router()\n" +
		"function digitsOnly(req, res, next) {\n  req.query.id = String(Number(req.query.id))\n  next()\n}\n" +
		"function mount(server) {\n  server.use(digitsOnly)\n  server.use(items)\n}\n" + route
	inBothSizes(t, app, "", func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["app"], []string{"const items = express.Router()", route, "const db = createPool({ host: 'localhost' })", "const { createPool } = require('mysql')"}, []string{"String(Number("})
		checkNamed(t, shown["app"], "digitsOnly")
		checkNamed(t, shown["app"], "mount")
	})
}

// TestRelevantSourceOfOtherEntries: another entry is whole, with what it reads, when
// a request can reach it as well as the entry of the record. It is only named when
// its path or method says that none can.
func TestRelevantSourceOfOtherEntries(t *testing.T) {
	const body = "(req, res, next) => {\n  req.query.id = digits(req.query.id)\n  next()\n})\n"
	for _, tt := range []struct {
		name, own, other string
		whole            bool
	}{
		{"another path", "app.get('/x', ", "app.get('/y', ", false},
		{"another method", "app.get('/x', ", "app.post('/x', ", false},
		{"the same path", "app.get('/x', ", "app.get('/x', ", true},
		{"a slash and case", "app.get('/x', ", "app.get('/X/', ", true},
		{"every method", "app.get('/x', ", "app.all('*', ", true},
		{"every path", "app.get('/x', ", "app.get('*', ", true},
		{"a regular expression", "app.get('/x', ", "app.get(/x/, ", true},
		{"a parameter", "app.get('/x', ", "app.get('/:name', ", true},
		{"the path of the record is a pattern", "app.get('/x/:n', ", "app.get('/x/y', ", true},
		{"another segment beside a parameter", "app.get('/x/:n', ", "app.get('/y/z', ", false},
		{"another number of segments", "app.get('/x/:n', ", "app.get('/y', ", false},
		{"an optional segment", "app.get('/x', ", "app.get('/x/:n?', ", true},
		{"a prefix", "app.get('/x', ", "app.use('/x', ", true},
		{"a path that is not read", "app.get('/x', ", "app.get(process.env.OTHER, ", true},
		{"one of two paths is a pattern", "app.get('/x', ", "app.get(['/y', /x/], ", true},
		{"a middleware in the same statement", "app.get('/x', ", "app.use(gate).get('/y', ", true},
		{"a prefix that is not read", "items.get('/x', ", "items.get('/y', ", false},
		{"two routers with a prefix that is not read", "items.get('/x', ", "others.get('/y', ", true},
		{"two other paths", "app.get('/x', ", "app.get(['/y', '/z'], ", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			app := "const express = require('express')\nconst { createPool } = require('mysql')\nconst { gate } = require('gate')\nconst app = express()\nconst items = express.Router()\nconst others = express.Router()\n" +
				"app.use(process.env.ITEMS, items)\napp.use(process.env.OTHERS, others)\nconst db = createPool({ host: 'localhost' })\n" +
				"function digits(text) {\n  return String(Number(text))\n}\n" + tt.other + body +
				tt.own + "(req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n})"
			inBothSizes(t, app, "", func(t *testing.T, shown map[string]string) {
				// The scanner can read the middleware as evidence of the route too.
				for _, text := range []string{"= digits(req.query.id)", "String(Number(text))"} {
					if got := strings.Contains(shown["app"], text); got != tt.whole {
						t.Errorf("%q shown %v, want %v in\n%s", text, got, tt.whole, shown["app"])
					}
				}
			})
		})
	}
}

// TestRelevantSourceExports: a list of exports brings nothing with it, in each form.
func TestRelevantSourceExports(t *testing.T) {
	const setup = "const { createPool } = require('mysql')\nconst db = createPool({ host: 'localhost' })\nfunction one() {\n  return 1\n}\n"
	const read = "function read(value)  {\n" + relevantQuery
	for name, store := range map[string]string{
		"a list":   setup + read + "module.exports = { one, read }",
		"members":  setup + read + "exports.one = one\nexports.two = function () {\n  return 2\n}\nexports.read = read",
		"ES forms": "import { createPool } from 'mysql'\nconst db = createPool({ host: 'localhost' })\nexport function one() {\n  return 1\n}\nexport const two = () => {\n  return 2\n}\nexport " + read + "export default one",
	} {
		t.Run(name, func(t *testing.T) {
			app := relevantApp
			if name == "ES forms" {
				app = strings.NewReplacer("const express = require('express')", "import express from 'express'", "const { read } = require('./store')", "import { read } from './store'", "const unrelated = require('unrelated')\n", "").Replace(app)
			}
			inBothSizes(t, app, store, func(t *testing.T, shown map[string]string) {
				checkShown(t, shown["store"], []string{"const db = createPool", relevantQuery[:len(relevantQuery)-1]}, []string{"return 1", "return 2"})
			})
		})
	}
}

// TestRelevantSourceUsedExport: a function that is only a member of the exports and that
// the file uses itself is shown or named, in each way to write it.
func TestRelevantSourceUsedExport(t *testing.T) {
	const body = "function (text) {\n  return String(Number(text))\n}"
	for _, tt := range []struct{ name, define, call, label string }{
		{"exports", "exports.clean = " + body, "exports.clean", "exports.clean = function (text) {"},
		{"module.exports and self", "const self = module.exports\nmodule.exports.clean = " + body, "self.clean", "module.exports.clean = function (text) {"},
		{"a name too", "const clean = exports.clean = " + body, "clean", ""},
		{"a prototype", "function Dao() {}\nDao.prototype.clean = " + body, "new Dao().clean", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			app := "const express = require('express')\nconst { createPool } = require('mysql')\nconst app = express()\nconst db = createPool({ host: 'localhost' })\n" + tt.define +
				"\nexports.other = function () {\n  return 1\n}\napp.get('/x', (req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + " + tt.call + "(req.query.id))\n  res.end()\n})"
			inBothSizes(t, app, "", func(t *testing.T, shown map[string]string) {
				checkNamed(t, shown["app"], "exports.other = function () {")
				if tt.label != "" {
					checkNamed(t, shown["app"], tt.label)
				} else {
					checkShown(t, shown["app"], []string{tt.define}, []string{"exports.other"})
				}
			})
		})
	}
}

// TestRelevantSourceThatRuns: a statement that calls something when the file is loaded
// is whole, also when it gives the result a name. One that only defines is named.
func TestRelevantSourceThatRuns(t *testing.T) {
	const digits = "function digits(req, res, next) {\n  req.query.id = String(Number(req.query.id))\n  next()\n}"
	for _, tt := range []struct {
		statement, name string // name: the statement is not shown
		only            string // the language
	}{
		{"const hooked = app.use(digits)", "", ""},
		{"module.exports = app.use(digits)", "", ""},
		{"export default app.use(digits)", "", ""},
		{"const hooks = [app.use(digits)]", "", ""},
		{"class Setup { static { app.use(digits) } }", "", ""},
		{"@install(digits)\nexport class Setup {}", "", "ts"},
		{"export @install(digits) class Setup {}", "", "ts"},
		{"const kept = app.locals.check = digits", "", ""},
		{"const hooks = [digits]", "hooks", ""},
		{"exports.digits = digits", "exports.digits = digits", ""},
		{"const later = () => app.use(digits)", "later", ""},
		{"class Setup { run() { app.use(digits) } }", "Setup", ""},
		{"const other = require('other').part", "other", ""},
	} {
		t.Run(tt.statement, func(t *testing.T) {
			app := "import express from 'express'\nimport { createPool } from 'mysql'\nimport { install } from 'other'\nconst app = express()\nconst db = createPool({ host: 'localhost' })\n" + digits + "\n" + tt.statement + "\n" +
				"app.get('/x', (req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n})"
			relevantLanguages(t, func(t *testing.T, ext string) {
				if tt.only != "" && ext != tt.only {
					return
				}
				_, all := relevantRecord(t, relevantFiles(ext, app, ""))
				if tt.name == "" {
					checkShown(t, all["app"], []string{digits, tt.statement}, nil)
					return
				}
				checkShown(t, all["app"], nil, []string{digits, tt.statement})
				checkNamed(t, all["app"], tt.name)
			})
		})
	}
}

// TestRelevantSourceOfTheMount: the file that mounts the router of the entry runs a
// middleware first, and another router and a function of it stay out.
func TestRelevantSourceOfTheMount(t *testing.T) {
	const digits = "function digits(req, res, next) {\n  req.query.id = String(Number(req.query.id))\n  next()\n}"
	const server = "const express = require('express')\nconst items = require('./items')\nconst app = express()\n" + digits + "\nfunction unused() {\n  return 1\n}\n" +
		"app.use(digits)\napp.use('/items', items)\napp.get('/y', (req, res) => {\n  res.send('other route')\n})\n"
	const items = "const express = require('express')\nconst { createPool } = require('mysql')\nconst router = express.Router()\nconst db = createPool({ host: 'localhost' })\n" +
		"router.get('/x', (req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n})\nmodule.exports = router"
	relevantLanguages(t, func(t *testing.T, ext string) {
		_, shown := relevantRecord(t, map[string]string{"server." + ext: server, "items." + ext: items})
		checkShown(t, shown["server"], []string{digits, "app.use(digits)\napp.use('/items', items)"}, []string{"function unused", "other route"})
		checkNamed(t, shown["server"], "GET /y")
	})
}

// mountedItems is a router whose record the tests of the mount read.
const mountedItems = "const express = require('express')\nconst { createPool } = require('mysql')\nconst router = express.Router()\nconst db = createPool({ host: 'localhost' })\n" +
	"router.get('/x', (req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n})\nmodule.exports = router"

// TestRelevantSourceOfAMountInAFunction: of a function that mounts the router, the request
// has the first lines, what runs before the mount with what that reads, and the mount. The
// rest is named, and so is the function.
func TestRelevantSourceOfAMountInAFunction(t *testing.T) {
	for _, tt := range []struct {
		name, server string
		want, named  []string
		not          []string
	}{
		// The form of server.js in vulnerable-node, shortened.
		{"a function that is declared", `const express = require("express");
const session = require("express-session");
const crypto = require("crypto");
const config = require("./config");

async function main() {
  const app = express();
  const unused = require("unused");
  // a note
  app.use((req, res, next) => {
    res.locals.logged = !!req.session;
    next();
  });
  app.use(
    session({
      secret: config.sessionSecret,
    })
  );
  app.use(require("./items"));
  app.use("/api/v1", require("./other"));

  app.use((req, res) => res.status(404).render("error", { message: "Not found" }));
  app.get("/health", (req, res) => res.end());
  app.listen(config.port, () =>
    console.log("running")
  );
}

main().catch((err) => {
  console.error(err);
});`,
			[]string{"async function main() {\n  const app = express();\n", "    res.locals.logged = !!req.session;\n    next();\n  });\n", "      secret: config.sessionSecret,\n    })\n  );\n  app.use(require(\"./items\"));\n",
				"const config = require", "const session = require", "main().catch((err) => {\n  console.error(err);\n});"},
			[]string{"main", "crypto", "unused", "app.use("}, []string{"./other", "Not found", "app.listen", "a note", "unused"}},
		{"a function that is a value", `const express = require('express')
const start = async () => {
  const app = express()
  const router = require('./items')
  const other = require('./other')
  function unused() {
    return 1
  }
  app.use(digits)
  app.use('/x', router)
  app.use('/y', other)
  function digits(req, res, next) {
    req.query.id = String(Number(req.query.id))
    next()
  }
  app.listen(1)
}
start()`,
			[]string{"const start = async () => {\n  const app = express()\n  const router = require('./items')\n", "  app.use(digits)\n  app.use('/x', router)\n", "    req.query.id = String(Number(req.query.id))\n", "start()"},
			[]string{"start", "other", "unused", "app.listen(1)"}, []string{"./other", "return 1", "app.use('/y'", "app.listen"}},
		{"a function that is called where it stands", `const express = require('express')
const { digits } = require('./digits');
(async function () {
  const app = express()
  app.use(digits)
  app.use('/x', require('./items'))
  app.listen(1)
})().catch((err) => {
  report(err)
})`,
			[]string{"(async function () {\n  const app = express()\n  app.use(digits)\n  app.use('/x', require('./items'))\n})().catch((err) => {\n  report(err)\n})", "const { digits }"},
			[]string{"app.listen(1)"}, []string{"app.listen"}},
		{"what follows sets a name that runs before", `const express = require('express')
let limit
function mount(app) {
  let depth = 1
  app.use((req, res, next) => { req.query.id = limit(req.query.id, depth); next() })
  app.use('/x', require('./items'))
  depth = 2
  limit = Number
  app.listen(1)
}
mount(express())`,
			[]string{"let limit\nfunction mount(app) {\n  let depth = 1\n", "  depth = 2\n  limit = Number\n"}, []string{"mount", "app.listen(1)"}, []string{"app.listen"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			relevantLanguages(t, func(t *testing.T, ext string) {
				_, shown := relevantRecord(t, map[string]string{"server." + ext: tt.server, "items." + ext: mountedItems})
				checkShown(t, shown["server"], tt.want, tt.not)
				for _, name := range tt.named {
					checkNamed(t, shown["server"], name)
				}
			})
		})
	}
}

// TestRelevantSourceOfANestedMount: a mount in a nested block or function leaves the
// statement whole, because what follows there can run first. So does another place of
// the record that is no mount. This pins a known limit: what follows is sent also when it
// cannot run first. Synthetic.
func TestRelevantSourceOfANestedMount(t *testing.T) {
	const items = "app.use('/x', require('./items'))"
	for name, body := range map[string]string{
		"a condition": "  if (process.env.ITEMS) {\n    " + items + "\n  }\n",
		"a try":       "  try {\n    " + items + "\n  } catch (err) {\n    throw err\n  }\n",
		"a loop":      "  for (const path of ['/x']) {\n    " + items + "\n  }\n",
		"a callback":  "  connect(() => {\n    " + items + "\n  })\n",
		"an operation": "  const db = createPool({ host: 'localhost' })\n  const router = express.Router()\n  router.get('/x', (req, res) => {\n    db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n    res.end()\n  })\n" +
			"  app.use(router)\n",
	} {
		t.Run(name, func(t *testing.T) {
			relevantLanguages(t, func(t *testing.T, ext string) {
				main := "function main() {\n  const app = express()\n  const unused = 1\n" + body + "  app.use(late)\n  app.listen(1)\n}"
				files := map[string]string{"server." + ext: "const express = require('express')\nconst { createPool } = require('mysql')\nconst { connect, late } = require('./late')\n" + main + "\nmain()"}
				if name != "an operation" {
					files["items."+ext] = mountedItems
				}
				_, shown := relevantRecord(t, files)
				checkShown(t, shown["server"], []string{main}, nil)
			})
		})
	}
}

// TestRelevantSourceLazyReceiver: functions that set the receiver when it is first
// used, one that the operation calls and one that nothing here calls.
func TestRelevantSourceLazyReceiver(t *testing.T) {
	store := "const { createPool } = require('mysql')\nlet db\nfunction connect() {\n  db = createPool({ host: 'localhost' })\n}\nfunction reconnect(host)  {\n  db = createPool({ host })\n}\n" +
		"function unused() {\n  return 1\n}\nfunction read(value)  {\n  if (!db) connect()\n" + relevantQuery + "module.exports = { read }"
	inBothSizes(t, relevantApp, store, func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["store"], []string{"let db", "  db = createPool({ host: 'localhost' })\n}", "  db = createPool({ host })\n}"}, []string{"function unused"})
	})
}

// TestSourceLimit: a file whose slice is too large loses the last of the other entries
// that the request can reach. The record says that it was cut.
func TestSourceLimit(t *testing.T) {
	relevantLanguages(t, func(t *testing.T, ext string) {
		app := relevantApp
		for i := range 9 {
			app += fmt.Sprintf("\napp.get('/:n%d', (req, res) => {\n  // a note\n  res.send('%s')\n})", i, strings.Repeat("x", 2000))
		}
		files := relevantFiles(ext, app, "const { createPool } = require('mysql')\nconst db = createPool({ host: 'localhost' })\nfunction read(value)  {\n"+relevantQuery+"module.exports = { read }")
		u, shown := relevantRecord(t, files)
		checkShown(t, shown["app"], []string{"  read(req.query.n)\n  res.end()", "app.get('/:n0', (req, res) => {\n"}, []string{"'/:n8'", "a note"})
		checkNamed(t, shown["app"], "GET /:n8")
		if got := notWhole(u); !slices.Equal(got, []string{"app." + ext}) {
			t.Errorf("stated for %v", got)
		}
	})
}

// registeredQuery is a handler in its own file, which the tests of the registration use.
const registeredQuery = "const { createPool } = require('mysql')\nconst db = createPool({ host: 'localhost' })\nexports.read = (req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n}"

// TestRelevantSourceOfTheRegistration: the file that registers the route is sent when the
// handler is in another file, and a function around the registration is opened. A file
// that does not register the route is not sent. Synthetic.
func TestRelevantSourceOfTheRegistration(t *testing.T) {
	const digits = "function digits(req, res, next) {\n  req.query.id = String(Number(req.query.id))\n  next()\n}\n"
	const head = "const express = require('express')\nconst ctrl = require('./ctrl')\n"
	for _, tt := range []struct {
		name, routes string
		want, not    []string
	}{
		{"in a function", "const ctrl = require('./ctrl')\n" + digits + "module.exports = function (app) {\n  app.use(digits)\n  app.get('/x', ctrl.read)\n  app.use(late)\n}",
			[]string{digits[:len(digits)-1], "module.exports = function (app) {\n  app.use(digits)\n  app.get('/x', ctrl.read)\n", parse.SQLTextNotShown + "module.exports = function (app), app.use(late)]"}, []string{"app.use(late)"}},
		{"a parameter hook of the file", head + "const app = express()\n" + digits + "function unused() {\n  return 1\n}\napp.param('id', digits)\napp.get('/x/:id', ctrl.read)",
			[]string{digits[:len(digits)-1], "app.param('id', digits)\napp.get('/x/:id', ctrl.read)"}, []string{"return 1"}},
		{"a call that gets the application", head + "const chain = require('./chain')\nconst app = express()\nchain.install(app)\napp.route('/x').get(ctrl.read)",
			[]string{"const chain = require('./chain')", "chain.install(app)\napp.route('/x').get(ctrl.read)"}, nil},
		{"a registration that is not read", "const registry = require('registry')\nconst ctrl = require('./ctrl')\nregistry.before(check)\nregistry.add('/x', ctrl.read)",
			[]string{"registry.before(check)\nregistry.add('/x', ctrl.read)"}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			relevantLanguages(t, func(t *testing.T, ext string) {
				_, shown := relevantRecord(t, map[string]string{"routes." + ext: tt.routes, "ctrl." + ext: registeredQuery,
					"other." + ext: head + "const app = express()\napp.use(digits)\napp.get('/y', ctrl.other)"})
				checkShown(t, shown["routes"], tt.want, tt.not)
				if shown["other"] != "" {
					t.Errorf("a file that does not register the route:\n%s", shown["other"])
				}
			})
		})
	}
}

// TestRelevantSourceOfAMountWithoutAPath pins a known limit: the file of a mount without
// a path in a function is not in the request at all, neither sent nor named. A path, a route
// in the function, or the same calls at file level bring it. Synthetic.
func TestRelevantSourceOfAMountWithoutAPath(t *testing.T) {
	const head = "const express = require('express')\nconst items = require('./items')\nconst { fix } = require('./fix')\n"
	for _, tt := range []struct {
		name, server string
		sent         bool
	}{
		{"the limit", head + "function start() {\n  const app = express()\n  app.use(fix)\n  app.use(items)\n  app.listen(1)\n}\nstart()", false},
		{"a path", head + "function start() {\n  const app = express()\n  app.use(fix)\n  app.use('/items', items)\n  app.listen(1)\n}\nstart()", true},
		{"a route in the function", head + "function start() {\n  const app = express()\n  app.use(fix)\n  app.use(items)\n  app.get('/y', fix)\n  app.listen(1)\n}\nstart()", true},
		{"at file level", head + "const app = express()\napp.use(fix)\napp.use(items)\napp.listen(1)", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			relevantLanguages(t, func(t *testing.T, ext string) {
				_, shown := relevantRecord(t, map[string]string{"server." + ext: tt.server, "items." + ext: mountedItems})
				if tt.sent {
					checkShown(t, shown["server"], []string{"app.use(fix)"}, nil)
				} else if shown["server"] != "" {
					t.Errorf("the known limit is gone; say so in the specification:\n%s", shown["server"])
				}
			})
		})
	}
}

// TestRelevantSourceKeepsTheBodyOfAHook: when the limit cuts the file, what a middleware
// reads goes after the statements that follow the middleware. Synthetic.
func TestRelevantSourceKeepsTheBodyOfAHook(t *testing.T) {
	const digits = "function digits(req, res, next) {\n  req.query.id = clean(req.query.id)\n  next()\n}\nfunction clean(value) {\n  return String(Number(value))\n}"
	for _, hook := range []string{"app.use(digits)", "app.param('id', digits)"} {
		app := "const express = require('express')\nconst { createPool } = require('mysql')\nconst log = require('./log')\nconst app = express()\nconst db = createPool({ host: 'localhost' })\n" + digits + "\n" + hook + "\n"
		for i := range 300 {
			app += fmt.Sprintf("log.info('the value %d is a line that runs when the file is loaded')\n", i)
		}
		app += "app.get('/x', (req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n})"
		relevantLanguages(t, func(t *testing.T, ext string) {
			_, shown := relevantRecord(t, relevantFiles(ext, app, ""))
			checkShown(t, shown["app"], []string{digits, hook, "'the value 0 is"}, []string{"'the value 299 is"})
		})
	}
}

// TestRelevantSourceExportWithAComment: a comment behind an export, with or without a
// semicolon, changes nothing. Synthetic.
func TestRelevantSourceExportWithAComment(t *testing.T) {
	const store = "const { createPool } = require('mysql')\nconst db = createPool({ host: 'localhost' })\nfunction one() {\n  return 1\n}\nfunction read(value)  {\n" + relevantQuery + "module.exports = { one, read }"
	relevantLanguages(t, func(t *testing.T, ext string) {
		for plain, commented := range map[string][]string{"": {" // note", " /* note */"}, ";": {"; // note", " /* note */;"}} {
			_, want := relevantRecord(t, relevantFiles(ext, relevantApp, store+plain))
			checkShown(t, want["store"], []string{"const db = createPool"}, []string{"return 1"})
			for _, end := range commented {
				files := relevantFiles(ext, relevantApp, store+end)
				u, _ := relevantRecord(t, files)
				for _, e := range contextOf(u, parse.SQLTextSourceExcerptKind) {
					if strings.Contains(e.Text, "return 1") {
						t.Errorf("%q brings a function that nothing reads:\n%s", end, e.Text)
					}
				}
			}
		}
	})
}

// TestRelevantSourceOfRoutesInAFunction: another route in an opened function is another
// entry, as at file level. It is named, so a middleware behind many of them stays, and one
// that the request can reach is sent. Synthetic.
func TestRelevantSourceOfRoutesInAFunction(t *testing.T) {
	const digits = "function digits(req, res, next) {\n  req.query.id = String(Number(req.query.id))\n  next()\n}\n"
	routes := ""
	for i := range 20 {
		routes += fmt.Sprintf("  app.get('/v%d', (req, res) => {\n    res.send('%s')\n  })\n", i, strings.Repeat("x", 850))
	}
	const wide, own, late = "  app.get('*', (req, res, next) => {\n    next('wide')\n  })\n", "  app.use(digits)\n  app.get('/x', ctrl.read)\n", "  app.get('/:any', (req, res) => {\n    res.send('late')\n  })\n"
	relevantLanguages(t, func(t *testing.T, ext string) {
		u, shown := relevantRecord(t, map[string]string{"ctrl." + ext: registeredQuery,
			"routes." + ext: "const ctrl = require('./ctrl')\n" + digits + "module.exports = function (app) {\n" + routes + wide + own + late + "}"})
		checkShown(t, shown["routes"], []string{digits, wide, own}, []string{"xxx", "'late'"})
		for _, name := range []string{"GET /v0", "GET /v19", "GET /:any"} {
			checkNamed(t, shown["routes"], name)
		}
		if got := notWhole(u); len(got) > 0 {
			t.Errorf("cut for size: %v", got)
		}
	})
}

// TestRelevantSourceOfALateCheck pins a known limit: about 16,000 bytes of other code that
// runs before a check are enough to cut its body, at file level and in an opened function.
// The check is named, and the record has the gap. Synthetic.
func TestRelevantSourceOfALateCheck(t *testing.T) {
	const digits = "function digits(req, res, next) {\n  req.query.id = String(Number(req.query.id))\n  next()\n}\n"
	const head = "const joi = require('joi')\nconst ctrl = require('./ctrl')\n" + digits
	for name, form := range map[string][2]string{
		"file level":  {head + "const app = require('express')()\n", "app.param('id', digits)\napp.get('/x/:id', ctrl.read)\n"},
		"in function": {head + "module.exports = function (app) {\n", "app.param('id', digits)\napp.get('/x/:id', ctrl.read)\n}\n"},
	} {
		for n, kept := range map[int]bool{17: true, 20: false} {
			t.Run(fmt.Sprintf("%s-%d", name, n), func(t *testing.T) {
				relevantLanguages(t, func(t *testing.T, ext string) {
					other := ""
					for i := range n {
						other += fmt.Sprintf("const s%d = joi.object('%s')\n", i, strings.Repeat("x", 770))
					}
					u, shown := relevantRecord(t, map[string]string{"ctrl." + ext: registeredQuery, "routes." + ext: form[0] + other + form[1]})
					if strings.Contains(shown["routes"], digits) != kept || len(notWhole(u)) == 0 != kept {
						t.Errorf("the body of the check is not shown %v; cut: %v", kept, notWhole(u))
					}
					if !kept {
						checkNamed(t, shown["routes"], "digits")
					}
				})
			})
		}
	}
}
