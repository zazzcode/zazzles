package langpy

import (
	"testing"
)

// TestConstantTables: a lookup in a table of constants gives a constant; a table that the
// module changes, or a value that is not constant, keeps the request data.
func TestConstantTables(t *testing.T) {
	const head = "from flask import Flask, request\nimport duckdb\napp = Flask(__name__)\n"
	const table = "COLUMNS = {'votes': 'votes', 'text': 'text', 1: 2}\n"
	const route = "@app.get('/')\ndef entry():\n    db = duckdb.connect()\n"
	for name, c := range map[string]struct {
		body   string
		record bool
	}{
		"get with a constant default": {table + route + "    c = COLUMNS.get(request.args['s'], 'votes')\n    return str(db.execute('SELECT * FROM t ORDER BY ' + c).fetchall())\n", false},
		"subscript":                   {table + route + "    return str(db.execute('SELECT * FROM t ORDER BY ' + COLUMNS[request.args['s']]).fetchall())\n", false},
		"default from the request":    {table + route + "    c = COLUMNS.get('x', request.args['s'])\n    return str(db.execute('SELECT * FROM t ORDER BY ' + c).fetchall())\n", true},
		"table that is changed":       {table + "COLUMNS[request.args.get('k', '')] = 'x'\n" + route + "    c = COLUMNS.get(request.args['s'], 'votes')\n    return str(db.execute('SELECT * FROM t ORDER BY ' + c).fetchall())\n", true},
		"table of values":             {"NAMES = {'a': input()}\n" + route + "    c = NAMES.get(request.args['s'], 'votes')\n    return str(db.execute('SELECT * FROM t ORDER BY ' + c).fetchall())\n", true},
		"key used itself":             {table + route + "    s = request.args['s']\n    COLUMNS.get(s)\n    return str(db.execute('SELECT * FROM t ORDER BY ' + s).fetchall())\n", true},
	} {
		t.Run(name, func(t *testing.T) {
			got := sqlTextAnalyze(t, pythonFixture(t, map[string]string{"main.py": head + c.body}))
			if (len(got) != 0) != c.record {
				t.Fatalf("records %v, want record %v", got, c.record)
			}
		})
	}
}
