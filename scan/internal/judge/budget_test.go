package judge

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func withRequestLimit(t *testing.T, limit int) {
	t.Helper()
	previous := requestLimit
	requestLimit = limit
	t.Cleanup(func() { requestLimit = previous })
}

// offlineClient answers every request with a 500 from a local stub, so an
// assessment that fits is attempted (and fails) without leaving the machine.
func offlineClient(t *testing.T) *Client {
	t.Helper()
	c, err := New("openai", "fixture-model", "key")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > int64(requestLimit) {
			t.Error("an over-limit request reached the transport")
		}
		w.WriteHeader(400) // a non-retried failure; these tests only inspect requests
	}))
	t.Cleanup(server.Close)
	c.UseEndpoint(server.URL, server.Client())
	return c
}

// budgetFixture has context in another file (helpers), registrations and a
// sink whose dependency and binding evidence the budget must keep.
func budgetFixture(t *testing.T) analysis.CandidateUse {
	var helpers strings.Builder
	for i := 0; i < 6; i++ {
		fmt.Fprintf(&helpers, "export function check%d(v){ const parts=String(v).split(','); let total=0; for (const p of parts) { total += p.length * %d } return total > 3 }\n", i, i)
	}
	var calls, mounts strings.Builder
	for i := 0; i < 6; i++ {
		fmt.Fprintf(&calls, "check%d(req.query.other);", i)
		fmt.Fprintf(&mounts, "app.use((req,res,next)=>{res.setHeader('x-h%d','1');next()});", i)
	}
	u, _ := familyFixtureUse(t, map[string]string{
		"lib/checks.ts": helpers.String(),
		"server.ts": `import express from 'express';import * as MarsDB from 'marsdb';import {check0,check1,check2,check3,check4,check5} from './lib/checks';const app=express();const users=new MarsDB.Collection('users');` + mounts.String() +
			`app.post('/raw',(req,res)=>{` + calls.String() + `users.find({name:req.body.name});res.send('ok')});`,
	}, "nosql_query_candidate")
	return u
}

func TestRequestBudgetUnderLimitAlwaysCompact(t *testing.T) {
	c := offlineClient(t)
	for name, u := range map[string]analysis.CandidateUse{"nosql": selectedNoSQLUse(t), "sql": selectedSQLUse(t), "budget fixture": budgetFixture(t)} {
		full, err := c.payloadForm(u, true)
		if err != nil {
			t.Fatal(err)
		}
		got, omitted, err := c.budgetedPayload(u)
		if err != nil || len(omitted) != 0 || string(got) != string(full) {
			t.Fatalf("%s: request under the limit changed (omitted=%v err=%v)", name, omitted, err)
		}
	}
}

func TestRequestBudgetShedsContextByRole(t *testing.T) {
	c := offlineClient(t)
	u := budgetFixture(t)
	compact, err := c.payloadForm(u, true)
	if err != nil {
		t.Fatal(err)
	}
	withRequestLimit(t, len(compact)-200)
	payload, omitted, err := c.budgetedPayload(u)
	if err != nil {
		t.Fatal(err)
	}
	if len(omitted) == 0 || len(payload) > requestLimit {
		t.Fatalf("budget did not fit: %d bytes, %d omitted", len(payload), len(omitted))
	}
	again, omittedAgain, _ := c.budgetedPayload(u)
	if string(again) != string(payload) || !reflect.DeepEqual(omitted, omittedAgain) {
		t.Fatal("budget is not deterministic")
	}
	reduced, _ := budgetUse(u, func(r analysis.CandidateUse) bool {
		p, err := c.payloadForm(r, true)
		return err == nil && len(p) <= requestLimit
	})
	if !reflect.DeepEqual(reduced.Sink, u.Sink) || !reflect.DeepEqual(reduced.Dependencies, u.Dependencies) || !reflect.DeepEqual(reduced.ControlEdges, u.ControlEdges) {
		t.Fatal("sink, dependency or control evidence was shed")
	}
	for _, role := range u.Completeness.Required {
		if !reflect.DeepEqual(reduced.Completeness.Evidence[role], u.Completeness.Evidence[role]) {
			t.Fatalf("required role %s was shed", role)
		}
	}
	// Lossless items go first, then other-file context, then same-file context;
	// the request names every omission.
	seenLossy, seenSame := false, false
	for _, o := range omitted {
		if o.Lossless {
			if seenLossy {
				t.Fatal("lossless omission after a lossy one")
			}
			continue
		}
		seenLossy = true
		if o.Span.File == u.Sink.Span.File {
			seenSame = true
		} else if seenSame {
			t.Fatalf("other-file context %s shed after same-file context", o.Span.File)
		}
	}
	var gap *analysis.Gap
	for i, g := range reduced.Completeness.Coverage {
		if g.Kind == "evidence_omitted_for_size" {
			gap = &reduced.Completeness.Coverage[i]
		}
	}
	if gap == nil || !strings.HasPrefix(gap.Detail, fmt.Sprintf("%d context evidence item(s)", len(omitted))) {
		t.Fatalf("omission gap missing or miscounted: %+v", gap)
	}
	// The notice counts omissions per file (D-4); every omitted file is named.
	for _, o := range omitted {
		if !strings.Contains(gap.Detail, o.Span.File+": ") {
			t.Fatalf("omitted file %s not named in the request: %s", o.Span.File, gap.Detail)
		}
	}
	if !strings.Contains(string(payload), "evidence_omitted_for_size") {
		t.Fatal("omission gap is not in the request")
	}
	a := c.Assess(context.Background(), u)
	if a.Status != "failed" || len(a.EvidenceOmissions) == 0 {
		// The stub refuses the call, so the exchange fails; the omissions are still recorded.
		t.Fatalf("assessment omission record: status=%s omissions=%d", a.Status, len(a.EvidenceOmissions))
	}
}

