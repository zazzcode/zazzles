package langjs

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/parse"
)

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
