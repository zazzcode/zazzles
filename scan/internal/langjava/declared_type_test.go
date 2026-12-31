package langjava

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestJavaTypeResolution checks the fallback separately from the import
// and shadow checks that can keep it from being reached.
func TestJavaTypeResolution(t *testing.T) {
	for _, tc := range []struct{ label, prefix, body, key, source, class, method string }{
		{"implicit", "", "", "String", "java.lang.String", "java.lang.String", "java.lang.String"},
		{"case", "", "", "string", "", "", ""},
		{"near", "", "", "Strung", "", "", ""},
		{"empty", "", "", "", "", "", ""},
		{"padded", "", "", " String", "", "", ""},
		{"suffix", "", "", "StringBuilder", "", "", ""},
		{"repeated", "import java.lang.String;import java.lang.String;", "", "String", "java.lang.String", "java.lang.String", "java.lang.String"},
		{"reverse", "import java.lang.String;import app.local.String;", "", "String", "", "", ""},
		{"qualified", "", "", "java.lang.String", "java.lang.String", "java.lang.String", "java.lang.String"},
		{"other", "", "", "a.String", "a.String", "a.String", "a.String"},
		{"qualifiedSpace", "", "", "java. lang.String", "", "", ""},
		{"qualifiedComment", "", "", "java./**/lang.String", "", "", ""},
		{"import", "import java.lang.String;", "", "String", "java.lang.String", "java.lang.String", "java.lang.String"},
		{"alternative", "import app.local.String;", "", "String", "app.local.String", "app.local.String", "app.local.String"},
		{"static", "import static app.Types.String;", "", "String", "", "", ""},
		{"conflict", "import app.local.String;import java.lang.String;", "", "String", "", "", ""},
		{"wildcard", "import app.local.*;", "", "String", "java.lang.String", "java.lang.String", "java.lang.String"},
		{"local", "class String {}", "", "String", "", "", ""},
		{"localQualified", "class String {}", "", "java.lang.String", "java.lang.String", "java.lang.String", "java.lang.String"},
		{"first", "class java {}", "", "java.lang.String", "", "", ""},
		{"class", "", "class C<String> { void f() {} }", "String", "java.lang.String", "", ""},
		{"member", "", "class C { void f() {} class String {} }", "String", "java.lang.String", "", ""},
		{"method", "", "class C { <String> void f() {} }", "String", "java.lang.String", "java.lang.String", ""},
		{"methodQualified", "", "class C { <String> void f() {} }", "java.lang.String", "java.lang.String", "java.lang.String", "java.lang.String"},
		{"methodFirst", "", "class C { <java> void f() {} }", "java.lang.String", "java.lang.String", "java.lang.String", ""},
	} {
		t.Run(tc.label, func(t *testing.T) {
			body := tc.body
			if body == "" {
				body = "class C { void f() {} }"
			}
			c := elementClass(t, tc.prefix+body)
			m := elementMethod(c)
			for i := 0; i < 2; i++ {
				a, b, v := c.src.resolve(tc.key), c.resolve(tc.key), m.resolve(tc.key)
				if a != tc.source || b != tc.class || v != tc.method {
					t.Fatalf("%q got %q %q %q, want %q %q %q", tc.key, a, b, v, tc.source, tc.class, tc.method)
				}
			}
		})
	}
}

// TestJavaTypeFixed keeps the raw declaration and cast independent.
// Neither one resolves the type, even when an import wins elsewhere.
func TestJavaTypeFixed(t *testing.T) {
	for _, tc := range []struct {
		label, pre, typ, resolved string
		known                     bool
	}{
		{"implicit", "", "String", "java.lang.String", true},
		{"qualified", "", "java.lang.String", "java.lang.String", true},
		{"shadow", "class String {}", "String", "", true},
		{"first", "class java {}", "java.lang.String", "", true},
		{"import", "import app.String;", "String", "app.String", true},
		{"other", "", "app.String", "app.String", false},
		{"case", "", "string", "", false},
		{"near", "", "java.lang.Strung", "java.lang.Strung", false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			c := elementClass(t, tc.pre+` class C { void f() { `+tc.typ+` a="one"; Object b=(`+tc.typ+`)"two"; } }`)
			m := elementMethod(c)
			c.src.remaining = 100000
			f := flow{valueWalk: &valueWalk{src: c.src}, method: m}
			a := m.body.NamedChild(0).ChildByFieldName("declarator")
			b := m.body.NamedChild(1).ChildByFieldName("declarator").ChildByFieldName("value")
			if got := m.resolve(tc.typ); got != tc.resolved {
				t.Errorf("got %q, want %q", got, tc.resolved)
			}
			t.Run("declaration", func(t *testing.T) {
				if x := f.fixedAt(a); x.known() != tc.known || tc.known && x != fixedText("one") {
					t.Fatal(x)
				}
			})
			t.Run("cast", func(t *testing.T) {
				if x := f.constant(b); x.known() != tc.known || tc.known && x != fixedText("two") {
					t.Fatal(x)
				}
			})
		})
	}
}

