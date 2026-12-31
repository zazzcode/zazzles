package judge

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// sentEvidenceForProperty returns the non-empty evidence items that the
// request builder for use actually includes in the serialized request.
func sentEvidenceForProperty(t *testing.T, use analysis.CandidateUse) []analysis.Evidence {
	t.Helper()
	if sqlTextOperation(use) {
		kept, err := sqlTextSource(use)
		if err != nil {
			t.Fatalf("sqlTextSource failed on reduced use: %v", err)
		}
		return append([]analysis.Evidence{use.Sink}, kept...)
	}
	if documentOperation(use) {
		var out []analysis.Evidence
		out = append(out, use.Sink)
		if use.Completeness != nil {
			if binding := use.Completeness.Evidence["sink_binding"]; len(binding) > 0 {
				out = append(out, binding[:len(binding)-1]...)
			}
		}
		for _, e := range use.Context {
			if documentSourceKinds[e.Kind] {
				out = append(out, e)
			}
		}
		return out
	}
	out := append([]analysis.Evidence{use.Sink}, use.Context...)
	if use.Completeness != nil {
		for _, items := range use.Completeness.Evidence {
			out = append(out, items...)
		}
	}
	for _, d := range use.Dependencies {
		out = append(out, d.Source)
		out = append(out, d.Transfers...)
	}
	for _, e := range use.ControlEdges {
		out = append(out, e.From, e.To)
	}
	return out
}

// assertLosslessOmissionsContained checks that every omission marked Lossless
// is genuinely contained inside a non-empty evidence item still held by the
// reduced request, and that lossless omissions precede lossy ones.
func assertLosslessOmissionsContained(t *testing.T, orig, reduced analysis.CandidateUse, omitted []analysis.EvidenceOmission) {
	t.Helper()
	hashes := map[analysis.Span]string{}
	recordHash := func(e analysis.Evidence) {
		if e.SHA256 != "" {
			hashes[e.Span] = e.SHA256
		}
	}
	recordHash(orig.Sink)
	for _, e := range orig.Context {
		recordHash(e)
	}
	if orig.Completeness != nil {
		for _, items := range orig.Completeness.Evidence {
			for _, e := range items {
				recordHash(e)
			}
		}
	}
	sent := sentEvidenceForProperty(t, reduced)
	seenLossy := false
	for _, o := range omitted {
		if !o.Lossless {
			seenLossy = true
			continue
		}
		if seenLossy {
			t.Errorf("lossless omission %s %s:%d-%d appeared after a lossy omission", o.Kind, o.Span.File, o.Span.StartByte, o.Span.EndByte)
		}
		wantHash := hashes[o.Span]
		held := false
		for _, h := range sent {
			if h.Text == "" || h.SHA256 != wantHash {
				continue
			}
			hk := keyOf(h)
			ok := spanKey{o.Span.File, wantHash, o.Span.StartByte, o.Span.EndByte}
			if hk != ok && contains(hk, o.Span) {
				held = true
				break
			}
		}
		if !held {
			t.Errorf("omission %s (%s:%d-%d, %d bytes) recorded Lossless: true but no kept item in the request contains it",
				o.Kind, o.Span.File, o.Span.StartByte, o.Span.EndByte, o.Bytes)
		}
	}
}