func TestRequestBudgetFloor(t *testing.T) {
	c := offlineClient(t)
	u := budgetFixture(t)
	withRequestLimit(t, 4096)
	a := c.Assess(context.Background(), u)
	if a.Status != "not_run" || !strings.HasPrefix(a.Reason, evidenceTooLarge+":") || a.FindingStatus != "needs_evidence" || a.Protection != "uncertain" {
		t.Fatalf("floor outcome: %+v", a)
	}
	if !strings.Contains(a.Reason, "Bytes by section: ") || !strings.Contains(a.Reason, "source_excerpts") {
		t.Fatalf("floor reason lacks section sizes: %s", a.Reason)
	}
	trace, _ := c.Preview(u)
	if len(trace.EvidenceOmissions) == 0 || !reflect.DeepEqual(trace.EvidenceOmissions, a.EvidenceOmissions) {
		t.Fatal("trace and assessment omission records differ")
	}
}

// Each way a request can grow, in each family and language, either fits with an
// omission gap or reaches the floor with a reason; none is skipped silently.
func TestRequestBudgetSyntheticShapes(t *testing.T) {
	type family struct{ kind, header, sink string }
	js := map[string]family{
		"sql":        {"sql_query_candidate", `import {Sequelize} from 'sequelize';const db=new Sequelize('sqlite::memory:');`, `db.query('SELECT * FROM x WHERE v = '+v);`},
		"nosql":      {"nosql_query_candidate", `import * as MarsDB from 'marsdb';const users=new MarsDB.Collection('users');`, `users.find({$where:'this.v == '+v});`},
		"command":    {"command_execution_candidate", `import { exec } from 'child_process';`, `exec('ls '+v);`},
		"path":       {"path_traversal_candidate", `import fs from 'fs';`, `fs.readFile('/srv/'+v,()=>{});`},
		"xss":        {"xss_candidate", ``, `res.send('<p>'+v+'</p>');return;`},
		"validation": {"input_validation_candidate", ``, `const size=String(v).length;`},
	}
	py := map[string]family{
		"sql":        {"sql_query_candidate", "import sqlite3\n", "    sqlite3.connect(':memory:').execute('SELECT * FROM x WHERE v = ' + v)\n"},
		"command":    {"command_execution_candidate", "import os\n", "    os.system('ls ' + v)\n"},
		"path":       {"path_traversal_candidate", "", "    open('/srv/' + v).read()\n"},
		"xss":        {"xss_candidate", "", "    return '<p>' + v + '</p>'\n"},
		"validation": {"input_validation_candidate", "", "    size = len(str(v))\n"},
	}
	repeat := func(n int, format string) string {
		var b strings.Builder
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, format, i, i)
		}
		return b.String()
	}
	jsShapes := map[string]func(f family) map[string]string{
		"large handler": func(f family) map[string]string {
			return map[string]string{"server.ts": `import express from 'express';` + f.header + `const app=express();app.post('/x',(req,res)=>{const v=req.query.v;` + repeat(120, "const local%d = %d * 2;") + f.sink + `res.send('ok')});`}
		},
		"many middleware": func(f family) map[string]string {
			return map[string]string{"server.ts": `import express from 'express';` + f.header + `const app=express();` + repeat(40, "app.use((req,res,next)=>{res.setHeader('x-h%d','%d');next()});") + `app.post('/x',(req,res)=>{const v=req.query.v;` + f.sink + `res.send('ok')});`}
		},
		"repeated gaps": func(f family) map[string]string {
			return map[string]string{"server.ts": `import express from 'express';` + f.header + `const app=express();app.post('/x',(req,res)=>{const v=req.query.v;` + repeat(40, "if (req.query.f%d) { res.status(400 + %d) }") + f.sink + `res.send('ok')});`}
		},
		"helper chain": func(f family) map[string]string {
			files := map[string]string{}
			imports := ""
			calls := ""
			for i := 0; i < 40; i++ {
				files[fmt.Sprintf("lib/h%d.ts", i)] = fmt.Sprintf("export function h%d(x){ const parts=String(x).split(','); let n=0; for (const p of parts) { n += p.length * %d; if (n > 100) { n = n %% 7 } } return n }\n", i, i)
				imports += fmt.Sprintf("import { h%d } from './lib/h%d';", i, i)
				calls += fmt.Sprintf("h%d(req.query.o);", i)
			}
			files["server.ts"] = `import express from 'express';` + f.header + imports + `const app=express();app.post('/x',(req,res)=>{const v=req.query.v;` + calls + f.sink + `res.send('ok')});`
			return files
		},
	}
	pyShapes := map[string]func(f family) map[string]string{
		"large handler": func(f family) map[string]string {
			return map[string]string{"app.py": "from flask import Flask, request\n" + f.header + "app = Flask(__name__)\n@app.route('/x')\ndef x():\n    v = request.args.get('v')\n" + repeat(120, "    local%d = %d * 2\n") + f.sink + "    return 'ok'\n"}
		},
		"repeated gaps": func(f family) map[string]string {
			return map[string]string{"app.py": "from flask import Flask, request\n" + f.header + "app = Flask(__name__)\n@app.route('/x')\ndef x():\n    v = request.args.get('v')\n" + repeat(40, "    if request.args.get('f%d'):\n        print(%d)\n") + f.sink + "    return 'ok'\n"}
		},
		"helper chain": func(f family) map[string]string {
			files := map[string]string{}
			body := "from flask import Flask, request\n" + f.header
			calls := ""
			for i := 0; i < 40; i++ {
				files[fmt.Sprintf("h%d.py", i)] = fmt.Sprintf("def h%d(x):\n    n = 0\n    for p in str(x).split(','):\n        n += len(p) * %d\n        if n > 100:\n            n = n %% 7\n    return n\n", i, i)
				body += fmt.Sprintf("from h%d import h%d\n", i, i)
				calls += fmt.Sprintf("    h%d(request.args.get('o'))\n", i)
			}
			files["app.py"] = body + "app = Flask(__name__)\n@app.route('/x')\ndef x():\n    v = request.args.get('v')\n" + calls + f.sink + "    return 'ok'\n"
			return files
		},
	}
	check := func(t *testing.T, files map[string]string, kind string) {
		u, _ := familyFixtureUse(t, files, kind)
		c := offlineClient(t)
		compact, err := c.payloadForm(u, true)
		if err != nil {
			t.Skipf("no request for this shape: %v", err)
		}
		withRequestLimit(t, len(compact)*3/4)
		a := c.Assess(context.Background(), u)
		payload, omitted, _ := c.budgetedPayload(u)
		switch {
		case len(payload) <= requestLimit:
			if len(omitted) == 0 || !strings.Contains(string(payload), "evidence_omitted_for_size") || len(a.EvidenceOmissions) != len(omitted) {
				t.Fatalf("fits without a visible omission record (omitted=%d)", len(omitted))
			}
		case strings.HasPrefix(a.Reason, evidenceTooLarge+":"):
		default:
			t.Fatalf("over the limit without a floor reason: %+v", a)
		}
	}
	for shape, build := range jsShapes {
		for name, f := range js {
			t.Run("js/"+name+"/"+shape, func(t *testing.T) { check(t, build(f), f.kind) })
		}
	}
	for shape, build := range pyShapes {
		for name, f := range py {
			t.Run("python/"+name+"/"+shape, func(t *testing.T) { check(t, build(f), f.kind) })
		}
	}
}

