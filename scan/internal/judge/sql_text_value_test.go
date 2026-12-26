package judge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// TestSQLTextOperationValueFromSource: request_values of the request that a scan
// of real source builds names each read and nothing that is done to it, whether
// that is written before the read (a conversion around it) or after it.
func TestSQLTextOperationValueFromSource(t *testing.T) {
	python := func(body string) string {
		return "from flask import Flask, request\nfrom db import db\n\napp = Flask(__name__)\nALLOWED = ['a', 'b']\n\n\ndef read(value):\n    return db.execute(\"SELECT * FROM t WHERE id = \" + value)\n\n\n@app.route('/x')\ndef x():\n    " + body + "\n    return 'ok'\n"
	}
	javascript := func(body string) string {
		return "const express = require('express');\nconst db = require('./db');\nconst app = express();\nconst ALLOWED = ['a', 'b'];\n\nfunction read(value) {\n  return db.query(\"SELECT * FROM t WHERE id = \" + value);\n}\n\napp.get('/x', (req, res) => {\n  " + body + "\n  res.send('ok');\n});\n"
	}
	php := func(body string) string {
		return "<?php\nfunction read($value) {\n  global $db;\n  return $db->query(\"SELECT * FROM t WHERE id = \" . $value);\n}\n" + body + "\n"
	}
	languages := map[string]struct {
		files   []string
		program func(string) string
	}{"python": {[]string{"app.py"}, python}, "javascript": {[]string{"app.js", "app.ts"}, javascript}, "typescript": {[]string{"app.ts"}, javascript}, "php": {[]string{"x.php"}, php}}
	for _, c := range []struct {
		language, name, body string
		want                 []string
	}{
		{"python", "transform after the read", "read(request.args.get('q').strip())", []string{"request.args.get('q')"}},
		{"python", "two transforms after the read", "read(request.args.get('q').strip().lower())", []string{"request.args.get('q')"}},
		{"python", "conditional value with a check", "read(request.args.get('s') if request.args.get('s') in ALLOWED else 'x')", []string{"request.args.get('s')"}},
		{"python", "joined text of two values", "read(request.args.get('c') + ' and ' + request.args.get('d'))", []string{"request.args.get('c')", "request.args.get('d')"}},
		{"python", "fallback", "read(request.args.get('q') or 'x')", []string{"request.args.get('q')"}},
		{"python", "conversion around the read", "read(int(request.args.get('shelf')))", []string{"request.args.get('shelf')"}},
		{"python", "converted value in a variable", "rack = int(request.args.get('shelf'))\n    read(rack)", []string{"request.args.get('shelf')"}},
		{"python", "subscript", "read(request.args['q'])", []string{"request.args['q']"}},
		{"python", "nested read", "read(request.get_json()['user']['name'])", []string{"request.get_json()['user']['name']"}},
		{"python", "read through a variable", "args = request.args\n    read(args.get('q'))", []string{"request.args"}},
		{"python", "read with a default", "read(request.args.get('q', 'x'))", []string{"request.args.get('q', 'x')"}},
		{"python", "slice of the read", "read(request.args.get('q')[:3])", []string{"request.args.get('q')"}},
		{"python", "method the scanner does not know", "read(request.get_data().decode())", []string{"request.get_data()"}},
		{"python", "such a method with a literal argument", "read(request.get_data().decode('utf-8'))", []string{"request.get_data()"}},
		{"python", "read through another method than get", "read(request.args.getlist('ids')[0])", []string{"request.args"}},
		{"python", "such a read of a container the scanner does not know", "read(request.query_params.getlist('ids')[0])", []string{"request.query_params"}},
		{"javascript", "transform after the read", "read(req.query.q.trim());", []string{"req.query.q"}},
		{"javascript", "two transforms after the read", "read(req.query.q.trim().toLowerCase());", []string{"req.query.q"}},
		{"javascript", "conditional value with a check", "read(ALLOWED.includes(req.query.s) ? req.query.s : 'x');", []string{"req.query.s"}},
		{"javascript", "joined text of two values", "read(req.query.c + ' and ' + req.query.d);", []string{"req.query.c", "req.query.d"}},
		{"javascript", "fallback", "read(req.query.q || 'x');", []string{"req.query.q"}},
		{"javascript", "conversion around the read", "read(Number(req.query.rack));", []string{"req.query.rack"}},
		{"javascript", "converted value in a variable", "const rack = Number(req.query.rack); read(rack);", []string{"req.query.rack"}},
		{"javascript", "read through a pattern", "const { q } = req.query; read(q);", []string{"req.query"}},
		{"typescript", "type assertion", "read(req.query.q as string);", []string{"req.query.q"}},
		{"php", "joined text of two values", "read($_GET['q'] . ' and ' . $_GET['r']);", []string{"$_GET['q']", "$_GET['r']"}},
		{"php", "fallback", "read($_GET['q'] ?? 'x');", []string{"$_GET['q']"}},
		{"php", "nested read", "read($_GET['a']['b']);", []string{"$_GET['a']['b']"}},
	} {
		for _, file := range languages[c.language].files {
			t.Run(file+"/"+strings.ReplaceAll(c.name, " ", "_"), func(t *testing.T) {
				root := t.TempDir()
				if err := os.WriteFile(filepath.Join(root, file), []byte(languages[c.language].program(c.body)), 0o600); err != nil {
					t.Fatal(err)
				}
				report, err := pipeline.Analyze(root, "")
				if err != nil {
					t.Fatal(err)
				}
				found := 0
				for _, use := range report.Uses {
					if !sqlTextOperation(use) {
						continue
					}
					found++
					_, _, input := sqlTextBuild(t, "openai", use)
					var got []string
					if err := json.Unmarshal(input["request_values"], &got); err != nil {
						t.Fatal(err)
					}
					if !slices.Equal(got, c.want) {
						t.Errorf("request_values %q, want %q", got, c.want)
					}
				}
				if found != 1 {
					t.Errorf("%d SQL text records, want 1", found)
				}
			})
		}
	}
}
