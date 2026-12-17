package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// recordLines lists the lines of the dangerous calls that have a record, in any entry.
func recordLines(r *analysis.AnalysisReport) []string {
	out := []string{}
	for _, u := range r.Uses {
		if u.Kind != "input_validation_candidate" && u.Kind != "log_sink_candidate" {
			out = append(out, fmt.Sprintf("%s:%d", u.Sink.Span.File, u.Sink.Span.StartLine))
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// A private name says little when the project does not show the whole way to the function:
// a package calls the methods of its base class, an import is not resolved, a text builds
// the name. Only a private function whose name stands nowhere else is dead.
func TestPrivateFunctionsThatAreNotDead(t *testing.T) {
	const tool = "from kit.tools import BaseTool\nclass Shell(BaseTool):\n    name = 'sh'\n"
	for name, tt := range map[string]struct {
		files map[string]string
		want  []string
	}{
		"private method of a class of a package": {map[string]string{"m.py": tool + "    def _run(self, command):\n        return os.popen(command).read()\n"}, []string{"m.py:6"}},
		"and the method that calls it":           {map[string]string{"m.py": tool + "    def _run(self, c):\n        return os.popen(c).read()\n    async def _arun(self, c):\n        return self._run(c)\n"}, []string{"m.py:6"}},
		"import inside a function":               {map[string]string{"a.py": "from kit import q\n@q.task\ndef job(a):\n    from b import _run\n    _run(a)\n", "b.py": "def _run(a):\n    os.system(a)\n"}, []string{"b.py:3"}},
		"import that is not placed":              {map[string]string{"backend/app/tasks.py": "from kit import q\nfrom app.utils import _run\n@q.task\ndef job(a):\n    _run(a)\n", "backend/app/utils.py": "def _run(a):\n    os.system(a)\n", "backend/app/__init__.py": ""}, []string{"backend/app/utils.py:3"}},
		"import *, and called with a constant":   {map[string]string{"a.py": "from kit import q\nfrom b import *\n@q.task\ndef job(a):\n    run(a)\n", "b.py": "def run(a):\n    os.system(a)\nrun('x')\n"}, []string{"b.py:3"}},
		"name built from a text":                 {map[string]string{"m.py": "from kit import q\n@q.task\ndef job(name, a):\n    globals()['_run_' + name](a)\ndef _run_x(a):\n    os.system(a)\n"}, []string{"m.py:7"}},
		"decorator that keeps and wraps":         {map[string]string{"m.py": "import functools\nREG = {}\ndef task(f):\n    REG[f.__name__] = f\n    @functools.wraps(f)\n    def w(*a):\n        return f(*a)\n    return w\n@task\ndef _job(a):\n    os.system(a)\n"}, []string{"m.py:12"}},
		"decorator with arguments that keeps":    {map[string]string{"m.py": "REG = {}\ndef task(name):\n    def deco(f):\n        REG[name] = f\n        return f\n    return deco\n@task('x')\ndef _job(a):\n    os.system(a)\n"}, []string{"m.py:10"}},
		"named by its module in a text":          {map[string]string{"m.py": "import kit\ndef job(a):\n    os.system(a)\njob('x')\nkit.send_task('m.job')\n"}, []string{"m.py:4"}},

		"private and named nowhere else": {map[string]string{"m.py": "def _job(a):\n    os.system(a)\n"}, []string{}},
		"decorator that only wraps":      {map[string]string{"m.py": "import functools\ndef retry(f):\n    @functools.wraps(f)\n    def w(*a):\n        return f(*a)\n    return w\n@retry\ndef _job(a):\n    os.system(a)\n"}, []string{}},
		"factory that only wraps":        {map[string]string{"m.py": "import functools\ndef retry(times):\n    def deco(f):\n        @functools.wraps(f)\n        def w(*a):\n            for _ in range(times):\n                f(*a)\n        return w\n    return deco\n@retry(3)\ndef _job(a):\n    os.system(a)\n"}, []string{}},
		"import of a package":            {map[string]string{"m.py": "from kit import q\nfrom requests import get\n@q.task\ndef job(a):\n    get(a)\n", "n.py": "def get(a):\n    os.system(a)\ndef _never():\n    get('x')\n"}, []string{"m.py:6"}},
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{}
			for f, text := range tt.files {
				files[f] = "import os\n" + text
			}
			if got := recordLines(pythonReport(t, files)); !slices.Equal(got, tt.want) {
				t.Errorf("records %q, want %q", got, tt.want)
			}
		})
	}
}

// A dangerous call that an entry leads to, but that its value flow does not reach, gets a
// record in its own function: a callback, a thread, a comprehension, a method that a
// subclass replaces, a helper beyond the limit. A function that a script hands to map leads
// to nothing; one that a script calls is a root (TestFunctionsThatCodeOutsideOfFunctionsCalls).
func TestCallsThatTheValueFlowDoesNotReach(t *testing.T) {
	const task = "from kit import q\n@q.task\n"
	chain := strings.Builder{}
	chain.WriteString(task + "def job(a):\n    f0(a)\n")
	for i := range 30 {
		fmt.Fprintf(&chain, "def f%d(a):\n    f%d(a)\n", i, i+1)
	}
	chain.WriteString("def f30(a):\n    os.system(a)\n")
	for name, tt := range map[string]struct {
		source string
		want   []string
	}{
		"thread of an inner function":     {"import threading\n" + task + "def job(a):\n    def inner():\n        os.system(a)\n    threading.Thread(target=inner).start()\n", []string{"m.py:7"}},
		"map":                             {task + "def job(items):\n    return list(map(_go, items))\ndef _go(a):\n    os.system(a)\n", []string{"m.py:7"}},
		"to_thread":                       {"import asyncio\n" + task + "async def job(a):\n    await asyncio.to_thread(run, a)\ndef run(a):\n    os.system(a)\n", []string{"m.py:8"}},
		"process":                         {"import multiprocessing\n" + task + "def job(a):\n    multiprocessing.Process(target=run, args=(a,)).start()\ndef run(a):\n    os.system(a)\n", []string{"m.py:8"}},
		"lambda in map":                   {task + "def job(items):\n    return list(map(lambda x: os.system(x), items))\n", []string{"m.py:5"}},
		"callback of re.sub":              {"import re\n" + task + "def job(text):\n    return re.sub('b', _cb, text)\ndef _cb(m):\n    return os.popen(m.group(0)).read()\n", []string{"m.py:8"}},
		"key of sort":                     {task + "def job(items):\n    items.sort(key=_k)\ndef _k(a):\n    return os.popen(a).read()\n", []string{"m.py:7"}},
		"async for":                       {task + "async def job(a):\n    async for x in _g(a):\n        pass\nasync def _g(a):\n    yield os.popen(a)\n", []string{"m.py:8"}},
		"comprehension":                   {task + "def job(a):\n    return [_g(x) for x in a]\ndef _g(a):\n    os.system(a)\n", []string{"m.py:7"}},
		"method that a subclass replaces": {"class Base:\n    def handle(self, a):\n        self._do(a)\n    def _do(self, a):\n        pass\nclass Sub(Base):\n    def _do(self, a):\n        os.system(a)\n", []string{"m.py:9"}},
		"a chain of 30 helpers":           {chain.String(), []string{"m.py:67"}},

		"map in a script":                 {"def _go(a):\n    os.system(a)\nlist(map(_go, ['b']))\n", []string{}},
		"helper of a script":              {"def run(a):\n    os.system(a)\nrun('b')\n", []string{"m.py:3"}},
		"inner function that is not used": {"def start(a):\n    def job():\n        os.system(a)\n", []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"m.py": "import os\n" + tt.source})
			if got := recordLines(r); !slices.Equal(got, tt.want) {
				t.Errorf("records %q, want %q", got, tt.want)
			}
			entryRecords(t, r) // each record of a function says that its surroundings were not read
		})
	}
}

