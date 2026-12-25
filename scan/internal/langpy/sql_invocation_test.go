package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const invocationApp = `from flask import Flask, request
app = Flask(__name__)
@app.get('/')
def entry():
`

const invocationStore = `import storage as lib
db = lib.connect()
def search(value):
    db.run("SELECT id FROM items WHERE name = " + value)
`

func invocationEvidence(u analysis.CandidateUse, kind string) []analysis.Evidence {
	var found []analysis.Evidence
	for _, e := range u.Context {
		if e.Kind == kind {
			found = append(found, e)
		}
	}
	return found
}

func TestSQLInvocationRepeated(t *testing.T) {
	for _, tc := range []struct {
		name, helper, calls, inner string
	}{
		{"same line", "", "search(value); search(value)", ""},
		{"nested", "def relay(x):\n    search(x)\n", "relay(value); relay(value)", "search(x)"},
		{"separate inputs", "", "search(value); search(int(request.args.get('rack')))", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := invocationStore + tc.helper + invocationApp + "    value = request.args.get('name')\n    " + tc.calls + "\n"
			uses := sqlTextAnalyze(t, pythonFixture(t, map[string]string{"app.py": source}))[4]
			if len(uses) != 2 || uses[0].ID == uses[1].ID {
				t.Fatalf("want two distinct uses of line 4, got %d", len(uses))
			}
			for _, u := range uses {
				if sqlTextModelID(u) != analysispacks.SQLTextContract || len(u.Dependencies) != 1 {
					t.Fatalf("unexpected record %s, %d dependencies", sqlTextModelID(u), len(u.Dependencies))
				}
			}
			calls := strings.Split(tc.calls, "; ")
			for i, u := range uses {
				path := invocationEvidence(u, "sql_invocation")
				want := []string{calls[i]}
				if tc.inner != "" {
					want = append(want, tc.inner)
				}
				if len(invocationEvidence(u, "call_binding")) != len(want) {
					t.Fatalf("historical calls leaked into %s", calls[i])
				}
				if len(path) != len(want) {
					t.Fatalf("want path %v, got %v", want, path)
				}
				for j, e := range path {
					at := strings.Index(source, "    "+want[j]) + 4
					if i == 1 && j == 0 {
						at = strings.LastIndex(source, want[j])
					}
					if e.Text != want[j] || e.Span.StartByte != at || e.Span.EndByte != at+len(want[j]) {
						t.Fatalf("wrong invocation %v", e)
					}
					if !slices.ContainsFunc(u.Context, func(b analysis.Evidence) bool { return b.Kind == "call_binding" && b.Span == e.Span }) {
						t.Fatalf("missing call binding for %s", e.Text)
					}
				}
				input := "request.args.get('name')"
				if strings.Contains(calls[i], "rack") {
					input = "request.args.get('rack')"
				}
				if u.Dependencies[0].Source.Span.StartByte != strings.Index(source, input) {
					t.Fatalf("wrong input for %s", calls[i])
				}
			}
		})
	}
}

func TestSQLInvocationDuplicate(t *testing.T) {
	span := analysis.Span{File: "app.py", StartByte: 5, EndByte: 9}
	call := analysis.Evidence{Kind: "call_binding", Span: analysis.Span{File: "app.py", StartByte: 20, EndByte: 30}}
	active := call
	active.Kind = "sql_invocation"
	f := &pythonFlow{sqlCalls: []analysis.Evidence{call}, report: &analysis.AnalysisReport{
		Uses: []analysis.CandidateUse{{Kind: "sql_query_candidate", Sink: analysis.Evidence{Span: span}, APIModel: analysispacks.SQLContract(analysispacks.SQLTextContract), Context: []analysis.Evidence{call, active}}},
	}}
	if !f.sqlTextRecorded(span, 1) {
		t.Fatal("same operation and call path should be deduplicated")
	}
	f.sqlCalls[0].Span.StartByte++
	if f.sqlTextRecorded(span, 1) {
		t.Fatal("another call path must retain its operation")
	}
	if !f.sqlTextRecorded(span, 0) {
		t.Fatal("duplicate made during the current call should be suppressed")
	}
	f.report.Uses[0].APIModel = &analysis.APIModel{ID: "other"}
	if !f.sqlTextRecorded(span, 1) {
		t.Fatal("a contract must retain ownership of the operation")
	}
}

