package langjs

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

func TestSQLInvocationInputs(t *testing.T) {
	for _, ext := range []string{"js", "ts"} {
		t.Run(ext, func(t *testing.T) {
			app := `const express = require('express')
const { read } = require('./store')
const app = express()
app.get('/one', (req, res) => {
  read(req.query.name)
  read(Number(req.query.shelf))
  res.end()
})`
			store := `const { createPool } = require('mysql')
const db = createPool({ host: 'localhost' })
function read(value) {
  return db.query("SELECT * FROM items WHERE name = '" + value + "'")
}
module.exports = { read }`
			if ext == "ts" {
				app = `import express, { Request, Response } from 'express'
import { read } from './store'
const app = express()
app.get('/one', (req: Request, res: Response) => {
  read(req.query.name as string)
  read(Number(req.query.shelf as string))
  res.end()
})`
				store = `import { createPool } from 'mysql'
const db = createPool({ host: 'localhost' })
export function read(value: string | number) {
  return db.query("SELECT * FROM items WHERE name = '" + value + "'")
}`
			}
			app = strings.Replace(app, "const app = express()", "const app = express()\nfunction ignored() { return 42 }", 1)
			store = strings.Replace(store, "const db = createPool({ host: 'localhost' })", "const db = createPool({\n  host: 'localhost'\n})\n"+strings.Repeat("\n", 70)+"function skipped() { return 42 }\n", 1)
			uses := invocationUses(t, map[string]string{"app." + ext: app, "store." + ext: store})
			if len(uses) != 2 {
				t.Fatalf("got %d records", len(uses))
			}
			for i, field := range []string{"name", "shelf"} {
				checkInvocationSource(t, uses[i], ext)
				if deps := uses[i].Dependencies; len(deps) != 1 || deps[0].Source.Text != "req.query."+field {
					t.Fatalf("call %d wanted %s, got %+v", i, field, deps)
				}
				converted := false
				for _, step := range uses[i].Dependencies[0].Transfers {
					converted = converted || strings.Contains(step.Text, "Number(")
				}
				if converted != (field == "shelf") {
					t.Errorf("unexpected conversion for %s", field)
				}
				calls := contextOf(uses[i], "sql_invocation")
				if len(calls) != 1 || !strings.Contains(calls[0].Text, "req.query."+field) || calls[0].Span.StartByte != strings.Index(app, calls[0].Text) {
					t.Errorf("call %d wanted %s, got %+v", i, field, calls)
				}
			}
		})
	}
}

func invocationUses(t *testing.T, files map[string]string) []analysis.CandidateUse {
	t.Helper()
	files["package.json"] = `{"dependencies":{"express":"4.19.0"}}`
	var uses []analysis.CandidateUse
	for _, u := range scanSources(t, files).Uses {
		if u.Kind == "sql_query_candidate" && u.APIModel != nil && u.APIModel.ID == analysispacks.SQLTextContract {
			uses = append(uses, u)
		}
	}
	return uses
}

func invocationSource(u analysis.CandidateUse) string {
	var source strings.Builder
	for _, e := range contextOf(u, "sql_source") {
		source.WriteString(e.Text)
		source.WriteString("\n")
	}
	return source.String()
}

func checkInvocationSource(t *testing.T, u analysis.CandidateUse, ext string) {
	t.Helper()
	got := invocationSource(u)
	want := []string{"app.get('/one'", "const app = express()", "from './store'", "function read(", "db.query(", "const db = createPool({\n  host: 'localhost'\n})", "from 'mysql'", "from 'express'"}
	if ext == "js" {
		want = []string{"app.get('/one'", "const app = express()", "require('./store')", "function read(", "db.query(", "const db = createPool({\n  host: 'localhost'\n})", "require('mysql')", "require('express')", "module.exports = { read }"}
	}
	for _, part := range want {
		if !strings.Contains(got, part) {
			t.Errorf("missing %q in %s", part, got)
		}
	}
	if strings.Contains(got, "skipped") || strings.Contains(got, "ignored") {
		t.Errorf("unrelated function in %s", got)
	}
}

func TestSQLInvocationRepeated(t *testing.T) {
	for _, ext := range []string{"js", "ts"} {
		for _, op := range []string{"query", "execute"} {
			t.Run(ext+"/"+op, func(t *testing.T) {
				arg := "value"
				if ext == "ts" {
					arg += ": string"
				}
				app := `const express = require('express')
const app = express()
function relay(` + arg + `) { return send(value) }
function send(` + arg + `) { return db.` + op + `("SELECT * FROM items WHERE name = '" + value + "'") }
app.get('/a', (req, res) => {
  const incoming = req.query.key
  relay(incoming); relay(incoming)
})`
				uses := invocationUses(t, map[string]string{"app." + ext: app})
				if len(uses) != 2 {
					t.Fatalf("got %d records", len(uses))
				}
				for i, u := range uses {
					calls := contextOf(u, "sql_invocation")
					if len(calls) != 2 || calls[0].Text != "relay(incoming)" || calls[1].Text != "send(value)" {
						t.Fatalf("call %d: %+v", i, calls)
					}
					offset := strings.Index(app, "relay(incoming)") + i*len("relay(incoming); ")
					if calls[0].Span.StartByte != offset {
						t.Errorf("call %d wanted %d, got %+v", i, offset, calls[0])
					}
					if len(u.Dependencies) != 1 || u.Dependencies[0].Source.Text != "req.query.key" {
						t.Errorf("call %d: %+v", i, u.Dependencies)
					}
					if !strings.Contains(invocationSource(u), "const incoming = req.query.key") {
						t.Errorf("missing assignment")
					}
				}
			})
		}
	}
}

func TestSQLInvocationBindings(t *testing.T) {
	for _, ext := range []string{"js", "ts"} {
		t.Run(ext, func(t *testing.T) {
			app := `const express = require('express')
const app = express()
const pool = factory()
let db = pool
if (flag) db = another()
function use(value) {
  return db.query("SELECT * FROM inventory WHERE k = " + value)
}
function list(req, res) {
  const key = req.query.key
  use(key)
}
function unrelated(db) { return db }
app.get('/items', list)`
			if ext == "ts" {
				app = strings.Replace(app, "use(value)", "use(value: string)", 1)
			}
			uses := invocationUses(t, map[string]string{"app." + ext: app})
			if len(uses) != 1 {
				t.Fatalf("got %d records", len(uses))
			}
			source := invocationSource(uses[0])
			for _, text := range []string{"const pool = factory()", "let db = pool", "if (flag) db = another()", "function list", "app.get('/items', list)"} {
				if !strings.Contains(source, text) {
					t.Errorf("missing %q in %s", text, source)
				}
			}
			if strings.Contains(source, "unrelated") {
				t.Errorf("included unrelated function: %s", source)
			}
			if !gapKind(uses[0].Completeness.Blockers, "sql_source_unresolved") {
				t.Errorf("missing ambiguity for db")
			}
		})
	}
}
