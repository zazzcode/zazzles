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
		{"else of a loop", "for q in w:\n    pass\nelse:\n    go(w)", reached},
		{"except of a group", "try:\n    thing()\nexcept* ValueError:\n    go(w)", reached},
		{"parentheses at the start of a statement", "(print)(w)\ngo(w)", reached},
		{"line break in parentheses", "(go\n    )(w)", reached},
		{"value from before a chain", "y = w = kept[go(w)]", reached},
		{"value from before a with target", "with thing(kept[go(w)]) as w: pass", reached},
		{"class body before the class binds the name", "class H:\n    y = go(w)\n    w = 'a'", reached},
		{"class that binds the name with a call", "class H:\n    w = go(w)", reached},
		{"value from before the assignment", "w = kept[go(w)]", reached},

		{"a constant", "kept[go('a')] = 1", "nothing"},
		{"value from after the assignment", "w = 'a'\nkept[go(w)] = 1", "nothing"},
		{"name of a lambda", "kept[lambda w: go(w)] = 1", "nothing"},
		{"name of a lambda around", "thing(lambda w: kept[go(w)])", "nothing"},
		{"name of a comprehension", "y = kept[[go(w) for w in ['a']][0]]", "nothing"},
		{"name of a comprehension around", "y = [kept[go(w)] for w in ['a']]", "nothing"},
		{"name of a lambda in a call", "kept[thing(lambda w: go(w))] = 1", "nothing"},
		{"name of a comprehension in a call", "kept[thing([go(w) for w in ['a']])] = 1", "nothing"},
		{"name of a class", "class H:\n    w = 'a'\n    y = go(w)", "nothing"},
		{"loop name of a class", "class H:\n    for w in ['a']:\n        y = go(w)", "nothing"},
		{"function of a class", "class H:\n    def go(v): return v\n    y = go(w)", "none"},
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
	for _, line := range []string{"y = go(w)", "kept[go(w)] = 1", "y = {**go(w)}", "y = (go)(w)", "y = [*go(w)]", "kind = 'a'.lower()\nif kind == 'b':\n    go(w)"} {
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
	files = inView("pass")
	files["main.py"] += "\nsite.add_url_rule('/y/<name>', 'y', lambda name: {go(name): 1})\n"
	if got, _ := routeCommands(t, files); got != "name" {
		t.Errorf("a parameter of a lambda as handler: %s", got)
	}
}

// functionCommands returns the functions without a route that have a record of a command.
func functionCommands(r *analysis.AnalysisReport) []string {
	name := map[string]string{}
	for _, e := range r.Entries {
		if e.HTTP == nil {
			name[e.ID] = e.Name
		}
	}
	var out []string
	for _, u := range r.Uses {
		if u.Kind == "command_execution_candidate" && name[u.EntryID] != "" {
			out = append(out, name[u.EntryID])
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Only four functions get a record of one dangerous call. An old record goes first.
func TestPlacesTakeNoRecordOfAnotherFunction(t *testing.T) {
	code := "import os\nkept = {}\ndef go(v):\n    os.system(v)\n"
	for i := range 6 {
		code += fmt.Sprintf("def new%d(w):\n    kept[go(w)] = 1\n", i)
	}
	_, r := methodRecords(t, map[string]string{"job.py": code + "def old(w):\n    go(w)\n"})
	if got := strings.Join(functionCommands(r), " "); !strings.Contains(got, "function old") {
		t.Errorf("records of %s", got)
	}
}

// Reading the loop of a comprehension for its variable does not count as reading its calls.
func TestCallThatAComprehensionGoesOver(t *testing.T) {
	_, r := methodRecords(t, map[string]string{"job.py": "import os\nkept = {}\ndef go(v):\n    os.system(v)\ndef job(w):\n    y = kept[[kept[go(q)] for q in os.popen(w)][0]]\n"})
	if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Sink.Text == "os.popen(w)" }) {
		t.Error("the operation that the comprehension goes over is missing")
	}
}

// A function without a route has the same limit, with its gap on the report.
func TestLimitOfCallsReadAloneInAFunction(t *testing.T) {
	for _, calls := range []int{aloneCalls - 1, aloneCalls} { // and one operation, which gives the entry
		r, err := Analyze(pythonFixture(t, map[string]string{"job.py": "import os\nkept = {}\ndef job(w):\n    os.system(w)\n" + strings.Repeat("    kept[str(w)] = 1\n", calls+1)}), "")
		if err != nil {
			t.Fatal(err)
		}
		cut := slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool { return strings.Contains(g.Detail, "a key, a target or a similar place") })
		if cut != (calls+1 > aloneCalls) {
			t.Errorf("%d calls: limit %v", calls+1, cut)
		}
	}
}