func TestSQLInvocationSource(t *testing.T) {
	for _, tc := range []struct {
		name, setup string
		ambiguous   bool
	}{
		{"one", "db = lib.connect(\n    'items'\n)\n", false},
		{"competing", "if flag:\n    db = lib.connect('one')\nelse:\n    db = lib.connect('two')\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := "import storage as lib\n" + tc.setup
			for i := 0; i < 85; i++ {
				store += fmt.Sprintf("def unused%d():\n    db = None\n    return db\n", i)
			}
			store += `def search(value):
    """hidden docstring"""
    # hidden remark
    db.run("SELECT id FROM items WHERE name = " + value)
`
			app := "from store import search\n" + invocationApp + "    search(request.args.get('name'))\n"
			u := sqlTextSingle(t, map[string]string{"app.py": app, "store.py": store})
			var blocks strings.Builder
			var masked bool
			for _, e := range invocationEvidence(u, "sql_source") {
				masked = masked || strings.Contains(e.Text, "hidden")
				if strings.Contains(e.Text, "hidden") && (len(e.ModelText) != len(e.Text) || strings.Contains(e.ModelText, "hidden")) {
					t.Fatalf("lost positions or exposed prose in %q, source %q", e.ModelText, e.Text)
				}
				blocks.WriteString(e.Text)
				blocks.WriteByte('\n')
			}
			if !masked {
				t.Fatal("missing source with a comment and a docstring")
			}
			for _, want := range []string{tc.setup, "import storage as lib", "from store import search", "@app.get('/')", "app = Flask(__name__)", "from flask import Flask, request", "def search(value):", "db.run("} {
				if !strings.Contains(blocks.String(), want) {
					t.Errorf("source missing %q in %s", want, blocks.String())
				}
			}
			if strings.Contains(blocks.String(), "unused") {
				t.Fatal("unrelated local bindings entered the source")
			}
			unresolved := slices.ContainsFunc(u.Completeness.Blockers, func(g analysis.Gap) bool { return g.Kind == "sql_source_unresolved" })
			if unresolved != tc.ambiguous {
				t.Fatalf("ambiguous %t, got blockers %v", tc.ambiguous, u.Completeness.Blockers)
			}
		})
	}
}

func TestSQLInvocationLocalImport(t *testing.T) {
	const store = `import storage as lib
db = lib.connect()
def arrange(a, b):
    return {'left': b, 'right': a}
def search(a, b, key):
    item = arrange(a, b)[key]
    db.run("SELECT id FROM items WHERE id = " + str(item))
`
	const top = "from store import search\n"
	app := top + invocationApp + "    from bridge import search\n    search(request.args.get('x'), request.args.get('y'), 'left')\n"
	for _, name := range []string{"re-export", "competing package"} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{"app.py": app, "store.py": store, "bridge.py": top}
			if name == "competing package" {
				files["bridge/__init__.py"] = "def search(a,b,key):\n    from store import search\n    search(b,a,key)\n"
			}
			uses := sqlTextAnalyze(t, pythonFixture(t, files))[7]
			if len(uses) != 1 {
				t.Fatalf("want single use of store.py:7, got %d", len(uses))
			}
			found := map[int]bool{}
			for _, d := range uses[0].Dependencies {
				if d.Source.Span.File != "app.py" {
					t.Fatalf("unexpected input file %s", d.Source.Span.File)
				}
				found[d.Source.Span.StartByte] = true
			}
			if len(found) != 2 || !found[strings.Index(app, "request.args.get('x')")] || !found[strings.Index(app, "request.args.get('y')")] {
				t.Fatalf("want both possible inputs, got %v", found)
			}
			var local bool
			for _, e := range invocationEvidence(uses[0], "sql_source") {
				local = local || e.Span.File == "app.py" && strings.Contains(e.Text, "from bridge import search")
				if e.Span.File == "app.py" && e.Text == strings.TrimSpace(top) {
					t.Fatalf("selected shadowed module import %s", e.Text)
				}
			}
			if !local {
				t.Fatal("missing handler import")
			}
			if !slices.ContainsFunc(uses[0].Completeness.Blockers, func(g analysis.Gap) bool { return g.Kind == "sql_source_unresolved" }) {
				t.Fatal("local and module import conflict must remain visible")
			}
		})
	}
}

