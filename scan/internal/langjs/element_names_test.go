package langjs

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// elementHeader is the file around each route of this page: line one of a route body
// is line 8.
const elementHeader = `const express = require('express')
const { exec } = require('child_process')
const fs = require('fs')
const ALL = ['a', 'b']
const app = express()
function hostsOf(r) { return r.query.hosts.split(',') }
function fixedOf(r) { return ['a'] }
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
		{"nested position", "const [a, [b, c]] = [req.query.x, ['ok', req.query.y]]; exec('ping ' + c)", command},
		{"other nested position", "const [a, [b, c]] = [req.query.x, ['ok', req.query.y]]; exec('ping ' + b)", none},
		{"list in parentheses", "const [a, b] = ([req.query.x, 'ok']); exec('ping ' + b)", none},
		{"more names than values", "const [a, b] = [req.query.x]; exec('ping ' + b)", none},
		{"default from the request", "const [a, b = req.query.x] = ['ok']; exec('ping ' + b)", command},
		{"function in the head", "for (const h of hostsOf(req)) exec('ping ' + h)", command},
		{"function in the head that gives constants", "for (const h of fixedOf(req)) exec('ping ' + h)", none},
		{"function at a position", "const [a, b] = ['ok', hostsOf(req)]; exec('ping ' + b)", command},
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
	for name, body := range map[string]string{
		"this round":       "for (const job of jobs) { exec('run ' + job.name) }",
		"a later function": "for (const job of jobs) { setTimeout(() => exec('run ' + job.name)) }",
	} {
		source := "const { exec } = require('child_process')\nexports.run = async function (jobs) { " + body + " }\n"
		if got := reached(t, source); got != "command_execution" {
			t.Errorf("%s: the caller reaches %q, want a command", name, got)
		}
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

// TestElementNamesProtection: a page is protected only when every value that reaches it is
// encoded, whichever name, position or round of a loop it comes from.
func TestElementNamesProtection(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		protected  bool
	}{
		{"every element encoded", "let o = ''; for (const n of req.query.l) { o += '<b>' + esc(n) } res.send(o)", true},
		{"one position not encoded", "const [a, b] = [esc(req.query.a), nameOf(req)]; res.send('<b>' + a + b)", false},
		{"every position encoded", "const [a, b] = [esc(req.query.a), esc(nameOf(req))]; res.send('<b>' + a + b)", true},
		{"earlier round", "let o = '', last = ''; for (const n of req.query.l) { o += '<b>' + last + esc(n); last = n } res.send(o)", false},
		{"earlier round by index", "let o = '', last = ''; const l = req.query.l; for (let i = 0; i < l.length; i++) { o += '<b>' + last + esc(l[i]); last = l[i] } res.send(o)", false},
		{"two rounds earlier", "let o = '', a = '', b = ''; for (const n of req.query.l) { o += '<b>' + a + esc(n); a = b; b = n } res.send(o)", false},
		{"earlier round encoded, which is not followed", "let o = '', last = ''; for (const n of req.query.l) { o += '<b>' + last + esc(n); last = esc(n) } res.send(o)", false},
		{"a name of the list that is set again", "var a = req.query.a; var [a, b] = [esc(a), a]; res.send('<b>' + a + b)", false},
		{"four rounds earlier", "let o = ''; let a = '', b = '', c = '', d = ''; for (const n of req.query.l) { o += a + esc(n); a = b; b = c; c = d; d = n } res.send('<i>' + o)", false},
		{"six rounds earlier", "let o = ''; let a = '', b = '', c = '', d = '', e = '', g = ''; for (const n of req.query.l) { o += a + esc(n); a = b; b = c; c = d; d = e; e = g; g = n } res.send('<i>' + o)", false},
		{"field from an earlier round", "let o = ''; const st = { prev: '' }; for (const n of req.query.l) { o += st.prev + esc(n); st.prev = n } res.send('<i>' + o)", false},
		{"inner name like the outer one", "let o = ''; let last = ''; for (const n of req.query.l) { o += last + esc(n); if (n.a) { const last = 'k'; o += last } last = n } res.send('<i>' + o)", false},
		{"set in the head of an inner loop", "let o = ''; let last = ''; for (const n of req.query.l) { o += last + esc(n); for (last of n.items) { } } res.send('<i>' + o)", false},
		{"var of the body", "let o = '';  for (const n of req.query.l) { if (last) { o += last } o += esc(n); var last = n } res.send('<i>' + o)", false},
		{"set in the head of an index loop", "let o = '', last = ''; const l = req.query.l; for (let i = 0; i < l.length; last = l[i], i++) { o += '<b>' + last + esc(l[i]) } res.send(o)", false},
		{"fixed element from an earlier round", "let o = ''; const st = ['']; for (const n of req.query.l) { o += st[0] + esc(n); st[0] = n } res.send('<b>' + o)", false},
		{"set again before it is read", "let o = ''; let last = ''; for (const n of req.query.l) { last = ''; o += last + esc(n); last = n } res.send('<i>' + o)", true},
		{"two fields that move on", "let o = ''; const st = { cur: '', prev: '' }; for (const n of req.query.l) { o += st.prev + esc(n); st.prev = st.cur; st.cur = n } res.send('<i>' + o)", false},
		{"object set as a whole", "let o = ''; let st = { cur: '', prev: '' }; for (const n of req.query.l) { o += st.prev + esc(n); st = { cur: n, prev: st.cur } } res.send('<i>' + o)", false},
		{"element that a name chooses", "let o = ''; const st = {}, k = 'p'; for (const n of req.query.l) { o += st[k] + esc(n); st[k] = n } res.send('<i>' + o)", false},
		{"element of the round before", "let o = ''; const l = req.query.l, seen = []; for (let i = 0; i < l.length; i++) { o += (seen[i - 1] || '') + esc(l[i]); seen[i] = l[i] } res.send('<i>' + o)", false},
		{"left by an inner loop", "let o = '', last = ''; for (const n of req.query.l) { o += last + esc(n.id); let p = '', c = ''; for (const x of n.cells) { p = c; c = x } last = p } res.send('<i>' + o)", false},
		{"continue", "let o = '', last = ''; for (const n of req.query.l) { o += last + esc(n); if (n.skip) { last = n; continue } last = '' } res.send('<i>' + o)", false},
		{"set in the condition", "let o = '', c = ''; const l = req.query.l; while ((c = l.pop())) { o += esc(c) } res.send('<i>' + o)", true},
		{"var without a value", "let o = ''; for (const n of req.query.l) { var last; if (last) { o += last } o += esc(n); last = n } res.send('<i>' + o)", false},
		{"added in the long form", "let o = ''; for (const n of req.query.l) { o = o + '<b>' + esc(n) + '</b>' } res.send(o)", true},
		{"name of the round", "let o = ''; for (const n of req.query.l) { let row = '<b>'; if (n.a) { row += esc(n.a) } o += row } res.send(o)", true},
		{"read through the addition itself", "let a = ''; for (const n of req.query.l) { if (n.x) { return res.send('<i>' + (a += esc(n))) } a += n }", false},
		{"addition inside an addition", "let o = '', a = ''; for (const n of req.query.l) { o += (a += '<li>') + esc(n); a += n } res.send(o)", false},
		{"added under a condition", "let o = ''; for (const n of req.query.l) { n.a && (o += esc(n)) } res.send('<i>' + o)", true},
		{"separator", "let o = '', sep = ''; for (const n of req.query.l) { o += sep + esc(n); sep = ', ' } res.send('<b>' + o)", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","escape-html":"1.0.3"}}`, "server.js": "const express = require('express')\nconst esc = require('escape-html')\nconst app = express()\nfunction nameOf(r) { return r.query.n }\napp.get('/x', (req, res) => {\n" + tc.body + "\n})\n"})
			uses := xssUses(r)
			if len(uses) != 1 || (uses[0].XSS.Protection == "sanitized" || uses[0].XSS.Protection == "encoded") != tc.protected {
				t.Fatalf("want protected=%v; got %+v", tc.protected, uses)
			}
		})
	}
}