// TestJavaTypeHelper observes argument and parameter evidence at the
// actual binding decision, including an unrelated import.
func TestJavaTypeHelper(t *testing.T) {
	for _, tc := range []struct {
		label, pre, typ string
		ok              bool
	}{
		{"implicit", "", "String", true},
		{"explicit", "import java.lang.String;", "String", true},
		{"shadow", "class String {}", "String", false},
		{"import", "import app.String;", "String", false},
		{"qualified", "import app.String;", "java.lang.String", true},
		{"first", "class java {}", "java.lang.String", false},
		{"other", "", "app.String", false},
		{"near", "", "java.lang.Strung", false},
		{"array", "", "String[]", false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			formal := tc.typ + " item"
			text := tc.pre + " class C { private void f(" + formal + `) {} void g() { f("one"); } }`
			c := elementClass(t, text)
			m := elementMethod(c)
			c.src.remaining = 100000
			g := c.node.ChildByFieldName("body").NamedChild(1)
			call := g.ChildByFieldName("body").NamedChild(0).NamedChild(0)
			actual := call.ChildByFieldName("arguments").NamedChild(0)
			bound := m.bind([]argument{{node: actual, key: "tone"}})
			if !tc.ok {
				if bound != nil {
					t.Fatal(bound)
				}
				return
			}
			a, ok := bound["item"]
			if !ok || len(bound) != 1 || a.key != "tone" || c.src.text(a.formal) != formal || a.node != actual {
				t.Fatal(bound)
			}
			got := a.dep.Transfers
			if len(got) != 2 || got[0].Text != `"one"` || got[0].Span != registrationSpan(t, text, `"one"`) || got[1].Text != formal || got[1].Span != registrationSpan(t, text, formal) {
				t.Fatal(got)
			}
		})
	}
}

// TestJavaTypeInputs keeps the path and accepted count fixed while the
// selected parameter and the location of the gap trade places.
func TestJavaTypeInputs(t *testing.T) {
	const red = `@custom.web.RequestParam("red") `
	const sky = `@custom.web.RequestParam("sky") `
	for _, tc := range []struct {
		label, pre, a, b string
		first            bool
	}{
		{"memberString", "", "String", "java.lang.String", false},
		{"memberJava", "", "String", "java.lang.String", true},
		{"left", "", "String", "Strung", true},
		{"right", "", "Strung", "String", false},
		{"import", "import app.String;", "String", "java.lang.String", false},
		{"shadow", "class String {}", "java.lang.String", "String", true},
		{"qualified", "class java {}", "java.lang.String", "String", false},
		{"near", "", "java.lang.String", "java.lang.Strung", true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			a, b := red+tc.a+" amber", sky+tc.b+" indigo"
			suffix := ""
			if tc.label == "memberString" {
				suffix = "class String {}"
			}
			if tc.label == "memberJava" {
				suffix = "class java   {}"
			}
			text := tc.pre + elementStart + a + ", " + b + ") {} " + suffix + "}"
			accepted, other, name, key, hidden, typ := b, a, "indigo", "sky", "amber", tc.a
			if tc.first {
				accepted, other, name, key, hidden, typ = a, b, "amber", "red", "indigo", tc.b
			}
			m := elementMethod(elementClass(t, text))
			if suffix != "" {
				s := m.class.src
				if s.resolve(tc.a) != "java.lang.String" || s.resolve(tc.b) != "java.lang.String" || m.resolve(typ) != "" {
					t.Fatal(s.resolve(tc.a), s.resolve(tc.b), m.resolve(typ))
				}
			}
			h, ok := httpInputs(m, "custom.web")
			r := httpReport(t, text)
			if !ok || len(h.hidden) != 1 || !h.hidden[hidden] || len(r.Entries) != 1 || r.Entries[0].HTTP == nil || r.Entries[0].HTTP.Path != "/tile" || len(r.InvocationContexts) != 1 {
				t.Fatal(h, r.Entries, r.Gaps)
			}
			for _, inputs := range [][]analysis.InputBinding{h.inputs, r.InvocationContexts[0].Inputs} {
				if len(inputs) != 1 {
					t.Fatal(inputs)
				}
				u := inputs[0]
				checkJavaParameter(t, u.Role, u.Parameter, u.Projection, "http.query", name, key)
				proof := u.Origin.Evidence
				if len(proof) != 1 || proof[0].Text != accepted || proof[0].Span != registrationSpan(t, text, accepted) {
					t.Fatal(proof)
				}
			}
			for _, gaps := range [][]analysis.Gap{h.gaps, r.Gaps} {
				if len(gaps) != 1 || gaps[0].Kind != "java_http_parameter_unread" || gaps[0].At != registrationSpan(t, text, other) || gaps[0].Detail != "Java HTTP parameter of type "+typ+" is not read as request text." {
					t.Fatal(gaps)
				}
			}
		})
	}
}

