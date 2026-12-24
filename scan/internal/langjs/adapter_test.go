package langjs

import (
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func TestSameFactEveryLanguage(t *testing.T) {
	parsers, err := newParsers()
	if err != nil {
		t.Fatal(err)
	}
	defer parsers.close()
	for _, file := range []string{"a.js", "a.ts"} {
		t.Run(file, func(t *testing.T) {
			read := func(t *testing.T, source string) *sourceModule {
				t.Helper()
				src := []byte(source)
				tree := parsers.forPath(file).Parse(src, nil)
				if tree == nil {
					t.Fatal("no syntax tree")
				}
				t.Cleanup(tree.Close)
				if tree.RootNode().HasError() {
					t.Fatalf("invalid syntax: %s", source)
				}
				return &sourceModule{file: file, src: src, tree: tree}
			}
			t.Run("guards", func(t *testing.T) { checkAdapterGuards(t, read) })
			t.Run("bindings", func(t *testing.T) { checkAdapterBindings(t, read, file) })
			t.Run("returns", func(t *testing.T) { checkAdapterReturns(t, read, file) })
			t.Run("unread", func(t *testing.T) { checkAdapterUnread(t, read, file) })
		})
	}
}

func adapterNode(t *testing.T, m *sourceModule, kind, text string) *sitter.Node {
	t.Helper()
	start := strings.LastIndex(string(m.src), text)
	if start < 0 {
		t.Fatalf("missing %q", text)
	}
	n := parse.NodeAt(m.tree.RootNode(), start, start+len(text))
	if n == nil || n.Kind() != kind {
		t.Fatalf("want %s at %q, got %v", kind, text, n)
	}
	return n
}

func checkAdapterGuards(t *testing.T, read func(*testing.T, string) *sourceModule) {
	for _, c := range []struct {
		name, body string
		exits      bool
	}{
		{"return", "return;", true},
		{"falls through", "note();", false},
		{"one arm", "if (other) return;", false},
		{"unknown call", "stop();", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			fn := "function f() { if (bad) { " + c.body + " } sink(x); }"
			m := read(t, "import { abort as stop } from 'pebble'; "+fn)
			call := adapterNode(t, m, "call_expression", "sink(x)")
			lang := m.guardLang()
			var sites []parse.GuardSite
			scope := lang.Climb(call, func(g parse.GuardSite) { sites = append(sites, g) })
			if scope == nil || scope.Id() != adapterNode(t, m, "function_declaration", fn).Id() {
				t.Fatal("wrong enclosing function")
			}
			if !c.exits && len(sites) == 0 {
				return
			}
			if !c.exits || len(sites) != 1 || guardSiteLabel(lang, sites[0]) != "terminating_guard/rejects/(bad)" ||
				sites[0].Cond.Id() != adapterNode(t, m, "parenthesized_expression", "(bad)").Id() {
				t.Fatalf("unexpected guards: %v", sites)
			}
		})
	}
	for _, c := range []struct {
		name, body      string
		base, component bool
	}{
		{"assignment", "x = seed; sink(x);", true, true},
		{"update", "x++; sink(x);", false, true},
		{"shadow", "const x = seed; sink(x);", false, true},
		{"enclosing", "x = sink(x);", false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := read(t, "function f(x) { if (x) return; { "+c.body+" } }")
			call := adapterNode(t, m, "call_expression", "sink(x)")
			from := adapterNode(t, m, "if_statement", "if (x) return;").EndByte()
			component, base := componentBindingLanguage(m), m.guardLang()
			scope := base.Scope(call)
			if got := component.AssignedBetween(scope, from, call.StartByte(), []string{"x"}); got != c.component {
				t.Errorf("component write = %v, want %v", got, c.component)
			}
			if got := base.AssignedBetween(scope, from, call.StartByte(), []string{"x"}); got != c.base {
				t.Errorf("base write = %v, want %v", got, c.base)
			}
		})
	}
}

