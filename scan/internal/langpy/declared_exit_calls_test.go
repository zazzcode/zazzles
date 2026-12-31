package langpy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Assert that each positive example reaches the key it is meant to exercise.
func checkExitBinding(t *testing.T, f *pythonFlow, key string) {
	t.Helper()
	if key == "" {
		return
	}
	fn := f.module.funcs["f"]
	stmt := pyBody(fn).NamedChild(0)
	if stmt.Kind() == "if_statement" {
		stmt = stmt.ChildByFieldName("consequence").NamedChild(0)
	}
	call := stmt.NamedChild(0)
	if call.Kind() != "call" {
		t.Fatalf("expected call for %s", key)
	}
	if got := f.qualified(pyText(f.module, calledFunction(call))); got != key {
		t.Fatalf("got %q, want %q", got, key)
	}
}

// Keep the inputs independent of the declaration. A local name can hide an import.
var exitStatements = []struct {
	name, imports, statement, shadow, key string
	exits                                 bool
}{
	{"flask", "from flask import abort as stop", "stop(400)", "", "flask.abort", true},
	{"werkzeug", "import werkzeug.exceptions as responses", "responses.abort(400)", "", "werkzeug.exceptions.abort", true},
	{"sys", "import sys", "sys.exit()", "", "sys.exit", true},
	{"bare", "from fastapi import HTTPException", "HTTPException(404)", "", "fastapi.HTTPException", true},
	{"raise", "from fastapi import HTTPException", "raise HTTPException(404)", "", "", true},
	{"raise unknown", "", "raise Other()", "", "", true},
	{"shadow", "from flask import abort as stop", "stop(400)", "stop", "", false},
	{"other", "import other", "other.abort(400)", "", "", false},
	{"unbound", "", "sys.exit()", "", "", false},
	{"case", "import sys", "sys.Exit()", "", "", false},
	{"value", "import sys", "sys.exit", "", "", false},
	{"wrapped", "import sys", "wrap(sys.exit())", "", "", false},
	{"assignment", "import sys", "result = sys.exit()", "", "", false},
	{"complete", "import sys", "if x:\n        sys.exit()\n    else:\n        return", "", "", true},
	{"partial", "import sys", "if x:\n        sys.exit()", "", "", false},
}

func TestPythonExitStatements(t *testing.T) {
	for _, tc := range exitStatements {
		t.Run(tc.name, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, tc.imports+"\ndef f(x):\n    "+tc.statement+"\n")
			f := pythonWitnessTestFlow(s, m, new(int))
			if tc.shadow != "" {
				f.env[tc.shadow] = pythonValue{}
			}
			checkExitBinding(t, f, tc.key)
			if got := f.pyAlwaysExits(pyBody(m.funcs["f"])); got != tc.exits {
				t.Errorf("%s exits = %t, want %t", tc.statement, got, tc.exits)
			}
		})
	}
}

func exitImportEvidence(f *pythonFlow, call *sitter.Node) ([]analysis.Evidence, []analysis.Evidence) {
	use := analysis.CandidateUse{Dependencies: []analysis.Dependency{{SinkSlot: analysis.PathSlotFile}}}
	return f.pythonPathGuards(call, &use, map[string]bool{"x": true}, parse.NewPathGuardInfo())
}

// The separate return keeps the guard present even if the call stops matching.
var exitImports = []struct {
	name, imports, statement, shadow, key string
	roots                                 []string
}{
	{"flask", "import flask as app", "app.abort(400)", "", "flask.abort", []string{"app"}},
	{"werkzeug", "from werkzeug.exceptions import abort as stop", "stop(400)", "", "werkzeug.exceptions.abort", []string{"stop"}},
	{"sys", "import sys as system", "system.exit()", "", "sys.exit", []string{"system"}},
	{"bare", "from fastapi import HTTPException as Fail", "Fail(404)", "", "fastapi.HTTPException", []string{"Fail"}},
	{"raised", "from fastapi import HTTPException as Fail", "raise Fail(404)", "", "", []string{"Fail"}},
	{"shadow", "import sys", "sys.exit()", "sys", "", nil},
	{"other", "import other", "other.abort(400)", "", "", nil},
	{"unbound", "", "sys.exit()", "", "", nil},
	{"case", "import sys", "sys.Exit()", "", "", nil},
	{"twice", "import sys", "sys.exit()\n        sys.exit()", "", "", []string{"sys"}},
	{"sameNode", "import flask, sys", "sys.exit()\n        flask.abort(400)", "", "", []string{"sys"}},
	{"sameKeySeparate", "import flask as a\nimport flask as b", "b.abort(400)\n        a.abort(401)\n        b.abort(402)", "", "", []string{"b", "a"}},
	{"sameKeyShared", "import flask as a, flask as b", "b.abort(400)\n        a.abort(401)\n        b.abort(402)", "", "", []string{"b"}},
	{"order", "import sys\nimport flask", "flask.abort(400)\n        sys.exit()", "", "", []string{"flask", "sys"}},
}

