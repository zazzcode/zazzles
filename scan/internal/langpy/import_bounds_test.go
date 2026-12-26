package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

const labelDefinition = "def label(text):\n    return text.strip()"

func TestPythonStaticImportBounds(t *testing.T) {
	const start = "from fastapi import FastAPI\napp = FastAPI()\n"
	const view = "@app.get('/view')\ndef view(item):\n    return label(item)\n"
	for _, tc := range []struct {
		name, statement, target string
		hops                    int
		flowOnly                bool   // the strict reader takes no name with two bindings
		last                    string // the file that is followed although another import can apply
	}{
		{"missing", "from missing import label", "", 0, false, ""},
		{"shadowed", "from labels import label\nlabel = other", "", 0, false, ""},
		{"one", "from labels import label", "labels.py", 0, false, ""},
		{"if and else", "if choice:\n    from labels import label\nelse:\n    from decoy import label", "", 0, false, "decoy.py"},
		{"else and if", "if choice:\n    from decoy import label\nelse:\n    from labels import label", "", 0, false, "labels.py"},
		{"try and except", "try:\n    from decoy import label\nexcept ImportError:\n    from labels import label", "", 0, false, "labels.py"},
		{"optional replacement", "from decoy import label\nif choice:\n    from labels import label", "", 0, false, "labels.py"},
		{"three branches", "if choice:\n    from decoy import label\nelif other:\n    from labels import label\nelse:\n    from missing import label\nif more:\n    from labels import label", "", 0, false, "labels.py"},
		{"branches of another file", "from either import label", "", 0, false, "labels.py"},
		{"later import", "if choice:\n    from decoy import label\nelse:\n    from missing import label\nfrom labels import label", "labels.py", 0, true, ""},
		{"later import in the branch", "if choice:\n    from decoy import label\n    from labels import label", "labels.py", 0, true, ""},
		{"one function in two ways", "try:\n    from .labels import label\nexcept ImportError:\n    from again import label", "labels.py", 0, true, ""},
		{"package, then file", "try:\n    from missing import label\nexcept ImportError:\n    from labels import label", "labels.py", 0, true, ""},
		{"file, then package", "try:\n    from labels import label\nexcept ImportError:\n    from missing import label", "", 0, false, ""},
		{"finally", "try:\n    from decoy import label\nfinally:\n    from labels import label", "labels.py", 0, true, ""},
		{"with, which can end early", "from decoy import label\nwith suppress(ImportError):\n    from labels import label", "", 0, false, "labels.py"},
		{"types last", "import typing\nfrom labels import label\nif typing.TYPE_CHECKING:\n    from decoy import label", "", 0, false, "decoy.py"},
		{"types only", "from typing import TYPE_CHECKING\nif (TYPE_CHECKING):\n    from labels import label", "labels.py", 0, false, ""},
		{"not for types, negated", "import typing\nif typing.TYPE_CHECKING or other:\n    from decoy import label\nif not typing.TYPE_CHECKING:\n    from labels import label", "", 0, false, "labels.py"},
		{"not for types", "from typing import TYPE_CHECKING\nif TYPE_CHECKING:\n    from decoy import label\nelse:\n    from labels import label", "labels.py", 0, true, ""},
		{"cycle", "from loop import label", "", 0, false, ""},
		{"seven", "from hop1 import label", "hop7.py", 7, false, ""},
		{"eight", "from hop1 import label", "hop8.py", 8, false, ""},
		{"nine", "from hop1 import label", "", 9, false, ""},
	} {
		for _, reverse := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/reverse=%t", tc.name, reverse), func(t *testing.T) {
				files := map[string]string{
					"app.py":    start + tc.statement + "\n" + view,
					"labels.py": labelDefinition + "\n",
					"decoy.py":  "def label(text):\n    return 'other'\n",
					"loop.py":   "from app import label\n",
					"again.py":  "from labels import label\n",
					"either.py": "try:\n    from decoy import label\nexcept ImportError:\n    from labels import label\n",
				}
				for i := 1; i < tc.hops; i++ {
					files[fmt.Sprintf("hop%d.py", i)] = fmt.Sprintf("from hop%d import label\n", i+1)
				}
				if tc.hops > 0 {
					files[fmt.Sprintf("hop%d.py", tc.hops)] = labelDefinition + "\n"
				}
				set := orderedPythonSet(t, files, reverse)
				var want analysis.Span
				if tc.target != "" {
					want = fixtureSpan(t, tc.target, files[tc.target], labelDefinition)
				}
				var last analysis.Span
				if tc.last != "" {
					last = fixtureSpan(t, tc.last, files[tc.last], strings.TrimSuffix(files[tc.last], "\n"))
				}
				checkStaticImport(t, set, want, last, tc.flowOnly)
			})
		}
	}
}