// TestLoopLimitReachesTheOutput: a value that a loop builds and that is stored, sent as JSON,
// signed into a token or trusted by Angular keeps the limit of the loop, so its output is
// never protected. The same value without an earlier round stays protected.
func TestLoopLimitReachesTheOutput(t *testing.T) {
	const server = "const express = require('express')\nconst esc = require('escape-html')\nconst jwt = require('jsonwebtoken')\nconst mongoose = require('mongoose')\nconst app = express()\nconst Note = mongoose.model('Note', new mongoose.Schema({ text: String }))\n"
	const packages = `{"dependencies":{"express":"4.19.0","escape-html":"1.0.3","mongoose":"8.0.0","dompurify":"3.0.0","sequelize":"6.0.0","finale-rest":"1.0.0","@angular/core":"17.0.0","@angular/common":"17.0.0","@angular/platform-browser":"17.0.0"}}`
	client := func(path, field string) map[string]string {
		return map[string]string{
			"src/o.service.ts":     "import { HttpClient } from '@angular/common/http'\nimport { Injectable, inject } from '@angular/core'\n@Injectable() export class OService { private readonly http = inject(HttpClient); private readonly host = '" + path + "'; find(id: any) { return this.http.get(`${this.host}/${id}`) } }\n",
			"src/a.component.ts":   "import { Component, inject } from '@angular/core'\nimport { DomSanitizer } from '@angular/platform-browser'\nimport { OService } from './o.service'\n@Component({ templateUrl: './a.component.html' })\nexport class A { private items = inject(OService); private s = inject(DomSanitizer); public r: any = {}; run() { this.items.find(1).subscribe((d) => { this.r.o = this.s.bypassSecurityTrustHtml(`<b>${d." + field + "}</b>`) }) } }\n",
			"src/a.component.html": "<div [innerHTML]=\"r.o\"></div>",
		}
	}
	with := func(files map[string]string, name, text string) map[string]string {
		files[name] = text
		return files
	}
	loops := map[bool]string{
		false: "let o = '', last = ''; for (const n of LIST) { o += last + CLEAN(n); last = n } ",
		true:  "let o = '', last = ''; for (const n of LIST) { o += '<b>' + CLEAN(n); last = n } ",
	}
	const show = "document.getElementById('x').innerHTML = d.o })\n"
	for _, tc := range []struct {
		name, list, clean string
		files             map[string]string
	}{
		{"stored", "req.query.l", "esc", map[string]string{
			"server.js": server + "app.post('/n', async (req, res) => { LOOP await Note.create({ text: o }); res.end() })\napp.get('/n', async (req, res) => { const r = await Note.findOne({}); res.send('<b>' + r.text) })\n"}},
		{"sent as JSON", "req.query.l", "esc", map[string]string{
			"server.js":   server + "app.get('/api/a', (req, res) => { LOOP res.json({ o }) })\n",
			"public/a.js": "fetch('/api/a').then(r => r.json()).then(d => { " + show}},
		{"stored, then sent as JSON", "req.query.l", "esc", map[string]string{
			"server.js":   server + "app.post('/n', async (req, res) => { LOOP await Note.create({ text: o }); res.end() })\napp.get('/api/a', async (req, res) => { const r = await Note.findOne({}); res.json({ o: r.text }) })\n",
			"public/a.js": "fetch('/api/a').then(r => r.json()).then(d => { " + show}},
		{"sent beside another field", "req.query.l", "esc", map[string]string{
			"server.js":   server + "app.get('/api/a', (req, res) => { let p = ''; for (const n of req.query.l) { p = n } LOOP res.json({ o, p }) })\n",
			"public/a.js": "fetch('/api/a').then(r => r.json()).then(d => { " + show}},
		{"signed into a token", "req.query.l", "esc", map[string]string{
			"note.ts":              "import { Model, DataTypes } from 'sequelize'\nexport class User extends Model {}\nexport const init = (sequelize: any) => { User.init({ ip: DataTypes.STRING }, { tableName: 'Users', sequelize }) }\n",
			"server.ts":            "import express from 'express'\nimport esc from 'escape-html'\nimport jwt from 'jsonwebtoken'\nimport { User } from './note'\nconst app = express()\napp.get('/save', async (req, res) => { LOOP const u = await User.findByPk(1); const saved = await u.update({ ip: o }); const t = jwt.sign({ data: saved }, 'k'); res.json({ t }) })\n",
			"src/a.component.ts":   "import { Component } from '@angular/core'\nimport { DomSanitizer } from '@angular/platform-browser'\nimport { jwtDecode } from 'jwt-decode'\n@Component({ selector: 'a-a', templateUrl: './a.component.html' })\nexport class A { h: any; constructor(private s: DomSanitizer) {}\n ngOnInit() { const p: any = jwtDecode(localStorage.getItem('token')); this.h = this.s.bypassSecurityTrustHtml(p.data.ip) } }\n",
			"src/a.component.html": "<div [innerHTML]=\"h\"></div>"}},
		{"sent as JSON, trusted by Angular", "req.query.l", "esc",
			with(client("/api/a", "o"), "server.js", server+"app.get('/api/a/:id', (req, res) => { LOOP res.json({ o }) })\n")},
		{"stored, then sent by a REST resource", "req.query.l", "esc", with(with(client("/api/Notes", "data.o"),
			"note.ts", "import { Model, DataTypes } from 'sequelize'\nimport esc from 'escape-html'\nexport class Note extends Model {}\nexport const init = (sequelize: any) => { Note.init({ o: { type: DataTypes.STRING, set (v) { this.setDataValue('o', esc(v)) } } }, { tableName: 'Notes', sequelize }) }\n"),
			"server.ts", "import express from 'express'\nimport esc from 'escape-html'\nimport * as finale from 'finale-rest'\nimport { Note } from './note'\nconst app = express()\nfinale.resource({ model: Note, endpoints: ['/api/Notes', '/api/Notes/:id'] })\napp.post('/w', async (req, res) => { LOOP await Note.create({ o }); res.end() })\n")},
		{"trusted by Angular", "new URLSearchParams(location.search).getAll('l')", "DOMPurify.sanitize", map[string]string{
			"src/a.component.ts":   "import { Component } from '@angular/core'\nimport { DomSanitizer } from '@angular/platform-browser'\nimport DOMPurify from 'dompurify'\n@Component({ selector: 'a-a', templateUrl: './a.component.html' })\nexport class A { h: any; constructor(private s: DomSanitizer) {}\n ngOnInit() { LOOP this.h = this.s.bypassSecurityTrustHtml(o) } }\n",
			"src/a.component.html": "<div [innerHTML]=\"h\"></div>"}},
	} {
		for protected, loop := range loops {
			t.Run(fmt.Sprintf("%s, protected %v", tc.name, protected), func(t *testing.T) {
				loop = strings.NewReplacer("LIST", tc.list, "CLEAN", tc.clean).Replace(loop)
				files := map[string]string{"package.json": packages}
				for name, text := range tc.files {
					files[name] = strings.Replace(text, "LOOP ", loop, 1)
				}
				uses := xssUses(analyzeFiles(t, files))
				if len(uses) != 1 || len(uses[0].Dependencies) == 0 {
					t.Fatalf("want one linked output; got %+v", uses)
				}
				u := uses[0]
				limited := slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == loopValueGap })
				if (u.XSS.Protection == "sanitized" || u.XSS.Protection == "encoded") != protected || limited == protected {
					t.Errorf("protection %q, limited %v: %s", u.XSS.Protection, limited, u.XSS.ProtectionReason)
				}
			})
		}
	}
}

