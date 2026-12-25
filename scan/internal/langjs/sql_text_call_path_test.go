package langjs

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// One operation reached through two calls is two records, and each has the input
// of its own call. A literal argument that decides an if of the helper keeps the
// branch that cannot run out of the records of that call.

// callPathProgram gives the files of one Express program with a store module, in
// JavaScript or, with the types of the helper parameters written, in TypeScript.
func callPathProgram(ext, app, store string) map[string]string {
	if ext == "ts" {
		store = strings.NewReplacer("read(value) {", "read(value: any) {", "outer(value) {", "outer(value: any) {",
			"(value, includeExtra", "(value: any, includeExtra: boolean").Replace(store)
	}
	return map[string]string{
		"package.json": `{"dependencies":{"express":"4.19.0","mysql":"2.18.1"}}`,
		"app." + ext: "import express from 'express'\nimport { read, outer, inventory } from './store'\nconst app = express()\n" +
			app + "\n",
		"store." + ext: "import { createPool } from 'mysql'\nconst db = createPool({ host: 'localhost' })\n" + store + "\n",
	}
}

func callPathHandler(route, body string) string {
	return "app.get('/" + route + "', (req, res) => {\n" + body + "\nres.end()\n})\n"
}

// callPathRecords describes each SQL record: the line of the operation, the lines
// of its calls, its inputs, and whether Number is on the way of an input.
func callPathRecords(t *testing.T, files map[string]string) []string {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		writeSource(t, root, name, text)
	}
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, u := range r.Uses {
		if u.Kind != "sql_query_candidate" {
			continue
		}
		var calls, inputs []string
		for _, c := range u.CallPath {
			calls = append(calls, fmt.Sprint(c.Span.StartLine))
		}
		for _, d := range u.Dependencies {
			input := d.Source.Text
			if slices.ContainsFunc(d.Transfers, func(e analysis.Evidence) bool { return strings.HasPrefix(e.Text, "Number(") }) {
				input = "Number " + input
			}
			if !slices.Contains(inputs, input) {
				inputs = append(inputs, input)
			}
		}
		if u.Completeness == nil || len(u.Completeness.Evidence["query_text"]) == 0 {
			t.Errorf("record at line %d has no statement text", u.Sink.Span.StartLine)
		}
		out = append(out, fmt.Sprintf("%d via %s: %s", u.Sink.Span.StartLine, strings.Join(calls, ">"), strings.Join(inputs, ", ")))
	}
	slices.Sort(out)
	return out
}

type callPathCase struct {
	name, app, store string
	want             []string
}

