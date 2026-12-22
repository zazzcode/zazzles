package langjs

import "testing"

// TestFunctionRootUnestablishedValue: a route leads to a function that holds a dangerous
// call, and its flow comes to the call, but what it passes is a value the flow cannot read:
// a stored row, the result of an unknown call, a parameter of the handler that was not
// bound. Such a call is not silent: it is read in its own function, with a limit. A value
// the flow knows, such as fixed text, still gives no record.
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
		{"the response of the route", map[string]string{"check.js": "const { Model } = require('orm');\nfunction before() {\n  return (req, res, next) => {\n    check(req, res, next, req.body.id);\n  };\n}\nasync function check(req, res, next, id) {\n  const item = await Model.findOne({ id });\n  if (item) { next() } else { res.status(400).json({ error: res.__('out of stock') }) }\n}\nmodule.exports = { before };\n", "a.js": "const express = require('express');\nconst { before } = require('./check.js');\nconst app = express();\napp.post('/r', before(), (req, res) => {\n  res.end();\n});\n"},
			"xss_data_candidate", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := recordsOf(scanAll(t, tt.files), tt.kind); got != tt.want {
				t.Errorf("records %q, want %q", got, tt.want)
			}
		})
	}
}