// TestLoopLimitMeetsACleanValue: a value from an earlier round has no origin in the one reading
// of the body. Where it meets a protected value, the output must not take the protected one alone.
// ROW and OLD stand for the two values. They are an earlier round with its limit, or the request
// itself as the control, or protected values.
func TestLoopLimitMeetsACleanValue(t *testing.T) {
	const head = "const express = require('express')\nconst esc = require('escape-html')\nconst mongoose = require('mongoose')\nconst initSqlJs = require('sql.js')\nconst { PrismaClient } = require('@prisma/client')\nconst { PGlite } = require('@electric-sql/pglite')\nlet db; async function init() { const SQL = await initSqlJs(); db = new SQL.Database() }\nfunction all(sql) { const s = db.prepare(sql); const rows = []; while (s.step()) { rows.push(s.getAsObject()) } return rows }\nconst prisma = new PrismaClient()\nconst app = express()\nconst N = mongoose.model('N', new mongoose.Schema({ t: String }))\n"
	const packages = `{"dependencies":{"express":"4.19.0","escape-html":"1.0.3","mongoose":"8.0.0","sql.js":"1.10.0","@prisma/client":"5.0.0","@electric-sql/pglite":"0.2.0"}}`
	const read = "app.get('/r', async (req, res) => { const r = await N.findOne({}); res.send('<b>' + r.t) })"
	const show = "fetch('/w').then(r => r.json()).then(d => { document.getElementById('x').innerHTML = d.o })\n"
	for name, tc := range map[string]struct{ body, end, reader, page string }{
		"two writes":                 {"await N.create({ t: OLD }); await N.create({ t: esc(n.a) });", "res.end()", read, ""},
		"two writes, Prisma":         {"await prisma.note.create({ data: { t: OLD } }); await prisma.note.create({ data: { t: esc(n.a) } });", "res.end()", "app.get('/r', async (req, res) => { const r = await prisma.note.findFirst({}); res.send('<b>' + r.t) })", ""},
		"two writes, SQL":            {"db.run('INSERT INTO notes (t) VALUES (?)', [OLD]); db.run('INSERT INTO notes (t) VALUES (?)', [esc(n.a)]);", "res.end()", "app.get('/r', (req, res) => { const rows = all('SELECT t FROM notes'); res.send(`<div>${rows.map(r => `<b>${r.t}</b>`).join('')}</div>`) })", ""},
		"two writes, PGlite":         {"const pg = await PGlite.create(); await pg.query('INSERT INTO notes (t) VALUES ($1)', [OLD]); await pg.query('INSERT INTO notes (t) VALUES ($1)', [esc(n.a)]);", "res.end()", "app.get('/r', async (req, res) => { const pg = await PGlite.create(); const { rows } = await pg.query('SELECT t FROM notes'); res.send(`<div>${rows.map(r => `<b>${r.t}</b>`).join('')}</div>`) })", ""},
		"two responses":              {"if (n.x) { return res.json({ o: OLD }) } if (n.y) { return res.json({ o: esc(n.a) }) }", "res.end()", "", show},
		"two responses, send":        {"if (n.x) { return res.send({ o: OLD }) } if (n.y) { return res.send({ o: esc(n.a) }) }", "res.end()", "", show},
		"row or object, stored":      {"const row = n.x ? ROW : { t: esc(n.a) }; await N.create(row);", "res.end()", read, ""},
		"row under an if, stored":    {"let row = { t: esc(n.a) }; if (n.x) { row = ROW } await N.create(row);", "res.end()", read, ""},
		"row or object, shown":       {"const row = n.x ? ROW : { t: esc(n.a) }; o += row.t;", "res.send('<b>' + o)", "", ""},
		"row under an if, shown":     {"let row = { t: esc(n.a) }; if (n.x) { row = ROW } o += row.t;", "res.send('<b>' + o)", "", ""},
		"row or object, sent":        {"const row = n.x ? ROW : { t: esc(n.a) }; o += row.t;", "res.json({ o })", "", show},
		"an object inside another":   {"const row = { a: n.x ? ROW : { t: esc(n.a) } }; o += row.a.t;", "res.send('<b>' + o)", "", ""},
		"an array of the two values": {"o += [OLD, esc(n.a)].join('');", "res.send('<b>' + o)", "", ""},
	} {
		for kind, in := range map[string]struct{ start, old, row, end string }{
			"limit":     {"let o = '', last = '', prev = null; for (const n of req.query.l) { ", "last", "prev", " last = n.a; prev = n } "},
			"raw":       {"let o = ''; const n = req.query; ", "req.query.p", "req.query", " "},
			"protected": {"let o = ''; for (const n of req.query.l) { ", "esc(n.b)", "{ t: esc(n.b) }", " } "},
		} {
			t.Run(name+", "+kind, func(t *testing.T) {
				body := in.start + strings.NewReplacer("OLD", in.old, "ROW", in.row).Replace(tc.body) + in.end + tc.end
				uses := xssUses(analyzeFiles(t, map[string]string{"package.json": packages, "public/a.js": tc.page,
					"server.js": head + "app.get('/w', async (req, res) => { " + body + " })\n" + tc.reader + "\n"}))
				if len(uses) != 1 {
					t.Fatalf("want one output; got %+v", uses)
				}
				want := map[string]string{"limit": "unknown", "raw": "raw", "protected": "sanitized"}[kind]
				if got := uses[0].XSS.Protection; got != want {
					t.Errorf("protection %q, want %q: %s", got, want, uses[0].XSS.ProtectionReason)
				}
			})
		}
	}
}