// TestRequestBudgetKeepsTheNames: the line that names what a file leaves out has no
// source text, so no other evidence holds it. It is dropped last, and never as lossless.
// Synthetic.
func TestRequestBudgetKeepsTheNames(t *testing.T) {
	at := func(kind, file string, from, to int, text, model string) analysis.Evidence {
		return analysis.Evidence{Kind: kind, Text: text, ModelText: model, SHA256: file, Span: analysis.Span{File: file, StartByte: from, EndByte: to}}
	}
	big := strings.Repeat("x", 1000)
	use := analysis.CandidateUse{Sink: at("sink", "store.py", 10, 20, "db.execute", ""), Context: []analysis.Evidence{
		at("helper_definition", "a.py", 0, 1000, big, ""), at(parse.SQLTextSourceExcerptKind, "a.py", 500, 500, "", parse.SQLTextNotShown+"digits]"),
		at("helper_definition", "store.py", 3000, 4000, big, "")}}
	kept := func(limit int) (out []string, omitted []analysis.EvidenceOmission) {
		reduced, omitted := budgetUse(use, func(u analysis.CandidateUse) bool { return len(u.Context) <= limit })
		for _, e := range reduced.Context {
			out = append(out, e.Kind+" "+e.Span.File)
		}
		return out, omitted
	}
	if got, omitted := kept(1); !reflect.DeepEqual(got, []string{parse.SQLTextSourceExcerptKind + " a.py"}) {
		t.Errorf("kept %v, left out %+v", got, omitted)
	}
	_, omitted := kept(0)
	if len(omitted) != 3 || omitted[2].Kind != parse.SQLTextSourceExcerptKind || omitted[2].Lossless || omitted[2].Bytes == 0 {
		t.Errorf("left out %+v", omitted)
	}
}

