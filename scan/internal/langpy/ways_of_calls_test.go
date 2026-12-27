package langpy

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// An operation has one record for each way of calls that leads to it, so a checked call never
// hides one that is not checked. The function that calls itself is no other way.
func TestOneRecordForEachWayOfCalls(t *testing.T) {
	const top = `import os
import sqlite3
from flask import Flask, request
site = Flask(__name__)
KINDS = {'n': 'number', 't': 'text'}
def run(v):
    os.system('ls ' + v)
def rd(v):
    return open('/data/' + v).read()
def q(v):
    return sqlite3.connect('d').execute("SELECT * FROM t WHERE n = '" + v + "'")
def both(v):
    run(str(int(v)))
    run(v)
`
	for _, operation := range []string{"run", "rd", "q"} {
		checked, raw := operation+"(str(int(name)))", operation+"(name)"
		for _, c := range []struct {
			name, lines string
			want        int
		}{
			{"one call", raw, 1},
			{"checked first", checked + "\n" + raw, 2},
			{"checked last", raw + "\n" + checked, 2},
			{"checked in a branch", "if KINDS[kind] == 'number':\n    return " + checked + "\nreturn " + raw, 2},
			{"checked after a flag", "seen = False\nfor c in kind:\n    if seen:\n        " + checked + "\n    seen = True\n" + raw, 2},
			{"checked in a key", "kept = {}\nkept[" + checked + "] = 1\n" + raw, 2},
		} {
			body := "    " + strings.ReplaceAll(c.lines, "\n", "\n    ") + "\n"
			for place, source := range map[string]string{
				"route":    top + "@site.get('/x')\ndef view():\n    name = request.args['name']\n    kind = request.args['kind']\n" + body + "    return 'x'\n",
				"function": top + "def job(name, kind):\n" + body,
			} {
				r := pythonReport(t, map[string]string{"main.py": source})
				if n := operationsOf(r, map[string]string{"route": "GET /x", "function": "function job"}[place]); n != c.want {
					t.Errorf("%s, %s, %s: %d records, want %d", operation, c.name, place, n, c.want)
				}
			}
		}
	}
	if n := operationsOf(pythonReport(t, map[string]string{"main.py": top + "def job(v):\n    os.system(v)\n    if v:\n        job(v[1:])\n"}), "function job"); n != 1 {
		t.Errorf("a function that calls itself: %d records, want 1", n)
	}
	if n := operationsOf(pythonReport(t, map[string]string{"main.py": top + "def job(v):\n    both(v)\n    both(v)\n"}), "function job"); n != 4 {
		t.Errorf("two calls below two calls: %d records, want 4", n)
	}
}

// Many ways to one operation end in a gap and not in more records.
func TestLimitOfWaysOfCalls(t *testing.T) {
	for _, calls := range []int{waysPerOperation, waysPerOperation + 1} {
		r := pythonReport(t, map[string]string{"main.py": "import os\nfrom flask import Flask, request\nsite = Flask(__name__)\ndef run(v):\n    os.system(v)\n@site.get('/x')\ndef view():\n    w = request.args['w']\n" + strings.Repeat("    run(w)\n", calls) + "    return 'x'\n"})
		if n := operationsOf(r, "GET /x"); n != waysPerOperation {
			t.Errorf("%d calls: %d records, want %d", calls, n, waysPerOperation)
		}
		cut := slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool {
			return slices.ContainsFunc(e.Gaps, func(g analysis.Gap) bool { return strings.HasPrefix(g.Detail, "More calls lead to this operation") })
		})
		if cut != (calls > waysPerOperation) {
			t.Errorf("%d calls: gap %v", calls, cut)
		}
	}
}