// A protection holds for its own claim only. A record that a route or another function has
// at a call does not stand for the path of a function that the project does not call.
func TestEachFunctionHasItsOwnRecord(t *testing.T) {
	const flask = "from flask import Flask, request\nfrom kit import q\napp = Flask(__name__)\n"
	for name, tt := range map[string]struct {
		source string
		want   []string
	}{
		"route with a number":       {"import sqlite3\n" + flask + "@app.get('/a')\ndef page():\n    return do_it(int(request.args['n']))\n@q.task\ndef job(a):\n    return do_it(a)\ndef do_it(x):\n    sqlite3.connect('b').execute('select * from t where n=%s' % x)\n", []string{"GET /a 13", "function job 13"}},
		"route with a quoted value": {"import shlex\n" + flask + "@app.get('/a')\ndef page():\n    do_it(shlex.quote(request.args['q']))\n@q.task\ndef job(a):\n    do_it(a)\ndef do_it(x):\n    os.system('ls ' + x)\n", []string{"GET /a 13", "function job 13"}},
		"two functions":             {"import shlex\nfrom kit import q\n@q.task\ndef a(x):\n    do_it(shlex.quote(x))\n@q.task\ndef b(x):\n    do_it(x)\ndef do_it(x):\n    os.system('ls ' + x)\n", []string{"function a 11", "function b 11"}},
		"a root on the way":         {"import kit\ndef far(a):\n    near(a)\n@kit.task\ndef near(a):\n    os.system(a)\n", []string{"function far 7", "function near 7"}},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"m.py": "import os\n" + tt.source})
			if got := entryRecords(t, r); !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRecordsOfOneCallAreBounded(t *testing.T) {
	var b strings.Builder
	b.WriteString("import os\nfrom kit import q\ndef run(x):\n    os.system(x)\n")
	for i := range recordsPerCall + 2 {
		fmt.Fprintf(&b, "@q.task\ndef job%d(a):\n    run(a)\n", i)
	}
	r := pythonReport(t, map[string]string{"m.py": b.String()})
	if n := len(entryRecords(t, r)); n != recordsPerCall {
		t.Errorf("%d entries, want %d", n, recordsPerCall)
	}
	if !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool {
		return g.Kind == "work_limit" && strings.HasPrefix(g.Detail, "2 more functions")
	}) {
		t.Errorf("the functions that were left out are not counted: %+v", r.Gaps)
	}
}

