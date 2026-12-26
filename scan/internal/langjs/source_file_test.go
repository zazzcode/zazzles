package langjs

import (
	"os"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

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

// TestRelevantSourceLazyReceiver: functions that set the receiver when it is first
// used, one that the operation calls and one that nothing here calls.
func TestRelevantSourceLazyReceiver(t *testing.T) {
	store := "const { createPool } = require('mysql')\nlet db\nfunction connect() {\n  db = createPool({ host: 'localhost' })\n}\nfunction reconnect(host)  {\n  db = createPool({ host })\n}\n" +
		"function unused() {\n  return 1\n}\nfunction read(value)  {\n  if (!db) connect()\n" + relevantQuery + "module.exports = { read }"
	inBothSizes(t, relevantApp, store, func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["store"], []string{"let db", "  db = createPool({ host: 'localhost' })\n}", "  db = createPool({ host })\n}"}, []string{"function unused"})
	})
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
