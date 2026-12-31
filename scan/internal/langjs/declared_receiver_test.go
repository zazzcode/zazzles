package langjs

import (
	"maps"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// Each column answers a separate question. An unresolved method can
// both leave its receiver alone and be treated as calling a function.
var receiverExamples = []struct {
	names          string
	read, callback bool
}{
	{"at concat entries flat includes indexOf join keys slice values", true, false},
	{"every filter find flatMap forEach map reduce some", true, true},
	{"catch finally findIndex findLast findLastIndex from nextTick Promise queueMicrotask reduceRight replace replaceAll setImmediate setInterval setTimeout sort then toSorted", false, true},
	{"push indexof FlatMap maps unknown", false, false},
}

// TestJSReceiverRoles keeps read and callback membership independent because some
// names serve both roles.
func TestJSReceiverRoles(t *testing.T) {
	for _, group := range receiverExamples {
		for _, name := range strings.Fields(group.names) {
			t.Run(name, func(t *testing.T) {
				for _, prefix := range []string{"rows.", ""} {
					if prefix == "" && (name == "catch" || name == "finally") {
						continue // reserved words
					}
					f, call := parsedReceiverCall(t, "calls.js", prefix+name+"(fn)")
					if got := f.set.languageCallback(f.module, call, nil); got != group.callback {
						t.Errorf("%s callback = %t, want %t", prefix+name, got, group.callback)
					}
					checkReceiverWrites(t, f.module, "rows", "", false, false, prefix != "" && !group.read)
				}
			})
		}
	}
}

func parsedReceiverCall(t testing.TB, file, text string) (*flow, *sitter.Node) {
	t.Helper()
	f := independentModule(t, file, text)
	root := f.module.tree.RootNode()
	var calls []*sitter.Node
	walkCalls(root, func(n *sitter.Node) { calls = append(calls, n) })
	if root.HasError() || len(calls) != 1 {
		t.Fatalf("%q: expected a single parsed call, got %s", text, root.ToSexp())
	}
	return f, calls[0]
}

// TestJSReceiverBindings varies the binding because resolution can bypass callback
// lookup while the property still decides writes.
func TestJSReceiverBindings(t *testing.T) {
	for _, tc := range []struct {
		source          string
		callback, write bool
	}{
		{"rows.map()", true, false},
		{"rows.sort()", true, true},
		{"function map(fn) {} map(fn)", false, false},
		{"const rows = { map(fn) {} }; rows.map(fn)", false, false},
		{"const rows = { sort(fn) {} }; rows.sort(fn)", false, true},
	} {
		t.Run(tc.source, func(t *testing.T) {
			f, call := parsedReceiverCall(t, "calls.ts", tc.source)
			if got := f.set.languageCallback(f.module, call, nil); got != tc.callback {
				t.Errorf("callback = %t, want %t", got, tc.callback)
			}
			checkReceiverWrites(t, f.module, "rows", "", true, false, tc.write)
		})
	}
}

// Both calls share one cache. An ordinary lookup can be the one that fills it.
func checkReceiverWrites(t *testing.T, m *sourceModule, name, by string, methodsFirst, ordinary, withMethods bool) {
	t.Helper()
	for _, methods := range []bool{methodsFirst, !methodsFirst} {
		want := ordinary
		if methods {
			want = withMethods
		}
		if got := m.writesTo(name, by, methods); got != want {
			t.Errorf("writesTo(%q, %q, %t) = %t, want %t with %v", name, by, methods, got, want, m.written)
		}
	}
}

// TestJSReceiverCache queries both ways first because the cached counts must answer
// either question.
func TestJSReceiverCache(t *testing.T) {
	for _, first := range []bool{false, true} {
		for _, tc := range []struct {
			source               string
			assignments, methods int
		}{
			{"module.exports.rows = []; exports.rows.sort()", 1, 1},
			{"exports.rows = []; module.exports.rows.map(fn)", 1, 0},
			{"rows = []; rows = []; rows.map(fn)", 2, 0},
			{"rows = []; rows = []; rows.sort()", 2, 1},
			{"rows.sort(); rows.sort()", 0, 2},
			{"const rows = []", 0, 0},
		} {
			order := "ordinaryFirst"
			if first {
				order = "methodsFirst"
			}
			t.Run(order+"/"+tc.source, func(t *testing.T) {
				m := independentModule(t, "a.js", tc.source).module
				ordinary := tc.assignments > 1
				checkReceiverWrites(t, m, "rows", "rows", first, ordinary, ordinary || tc.methods != 0)
				if m.written["rows"] != tc.assignments || m.written["rows()"] != tc.methods {
					t.Errorf("methods first %t: got %v, want %d assignments and %d calls", first, m.written, tc.assignments, tc.methods)
				}
				if tc.assignments == 1 && !m.writesTo("rows", "", false) {
					t.Error("lost the definition when no assignment was excluded")
				}
			})
		}
	}
}

// TestJSReceiverTargets separates writes to a parent or child from method calls on
// the exact target.
func TestJSReceiverTargets(t *testing.T) {
	for _, tc := range []struct {
		source, target    string
		ordinary, methods bool
	}{
		{"rows.id = 1", "rows", true, true},
		{"rows[0] = 1", "rows", true, true},
		{"rows = []", "rows.id", true, true},
		{"rows = []", "rows[0]", false, false},
		{"rowsOther = []", "rows", false, false},
		{"rows.id.sort()", "rows", false, false},
		{"rows.sort()", "rows.id", false, false},
		{"rows.id.sort()", "rows.id", false, true},
		{"rows.id++; rows.map(fn)", "rows", true, true},
		{"rows += other", "rows", true, true},
		{"delete rows.id", "rows", true, true},
		{"for (rows of others) {}", "rows", true, true},
	} {
		t.Run(tc.source+"/"+tc.target, func(t *testing.T) {
			m := independentModule(t, "targets.js", tc.source).module
			checkReceiverWrites(t, m, tc.target, "", false, tc.ordinary, tc.methods)
		})
	}
}

// TestJSReceiverChangedLater keeps the alias distinct from its initializer because
// only the name used for a call gets its marker.
func TestJSReceiverChangedLater(t *testing.T) {
	for _, tc := range []struct {
		value   string
		changed bool
	}{{"[]", true}, {"{}", true}, {"1", false}} {
		for _, name := range []string{"alias", "rows"} {
			t.Run(name+tc.value, func(t *testing.T) {
				f, _ := parsedReceiverCall(t, "later.ts", "const rows = "+tc.value+"; const alias = rows; "+name+".sort()")
				m := f.module
				root := m.tree.RootNode()
				value := routeValue{m: m, n: root.NamedChild(0).NamedChild(0).ChildByFieldName("value")}
				ref := routeValue{m: m, n: root.NamedChild(1).NamedChild(0).ChildByFieldName("name")}
				if changedLater(ref, value) != (name == "alias" && tc.changed) || changedLater(value, value) != (name == "rows" && tc.changed) {
					t.Errorf("unexpected change for %s with %s.sort(), writes %v", tc.value, name, m.written)
				}
			})
		}
	}
}

// TestJSReceiverSeeds isolates changes to a loop variable from changes to the handler
// it names.
func TestJSReceiverSeeds(t *testing.T) {
	for _, statement := range []string{"", "item.sort()", "handler.sort()", "item.map(fn)", "handler.map(fn)"} {
		t.Run(statement, func(t *testing.T) {
			f := independentModule(t, "loop.js", "function handler() {} for (const item of [handler]) { "+statement+" }")
			m := f.module
			loop := m.tree.RootNode().NamedChild(1)
			pattern, list, ok := loopAt(m, loop)
			if !ok || m.funcs["handler"] == nil {
				t.Fatal("missing loop or handler")
			}
			elem := list.NamedChild(0)
			row := &loopRow{m: m, loop: loop, pattern: pattern, value: routeValue{m: m, n: elem}}
			if v := f.set.picked(m, pattern, "item", row.value); v.m != m || !sameNode(v.n, elem) || elem.Utf8Text(m.src) != "handler" {
				t.Fatal("loop did not select handler")
			}
			if m.writesTo("item", "", false) {
				t.Fatal("unexpected assignment")
			}
			want := registrationSeeds{"item": elem}
			if strings.HasSuffix(statement, ".sort()") {
				want = nil
			}
			if got := f.set.seedsOf(m, row); !maps.EqualFunc(got, want, sameNode) {
				t.Errorf("seeds = %v, want %v", got, want)
			}
		})
	}
}

// BenchmarkJSReceiverWrites reuses the parsed module and bindings to separate the
// cost of filling the cache from reading it.
func BenchmarkJSReceiverWrites(b *testing.B) {
	for _, reset := range []bool{false, true} {
		label := "cached"
		if reset {
			label = "fill"
		}
		b.Run(label, func(b *testing.B) {
			m := independentModule(b, "writes.ts", "const rows = []; rows.slice(); rows.map(fn); rows.sort(); rows.push(x); other = [];").module
			if !m.writesTo("rows", "", true) || m.written["rows()"] != 2 {
				b.Fatal(m.written)
			}
			b.ReportAllocs()
			for b.Loop() {
				if reset {
					m.written = nil
				}
				if !m.writesTo("rows", "", true) {
					b.Fatal("lost method writes")
				}
			}
		})
	}
}
