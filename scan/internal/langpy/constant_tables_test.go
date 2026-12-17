package langpy

import (
	"testing"
)

// TestConstantTables: a lookup in a table of constants gives a constant; a table that is
// used in any other way than a plain read, anywhere in the scan, or a value that is not
// constant, keeps the request data.
func TestConstantTables(t *testing.T) {
	const head = "from flask import Flask, request\nimport duckdb\napp = Flask(__name__)\n"
	const table = "COLUMNS = {'votes': 'votes', 'text': 'text', 1: 2}\n"
	const route = "@app.get('/')\ndef entry():\n    db = duckdb.connect()\n"
	const lookup = "    c = COLUMNS.get(request.args['s'], 'votes')\n    return str(db.execute('SELECT * FROM t ORDER BY ' + c).fetchall())\n"
	const write = "@app.post('/w')\ndef w():\n"
	for name, c := range map[string]struct {
		files  map[string]string
		record bool
	}{
		"get with a constant default": {map[string]string{"main.py": head + table + route + lookup}, false},
		"subscript":                   {map[string]string{"main.py": head + table + route + "    return str(db.execute('SELECT * FROM t ORDER BY ' + COLUMNS[request.args['s']]).fetchall())\n"}, false},
		"membership, then a read":     {map[string]string{"main.py": head + table + route + "    if request.args['s'] not in COLUMNS:\n        return 'no'\n    return str(db.execute('SELECT * FROM t ORDER BY ' + COLUMNS[request.args['s']]).fetchall())\n"}, false},
		"read in another module":      {map[string]string{"main.py": head + table + route + lookup, "other.py": "from main import COLUMNS as C\nimport main\ndef f(k):\n    return C.get(k), main.COLUMNS[k]\n"}, false},
		"default from the request":    {map[string]string{"main.py": head + table + route + "    c = COLUMNS.get('x', request.args['s'])\n    return str(db.execute('SELECT * FROM t ORDER BY ' + c).fetchall())\n"}, true},
		"table of values":             {map[string]string{"main.py": head + "NAMES = {'a': input()}\n" + route + "    c = NAMES.get(request.args['s'], 'votes')\n    return str(db.execute('SELECT * FROM t ORDER BY ' + c).fetchall())\n"}, true},
		"key used itself":             {map[string]string{"main.py": head + table + route + "    s = request.args['s']\n    COLUMNS.get(s)\n    return str(db.execute('SELECT * FROM t ORDER BY ' + s).fetchall())\n"}, true},
		// Any other use of the name: the table can change, whatever form the change has.
		"write at the module":  {map[string]string{"main.py": head + table + "COLUMNS[request.args.get('k', '')] = 'x'\n" + route + lookup}, true},
		"key with brackets":    {map[string]string{"main.py": head + table + route + lookup + write + "    COLUMNS[request.args['k']] = request.args['v']\n    return 'ok'\n"}, true},
		"alias":                {map[string]string{"main.py": head + table + route + lookup + write + "    t = COLUMNS\n    t[request.args.get('k', '')] = request.args.get('v', '')\n    return 'ok'\n"}, true},
		"passed to a function": {map[string]string{"main.py": head + table + route + lookup + "def put(d, k, v):\n    d[k] = v\n" + write + "    put(COLUMNS, request.args.get('k', ''), request.args.get('v', ''))\n    return 'ok'\n"}, true},
		"other module write":   {map[string]string{"main.py": head + table + route + lookup, "admin.py": "from flask import request\nimport main\n@main.app.post('/w')\ndef w():\n    main.COLUMNS[request.args.get('k', '')] = request.args.get('v', '')\n    return 'ok'\n"}, true},
		"globals":              {map[string]string{"main.py": head + table + route + lookup + write + "    globals()['COLUMNS'][request.args.get('k', '')] = request.args.get('v', '')\n    return 'ok'\n"}, true},
		"augmented %=":         {map[string]string{"main.py": head + table + route + lookup + write + "    COLUMNS['votes'] %= request.args.get('v', '')\n    return 'ok'\n"}, true},
		"tuple target":         {map[string]string{"main.py": head + table + route + lookup + write + "    COLUMNS['votes'], x = request.args.get('v', ''), 1\n    return 'ok'\n"}, true},
		"del":                  {map[string]string{"main.py": head + table + route + lookup + write + "    del COLUMNS['votes']\n    return 'ok'\n"}, true},
		"method of the table":  {map[string]string{"main.py": head + table + route + lookup + write + "    COLUMNS.setdefault(request.args['k'], request.args['v'])\n    return 'ok'\n"}, true},
		"named by a text":      {map[string]string{"main.py": head + table + route + lookup, "admin.py": "import main\ndef w(k, v):\n    main.__getattribute__('COLUMNS')[k] = v\n"}, true},
	} {
		t.Run(name, func(t *testing.T) {
			got := sqlTextAnalyze(t, pythonFixture(t, c.files))
			if (len(got) != 0) != c.record {
				t.Fatalf("records %v, want record %v", got, c.record)
			}
		})
	}
}

// TestConstantTableKey: the key of a lookup is still read for what it does. A call in it
// keeps its own records under the route; the table gives the constant.
func TestConstantTableKey(t *testing.T) {
	files := map[string]string{"main.py": "from flask import Flask, request\nimport duckdb\napp = Flask(__name__)\nCOLUMNS = {'votes': 'votes'}\n" +
		"def lookup(s):\n    duckdb.connect().execute('SELECT * FROM t WHERE a = ' + s)\n    return s\n" +
		"@app.get('/u')\ndef u():\n    c = COLUMNS.get(lookup(request.args['s']), 'votes')\n    return str(duckdb.connect().execute('SELECT * FROM t ORDER BY ' + c).fetchall())\n"}
	r, err := Analyze(pythonFixture(t, files), "")
	if err != nil {
		t.Fatal(err)
	}
	route := ""
	for _, e := range r.Entries {
		if e.Name == "GET /u" {
			route = e.ID
		}
	}
	var lines []int
	for _, u := range r.Uses {
		if u.Kind == "sql_query_candidate" && u.EntryID == route {
			lines = append(lines, u.Sink.Span.StartLine)
		}
	}
	if len(lines) != 1 || lines[0] != 6 {
		t.Fatalf("SQL records of the route at lines %v, want the one in lookup (line 6)", lines)
	}
}