func checkStaticImport(t *testing.T, set *pythonSet, want, last analysis.Span, flowOnly bool) {
	t.Helper()
	routes := set.routeEntries()
	if len(routes) != 1 {
		t.Fatal("expected one handler")
	}
	route := routes[0]
	call := route.fn.ChildByFieldName("body").NamedChild(0).NamedChild(0)
	if call.Kind() != "call" || pyText(route.module, call) != "label(item)" {
		t.Fatal("missing call site")
	}
	m, defs := set.calledDefinition(route.module, call)
	var got analysis.Span
	if m != nil {
		if len(defs) != 1 {
			t.Fatalf("unexpected definitions: %v", defs)
		}
		got = parse.Span(m.file, defs[0])
	}
	if flowOnly {
		if got != (analysis.Span{}) {
			t.Errorf("definition %+v of a name with two bindings", got)
		}
	} else if got != want {
		t.Errorf("definition %+v, want %+v", got, want)
	}
	work := 0
	f := pythonWitnessTestFlow(set, route.module, &work)
	f.route = route
	f.parameters(route.fn)
	result := f.eval(call)
	if len(result.deps) != 1 {
		t.Fatalf("expected one input dependency, got %+v", result.deps)
	}
	app := string(route.module.src)
	source := fixtureSubspan(fixtureSpan(t, "app.py", app, "view(item)"), "view(", "item")
	argument := fixtureSubspan(fixtureSpan(t, "app.py", app, "label(item)"), "label(", "item")
	dep := result.deps[0].dep
	if dep.Source.Kind != "input_source" || dep.Source.Span != source ||
		len(dep.Transfers) == 0 || dep.Transfers[0].Kind != "value_reference" || dep.Transfers[0].Span != argument {
		t.Fatalf("expected input at %+v and argument at %+v, got %+v", source, argument, dep)
	}
	var definitions []analysis.Span
	for _, e := range f.context {
		if e.Kind == "helper_definition" {
			definitions = append(definitions, e.Span)
		}
	}
	if want == (analysis.Span{}) {
		var followed []analysis.Span
		if last != (analysis.Span{}) {
			followed = []analysis.Span{last}
		}
		if len(result.gaps) != 1 || result.gaps[0].Kind != "python_call_unresolved" ||
			result.gaps[0].At != parse.Span(route.module.file, call) || result.deps[0].protection != "unknown" ||
			!slices.Equal(definitions, followed) {
			t.Fatalf("expected unresolved call that follows %+v, got context %+v and result %+v", followed, f.context, result)
		}
		return
	}
	if len(result.gaps) != 0 || !slices.Equal(definitions, []analysis.Span{want}) {
		t.Fatalf("expected one expansion of %+v, got %+v with gaps %+v", want, definitions, result.gaps)
	}
}

