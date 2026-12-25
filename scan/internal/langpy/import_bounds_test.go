package langpy

import (
	"fmt"
	"slices"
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
		flowOnly                bool // the strict reader takes no name with two bindings
	}{
		{"missing", "from missing import label", "", 0, false},
		{"shadowed", "from labels import label\nlabel = other", "", 0, false},
		{"one", "from labels import label", "labels.py", 0, false},
		{"if and else", "if choice:\n    from labels import label\nelse:\n    from decoy import label", "", 0, false},
		{"else and if", "if choice:\n    from decoy import label\nelse:\n    from labels import label", "", 0, false},
		{"try and except", "try:\n    from decoy import label\nexcept ImportError:\n    from labels import label", "", 0, false},
		{"optional replacement", "from decoy import label\nif choice:\n    from labels import label", "", 0, false},
		{"three branches", "if choice:\n    from decoy import label\nelif other:\n    from labels import label\nelse:\n    from missing import label\nif more:\n    from labels import label", "", 0, false},
		{"branches of another file", "from either import label", "", 0, false},
		{"later import", "if choice:\n    from decoy import label\nelse:\n    from missing import label\nfrom labels import label", "labels.py", 0, true},
		{"later import in the branch", "if choice:\n    from decoy import label\n    from labels import label", "labels.py", 0, true},
		{"one function in two ways", "try:\n    from .labels import label\nexcept ImportError:\n    from again import label", "labels.py", 0, true},
		{"package, then file", "try:\n    from missing import label\nexcept ImportError:\n    from labels import label", "labels.py", 0, true},
		{"file, then package", "try:\n    from labels import label\nexcept ImportError:\n    from missing import label", "", 0, false},
		{"only for types", "import typing\nfrom labels import label\nif typing.TYPE_CHECKING:\n    from decoy import label", "labels.py", 0, true},
		{"not for types", "from typing import TYPE_CHECKING\nif TYPE_CHECKING:\n    from decoy import label\nelse:\n    from labels import label", "labels.py", 0, true},
		{"cycle", "from loop import label", "", 0, false},
		{"seven", "from hop1 import label", "hop7.py", 7, false},
		{"eight", "from hop1 import label", "hop8.py", 8, false},
		{"nine", "from hop1 import label", "", 9, false},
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
				checkStaticImport(t, set, want, tc.flowOnly)
			})
		}
	}
}

func checkStaticImport(t *testing.T, set *pythonSet, want analysis.Span, flowOnly bool) {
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
	if want == (analysis.Span{}) {
		if len(result.gaps) != 1 || result.gaps[0].Kind != "python_call_unresolved" ||
			result.gaps[0].At != parse.Span(route.module.file, call) || result.deps[0].protection != "unknown" ||
			slices.ContainsFunc(f.context, func(e analysis.Evidence) bool { return e.Kind == "helper_definition" }) {
			t.Fatalf("expected unresolved call, got context %+v and result %+v", f.context, result)
		}
		return
	}
	var definitions []analysis.Span
	for _, e := range f.context {
		if e.Kind == "helper_definition" {
			definitions = append(definitions, e.Span)
		}
	}
	if len(result.gaps) != 0 || !slices.Equal(definitions, []analysis.Span{want}) {
		t.Fatalf("expected one expansion of %+v, got %+v with gaps %+v", want, definitions, result.gaps)
	}
}

// TestPythonImportedObjects: what is no call keeps what every import of the name shares, and a
// change through one of several imports counts for each of them.
func TestPythonImportedObjects(t *testing.T) {
	const branches = "if choice:\n    from a import %[1]s\nelse:\n    from b import %[1]s\n"
	const app = "from flask import Flask\napp = Flask(__name__)\n"
	router := func(name string) string {
		return "from fastapi import APIRouter\nrouter = APIRouter()\n@router.get('/" + name + "')\ndef view(item):\n    return item\n"
	}
	routes := func(files map[string]string, reverse bool) (out []string) {
		for _, r := range orderedPythonSet(t, files, reverse).routeEntries() {
			out = append(out, r.route.Method+" "+r.route.PathPattern)
		}
		slices.Sort(out)
		return out
	}
	for _, reverse := range []bool{false, true} {
		got := routes(map[string]string{"a.py": app, "b.py": app,
			"main.py": fmt.Sprintf(branches, "app") + "@app.route('/x')\ndef view():\n    return 'x'\n"}, reverse)
		if !slices.Equal(got, []string{"GET /x"}) {
			t.Errorf("application in two branches: %v", got)
		}
		got = routes(map[string]string{"a.py": router("a"), "b.py": router("b"),
			"main.py": "from fastapi import FastAPI\napp = FastAPI()\n" + fmt.Sprintf(branches, "router") + "app.include_router(router, prefix='/api')\n"}, reverse)
		if !slices.Equal(got, []string{"GET /api/a", "GET /api/b"}) {
			t.Errorf("router in two branches: %v", got)
		}
		set := orderedPythonSet(t, map[string]string{"a.py": "TABLE = {}\n", "b.py": "TABLE = {}\n",
			"main.py": fmt.Sprintf(branches, "TABLE") + "TABLE['x'] = choice\n"}, reverse)
		if !set.staticInvalid["a.py:TABLE"] || !set.staticInvalid["b.py:TABLE"] {
			t.Errorf("table that is changed in two branches: %v", set.staticInvalid)
		}
	}
}
