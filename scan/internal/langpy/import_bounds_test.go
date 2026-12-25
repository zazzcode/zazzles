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
		strictOnly              bool
	}{
		{"missing", "from missing import label", "", 0, false},
		{"shadowed", "from labels import label\nlabel = other", "", 0, false},
		{"ambiguous", "if choice:\n    from labels import label\nelse:\n    from decoy import label", "", 0, true},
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
				checkStaticImport(t, set, want, tc.strictOnly)
			})
		}
	}
}

func checkStaticImport(t *testing.T, set *pythonSet, want analysis.Span, strictOnly bool) {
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
	if got != want {
		t.Errorf("definition %+v, want %+v", got, want)
	}
	// A conditional import has two bindings. Only the strict definition reader
	// checks uniqueness before resolving them.
	if strictOnly {
		return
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