// TestRequestOverTheLimitKeepsTheNames: a request a little over the real limit of 64 KiB
// is cut, still names what each file leaves out, and the cut is not lossless. Synthetic.
func TestRequestOverTheLimitKeepsTheNames(t *testing.T) {
	const unused = "\ndef unused():\n    pass\n\n"
	c := offlineClient(t)
	build := func(size int) (analysis.CandidateUse, string) {
		big := "    '" + strings.Repeat("x", size) + "'\n"
		use, _ := familyFixtureUse(t, map[string]string{
			"app.py":   "from flask import Flask, request\nfrom one import first\nfrom check import check\napp = Flask(__name__)\n\n@app.before_request\ndef hook():\n    print('a hook that the budget can leave out')\n" + unused + "@app.get('/x')\ndef entry():\n    check(request.args.get('n'))\n    first(request.args.get('n'))\n    return 'ok'\n",
			"check.py": unused + "def check(value):\n" + big + "    return len(value)\n" + unused,
			"one.py":   "import sqlite3\ndb = sqlite3.connect('items.db')\n" + unused + "def first(value):\n" + big + "    db.execute(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n",
		}, "sql_query_candidate")
		full, err := c.payloadForm(use, true)
		if err != nil {
			t.Fatal(err)
		}
		return use, string(full)
	}
	_, full := build(25000)
	use, full := build(25000 + (requestLimit-len(full))/2 + 10) // each byte is in two files
	if len(full) <= requestLimit {
		t.Fatalf("a request of %d bytes is not over the limit", len(full))
	}
	sent, omitted, err := c.budgetedPayload(use)
	if err != nil || len(sent) > requestLimit || len(omitted) == 0 {
		t.Fatalf("%d bytes, %d left out: %v", len(sent), len(omitted), err)
	}
	if got, want := strings.Count(string(sent), parse.SQLTextNotShown), strings.Count(full, parse.SQLTextNotShown); got != want {
		t.Errorf("%d of %d lines of names; left out %+v", got, want, omitted)
	}
	for _, o := range omitted {
		if o.Lossless {
			t.Errorf("lossless: %+v", o)
		}
	}
}