// TestJavaTypeArray changes only the array type in an existing
// parser example. The handler still has both of its original inputs.
func TestJavaTypeArray(t *testing.T) {
	for _, tc := range []struct {
		typ string
		ok  bool
	}{
		{"String", true}, {"java.lang.String", true}, {"Strung", false}, {"java.lang.Strung", false}, {"app.String", false},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			call := "Runtime.getRuntime().exec(new " + tc.typ + `[]{item})`
			text := commandImports + commandHandler + call + ";}}"
			r := loggingReport(t, text)
			if len(r.InvocationContexts) != 1 || len(r.InvocationContexts[0].Inputs) != 2 {
				t.Fatal(r.InvocationContexts)
			}
			if tc.ok {
				if len(r.Uses) != 1 || len(r.Gaps) != 0 || r.Uses[0].Sink.Span != registrationSpan(t, text, call) || r.Uses[0].Sink.Text != call || r.Uses[0].Command == nil || len(r.Uses[0].Command.Operands) != 1 {
					t.Fatal(r.Uses, r.Gaps)
				}
				return
			}
			if len(r.Uses) != 0 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "java_command_unresolved" || r.Gaps[0].At != registrationSpan(t, text, call) {
				t.Fatal(r.Uses, r.Gaps)
			}
		})
	}
}

// TestJavaTypeTransfer changes just the order of the actual arguments.
// Binding is all or nothing even when only the last formal is unread.
func TestJavaTypeTransfer(t *testing.T) {
	for _, tc := range []struct {
		label, left, right string
		swap, ok           bool
	}{
		{"forward", "String", "java.lang.String", false, true},
		{"reverse", "String", "java.lang.String", true, true},
		{"first", "Strung", "java.lang.String", false, false},
		{"last", "String", "app.String", false, false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			a, b := tc.left+" amber", tc.right+" indigo"
			x, y := "rose", "mint"
			if tc.swap {
				x, y = y, x
			}
			text := "class C { private void f(" + a + ", " + b + ") {} void g() { f(" + x + ", " + y + "); } }"
			c := elementClass(t, text)
			m := elementMethod(c)
			c.src.remaining = 100000
			g := c.node.ChildByFieldName("body").NamedChild(1)
			call := g.ChildByFieldName("body").NamedChild(0).NamedChild(0)
			list := call.ChildByFieldName("arguments")
			args := []argument{{node: list.NamedChild(0), key: x}, {node: list.NamedChild(1), key: y}}
			result := m.bind(args)
			if !tc.ok {
				if result != nil {
					t.Fatal(result)
				}
				return
			}
			if len(result) != 2 {
				t.Fatal(result)
			}
			for i, name := range []string{"amber", "indigo"} {
				want := []string{a, b}[i]
				v := result[name]
				ev := v.dep.Transfers
				if v.node != args[i].node || v.key != args[i].key || c.src.text(v.formal) != want || len(ev) != 2 || ev[0].Kind != "argument" || ev[0].Span != registrationSpan(t, text, args[i].key) || ev[1].Kind != "parameter" || ev[1].Span != registrationSpan(t, text, want) {
					t.Fatal(name, v)
				}
			}
			args[1].key = ""
			plain := m.bind(args)
			if len(plain) != 2 || len(plain["indigo"].dep.Transfers) != 0 || len(plain["amber"].dep.Transfers) != 2 {
				t.Fatal(plain)
			}
		})
	}
}
