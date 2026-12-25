package langjs

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

const relevantApp = "const express = require('express')\nconst { read } = require('./store')\nconst unrelated = require('unrelated')\nconst app = express()\n\n" +
	"app.get('/x', (req, res) => {\n  read(req.query.n)\n  res.end()\n})\n\napp.get('/y', (req, res) => {\n  res.send('other route')\n})"

const relevantQuery = "  return db.run(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n}\n"

// bodyLeftOut follows the first lines of a statement that is cut.
const bodyLeftOut = " " + parse.SQLTextBodyLeftOut + "\n"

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

// padded makes a file larger than what is sent whole, with functions that nothing
// reads.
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

// inBothSizes runs a record of the files as they are, which are then sent whole,
// and with each of the files padded, in JavaScript and TypeScript.
func inBothSizes(t *testing.T, app, store string, large func(t *testing.T, shown map[string]string)) {
	relevantLanguages(t, func(t *testing.T, ext string) {
		t.Run("small", func(t *testing.T) {
			files := relevantFiles(ext, app, store)
			u, shown := relevantRecord(t, files)
			for _, e := range contextOf(u, parse.SQLTextSourceExcerptKind) {
				if e.Text != files[e.Span.File] {
					t.Errorf("%s is not sent whole:\n%s", e.Span.File, e.Text)
				}
			}
			checkShown(t, fmt.Sprint(shown), nil, []string{parse.SQLTextBodyLeftOut})
		})
		t.Run("large", func(t *testing.T) {
			_, shown := relevantRecord(t, relevantFiles(ext, padded(app), padded(store)))
			for file := range shown {
				checkShown(t, shown[file], []string{"function padding_8() {" + bodyLeftOut}, []string{"xxx"})
			}
			large(t, shown)
		})
	})
}

// notWhole lists the files whose source the record says was not sent whole.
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

func checkShown(t *testing.T, shown string, want, not []string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(shown, s) {
			t.Errorf("not shown: %q in\n%s", s, shown)
		}
	}
	for _, s := range not {
		if strings.Contains(shown, s) {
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
		want, cut   []string
	}{
		{"receiver two bindings deep", setup + "function read(value)  {\n" + relevantQuery + exported, []string{"const { createPool }", "const db = createPool", "function read("}, nil},
		{"a helper called by name comes whole, a name in a string or comment does not",
			setup + "function sanitize(value)  {\n  const kept = value.trim()\n  return kept\n}\nfunction noted() {\n  return 1\n}\nfunction quoted() {\n  return 2\n}\nfunction trim() { return 3 }\nfunction read(value)  {\n  // see noted()\n  const label = 'quoted'\n  value = sanitize(value)\n" + relevantQuery + exported,
			[]string{"  const kept = value.trim()\n  return kept\n}", "function trim() { return 3 }\n"}, []string{"function noted() {", "function quoted() {"}},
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
				want := slices.Clone(tt.want)
				for _, first := range tt.cut {
					want = append(want, first+bodyLeftOut)
				}
				checkShown(t, shown["store"], want, nil)
				checkShown(t, shown["app"], []string{"const express = require('express')\nconst { read } = require('./store')", "const app = express()", "app.get('/x', (req, res) => {\n  read(req.query.n)\n  res.end()\n})",
					"app.get('/y', (req, res) => {" + bodyLeftOut}, []string{"other route"})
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
			[]string{"let db", "db = await connect()", "import { connect } from 'mysql'", "function clean(req, res, next) {\n  req.query.id = ", "app.use(clean)", "const app = express()", "app.get('/x'",
				"function unused() {" + bodyLeftOut, "app.get('/other', (req, res) => {" + bodyLeftOut}, []string{"res.end('other')"})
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
		checkShown(t, shown["app"], []string{"async function start()", "db = await createPool({})", "start()", "if (process.env.STRICT)", "String(Number(req.query.id))", "app.get('/x'",
			"app.get(\n  '/plain',\n  (req, res) => {" + bodyLeftOut}, []string{"already safe", "res.end('plain')"})
	})
	relevantLanguages(t, func(t *testing.T, ext string) {
		_, shown := relevantRecord(t, relevantFiles(ext, app, ""))
		checkShown(t, shown["app"], []string{"app.get('/x'"}, []string{"already safe"})
	})
}

