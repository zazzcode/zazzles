package langjs

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestFunctionRootHelperBelowCallback: a dangerous call in a helper below a function that
// the language calls is read from that function, one or two helpers down. Its record shows
// the statement that hands the callback, so the model can tell a stream from a fixed list
// (review 6 of pull request 284).
func TestFunctionRootHelperBelowCallback(t *testing.T) {
	head := "const { exec } = require('child_process');\nconst stream = require('kafka-streams').getKStream('t');\n"
	for _, tt := range []struct{ name, src, want string }{
		{"one helper", head + "function run(c) { exec('q2 ' + c); }\nstream.forEach((msg) => run(msg.value));\n", "function (no name) (a.js:4)"},
		{"two helpers", head + "function deep(v) { exec('q14 ' + v); }\nfunction mid(v) { deep(v); }\nstream.forEach((msg) => mid(msg.value));\n", "function (no name) (a.js:5)"},
		{"a fixed list", head + "function run(c) { exec('q2 ' + c); }\n[1, 2].map((n) => {\n  return run(n);\n});\n", "function (no name) (a.js:4)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := scanAll(t, map[string]string{"a.js": tt.src})
			if got := recordsOf(r, "command_execution_candidate"); got != tt.want {
				t.Fatalf("records %q, want %q", got, tt.want)
			}
			u := commandUses(r)[0]
			hands := "stream.forEach("
			if tt.name == "a fixed list" {
				hands = "[1, 2].map("
			}
			if !gapKind(u.Gaps, "function_origin_unread") || gapKind(u.Gaps, "work_limit") || !contextHas(&u, hands) {
				t.Errorf("gaps %v, context %q: want the origin question only and %q", u.Gaps, texts(u.Context), hands)
			}
		})
	}
}

// TestFunctionRootAroundWritesFirst: within the budget of the code around a root, the
// statements that write a name that it uses come first, the nearest first. A name that no
// function around writes (logger, exec) needs no statement, so 45 lines of logger.info do
// not push out where allow and mode come from (review 6 of pull request 284).
func TestFunctionRootAroundWritesFirst(t *testing.T) {
	src := "const { exec } = require('child_process');\nconst logger = require('./logger');\nmodule.exports = function setup(bus, opts) {\n"
	for i := range 45 {
		src += fmt.Sprintf("  logger.info('step %d');\n", i)
	}
	src += "  const allow = new Set(opts.allowed);\n  let mode;\n  mode = opts.mode;\n  bus.ready(mode);\n" +
		"  bus.on('a', (msg) => { logger.info('got'); if (!allow.has(msg.cmd) || mode === 'off') return; exec(msg.cmd); });\n};\n"
	r := scanAll(t, map[string]string{"a.js": src, "logger.js": "exports.info = (t) => console.log(t);\n"})
	uses := commandUses(r)
	if len(uses) != 1 {
		t.Fatalf("records %s, want one", commandRecords(r))
	}
	u := uses[0]
	for _, want := range []string{"const allow = new Set(opts.allowed);", "let mode;", "mode = opts.mode;", "bus.ready(mode);"} {
		if !contextHas(&u, want) {
			t.Errorf("context lacks %q: %q", want, texts(u.Context))
		}
	}
	if contextHas(&u, "logger.info('step") || gapKind(u.Gaps, "work_limit") {
		t.Errorf("context %q, gaps %v: want no statement that only names logger, and nothing cut", texts(u.Context), u.Gaps)
	}
}

// TestFunctionRecordBudgetKept: only the records that can be kept are charged to the
// budget of evidence. The records of a route are its own, and a large handler gives no
// "left out" for records that are in the report (review 6 of pull request 284).
func TestFunctionRecordBudgetKept(t *testing.T) {
	defer func(entry, scan int) { maxEntryEvidence, maxScanEvidence = entry, scan }(maxEntryEvidence, maxScanEvidence)
	maxEntryEvidence = 20_000
	// h makes the search read the route: its records are those of the report.
	src := "const { exec } = require('child_process');\nconst app = require('express')();\nfunction h(x) { exec('h ' + x); }\napp.post('/run', (req, res) => {\n"
	for i := range 40 {
		src += fmt.Sprintf("  const pad%d = '%s';\n  exec('r%d ' + req.body.c%d);\n", i, strings.Repeat("x", 200), i, i)
	}
	src += "  h('ls');\n  res.end();\n});\n"
	r := scanAll(t, map[string]string{"a.js": src})
	if n := len(commandUses(r)); n != 40 {
		t.Errorf("%d records, want the 40 of the route", n)
	}
	for _, g := range r.Gaps {
		if g.Kind == "work_limit" && strings.Contains(g.Detail, "left out") {
			t.Errorf("gap %q: the records of the route are in the report", g.Detail)
		}
	}
}

