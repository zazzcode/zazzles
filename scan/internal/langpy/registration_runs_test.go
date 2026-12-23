package langpy

import (
	"slices"
	"strings"
	"testing"
)

// TestRowRuns is the table "Which function runs" of contract 07 section 4 for Python. Each
// case is a program whose one row of the function f names, in runs, the function that starts
// at the line with the comment RUN, or none when no line has it.
func TestRowRuns(t *testing.T) {
	const plain, called = "\nbus.before(f)\n", "\nbus.before(f('a'))\n"
	mark := func(marks ...string) string {
		return "\n@bus.get('/c')\n" + strings.Join(marks, "\n") + "\ndef cart(req):\n    return 'c'\n"
	}
	// over and drop give a mark up above f, whose body is up's; below drop nothing is proved.
	above := func(f, up string) string {
		return f + "\n    return g\ndef up(view):\n    " + up + mark("@up", "@f")
	}
	over := func(up string) string {
		return above("def f(view):\n    def g(req): # RUN\n        return view(req)", up)
	}
	drop := func(up string) string { return above("def f(view):\n    def g(req):\n        return view(req)", up) }
	for _, tc := range []struct{ name, code string }{
		// A plain line that hands f over.
		{"no function returned", "def f(req): # RUN\n    return None" + plain},
		{"a helper inside, called", "def f(req): # RUN\n    def g(v):\n        return v\n    return g(req)" + plain},
		{"a function in the arguments of a returned call", "def f(req): # RUN\n    return later(lambda: req)" + plain},
		{"a parameter returned", "def f(view): # RUN\n    return view" + plain},
		{"a function inside that is not returned", "def f(req): # RUN\n    def g():\n        return 1\n    later(g)\n    return req" + plain},
		{"returned by name", "def f(view):\n    def g(req):\n        return view(req)\n    return g" + plain},
		{"returned lambda", "def f(view):\n    return lambda req: view(req)" + plain},
		{"returned by the result of a call that gets it", "def f(view):\n    return wraps(view)(lambda req: 1)" + plain},
		{"returned in a branch", "def f(view):\n    def g(req):\n        return 1\n    if view:\n        return g\n    return view" + plain},
		{"returned in a list", "def f(view):\n    return [lambda req: 1]" + plain},
		{"returned by a call that gets its name", "def f(view):\n    def g(req):\n        return 1\n    return wrap(g, view)" + plain},
		{"returned under a second name", "def f(view):\n    def g(req):\n        return 1\n    h = k = g\n    return k" + plain},
		{"returned as a class with a method", "def f(view):\n    class W(Base):\n        def __call__(self, req):\n            return 1\n    return W" + plain},
		{"returned on an object", "def f(view):\n    out = make()\n    out.run = lambda req: 1\n    return out" + plain},
		{"yielded", "def f(view):\n    def g(req):\n        return 1\n    yield g" + plain},
		{"a class", "class f:\n    def __call__(self, req):\n        return 1" + plain},
		// A plain line that hands over what a call of f returns.
		{"the result of a call", "def f(name):\n    def g(req): # RUN\n        return name\n    return g" + called},
		{"the result, by a lambda", "def f(name):\n    return (\n        lambda req: name) # RUN" + called},
		{"the result, after an empty return", "def f(name):\n    if not name:\n        return\n    def g(req): # RUN\n        return name\n    return g" + called},
		{"the result returns a function too", "def f(name):\n    def g(view):\n        def h(req):\n            return 1\n        return h\n    return g" + called},
		{"the result, one of two", "def f(name):\n    return (lambda req: 1) if name else (lambda req: 2)" + called},
		{"the result, one operand", "def f(name):\n    return name or (lambda req: 2)" + called},
		{"the result, a second return", "def f(name):\n    def g(req):\n        return 1\n    if name:\n        return None\n    return g" + called},
		{"the result, by name and a choice", "def f(name):\n    def g(req):\n        return 1\n    return g if name else name" + called},
		{"the result of an async function", "async def f(name):\n    def g(req):\n        return 1\n    return g" + called},
		{"the awaited result", "async def f(name):\n    def g(req): # RUN\n        return 1\n    return g\nasync def start():\n    bus.before(await f('a'))\n"},
		{"the result of a generator", "def f(name):\n    def g(req):\n        return 1\n    yield 1\n    return g" + called},
		// A mark by its own name.
		{"mark", "def f(view):\n    def g(req): # RUN\n        return view(req)\n    return g" + mark("@f")},
		{"mark whose function returns a function too", "def f(view):\n    def g(req): # RUN\n        def h():\n            return view(req)\n        return h\n    return g" + mark("@f")},
		{"mark that is a call", "def f(name):\n    def m(view):\n        def g(req): # RUN\n            return view(req)\n        return g\n    return m" + mark("@f('c')")},
		{"mark that returns the marked function", "def f(view):\n    log(view)\n    return view" + mark("@f")},
		{"mark that returns a call", "def f(view):\n    def g(req):\n        return view(req)\n    return wrap(g)" + mark("@f")},
		{"mark that returns nothing", "def f(view):\n    log(view)" + mark("@f")},
		{"mark that returns one of two", "def f(view):\n    def g(req):\n        return view(req)\n    if view:\n        return view\n    return g" + mark("@f")},
		{"mark that is a call and returns its own function", "def f(name):\n    def m(view):\n        return view\n    return m" + mark("@f('c')")},
		{"mark that is async", "async def f(view):\n    def g(req):\n        return view(req)\n    return g" + mark("@f")},
		{"mark on a class", "def f(view):\n    def g(req):\n        return view(req)\n    return g\n@f\nclass Shop:\n    def get(self, req):\n        return 1\nbus.mount('/s', Shop)\n"},
		{"mark that gets itself", "def f(view):\n    def g(req):\n        return view(req)\n    return g" + mark("@f(f(1))")},
		// What the mark above does with the function below it.
		{"below a mark of a package", "def f(view):\n    def g(req): # RUN\n        return view(req)\n    return g" + mark("@policy.need", "@f")},
		{"below a mark that calls it", "def f(view):\n    def g(req): # RUN\n        return view(req)\n    return g\ndef up(view):\n    return lambda req: view(req)" + mark("@up", "@f")},
		{"below a mark that returns it", "def f(view):\n    def g(req): # RUN\n        return view(req)\n    return g\ndef up(view):\n    if view:\n        return view\n    return view" + mark("@up", "@f")},
		{"below a mark that uses it in a callback", over("def h(req):\n        return retry(lambda: view(req))\n    return h")},
		{"below a mark that uses it in a function that it calls", over("def h(req):\n        def go():\n            return view(req)\n        return go()\n    return h")},
		{"below a mark that returns a package's wrapper", over("def h(req):\n        return view(req)\n    return wraps(view)(h)")},
		{"below a mark with a function that it never uses", drop("def h(req):\n        def go():\n            return view(req)\n        return 1\n    return h")},
		{"below a mark that reads a member of it", drop("def h(req):\n        log(view.__name__)\n        return 1\n    return h")},
		{"below a mark whose function has it as a mark's argument only", drop("def h(req):\n        @wraps(view)\n        def go():\n            return 1\n        return go()\n    return h")},
		{"below a mark whose function returns a function that uses it", drop("def h(req):\n        def later():\n            return view(req)\n        return later\n    return h")},
		{"below a mark whose function names another one so", drop("def h(view):\n        return view(1)\n    return h")},
		{"below a mark whose function hands it to a call for another one", drop("def h(req):\n        def later(r):\n            return 1\n        return wraps(view)(later)\n    return h")},
		{"below a mark that returns a list with a function by its name", drop("def h(req):\n        return view(req)\n    return [h]")},
		{"below a mark that returns a list", drop("return [lambda req: view(req)]")},
		{"below a mark that returns a call of it", drop("return other(view)")},
		{"below a mark that wraps a function that drops it", drop("def h(req):\n        return 1\n    return wraps(view)(h)")},
		{"an argument of a mark below a mark that drops the function", "def f(req):\n    return 1\ndef up(view):\n    return lambda req: 1" + mark("@up", "@policy.use(f)")},
		{"a marked function handed over", "def up(view):\n    return lambda req: view(req)\n@up\ndef f(req): # RUN\n    return 1" + plain},
		{"a function handed over with a mark that drops it", "def up(view):\n    return lambda req: 1\n@up\ndef f(req):\n    return 1" + plain},
		{"below a mark that drops it", "def f(view):\n    def g(req):\n        return view(req)\n    return g\ndef up(view):\n    log(view)\n    return lambda req: 1" + mark("@up", "@f")},
		{"below a call that drops it", "def f(view):\n    def g(req):\n        return view(req)\n    return g\ndef up(name):\n    return lambda view: lambda req: name" + mark("@up('c')", "@f")},
		{"below a mark that returns another function", "def f(view):\n    def g(req):\n        return view(req)\n    return g\ndef other(req):\n    return 1\ndef up(view):\n    log(view)\n    return other" + mark("@up", "@f")},
		{"below a class of the project", "def f(view):\n    def g(req):\n        return view(req)\n    return g\nclass Up:\n    pass" + mark("@Up", "@f")},
		{"above a mark that drops the function", "def f(view):\n    def g(req): # RUN\n        return view(req)\n    return g\ndef up(view):\n    return lambda req: 1" + mark("@f", "@up")},
		// A value in the arguments of a mark, and a mark on an object, are plain lines.
		{"an argument of a mark", "def f(req): # RUN\n    return 1" + mark("@policy.use(f)")},
		{"an argument of a mark that returns a function", "def f(view):\n    def g(req):\n        return view(req)\n    return g" + mark("@policy.use(f)")},
		{"marked by a call on an object", "@bus.before\ndef f(req): # RUN\n    return 1\n"},
		{"marked by a call on an object, returns a function", "@bus.before\ndef f(view):\n    return lambda req: 1\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code := "from quillwire import Pipeline, policy\nbus = Pipeline()\n" + tc.code
			inv, err := testInventory(pythonFixture(t, map[string]string{"app.py": code}))
			if err != nil {
				t.Fatal(err)
			}
			_, g, err := RunWithRegistrations(inv, "", nil)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(code, "\n")
			want := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "# RUN") }) + 1
			rows := 0
			for _, row := range g.Rows {
				if l := lines[row.Definition.StartLine-1]; !strings.Contains(l, "def f(") && !strings.HasPrefix(l, "class f") {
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