// TestRelevantSourceShowsWhatItCuts: source that decides the answer and that the
// record does not lead to. A small file shows it. A large one shows that it is
// there. The handler, the operation and what they read are whole in both.
func TestRelevantSourceShowsWhatItCuts(t *testing.T) {
	const head = "const express = require('express')\nconst { createPool } = require('mysql')\nconst db = createPool({ host: 'localhost' })\n"
	const digits = "function digitsOnly(req, res, next) {\n  req.query.id = String(Number(req.query.id))\n  next()\n}\n"
	handler := func(on string) string {
		return on + ".get('/x', (req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n})"
	}
	for _, tt := range []struct {
		name, app string
		want, cut []string
	}{
		{"every method", head + "const app = express()\n" + digits + "app.all('*', digitsOnly)\n" + handler("app"), []string{"app.all('*', digitsOnly)\n", handler("app")}, []string{"function digitsOnly(req, res, next) {"}},
		{"every path", head + "const app = express()\n" + digits + "app.get('*', digitsOnly)\n" + handler("app"), []string{"app.get('*', digitsOnly)\n", handler("app")}, []string{"function digitsOnly(req, res, next) {"}},
		{"a pattern", head + "const app = express()\n" + digits + "app.get(/x/, digitsOnly)\n" + handler("app"), []string{"app.get(/x/, digitsOnly)\n", handler("app")}, []string{"function digitsOnly(req, res, next) {"}},
		{"a function mounts the router", head + "const items = express.Router()\n" + digits + "function mount(server) {\n  server.use(digitsOnly)\n  server.use(items)\n}\n" + handler("items"),
			[]string{"const items = express.Router()", handler("items")}, []string{"function digitsOnly(req, res, next) {", "function mount(server) {"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			inBothSizes(t, tt.app, "", func(t *testing.T, shown map[string]string) {
				want := append(slices.Clone(tt.want), "const db = createPool({ host: 'localhost' })", "const { createPool } = require('mysql')")
				for _, first := range tt.cut {
					if !strings.Contains(shown["app"], first+bodyLeftOut) {
						t.Errorf("not cut: %q in\n%s", first, shown["app"])
					}
				}
				checkShown(t, shown["app"], want, nil)
			})
		})
	}
}

// TestSourceLimit: the files beside that of the operation share one limit. The
// record says which of them was not sent whole.
func TestSourceLimit(t *testing.T) {
	relevantLanguages(t, func(t *testing.T, ext string) {
		pad := ""
		for i := range 5 {
			pad += fmt.Sprintf("\nfunction extra_%d() {\n  return '%s'\n}", i, strings.Repeat("x", 1900))
		}
		value := map[string]string{"js": "value", "ts": "value: any"}[ext]
		files := map[string]string{
			"app." + ext:    strings.Replace(relevantApp, "{ read } = require('./store')", "{ find: read } = require('./middle')", 1) + pad,
			"middle." + ext: "const { read } = require('./store')\nfunction find(" + value + ") {\n  return read(value)\n}\nmodule.exports = { find }" + pad,
			"store." + ext:  "const { createPool } = require('mysql')\nconst db = createPool({ host: 'localhost' })\nfunction read(" + value + ") {\n" + relevantQuery + "module.exports = { read }",
		}
		uses := sqlTextAnalyze(t, files)
		if len(uses) != 1 {
			t.Fatalf("%d records, want 1", len(uses))
		}
		shown := relevantShown(t, uses[0], files)
		if shown["app"] != files["app."+ext]+"\n" || shown["store"] != files["store."+ext]+"\n" {
			t.Errorf("the handler's file and the operation's file are not whole:\n%s\n%s", shown["app"], shown["store"])
		}
		checkShown(t, shown["middle"], []string{"function find(" + value + ") {\n  return read(value)\n}", "function extra_4() {" + bodyLeftOut}, []string{"xxx"})
		if got := notWhole(uses[0]); !slices.Equal(got, []string{"middle." + ext}) {
			t.Errorf("stated for %v", got)
		}
	})
}
