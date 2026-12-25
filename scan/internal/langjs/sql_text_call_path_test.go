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

// TestLiteralArgumentDecidesHelperBranch: a parameter bound to true or false that
// the helper does not write decides an if on it. Everything else can go both ways.
func TestLiteralArgumentDecidesHelperBranch(t *testing.T) {
	inventory := func(params, before, test string) string {
		return "export function inventory(" + params + ") {\n  db.query('SELECT id FROM items WHERE id = ' + value);\n  " + before + "\n  if (" + test + ") {\n" +
			"    db.query('SELECT id FROM stock WHERE id = ' + value)\n  }\n}"
	}
	calls := func(first, second string) string {
		return callPathHandler("one", "inventory(req.query.aisle"+first+")") + callPathHandler("two", "inventory(req.query.section"+second+")")
	}
	const params = "value, includeExtra"
	first := []string{"4 via 5: req.query.aisle", "4 via 9: req.query.section"}
	all := append(slices.Clone(first), "7 via 5: req.query.aisle", "7 via 9: req.query.section")
	one := append(slices.Clone(first), "7 via 5: req.query.aisle")
	two := append(slices.Clone(first), "7 via 9: req.query.section")
	runCallPathCases(t, []callPathCase{
		{"true and false", calls(", true", ", false"), inventory(params, "", "includeExtra"), one},
		{"both true", calls(", true", ", true"), inventory(params, "", "includeExtra"), all},
		{"negated", calls(", true", ", false"), inventory(params, "", "!includeExtra"), two},
		{"negated in parentheses", calls(", true", ", false"), inventory(params, "", "!(includeExtra)"), two},
		{"request value", calls(", true", ", req.query.flag"), inventory(params, "", "includeExtra"),
			all},
		{"variable", calls(", true", ", app.enabled"), inventory(params, "", "includeExtra"), all},
		{"comparison", calls(", true", ", false"), inventory(params, "", "includeExtra === true"), all},
		{"reassigned", calls(", true", ", false"), inventory(params, "includeExtra = true", "includeExtra"), all},
		{"reassigned in a pattern", calls(", true", ", false"), inventory(params, "[includeExtra] = [true]", "includeExtra"), all},
		{"written through arguments", calls(", true", ", false"), inventory(params, "arguments[1] = true", "includeExtra"), all},
		{"declared again inside", calls(", true", ", false"), inventory(params, "if (value) { const includeExtra = true; value.x = includeExtra }", "includeExtra"), all},
		{"default value and no argument", calls(", true", ""), inventory(params+" = false", "", "includeExtra"), all},
		{"default value and an argument", calls(", true", ", false"), inventory(params+" = true", "", "includeExtra"), all},
		{"comment between arguments", calls(", true", ", /* extra */ true"), inventory(params+", skip", "", "!skip"), all},
	})
	const early = "export function inventory(value, includeExtra) {\n  if (includeExtra) return\n  db.query('SELECT id FROM items WHERE id = ' + value)\n}"
	const other = "export function inventory(value, includeExtra) {\n  if (includeExtra) {\n    db.query('SELECT id FROM items WHERE id = ' + value)\n  } else {\n    db.query('SELECT id FROM stock WHERE id = ' + value)\n  }\n}"
	const below = "export function read(value) {\n  db.query('SELECT id FROM items WHERE id = ' + value)\n}\nexport function inventory(value, includeExtra) {\n  if (includeExtra) {\n    read(value)\n  }\n}"
	const nested = "export function read(value, includeExtra) {\n  if (includeExtra) {\n    db.query('SELECT id FROM items WHERE id = ' + value)\n  }\n}\nexport function inventory(value, includeExtra) {\n  read(value, true)\n}"
	runCallPathCases(t, []callPathCase{
		{"early return", calls(", true", ", false"), early, []string{"5 via 9: req.query.section"}},
		{"else", calls(", true", ", false"), other, []string{"5 via 5: req.query.aisle", "7 via 9: req.query.section"}},
		{"helper below the branch", calls(", true", ", false"), below, []string{"4 via 5>8: req.query.aisle"}},
		{"only false", callPathHandler("one", "inventory(req.query.aisle, false)"), below, []string{}},
		{"inner call has its own", calls(", true", ", false"), nested, []string{"5 via 5>9: req.query.aisle", "5 via 9>9: req.query.section"}},
	})
}
