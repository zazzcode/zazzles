package langpy

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const readsHead = aroundFlask + "@app.get('/v0')\ndef v0():\n"

// commandsOf counts the command records of the route.
func commandsOf(t *testing.T, source string) int {
	t.Helper()
	return len(commandRoutes(pythonReport(t, map[string]string{"app.py": source}))["/v0"])
}

// TestDefinitionReadsIssue holds the program of the issue: each route has a gap that names thing.
func TestDefinitionReadsIssue(t *testing.T) {
	for name, body := range map[string]string{
		"class base":   "class A(thing):\n            pass\n        A().go(request.args['c'])",
		"except":       "try:\n            os.stat('t')\n        except thing:\n            pass",
		"attribute":    "thing.x = request.args['c']",
		"key":          "d = {}\n        d[thing] = request.args['c']",
		"decorator":    "@thing\n        def inner():\n            return 1\n        str(inner())",
		"default":      "def inner(a=thing):\n            return a",
		"default call": "def inner(a=thing(request.args['c'])):\n            return a",
		"control":      "thing.go(request.args['c'])",
	} {
		t.Run(name, func(t *testing.T) {
			r := checkEntries(t, around(aroundFlask, "thing", "", "        "+body+"\n        return 'x'\n", ""), "GET /v0")
			if got := routeGaps(r, "thing"); got != 1 {
				t.Errorf("%d gaps for thing, want 1", got)
			}
		})
	}
}

// TestNameReadScopes holds whose name a read is: a gap only where it is the one of the function
// around the handler.
func TestNameReadScopes(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		want       int
	}{
		{"set in the handler", "thing = 1\nx = thing", 0},
		{"a parameter of a function inside", "def inner(thing):\n    return thing", 0},
		{"a parameter, and the default that it hides", "def inner(thing=thing):\n    return thing", 1},
		{"a parameter with a type", "def inner(*, thing: int = 1):\n    return thing", 0},
		// The flow has no scope of its own for these. It notes the variable too, as before.
		{"a parameter of a lambda", "x = lambda *thing: [thing]", 2},
		{"the variable of a comprehension", "x = [thing for thing in 'ab']", 2},
		{"what the first loop goes over", "x = {thing for thing in thing}", 3},
		{"a comprehension in a function inside", "def inner():\n    return [thing for thing in 'ab']", 0},
		{"what its first loop goes over", "def inner():\n    return [thing for thing in thing]", 1},
		{"a local of a function inside", "def inner():\n    for thing, b in []:\n        thing.go()", 0},
		{"a caught exception", "def inner():\n    try:\n        pass\n    except OSError as thing:\n        thing.go()", 0},
		{"an import inside", "def inner():\n    import thing.b\n    thing.go()", 0},
		{"a captured value", "def inner(a):\n    match a:\n        case [thing, *b]:\n            thing.go()\n        case str() as thing:\n            pass", 0},
		{"a type parameter", "def inner[thing]():\n    return thing", 0},
		{"global inside", "def inner():\n    global thing\n    thing.go()", 0},
		{"nonlocal inside", "def inner():\n    nonlocal thing\n    thing.go()", 1},
		{"a name of a class, in its method", "class A:\n    thing = 1\n    def go(self):\n        return thing", 1},
		{"a name of a class, in the class", "class A:\n    thing = 1\n    b = thing", 0},
		{"labels", "x.thing = app.go(thing=1).thing", 0},
		{"only set", "[thing.x for a in 'ab']\ndef other():\n    with app as thing:\n        pass", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": around(aroundFlask, "thing", "", indent(tt.body, "        "), "")})
			if got := routeGaps(r, "thing"); got != tt.want {
				t.Errorf("%d gaps, want %d", got, tt.want)
			}
		})
	}
}

// TestNameSetAgain holds a name of the handler that a function inside reads and that is set again
// after that function is made: the flow reads the function with the first value, so a gap says so.
func TestNameSetAgain(t *testing.T) {
	const first, again = "name = 'public'\n", "name = request.args['q']\n"
	for _, tt := range []struct {
		name, body string
		want       int
	}{
		{"a lambda as a default", first + "def inner(cb=lambda: name):\n    return cb()\n" + again + "return '<b>' + inner()", 1},
		{"a function", first + "def inner():\n    return name\n" + again + "return '<b>' + inner()", 1},
		{"a function in a function", first + "def inner():\n    def deep():\n        return name\n    return deep()\n" + again + "return '<b>' + inner()", 1},
		{"set by another function", first + "def inner():\n    return name\ndef change():\n    nonlocal name\n    name = request.args['q']\nchange()\nreturn '<b>' + inner()", 1},
		{"the value of a default is the first one", first + "def inner(a=name):\n    return a\n" + again + "return '<b>' + inner()", 0},
		{"set before", first + again + "def inner():\n    return name\nreturn '<b>' + inner()", 0},
		{"set once, below", "def inner():\n    return name\n" + again + "return '<b>' + inner()", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": readsHead + indent(tt.body, "    ")})
			if got := routeGaps(r, "name"); got != tt.want {
				t.Errorf("%d gaps, want %d", got, tt.want)
			}
		})
	}
	checkEntries(t, readsHead+"    name = request.args['q']\n    def inner(a=name):\n        return a\n    name = 'public'\n    return '<b>' + inner()\n", "GET /v0 xss=raw")
}