func TestSQLInvocationUnresolvedDispatch(t *testing.T) {
	app := "from store import search\nhandlers = {'search': search, 'skip': lambda value: None}\n" + invocationApp + "    search(request.args.get('name'))\n@app.get('/two')\ndef two():\n    search(int(request.args.get('shelf')))\n@app.get('/three')\ndef three():\n    handlers[request.args.get('action')](request.args.get('code'))\n"
	report, err := Analyze(pythonFixture(t, map[string]string{"app.py": app, "store.py": invocationStore}), "")
	if err != nil {
		t.Fatal(err)
	}
	var direct, unknown int
	for _, u := range report.Uses {
		if u.Kind != "sql_query_candidate" {
			continue
		}
		if len(invocationEvidence(u, "sql_invocation")) != 0 {
			direct++
		} else if slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "function_origin_unread" }) {
			unknown++
		}
	}
	if direct != 2 || unknown != 1 {
		t.Fatalf("want two direct calls and one unread origin, got %d and %d", direct, unknown)
	}
}

func TestSQLInvocationMemberInputs(t *testing.T) {
	const store = `import storage as lib
db = lib.connect()
def arrange(first, second):
    return {'left': second, 'right': first}
def catalog(first, second, slot):
    value = arrange(first, second)[slot]
    db.run('SELECT id FROM items WHERE id = ' + str(value))
`
	for _, slot := range []string{"left", "right"} {
		t.Run(slot, func(t *testing.T) {
			app := "from store import catalog\n" + invocationApp + "    catalog(request.args.get('first'), request.args.get('second'), '" + slot + "')\n"
			u := sqlTextSingle(t, map[string]string{"app.py": app, "store.py": store})
			if len(u.Dependencies) != 2 {
				t.Fatalf("want both inputs, got %v", u.Dependencies)
			}
			for _, field := range []string{"first", "second"} {
				at := strings.Index(app, "request.args.get('"+field+"')")
				if !slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool {
					return d.Source.Span.File == "app.py" && d.Source.Span.StartByte == at
				}) {
					t.Fatalf("missing input %s", field)
				}
			}
		})
	}
}

func TestSQLInvocationAssignmentAndDefinitions(t *testing.T) {
	app := "from store import search\n" + invocationApp + `    item = request.args.get('name')
    if request.args.get('number'):
        item = int(item)
    search(item)
`
	store := `from template import PREFIX
def search(value):
    db.run(PREFIX + str(value))
`
	const prefix = "PREFIX = 'SELECT id FROM items WHERE name = '"
	u := sqlTextSingle(t, map[string]string{"app.py": app, "store.py": store, "template.py": prefix + "\n"})
	if slices.ContainsFunc(u.Completeness.Blockers, func(g analysis.Gap) bool { return g.Kind == "sql_source_unresolved" }) {
		t.Fatal("local assignment order is already in the handler")
	}
	source := invocationEvidence(u, "sql_source")
	for _, want := range []string{"item = request.args.get('name')", "if request.args.get('number'):", "item = int(item)", "from template import PREFIX", prefix} {
		if !slices.ContainsFunc(source, func(e analysis.Evidence) bool { return strings.Contains(e.Text, want) }) {
			t.Fatalf("missing followed definition or condition %q", want)
		}
	}
}
