package langjs

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestRowRuns is the table "Which function runs" of contract 07 section 4 for JavaScript and
// TypeScript. Each case is a program whose rows of the function f name, in runs, the function
// that starts at the line with the comment RUN, or none when no line has it.
func TestRowRuns(t *testing.T) {
	const plain, called = "\nbus.before(f);\n", "\nbus.before(f('a'));\n"
	class := func(marks string) string {
		return "\nclass Shop {\n  " + marks + "\n  show(req: any) { return 1; }\n}\nbus.get('/s', new Shop().show);\n"
	}
	for _, tc := range []struct{ name, code string }{
		{"no function returned", "function f(req, res, next) { next(); } // RUN" + plain},
		{"a callback in a returned call", "function f(req, res, next) { // RUN\n  return check(req, () => next());\n}" + plain},
		{"a callback in a returned chain", "function f(req, res, next) { // RUN\n  return check(req).then(() => next());\n}" + plain},
		{"a function inside that is only called", "function f(req, res, next) { // RUN\n  const done = (x) => { next(x); };\n  return done(1);\n}" + plain},
		{"returned function", "function f(a) {\n  return (req, res, next) => next();\n}" + plain},
		{"arrow that returns a function", "const f = (a) => (req, res, next) => next();" + plain},
		{"returned in an object", "function f(a) {\n  return { run(req) { return 1; } };\n}" + plain},
		{"returned in a choice", "function f(a) {\n  return a ? (req) => 1 : null;\n}" + plain},
		{"returned under a second name", "function f(a) {\n  const g = (req) => 1;\n  const h = g;\n  return h;\n}" + plain},
		{"returned by a call that gets its name", "function f(a) {\n  const g = (req) => 1;\n  return wrap(g);\n}" + plain},
		{"returned on an object", "function f(a) {\n  const out = make();\n  out.run = (req) => 1;\n  return out;\n}" + plain},
		{"the result of a call", "function f(a) {\n  return (req, res, next) => next(); // RUN\n}" + called},
		{"the result, by an arrow", "const f = (a) =>\n  (req, res, next) => next(); // RUN" + called},
		{"the result, by name", "function f(a) {\n  function g(req, res, next) { next(); } // RUN\n  return g;\n}" + called},
		{"the result, one of two", "function f(a) {\n  return a ? (req) => 1 : (req) => 2;\n}" + called},
		{"the result, one operand", "function f(a) {\n  return a || ((req) => 2);\n}" + called},
		{"the result, one operand of ??", "function f(a) {\n  return a ?? ((req) => 2);\n}" + called},
		{"the result, a second return", "function f(a) {\n  if (a) { return other; }\n  return (req) => 2;\n}" + called},
		{"the result returns a function too", "function f(a) {\n  return (b) => (req) => 2;\n}" + called},
		{"the promise of a function", "async function f(a) {\n  return (req, res, next) => next();\n}" + called},
		{"the awaited result", "async function f(a) {\n  return (req, res, next) => next(); // RUN\n}\nasync function start() { bus.before(await f('a')); }\nstart();\n"},
		{"the result of a generator", "function* f(a) {\n  yield 1;\n  return (req) => 1;\n}" + called},
		{"a class", "class f { run(req) { return 1; } }" + plain},
		{"decorator", "function f(t: any, k: string, d: any) { d.value = () => 1; }" + class("@f")},
		{"decorator that returns a function", "function f(run: any, context: any) { return (req) => run(req); }" + class("@f")},
		{"decorator that is a call", "function f(name: string) {\n  return (t: any, k: string) => { log(k); };\n}" + class("@f('a')")},
		{"an argument of a decorator", "function f(req, res, next) { next(); } // RUN" + class("@Use(f)")},
		{"an argument of a decorator that returns a function", "function f(a) { return (req) => 1; }" + class("@Use(f)")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code := "import { Bus, Use } from 'quillwire';\nconst bus = new Bus();\n" + tc.code
			r, g, err := RunWithRegistrations(valueFixture(t, map[string]string{"app.ts": code}), "", nil, parse.Options{})
			if err != nil || r == nil {
				t.Fatal(err)
			}
			lines := strings.Split(code, "\n")
			want := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "// RUN") }) + 1
			rows := 0
			for _, row := range g.Rows {
				l := lines[row.Definition.StartLine-1]
				if !strings.Contains(l, "function f(") && !strings.Contains(l, "function* f(") && !strings.HasPrefix(l, "const f ") && !strings.HasPrefix(l, "class f ") {
					continue
				}
				rows++
				got := 0
				if row.Runs != nil {
					got = row.Runs.StartLine
				}
				if got != want {
					t.Errorf("line %d: runs names the function at line %d, want %d\n%s", row.Line.StartLine, got, want, code)
				}
			}
			if rows == 0 {
				t.Fatalf("no row of f\n%s", code)
			}
		})
	}
}