func TestRequestBudgetLosslessOmissionsStayContained(t *testing.T) {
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

	c, err := New("openai", "fixture-model", "key")
	if err != nil {
		t.Fatal(err)
	}
	checkUse := func(t *testing.T, u analysis.CandidateUse, limit int) {
		t.Helper()
		withRequestLimit(t, limit)
		reduced, omitted := budgetUse(u, func(r analysis.CandidateUse) bool {
			p, err := c.payloadForm(r, true)
			return err == nil && len(p) <= requestLimit
		})
		sent, err := c.payloadForm(reduced, true)
		if err != nil {
			t.Fatal(err)
		}
		losslessCount, lossyCount, lossyBytes := 0, 0, 0
		for _, o := range omitted {
			if o.Lossless {
				losslessCount++
			} else {
				lossyCount++
				if o.Span.EndByte > o.Span.StartByte {
					lossyBytes += o.Bytes
				}
			}
		}
		t.Logf("SHAPE sent=%d limit=%d omitted=%d lossless=%d lossy=%d lossy_bytes=%d fits=%v",
			len(sent), requestLimit, len(omitted), losslessCount, lossyCount, lossyBytes, len(sent) <= requestLimit)
		assertLosslessOmissionsContained(t, u, reduced, omitted)
	}
	checkFiles := func(t *testing.T, files map[string]string, kind string) {
		u, _ := familyFixtureUse(t, files, kind)
		compact, err := c.payloadForm(u, true)
		if err != nil {
			t.Skipf("no request for this shape: %v", err)
		}
		checkUse(t, u, len(compact)*3/4)
	}

	for shape, build := range jsShapes {
		for name, f := range js {
			t.Run("js/"+name+"/"+shape, func(t *testing.T) { checkFiles(t, build(f), f.kind) })
		}
	}
	for shape, build := range pyShapes {
		for name, f := range py {
			t.Run("python/"+name+"/"+shape, func(t *testing.T) { checkFiles(t, build(f), f.kind) })
		}
	}
	t.Run("nosql/budget_fixture", func(t *testing.T) {
		u := budgetFixture(t)
		compact, err := c.payloadForm(u, true)
		if err != nil {
			t.Fatal(err)
		}
		checkUse(t, u, len(compact)-200)
	})
	t.Run("sql_text/contained_check", func(t *testing.T) {
		const markup = "page.add('<li><a href=\"/x\">one</a></li><li><b>two</b></li>')\n"
		const body = "/^[0-9]+$/.test(v)"
		files := pathFiles(2, 3000, 8000, markup)
		files["check.js"] = "const page = require('./page')\nfunction clean(v) { return " + body + " }\n" + strings.Repeat(markup, 170) + "module.exports = { clean }\n"
		files["f1.js"] = "const { clean } = require('./check')\n" + strings.Replace(files["f1.js"], "function f1(v) {\n", "function f1(v) {\n  if (!clean(v)) { return }\n", 1)
		u, _ := familyFixtureUse(t, files, "sql_query_candidate")
		checkUse(t, u, requestLimit)
	})
	t.Run("sql_text/three_files", func(t *testing.T) {
		const markup = "page.add('<li><a href=\"/x\">one</a></li><li><b>two</b></li>')\n"
		files := pathFiles(3, 15500, 1000, markup)
		files["f2.js"] = pathFiles(3, 15500, 6000, markup)["f2.js"]
		for i := 1; i <= 3; i++ {
			name, head := fmt.Sprintf("f%d.js", i), fmt.Sprintf("function f%d(v) {\n", i)
			files[name] = strings.Replace(files[name], head, fmt.Sprintf("function clean%d(v) { return /^[0-9]{%d}$/.test(v) }\n%s  if (!clean%d(v)) { return }\n", i, i, head, i), 1)
		}
		u, _ := familyFixtureUse(t, files, "sql_query_candidate")
		checkUse(t, u, requestLimit)
	})
}

