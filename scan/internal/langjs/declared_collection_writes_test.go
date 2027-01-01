package langjs

import (
	"strings"
	"testing"
)

// TestJSCollectionWriteMethods tests each property in isolation. A different
// receiver with the same method must leave the literal collection unchanged.
func TestJSCollectionWriteMethods(t *testing.T) {
	for _, file := range []string{"items.js", "items.ts"} {
		for _, method := range strings.Fields("push unshift splice pop shift fill copyWithin add set delete clear") {
			t.Run(file+"/"+method, func(t *testing.T) {
				for _, name := range []string{"items", "other"} {
					src := "const items = ['a']; " + name + "." + method + "('b');"
					checkCollectionWrite(t, file, src, name == "items", name != "items")
				}
			})
		}
	}
}

// TestJSCollectionWriteSyntax distinguishes positive membership from the
// separate read list, other write forms and the binding checks.
func TestJSCollectionWriteSyntax(t *testing.T) {
	for _, tc := range []struct {
		name, body        string
		mutated, constant bool
	}{
		{"unknown", "items.keep()", false, true},
		{"read", "items.includes('a')", false, true},
		{"sort", "items.sort()", false, true},
		{"case", "items.copywithin(0,1)", false, true},
		{"suffix", "items.pushAll('b')", false, true},
		{"nested", "box.items.push('b')", false, true},
		{"computed", "items['push']('b')", false, true},
		{"property", "items.push", false, true},
		{"standalone", "push(items)", false, true},
		{"member", "items.key = 'b'", true, false},
		{"subscript", "items[1] += 'b'", true, false},
		{"target", "Object.assign(items, other)", true, false},
		{"source", "Object.assign(other, items)", false, true},
		{"parameter", "function show(items) {return items}", false, true},
		{"shadow", "function show() {const items = other; return items}", false, false},
		{"reassigned", "items = other", false, false},
		{"later", "items.keep(); other.push(); items.pop(); items.pop()", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkCollectionWrite(t, "items.js", "let items = ['a']; "+tc.body, tc.mutated, tc.constant)
		})
	}
}

func checkCollectionWrite(t *testing.T, file, src string, mutated, constant bool) {
	t.Helper()
	m := independentModule(t, file, src).module
	if m.tree.RootNode().HasError() {
		t.Fatalf("parse error in %s", src)
	}
	if got := jsCollectionMutated(m, "items"); got != mutated {
		t.Errorf("%s: mutated = %t, want %t", src, got, mutated)
	}
	if got := constantCollection(m, "items"); got != constant {
		t.Errorf("%s: constant = %t, want %t", src, got, constant)
	}
}

// TestJSCollectionWriteList keeps the order and repetitions of arguments to
// push. The list reader ignores other methods, even ones that change an array.
func TestJSCollectionWriteList(t *testing.T) {
	f, calls := independentCalls(t, "const words = ['a']; words.push('b', 'c'); words.unshift('z'); other.push('x'); words.push('b'); show(words)")
	call := calls[len(calls)-1]
	c := newSQLTextCollector(f.set, f.module, call.StartByte())
	parts, ok := c.list(firstArg(call.ChildByFieldName("arguments")), 0, map[string]bool{})
	want := []string{"a", "b", "c", "b"}
	if !ok || len(parts) != len(want) {
		t.Fatalf("got %v, %t, want %q", parts, ok, want)
	}
	for i, part := range parts {
		if len(part) != 1 || part[0].Hole || part[0].Text != want[i] {
			t.Errorf("part %d = %v, want %q", i, part, want[i])
		}
	}
}

// TestJSCollectionWriteEnds checks the two array ends separately. Taking a
// first element as the last remaining part requires a consuming loop.
func TestJSCollectionWriteEnds(t *testing.T) {
	for _, tc := range []struct {
		name, expr            string
		take, last, remaining bool
	}{
		{"pop", "words.pop()", true, true, true},
		{"shift", "words . shift ( )", true, false, true},
		{"assertion", "words.shift()!", true, false, true},
		{"argument", "words.pop(0)", false, false, false},
		{"other", "other.pop()", false, false, false},
		{"push", "words.push()", false, false, false},
		{"case", "words.Pop()", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := independentModule(t, "words.ts", "while (words.length) { "+tc.expr+"; }").module
			loop := m.tree.RootNode().NamedChild(0)
			expr := loop.ChildByFieldName("body").NamedChild(0).NamedChild(0)
			if expr.Utf8Text(m.src) != tc.expr {
				t.Fatalf("wrong expression %s", expr.Utf8Text(m.src))
			}
			want := ""
			if tc.take {
				want = "words"
			}
			if got := pollutionConsumedParts(m, loop, expr); got != want {
				t.Errorf("array = %q, want %q", got, want)
			}
			if got := pollutionLastPart(m, expr, "words", false); got != tc.last {
				t.Errorf("last = %t, want %t", got, tc.last)
			}
			if got := pollutionLastPart(m, expr, "words", true); got != tc.remaining {
				t.Errorf("remaining = %t, want %t", got, tc.remaining)
			}
		})
	}
}

// TestJSCollectionWriteMatches checks the exact spelling of the call that
// collects a matched part, including the receiver and separator.
func TestJSCollectionWriteMatches(t *testing.T) {
	for _, tc := range []struct{ name, method, want string }{
		{"push", "words . push", "text"},
		{"other", "other.push", ""},
		{"suffix", "words.pushAll", ""},
		{"unshift", "words.unshift", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "function split(text) { const words=[]; let m; while ((m=/a/.exec(text))) { " + tc.method + "(m[0]); } return words; }"
			m := independentModule(t, "words.js", src).module
			fn := m.tree.RootNode().NamedChild(0)
			body := fn.ChildByFieldName("body")
			at := body.NamedChild(body.NamedChildCount() - 1)
			if got := pollutionExecParts(m, at, "words"); got != tc.want {
				t.Errorf("matched source = %q, want %q", got, tc.want)
			}
		})
	}
}
