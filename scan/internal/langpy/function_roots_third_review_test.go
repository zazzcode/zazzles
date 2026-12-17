package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The third review of pull request 279. Each case gave no record, or one record too few,
// before its rule. No helper is named like a dangerous operation (run, execute): such a
// name made a call look dangerous by itself and hid what the rule does.
func TestFunctionsThatTheThirdReviewFound(t *testing.T) {
	const (
		flask = "import shlex, functools, threading\nfrom flask import Flask, request\nfrom kit import q\napp = Flask(__name__)\n"
		doIt  = "def do_it(x):\n    os.system('ls ' + x)\n"
	)
	for name, tt := range map[string]struct {
		source string
		want   []string
	}{
		// A call that a route records is a dangerous call of each function that reaches it:
		// the route's record does not stand for a task or a resolver that calls the same helper.
		"task through a helper of a route":     {flask + "@app.get('/a')\ndef page():\n    do_it(shlex.quote(request.args['q']))\n    return ''\n@q.task\ndef job(a):\n    do_it(a)\n" + doIt, []string{"GET /a 14", "function job 14"}},
		"resolver through a helper of a route": {flask + "@app.get('/a')\ndef page():\n    return lookup(shlex.quote(request.args['q']))\ndef resolve_lookup(obj, info, name):\n    return lookup(name)\ndef lookup(x):\n    return os.popen('grep ' + x).read()\n", []string{"GET /a 12 8", "function resolve_lookup 12"}},
		// A function that is handed over is a root, also when a route records its call.
		"partial after a quoted route": {flask + "@app.get('/a')\ndef page():\n    do_it(shlex.quote(request.args['c']))\n    return ''\n@app.get('/b')\ndef other():\n    functools.partial(do_it, request.args['c'])()\n    return ''\n" + doIt, []string{"GET /a 15", "GET /b", "function do_it 15"}},

		// A generator given to a call is one argument, the generator itself, not its body and
		// its loop apart.
		"generator of a task":                 {"from kit import q\n@q.task\ndef job(items):\n    return ''.join(os.popen(c).read() for c in items)\n", []string{"function job 5"}},
		"generator of a route":                {flask + "@app.get('/a')\ndef page():\n    return ''.join(os.popen(c).read() for c in request.args.getlist('c'))\n", []string{"GET /a 8 8"}},
		"generator of a route and a constant": {flask + doIt + "@app.get('/a')\ndef page():\n    do_it('x')\n    return ''\n@app.get('/b')\ndef other():\n    any(do_it(c) for c in request.args.getlist('c'))\n    return ''\n", []string{"GET /a", "GET /b 7"}},

		// What the language calls is read whatever records its call has elsewhere: a route
		// that quotes its value says nothing about the items of map.
		"map after a quoted route":    {flask + "@app.get('/a')\ndef page():\n    do_it(shlex.quote(request.args['c']))\n    return ''\n@app.get('/b')\ndef other():\n    list(map(do_it, request.args.getlist('c')))\n    return ''\n" + doIt, []string{"GET /a 15", "GET /b", "function do_it 15"}},
		"lambda after a quoted route": {flask + "@app.get('/a')\ndef page():\n    do_it(shlex.quote(request.args['c']))\n    return ''\n@app.get('/b')\ndef other():\n    list(map(lambda c: do_it(c), request.args.getlist('c')))\n    return ''\n" + doIt, []string{"GET /a 15", "GET /b", "function do_it 15"}},
		// A route that follows the thread it starts has its own record there; the function
		// gets no second one.
		"thread that the route follows": {flask + "@app.get('/a')\ndef page():\n    do_it(shlex.quote(request.args['c']))\n    return ''\n@app.get('/b')\ndef other():\n    threading.Thread(target=do_it, args=(request.args['c'],)).start()\n    return ''\n" + doIt, []string{"GET /a 15", "GET /b 15"}},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"m.py": "import os\n" + tt.source})
			if got := entryRecords(t, r); !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
		})
	}
}

// A loop variable of a comprehension carries what its loop goes over, and the comprehension
// has that already: each reading of the variable added the same source by one more path.
// So the comprehension gives the paths of ', '.join(names), and a source of its own.
func TestAComprehensionAddsNoPathThroughItsLoopVariable(t *testing.T) {
	const flask = "import os, sqlite3\nfrom flask import Flask, request\napp = Flask(__name__)\n@app.route('/a', methods=['POST'])\ndef a():\n"
	for name, tt := range map[string]struct {
		body    string
		sources []int // lines
	}{
		"without a loop":  {"    names = request.args.getlist('n')\n    q = 'SELECT ' + ', '.join(names) + ' FROM t'\n", []int{6}},
		"list":            {"    names = request.args.getlist('n')\n    q = 'SELECT ' + ', '.join([n for n in names if n]) + ' FROM t'\n", []int{6}},
		"nested loops":    {"    rows = [request.args.getlist('n')]\n    q = 'SELECT ' + ', '.join([c for r in rows for c in r]) + ' FROM t'\n", []int{6}},
		"keys and values": {"    data = request.json\n    updates = {k: v for k, v in data.items() if k in ['b', 'c']}\n    q = 'UPDATE t SET ' + ', '.join([f'{k} = ?' for k in updates.keys()])\n", []int{6}},
		"another source":  {"    names = request.args.getlist('n')\n    q = 'SELECT ' + ', '.join([n + request.args['s'] for n in names]) + ' FROM t'\n", []int{6, 7}},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"m.py": flask + tt.body + "    sqlite3.connect('b').execute(q)\n    return ''\n"})
			i := slices.IndexFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Kind == "sql_query_candidate" })
			if i < 0 {
				t.Fatalf("no record of the statement: %q", recordLines(r))
			}
			var got []int
			for _, d := range r.Uses[i].Dependencies {
				got = append(got, d.Source.Span.StartLine)
			}
			if slices.Sort(got); !slices.Equal(got, tt.sources) {
				t.Errorf("paths from lines %v, want %v", got, tt.sources)
			}
		})
	}
}

// The limits of several dangerous calls stand in the report in one order, scan after scan.
func TestLimitsOfSeveralCallsKeepTheirOrder(t *testing.T) {
	var b strings.Builder
	b.WriteString("import os\nfrom kit import q\ndef first(x):\n    os.system(x)\ndef second(x):\n    os.popen(x)\n")
	for i := range recordsPerCall + 1 {
		fmt.Fprintf(&b, "@q.task\ndef job%d(a):\n    first(a)\n@q.task\ndef task%d(a):\n    second(a)\n", i, i)
	}
	limits := func() []string {
		var out []string
		for _, g := range pythonReport(t, map[string]string{"m.py": b.String()}).Gaps {
			if g.Kind == "work_limit" {
				out = append(out, fmt.Sprintf("%d %s", g.At.StartLine, g.Detail))
			}
		}
		return out
	}
	want := limits()
	if len(want) != 2 {
		t.Fatalf("limits %q, want one for each call", want)
	}
	for range 10 {
		if got := limits(); !slices.Equal(got, want) {
			t.Fatalf("limits %q, then %q", want, got)
		}
	}
}