// TestFieldsOfAlternatives: where two objects meet, a field can come from each of them. CLEAN is
// protected, OTHER is a raw object, the request itself, a spread of it or a stored row. The order
// of the two must not decide the output.
func TestFieldsOfAlternatives(t *testing.T) {
	const head = "const express = require('express')\nconst esc = require('escape-html')\nconst mongoose = require('mongoose')\nconst app = express()\napp.use(express.json())\nconst N = mongoose.model('N', new mongoose.Schema({ t: String, s: String }))\nfunction pick(a, b) { return a || b }\n"
	const clean = "{ t: esc(req.query.a) }"
	others := []string{"{ t: req.query.b }", "{ 't': req.query.b }", "{ ['t']: req.query.b }", "req.query", "{ ...req.query }", "{ t: esc(req.query.c), ...req.query }", "{ s: req.query.b, get t() { return this.s } }", "(await N.findOne({ s: 'x' }))"}
	meets := []string{
		"for (const r of [A, B]) { USE }",
		"const l = [A, B]; for (const r of l) { USE }",
		"for (const { t } of [A, B]) { const r = { t }; USE }",
		"for (const { t: q } of [A, B]) { const r = { t: q }; USE }",
		"for (const r of [...[A], B]) { USE }",
		"for (const r of [A].concat([B])) { USE }",
		"for (const r of [A].slice(0).concat([B])) { USE }",
		"const l = [A, B]; const [r, z] = l; USE",
		"const l = [A, B]; const [z, r] = l; USE",
		"const l = [A, B]; const r = l[1]; USE",
		"for (const w of [{ r: A }, { r: B }]) { const r = w.r; USE }",
		"const r = A || B; USE",
		"const r = A ?? B; USE",
		"let r = A; r ??= B; USE",
		"let r = A; r ||= B; USE",
		"const r = req.query.z ? A : B; USE",
		"let r = A; if (req.query.z) { r = B } USE",
		"let r = A; switch (req.query.z) { case '1': r = B; break } USE",
		"let r = A; try { r = B; f() } catch (e) { } USE",
		"const r = Object.assign({}, A, B); USE",
		"const r = pick(A, B); USE",
		"const r = { ...A, ...(req.query.z && B) }; USE",
	}
	uses := [][3]string{
		{"o += r.t;", "res.send('<b>' + o)", ""},
		{"await N.create({ t: r.t });", "res.end()", "app.get('/r', async (req, res) => { const x = await N.findOne({}); res.send('<b>' + x.t) })\n"},
	}
	for _, meet := range meets {
		for _, use := range uses {
			t.Run(meet+use[0], func(t *testing.T) {
				t.Parallel()
				protected := func(a, b string) bool {
					body := strings.NewReplacer("USE", use[0], "A", a, "B", b).Replace(meet)
					found := xssUses(analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","escape-html":"1.0.3","mongoose":"8.0.0"}}`,
						"server.js": head + "app.get('/w', async (req, res) => { let o = ''; " + body + " " + use[1] + " })\n" + use[2]}))
					if len(found) != 1 {
						t.Errorf("%s: want one output; got %+v", body, found)
						return false
					}
					return found[0].XSS.Protection == "sanitized"
				}
				if !protected(clean, "{ t: esc(req.query.b) }") {
					t.Errorf("%s %s: two protected objects are not protected", meet, use[0])
				}
				for _, other := range others {
					if protected(clean, other) || protected(other, clean) {
						t.Errorf("%s %s: protected beside %s", meet, use[0], other)
					}
				}
			})
		}
	}
}

// TestFieldsStayApart: a field that a list or a condition does not mix keeps its own value.
func TestFieldsStayApart(t *testing.T) {
	for body, want := range map[string]string{
		"for (const r of [{ label: 'Name', v: req.query.a }, { label: 'Bio', v: req.query.b }]) { o += r.label + esc(r.v) }":        "sanitized",
		"for (const { label, v } of [{ label: 'Name', v: req.query.a }, { label: 'Bio', v: req.query.b }]) { o += label + esc(v) }": "sanitized",
		"const x = { n: { k: 's' } }; if (req.query.z) { x.n.a = req.query.a } else { x.n.b = esc(req.query.b) } o += x.n.b":        "unknown",
		"const r = { ...{ a: req.query.a }, b: esc(req.query.b) }; o += r.b":                                                        "sanitized",
		"const r = { t: esc(req.query.t), ...(req.query.z && { s: req.query.s }) }; o += r.t":                                       "sanitized",
		"const w = {}; w[req.query.k] = req.query.v; for (const r of [w, { t: esc(req.query.t) }]) { o += r.t }":                    "raw",
		"const r = { ...req.query, ...({ t: esc(req.query.t) }) }; o += r.s":                                                        "raw",
	} {
		uses := xssUses(analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","escape-html":"1.0.3"}}`,
			"server.js": "const express = require('express')\nconst esc = require('escape-html')\nconst app = express()\napp.get('/x', (req, res) => { let o = ''; " + body + "; res.send('<b>' + o) })\n"}))
		if len(uses) != 1 || uses[0].XSS.Protection != want {
			t.Errorf("%s: want one output, %s; got %+v", body, want, uses)
		}
	}
}

