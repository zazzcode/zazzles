package langpy

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	python "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func TestSameFactEveryLanguage(t *testing.T) {
	parser, err := parse.OpenParser(python.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	program := func(t *testing.T, src string) *pythonModule {
		t.Helper()
		tree := parser.Parse([]byte(src), nil)
		t.Cleanup(tree.Close)
		if tree.RootNode().HasError() {
			t.Fatalf("invalid source %q", src)
		}
		return &pythonModule{src: []byte(src), tree: tree, file: "a.py"}
	}
	checkGuardForms(t, program)
	checkBindingForms(t, program)
	checkReturnForms(t, program)
	checkUnreadCallForms(t, program)
}

func checkGuardForms(t *testing.T, program func(*testing.T, string) *pythonModule) {
	t.Helper()
	for _, tt := range []struct {
		name, imports, params, action string
		terminating                   bool
	}{
		{"return", "", "", "return", true},
		{"fallthrough", "", "", "note()", false},
		{"one arm", "", "", "if other:\n            return", false},
		{"unknown import", "from pebble import abort as stop\n", "", "stop()", false},
		// Characterize the current reader. Constructing an exception falls through in Python.
		{"constructor classified as exit", "from fastapi import HTTPException\n", "", "HTTPException(400)", true},
		{"raised", "from fastapi import HTTPException\n", "", "raise HTTPException(400)", true},
		{"unrelated constructor", "from pebble import HTTPException\n", "", "HTTPException(400)", false},
		{"shadowed constructor", "from fastapi import HTTPException\n", "HTTPException", "HTTPException(400)", false},
	} {
		t.Run("guard/"+tt.name, func(t *testing.T) {
			fn := "def f(" + tt.params + "):\n    if bad:\n        " + tt.action + "\n    sink(x)"
			m := program(t, tt.imports+fn+"\n")
			m.imports = map[string]pythonImport{}
			m.funcs = map[string]*sitter.Node{}
			m.declarations(m.tree.RootNode(), true)
			flow := &pythonFlow{module: m, imports: m.imports, env: map[string]pythonValue{}}
			flow.parameters(m.funcs["f"])
			forms := flow.guardLang()
			call := adapterNode(t, m, "call", "sink(x)")
			var sites []parse.GuardSite
			scope := forms.Climb(call, func(g parse.GuardSite) { sites = append(sites, g) })
			if !parse.SameNode(scope, adapterNode(t, m, "function_definition", fn)) {
				t.Fatal("wrong enclosing function")
			}
			if len(sites) > 1 || (len(sites) == 1) != tt.terminating {
				t.Fatalf("got %d guards, want terminating=%v", len(sites), tt.terminating)
			}
			if tt.terminating {
				g := sites[0]
				if g.Kind != parse.TerminatingGuardKind || g.Polarity == parse.GuardEnforcesWhenTrue || !parse.SameNode(g.Cond, adapterNode(t, m, "identifier", "bad")) {
					t.Fatalf("want terminating guard rejecting bad, got %+v", g)
				}
			}
		})
	}
}

func checkBindingForms(t *testing.T, program func(*testing.T, string) *pythonModule) {
	t.Helper()
	for _, tt := range []struct {
		name, prefix string
		writes       []string
		opened       bool
	}{
		{"assigned", "x = seed\n", []string{"x = seed"}, false},
		{"absent", "", nil, false},
		{"two writes", "x = seed\nx = other\n", []string{"x = seed", "x = other"}, false},
		{"wildcard", "x = seed\nfrom mystery import *\n", []string{"x = seed"}, true},
		{"annotation", "x: str\n", nil, false},
		{"initialized", "x: str = seed\n", []string{"x: str = seed"}, false},
		{"later annotation", "x = seed\nx: str\n", []string{"x = seed"}, false},
	} {
		t.Run("binding/"+tt.name, func(t *testing.T) {
			m := program(t, tt.prefix+"use(x)\n")
			read := adapterNode(t, m, "identifier", "x")
			bindings := (pyLine{f: &pythonFlow{module: m}}).bindings()
			all := bindings.All("x")
			if len(all) != len(tt.writes) {
				t.Fatalf("got %d bindings, want %d", len(all), len(tt.writes))
			}
			for i, write := range tt.writes {
				assignment := adapterNode(t, m, "assignment", write)
				if !parse.SameNode(all[i].Parent, assignment) || all[i].At != assignment.StartByte() || all[i].Field != "left" {
					t.Fatalf("binding %d = %+v, want %q", i, all[i], write)
				}
			}
			once := bindings.Once("x", read.StartByte())
			// Opened looks forward. The earlier assignment can be overwritten before the read.
			if bindings.Opened(read.StartByte()) || bindings.Opened(0) != tt.opened {
				t.Fatalf("Opened at start = %v, at read = %v, want %v then false", bindings.Opened(0), bindings.Opened(read.StartByte()), tt.opened)
			}
			if len(tt.writes) == 1 && !tt.opened {
				if once == nil || !parse.SameNode(once.Parent, all[0].Parent) || once.At != all[0].At {
					t.Fatalf("Once = %+v, want %q", once, tt.writes[0])
				}
			} else if once != nil {
				t.Fatalf("Once = %+v, want nil", once)
			}
		})
	}
}