// TestDefinitionHeader holds that what a def or a class computes where it stands is read there
// once, like the same expression in an assignment, whether the function runs or not.
func TestDefinitionHeader(t *testing.T) {
	const run = "os.system(request.args['c'])"
	for _, expr := range []string{
		run, "[" + run + "]", "{" + run + ": 1}", "{'a': " + run + "}", "{**thing(" + run + ")}", "thing(" + run + ")",
		"list(" + run + " for x in [1])", "list((" + run + " for x in [1]))", "(list)(" + run + " for x in [1])", "(x for x in items(" + run + "))",
		"lambda x=" + run + ": x", "(lambda: " + run + ")()", "((lambda: " + run + "))()", "thing(" + run + ")()",
		// The flow reads the body of a lambda and of a generator where it stands. It does not
		// follow when they run, so a command is also recorded for one that never does.
		"lambda: " + run, "lambda: lambda: " + run, "(" + run + " for x in xs)",
	} {
		for form, code := range map[string]string{
			"an assignment":            "a = %s",
			"a default":                "def inner(a=%s):\n    pass",
			"a default with a type":    "def inner(b, a: int = %s):\n    pass",
			"a default by name":        "def inner(*, a=%s):\n    pass",
			"a default, called":        "def inner(a=%s):\n    return a\nstr(inner())",
			"a default, called twice":  "def inner(a=%s):\n    return a\ninner()\nstr(inner())",
			"a default, given a value": "def inner(a=%s):\n    return a\nstr(inner('ok'))",
			"a default below a mark":   "@other\ndef inner(a=%s):\n    pass",
			"an argument of a mark":    "@other(%s)\ndef inner():\n    pass",
			"an argument of a base":    "class A(other(%s)):\n    pass",
			"a keyword of a class":     "class A(other, a=%s):\n    pass",
			"a key that is set":        "x[%s], b = 1, 2",
		} {
			if got := commandsOf(t, readsHead+indent(fmt.Sprintf(code, expr), "    ")+"    return 'x'\n"); got != 1 {
				t.Errorf("%s, %s: %d commands, want 1", form, expr, got)
			}
		}
	}
	if got := commandsOf(t, readsHead+"    def later():\n        "+run+"\n    return 'ok'\n"); got != 0 {
		t.Errorf("%d commands of a function that is not called, want none", got)
	}
}

// TestDefaultThatRunsLater holds what is said of a default that runs when it is called: grouping
// changes nothing, the command stays, and a value that goes through it counts as not resolved.
func TestDefaultThatRunsLater(t *testing.T) {
	const run = "os.system(request.args['c'])"
	for _, tt := range []struct{ expr, body, end string }{
		{"lambda: lambda: " + run, "cb()()", "inner()"}, {"lambda: lambda: " + run, "(cb())()", "inner()"},
		{"lambda: lambda: " + run, "cb()", "inner()()"}, {"lambda: " + run, "cb()", "inner()"}, {"lambda: " + run, "(cb)()", "inner()"},
		{"(" + run + " for x in [1])", "list(cb)", "inner()"}, {"(" + run + " for x in [1])", "list(str(cb))", "inner()"},
	} {
		r := pythonReport(t, map[string]string{"app.py": readsHead + "    def inner(cb=" + tt.expr + "):\n        return " + tt.body + "\n    return str(" + tt.end + ")\n"})
		if got := len(commandRoutes(r)["/v0"]); got != 1 {
			t.Errorf("%s, %s: %d commands, want 1", tt.expr, tt.body, got)
		}
		for _, u := range usesOf(r, "xss_candidate", "") {
			if u.XSS.Protection != "unknown" {
				t.Errorf("%s, %s: %s, want unknown", tt.expr, tt.body, u.XSS.Protection)
			}
		}
	}
	checkEntries(t, readsHead+"    return '<b>' + (lambda: request.args['c'])()\n", "GET /v0 xss=unknown")
}

// TestDefinitionHeaderLimit holds that the calls in a header take none from the limit of helper
// calls of the statements below: their records stay.
func TestDefinitionHeaderLimit(t *testing.T) {
	source := aroundFlask + "def run(c):\n    for a in [c]:\n        os.system(a)\n@app.get('/v0')\ndef v0():\n    def inner(a=[" + strings.Repeat("run('x'), ", 30) + "]):\n        pass\n" +
		"    x[" + strings.Repeat("run('x'), ", 30) + "] = 1\n    run(request.args['c'])\n    return 'x'\n"
	r := pythonReport(t, map[string]string{"app.py": source})
	fromRequest := func(u analysis.CandidateUse) bool { return len(u.Dependencies) > 0 }
	for _, u := range commandRoutes(r)["/v0"] {
		if fromRequest(u) {
			return
		}
	}
	t.Error("the command below the header is lost")
}
