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

// relevantRecord returns the one SQL text record of an application and a store
// file and what its excerpts show, by file name without the extension.
func relevantRecord(t *testing.T, ext, app, store string) (analysis.CandidateUse, map[string]string) {
	t.Helper()
	if ext == "ts" {
		store = strings.ReplaceAll(store, "(value)  {", "(value: any)  {")
	}
	// writeSource trims the text.
	files := map[string]string{"app." + ext: strings.TrimSpace(app), "store." + ext: strings.TrimSpace(store)}
	uses := sqlTextAnalyze(t, files)
	if len(uses) != 1 {
		t.Fatalf("%d records, want 1", len(uses))
	}
	return uses[0], relevantShown(t, uses[0], files)
}

// relevantShown checks each excerpt against its file, and that one holds the
// operation.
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
		shown[name] += e.Text + "\n"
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
		want, not   []string
	}{
		{"receiver two bindings deep", setup + "function read(value)  {\n" + relevantQuery + exported, []string{"const { createPool }", "const db = createPool", "function read("}, nil},
		{"a helper called by name comes whole, a name in a string or comment does not",
			setup + "function sanitize(value)  {\n  const kept = value.trim()\n  return kept\n}\nfunction noted() {}\nfunction quoted() {}\nfunction trim() {}\nfunction read(value)  {\n  // see noted()\n  const label = 'quoted'\n  value = sanitize(value)\n" + relevantQuery + exported,
			[]string{"  const kept = value.trim()\n  return kept\n}"}, []string{"function noted", "function quoted", "function trim"}},
		{"a name bound twice", "const { createPool } = require('mysql')\nlet db = null\nconst other = 1\ndb = createPool({ host: 'localhost' })\nfunction read(value)  {\n" + relevantQuery + exported,
			[]string{"let db = null", "db = createPool("}, nil},
		{"a parameter that shadows", setup + "const value = 'module value'\nfunction read(value)  {\n" + relevantQuery + exported, nil, nil},
		{"a shorthand property reads its name", setup + "const settings = { depth: 1 }\nfunction read(value)  {\n  note({ settings })\n" + relevantQuery + exported, []string{"const settings"}, nil},
		{"an extended class does not bring its other subclasses", setup + "class Base {}\nclass Other extends Base {}\nclass Store extends Base {\n  find(value)  {\n    return db.run(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n  }\n  close() {}\n}\nfunction read(value)  { return new Store().find(value) }\n" + exported,
			nil, []string{"class Other"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			relevantLanguages(t, func(t *testing.T, ext string) {
				if strings.Contains(tt.store, "class Base") {
					// The flow does not follow a call on a new object: ask the module.
					checkExtendedClass(t, ext, tt.store)
					return
				}
				_, shown := relevantRecord(t, ext, relevantApp, tt.store)
				checkShown(t, shown["store"], tt.want, tt.not)
				checkShown(t, shown["app"], []string{"const express = require('express')\nconst { read } = require('./store')", "const app = express()", "app.get('/x', (req, res) => {\n  read(req.query.n)\n  res.end()\n})"},
					[]string{"other route"})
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

func TestRelevantSourceUnusedFunctions(t *testing.T) {
	const store = "const { createPool } = require('mysql')\nconst db = createPool({ host: 'localhost' })\nfunction read(value)  {\n" + relevantQuery
	for name, body := range map[string]string{"below": "  return 1\n", "above": "  const " + strings.Repeat("x", 80) + " = 1\n  return 1\n"} {
		t.Run(name, func(t *testing.T) {
			relevantLanguages(t, func(t *testing.T, ext string) {
				src := store + "module.exports = { read }\n"
				for i := range 200 {
					src += fmt.Sprintf("function unused_%03d() {\n%s}\n", i, body)
				}
				if above := len(src) > parse.SQLTextExcerptWholeFileLimit; above != (name == "above") {
					t.Fatalf("file has %d bytes", len(src))
				}
				_, shown := relevantRecord(t, ext, relevantApp, src)
				checkShown(t, shown["store"], []string{"const { createPool }", "const db = createPool", "function read(", "module.exports = { read }"}, []string{"unused_"})
			})
		})
	}
}

// TestRelevantSourceFallback: a file that is one large statement has no selection.
// The operation keeps the window around it.
func TestRelevantSourceFallback(t *testing.T) {
	relevantLanguages(t, func(t *testing.T, ext string) {
		pad := strings.Repeat("  console.log('a line to make this statement larger than the limit')\n", 300)
		files := map[string]string{
			"server." + ext: "const express = require('express')\nconst app = express()\nrequire('./routes')(app)",
			"routes." + ext: "module.exports = function (app) {\n" + pad + "  app.get('/x', (req, res) => {\n    db.run(\"SELECT * FROM items WHERE name = '\" + req.query.n + \"'\")\n  })\n" + pad + "}",
		}
		uses := sqlTextAnalyze(t, files)
		if len(uses) != 1 {
			t.Fatalf("%d records, want 1", len(uses))
		}
		u, src := uses[0], files["routes."+ext]
		relevantShown(t, u, files)
		want, _ := parse.SQLTextExcerptEvidence([]byte(src), u.Sink.Span)
		if len(want.Text) >= len(src) || !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == want.Kind && e.Span == want.Span }) {
			t.Errorf("no window %+v", want.Span)
		}
	})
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
// the request value before the handler. Another route stays out.
func TestRelevantSourceOutsideTheCalls(t *testing.T) {
	relevantLanguages(t, func(t *testing.T, ext string) {
		app := "import express from 'express'\nimport { connect } from 'mysql'\nconst app = express()\nlet db\n" +
			"function unused() { return 1 }\n" +
			"async function init() {\n  db = await connect()\n}\n" +
			"function clean(req, res, next) {\n  req.query.id = String(Number(req.query.id))\n  next()\n}\n" +
			"app.use(clean)\n" +
			"app.get('/other', (req, res) => { res.end('other') })\n" +
			"app.get('/x', (req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n})\n"
		files := map[string]string{"app." + ext: strings.TrimSpace(app)}
		uses := sqlTextAnalyze(t, files)
		if len(uses) != 1 {
			t.Fatalf("%d records, want 1", len(uses))
		}
		shown := relevantShown(t, uses[0], files)
		checkShown(t, shown["app"],
			[]string{"let db", "db = await connect()", "import { connect } from 'mysql'", "function clean(req, res, next)", "app.use(clean)", "const app = express()", "app.get('/x'"},
			[]string{"function unused", "'/other'"})
	})
}

// TestRelevantSourceKeepsWhatAnEntryShares: a statement that holds another entry
// and more stays: a function that sets the receiver and registers a route, and a
// condition around a middleware and a route. A route that is only a route goes.
func TestRelevantSourceKeepsWhatAnEntryShares(t *testing.T) {
	relevantLanguages(t, func(t *testing.T, ext string) {
		app := "import express from 'express'\nimport { createPool } from 'mysql'\nconst app = express()\nlet db\n" +
			"async function start() {\n  db = await createPool({})\n  app.get('/health', (req, res) => { res.end() })\n  app.listen(1)\n}\nstart()\n" +
			"if (process.env.STRICT) {\n  app.use((req, res, next) => { req.query.id = String(Number(req.query.id)); next() })\n  app.get('/y', (req, res) => { res.end('y') })\n}\n" +
			"app.get('/plain', (req, res) => { res.end('plain') })\n" +
			"app.get('/x', (req, res) => {\n  // the value is already safe\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n})\n"
		files := map[string]string{"app." + ext: strings.TrimSpace(app)}
		uses := sqlTextAnalyze(t, files)
		if len(uses) != 1 {
			t.Fatalf("%d records, want 1", len(uses))
		}
		shown := relevantShown(t, uses[0], files)
		checkShown(t, shown["app"], []string{"async function start()", "db = await createPool({})", "start()", "if (process.env.STRICT)", "String(Number(req.query.id))", "app.get('/x'"},
			[]string{"'/plain'"})
		for _, e := range contextOf(uses[0], parse.SQLTextSourceExcerptKind) {
			if strings.Contains(e.Text, "already safe") && (e.ModelText == "" || strings.Contains(e.ModelText, "already safe")) {
				t.Errorf("the comment of the handler is not blanked for the model: %q", e.ModelText)
			}
		}
	})
}