func checkReturnForms(t *testing.T, program func(*testing.T, string) *pythonModule) {
	t.Helper()
	const lambda = "lambda: sink()"
	for _, tt := range []struct {
		name, value, label string
	}{
		{"direct", "(" + lambda + ")", "function returned by make"},
		{"argument", "wrap(" + lambda + ")", ""},
		{"starred", "wrap(*[" + lambda + "])", ""},
		{"left of and", "(" + lambda + ") and other", ""},
		{"right of and", "other and (" + lambda + ")", "function returned by make"},
	} {
		t.Run("return/"+tt.name, func(t *testing.T) {
			m := program(t, "def make():\n    return "+tt.value+"\n")
			fn := adapterNode(t, m, "lambda", lambda)
			if parse.Returned(fn, pyReturnGrammar) != (tt.label != "") {
				t.Fatalf("wrong direct return for %q", tt.value)
			}
			sink := adapterNode(t, m, "call", "sink()")
			got, label := enclosingPythonCallable(m.tree.RootNode(), m.src, sink.StartByte(), sink.EndByte())
			if !parse.SameNode(got, fn) || label != tt.label {
				t.Fatalf("got %v named %q, want %q named %q", got, label, lambda, tt.label)
			}
		})
	}
}

func checkUnreadCallForms(t *testing.T, program func(*testing.T, string) *pythonModule) {
	t.Helper()
	const definition = "def check(value):\n    return value"
	for _, tt := range []struct {
		name, prefix, call         string
		unused, receives, shadowed bool
	}{
		{"statement", "", "check(run(x))", true, true, false},
		{"assignment", "y = ", "check(run(x))", false, true, false},
		{"await", "async def f():\n    await ", "check(run(x))", true, true, false},
		{"absent", "", "check(x)", true, false, false},
		{"lambda", "", "check(lambda: run(x))", true, false, false},
		{"generator", "", "check(run(x) for x in items)", true, false, false},
		{"shadowed", "def f(check):\n    ", "check(run(x))", true, true, true},
	} {
		t.Run("unread/"+tt.name, func(t *testing.T) {
			src := definition + "\n" + tt.prefix + tt.call + "\n"
			m := program(t, src)
			adapterNode(t, m, "call", tt.call)
			var op *sitter.Node
			operation := ""
			if strings.Contains(tt.call, "run(x)") {
				operation = "run(x)"
				op = adapterNode(t, m, "call", operation)
			}
			// The fixture supplies a blocker to test enrichment.
			got := unreadFacts(t, map[string]string{"a.py": src}, tt.call, operation)
			if got.ResultUnused != tt.unused {
				t.Fatalf("ResultUnused = %v, want %v", got.ResultUnused, tt.unused)
			}
			if tt.receives {
				at := got.Receives
				// The synthetic sink in unreadFacts supplies only file and byte offsets.
				if len(at) != 1 || at[0].File != m.file || at[0].StartByte != int(op.StartByte()) || at[0].EndByte != int(op.EndByte()) {
					t.Fatalf("Receives = %v, want run(x) once", at)
				}
			} else if len(got.Receives) != 0 {
				t.Fatalf("Receives = %v, want none", got.Receives)
			}
			d := got.Definition
			if tt.shadowed {
				if d != nil {
					t.Fatalf("shadowed callee got definition %q", d.Text)
				}
			} else if d == nil || d.Span != parse.Span(m.file, adapterNode(t, m, "function_definition", definition)) || d.Text != definition || d.ModelText != definition {
				t.Fatalf("definition = %+v, want %q", d, definition)
			}
		})
	}
}

func adapterNode(t *testing.T, m *pythonModule, kind, source string) *sitter.Node {
	t.Helper()
	start := strings.LastIndex(string(m.src), source)
	if start < 0 {
		t.Fatalf("missing %q", source)
	}
	n := parse.NodeAt(m.tree.RootNode(), start, start+len(source))
	if n == nil || n.Kind() != kind {
		t.Fatalf("want %s at %q, got %v", kind, source, n)
	}
	return n
}