// TestRequestBudgetRestoresContainedItemsOnHolderDrop exercises nested containment
// (A ⊂ B ⊂ C), re-queuing restored items as lossy when the request still does not
// fit, and preserving Lossless: true when an un-sheddable holder remains.
func TestRequestBudgetRestoresContainedItemsOnHolderDrop(t *testing.T) {
	ev := func(kind, file string, from, to int) analysis.Evidence {
		return analysis.Evidence{
			Kind:   kind,
			Text:   strings.Repeat("x", to-from),
			SHA256: file,
			Span:   analysis.Span{File: file, StartByte: from, EndByte: to, StartLine: 1, EndLine: 1},
		}
	}
	totalBytes := func(u analysis.CandidateUse) int {
		n := 0
		for _, e := range u.Context {
			n += len(e.Text)
		}
		return n
	}

	t.Run("nested chain restores outer first and re-sheds as lossy", func(t *testing.T) {
		// A (50B) ⊂ B (300B) ⊂ C (1000B), all sheddable in helper.js.
		a := ev("helper_definition", "helper.js", 100, 150)
		b := ev("helper_definition", "helper.js", 50, 350)
		c := ev(parse.SQLTextSourceExcerptKind, "helper.js", 0, 1000)
		use := analysis.CandidateUse{
			Sink:    ev("sink", "store.js", 10, 20),
			Context: []analysis.Evidence{a, b, c},
		}

		// Limit 1020: dropping B (300B, lossless) leaves A+C (1050); dropping A (50B,
		// lossless) leaves C (1000) <= 1020. Both A and B stay Lossless: true because C stays kept.
		reduced, omitted := budgetUse(use, func(u analysis.CandidateUse) bool { return totalBytes(u) <= 1020 })
		assertLosslessOmissionsContained(t, use, reduced, omitted)
		if len(reduced.Context) != 1 || reduced.Context[0].Span != c.Span {
			t.Fatalf("limit 1020: kept %+v, want only C", reduced.Context)
		}
		if len(omitted) != 2 || !omitted[0].Lossless || !omitted[1].Lossless {
			t.Fatalf("limit 1020: expected 2 lossless omissions, got %+v", omitted)
		}

		// Limit 400: C (1000) must be dropped. Dropping C restores B (300B); A stays
		// dropped as Lossless: true because restored B still holds A! Total bytes = 300 <= 400.
		reduced, omitted = budgetUse(use, func(u analysis.CandidateUse) bool { return totalBytes(u) <= 400 })
		assertLosslessOmissionsContained(t, use, reduced, omitted)
		if len(reduced.Context) != 1 || reduced.Context[0].Span != b.Span {
			t.Fatalf("limit 400: kept %+v, want B restored", reduced.Context)
		}
		if len(omitted) != 2 || !omitted[0].Lossless || omitted[0].Span != a.Span || omitted[1].Lossless || omitted[1].Span != c.Span {
			t.Fatalf("limit 400: expected [A lossless, C lossy], got %+v", omitted)
		}

		// Limit 100: B (300) must also be dropped. Dropping B restores A (50B) <= 100!
		// Neither B nor C is lossless; A is kept.
		reduced, omitted = budgetUse(use, func(u analysis.CandidateUse) bool { return totalBytes(u) <= 100 })
		assertLosslessOmissionsContained(t, use, reduced, omitted)
		if len(reduced.Context) != 1 || reduced.Context[0].Span != a.Span {
			t.Fatalf("limit 100: kept %+v, want A restored", reduced.Context)
		}
		if len(omitted) != 2 || omitted[0].Lossless || omitted[1].Lossless {
			t.Fatalf("limit 100: expected [C lossy, B lossy], got %+v", omitted)
		}

		// Limit 0: even A must be shed as Lossless: false so the floor is reached cleanly.
		reduced, omitted = budgetUse(use, func(u analysis.CandidateUse) bool { return totalBytes(u) <= 0 })
		assertLosslessOmissionsContained(t, use, reduced, omitted)
		if len(reduced.Context) != 0 {
			t.Fatalf("limit 0: expected empty context, got %+v", reduced.Context)
		}
		if len(omitted) != 3 || omitted[0].Lossless || omitted[1].Lossless || omitted[2].Lossless {
			t.Fatalf("limit 0: expected 3 lossy omissions, got %+v", omitted)
		}
	})

	t.Run("permanent holder keeps inner item lossless when sheddable outer drops", func(t *testing.T) {
		// Sink is at store.js:100-120. P (store.js:80-200) holds Sink (so P is onPath / permanent).
		// A (store.js:130-160) is inside both P and sheddable C (store.js:0-500).
		// Actually C also contains Sink so C would be onPath; put P on Dependency.Source instead.
		dep := ev("input_source", "helper.js", 90, 100)
		perm := ev("handler", "helper.js", 80, 200) // onPath because it contains dep
		inner := ev("helper_definition", "helper.js", 120, 160)
		use := analysis.CandidateUse{
			Sink:         ev("sink", "store.js", 10, 20),
			Dependencies: []analysis.Dependency{{Source: dep}},
			Context:      []analysis.Evidence{perm, inner},
		}
		reduced, omitted := budgetUse(use, func(u analysis.CandidateUse) bool { return totalBytes(u) <= 130 })
		assertLosslessOmissionsContained(t, use, reduced, omitted)
		if len(reduced.Context) != 1 || reduced.Context[0].Span != perm.Span {
			t.Fatalf("kept %+v, want permanent holder", reduced.Context)
		}
		if len(omitted) != 1 || !omitted[0].Lossless || omitted[0].Span != inner.Span {
			t.Fatalf("expected inner omitted losslessly, got %+v", omitted)
		}
	})
}

