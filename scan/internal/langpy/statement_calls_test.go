package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// routeCommands scans a program and returns the sources that reach a command under its route,
// or "none". methodRecords checks that nothing of the earlier reading is gone.
func routeCommands(t *testing.T, files map[string]string) (string, *analysis.AnalysisReport) {
	t.Helper()
	_, r := methodRecords(t, files)
	return commandsOf(r), r
}

func commandsOf(r *analysis.AnalysisReport) string {
	route := map[string]bool{}
	for _, e := range r.Entries {
		route[e.ID] = e.HTTP != nil
	}
	var out []string
	for _, u := range r.Uses {
		if !route[u.EntryID] || u.Kind != "command_execution_candidate" {
			continue
		}
		if len(u.Dependencies) == 0 {
			out = append(out, "nothing")
		}
		for _, d := range u.Dependencies {
			out = append(out, d.Source.Text)
		}
	}
	slices.Sort(out)
	if len(out) == 0 {
		return "none"
	}
	return strings.Join(slices.Compact(out), ",")
}

// inView is a route that runs lines with the request value w. go runs a command with its argument.
func inView(lines string) map[string]string {
	return map[string]string{"main.py": `import os
from flask import Flask, request
from elsewhere import thing
site = Flask(__name__)
kept = {}
table = {'a': 'x', 'b': 'y'}

def go(v):
    os.system(v)
    return v

class Tool:
    def run(self, v):
        os.system(v)

@site.get('/x')
def view():
    w = request.args['w']
    p = 'a'
    ` + strings.ReplaceAll(strings.TrimSpace(lines), "\n", "\n    ") + `
    return 'ok'
`}
}

func TestEachCallOfAStatementIsRead(t *testing.T) {
	const reached = "request.args"
	for _, c := range []struct{ name, lines, want string }{
		{"assignment", "y = go(w)", reached},
		{"key written", "kept[go(w)] = 1", reached},
		{"key read", "y = kept[go(w)]", reached},
		{"key deleted", "del kept[go(w)]", reached},
		{"key changed", "kept[go(w)] += 1", reached},
		{"key among targets", "kept[go(w)], y = 1, 2", reached},
		{"key in a key", "kept[thing(kept[go(w)])] = 1", reached},
		{"key of a loop target", "for kept[go(w)] in w: pass", reached},
		{"key of a with target", "with thing(w) as kept[go(w)]: pass", reached},
		{"key in an argument", "thing(kept[go(w)])", reached},
		{"key returned", "return kept[go(w)]", reached},
		{"attribute target", "go(w).x = 1", reached},
		{"slice", "y = w[go(w):]", reached},
		{"dictionary key", "y = {go(w): 1}", reached},
		{"dictionary unpacked", "y = {**go(w)}", reached},
		{"list unpacked", "y = [*go(w)]", reached},
		{"set unpacked", "y = {*go(w)}", reached},
		{"operation in an unpacked list", "y = [*os.popen(w)]", reached},
		{"parentheses", "y = (go)(w)", reached},
		{"parentheses unpacked", "y = [*(go)(w)]", reached},
		{"operation in parentheses", "(os.system)(w)", reached},
		{"result called", "go(w)()", reached},
		{"lambda called", "(lambda: go(w))()", reached},
		{"while", "while go(w): break", reached},
		{"except", "try:\n    thing()\nexcept go(w):\n    pass", reached},
		{"finally", "try:\n    pass\nfinally:\n    kept[go(w)] = 1", reached},
		{"default value", "def h(a=go(w)): pass", reached},
		{"default value of a lambda", "kept[lambda a=go(w): a] = 1", reached},
		{"decorator", "@go(w)\ndef h(): pass", reached},
		{"base class", "class H(go(w)): pass", reached},
		{"class body", "class H:\n    y = go(w)", reached},
		{"key in an elif", "if thing():\n    pass\nelif kept[go(w)]:\n    pass", reached},
		{"key in a condition", "if kept[go(w)]: pass", reached},
		{"operation in a key", "kept[os.system(w)] = 1", reached},
		{"method in a key", "kept[Tool().run(w)] = 1", reached},
		{"key in a function that is called", "def h():\n    kept[go(w)] = 1\nh()", reached},
		{"key in a comprehension", "y = [kept[go(q)] for q in w]", reached},
		{"key in a lambda", "thing(lambda q: kept[go(w)])", reached},
		{"raise", "raise kept[go(w)]", reached},
		{"what a comprehension goes over", "y = [1 for w in kept[go(w)]]", reached},
		{"beside the default value of a lambda", "kept[lambda a=w: go(w)] = 1", reached},
		{"default value of a lambda in a key", "kept[thing(lambda w=go(w): 1)] = 1", reached},
		{"value from before the assignment", "w = kept[go(w)]", reached},

		{"a constant", "kept[go('a')] = 1", "nothing"},
		{"value from after the assignment", "w = 'a'\nkept[go(w)] = 1", "nothing"},
		{"name of a lambda", "kept[lambda w: go(w)] = 1", "nothing"},
		{"name of a lambda around", "thing(lambda w: kept[go(w)])", "nothing"},
		{"name of a comprehension", "y = kept[[go(w) for w in ['a']][0]]", "nothing"},
		{"name of a comprehension around", "y = [kept[go(w)] for w in ['a']]", "nothing"},
		{"name of a lambda in a call", "kept[thing(lambda w: go(w))] = 1", "nothing"},
		{"name of a comprehension in a call", "kept[thing([go(w) for w in ['a']])] = 1", "nothing"},
		{"type", "y: go(w) = 1", "none"},
		{"function that nobody calls", "def h():\n    kept[go(w)] = 1", "none"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, _ := routeCommands(t, inView(c.lines))
			if got == "none" && c.want == "nothing" {
				got = c.want // an operation without a source needs no record
			}
			if got != c.want {
				t.Errorf("%s: a command gets %s, want %s", c.lines, got, c.want)
			}
		})
	}
}