// The limit of functions for one operation counts each function once.
func TestWaysTakeNoPlaceOfAnotherFunction(t *testing.T) {
	source := "import os\nfrom kit import q\ndef run(v):\n    os.system(v)\n"
	for i := range recordsPerCall {
		source += "@q.task\ndef job" + string(rune('a'+i)) + "(v):\n    run(v)\n    run(v + 'x')\n"
	}
	r := pythonReport(t, map[string]string{"main.py": source})
	if n := operationsOf(r, "function job"); n != 2*recordsPerCall {
		t.Errorf("%d records, want %d", n, 2*recordsPerCall)
	}
}

// A branch that was left out before takes no helper call from the code that follows it.
func TestNewlyReadCodeHasItsOwnLimit(t *testing.T) {
	head := "import os\nfrom flask import Flask, request\nsite = Flask(__name__)\ndef keep(v):\n    if v:\n        print(v)\n    return len(v)\ndef run(v):\n    if not v:\n        return 1\n    return os.system(v)\n"
	many := strings.Repeat("        keep(w)\n", 30)
	for name, body := range map[string]string{
		"branch":               "    kind = 'a'.lower()\n    if kind == 'b':\n" + many,
		"alternative":          "    kind = 'a'.lower()\n    if kind == 'a':\n        pass\n    else:\n" + many,
		"after a return":       "    part(w)\n",
		"alternative of loops": "    for i in w:\n        pass\n    else:\n" + many,
		"group of exceptions":  "    try:\n        pass\n    except* ValueError:\n" + many,
	} {
		t.Run(name, func(t *testing.T) {
			part := "def part(w):\n    kind = 'a'.lower()\n    if kind == 'a':\n        return w\n" + strings.ReplaceAll(many, "        ", "    ")
			r := pythonReport(t, map[string]string{"main.py": head + part + "@site.get('/x')\ndef view():\n    w = request.args['w']\n" + body + "    run(w)\n    return 'x'\n"})
			if n := operationsOf(r, "GET /x"); n != 1 {
				t.Errorf("%d records, want 1", n)
			}
		})
	}
}

// Calls that are read alone come after the function's own, so they do not fill its limit.
func TestOwnCallsComeBeforeTheLimitOfWays(t *testing.T) {
	r := pythonReport(t, map[string]string{"main.py": "import os\ndef run(v):\n    os.system(v)\ndef job(w, n):\n    kept = {}\n" + strings.Repeat("    kept[run(str(int(n)))] = 1\n", waysPerOperation) + "    run(w)\n"})
	if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool {
		return slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return strings.HasPrefix(d.Source.Text, "w") })
	}) {
		t.Error("the function's own call has no record")
	}
}

// The gap of functions that are left out counts functions, and a route that calls itself is no
// other way to its operations.
func TestLeftOutFunctionsAndRoutesThatCallThemselves(t *testing.T) {
	source := "import os\ndef run(v):\n    os.system(v)\n"
	for i := range recordsPerCall + 1 {
		source += "def job" + string(rune('a'+i)) + "(v):\n    run('a ' + v)\n    run('b ' + v)\n"
	}
	r := pythonReport(t, map[string]string{"main.py": source})
	if !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool { return strings.HasPrefix(g.Detail, "1 more function") }) {
		t.Error("no gap for one more function")
	}
	r = pythonReport(t, map[string]string{"main.py": "import os\nfrom flask import Flask, request\nsite = Flask(__name__)\n@site.get('/x')\ndef view(n=None):\n    w = n or request.args['w']\n    os.system('ls ' + w)\n    if w == 'again':\n        return view('ls')\n    return 'x'\n"})
	if n := operationsOf(r, "GET /x"); n != 1 {
		t.Errorf("%d records of a route that calls itself, want 1", n)
	}
}

// operationsOf counts the records of commands, paths and SQL of the entry whose name starts so.
func operationsOf(r *analysis.AnalysisReport, name string) (n int) {
	for _, u := range r.Uses {
		if (u.Kind == "command_execution_candidate" || u.Kind == "path_traversal_candidate" || u.Kind == "sql_query_candidate") &&
			slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool { return e.ID == u.EntryID && strings.HasPrefix(e.Name, name) }) {
			n++
		}
	}
	return n
}
