package langjs

import (
	"fmt"
	"strings"
	"testing"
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
