package langjs

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// recordsOf names the entry of each record of a kind, with the limits that say why it was
// read: work_limit and function_origin_unread.
func recordsOf(r *analysis.AnalysisReport, kind string) string {
	names := map[string]string{}
	for _, e := range r.Entries {
		names[e.ID] = e.Name
	}
	var out []string
	for _, u := range r.Uses {
		if u.Kind != kind {
			continue
		}
		name := names[u.EntryID]
		if gapKind(u.Gaps, "work_limit") {
			name += " +work_limit"
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}

// TestFunctionRootRecordedCall: a call that a route records stays a starting point. A
// job that reaches it gets its own record: the route's record does not stand for it.
func TestFunctionRootRecordedCall(t *testing.T) {
	r := scanAll(t, map[string]string{
		"lib.js":    "const { exec } = require('child_process');\nfunction run(cmd) { exec('ls ' + cmd); }\nmodule.exports = { run };\n",
		"app.js":    "const express = require('express');\nconst { run } = require('./lib');\nconst app = express();\napp.get('/a', (req, res) => { run(req.query.d); res.send('ok'); });\napp.listen(3000);\n",
		"worker.js": "const { Worker } = require('jobs');\nconst { run } = require('./lib');\nnew Worker('jobs', async (job) => { run(job.data.dir); });\n",
	})
	if got := commandRecords(r); got != "GET /a, function (no name) (worker.js:3)" {
		t.Errorf("records %q, want the route and the worker", got)
	}
}

// TestFunctionRootRecordCap: each function that reaches a call has its own record, up to
// four; a gap counts the others. A function whose value takes the way through the
// parameter of another one, with the same steps after it, is covered by that one.
func TestFunctionRootRecordCap(t *testing.T) {
	src := "const { exec } = require('child_process');\nconst { on } = require('bus');\nfunction clean(dir) { exec('rm -rf ' + dir); }\n"
	for _, name := range []string{"a", "b", "c", "d", "e", "f"} {
		src += fmt.Sprintf("on('%s', (job) => clean(job.data.%s));\n", name, name)
	}
	r := scanAll(t, map[string]string{"jobs.js": src})
	if got := strings.Count(commandRecords(r), "function"); got != 4 {
		t.Errorf("records %q, want 4", commandRecords(r))
	}
	if !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool {
		return g.Kind == "work_limit" && strings.HasPrefix(g.Detail, "2 more functions")
	}) {
		t.Errorf("no gap that counts the 2 functions left out: %v", r.Gaps)
	}
	// The values of outer pass through the parameter of inner, with the same steps after
	// it: the record of outer carries those of inner too.
	r = scanAll(t, map[string]string{"a.js": runHeader + "export function inner(d) { exec('ls ' + d); }\nexport function outer(d) { inner(d); }\n"})
	if got := commandRecords(r); got != "function outer (a.js:3)" {
		t.Errorf("records %q, want only the one of outer", got)
	}
}

// TestFunctionRootLanguageCallback: a function of the project that the language calls,
// handed over by its name, is read as a call of the function around the hand-over.
func TestFunctionRootLanguageCallback(t *testing.T) {
	src := "const { exec } = require('child_process');\nconst fs = require('fs');\n" +
		"function handle(item) { exec('rm ' + item.path); }\nfunction later(p) { fs.readFileSync(p); }\nfunction done(r) { exec('echo ' + r.name); }\n" +
		"function tick(v) { exec('kill ' + v); }\n" +
		"module.exports.job = function job(data) {\n  data.items.forEach(handle);\n  setTimeout(later, 10, data.file);\n  data.pending.then(done);\n" +
		"  process.nextTick(tick, data.pid);\n};\n" +
		"handle({ path: 'tmp' });\n" // another caller passes fixed text
	r := scanAll(t, map[string]string{"jobs.js": src})
	if got := commandRecords(r); got != "function job (jobs.js:7), function job (jobs.js:7), function job (jobs.js:7)" {
		t.Errorf("command records %q, want handle, done and tick under job", got)
	}
	if got := recordsOf(r, "path_traversal_candidate"); got != "function job (jobs.js:7)" {
		t.Errorf("path records %q, want later under job", got)
	}
}

// TestFunctionRootUnreadWay: a call that a root or an entry leads to, but whose way was
// not read, is recorded in its own function with work_limit.
func TestFunctionRootUnreadWay(t *testing.T) {
	chain := runHeader + "function f0(x) { exec('ls ' + x); }\n"
	for i := 1; i < 12; i++ {
		chain += fmt.Sprintf("function f%d(x) { f%d(x); }\n", i, i-1)
	}
	chain += "process.on('message', (m) => f11(m.cmd));\n"
	many := runHeader + "function run(x) { exec('ls ' + x); }\n"
	for i := range 40 {
		many += fmt.Sprintf("function c%d(v) { run(v); }\n", i)
	}
	for i := range 39 {
		many += fmt.Sprintf("c%d('fixed%d');\n", i, i)
	}
	many += "process.on('message', (m) => c39(m.cmd));\n"
	for _, tt := range []struct{ name, source, want string }{
		{"a way longer than the limit", chain, "function f0 (a.js:2) +work_limit"},
		{"more callers than the limit", many, "function run (a.js:2) +work_limit"},
		{"call and apply", runHeader + "function run(x) { exec('ls ' + x); }\nfunction go(y) { exec('cat ' + y); }\nprocess.on('message', (m) => { run.call(null, m.cmd); });\nprocess.on('exit', (m) => { go.apply(null, [m.cmd]); });\n",
			"function go (a.js:3) +work_limit, function run (a.js:2) +work_limit"},
		{"a helper that is read gives no limit", runHeader + "function run(x) { exec('ls ' + x); }\nprocess.on('message', (m) => { run(m.cmd); });\n", "function (no name) (a.js:3)"},
		{"fixed text gives nothing", runHeader + "function run(x) { exec('ls ' + x); }\nprocess.on('message', () => { run('x'); });\n", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := recordsOf(scanAll(t, map[string]string{"a.js": tt.source}), "command_execution_candidate"); got != tt.want {
				t.Errorf("records %q, want %q", got, tt.want)
			}
		})
	}
}