func TestLimitOfCallsReadAlone(t *testing.T) {
	cut := func(calls int, line string) bool {
		_, r := routeCommands(t, inView(strings.Repeat(line+"\n", calls)))
		return slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool {
			return g.Kind == "work_limit" && strings.Contains(g.Detail, "a key, a target or a similar place")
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
func TestTheFunctionOfACallHasNoMarks(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{"[*go(w)]", "go"}, {"{*a.b(w)}", "a.b"}, {"[*a[0](w)]", "a[0]"}, {"(go)(w)", "go"}, {"((a.b))(w)", "a.b"}, {"[*(go)(w)]", "go"},
		{"(a or b)(w)", "(a or b)"}, {"(go\n)(w)", "go"}, {"[*\n go(w)]", "go"}, {"*go(w), 1", "*go"}, {"[*go, f(w)]", "f"},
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
			fn := calledFunction(m.withoutStar(n))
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

// Each statement of a match case has the values from before it.
func TestCallsOfAMatchCase(t *testing.T) {
	for _, line := range []string{"kept[os.system(c)] = 1", "y = {**go(c)}", "y = go(c)"} {
		lines := "match thing():\n    case 'a':\n        c = 'ls ' + w\n        " + line + "\n    case _:\n        c = None"
		if got, _ := routeCommands(t, inView(lines)); got != "request.args" {
			t.Errorf("%s: a command gets %s", line, got)
		}
	}
}

// A checked call never stands for one that is not checked: each function that is entered gives
// its own record, also when only the way of the value differs, or a condition that no record shows.
func TestACheckedCallHidesNoOther(t *testing.T) {
	const checks = "\ndef run(v, sh):\n    subprocess.run(v, shell=sh)\n"
	for _, checked := range []string{"go(int(w))", "go(len(w))", "go(w if w.isalnum() else 'x')", "go('echo ' + w)", "w.isalnum() and go(w)", "go(w) if w.isalnum() else 1", "run(w, False)"} {
		raw := "go(w)"
		if strings.HasPrefix(checked, "run") {
			raw = "run(w, True)"
		}
		for _, lines := range []string{"kept[" + checked + "] = 1\nkept[" + raw + "] = 1", "kept[" + raw + "] = 1\nkept[" + checked + "] = 1", "y = " + checked + "\nkept[" + raw + "] = 1"} {
			files := inView(lines)
			files["main.py"] = "import subprocess\n" + files["main.py"] + checks
			if n := commandRecords(t, files); n != 2 {
				t.Errorf("%s\n%d records, want 2", lines, n)
			}
		}
	}
}

// The gap names the limit that was reached.
func TestTheGapNamesItsLimit(t *testing.T) {
	for lines, want := range map[string]string{
		strings.Repeat("kept[str(w)] = 1\n", aloneCalls+1):                                                            fmt.Sprintf("the limit is %d", aloneCalls),
		strings.Repeat("kept[go(w)] = 1\n", methodCalls+1):                                                            fmt.Sprintf("the limit is %d calls", methodCalls),
		"y = " + strings.Repeat("[", openedScopes+1) + "kept[go(w)]" + strings.Repeat(" for q in w]", openedScopes+1): fmt.Sprintf("the limit is %d", openedScopes),
	} {
		_, r := routeCommands(t, inView(lines))
		if !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool { return strings.Contains(g.Detail, want) }) {
			t.Errorf("no gap says %q", want)
		}
	}
}

// After the limit no function is entered by any way.
func TestNoFunctionAfterTheLimitOfCallsReadAlone(t *testing.T) {
	var lines strings.Builder
	for i := range methodCalls + 6 {
		fmt.Fprintf(&lines, "kept[go(request.args['q%d'])] = 1\n", i)
	}
	if n := commandRecords(t, inView(lines.String())); n != methodCalls {
		t.Errorf("%d calls are followed, want %d", n, methodCalls)
	}
}

// commandRecords counts the records of commands that the route has in these files.
func commandRecords(t *testing.T, files map[string]string) (n int) {
	_, r := routeCommands(t, files)
	for _, u := range r.Uses {
		if u.Kind == "command_execution_candidate" && slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool { return e.HTTP != nil && e.ID == u.EntryID }) {
			n++
		}
	}
	return n
}

// In a function without a route, a call that is read alone never takes the place of the
// function's own record.
func TestCallsReadAloneRunAfterTheOwnRecords(t *testing.T) {
	const top = "import shlex\nimport subprocess\ndone = {}\ndef sh(cmd):\n    return subprocess.run(cmd, shell=True)\ndef rd(v):\n    return open('/data/' + v).read()\n"
	for _, lines := range []string{
		"    while sh('kill -0 ' + str(int(pid))):\n        pass\n    sh('rm ' + name)\n",
		"    done[sh('echo ' + shlex.quote(pid))] = 1\n    sh('rm ' + name)\n",
		"    y = {'a': 1, **sh('ls ' + str(int(pid)))}\n    sh('rm ' + name)\n",
		"    y = 'abc'[len(rd(str(int(pid)))):]\n    rd(name)\n",
	} {
		r, err := Analyze(pythonFixture(t, map[string]string{"job.py": top + "def job(pid, name):\n" + lines}), "")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool {
			return slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return d.Source.Text == "name" })
		}) {
			t.Errorf("%s: no record has the name", lines)
		}
	}
}

// Calls that enter no function take nothing from the limit of functions, neither of the methods
// below them nor of the functions of an import *.
func TestCallsReadAloneTakeNoFunction(t *testing.T) {
	keys := strings.Repeat("kept[str(w)] = 1\n", methodCalls+6)
	files := inView(keys + "kept[Runner().run(w)] = 1")
	files["main.py"] += "\nclass Runner:\n    def run(self, v):\n        os.system(v)\n"
	if got, _ := routeCommands(t, files); got != "request.args" {
		t.Errorf("a method after many calls: a command gets %s", got)
	}
	files = inView("send(w)")
	files["main.py"] = "from exports import *\n" + files["main.py"]
	files["exports.py"] = "from tools import *\ndef send(name):\n    kept = {}\n" + strings.Repeat("    kept[str(name)] = 1\n", methodCalls+6) + "    pack(name)\n"
	files["tools.py"] = "import os\ndef pack(name):\n    os.system('zip ' + name)\n"
	if got, _ := routeCommands(t, files); got != "request.args" {
		t.Errorf("a function of an import * after many calls: a command gets %s", got)
	}
}