// pathFiles is an application whose operation is n helper files away. Each helper file has
// load bytes of markup that runs when it is loaded and a function of size bytes on the path.
func pathFiles(n, load, size int, line string) map[string]string {
	files := map[string]string{"app.js": "const express = require('express')\nconst { f1 } = require('./f1')\nconst app = express()\napp.get('/x', (req, res) => {\n  f1(req.query.id)\n  res.end()\n})\n"}
	for i := 1; i <= n; i++ {
		head, call := fmt.Sprintf("const { f%d } = require('./f%d')\n", i+1, i+1), fmt.Sprintf("  f%d(v)\n", i+1)
		if i == n {
			head, call = "const { createPool } = require('mysql')\nconst db = createPool({ host: 'localhost' })\n", "  db.query('SELECT * FROM items WHERE id = ' + v)\n"
		}
		files[fmt.Sprintf("f%d.js", i)] = head + "const page = require('./page')\n" + strings.Repeat(line, load/len(line)) +
			fmt.Sprintf("function f%d(v) {\n", i) + strings.Repeat("  "+line, size/(len(line)+2)) + call + fmt.Sprintf("}\nmodule.exports = { f%d }\n", i)
	}
	return files
}

// TestRequestWithLargeFunctionsOnThePath: functions on the path that are evidence count for
// the limits of the source, so large ones do not make a record too large to send, and a
// check in the helper file stays. When the evidence alone is too large the record is not
// judged, and says why. Synthetic.
func TestRequestWithLargeFunctionsOnThePath(t *testing.T) {
	const markup = "page.add('<li><a href=\"/x\">one</a></li><li><b>two</b></li>')\n"
	const plain = "page.add('a line that runs when this file is loaded, and no more')\n"
	const body = "/^[0-9]+$/.test(v)"
	checked := pathFiles(2, 15000, 3000, markup)
	checked["f1.js"] = strings.Replace(checked["f1.js"], "function f1(v) {\n", "function clean(v) { return "+body+" }\nfunction f1(v) {\n  if (!clean(v)) { return }\n", 1)
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  []string // nil: not judged
	}{
		{"two files with markup", pathFiles(2, 15000, 3000, markup), []string{"function f1(v)", "function f2(v)"}},
		{"a check in the first of them", checked, []string{"function f1(v)", "function f2(v)", body}},
		{"three files", pathFiles(3, 14000, 11000, plain), []string{"function f1(v)", "function f2(v)", "function f3(v)"}},
		{"the evidence is too large", pathFiles(2, 100, 40000, plain), nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			use, _ := familyFixtureUse(t, tt.files, "sql_query_candidate")
			c := offlineClient(t)
			full, _ := c.payloadForm(use, true)
			sent, omitted, err := c.budgetedPayload(use)
			t.Logf("BUDGET %s: %d bytes, sent %d, left out %d", tt.name, len(full), len(sent), len(omitted))
			if a := c.Assess(context.Background(), use); strings.HasPrefix(a.Reason, evidenceTooLarge+":") != (tt.want == nil) {
				t.Fatalf("status %s: %.200s", a.Status, a.Reason)
			}
			if tt.want == nil {
				return
			}
			if err != nil || len(sent) > requestLimit {
				t.Fatalf("%d bytes: %v", len(sent), err)
			}
			for _, text := range tt.want {
				if !strings.Contains(string(sent), text) {
					t.Errorf("not sent: %s; left out %+v", text, omitted)
				}
			}
		})
	}
}

