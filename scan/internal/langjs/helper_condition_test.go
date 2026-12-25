package langjs

import (
	"strings"
	"testing"
)

func TestSQLHelperCondition(t *testing.T) {
	const first = "db.query('SELECT id FROM labels WHERE code = ' + key);"
	const next = "db.query('SELECT id FROM counts WHERE code = ' + key);"
	for _, ext := range []string{"js", "ts"} {
		for _, tc := range []struct {
			name, arg, body string
			want            int
		}{
			{"false", "false", "if (enabled) { " + next + " }", 1},
			{"true", "true", "if (enabled) { " + next + " }", 2},
			{"alternative", "true", "if (enabled) {} else { " + next + " }", 1},
			{"unknown", "req.query.toggle", "if (enabled) { " + next + " }", 2},
			{"assigned", "false", "enabled = true; if (enabled) { " + next + " }", 2},
			{"modified through arguments", "false", "arguments[1] = true; if (enabled) { " + next + " }", 2},
			{"nested block", "false", "{ let enabled = true; if (enabled) { " + next + " } }", 2},
			{"eval", "false", "eval('enabled = true'); if (enabled) { " + next + " }", 2},
			{"early string", "'quick'", "if (enabled === 'quick') return; " + next, 1},
			{"fallthrough", "'all'", "if (enabled === 'quick') return; " + next, 2},
			{"strict inequality", "'all'", "if (enabled !== 'quick') return; " + next, 1},
			{"loose equality", "'quick'", "if (enabled == 'quick') return; " + next, 2},
			{"conditional return", "true", "if (enabled) { if (key) return; } " + next, 2},
			{"other side", "true", "if (enabled) { " + next + " } else return;", 2},
		} {
			t.Run(ext+"/"+tc.name, func(t *testing.T) {
				caller := "const express = require('express'); const { labels } = require('./items'); const app=express();\napp.get('/x', (req,res)=>{ labels(req.query.q, " + tc.arg + "); res.end(); });"
				helper := "const mysql=require('mysql'); const db=mysql.createPool({});\nfunction labels(key,enabled) {\n" + first + "\n" + tc.body + "\n}\nmodule.exports={labels};"
				if ext == "ts" {
					caller = strings.Replace(caller, "const { labels } = require('./items');", "import { labels } from './items';", 1)
					helper = strings.Replace(helper, "function labels(key,enabled)", "export function labels(key:string,enabled:boolean|string)", 1)
					helper = strings.TrimSuffix(helper, "module.exports={labels};")
				}
				uses := sqlTextAnalyze(t, map[string]string{"app." + ext: caller, "items." + ext: helper})
				if len(uses) != tc.want {
					t.Fatalf("got %d queries, want %d", len(uses), tc.want)
				}
				if tc.want == 1 && !strings.Contains(uses[0].Sink.Text, "FROM labels") {
					t.Fatal("lost unconditional query")
				}
			})
		}
	}
}
