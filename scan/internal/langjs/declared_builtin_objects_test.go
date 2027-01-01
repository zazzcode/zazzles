package langjs

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// The call index identifies a receiver even when it has no rule for
// the method. A call on a fresh instance has a different receiver key.
func TestJSBuiltinObjectCalls(t *testing.T) {
	for _, file := range []string{"calls.js", "calls.ts"} {
		for _, name := range strings.Fields("JSON Math Date Number String Object Array Boolean Infinity NaN Promise date DateTime") {
			t.Run(file+"/"+name, func(t *testing.T) {
				source := name + ".pick(); new " + name + "().pick(); " + name + ".pick()"
				f := independentModule(t, file, source)
				m := f.module
				var calls []*sitter.Node
				walkKinds(m.tree.RootNode(), map[string]bool{"call_expression": true}, func(n *sitter.Node) { calls = append(calls, n) })
				if len(calls) != 3 {
					t.Fatalf("got %d calls in %s", len(calls), source)
				}
				for i, call := range calls {
					want := callResolution{Reason: "unknown_receiver"}
					switch name {
					case "JSON", "Math", "Date", "Number", "String", "Object", "Array":
						want = callResolution{Kind: callBuiltinMethod, Receiver: "builtin:" + name, Method: "pick"}
						if i == 1 {
							want.Receiver += "#instance"
						}
					}
					if got := f.set.resolveCallSite(m, call); got != want || len(m.calls) != i {
						t.Errorf("fresh site %d got %+v and %d cached, want %+v and %d cached", i, got, len(m.calls), want, i)
					}
					for repeat := 0; repeat < 2; repeat++ {
						if got := f.set.callResolution(m, call); got != want || len(m.calls) != i+1 {
							t.Errorf("site %d read %d got %+v and %d cached, want %+v and %d cached", i, repeat, got, len(m.calls), want, i+1)
						}
					}
				}
			})
		}
	}
}

// Test the binding checks directly. An earlier return from call resolution
// can otherwise hide a broken unboundBuiltin check.
func TestJSBuiltinObjectBindings(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		builtin      bool
	}{
		{"global", "Math.pick()", true},
		{"import", "import Math from 'other'; Math.pick()", false},
		{"function", "function Math(){}; Math.pick()", false},
		{"variable", "const Math = other; Math.pick()", false},
		{"parameter", "function use(Math){Math.pick()}", false},
		{"inner", "function use(){const Math = other; Math.pick()}", false},
		{"assigned", "Math.pick(); Math = other", false},
		{"written", "Math.pick(); Math.other = value", false},
		{"unrelated", "Math.pick(); other.Math = value", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, calls := independentCalls(t, tc.source)
			if len(calls) != 1 {
				t.Fatalf("got %d calls", len(calls))
			}
			if got := f.set.unboundBuiltin(f.module, calls[0], "Math"); got != tc.builtin {
				t.Errorf("unbound Math in %s = %t, want %t", tc.source, got, tc.builtin)
			}
		})
	}
}

// The bare constructor check is narrower than instance resolution.
func TestJSBuiltinObjectConstructor(t *testing.T) {
	for _, tc := range []struct {
		name, params, expr, reason string
		reads                      uint64
	}{
		{"date", "x", "new Date(x)", "", 1},
		{"second", "x,y", "new Date(y)", "", 2},
		{"other", "x", "new Array(x)", "unmodeled_constructor", 1},
		{"shadow", "Date,x", "new Date(x)", "unmodeled_constructor", 2},
		{"case", "x", "new date(x)", "unmodeled_constructor", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "function f(" + tc.params + ") { return " + tc.expr + " }"
			c := summaryOf(t, map[string]string{"lib.js": src}, "lib.js", "f")
			if c.firstReason() != tc.reason || c.reads != tc.reads {
				t.Errorf("reason %q reads %b, want %q and %b", c.firstReason(), c.reads, tc.reason, tc.reads)
			}
		})
	}
}

// A summary may read Boolean, Infinity and NaN as constants even
// though the call index does not classify them as builtin receivers.
func TestJSBuiltinObjectConstants(t *testing.T) {
	for _, name := range strings.Fields("Array Date JSON Math Number Object String Boolean Infinity NaN Promise Other") {
		t.Run(name, func(t *testing.T) {
			f, calls := independentCalls(t, name+".pick()")
			want := "constant"
			if name == "Promise" || name == "Other" {
				want = ""
			}
			if got := moduleBindingClass(f.set, f.module, calls[0], name); got != want {
				t.Errorf("binding class %q, want %q", got, want)
			}
		})
	}
}