// TestLimitIsKept: a stored row that an earlier round replaces, a value with more notes than are
// kept, and a loop over fetched rows in a browser.
func TestLimitIsKept(t *testing.T) {
	const head = "const express = require('express')\nconst esc = require('escape-html')\nconst mongoose = require('mongoose')\nconst app = express()\nconst N = mongoose.model('N', new mongoose.Schema({ t: String }))\n"
	many := ""
	for i := range 70 {
		many += fmt.Sprintf("o += mk%d(); ", i)
	}
	for name, server := range map[string]string{
		"row":        "app.get('/s', async (req, res) => { await N.create({ t: esc(req.query.t) }); res.end() })\napp.get('/w', async (req, res) => { let o = '', r = await N.findOne({}); for (const n of req.query.l) { o += r.t; r = { t: n } } res.send('<b>' + o) })\n",
		"many notes": "app.get('/w', async (req, res) => { let o = ''; " + many + "let last = ''; for (const n of req.query.l) { o += esc(n); o += last; last = n } await N.create({ t: o }); res.end() })\napp.get('/r', async (req, res) => { const r = await N.findOne({}); res.send('<b>' + r.t) })\n",
		"browser":    "app.get('/w', async (req, res) => { res.json(await N.find({})) })\napp.post('/n', async (req, res) => { await N.create({ t: req.body.t }); res.end() })\n",
	} {
		files := map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","escape-html":"1.0.3","mongoose":"8.0.0","dompurify":"3.0.0"}}`, "server.js": head + server}
		if name == "browser" {
			files["public/a.js"] = "import DOMPurify from 'dompurify'\nfetch('/w').then(r => r.json()).then(d => { const el = document.getElementById('x'); let o = '', last = ''; for (const n of d) { o += last + DOMPurify.sanitize(n.t); last = n.t } el.innerHTML = o })\n"
		}
		uses := xssUses(analyzeFiles(t, files))
		if len(uses) != 1 || uses[0].XSS.Protection == "sanitized" {
			t.Errorf("%s: want one output, not protected; got %+v", name, uses)
		}
	}
}

