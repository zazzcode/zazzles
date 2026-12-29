package langjs

import (
	"strings"
	"testing"
)

// elementHeader is the file around each route of this page: line one of a route body
// is line 6.
const elementHeader = `const express = require('express')
const { exec } = require('child_process')
const fs = require('fs')
const ALL = ['a', 'b']
const app = express()
`

// reached lists the operations that a request value reaches, by the part of the family
// before "_candidate". Input validation is another question and left out.
func reached(t *testing.T, source string) string {
	t.Helper()
	r := analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"express":"4.19.0"}}`, "server.js": source})
	var out []string
	for _, u := range r.Uses {
		if len(u.Dependencies) > 0 && u.Kind != "input_validation_candidate" {
			out = append(out, strings.TrimSuffix(u.Kind, "_candidate"))
		}
	}
	return strings.Join(out, " ")
}

// TestElementNames: a name that a loop or an array pattern gives to an element stands for
// what the element comes from, and hides an outer name only as far as JavaScript says.
func TestElementNames(t *testing.T) {
	const command, none = "command_execution", ""
	for _, tc := range []struct{ name, body, want string }{
		{"of", "for (const host of req.query.hosts) { exec('ping ' + host) }", command},
		{"await of", "for await (const host of req.query.hosts) { exec('ping ' + host) }", command},
		{"one statement", "for (const host of req.query.hosts) exec('ping ' + host)", command},
		{"object pattern", "for (const { name, port: p } of req.body.items) { exec('ping ' + p) }", command},
		{"array pattern", "for (const [k, v] of Object.entries(req.query)) { exec('ping ' + v) }", command},
		{"key", "for (const k in req.query) { exec('ping ' + k) }", command},
		{"loop in a loop", "for (const row of req.body.rows) { for (const cell of row) { exec('ping ' + cell) } }", command},
		{"field of an element", "for (const row of req.body.rows) { exec('ping ' + row.host) }", command},
		{"name from outside", "let host; for (host of req.query.hosts) { host.trim() } exec('ping ' + host)", command},
		{"kept after the loop", "let last; for (const host of req.query.hosts) { last = host } exec('ping ' + last)", command},
		{"var after the loop", "for (var host of req.query.hosts) { } exec('ping ' + host)", command},
		{"file", "for (const f of req.query.files) { fs.readFileSync('/data/' + f) }", "path_traversal"},
		{"page", "let out = ''; for (const h of req.query.names) { out += '<li>' + h + '</li>' } res.send(out)", "xss"},
		{"statement text", "for (const id of req.query.ids) { await db.run(\"SELECT a FROM t WHERE id = '\" + id + \"'\") }", "sql_query"},

		{"constants", "for (const host of ALL) { exec('ping ' + host) }", none},
		{"constant keys", "const m = { a: 1 }; for (const k in m) { exec('ping ' + k) }", none},
		{"hides an outer name", "const h = req.query.h; for (const h of ALL) { exec('ping ' + h) }", none},
		{"hides it only inside", "const h = req.query.h; for (const h of ALL) { h.trim() } exec('ping ' + h)", command},
		{"ends with the loop", "const h = 'x'; for (const h of req.query.hosts) { h.trim() } exec('ping ' + h)", none},
		{"hides the request", "for (const req of ALL) { exec('ping ' + req.query) }", none},
		{"request after the loop", "for (const req of ALL) { req.trim() } exec('ping ' + req.query.h)", command},

		{"any element", "const [a, b] = req.query.x.split(','); exec('ping ' + b)", command},
		{"position", "const [a, b] = [req.query.x, 'ok']; exec('ping ' + a)", command},
		{"other position", "const [a, b] = [req.query.x, 'ok']; exec('ping ' + b)", none},
		{"hole", "const [, b] = ['ok', req.query.x]; exec('ping ' + b)", command},
		{"rest", "const [a, ...b] = req.query.x; exec('ping ' + b)", command},
		{"default", "const [a = 'b'] = req.query.x; exec('ping ' + a)", command},
		{"pattern that hides", "const h = req.query.h; { const [h] = ['a']; exec('ping ' + h) }", none},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := reached(t, elementHeader+"app.get('/x', async (req, res) => {\n"+tc.body+"\nres.end()\n})\n")
			if got != tc.want {
				t.Errorf("request reaches %q, want %q", got, tc.want)
			}
		})
	}
}

// TestElementNamesInFunction: the same in a function that the project exports for others.
func TestElementNamesInFunction(t *testing.T) {
	source := "const { exec } = require('child_process')\nexports.handler = async (event) => { for (const record of event.Records) { exec('run ' + record.body) } }\n"
	if got := reached(t, source); got != "command_execution" {
		t.Errorf("event reaches %q, want a command", got)
	}
}

// TestLoopHeadRecordsNothingNew: the head of a loop is read for its value only. A call in
// it has the records that it had before the names of a loop had a value.
func TestLoopHeadRecordsNothingNew(t *testing.T) {
	source := elementHeader + "app.get('/x', (req, res) => {\nfor (const line of fs.readFileSync('/data/' + req.query.f, 'utf8').split(',')) { console.log(1) }\nres.end()\n})\n"
	if got := reached(t, source); got != "" {
		t.Errorf("a call in the head of a loop has the records %q", got)
	}
}
