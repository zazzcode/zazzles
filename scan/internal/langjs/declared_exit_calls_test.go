package langjs

import (
	"fmt"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A bare property is not enough. The receiver must still name the Node global.
var nodeExitExamples = []struct {
	name, source, key string
}{
	{"global", "process.exit(0)", "exit"},
	{"optional", "process?.exit(0)", "exit"},
	{"object", "other.exit(0)", ""},
	{"nested", "other.process.exit(0)", ""},
	{"wrongMethod", "process.Exit(0)", ""},
	{"otherRole", "process.notFound(0)", ""},
	{"computed", "process['exit'](0)", ""},
	{"local", "function f(){const process = other; process.exit(0)}", ""},
	{"parameter", "function f(process){process.exit(0)}", ""},
	{"module", "import process from 'process'; process.exit(0)", ""},
	{"top", "const process = other; process.exit(0)", ""},
}

func TestJSExitNode(t *testing.T) {
	for _, tc := range nodeExitExamples {
		t.Run(tc.name, func(t *testing.T) {
			f, calls := independentCalls(t, tc.source)
			if len(calls) != 1 || f.module.tree.RootNode().HasError() {
				t.Fatalf("got %d calls, want one and valid syntax", len(calls))
			}
			m, call := f.module, calls[0]
			if got := m.nodeProcessExit(call); got != (tc.key != "") {
				t.Errorf("Node exit = %t for %s", got, tc.source)
			}
			if nextNavigationExit(m, call) {
				t.Error("Node call recognized as a Next exit")
			}
		})
	}
}

func TestJSExitBranches(t *testing.T) {
	for _, tc := range []struct {
		body  string
		exits bool
	}{
		{"process.exit(0)", true},
		{"if (x) process.exit(0); else return", true},
		{"if (x) throw x; else process.exit(0)", true},
		{"if (x) process.exit(0)", false},
		{"if (x) process.exit(0); else other.exit(0)", false},
		{"const process=other; process.exit(0)", false},
	} {
		f, _ := independentCalls(t, "function f(x){"+tc.body+"}")
		body := f.module.tree.RootNode().NamedChild(0).ChildByFieldName("body")
		if got := f.module.jsAlwaysExits(body); got != tc.exits {
			t.Errorf("%s exits = %t, want %t", tc.body, got, tc.exits)
		}
	}
}

// Keep the same live first argument across all five exports. With no arguments
// or no dependencies, even a misclassified call would record no destination.
var navigationExamples = []struct {
	export             string
	exits, destination bool
}{
	{"redirect", true, true},
	{"permanentRedirect", true, true},
	{"notFound", true, false},
	{"forbidden", true, false},
	{"unauthorized", true, false},
	{"usePathname", false, false},
	{"unknown", false, false},
	{"Redirect", false, false},
	{"exit", false, false},
}

func navigationExample(t testing.TB, source string) (*flow, *sitter.Node) {
	t.Helper()
	f, calls := independentCalls(t, source)
	if len(calls) != 1 || f.module.tree.RootNode().HasError() {
		t.Fatalf("got %d calls in %q, want one and valid syntax", len(calls), source)
	}
	f.env = navigationInput()
	return f, calls[0]
}

func TestJSExitNext(t *testing.T) {
	for _, tc := range navigationExamples {
		t.Run(tc.export, func(t *testing.T) {
			decl := "import {" + tc.export + " as go} from 'next/navigation';"
			f, call := navigationExample(t, decl+" go(dest)")
			m := f.module
			if m.nodeProcessExit(call) {
				t.Error("Next call recognized as Node exit")
			}
			if got := nextNavigationExit(m, call); got != tc.exits {
				t.Errorf("Next exit = %t, want %t", got, tc.exits)
			}
			if got := nextNavigation(m, call.ChildByFieldName("function")); got != tc.export {
				t.Errorf("import = %q, want %q", got, tc.export)
			}
			if !reactClientModule(m) {
				t.Error("navigation import alone should select the client module")
			}
			contract := ""
			if tc.destination {
				contract = "next-redirect-v1"
			}
			checkNavigationDestination(t, f, call, "go", contract, decl, 0)
		})
	}
}

func checkNavigationDestination(t *testing.T, f *flow, call *sitter.Node, operation, contract, decl string, slot int) {
	t.Helper()
	fn := call.ChildByFieldName("function")
	if call.Kind() == "new_expression" {
		fn = call.ChildByFieldName("constructor")
	}
	f.interpreterCall(call, fn, call.ChildByFieldName("arguments"))
	if contract == "" {
		if len(f.uses) != 0 {
			t.Errorf("unexpected destination for %s", f.module.src)
		}
		return
	}
	if len(f.uses) != 1 || f.uses[0].Redirect == nil {
		t.Fatalf("want one redirect for %s, got %v", f.module.src, f.uses)
	}
	u := f.uses[0]
	r := u.Redirect
	if r.ContractID != contract || r.Operation != operation || r.DestinationOrigin != analysis.DestinationRequest ||
		u.Kind != "open_redirect_candidate" || u.Sink.Text != call.Utf8Text(f.module.src) ||
		u.ID != fmt.Sprintf("use::%s:%d:redirect:%d", f.module.file, call.StartByte(), slot) ||
		len(u.Dependencies) != 1 || u.Dependencies[0].Source.Text != "dest" || u.Dependencies[0].SinkSlot != "destination" ||
		len(r.Paths) != 1 || r.Paths[0].Dependency != 0 || r.Paths[0].Operand != "destination" {
		t.Errorf("wrong destination for %s: %+v", f.module.src, u)
	}
	want := []string{operation}
	if decl != "" {
		want = append(want, decl)
	}
	if len(u.Context) != len(want) {
		t.Fatalf("bindings %v, want %q", u.Context, want)
	}
	for i, text := range want {
		start := 0
		if i == 0 {
			start = int(fn.StartByte())
		}
		e := u.Context[i]
		if e.Kind != "sink_binding" || e.Text != text || e.Span.File != f.module.file || e.Span.StartByte != start || e.Span.EndByte != start+len(text) {
			t.Errorf("binding %d = %+v, want %q at %d", i, e, text, start)
		}
	}
}

func TestJSExitBindings(t *testing.T) {
	const named = "import {redirect as go} from 'next/navigation';"
	const direct = "import {redirect} from 'next/navigation';"
	const member = "import {NextResponse as R} from 'next/server';"
	for _, tc := range []struct {
		name, source, hook, op, contract, decl string
		client, exits                          bool
		slot                                   int
	}{
		{"wrongModule", "import {redirect as go} from 'elsewhere'; go(dest)", "", "", "", "", false, false, 0},
		{"namespace", "import * as nav from 'next/navigation'; nav.redirect(dest)", "", "", "", "", true, false, 0},
		{"shadowed", named + " function f(go){go(dest)}", "redirect", "", "", "", true, false, 0},
		{"direct", direct + " redirect(dest)", "redirect", "redirect", "next-redirect-v1", direct, true, true, 0},
		{"reversed", "import {notFound as redirect} from 'next/navigation'; redirect(dest)", "notFound", "", "", "", true, true, 0},
		{"empty", named + " go()", "redirect", "", "", "", true, true, 0},
		{"local", "function redirect(x){return x} redirect(dest)", "", "", "", "", false, false, 0},
		{"member", member + " R.redirect(dest)", "", "R.redirect", "next-redirect-v1", member, false, false, 0},
		{"status", "res.redirect(302,dest)", "", "res.redirect", "express-redirect-v1", "", false, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call := navigationExample(t, tc.source)
			f.response = "res"
			m := f.module
			if got := nextNavigationExit(m, call); got != tc.exits {
				t.Errorf("Next exit = %t, want %t", got, tc.exits)
			}
			if got := nextNavigation(m, call.ChildByFieldName("function")); got != tc.hook {
				t.Errorf("import = %q, want %q", got, tc.hook)
			}
			if got := reactClientModule(m); got != tc.client {
				t.Errorf("client = %t, want %t", got, tc.client)
			}
			checkNavigationDestination(t, f, call, tc.op, tc.contract, tc.decl, tc.slot)
		})
	}
}