// TestChangedObject: CHANGE does something to an object o that has the field x and not t, before
// or after o meets an object with a protected t. It can give o the field t where this reading does
// not see it, so the page is never protected. The same without a change is Review and not Confirmed.
func TestChangedObject(t *testing.T) {
	const head = "const express = require('express')\nconst esc = require('escape-html')\nconst lib = require('some-lib')\nconst { exec } = require('child_process')\nconst app = express()\nfunction fix(o) { o.t = o.x }\nfunction mk(v) { return { x: v } }\n"
	files := func(body string) map[string]string {
		return map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","escape-html":"1.0.3"}}`,
			"server.js": head + "app.get('/x', async (req, res) => { const q = req.query; " + body + " })\n"}
	}
	output := func(body string) string {
		t.Helper()
		uses := xssUses(analyzeFiles(t, files(body)))
		if len(uses) != 1 {
			t.Errorf("%s: want one output; got %+v", body, uses)
			return ""
		}
		return uses[0].XSS.Protection
	}
	joins := []string{
		"const o = { x: q.b }; CHANGE; const r = q.c ? o : { t: esc(q.a) }; AFTER; SHOW(r.t)",
		"const o = { x: q.b }; CHANGE; const r = q.c ? { t: esc(q.a) } : o; AFTER; SHOW(r.t)",
		"const o = { x: q.b }; CHANGE; const r = q.c && o || { t: esc(q.a) }; AFTER; SHOW(r.t)",
		"const o = { x: q.b }; CHANGE; const l = [o, { t: esc(q.a) }]; AFTER; for (const r of l) { SHOW(r.t) }",
		"let r = { t: esc(q.a) }; const o = { x: q.b }; CHANGE; if (q.c) { r = o } AFTER; SHOW(r.t)",
		"let r = { t: esc(q.a) }; const o = { x: q.b }; CHANGE; try { r = o; lib.run() } catch (e) { } AFTER; SHOW(r.t)",
		"const w = { o: { x: q.b } }; const o = w.o; CHANGE; const r = q.c ? w.o : { t: esc(q.a) }; AFTER; SHOW(r.t)",
		"const o = mk(q.b); CHANGE; const r = q.c ? o : { t: esc(q.a) }; AFTER; SHOW(r.t)",
		"const o = { x: q.b }; CHANGE; const r = { t: esc(q.a), ...o }; AFTER; SHOW(r.t)",
		"const o = { x: q.b }; CHANGE; const r = Object.assign({ t: esc(q.a) }, o); AFTER; SHOW(r.t)",
		"const o = { x: q.b }; CHANGE; const { t } = q.c ? o : { t: esc(q.a) }; AFTER; SHOW(t)",
	}
	changes := []string{"", "Object.assign(o, q)", "fix(o)", "lib.fill(o, q)", "const p = o; p.t = q.b", "['t'].forEach(k => { o[k] = q.b })", "o.t ??= q.b", "({ b: o.t } = q)",
		"[o.t] = [q.b]", "Object.defineProperty(o, 't', { value: q.b })", "for (o.t of [q.b]) { }", "o[q.k] = q.b", "o.t = ''; o.t += q.b", "o.t = q.b", "if (q.d) { o.t = q.b }"}
	for _, join := range joins {
		for _, change := range changes {
			for _, place := range [][2]string{{change, ""}, {"", change}} {
				body := strings.Replace(strings.Replace(join, "CHANGE", place[0], 1), "AFTER", place[1], 1)
				if got := output(strings.Replace(body, "SHOW(", "res.send('<b>' + ", 1)); got == "sanitized" || got == "encoded" || change == "" && got != "unknown" && !strings.Contains(join, "const { t }") {
					t.Errorf("%s: %s", body, got)
				}
			}
		}
	}
	for body, want := range map[string]string{
		"const o = { x: q.b, set y(v) { this.t = v } }; o.y = q.b; const r = q.c ? o : { t: esc(q.a) }; res.send('<b>' + r.t)":                                     "unknown",
		"const w = { o: { x: q.b } }; fix(w); const r = q.c ? w.o : { t: esc(q.a) }; res.send('<b>' + r.t)":                                                        "unknown",
		"const w = { o: { x: q.b } }; const p = { ...w }; p.o.t = q.b; const r = q.c ? w.o : { t: esc(q.a) }; res.send('<b>' + r.t)":                               "unknown",
		"const l = [{ x: q.b }, { t: esc(q.a) }]; fix(l[0]); for (const r of l) { res.send('<b>' + r.t) }":                                                         "unknown",
		"const r = q.c ? { t: esc(q.a) } : { err: q.b }; if (r.err) { return res.json(r) } res.send('<b>' + r.t)":                                                  "unknown",
		"const r = q.c ? { x: q.b, get t() { return this.x } } : { t: esc(q.a) }; res.send('<b>' + r.t)":                                                           "raw",
		"const r = q.c ? { x: q.b, __proto__: q } : { t: esc(q.a) }; res.send('<b>' + r.t)":                                                                        "raw",
		"const r = q.c ? { '\\u0074': q.b } : { t: esc(q.a) }; res.send('<b>' + r.t)":                                                                              "raw",
		"const r = q.c ? await { x: q.b } : { t: esc(q.a) }; res.send('<b>' + r.t)":                                                                                "unknown",
		"const r = q.c ? Object.freeze({ x: q.b }) : { t: esc(q.a) }; res.send('<b>' + r.t)":                                                                       "unknown",
		"const o = { n: { x: q.b } }; try { o.n.t = esc(q.a); lib.run() } catch (e) { o.y = 1 } res.send('<b>' + o.n.t)":                                           "unknown",
		"const r = q.c ? { n: { x: q.b } } : { n: { t: esc(q.a) } }; res.send('<b>' + r.n.t)":                                                                      "unknown",
		"const p = { x: q.b }; const r = q.c ? p : { u: q.d }; p.t = esc(q.a); const s = q.e ? r : p; res.send('<b>' + s.t)":                                       "unknown",
		"const p = { x: q.b }; let r = p; if (q.c) { r = { u: q.d } } p.t = esc(q.a); const s = q.e ? r : p; res.send('<b>' + s.t)":                                "unknown",
		"const o = { x: q.b }; const r = { t: esc(q.a), ...(o || { y: q.d }) }; res.send('<b>' + r.t)":                                                             "unknown",
		"const o = { x: q.b }; fix(o); for (const { t } of [o]) { res.send('<b>' + t) }":                                                                           "unknown",
		"const r = q.c ? { a: { b: { c: { d: { e: { t: esc(q.a) } } } } } } : { a: { b: { c: { d: { e: { t: esc(q.b) } } } } } }; res.send('<b>' + r.a.b.c.d.e.t)": "unknown",
		"const o = { x: q.b }; if (q.c) { o.y = 1 } if (q.d) { o.t = esc(q.a) } res.send('<b>' + o.t)":                                                             "unknown",
		"const o = { x: q.b }; fix(o); const r = { ...o, ...(q.c && { t: esc(q.a) }) }; res.send('<b>' + r.t)":                                                     "unknown",
		"const o = { x: q.b }; const p = o; p.t = q.b; const r = { ...o, ...(q.c && { t: esc(q.a) }) }; res.send('<b>' + r.t)":                                     "unknown",
		"const o = { x: q.b }; fix(o); const r = Object.assign({ ...o }, q.c && { t: esc(q.a) }); res.send('<b>' + r.t)":                                           "unknown",
		"const o = { x: q.b }; fix(o); const r = Object.assign({}, { t: esc(q.a) }, { ...o }); res.send('<b>' + r.t)":                                              "unknown",
		"const o = { x: q.b }; fix(o); const r = { t: esc(q.a), ...{ ...o } }; res.send('<b>' + r.t)":                                                              "unknown",
		"const o = { x: q.b }; try { fix(o) } catch (e) { o.t = esc(q.a) } res.send('<b>' + o.t)":                                                                  "unknown",
		"const o = { x: q.b }; fix(o); if (q.c) { o.t = esc(q.a) } res.send('<b>' + o.t)":                                                                          "unknown",
		"const o = { x: q.b }; switch (q.c) { case 'a': fix(o); break; default: o.t = esc(q.a) } res.send('<b>' + o.t)":                                            "unknown",
		"const o = { x: q.b }; const p = structuredClone(o); p.t = esc(q.a); const r = q.c ? o : p; o.t = q.b; res.send('<b>' + r.t)":                              "unknown",
		"const o = { x: q.b }; o['y'] = q.d; if (q.c) { o.t = esc(q.a) } res.send('<b>' + o.t)":                                                                    "unknown",
		"const r = { x: q.b, ...(q.c && { t: esc(q.a) }) }; res.send('<b>' + r.t)":                                                                                 "sanitized",
		"const o = { x: q.b }; o['\\u0074'] = q.b; const r = q.c ? o : { t: esc(q.a) }; res.send('<b>' + r.t)":                                                     "raw",
		"const o = { x: q.b }; o['t'] = esc(q.a); res.send('<b>' + o.t)":                                                                                           "sanitized",
		"const o = { t: esc(q.a) }; o['t'] = q.b; res.send('<b>' + o.t)":                                                                                           "raw",
		"const o = { t: esc(q.a) }; o['t'] = q.b; res.send('<b>' + o['t'])":                                                                                        "raw",
		"const o = { x: q.b }; o['__proto__'] = q; const r = q.c ? o : { t: esc(q.a) }; res.send('<b>' + r.t)":                                                     "raw",
		"const r = q.c ? q : { t: esc(q.a) }; res.send('<b>' + r.t)":                                                                                               "raw",
		"const r = q.c ? { x: q.b } : { t: esc(q.a) }; res.send('<b>' + esc(r.t))":                                                                                 "sanitized",
		"const r = q.c ? { x: 's' } : { t: esc(q.a) }; res.send('<b>' + r.t)":                                                                                      "sanitized",
		"const r = { t: esc(q.a), ...{ x: q.b } }; res.send('<b>' + r.t)":                                                                                          "sanitized",
		"const r = { t: esc(q.a), ...(q.c && { x: q.b }) }; res.send('<b>' + r.t)":                                                                                 "sanitized",
		"const r = { t: esc(q.a), ...(q.c ? { x: q.b } : {}) }; res.send('<b>' + r.t)":                                                                             "sanitized",
		"const o = { x: q.b }; const r = { t: esc(q.a), ...(q.c || o) }; res.send('<b>' + r.t)":                                                                    "raw",
		"const o = { x: q.b }; const r = { t: esc(q.a), ...(q.c ? o : {}) }; res.send('<b>' + r.t)":                                                                "unknown",
		"const o = { x: q.b }; const r = { ...o, t: esc(q.a) }; res.send('<b>' + r.t)":                                                                             "sanitized",
		"const r = Object.assign({ t: esc(q.a) }, { x: q.b }); res.send('<b>' + r.t)":                                                                              "sanitized",
		"const r = Object.assign({ t: esc(q.a) }, q); res.send('<b>' + r.t)":                                                                                       "unknown",
		"const o = { x: q.b }; if (q.c) { o.t = esc(q.a) } else { o.t = '' } res.send('<b>' + o.t)":                                                                "sanitized",
		"const o = { x: q.b }; if (q.c) { o.t = esc(q.a) } else { o.y = 1 } res.send('<b>' + o.t)":                                                                 "unknown",
		"const o = { x: q.b }; try { o.t = esc(q.a) } catch (e) { o.y = 1 } res.send('<b>' + o.t)":                                                                 "unknown",
		"const r = { t: esc(q.a) } && q; res.send('<b>' + r.t)":                                                                                                    "raw",
		"const r = q && { t: esc(q.a) }; res.send('<b>' + r.t)":                                                                                                    "sanitized",
		"const r = lib.clean({ raw: q.b }, { t: 'x' }); res.send('<b>' + r.t)":                                                                                     "unknown",
		"const r = lib.clean(q.b, { t: 'x' }); res.send('<b>' + r.t)":                                                                                              "unknown",
	} {
		if got := output(body); got != want {
			t.Errorf("%s: want %s; got %s", body, want, got)
		}
	}
	for _, body := range []string{"const o = { x: q.b }; const r = q.c ? o : { t: 'a' }; o.t = q.b; exec('ls ' + r.t)", "const w = { o: { x: q.b } }; fix(w); const r = q.c ? { t: 'a' } : w.o; exec('ls ' + r.t)",
		"const o = { x: q.b }; fix(o); const r = { ...o, ...(q.c && { t: 'a' }) }; exec('ls ' + r.t)",
		"const o = { x: q.b }; try { fix(o) } catch (e) { o.t = 'a' } exec('ls ' + o.t)",
		"const o = { x: q.b }; const p = structuredClone(o); p.t = 'a'; const r = q.c ? o : p; o.t = q.b; exec('ls ' + r.t)"} {
		if !slices.ContainsFunc(analyzeFiles(t, files(body)).Uses, func(u analysis.CandidateUse) bool {
			return strings.HasPrefix(u.Kind, "command") && len(u.Dependencies) > 0
		}) {
			t.Errorf("%s: no command record with a source", body)
		}
	}
}