func TestPythonExitImports(t *testing.T) {
	for _, tc := range exitImports {
		t.Run(tc.name, func(t *testing.T) {
			body := "if x not in ['a', 'b']:\n        " + tc.statement + "\n        return"
			s, m, _, _ := pythonWitnessTestFixture(t, tc.imports+"\ndef f(x):\n    "+body+"\n    use(x)\n")
			f := pythonWitnessTestFlow(s, m, new(int))
			if tc.shadow != "" {
				f.env[tc.shadow] = pythonValue{}
			}
			checkExitBinding(t, f, tc.key)
			fn := pyBody(m.funcs["f"])
			call := fn.NamedChild(1).NamedChild(0)
			if call.Kind() != "call" || pyText(m, call) != "use(x)" {
				t.Fatal("missing final call")
			}
			guards, decls := exitImportEvidence(f, call)
			if len(guards) != 1 || guards[0].Kind != parse.TerminatingGuardKind || guards[0].Text != body {
				t.Fatalf("guard = %+v, want %q", guards, body)
			}
			if len(decls) != len(tc.roots) {
				t.Fatalf("imports = %+v, want %v", decls, tc.roots)
			}
			for i, root := range tc.roots {
				imp := m.imports[root]
				if imp.node == nil {
					t.Fatalf("import %s missing", root)
				}
				if want := m.evidence("module_import", imp.node); decls[i] != want {
					t.Errorf("import %d = %+v, want %+v", i, decls[i], want)
				}
			}
		})
	}
}

func exitCallBenchmark(b *testing.B) (*pythonFlow, []*sitter.Node) {
	b.Helper()
	root := b.TempDir()
	var src strings.Builder
	src.WriteString("import flask\nimport werkzeug.exceptions as w\nimport sys\nimport fastapi\nimport other\ndef f(x):\n")
	for _, name := range []string{"flask.abort", "w.abort", "sys.exit", "fastapi.HTTPException", "other.abort", "sys.other", "other.exit", "unknown"} {
		src.WriteString("    if x not in ['a', 'b']:\n        " + name + "(1)\n        return\n")
	}
	src.WriteString("    use(x)\n")
	if err := os.WriteFile(filepath.Join(root, "app.py"), []byte(src.String()), 0600); err != nil {
		b.Fatal(err)
	}
	s, err := newPythonSet(root)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(s.close)
	m := s.modules["app.py"]
	f := pythonWitnessTestFlow(s, m, new(int))
	calls := finalNameCalls(b, m.funcs["f"], 9)
	for i, n := range calls[:8] {
		if f.pyAlwaysExits(n.Parent()) != (i < 4) {
			b.Fatalf("wrong statement result %d", i)
		}
	}
	if guards, decls := exitImportEvidence(f, calls[8]); len(guards) != 8 || len(decls) != 4 {
		b.Fatalf("got %d guards, %d declarations", len(guards), len(decls))
	}
	return f, calls
}

func BenchmarkPythonExitStatement(b *testing.B) {
	f, calls := exitCallBenchmark(b)
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		f.pyAlwaysExits(calls[i].Parent())
		i = (i + 1) % 8
	}
}

func BenchmarkPythonExitImports(b *testing.B) {
	f, calls := exitCallBenchmark(b)
	b.ReportAllocs()
	for b.Loop() {
		exitImportEvidence(f, calls[8])
	}
}
