package langjs

import (
	"strings"
	"testing"
)

// TestFunctionRootUnestablishedValue: a route leads to a function that holds a dangerous
// call, and its flow comes to the call, but what it passes is a value the flow cannot read:
// a stored row, the result of an unknown call, a parameter of the handler that was not
// bound. Such a call is not silent: it is read in its own function, with a limit. A value
// the flow knows, such as fixed text, still gives no record, nor does an unread value at a
// parameter the call does not depend on, nor the response of the route or an alias of it:
// the positions that the entered function binds to the response are not values to read. A
// property of the response is another value.
func TestFunctionRootUnestablishedValue(t *testing.T) {
	const app = "const express = require('express');\nconst { latest } = require('store');\nconst { evaluate } = require('./evaluate.js');\nconst app = express();\n"
	const evaluate = "function evaluate(row) {\n  return eval(row.expression);\n}\nmodule.exports = { evaluate };\n"
	const cmd = "import { exec } from 'node:child_process';\nexport class Runner {\n  run(line) { exec(line); }\n}\n"
	for _, tt := range []struct {
		name  string
		files map[string]string
		kind  string
		want  string
	}{
		{"a stored value", map[string]string{"evaluate.js": evaluate, "a.js": app + "app.post('/r', async (req, res) => {\n  const row = await latest();\n  res.json(evaluate(row));\n});\n"},
			"code_execution_candidate", "function evaluate (evaluate.js:1) +work_limit"},
		{"fixed text", map[string]string{"evaluate.js": evaluate, "a.js": app + "app.post('/r', async (req, res) => {\n  res.json(evaluate({ expression: 'false' }));\n});\n"},
			"code_execution_candidate", ""},
		{"request data", map[string]string{"evaluate.js": evaluate, "a.js": app + "app.post('/r', async (req, res) => {\n  res.json(evaluate(req.body));\n});\n"},
			"code_execution_candidate", "POST /r"},
		{"a method of an imported class", map[string]string{"runner.js": cmd, "a.js": "import express from 'express';\nimport { latest } from 'store';\nimport { Runner } from './runner.js';\nconst app = express();\nconst runner = new Runner();\napp.post('/r', async (req, res) => {\n  runner.run(await latest());\n  res.end();\n});\n"},
			"command_execution_candidate", "function Runner.run (runner.js:3) +work_limit"},
		{"an unread value the call does not depend on", map[string]string{"evaluate.js": "function evaluate(expr, row) {\n  return eval(expr);\n}\nmodule.exports = { evaluate };\n", "a.js": app + "app.post('/r', async (req, res) => {\n  res.json(evaluate('1+1', await latest()));\n});\n"},
			"code_execution_candidate", ""},
		{"the response of the route", map[string]string{"check.js": "const { Model } = require('orm');\nfunction before() {\n  return (req, res, next) => {\n    check(req, res, next, req.body.id);\n  };\n}\nasync function check(req, res, next, id) {\n  const item = await Model.findOne({ id });\n  if (item) { next() } else { res.status(400).json({ error: res.__('out of stock') }) }\n}\nmodule.exports = { before };\n", "a.js": "const express = require('express');\nconst { before } = require('./check.js');\nconst app = express();\napp.post('/r', before(), (req, res) => {\n  res.end();\n});\n"},
			"xss_data_candidate", ""},
		{"an alias of the response of the route", map[string]string{"check.js": "const { Model } = require('orm');\nfunction before() {\n  return (req, res, next) => {\n    const out = res;\n    check(req, out, next, req.body.id);\n  };\n}\nasync function check(req, res, next, id) {\n  const item = await Model.findOne({ id });\n  if (item) { next() } else { res.status(400).json({ error: res.__('out of stock') }) }\n}\nmodule.exports = { before };\n", "a.js": "const express = require('express');\nconst { before } = require('./check.js');\nconst app = express();\napp.post('/r', before(), (req, res) => {\n  res.end();\n});\n"},
			"xss_data_candidate", ""},
		{"a property of the response is not the response", map[string]string{"check.js": "const { Model } = require('orm');\nfunction before() {\n  return (req, res, next) => {\n    check(req, res.locals, next, req.body.id);\n  };\n}\nasync function check(req, res, next, id) {\n  const item = await Model.findOne({ id });\n  if (item) { next() } else { res.status(400).json({ error: res.__('out of stock') }) }\n}\nmodule.exports = { before };\n", "a.js": "const express = require('express');\nconst { before } = require('./check.js');\nconst app = express();\napp.post('/r', before(), (req, res) => {\n  res.end();\n});\n"},
			"xss_data_candidate", "function check (check.js:7) +work_limit"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := recordsOf(scanAll(t, tt.files), tt.kind); got != tt.want {
				t.Errorf("records %q, want %q", got, tt.want)
			}
		})
	}
}

// TestFunctionRootResponseAfterComment: a comment among the arguments that pass the response
// adds no record of the rule for values the flow cannot read. The record that stays is the
// one stage gives: a comment counts as an argument, so the function is not entered and the
// older rule reads the call in its own function (the flow did not come to it).
func TestFunctionRootResponseAfterComment(t *testing.T) {
	r := scanAll(t, map[string]string{"check.js": "const { Model } = require('orm');\nfunction before() {\n  return (req, res, next) => {\n    check(req, /* c */ res, next, req.body.id);\n  };\n}\nasync function check(req, res, next, id) {\n  const item = await Model.findOne({ id });\n  if (item) { next() } else { res.status(400).json({ error: res.__('out of stock') }) }\n}\nmodule.exports = { before };\n",
		"a.js": "const express = require('express');\nconst { before } = require('./check.js');\nconst app = express();\napp.post('/r', before(), (req, res) => {\n  res.end();\n});\n"})
	for _, u := range r.Uses {
		for _, g := range u.Gaps {
			if g.Kind == "work_limit" && strings.Contains(g.Detail, "passed it a value that the flow could not read") {
				t.Errorf("record %s at line %d has the gap of the rule for unread values: %s", u.EntryID, u.Sink.Span.StartLine, g.Detail)
			}
		}
	}
}