// TestChangedBrowserObject: the same for an object of a browser file with fetched data.
func TestChangedBrowserObject(t *testing.T) {
	for _, change := range []string{"", "o.t = d.t;", "Object.assign(o, d);"} {
		uses := xssUses(analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","mongoose":"8.0.0","dompurify":"3.0.0"}}`,
			"server.js":   "const express = require('express')\nconst mongoose = require('mongoose')\nconst app = express()\nconst N = mongoose.model('N', new mongoose.Schema({ t: String, u: String }))\napp.get('/w', async (req, res) => { res.json(await N.find({})) })\napp.post('/n', async (req, res) => { await N.create({ t: req.body.t, u: req.body.u }); res.end() })\n",
			"public/a.js": "import DOMPurify from 'dompurify'\nfetch('/w').then(r => r.json()).then(d => { const el = document.getElementById('x'); const o = { x: d.u }; " + change + " const r = d.u ? o : { t: DOMPurify.sanitize(d.t) }; el.innerHTML = r.t })\n"}))
		if len(uses) != 1 || uses[0].XSS.Protection == "sanitized" {
			t.Errorf("%q: want one output, not protected; got %+v", change, uses)
		}
	}
}

// TestJoinedObjectWork: objects that hold the object of the line before do not double the work.
func TestJoinedObjectWork(t *testing.T) {
	lines := ""
	for i := range 40 {
		lines += fmt.Sprintf("o = req.query.c%d ? { a: o } : { b: o }; ", i)
	}
	start := time.Now()
	analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"express":"4.19.0"}}`,
		"server.js": "const app = require('express')()\napp.get('/x', (req, res) => { let o = { t: req.query.a }; " + lines + "res.send('<b>' + o.t) })\n"})
	if took := time.Since(start); took > 20*time.Second {
		t.Errorf("40 lines took %s", took)
	}
}

// TestFieldsAfterCatch: in a Next project try and catch are separate paths that meet.
func TestFieldsAfterCatch(t *testing.T) {
	for body, want := range map[string]string{
		"let r = { t: esc(q.get('a')) }; try { r = { t: q.get('b') }; f() } catch (e) { }":      "raw",
		"let r = { t: esc(q.get('a')) }; try { r = { t: esc(q.get('b')) }; f() } catch (e) { }": "sanitized",
	} {
		uses := xssUses(analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"next":"14.2.0","escape-html":"1.0.3"}}`,
			"app/api/x/route.js": "import esc from 'escape-html'\nexport async function GET(request) { const q = new URL(request.url).searchParams; " + body + " return new Response('<b>' + r.t, { headers: { 'Content-Type': 'text/html' } }) }\n"}))
		if len(uses) != 1 || uses[0].XSS.Protection != want {
			t.Errorf("%s: want one output, %s; got %+v", body, want, uses)
		}
	}
}

// TestAllFields: only a join that looks at the fields can say that all of them are known.
func TestAllFields(t *testing.T) {
	object := value{fields: map[string]value{"t": {}}, allFields: true}
	if combine(object, object).allFields || !(&flow{}).either(object, object, nil).allFields {
		t.Error("want allFields after either, not after combine")
	}
}

// TestOnlyLimitedWrites: when only values from an earlier round are stored, the output keeps the
// read of the store, and no write counts as a fixed text.
func TestOnlyLimitedWrites(t *testing.T) {
	uses := xssUses(analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","mongoose":"8.0.0"}}`,
		"server.js": "const express = require('express')\nconst mongoose = require('mongoose')\nconst app = express()\nconst N = mongoose.model('N', new mongoose.Schema({ t: String }))\napp.get('/w', async (req, res) => { let last = ''; for (const n of req.query.l) { await N.create({ t: last }); last = n } res.end() })\napp.get('/r', async (req, res) => { const r = await N.findOne({}); res.send('<b>' + r.t) })\n"}))
	if len(uses) != 1 || len(uses[0].Dependencies) != 1 || uses[0].Dependencies[0].StorageKey == "" || uses[0].XSS.OriginResolved || uses[0].XSS.Protection == "sanitized" {
		t.Fatalf("want one output with the read of the store; got %+v, %+v", uses, uses[0].XSS)
	}
	if o := uses[0].StoredOrigin; o == nil || len(o.Stores) != 1 || len(o.Stores[0].Writes) != 1 || o.Stores[0].Writes[0].Literal {
		t.Errorf("want one write that is not a literal; got %+v", o)
	}
}