// TestFunctionRootAllKinds: every kind but a field without a check and a log without a
// sensitive value, as in Python. The second parameter can be the response, as in a route
// known by its shape.
func TestFunctionRootAllKinds(t *testing.T) {
	r := scanAll(t, map[string]string{"app.js": "function page(req, res) { res.send('<p>' + req.query.q + '</p>'); }\nfunction go(req, res) { res.redirect(req.query.next); }\nmodule.exports = { page, go };\n"})
	if got := recordsOf(r, "xss_candidate"); got != "function page (app.js:1)" {
		t.Errorf("XSS records %q, want page", got)
	}
	if got := recordsOf(r, "open_redirect_candidate"); got != "function go (app.js:2)" {
		t.Errorf("redirect records %q, want go", got)
	}
}

// TestFunctionRootLimitsInEachRecord: each record of a function entry has the limits of the
// entry in its own gaps, also a SQL text record, whose family judges them apart. A method
// found by its name only has a limit of its own.
func TestFunctionRootLimitsInEachRecord(t *testing.T) {
	r := scanAll(t, map[string]string{"q.js": "const { Pool } = require('pg');\nconst pool = new Pool();\n" +
		"module.exports = { one: (args) => pool.query(\"SELECT * FROM u WHERE id = '\" + args.id + \"'\"), two: (args) => pool.query('SELECT * FROM u WHERE id = $1', [args.id]) };\n"})
	n := 0
	for _, u := range r.Uses {
		if u.Kind == "sql_query_candidate" {
			n++
			if !gapKind(u.Gaps, analysis.FunctionOriginGap) {
				t.Errorf("%s has no %s in its gaps: %s", u.Sink.Text, analysis.FunctionOriginGap, gapKinds(u.Gaps))
			}
		}
	}
	if n != 2 {
		t.Errorf("%d SQL records, want 2", n)
	}
	r = scanAll(t, map[string]string{
		"files.js": runHeader + "class Files { list(d) { exec('ls ' + d); } }\nmodule.exports = new Files();\n",
		"job.js":   "const files = require('./files');\nexport function job(d) { files.list(d); }\n",
	})
	if got := commandRecords(r); got != "function job (job.js:2)" {
		t.Errorf("records %q, want job", got)
	}
	for _, u := range r.Uses {
		if u.Kind == "command_execution_candidate" && (!byName(u) || gapKind(u.Gaps, analysis.FunctionOriginGap) && slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool {
			return strings.Contains(g.Detail, "name of the method") && g.Kind != "callee_by_name"
		})) {
			t.Errorf("record through a method found by its name: gaps %s, want callee_by_name", gapKinds(u.Gaps))
		}
	}
}

// byName reports a record through a method that was found by its name only. A family can
// judge the limit apart, as SQL text does.
func byName(u analysis.CandidateUse) bool {
	gaps := u.Gaps
	if c := u.Completeness; c != nil {
		gaps = slices.Concat(gaps, c.Blockers, c.Judged, c.Coverage)
	}
	return gapKind(gaps, "callee_by_name")
}
