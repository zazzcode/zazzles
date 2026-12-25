package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const callPathApp = "from flask import Flask, request\nfrom store import read, outer\napp = Flask(__name__)\n\n"

// callPathStore reads at line 5; outer calls read at line 8. A helper that nothing
// calls has an entry of its own, so callPathRecords leaves outer out when unused.
const callPathStore = "import sqlite3\ndb = sqlite3.connect('items.db')\n\ndef read(value):\n    return db.execute(\"SELECT * FROM items WHERE name = '\" + str(value) + \"'\")\n\ndef outer(value):\n    return read(value)\n"

// callPathRecords gives one line for each SQL record, in recorded order: the
// operation, "contract" when a driver contract recorded it, its call path, and
// for each dependency the request key and whether the value of this path went
// through int().
func callPathRecords(t *testing.T, handlers, store string) []string {
	t.Helper()
	if !strings.Contains(handlers, "outer(") {
		store, _, _ = strings.Cut(store, "\ndef outer(")
	}
	r, err := Analyze(pythonFixture(t, map[string]string{"app.py": callPathApp + handlers, "store.py": store}), "")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, u := range r.Uses {
		if u.Kind != "sql_query_candidate" {
			continue
		}
		at := func(s analysis.Span) string { return fmt.Sprintf("%s:%d", s.File, s.StartLine) }
		var calls, inputs []string
		for _, c := range u.CallPath {
			calls = append(calls, at(c.Span))
		}
		for _, d := range u.Dependencies {
			key, form := "", "raw"
			for _, s := range d.Transfers {
				switch s.Kind {
				case "field_projection":
					key = s.Text
				case "numeric_conversion":
					form = "int"
				}
			}
			inputs = append(inputs, key+" "+form)
		}
		by := " via "
		if sqlTextModelID(u) != analysispacks.SQLTextContract {
			by = " contract via "
		}
		out = append(out, at(u.Sink.Span)+by+strings.Join(calls, ",")+" gets "+strings.Join(inputs, ","))
	}
	return out
}

// TestPythonSQLTextCallPath: a record is one operation reached through one
// sequence of calls (CandidateUse.CallPath). The context of a Python flow also
// keeps the calls that have returned, so the path is kept apart from it.
func TestPythonSQLTextCallPath(t *testing.T) {
	const one = "@app.get('/one')\ndef one():\n"
	contract := strings.Replace(callPathStore, "    return db.execute(", "    cur = sqlite3.connect('items.db').cursor()\n    return cur.execute(", 1)
	cursor := strings.Replace(callPathStore, "    return db.execute(", "    cur = db.cursor()\n    return cur.execute(", 1)
	for _, tt := range []struct {
		name, handlers, store string
		want                  []string
	}{
		{"two calls", one + "    read(request.args.get('name'))\n    read(int(request.args.get('shelf')))\n    return 'ok'\n", callPathStore,
			[]string{"store.py:5 via app.py:7 gets name raw", "store.py:5 via app.py:8 gets shelf int"}},
		{"two calls reversed", one + "    read(int(request.args.get('shelf')))\n    read(request.args.get('name'))\n    return 'ok'\n", callPathStore,
			[]string{"store.py:5 via app.py:7 gets shelf int", "store.py:5 via app.py:8 gets name raw"}},
		{"assigned first", one + "    rack = int(request.args.get('rack'))\n    read(rack)\n    title = request.args.get('title')\n    read(title)\n    return 'ok'\n", callPathStore,
			[]string{"store.py:5 via app.py:8 gets rack int", "store.py:5 via app.py:10 gets title raw"}},
		{"two calls deep", one + "    outer(request.args.get('name'))\n    outer(int(request.args.get('shelf')))\n    return 'ok'\n", callPathStore,
			[]string{"store.py:5 via app.py:7,store.py:8 gets name raw", "store.py:5 via app.py:8,store.py:8 gets shelf int"}},
		{"cursor", one + "    read(request.args.get('name'))\n    read(int(request.args.get('shelf')))\n    return 'ok'\n", cursor,
			[]string{"store.py:6 via app.py:7 gets name raw", "store.py:6 via app.py:8 gets shelf int"}},
		{"cursor of a contract", one + "    read(request.args.get('name'))\n    read(int(request.args.get('shelf')))\n    return 'ok'\n", contract,
			[]string{"store.py:6 contract via app.py:7 gets name raw", "store.py:6 contract via app.py:8 gets shelf int"}},
		{"one call, contract", one + "    read(request.args.get('name'))\n    return 'ok'\n", contract,
			[]string{"store.py:6 contract via app.py:7 gets name raw"}},
		{"one call", one + "    read(request.args.get('name'))\n    return 'ok'\n", callPathStore,
			[]string{"store.py:5 via app.py:7 gets name raw"}},
		{"one call, cursor", one + "    read(request.args.get('name'))\n    return 'ok'\n", cursor,
			[]string{"store.py:6 via app.py:7 gets name raw"}},
		{"two handlers", one + "    read(request.args.get('name'))\n    return 'ok'\n\n@app.get('/two')\ndef two():\n    read(int(request.args.get('shelf')))\n    return 'ok'\n", callPathStore,
			[]string{"store.py:5 via app.py:7 gets name raw", "store.py:5 via app.py:12 gets shelf int"}},
		{"a loop", one + "    for i in range(3):\n        read(request.args.get('name'))\n    return 'ok'\n", callPathStore,
			[]string{"store.py:5 via app.py:8 gets name raw"}},
		{"named argument read again", one + "    outer(value=read(request.args.get('name')))\n    return 'ok'\n", strings.Replace(callPathStore, "return read(value)", "return 'ok'", 1),
			[]string{"store.py:5 via app.py:7 gets name raw"}},
		{"operation in a named argument", "import sqlite3\ndb = sqlite3.connect('items.db')\n" + one + "    outer(value=db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('name') + \"'\"))\n    return 'ok'\n", "def read(value):\n    return 'ok'\n\ndef outer(value):\n    return 'ok'\n",
			[]string{"app.py:9 via  gets name raw"}},
		{"another helper first", one + "    outer('x')\n    read(request.args.get('name'))\n    return 'ok'\n", strings.Replace(callPathStore, "return read(value)", "return 'ok'", 1),
			[]string{"store.py:5 via app.py:8 gets name raw"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := callPathRecords(t, tt.handlers, tt.store); !slices.Equal(got, tt.want) {
				t.Errorf("records:\n got %q\nwant %q", got, tt.want)
			}
		})
	}
}