// Another import of the function gives the entry its limit wherever the call stands.
func TestUncertainImportInEachPlace(t *testing.T) {
	for _, line := range []string{"y = go(w)", "kept[go(w)] = 1", "y = {**go(w)}", "y = (go)(w)", "y = [*go(w)]"} {
		files := inView(line)
		files["main.py"] = strings.Replace(files["main.py"], "def go(v):\n    os.system(v)\n    return v\n", "try:\n    from first import go\nexcept ImportError:\n    from second import go\n", 1)
		files["first.py"] = "import os\ndef go(v):\n    return v\n"
		files["second.py"] = "import os\ndef go(v):\n    os.system(v)\n    return v\n"
		// The gap goes on the entry and each of its records, so these lines do change.
		r, err := Analyze(pythonFixture(t, files), "")
		if err != nil {
			t.Fatal(err)
		}
		got, found := commandsOf(r), false
		for _, e := range r.Entries {
			found = found || e.HTTP != nil && slices.ContainsFunc(e.Gaps, uncertainImport)
		}
		if got != "request.args" || !found {
			t.Errorf("%s: a command gets %s, uncertain import: %v", line, got, found)
		}
	}
}

// A function that is read on its own reads the same places.
func TestPlacesInAFunctionWithoutARoute(t *testing.T) {
	_, r := methodRecords(t, map[string]string{"job.py": "import os\nkept = {}\ndef go(v):\n    os.system(v)\n    return v\ndef job(name):\n    kept[go(name)] = 1\n    kept[os.system(name)] = 1\n"})
	name := map[string]string{}
	for _, e := range r.Entries {
		name[e.ID] = e.Name
	}
	var got []string
	for _, u := range r.Uses {
		if u.Kind == "command_execution_candidate" {
			got = append(got, fmt.Sprintf("%s: line %d", name[u.EntryID], u.Sink.Span.StartLine))
		}
	}
	slices.Sort(got)
	want := "function go (job.py:3): line 4, function job (job.py:6): line 4, function job (job.py:6): line 8"
	if strings.Join(got, ", ") != want {
		t.Errorf("commands: %s\nwant: %s", strings.Join(got, ", "), want)
	}
}

