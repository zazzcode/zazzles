package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const readsHead = aroundFlask + "@app.get('/v0')\ndef v0():\n"

// commandCount counts the command records of the route.
func commandCount(t *testing.T, source string) int {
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
		// The flow notes the name in the statement nonlocal too, as before.
		{"nonlocal in the handler, set on one way", "nonlocal thing\nif kept:\n    thing = 1\nthing.x = request.args['c']", 2},
		{"a name of a class, in its method", "class A:\n    thing = 1\n    def go(self):\n        return thing", 1},
		{"a name of a class, in the class", "class A:\n    thing = 1\n    b = thing", 0},
		{"labels", "x.thing = app.go(thing=1).thing", 0},
		{"the label of a class", "class A(app.b, thing=1):\n    pass", 0},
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
			if got := commandCount(t, readsHead+indent(fmt.Sprintf(code, expr), "    ")+"    return 'x'\n"); got != 1 {
				t.Errorf("%s, %s: %d commands, want 1", form, expr, got)
			}
		}
	}
	if got := commandCount(t, readsHead+"    def later():\n        "+run+"\n    return 'ok'\n"); got != 0 {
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
	r := checkEntries(t, readsHead+"    return '<b>' + (lambda: request.args['c'])()\n", "GET /v0")
	if got := asideGaps(r); got != 1 {
		t.Errorf("%d gaps for the value of the called expression, want 1", got)
	}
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

// TestHeaderAndCallsReadAlone holds who reads what in a header: readHere its value and sources,
// readRest the calls, and a call that uses a default the default.
func TestHeaderAndCallsReadAlone(t *testing.T) {
	const top = "def go(v):\n    os.system(v)\n    return v\nclass Runner:\n    def run(self, v):\n        os.system(v)\ndef each(v):\n    for a in [v]:\n        os.system(a)\n"
	const handler = "@app.get('/v0')\ndef v0():\n    w = request.args['w']\n"
	report := func(lines string) *analysis.AnalysisReport {
		return pythonReport(t, map[string]string{"app.py": aroundFlask + top + handler + indent(lines, "    ")})
	}
	for _, tt := range []struct{ name, lines, want string }{
		// go hands its value to a call that is not followed first, so nothing is credited.
		{"a default through a helper", "def h(a=go(int(w))):\n    return a\nreturn '<b>' + str(h())", "unknown"},
		{"a default used in both branches", "def h(a=go(int(w))):\n    return a\nif w:\n    y = h()\nelse:\n    y = h()\nreturn '<b>' + str(y)", "unknown"},
		{"a default that is not used", "def h(a=go(w)):\n    return a\nreturn '<b>' + w", "raw"},
		{"a mark", "@other(go(w))\ndef h():\n    pass\nreturn '<b>' + w", "raw"},
		{"a value that a default was given first", "def h(a=go(w)):\n    return a\nh()\nreturn '<b>' + w", "unknown"},
	} {
		pages := usesOf(report(tt.lines), "xss_candidate", "")
		if len(pages) != 1 || pages[0].XSS.Protection != tt.want {
			t.Errorf("%s: %d pages, want one that is %s", tt.name, len(pages), tt.want)
		} else if tt.name == "a default through a helper" && !slices.ContainsFunc(pages[0].Context, func(e analysis.Evidence) bool {
			return e.Kind == "helper_definition" && strings.HasPrefix(e.Text, "def go")
		}) {
			t.Errorf("%s: the page does not name go", tt.name)
		}
	}

	// A call reads a default as before, with its record, and at the place of the def.
	for _, lines := range []string{"def h(a=lambda w: go(w)):\n    return a\nh()", "def h(a=go(w)):\n    return a\nw = 'a'\nh()", "def h(a=go(w)):\n    return a\ndef one():\n    def two():\n        return h()\n    return two()\none()"} {
		found := commandRoutes(report(lines))["/v0"]
		if len(found) != 1 || len(found[0].Dependencies) != 1 || len(found[0].CallPath) != 1 {
			t.Errorf("%s\n%d commands, want one with the request value, on the path of the def", lines, len(found))
		}
	}

	// Only the reading by the call has the values of a lambda, so readRest hides nothing here.
	for _, tt := range []struct{ name, lines, gap string }{
		{"an import of the handler", "import os as o\ndef h(a=lambda w: o.system(w)):\n    return a\nh()", ""},
		{"a def in a loop", "for i in w:\n    def h(a=lambda w: go(w)):\n        return a\n    h()", "python_loop_unresolved"},
		{"a def before a loop", "def h(a=lambda w: go(w)):\n    return a\nfor i in w:\n    h()", ""},
	} {
		found := commandRoutes(report(tt.lines + "\nreturn 'x'"))["/v0"]
		if len(found) != 1 || len(found[0].Dependencies) != 1 {
			t.Errorf("%s: %d commands, want one with the request value", tt.name, len(found))
		} else if got := gapKind(found[0].Gaps, "python_loop_unresolved"); got != (tt.gap != "") {
			t.Errorf("%s: a gap of the loop: %t", tt.name, got)
		}
	}

	// readHere leaves nothing behind but the inputs: go keeps its own entry, a method that it meets
	// is not noted, and a failure in it takes no record that was finished.
	r := report("print('x')\ny = {**go(w)}\nreturn 'x'")
	if got := strings.Join(functionCommands(r), " "); !strings.Contains(got, "function go ") {
		t.Errorf("commands of %q, want go", got)
	}
	r = report("def h(a=request.form['r']):\n    pass\nreturn 'x'")
	if !slices.ContainsFunc(r.InvocationContexts, func(c analysis.InvocationContext) bool { return len(c.Inputs) == 2 }) {
		t.Error("the request value in a header is no input of the route")
	}
	r = report(strings.Repeat("def h(a=Runner().run(w)):\n    pass\n", methodCalls-4) + strings.Repeat("Runner().run(w)\n", 5) + "return 'x'")
	if gapKind(r.Gaps, "work_limit") {
		t.Error("a method in a header takes from the limit of the statements")
	}
	pythonStatementHook = func(m *pythonModule, n *sitter.Node) {
		if pyText(m, n) == "BOOM" {
			panic("boom")
		}
	}
	defer func() { pythonStatementHook = nil }()
	r, err := Analyze(pythonFixture(t, map[string]string{"app.py": aroundFlask + handler + "    def fails():\n        BOOM\n    os.system(w)\n    def h(a=fails()):\n        pass\n"}), "")
	if err != nil {
		t.Fatal(err)
	}
	if got := len(commandRoutes(r)["/v0"]); got != 1 {
		t.Errorf("%d commands after a failure in a header, want 1", got)
	}
	pythonStatementHook = nil

	// A request value in a header is an input of the route, wherever it stands.
	for _, code := range []string{"def h(a=%s):\n    pass", "@(%s)\ndef h():\n    pass", "@other\ndef h(a=%s):\n    pass", "class A(%s):\n    pass", "class A(x, m=%s):\n    pass", "@(%s)\nclass A:\n    pass", "kept[%s] = 1", "(a, kept[%s]) = 1, 2"} {
		read := 0
		for _, u := range report(fmt.Sprintf(code, "request.args['r']") + "\nreturn 'x'").Uses {
			if u.Kind == "input_validation_candidate" {
				read++
			}
		}
		if read != 2 { // w is the other one
			t.Errorf("%s: %d inputs, want 2", code, read)
		}
	}

	// A header that nobody uses leaves the entry of the function that it calls, and has the limit
	// of the calls that are read alone.
	job := func(lines string) *analysis.AnalysisReport {
		return pythonReport(t, map[string]string{"job.py": "import os\n" + top + "def job(w):\n" + indent(lines, "    ")})
	}
	if got := strings.Join(functionCommands(job("def h(a=go(w)):\n    pass")), " "); !strings.Contains(got, "function go ") {
		t.Errorf("commands of %q, want go", got)
	}
	for _, calls := range []int{methodCalls, methodCalls + 1} {
		r := report(strings.Repeat("def h(a=go(w)):\n    pass\n", calls) + "return 'x'")
		if got, cut := len(commandRoutes(r)["/v0"]), gapKind(r.Gaps, "work_limit"); got != methodCalls || cut != (calls > methodCalls) {
			t.Errorf("%d headers: %d commands, limit %t", calls, got, cut)
		}
	}
}

// asideGaps counts the gaps of the route for a value that readAside leaves out.
func asideGaps(r *analysis.AnalysisReport) (gaps int) {
	for _, e := range r.Entries {
		for _, g := range e.Gaps {
			if e.HTTP != nil && strings.HasPrefix(g.Detail, "The value of an unpacked mapping") {
				gaps++
			}
		}
	}
	return gaps
}

// TestDefaultStateAtCall holds which state a default that a call uses has: names, conditions and
// gaps of the def, imports and nested calls of the call. Nothing of the def says more about a value
// below the call than the code there does, and a record keeps the gaps that are its own.
func TestDefaultStateAtCall(t *testing.T) {
	const top = "def shell(v):\n    os.system(v)\n    return v\ndef clean(v):\n    if not v.isalnum():\n        raise ValueError(v)\n    return v\ndef each(v):\n    for a in [v]:\n        os.system(a)\n"
	const handler = "@app.get('/v0')\ndef v0():\n    w = request.args['w']\n    z = request.args['z']\n"
	const label = "if w in ('a', 'b'):\n    def label(kind='x'):\n        return kind\n"
	const deep = "def one():\n    def two():\n        return h()\n    return two()\none()\n"
	report := func(lines string) *analysis.AnalysisReport {
		return pythonReport(t, map[string]string{"app.py": aroundFlask + top + handler + indent(lines, "    ") + "    return 'x'\n"})
	}

	for _, tt := range []struct{ name, lines string }{
		{"the condition around the def", label + "else:\n    def label(kind='none'):\n        return kind\ny = label()\nos.system(w)"},
		{"a def under one condition", label + "y = label()\nos.system(w)"},
		{"a check in a default that is too deep", "def h(a=clean(w)):\n    return a\n" + deep + "shell(z)"},
		{"a module imported below the def", "def h(cb=lambda: o.system(w)):\n    return cb()\nimport os as o\nh()"},
		{"a function imported below the def", "def h(cb=lambda: system(w)):\n    return cb()\nfrom os import system\nh()"},
	} {
		found := commandRoutes(report(tt.lines))["/v0"]
		if len(found) != 1 || commandProtection(found[0]) != "raw" {
			t.Errorf("%s: %d commands, want one that is raw", tt.name, len(found))
		}
	}

	if got := len(commandRoutes(report("def h(a=lambda w: (each(w), 1)):\n    return a\n" + deep))["/v0"]); got != 0 {
		t.Errorf("%d commands of a default below the limit of nested calls, want none", got)
	}

	// The value of ** and of a called expression leaves a gap, and the page keeps its other values.
	for _, tt := range []struct {
		value string
		gaps  int
	}{{"{**shell(w)}", 1}, {"shell(w)()", 1}, {"{'k': 'v', **{}}", 0}, {"other()()", 0}} {
		r := report("y = " + tt.value + "\nreturn '<b>' + str(y) + z")
		if pages := usesOf(r, "xss_candidate", ""); len(pages) != 1 || pages[0].XSS.Protection != "raw" {
			t.Errorf("%s: %d pages, want one that is raw", tt.value, len(pages))
		}
		if got := asideGaps(r); got != tt.gaps {
			t.Errorf("%s: %d gaps, want %d", tt.value, got, tt.gaps)
		}
		if got := asideGaps(report("y = " + tt.value + "\nreturn '<b>' + str(y)")); got != tt.gaps {
			t.Errorf("%s, alone in the page: %d gaps, want %d", tt.value, got, tt.gaps)
		}
	}

	// What gets the value after the def, and a second call, say nothing about the default.
	for name, found := range map[string][]analysis.CandidateUse{
		"a call after the def": usesOf(report("def h(a=open(w)):\n    return a\nopaque(w)\nh()"), "path_traversal_candidate", ""),
		"a second call":        commandRoutes(report("def h(a=[*shell(w)]):\n    return a\nh()\ny = h()"))["/v0"],
	} {
		if len(found) != 1 || gapKind(found[0].Gaps, "input_helper_unresolved") {
			t.Errorf("%s: %d records, want one without a gap of another call", name, len(found))
		}
	}
}
