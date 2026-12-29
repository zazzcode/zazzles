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
