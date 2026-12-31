package langjs

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// TestJSCallbackNames uses unbound names and plain receivers because browser and
// Node shortcuts can answer before the lookup.
func TestJSCallbackNames(t *testing.T) {
	for _, file := range []string{"calls.js", "calls.ts"} {
		for _, group := range receiverExamples {
			for _, name := range strings.Fields(group.names) {
				t.Run(file+"/"+name, func(t *testing.T) {
					for _, prefix := range []string{"rows.", ""} {
						if prefix == "" && (name == "catch" || name == "finally") {
							continue
						}
						expr := prefix + name
						f, call := parsedReceiverCall(t, file, expr+"(fn)")
						m := f.module
						callee := calleeOf(call)
						kind := "identifier"
						if prefix != "" {
							kind = "member_expression"
						}
						if callee.Kind() != kind || callee.Utf8Text(m.src) != expr {
							t.Fatalf("callee = %s, want %s %s", callee.ToSexp(), kind, expr)
						}
						arg := argumentAt(call.ChildByFieldName("arguments"), 0)
						if f.set.nodeCompletion(m, call, arg) {
							t.Fatal("early Node answer")
						}
						if got := f.set.languageCallback(m, call, arg); got != group.callback {
							t.Errorf("%s = %t, want %t", expr, got, group.callback)
						}
					}
				})
			}
		}
	}
}

// TestJSCallbackForms checks the parsed form because computed and parenthesized
// calls can look alike in source.
func TestJSCallbackForms(t *testing.T) {
	for _, tc := range []struct {
		text, kind string
		want       bool
	}{
		{"new Promise(fn)", "identifier", true},
		{"new promise(fn)", "identifier", false},
		{"rows['map'](fn)", "subscript_expression", false},
		{"(rows.map)(fn)", "member_expression", true},
		{"(map)(fn)", "identifier", true},
		{"toSortEd(fn)", "identifier", false},
		{"rows.toSortEd(fn)", "member_expression", false},
		{"rows.mapMore(fn)", "member_expression", false},
		{"rows.Finally(fn)", "member_expression", false},
		{"rows.Map(fn)", "member_expression", false},
	} {
		t.Run(tc.text, func(t *testing.T) {
			f := independentModule(t, "forms.js", tc.text)
			m := f.module
			root := m.tree.RootNode()
			if root.HasError() {
				t.Fatal(root.ToSexp())
			}
			call := root.NamedChild(0).NamedChild(0)
			if callee := calleeOf(call); callee == nil || callee.Kind() != tc.kind {
				t.Fatalf("unexpected parse %s", call.ToSexp())
			}
			if got := f.set.languageCallback(m, call, argumentAt(call.ChildByFieldName("arguments"), 0)); got != tc.want {
				t.Errorf("callback = %t, want %t", got, tc.want)
			}
			if f.set.languageCallback(m, root, nil) {
				t.Error("a program has no callee")
			}
		})
	}
}

// TestJSCallbackTimer changes only the binding where possible because a recognized
// import can bypass the name lookup.
func TestJSCallbackTimer(t *testing.T) {
	for _, tc := range []struct {
		label, decl, callee  string
		completion, callback bool
	}{
		{"global", "", "setTimeout", false, true},
		{"local", "function setTimeout(f,d) {}", "setTimeout", false, false},
		{"named", "import {setTimeout} from 'node:timers'", "setTimeout", true, true},
		{"other", "import {setTimeout} from 'other'", "setTimeout", false, false},
		{"alias", "import {setInterval as repeat} from 'timers'", "repeat", true, true},
		{"unknown", "", "timers.setTimeout", false, true},
		{"member", "const timers = { setTimeout(f,d) {} }", "timers.setTimeout", false, false},
		{"namespace", "import * as timers from 'node:timers'", "timers.setTimeout", true, true},
		{"immediate", "import * as timers from 'node:timers'", "timers.setImmediate", true, true},
		{"notTimer", "import * as timers from 'node:timers'", "timers.nextTick", false, true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			f, call := parsedReceiverCall(t, "delay.js", tc.decl+"; function fn() {} "+tc.callee+"(fn,d)")
			m := f.module
			args := call.ChildByFieldName("arguments")
			if tc.label == "namespace" && len(f.set.functionsOf(m, calleeOf(call))) != 0 {
				t.Fatal("expected an unresolved member")
			}
			for i, arg := range []*sitter.Node{argumentAt(args, 0), argumentAt(args, 1), nil} {
				completion := tc.completion && i == 0
				callback := tc.callback
				if tc.completion && i != 0 && !strings.Contains(tc.callee, ".") {
					callback = false
				}
				if got := f.set.nodeCompletion(m, call, arg); got != completion {
					t.Errorf("argument %d completion = %t, want %t", i, got, completion)
				}
				if got := f.set.languageCallback(m, call, arg); got != callback {
					t.Errorf("argument %d callback = %t, want %t", i, got, callback)
				}
			}
		})
	}
}

// TestJSCallbackBrowser uses an unknown method to isolate the shortcut for
// unshadowed browser objects.
func TestJSCallbackBrowser(t *testing.T) {
	for _, name := range []string{"window", "document"} {
		for _, prefix := range []string{"", "const " + name + " = {}; "} {
			f, call := parsedReceiverCall(t, "browser.js", prefix+name+".other(fn)")
			if got := f.set.languageCallback(f.module, call, nil); got != (prefix == "") {
				t.Errorf("%s callback = %t", string(f.module.src), got)
			}
			// A shadowed, unresolved object falls through to member lookup.
			f, call = parsedReceiverCall(t, "browser.js", prefix+name+".setTimeout(fn)")
			arg := argumentAt(call.ChildByFieldName("arguments"), 0)
			if f.set.nodeCompletion(f.module, call, arg) || !f.set.languageCallback(f.module, call, arg) {
				t.Errorf("expected browser or member match for %s", f.module.src)
			}
		}
	}
}

// BenchmarkJSCallback holds the parsed call fixed to isolate how the reader handles
// bare and member names.
func BenchmarkJSCallback(b *testing.B) {
	for _, tc := range []struct{ label, callee string }{{"bare", "map"}, {"member", "rows.map"}} {
		b.Run(tc.label, func(b *testing.B) {
			f, call := parsedReceiverCall(b, "calls.js", tc.callee+"(fn)")
			arg := argumentAt(call.ChildByFieldName("arguments"), 0)
			if !f.set.languageCallback(f.module, call, arg) {
				b.Fatal(tc.callee)
			}
			b.ReportAllocs()
			for b.Loop() {
				if !f.set.languageCallback(f.module, call, arg) {
					b.Fatal(tc.callee)
				}
			}
		})
	}
}