// TestFunctionRootHelperSeveralCallbacks: a helper that a fixed list and a stream both call
// gets a record under each callback, in either order, each with the statement that hands it.
// A truthful answer about the fixed list cannot close the call that the stream feeds (pass 1
// of pull request 332).
func TestFunctionRootHelperSeveralCallbacks(t *testing.T) {
	head := "const { exec } = require('child_process');\nconst stream = require('kafka-streams').getKStream('t');\nfunction shared(c) {\n  exec('s ' + c);\n}\n"
	list, feed := "['status', 'uptime'].forEach((n) => shared(n));\n", "stream.forEach((m) => shared(m.cmd));\n"
	for _, tt := range []struct{ name, src, want string }{
		{"list first", head + list + feed, "function (no name) (a.js:6), function (no name) (a.js:7)"},
		{"stream first", head + feed + list, "function (no name) (a.js:6), function (no name) (a.js:7)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := scanAll(t, map[string]string{"a.js": tt.src})
			if got := recordsOf(r, "command_execution_candidate"); got != tt.want {
				t.Fatalf("records %q, want %q", got, tt.want)
			}
			hands := map[string]bool{}
			for _, u := range commandUses(r) {
				for _, h := range []string{"['status', 'uptime'].forEach(", "stream.forEach("} {
					if contextHas(&u, h) {
						hands[h] = true
					}
				}
			}
			if len(hands) != 2 {
				t.Errorf("handing statements shown %v, want the list and the stream", hands)
			}
		})
	}
	// Five callbacks: four records and the counted gap of the cap.
	src := head
	for i := range 5 {
		src += fmt.Sprintf("stream.forEach((m%d) => shared(m%d.cmd));\n", i, i)
	}
	r := scanAll(t, map[string]string{"a.js": src})
	if n := len(commandUses(r)); n != 4 {
		t.Errorf("%d records, want 4: %s", n, commandRecords(r))
	}
	if !strings.Contains(fmt.Sprint(r.Gaps), "1 more functions that the project does not call reach this dangerous call") {
		t.Errorf("gaps %v, want the gap of the cap", r.Gaps)
	}
}

// TestFunctionRootHelperSecondCall: a helper with two dangerous calls, one fed by the
// callback and one by a fixed text. The first goes under the callback; only the second,
// which the callback's read does not come to, is read in the helper (pass 1 of pull
// request 332).
func TestFunctionRootHelperSecondCall(t *testing.T) {
	src := "const { exec } = require('child_process');\nconst stream = require('kafka-streams').getKStream('t');\nfunction mixed(c, d) {\n  exec('m1 ' + c);\n  exec('m2 ' + d);\n}\nstream.forEach((msg) => mixed(msg.value, 'fixed'));\n"
	r := scanAll(t, map[string]string{"a.js": src})
	got := map[int]string{}
	for _, u := range commandUses(r) {
		got[u.Sink.Span.StartLine] = r.Entries[slices.IndexFunc(r.Entries, func(e analysis.EntryPoint) bool { return e.ID == u.EntryID })].Name
		if u.Sink.Span.StartLine == 4 && !contextHas(&u, "stream.forEach(") {
			t.Errorf("m1: context %q, want stream.forEach(", texts(u.Context))
		}
	}
	if got[4] != "function (no name) (a.js:7)" || got[5] != "function mixed (a.js:3)" {
		t.Errorf("records by line %v, want m1 under the callback and m2 under mixed", got)
	}
}

// TestFunctionRootAroundWriterFunction: a function around the root that writes a name
// the root uses is shown (pass 1 of pull request 332).
func TestFunctionRootAroundWriterFunction(t *testing.T) {
	src := "const { exec } = require('child_process');\nmodule.exports = function setup(bus) {\n  let mode = 'on';\n  function setMode(m) { mode = m; }\n  bus.on('a', (msg) => { if (mode === 'off') return; exec(msg.cmd); });\n  return setMode;\n};\n"
	r := scanAll(t, map[string]string{"a.js": src})
	uses := commandUses(r)
	if len(uses) != 1 || !contextHas(&uses[0], "function setMode(m) { mode = m; }") {
		t.Errorf("records %s, want the one under the handler with setMode shown", commandRecords(r))
	}
}

// TestFunctionRootHelperPlainCaller: a helper that a stream callback and a plain function
// both call keeps its own record, with all the calls of the project, beside the record
// under the callback: no record hides a caller that no callback read covers (lead decision
// on pass 1 of pull request 332).
func TestFunctionRootHelperPlainCaller(t *testing.T) {
	src := "const { exec } = require('child_process');\nconst stream = require('kafka-streams').getKStream('t');\nfunction shared(c) {\n  exec('s ' + c);\n}\n" +
		"stream.forEach((m) => shared(m.cmd));\nfunction plain(x) { shared(x); }\nplain(process.argv[2]);\n"
	r := scanAll(t, map[string]string{"a.js": src})
	if got := recordsOf(r, "command_execution_candidate"); got != "function (no name) (a.js:6), function shared (a.js:3)" {
		t.Fatalf("records %q, want the callback and shared", got)
	}
	for _, e := range r.Entries {
		if e.Name == "function shared (a.js:3)" && (e.Function == nil || len(e.Function.ProjectCalls) != 2) {
			t.Errorf("entry %s: want both calls of the project listed: %+v", e.Name, e.Function)
		}
	}
}

// TestFunctionRootHelperUnreadCallback: a callback whose read does not come to the call
// (shared.call) hides no caller when another callback gives the call a record: the helper
// keeps its own record with both calls of the project (review 2 of pull request 332).
func TestFunctionRootHelperUnreadCallback(t *testing.T) {
	src := "const { exec } = require('child_process');\nconst stream = require('kafka-streams').getKStream('t');\nfunction shared(c) {\n  exec('s ' + c);\n}\n" +
		"['status', 'uptime'].forEach((n) => shared(n));\nstream.forEach((m) => shared.call(null, m.cmd));\n"
	r := scanAll(t, map[string]string{"a.js": src})
	if got := recordsOf(r, "command_execution_candidate"); got != "function (no name) (a.js:6), function shared (a.js:3)" {
		t.Fatalf("records %q, want the list callback and shared", got)
	}
	for _, e := range r.Entries {
		if e.Name == "function shared (a.js:3)" && (e.Function == nil || len(e.Function.ProjectCalls) != 2) {
			t.Errorf("entry %s: want both calls of the project listed: %+v", e.Name, e.Function)
		}
	}
}