// TestRequestBudgetLosesAContainedCheck pins a known limit of the budget: it leaves out
// evidence that an excerpt holds, as lossless, and can then leave out that excerpt too. The
// check is gone and the record says that nothing was lost by it. Synthetic.
func TestRequestBudgetLosesAContainedCheck(t *testing.T) {
	const markup = "page.add('<li><a href=\"/x\">one</a></li><li><b>two</b></li>')\n"
	const body = "/^[0-9]+$/.test(v)"
	files := pathFiles(2, 3000, 8000, markup)
	files["check.js"] = "const page = require('./page')\nfunction clean(v) { return " + body + " }\n" + strings.Repeat(markup, 170) + "module.exports = { clean }\n"
	files["f1.js"] = "const { clean } = require('./check')\n" + strings.Replace(files["f1.js"], "function f1(v) {\n", "function f1(v) {\n  if (!clean(v)) { return }\n", 1)
	use, _ := familyFixtureUse(t, files, "sql_query_candidate")
	c := offlineClient(t)
	full, _ := c.payloadForm(use, true)
	sent, omitted, err := c.budgetedPayload(use)
	if err != nil || len(full) <= requestLimit || len(sent) > requestLimit || !strings.Contains(string(full), body) {
		t.Fatalf("%d bytes, sent %d: %v", len(full), len(sent), err)
	}
	lossless := slices.ContainsFunc(omitted, func(o analysis.EvidenceOmission) bool {
		return o.Kind == "helper_definition" && o.Span.File == "check.js" && o.Lossless
	})
	if strings.Contains(string(sent), body) || !lossless {
		t.Errorf("the known limit is gone; say so in the specification: %+v", omitted)
	}
}

// TestRequestBudgetKnownLimitDropsACheckBeforeAnExcerpt pins a known limit of the budget
// above 64 KiB: it leaves out a small check of a helper file before a large excerpt of code
// that has nothing to do with the record. The record lists the check as a loss, but the
// request neither shows nor names it. Synthetic.
func TestRequestBudgetKnownLimitDropsACheckBeforeAnExcerpt(t *testing.T) {
	const markup = "page.add('<li><a href=\"/x\">one</a></li><li><b>two</b></li>')\n"
	files := pathFiles(3, 15500, 1000, markup)
	files["f2.js"] = pathFiles(3, 15500, 6000, markup)["f2.js"]
	for i := 1; i <= 3; i++ {
		name, head := fmt.Sprintf("f%d.js", i), fmt.Sprintf("function f%d(v) {\n", i)
		files[name] = strings.Replace(files[name], head, fmt.Sprintf("function clean%d(v) { return /^[0-9]{%d}$/.test(v) }\n%s  if (!clean%d(v)) { return }\n", i, i, head, i), 1)
	}
	use, _ := familyFixtureUse(t, files, "sql_query_candidate")
	c := offlineClient(t)
	full, _ := c.payloadForm(use, true)
	sent, omitted, err := c.budgetedPayload(use)
	t.Logf("BUDGET %d bytes, sent %d, left out %d", len(full), len(sent), len(omitted))
	if err != nil || len(full) <= requestLimit || len(sent) > requestLimit || !strings.Contains(string(full), "{2}$/.test(v)") {
		t.Fatalf("%d bytes, sent %d: %v", len(full), len(sent), err)
	}
	check := slices.IndexFunc(omitted, func(o analysis.EvidenceOmission) bool {
		return o.Kind == "helper_definition" && o.Span.File == "f2.js" && !o.Lossless
	})
	if strings.Contains(string(sent), "{2}$/.test(v)") || check < 0 || !slices.ContainsFunc(omitted[check+1:], func(o analysis.EvidenceOmission) bool {
		return o.Kind == parse.SQLTextSourceExcerptKind && o.Bytes > 10000
	}) {
		t.Errorf("the known limit is gone; say so in the specification: %+v", omitted)
	}
	for _, line := range strings.Split(string(sent), parse.SQLTextNotShown)[1:] {
		if names, _, _ := strings.Cut(line, "]"); strings.Contains(names, "clean2") {
			t.Errorf("the request names the check now; say so in the specification: %s", names)
		}
	}
}

// TestOmissionGapCountsSourceOnly: a line of names that is left out is an item, but its
// bytes are no source bytes.
func TestOmissionGapCountsSourceOnly(t *testing.T) {
	names := analysis.EvidenceOmission{Kind: parse.SQLTextSourceExcerptKind, Bytes: 700, Span: analysis.Span{File: "a.js", StartLine: 9, EndLine: 9, StartByte: 90, EndByte: 90}}
	code := analysis.EvidenceOmission{Kind: parse.SQLTextSourceExcerptKind, Bytes: 40, Span: analysis.Span{File: "a.js", StartLine: 1, EndLine: 2, EndByte: 40}}
	if g := omissionGap(analysis.Span{}, []analysis.EvidenceOmission{code, names}); !strings.Contains(g.Detail, "2 context evidence item(s)") || !strings.Contains(g.Detail, "remove 40 source bytes") {
		t.Errorf("%s", g.Detail)
	}
}