// TestPythonOpenCall: a call with two possible functions follows the last import. The entry shows
// a gap at it, also when the call gets no input, no record is lost, and what the function hands
// back never counts as protected.
func TestPythonOpenCall(t *testing.T) {
	const run = "import os\ndef go(c):\n    os.system(c)\n"
	const app = "import os, threading\nfrom flask import Flask, request\napp = Flask(__name__)\n"
	const route = "@app.route('/x')\ndef view():\n    "
	branches := func(name string) string {
		return fmt.Sprintf("if choice:\n    from a import %[1]s\nelse:\n    from b import %[1]s\n", name)
	}
	for _, tc := range []struct {
		name, a, b, head, body string
		gap                    string   // the text of the call, "" for none
		want                   []string // the command records, by entry, file and source
	}{
		{"operation in the function", run, run, "", "go(request.args['c'])", "go(request.args['c'])", []string{"http b.py request.args"}},
		{"thread", run, run, "", "threading.Thread(target=go, args=(request.args['c'],)).start()", "go", []string{"http b.py request.args"}},
		{"source in the function", "def go():\n    return 'a'\n", "from flask import request\ndef go():\n    return request.form['c']\n", "", "os.system(go())", "go()", []string{"http main.py request.form"}},
		{"source in a field", "def go():\n    return {}\n", "from flask import request\ndef go():\n    return {'c': int(request.form['c'])}\n", "", "os.system(str(go()['c']))", "go()", []string{"http main.py request.form"}},
		{"no input", "def go():\n    return 'a'\n", "def go():\n    return 'b'\n", "", "os.system(go())", "go()", nil},
		{"safe in one of them", "def go(c):\n    return c\n", "import shlex\ndef go(c):\n    return shlex.quote(c)\n", "", "os.system('ls ' + go(request.args['c']))", "go(request.args['c'])", []string{"http main.py request.args"}},
		{"other one hands the argument back", "def go(c):\n    return c\n", "def go(c):\n    return 'b'\n", "", "os.system(go(request.args['c']))", "go(request.args['c'])", []string{"http main.py request.args"}},
		{"safe in a function that is handed back", "def go():\n    return str\n", "import shlex\ndef inner(c):\n    return shlex.quote(c)\ndef go():\n    return inner\n", "", "f = go()\n    os.system('ls ' + f(request.args['c']))", "go()", []string{"http main.py request.args"}},
		{"safe in a closure that is handed back", "def go():\n    return str\n", "import shlex\ndef go():\n    x = 1\n    def inner(c):\n        return shlex.quote(c)\n    return inner\n", "", "f = go()\n    os.system('ls ' + f(request.args['c']))", "go()", []string{"http main.py request.args"}},
		{"operation in a function that is handed back", "def go():\n    return str\n", "import os\ndef go():\n    def inner(c):\n        os.system(c)\n    return inner\n", "", "f = go()\n    f(request.args['c'])", "go()", []string{"http b.py request.args", "function b.py c"}},
		{"one import", run, run, "from b import go\n", "go(request.args['c'])", "", []string{"http b.py request.args"}},
	} {
		for _, reverse := range []bool{false, true} {
			head := tc.head
			if head == "" {
				head = branches("go")
			}
			main := app + head + route + tc.body + "\n    return 'ok'\n"
			set := orderedPythonSet(t, map[string]string{"a.py": tc.a, "b.py": tc.b, "main.py": main}, reverse)
			out, err := set.report("", nil)
			if err != nil {
				t.Fatal(err)
			}
			entries, gaps := map[string]string{}, []string{}
			for _, e := range out.Entries {
				entries[e.ID] = e.Kind
				for _, g := range e.Gaps {
					if g.Kind == "python_call_unresolved" {
						gaps = append(gaps, main[g.At.StartByte:g.At.EndByte])
					}
				}
			}
			var got []string
			for _, u := range out.Uses {
				if u.Kind != "command_execution_candidate" || u.Sink.Span.File == "a.py" {
					continue // nothing calls the function of a.py: it has a record of its own
				}
				got = append(got, entries[u.EntryID]+" "+u.Sink.Span.File+" "+u.Dependencies[0].Source.Text)
				if tc.gap != "" && u.Sink.Span.File == "main.py" && (u.Completeness == nil || !slices.ContainsFunc(u.Completeness.Blockers, func(g analysis.Gap) bool { return g.Kind == "python_call_unresolved" })) {
					t.Errorf("%s: the open call does not keep the record open: %+v", tc.name, u.Completeness)
				}
			}
			if !slices.Equal(got, tc.want) || tc.gap == "" && len(gaps) > 0 || tc.gap != "" && !slices.Equal(gaps, []string{tc.gap}) {
				t.Errorf("%s, reverse=%t: records %v, want %v; gaps %q", tc.name, reverse, got, tc.want, gaps)
			}
		}
	}
	set := orderedPythonSet(t, map[string]string{"a.py": app, "b.py": app, "main.py": "from flask import request\n" + branches("app") + route + "return 'x'\n"}, false)
	if routes := set.routeEntries(); len(routes) != 1 || routes[0].route.Method != "GET" {
		t.Errorf("application of two branches: %+v", routes)
	}
	// A long chain is not followed to its end: the name counts as not certain.
	for _, tc := range []struct {
		modules int
		certain bool
	}{{maxImportPlaces - 2, true}, {maxImportPlaces + 2, false}} {
		files := map[string]string{"base.py": run, fmt.Sprintf("m%d.py", tc.modules): "from base import go\n"}
		for i := range tc.modules {
			files[fmt.Sprintf("m%d.py", i)] = fmt.Sprintf("try:\n    from m%d import go\nexcept ImportError:\n    from base import go\n", i+1)
		}
		chain := orderedPythonSet(t, files, false)
		if got := chain.certain(chain.modules["m0.py"], "go"); got != tc.certain {
			t.Errorf("chain of %d modules: certain %t", tc.modules, got)
		}
	}
	// The readers of a proof enter a function too.
	set = orderedPythonSet(t, map[string]string{"a.py": "def go(c):\n    return c\n", "b.py": "def go(c):\n    return c\n", "main.py": branches("go") + "def outer(c):\n    return go(c)\n"}, false)
	m := set.modules["main.py"]
	if set.stableWitnessReference(m, "go") || set.callableSummary(m, m.funcs["outer"]).Closed() || set.witnessPlan(m, m.funcs["outer"]).reason == "" {
		t.Error("a proof uses a function that is not certain")
	}
}