func runCallPathCases(t *testing.T, cases []callPathCase) {
	t.Helper()
	for _, tc := range cases {
		for _, ext := range []string{"js", "ts"} {
			t.Run(tc.name+"/"+ext, func(t *testing.T) {
				if got := callPathRecords(t, callPathProgram(ext, tc.app, tc.store)); !slices.Equal(got, tc.want) {
					t.Errorf("records\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(tc.want, "\n  "))
				}
			})
		}
	}
}

func TestSQLTextRecordPerCallPath(t *testing.T) {
	const query = `export function read(value) {
  return db.query("SELECT * FROM items WHERE name = '" + value + "'")
}`
	const run = `export function read(value) {
  return db.run("SELECT * FROM items WHERE name = '" + value + "'")
}`
	const both = "read(req.query.name)\nread(Number(req.query.shelf))"
	runCallPathCases(t, []callPathCase{
		{"two calls", callPathHandler("one", both), query,
			[]string{"4 via 5: req.query.name", "4 via 6: Number req.query.shelf"}},
		{"two calls reversed", callPathHandler("one", "read(Number(req.query.shelf))\nread(req.query.name)"), query,
			[]string{"4 via 5: Number req.query.shelf", "4 via 6: req.query.name"}},
		{"two calls on one line", callPathHandler("one", "read(req.query.name); read(Number(req.query.shelf))"), query,
			[]string{"4 via 5: Number req.query.shelf", "4 via 5: req.query.name"}},
		{"assignments", callPathHandler("one", "const rack = Number(req.query.rack)\nread(rack)\nconst title = req.query.title\nread(title)"), query,
			[]string{"4 via 6: Number req.query.rack", "4 via 8: req.query.title"}},
		{"method not named query", callPathHandler("one", both), run,
			[]string{"4 via 5: req.query.name", "4 via 6: Number req.query.shelf"}},
		{"two calls deep", callPathHandler("one", "outer(req.query.name)\nouter(Number(req.query.shelf))"),
			query + "\nexport function outer(value) {\n  return read(value)\n}",
			[]string{"4 via 5>7: req.query.name", "4 via 6>7: Number req.query.shelf"}},
		{"one call", callPathHandler("one", "read(req.query.name)"), query,
			[]string{"4 via 5: req.query.name"}},
		{"two handlers", callPathHandler("one", "read(req.query.name)") + callPathHandler("two", "read(Number(req.query.shelf))"), query,
			[]string{"4 via 5: req.query.name", "4 via 9: Number req.query.shelf"}},
	})
}

// The limits before a call are judged with the record of that call only. The deps
// of a call of a method not named query were never shared; its text reading was.
func TestSQLTextReadingPerCallPath(t *testing.T) {
	for _, ext := range []string{"js", "ts"} {
		root := t.TempDir()
		for name, text := range callPathProgram(ext,
			callPathHandler("one", "read(req.query.name)\nfor (const x of req.query.list) { app.set('x', x) }\nread(req.query.shelf)"),
			"export function read(value) {\n  return db.run(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n}") {
			writeSource(t, root, name, text)
		}
		r, err := Analyze(root, "")
		if err != nil {
			t.Fatal(err)
		}
		judged := map[int]int{}
		for _, u := range r.Uses {
			if calls := u.CallPath; u.Kind == "sql_query_candidate" && len(calls) == 1 {
				judged[calls[0].Span.StartLine] = len(u.Completeness.Judged)
			}
		}
		if len(judged) != 2 || judged[5] >= judged[7] {
			t.Errorf("%s: judged limits by call line %v, want fewer at 5 than at 7", ext, judged)
		}
	}
}

// A statement prepared apart has one record for the calls on it in one flow, and
// one for each way into the helper that holds it.
func TestSQLTextPreparedRecordPerCallPath(t *testing.T) {
	const prepared = `const find = db.prepare('SELECT * FROM items WHERE name = ?')
export function read(value) {
  return find.all(value)
}`
	runCallPathCases(t, []callPathCase{
		{"two calls", callPathHandler("one", "read(req.query.name)\nread(Number(req.query.shelf))"), prepared,
			[]string{"5 via 5: req.query.name", "5 via 6: Number req.query.shelf"}},
		{"helper that also runs it", callPathHandler("one", "outer(req.query.name)"),
			prepared + "\nexport function outer(value) {\n  read(Number(value))\n  find.get(value)\n}",
			[]string{"5 via 5>8: Number req.query.name", "9 via 5: req.query.name"}},
	})
}

// TestLiteralArgumentLeavesBranchOpen: an argument that is a literal false does
// not rule out the branch it would skip. The operation in it is recorded for
// that caller too. Deciding the branch was tried and dropped: the search for
// functions without a caller then reads the operation again, and keeping it from
// that hides an operation that a recursive call or an unread call still reaches.
func TestLiteralArgumentLeavesBranchOpen(t *testing.T) {
	const inventory = "export function inventory(value, includeExtra) {\n  db.query('SELECT id FROM items WHERE id = ' + value);\n  if (includeExtra) {\n" +
		"    db.query('SELECT id FROM stock WHERE id = ' + value)\n  }\n}"
	runCallPathCases(t, []callPathCase{{"true and false",
		callPathHandler("one", "inventory(req.query.aisle, true)") + callPathHandler("two", "inventory(req.query.section, false)"), inventory,
		[]string{"4 via 5: req.query.aisle", "4 via 9: req.query.section", "6 via 5: req.query.aisle", "6 via 9: req.query.section"}}})
}

// TestCallPathOfACallbackEntry: a function that a helper hands to another
// component is an entry of its own. Its context is copied from the code around
// it and holds the call of that helper; its values do not pass through that call,
// so its record has no call path.
func TestCallPathOfACallbackEntry(t *testing.T) {
	for _, ext := range []string{"js", "ts"} {
		store := "export function setup(bus) {\n  bus.on('job', (msg) => db.query(\"SELECT * FROM items WHERE name = '\" + msg.id + \"'\"))\n}"
		files := callPathProgram(ext, callPathHandler("one", "setup(app.bus)"), store)
		t.Run(ext, func(t *testing.T) {
			records := callPathRecords(t, files)
			if len(records) == 0 {
				t.Fatal("no record of the callback's operation")
			}
			for _, line := range records {
				if !strings.Contains(line, " via : ") {
					t.Errorf("a callback entry with a call path: %s", line)
				}
			}
		})
	}
}
