package langpy

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func dependencyMarkerFlow(t testing.TB, imports, param string) (*pythonFlow, *sitter.Node) {
	t.Helper()
	s := pythonHTTPVerbSet(t, imports+"\ndef view("+param+"):\n    return q\n")
	m := s.modules["app.py"]
	fn := m.funcs["view"]
	f := pythonWitnessTestFlow(s, m, new(int))
	f.route = pythonRoute{module: m, fn: fn, route: analysis.Route{Framework: "fastapi", PathPattern: "/{q}"}}
	f.invocation.ID = "first"
	return f, fn.ChildByFieldName("parameters").NamedChild(0)
}

// TestPythonDependencyMarkers requires a qualified call so that aliases work
// without treating shadowed names or bare references as markers.
func TestPythonDependencyMarkers(t *testing.T) {
	for _, tc := range []struct {
		name, imports, expr, shadow, key string
		marker                           bool
	}{
		{"depends", "from fastapi import Depends as inject", "inject(load)", "", "fastapi.Depends", true},
		{"security", "import fastapi as api", "api.Security(load)", "", "fastapi.Security", true},
		{"params_depends", "import fastapi.params as p", "p.Depends(load)", "", "fastapi.params.Depends", true},
		{"params_security", "from fastapi.params import Security as auth", "auth(load)", "", "fastapi.params.Security", true},
		{"shadow", "import fastapi as api", "api.Depends(load)", "api", "", false},
		{"unbound", "", "fastapi.Depends(load)", "", "", false},
		{"bare", "", "Depends(load)", "", "", false},
		{"case", "import fastapi", "fastapi.depends(load)", "", "fastapi.depends", false},
		{"neighbor", "import fastapi", "fastapi.Query(load)", "", "fastapi.Query", false},
		{"module", "from other import Security", "Security(load)", "", "other.Security", false},
		{"suffix", "import fastapi.params as p", "p.SecurityExtra(load)", "", "fastapi.params.SecurityExtra", false},
		{"nested", "import fastapi", "wrap(other(), fastapi.Depends(load))", "", "", true},
		{"nested_miss", "import fastapi", "wrap(other(), fastapi.Depends)", "", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, param := dependencyMarkerFlow(t, tc.imports, "q = "+tc.expr)
			if tc.shadow != "" {
				f.env[tc.shadow] = pythonValue{}
			}
			value := param.ChildByFieldName("value")
			if value == nil || value.Kind() != "call" {
				t.Fatalf("missing call for %q", tc.expr)
			}
			fn := value.ChildByFieldName("function")
			if got := f.qualified(pyText(f.module, fn)); got != tc.key {
				t.Fatalf("qualified %s as %q, want %q", tc.expr, got, tc.key)
			}
			if got := f.pythonDependencyBinding(value); got != tc.marker {
				t.Fatalf("marker in %s = %t, want %t", tc.expr, got, tc.marker)
			}
		})
	}
}

// TestPythonDependencyOrigins checks the stored source for each invocation
// because an absent source also yields an unknown origin in the report.
func TestPythonDependencyOrigins(t *testing.T) {
	const imports = "import fastapi as api\nimport fastapi.params as p\nfrom typing import Annotated"
	for _, tc := range []struct {
		name, param, path, want string
	}{
		{"default", "q = api.Depends(load)", "/", "unknown"},
		{"default_path", "q = api.Security(load)", "/{q}", "unknown"},
		{"params_default", "q = p.Depends(load)", "/{q}", "unknown"},
		{"params_default_query", "q = p.Security(load)", "/", "unknown"},
		{"type", "q: Annotated[str, api.Depends(load)]", "/{q}", "unknown"},
		{"type_after_miss", "q: Annotated[str, api.Security(load)] = other()", "/", "unknown"},
		{"params_type", "q: Annotated[str, p.Depends(load)]", "/", "unknown"},
		{"params_type_path", "q: Annotated[str, p.Security(load)]", "/{q}", "unknown"},
		{"both", "q: Annotated[str, p.Depends(load)] = api.Security(load)", "/", "unknown"},
		{"reference", "q = api.Depends", "/{q}", "http.path"},
		{"ordinary", "q: str", "/", "http.query"},
		{"unrelated", "q: Annotated[str, api.Query()] = other()", "/{q}", "http.path"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, param := dependencyMarkerFlow(t, imports, tc.param)
			f.route.route.PathPattern = tc.path
			source := f.module.evidence("input_source", param)
			f.parameters(f.route.fn)

			// The path and dependency corrections apply only to acquisition.
			// The parameter still has its original query binding and source.
			inputs := f.invocation.Inputs
			if len(inputs) != 1 || inputs[0].Parameter != "q" || inputs[0].Role != "http.query" {
				t.Fatalf("unexpected parameter binding: %+v", inputs)
			}
			origin := inputs[0].Origin
			if origin.Kind != "external" || len(origin.Evidence) != 1 || origin.Evidence[0] != f.module.evidence("input_binding", param) {
				t.Fatalf("unexpected binding evidence: %+v", origin)
			}
			deps := f.env["q"].deps
			if len(deps) != 1 || deps[0].dep.Source != source || deps[0].protection != "raw" {
				t.Fatalf("unexpected parameter source: %+v", deps)
			}

			// Reuse the exact source in another invocation. A missing entry
			// would also produce an unknown origin during report assembly.
			f.invocation.ID = "second"
			f.route.route.Framework = "flask"
			f.route.route.PathPattern = "/<q>"
			f.recordInput(source, "query", "q")
			for _, check := range []struct{ id, want string }{{"first", tc.want}, {"second", "http.path"}} {
				got, ok := f.set.inputs[check.id][source]
				if !ok || got.origin != check.want {
					t.Errorf("invocation %s: present %t, origin %q, want %q", check.id, ok, got.origin, check.want)
				}
			}
		})
	}
}

// TestPythonDependencyReport keeps the neighboring query input distinct
// when a dependency overrides a path capture.
func TestPythonDependencyReport(t *testing.T) {
	const app = `from fastapi import FastAPI, Depends
app = FastAPI()
@app.get('/{q}')
def view(other: str, q = Depends(load)):
    return str(q) + str(other)
`
	r, err := Analyze(pythonFixture(t, map[string]string{"app.py": app}), "")
	if err != nil {
		t.Fatal(err)
	}
	// This handler yields a separate input record for each parameter.
	want := []struct{ text, origin string }{
		{"other: str", "http.query"},
		{"q = Depends(load)", "unknown"},
	}
	if len(r.Uses) != len(want) {
		t.Fatalf("got %d uses, want %d", len(r.Uses), len(want))
	}
	for j, u := range r.Uses {
		facts := u.InputFacts
		if u.Kind != "input_validation_candidate" || facts == nil || facts.Framework != "fastapi" || len(facts.Values) != 1 {
			t.Fatalf("unexpected input %d: %s, %+v", j, u.Kind, facts)
		}
		if u.InvocationContextID == "" || u.InvocationContextID != r.Uses[0].InvocationContextID {
			t.Fatalf("unexpected invocation for input %d: %q", j, u.InvocationContextID)
		}
		if err := facts.Validate(u.Dependencies); err != nil {
			t.Fatal(err)
		}
		v := facts.Values[0]
		if v.Dependency != 0 || v.Source.Text != want[j].text || v.Origin != want[j].origin ||
			v.InitialType != "unknown" || v.SinkType != "unknown" {
			t.Errorf("input %d: got %+v, want %q from %s", j, v, want[j].text, want[j].origin)
		}
	}
}
