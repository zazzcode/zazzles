package judge

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// The request makes no statement about quotes around a value. In each program the
// apostrophe of an SQL comment stands before a value outside quotes, or the text
// is changed after it was built: a reading of quotes in the literal text is wrong.
// The source holds what the model needs to decide.
func TestSQLTextRequestStatesNoPlace(t *testing.T) {
	const js = "const express = require('express');\nconst db = require('./store');\nconst app = express();\napp.get('/x', async (req, res) => {\n"
	const py = "from flask import Flask, request\nimport store\napp = Flask(__name__)\n@app.get('/x')\ndef show():\n    v = request.args.get('v', '')\n"
	for _, tc := range []struct {
		name, file, source, shown string
		records                   int
	}{
		{"JavaScript comment", "app.js", js + "  res.json(await db.run(\"SELECT a /* don't cache */ FROM t WHERE b = \" + req.query.v));\n});\n", "don't cache", 1},
		{"Python comment", "app.py", py + "    return str(store.run(\"SELECT a /* don't cache */ FROM t WHERE b = \" + v))\n", "don't cache", 1},
		{"PHP comment", "index.php", "<?php\n$c = pg_connect('h');\npg_query($c, \"SELECT a /* don't cache */ FROM t WHERE b = \" . $_GET['v']);\n", "don't cache", 1},
		{"PHP text changed later", "index.php", "<?php\n$c = pg_connect('h');\n$q = \"SELECT a FROM t WHERE b = '\" . $_GET['v'] . \"'\";\n$q = str_replace(\"'\", '', $q);\npg_query($c, $q);\n", "str_replace", 2}, // the call that replaces and the query
		{"Java comment", "Demo.java", javaSQLHeader + "@GetMapping(\"/x\") public void show(@RequestParam String v) {\n store.run(\"SELECT a /* don't cache */ FROM t WHERE b = \" + v);\n}\n}\n", "don't cache", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report, err := pipeline.Analyze(writeFixture(t, map[string]string{tc.file: tc.source}), tc.file)
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, u := range report.Uses {
				if u.APIModel == nil || u.APIModel.ID != analysispacks.SQLTextContract {
					continue
				}
				found++
				if _, ok := u.Completeness.Evidence["statement_shape"]; ok {
					t.Error("the record states a place")
				}
				_, _, input := sqlTextBuild(t, "openai", u)
				if _, ok := input["statement"]; ok || strings.Contains(string(input["task"]), "quoted literal") {
					t.Errorf("the request states a place: %s", input["statement"])
				}
				var source []sqlTextExcerpt
				if err := json.Unmarshal(input["source"], &source); err != nil || len(source) == 0 || !strings.Contains(source[0].Text, tc.shown) {
					t.Errorf("the source does not show the text: %v %+v", err, source)
				}
			}
			if found != tc.records {
				t.Fatalf("%d records with SQL text, want %d", found, tc.records)
			}
		})
	}
}
