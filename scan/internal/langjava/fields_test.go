package langjava

import (
	"strings"
	"testing"
)

func TestJavaFieldReceiver(t *testing.T) {
	const typ = "sample.lib.Processor"
	const imported = "import sample.lib.Processor;"
	const field = "final Processor engine;"
	const full = "final sample.lib.Processor engine;"
	for _, tc := range []struct {
		name, imports, fields, modifier, receiver string
		hidden, ok                                bool
	}{
		{"imported", imported, field, "", "engine", false, true},
		{"qualified", "", full, "", "engine", false, true},
		{"qualified with other declaration", "class Processor {}", full, "", "engine", false, true},
		{"package collision", "package sample.lib; class Processor {}", full, "", "engine", false, false},
		{"hidden", imported, field, "", "engine", true, false},
		{"explicit", imported, field, "", "this.engine", true, true},
		{"array", imported, "final Processor engine[];", "", "engine", false, false},
		{"array type", imported, "final Processor[] engine;", "", "engine", false, false},
		{"mutable", imported, "Processor engine;", "", "engine", false, false},
		{"duplicate", imported, field + " int engine;", "", "engine", false, false},
		{"duplicate reversed", imported, "int engine; " + field, "", "engine", false, false},
		{"static field", imported, "static " + field, "", "engine", false, false},
		{"static method", imported, field, "static", "engine", false, false},
		{"other field", imported, field, "", "other.engine", false, false},
		{"local type", imported, "class Processor {}" + field, "", "engine", false, false},
		{"wrong type", "import other.Processor;", field, "", "engine", false, false},
		{"wildcard", "import sample.lib.*;", field, "", "engine", false, false},
		{"two imports", imported + "import other.Processor;", field, "", "engine", false, false},
		{"large field", imported, "final " + strings.Repeat(" ", maxExcerptBytes) + field[6:], "", "engine", false, false},
		{"large import", "import " + strings.Repeat(" ", maxExcerptBytes) + typ + ";", field, "", "engine", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := ""
			if tc.hidden {
				args = "String engine"
			}
			s, root := enclosingFixture(t, tc.imports+"class Service { "+tc.fields+" "+tc.modifier+" void use("+args+") { "+tc.receiver+".submit(value); } }")
			s.imports = make(map[string]importBinding)
			for _, n := range codeChildren(root) {
				s.declare(n)
			}
			c := &class{src: s, node: root.NamedChild(root.NamedChildCount() - 1)}
			body := c.node.ChildByFieldName("body")
			m := &method{class: c, node: body.NamedChild(body.NamedChildCount() - 1)}
			call := m.node.ChildByFieldName("body").NamedChild(0).NamedChild(0)
			f := invocation{members: indexFields(c), values: map[string]argument{}}
			if tc.hidden {
				f.values["engine"] = argument{}
			}
			evidence, ok := f.fieldBinding(m, call, typ)
			if ok != tc.ok || !ok && len(evidence) != 0 {
				t.Fatalf("bound %v, evidence %v", ok, evidence)
			}
			if !ok {
				return
			}
			if len(evidence) < 2 || evidence[0].Kind != "sink_binding" || evidence[0].Text != tc.receiver+".submit" || evidence[1].Text != tc.fields {
				t.Fatalf("missing binding or declaration %v", evidence)
			}
			if tc.imports == imported {
				if len(evidence) != 3 || evidence[2].Kind != "java_import" || evidence[2].Text != imported {
					t.Fatal(evidence)
				}
			} else if len(evidence) != 2 {
				t.Fatal(evidence)
			}
			for _, e := range evidence {
				if e.SHA256 != s.file.SHA256 || e.Text != string(s.raw[e.Span.StartByte:e.Span.EndByte]) {
					t.Fatal(e)
				}
			}
		})
	}
}