// A limit or a failure of the steps that run after the routes is in the report.
func TestLimitsAndFailuresAfterTheRoutes(t *testing.T) {
	t.Run("routes known by their shape", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("import kit\ndef h(request):\n    return 'b'\n")
		for i := range 3400 {
			fmt.Fprintf(&b, "kit.add('/r%d', h)\n", i)
		}
		r := pythonReport(t, map[string]string{"m.py": b.String()})
		n := 0
		for _, g := range r.Gaps {
			if g.Kind == "work_limit" && strings.HasPrefix(g.Detail, "more than 3333 routes") {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%d gaps for the limit of routes, want 1", n)
		}
	})
	t.Run("reading a function fails", func(t *testing.T) {
		pythonStatementHook = func(m *pythonModule, n *sitter.Node) {
			if pyText(m, n) == "boom()" && enclosingFunctions(m, n) != nil {
				panic("boom")
			}
		}
		t.Cleanup(func() { pythonStatementHook = nil })
		r, err := Analyze(pythonFixture(t, map[string]string{"m.py": "import os\nfrom kit import q\n@q.task\ndef job(a):\n    boom()\n    os.system(a)\n"}), "")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool {
			return g.Kind == "python_analysis_failed" && strings.Contains(g.Detail, "entry")
		}) {
			t.Errorf("no failure in the report: %+v", r.Gaps)
		}
	})
}