func checkAdapterBindings(t *testing.T, read func(*testing.T, string) *sourceModule, file string) {
	decl := "x = seed"
	if file == "a.ts" {
		decl = "x: string = seed"
	}
	for _, c := range []struct {
		name, prefix string
		count        int
	}{
		{"once", "const " + decl + "; ", 1},
		{"absent", "", 0},
		{"twice", "let " + decl + "; x = other; ", 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := read(t, c.prefix+"use(x);")
			at := adapterNode(t, m, "identifier", "x").StartByte()
			b := m.nameBindings()
			once := b.Once("x", at)
			if len(b.All("x")) != c.count || b.Opened(at) || (once != nil) != (c.count == 1) {
				t.Fatalf("all=%d opened=%v once=%v", len(b.All("x")), b.Opened(at), once)
			}
			if once != nil {
				want := adapterNode(t, m, "variable_declarator", decl)
				if once.Parent.Id() != want.Id() || once.At != want.StartByte() || once.Field != "name" {
					t.Fatalf("binding %v, want %s", once, decl)
				}
			}
		})
	}
}

func checkAdapterReturns(t *testing.T, read func(*testing.T, string) *sourceModule, file string) {
	cast := ""
	if file == "a.ts" {
		cast = " as () => void"
	}
	for _, c := range []struct {
		name, expr, label string
	}{
		{"exposed", "(() => sink())" + cast, "function returned by make"},
		{"argument", "wrap(() => sink())", ""},
		{"spread", "wrap(...[() => sink()])", ""},
		{"left", "(() => sink()) && other", ""},
		{"right", "other && (() => sink())", "function returned by make"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := read(t, "function make() { return "+c.expr+"; }")
			arrow := adapterNode(t, m, "arrow_function", "() => sink()")
			if got := parse.Returned(arrow, jsReturnGrammar); got != (c.label != "") {
				t.Errorf("returned = %v", got)
			}
			sink := adapterNode(t, m, "call_expression", "sink()")
			fn, label, ok, _ := parse.EnclosingCallable(m.tree.RootNode(), sink.StartByte(), sink.EndByte(), func(n *sitter.Node) (parse.Callable, bool) {
				return jsCallable(n, m.src)
			}, jsDecorator)
			if !ok || fn.Id() != arrow.Id() || label != c.label {
				t.Fatalf("callable %v label %q, want %q at the arrow", fn, label, c.label)
			}
		})
	}
}

func checkAdapterUnread(t *testing.T, read func(*testing.T, string) *sourceModule, file string) {
	const def = "function check(v) { return v; }"
	const op = "run(x)"
	for _, c := range []struct {
		name, params, prefix, call string
		unused, eager              bool
	}{
		{"statement", "", "", "check(run(x))", true, true},
		{"assigned", "", "const y = ", "check(run(x))", false, true},
		{"awaited", "", "await ", "check(run(x))", true, true},
		{"absent", "", "run(x); ", "check(x)", true, false},
		{"deferred", "", "", "check(() => run(x))", true, false},
		{"shadowed", "check", "", "check(run(x))", true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			source := def + "\nasync function f(" + c.params + ") { " + c.prefix + c.call + "; }"
			m := read(t, source)
			adapterNode(t, m, "call_expression", c.call)
			operation := adapterNode(t, m, "call_expression", op)
			facts := unreadFacts(t, map[string]string{file: source}, file, c.call, op)
			var want []analysis.Span
			if c.eager {
				want = []analysis.Span{{File: file, StartByte: int(operation.StartByte()), EndByte: int(operation.EndByte())}}
			}
			if facts.ResultUnused != c.unused || !slices.Equal(facts.Receives, want) {
				t.Fatalf("unused=%v receives=%v, want %v %v", facts.ResultUnused, facts.Receives, c.unused, want)
			}
			d := facts.Definition
			if c.params != "" {
				if d != nil {
					t.Fatalf("shadowed definition: %v", d)
				}
			} else if d == nil || d.Text != def || d.Span != parse.Span(file, adapterNode(t, m, "function_declaration", def)) {
				t.Fatalf("definition %v, want %s", d, def)
			}
		})
	}
}