// Keep the syntax check separate from the consumer that also receives constructors.
func TestJSExitTypeScript(t *testing.T) {
	const decl = "import {redirect as go} from 'next/navigation';"
	for _, tc := range []struct {
		expression string
		exits      bool
	}{
		{"go(dest) as never", true},
		{"await (go(dest) as never)", true},
		{"await await go(dest)", false},
		{"new go(dest)", false},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			f := independentModule(t, "calls.ts", decl+" async function f(dest: string){"+tc.expression+";}")
			root := f.module.tree.RootNode()
			if root.HasError() {
				t.Fatalf("invalid TypeScript: %s", root.ToSexp())
			}
			expr := root.NamedChild(1).ChildByFieldName("body").NamedChild(0).NamedChild(0)
			if got := nextNavigationExit(f.module, expr); got != tc.exits {
				t.Errorf("Next exit = %t, want %t", got, tc.exits)
			}
			if tc.expression == "new go(dest)" {
				if expr.Kind() != "new_expression" {
					t.Fatalf("unexpected constructor syntax %s", expr.Kind())
				}
				f.env = navigationInput()
				checkNavigationDestination(t, f, expr, "go", "next-redirect-v1", decl, 0)
			}
		})
	}
}

func navigationInput() map[string]value {
	return map[string]value{"dest": {deps: []analysis.Dependency{{Source: analysis.Evidence{Kind: "input_source", Text: "dest"}}}}}
}

// Benchmark the predicates with binding and syntax checks on pre-parsed calls.
func BenchmarkJSExitNode(b *testing.B) {
	var operations []func() bool
	for _, tc := range nodeExitExamples {
		f, calls := independentCalls(b, tc.source)
		operations = append(operations, func() bool { return f.module.nodeProcessExit(calls[0]) })
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		operations[i%len(operations)]()
	}
}

func BenchmarkJSExitNext(b *testing.B)        { benchmarkNavigation(b, false) }
func BenchmarkJSExitDestination(b *testing.B) { benchmarkNavigation(b, true) }

func benchmarkNavigation(b *testing.B, destination bool) {
	var operations []func()
	for _, tc := range navigationExamples {
		f, call := navigationExample(b, "import {"+tc.export+" as go} from 'next/navigation'; go(dest)")
		fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
		if destination {
			operations = append(operations, func() {
				f.uses = f.uses[:0]
				f.interpreterCall(call, fn, args)
			})
		} else {
			operations = append(operations, func() { nextNavigationExit(f.module, call) })
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		operations[i%len(operations)]()
	}
}