// What the server sets from its own state is not data from outside; what the client sends
// is, also when no reader knows its name.
func TestRequestValuesThatTheServerSets(t *testing.T) {
	for expr, outside := range map[string]bool{
		"request.user.id":      true,
		"request.remote_addr":  false,
		"request.method":       false,
		"request.path":         true,
		"request.url":          true,
		"request.query_string": true,
	} {
		t.Run(expr, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"m.py": "import os\nfrom flask import Flask, request\napp = Flask(__name__)\n@app.get('/a')\ndef a():\n    os.system('ls ' + str(" + expr + "))\n    return 'b'\n"})
			if got := len(recordLines(r)) > 0; got != outside {
				t.Errorf("record %v, want %v", got, outside)
			}
		})
	}
}

// A parameter of a handler that the path template names comes from the request: {name}.
func TestParametersOfAPathTemplate(t *testing.T) {
	r := pythonReport(t, map[string]string{"m.py": "import os\nimport falcon\nclass R:\n    def on_get(self, req, resp, name):\n        os.system(name)\napp = falcon.App()\napp.add_route('/run/{name}', R())\n"})
	if got := recordLines(r); !slices.Equal(got, []string{"m.py:5"}) {
		t.Errorf("records %q", got)
	}
}

// Each operation that a record of the package's own examples starts at is one that
// dangerousNames knows; otherwise a function that holds it is not looked at.
func TestDangerousNamesKnowEachRecordedOperation(t *testing.T) {
	for _, fixture := range []string{"routes", "dynamic-vulnpy", "command-injection", "path-traversal", "outbound", "deserialization", "sql-text", "templates", "upload", "form-routes"} {
		inv, err := testInventory("testdata/" + fixture)
		if err != nil {
			t.Fatal(err)
		}
		py, err := openPythonSet(inv)
		if err != nil {
			t.Fatal(err)
		}
		r, err := py.report("", nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, u := range r.Uses {
			switch u.Kind {
			case "input_validation_candidate", "log_sink_candidate", "xss_candidate", "authorization_candidate", "mass_assignment_candidate", "exposure_candidate", "configuration_candidate", "upload_candidate":
				continue // no call of an operation, or not looked for by name
			}
			m := py.modules[u.Sink.Span.File]
			if m == nil {
				continue
			}
			call := m.tree.RootNode().NamedDescendantForByteRange(uint(u.Sink.Span.StartByte), uint(u.Sink.Span.EndByte))
			for call != nil && call.Kind() != "call" {
				call = call.Parent()
			}
			if call == nil {
				continue
			}
			if !py.dangerousName(m, call.ChildByFieldName("function")) && !statementWords.MatchString(pyText(m, call)) {
				t.Errorf("%s: %s at %s:%d: %q is not in dangerousNames", fixture, u.Kind, u.Sink.Span.File, u.Sink.Span.StartLine, pyText(m, call.ChildByFieldName("function")))
			}
		}
		py.close()
	}
}

// A long sum of a parameter ('x' + a + a + ...) is read in a time that grows with its
// length, not with its square: each level read both sides, and each step past the
// limit of transfers added one more gap. The test compares a sum with its quarter, so a
// slow machine or the race detector does not change the answer: four times the length
// may take about four times as long, not sixteen.
func TestALongSumIsReadInBoundedTime(t *testing.T) {
	read := func(n int) (time.Duration, []string) {
		src := "import os\nfrom kit import q\n@q.task\ndef job(a):\n    os.system('x'" + strings.Repeat(" + a", n) + ")\n"
		start := time.Now()
		r := pythonReport(t, map[string]string{"m.py": src})
		return time.Since(start), recordLines(r)
	}
	short, _ := read(2000)
	long, got := read(8000)
	if long > 8*short+time.Second {
		t.Errorf("2,000 terms took %s, 8,000 took %s: more than linear", short, long)
	}
	if !slices.Equal(got, []string{"m.py:5"}) {
		t.Errorf("records %q", got)
	}
}