// TestRequestBudgetShedsSourceExcerptsBeforeTargetedEvidence verifies that broad
// source_excerpt context in any file (including the sink's file) is shed before
// targeted evidence such as helper_definition in another file, while the
// noSource names line remains last.
func TestRequestBudgetShedsSourceExcerptsBeforeTargetedEvidence(t *testing.T) {
	ev := func(kind, file string, from, to int, model string) analysis.Evidence {
		text := ""
		if model == "" {
			text = strings.Repeat("x", to-from)
		}
		return analysis.Evidence{
			Kind:      kind,
			Text:      text,
			ModelText: model,
			SHA256:    file,
			Span:      analysis.Span{File: file, StartByte: from, EndByte: to, StartLine: 1, EndLine: 1},
		}
	}
	otherExcerpt := ev(parse.SQLTextSourceExcerptKind, "f1.js", 0, 5000, "")
	sameExcerpt := ev(parse.SQLTextSourceExcerptKind, "f3.js", 2000, 7000, "")
	otherHelper := ev("helper_definition", "f2.js", 0, 60, "")
	sameHelper := ev("helper_definition", "f3.js", 500, 560, "")
	namesLine := ev(parse.SQLTextSourceExcerptKind, "f1.js", 500, 500, parse.SQLTextNotShown+"unused]")
	use := analysis.CandidateUse{
		Sink:    ev("sink", "f3.js", 10, 20, ""),
		Context: []analysis.Evidence{otherHelper, sameHelper, sameExcerpt, otherExcerpt, namesLine},
	}

	_, omitted := budgetUse(use, func(u analysis.CandidateUse) bool { return len(u.Context) == 0 })
	var got []string
	for _, o := range omitted {
		label := o.Kind + "@" + o.Span.File
		if o.Span.StartByte == o.Span.EndByte {
			label = "names@" + o.Span.File
		}
		got = append(got, label)
	}
	want := []string{
		parse.SQLTextSourceExcerptKind + "@f1.js",
		parse.SQLTextSourceExcerptKind + "@f3.js",
		"helper_definition@f2.js",
		"helper_definition@f3.js",
		"names@f1.js",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("shedding order = %v, want %v", got, want)
	}
}

// TestRequestBudgetDocumentOperationHolders verifies that for a MongoDB
// document-operation record, only evidence actually sent by documentPayload
// (use.Sink, sink_binding[:len-1], and documentSourceKinds context items) can
// act as a lossless holder.
func TestRequestBudgetDocumentOperationHolders(t *testing.T) {
	ev := func(kind, file string, from, to int) analysis.Evidence {
		return analysis.Evidence{
			Kind:   kind,
			Text:   strings.Repeat("x", to-from),
			SHA256: file,
			Span:   analysis.Span{File: file, StartByte: from, EndByte: to, StartLine: 1, EndLine: 1},
		}
	}
	unsentKind := ev("middleware_summary", "mw.js", 0, 400)        // not in documentSourceKinds
	insideUnsent := ev("helper_definition", "mw.js", 50, 120)      // inside unsentKind only -> NOT lossless
	trailingBinding := ev("sink_binding", "bind.js", 0, 300)       // binding[len-1], omitted from receiver_path -> NOT a holder
	insideTrailing := ev("helper_definition", "bind.js", 20, 90)   // inside trailingBinding only -> NOT lossless
	keptHandler := ev("handler", "route.js", 0, 500)               // in documentSourceKinds and onPath via dep
	insideHandler := ev("helper_definition", "route.js", 100, 180) // inside keptHandler -> lossless
	dep := ev("input_source", "route.js", 10, 20)

	use := analysis.CandidateUse{
		Kind:         "nosql_query_candidate",
		APIModel:     &analysis.APIModel{ID: analysispacks.MongoDBDocumentContract},
		Sink:         ev("sink", "store.js", 10, 20),
		Dependencies: []analysis.Dependency{{Source: dep}},
		Completeness: &analysis.Completeness{
			Required: []string{"sink_binding"},
			Evidence: map[string][]analysis.Evidence{
				"sink_binding": {ev("sink_binding", "db.js", 0, 40), trailingBinding},
			},
		},
		Context: []analysis.Evidence{unsentKind, insideUnsent, insideTrailing, keptHandler, insideHandler},
	}

	reduced, omitted := budgetUse(use, func(u analysis.CandidateUse) bool { return len(u.Context) <= 1 })
	assertLosslessOmissionsContained(t, use, reduced, omitted)

	bySpan := map[analysis.Span]analysis.EvidenceOmission{}
	for _, o := range omitted {
		bySpan[o.Span] = o
	}
	if o, ok := bySpan[insideHandler.Span]; !ok || !o.Lossless {
		t.Fatalf("insideHandler should be omitted losslessly (held by kept handler), got %+v", omitted)
	}
	if o, ok := bySpan[insideUnsent.Span]; !ok || o.Lossless {
		t.Fatalf("insideUnsent must not be recorded lossless (unsent kind is not in documentSourceKinds), got %+v", omitted)
	}
	if o, ok := bySpan[insideTrailing.Span]; !ok || o.Lossless {
		t.Fatalf("insideTrailing must not be recorded lossless (trailing sink_binding is not sent in receiver_path), got %+v", omitted)
	}
}