// TestVarWithoutAValue: `var a` keeps the value that a has in the same function, and is a new
// name in a function inside it.
func TestVarWithoutAValue(t *testing.T) {
	for body, sources := range map[string]int{
		"var a = req.query.a; var a; res.send('<b>' + a)":                                                                                                                            1,
		"a = req.query.a; var a; res.send('<b>' + a)":                                                                                                                                1,
		"var { a } = req.query; var a; res.send('<b>' + a)":                                                                                                                          1,
		"var a = req.query.a; if (req.query.z) { var a } res.send('<b>' + a)":                                                                                                        1,
		"var a = req.query.a; N.find({}).then(function () { var a; if (req.query.z) { a = 'x' } res.send('<b>' + a + req.query.t) })":                                                1,
		"var a = req.query.a; setTimeout(() => { var a; if (req.query.z) { a = 'x' } res.send('<b>' + a + req.query.t) }, 1)":                                                        1,
		"var a = req.query.a; N.find({}).then(function () { if (req.query.z) { a = 'x' } res.send('<b>' + a + req.query.t) })":                                                       2,
		"var a = req.query.a; N.find({}).then(function () { let o = ''; for (const n of [1, 2]) { var a; if (req.query.z) { a = 'x' } o += a } res.send('<b>' + o + req.query.t) })": 1,
		"var a = req.query.a; N.find({}).then(function () { if (req.query.z) { a = 'x' } var a; res.send('<b>' + a + req.query.t) })":                                                1,
		"var a = req.query.a; N.find({}).then(function () { var { b: a } = req.query; res.send('<b>' + a + esc(req.query.t)) })":                                                     2,
		"var a = req.query.a; N.find({}).then(function () { class C { static { var a = 1 } } res.send('<b>' + a + req.query.t) })":                                                   2,
		"var a = req.query.a; N.find({}).then(function () { for (var a of ['x']) { } res.send('<b>' + a + req.query.t) })":                                                           1,
		"var a = req.query.a; N.find({}).then(function () { if (req.query.z) { const g = () => { var a } } res.send('<b>' + a + req.query.t) })":                                     2,
		"var a = req.query.a; N.find({}).then(function () { const f = () => a; var a; res.send('<b>' + a + req.query.t) })":                                                          1,
	} {
		uses := xssUses(analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","mongoose":"8.0.0"}}`,
			"server.js": "const express = require('express')\nconst mongoose = require('mongoose')\nconst app = express()\nconst N = mongoose.model('N', new mongoose.Schema({ t: String }))\napp.get('/x', (req, res) => { " + body + " })\n"}))
		if len(uses) != 1 || len(uses[0].Dependencies) != sources {
			t.Errorf("%s: want one output with %d sources; got %+v", body, sources, uses)
		}
	}
}

// TestLoopWrites: which names of a loop can hold a value from an earlier round.
func TestLoopWrites(t *testing.T) {
	for loop, want := range map[string]string{
		"for (const n of l) { exec(n) }":                               "",
		"for (const n of l) { const m = n; exec(m) }":                  "",
		"for (const n of l) { out += n }":                              "",
		"for (const n of l) { out = out + '-' + n }":                   "",
		"for (const n of l) { out += '<b>'; out += n; out += '</b>' }": "",
		"for (const n of l) { sep = ', ' }":                            "",
		"for (let i = 0; i < 9; i += 2) { exec(l[i]) }":                "",
		"for (const n of l) { out += n; exec(out) }":                   "out",
		"for (const n of l) { f(out += n) }":                           "out",
		"for (let i = 0; i < 9; out += i) { }":                         "",
		"for (const n of l) { out -= n }":                              "out",
		"for (const n of l) { out = n + out }":                         "out",
		"for (const n of l) { last = n }":                              "last",
		"for (const n of l) { var last = n }":                          "last",
		"for (const n of l) { st.last = n }":                           "st",
		"for (const n of l) { st[0][n] = n }":                          "st",
		"for (const n of l) { [a, { b, c: d = 1 }, ...e] = n }":        "a b d e",
		"for (const n of l) { for (last of n) { } }":                   "last",
		"for (const n of l) { for (const last of n) { } }":             "",
		"for (let i = 0; i < 9; last = i) { }":                         "last",
		"while ((line = next())) { }":                                  "line",
		"do { a = b; b = 'x' } while (a)":                              "a",
	} {
		root := t.TempDir()
		writeSource(t, root, "loop.js", loop)
		set := &moduleSet{root: root, inputs: analysis.NewInputRecorder(root), modules: map[string]*sourceModule{}, allowed: map[string]bool{"loop.js": true}}
		defer set.close()
		m, err := set.load("loop.js")
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(slices.Sorted(maps.Keys(loopWrites(m.tree.RootNode().NamedChild(0), m.src))), " "); got != want {
			t.Errorf("%s: names %q, want %q", loop, got, want)
		}
	}
}

// TestElementNamesWork: lists, functions, loops and conditions inside each other do not
// multiply the work. When a list was read twice, the functions took 3 s at 9 levels and 10 s at 10.
func TestElementNamesWork(t *testing.T) {
	skipUnderRace(t)
	const depth = 14
	functions := "req.query.a"
	changes := "let s = req.query.s; for (const n of req.query.l) { s = s + n; "
	for i := range 20 {
		changes += fmt.Sprintf("if (n.f%d) s = s.replace(/%[1]d/g, '-%[1]d'); ", i)
	}
	loops := changes + "} exec('q ' + s); let last = ''; let v0 = req.query.l; "
	for i := range depth {
		functions = fmt.Sprintf("items.map((q%d) => { const [a%[1]d] = [%s]; exec('x' + a%[1]d); return q%[1]d })", i, functions)
		loops += fmt.Sprintf("for (const v%d of v%d) { exec('p ' + last); last = v%[1]d; ", i+1, i)
	}
	start := time.Now()
	reached(t, elementHeader+"app.get('/x', (req, res) => {\nconst items = req.query.items\n"+functions+"\n"+loops+strings.Repeat("}", depth)+"\n})\n")
	if took := time.Since(start); took > 20*time.Second {
		t.Errorf("the scan took %s", took)
	}
}

// TestStateHookStaysCall: the call that gives a pattern of React state its value is still
// a call that receives the request value.
func TestStateHookStaysCall(t *testing.T) {
	r := analyzeFiles(t, map[string]string{
		"package.json":  `{"dependencies":{"next":"14.2.0","react":"18.3.0"}}`,
		"pages/note.js": "import { useState } from 'react'\nexport default function Note({ text }) {\n  const [draft, setDraft] = useState(text)\n  return <div><i>{draft}</i><p dangerouslySetInnerHTML={{ __html: text }} /></div>\n}\nexport function getServerSideProps({ query }) {\n  return { props: { text: query.text } }\n}\n",
	})
	for _, u := range r.Uses {
		if u.Kind == "input_validation_candidate" {
			if !gapKind(u.Gaps, "input_validation_unresolved") {
				t.Errorf("the hook is no call that receives the value: %+v", u.Gaps)
			}
			return
		}
	}
	t.Fatal("no input validation record")
}