// What a function reads here takes nothing from the limit of its other calls, which methodRecords
// would show, and the handler of a route can be a lambda.
func TestPlacesTakeNoLimitOfOtherCalls(t *testing.T) {
	methodRecords(t, map[string]string{"job.py": "import os\nkept = {}\ndef go(v):\n    os.system(v)\ndef last(v):\n    for c in v:\n        os.popen(c)\ndef job(name):\n" + strings.Repeat("    kept[go(name)] = 1\n", methodCalls) + "    last(name)\n"})
	files := inView("pass")
	files["main.py"] += "\nsite.add_url_rule('/y', 'y', lambda: {go(request.args['w']): 1})\n"
	if got, _ := routeCommands(t, files); got != "request.args" {
		t.Errorf("a lambda as handler: %s", got)
	}
}

func TestLimitOfCallsReadAlone(t *testing.T) {
	cut := func(calls int, line string) bool {
		_, r := routeCommands(t, inView(strings.Repeat(line+"\n", calls)))
		return slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool {
			return g.Kind == "work_limit" && strings.Contains(g.Detail, budgetAlone)
		})
	}
	if cut(aloneCalls, "kept[str(w)] = 1") || !cut(aloneCalls+1, "kept[str(w)] = 1") {
		t.Errorf("the limit of calls is not %d", aloneCalls)
	}
	if cut(aloneCalls, "kept[str(str(w))] = 1") {
		t.Error("a call in a call that is read counts too")
	}
	_, r := routeCommands(t, inView(strings.Repeat("kept[go(w)] = 1\n", methodCalls+1)+"kept[os.system(w)] = 1"))
	if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Sink.Text == "os.system(w)" }) {
		t.Error("an operation after the last function is missing")
	}
	if cut(methodCalls, "kept[go(w)] = 1") || !cut(methodCalls+1, "kept[go(w)] = 1") {
		t.Errorf("the limit of functions is not %d", methodCalls)
	}
	nested := func(n int) string {
		return "y = " + strings.Repeat("[", n) + "kept[go(w)]" + strings.Repeat(" for q in w]", n)
	}
	if cut(1, nested(openedScopes)) || !cut(1, nested(openedScopes+1)) {
		t.Errorf("the limit of comprehensions is not %d", openedScopes)
	}
}

// At the depth where no further function is entered, an operation is still read, and a call that
// enters none is no limit.
func TestCallsReadAloneAtTheLastDepth(t *testing.T) {
	deep := func(last string) (string, bool) {
		files := inView("one(w)")
		files["main.py"] += "\ndef one(v):\n    two(v)\ndef two(v):\n    three(v)\ndef three(v):\n    kept[" + last + "] = 1\n"
		got, r := routeCommands(t, files)
		return got, slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool { return g.Kind == "work_limit" })
	}
	if got, cut := deep("os.system(v)"); got != "request.args" || cut {
		t.Errorf("operation: %s, limit %v", got, cut)
	}
	if _, cut := deep("go(v)"); !cut {
		t.Error("a function that is not entered gives no limit")
	}
}

// The marks around the function of a call are no part of its name, and no place moves.
func TestParsePythonReadsTheFunctionOfACall(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{"[*go(w)]", "go"}, {"{*a.b(w)}", "a.b"}, {"[*a[0](w)]", "a[0]"}, {"(go)(w)", "go"}, {"((a.b))(w)", "a.b"}, {"[*(go)(w)]", "go"},
		{"(a or b)(w)", "(a or b)"}, {"(go\n)(w)", "(go\n)"}, {"[*go, f(w)]", "f"},
	} {
		root := pythonFixture(t, map[string]string{"m.py": c.line + "\nlast = 1\n"})
		py, err := newPythonSet(root)
		if err != nil {
			t.Fatal(err)
		}
		m := py.modules["m.py"]
		var got []string
		pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
			if n.Kind() != "call" {
				return
			}
			fn := n.ChildByFieldName("function")
			got = append(got, pyText(m, fn))
			if int(fn.StartByte()) != strings.Index(c.line, c.want) {
				t.Errorf("%s: the function starts at %d", c.line, fn.StartByte())
			}
		})
		if fmt.Sprint(got) != fmt.Sprint([]string{c.want}) || m.tree.RootNode().HasError() {
			t.Errorf("%s: calls %q, want %q", c.line, got, c.want)
		}
		py.close()
	}
}
