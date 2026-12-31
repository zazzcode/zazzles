package langjava

import (
	"strings"
	"testing"

	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// BenchmarkJavaObjectMethod uses independent strings so pointer equality cannot hide
// the cost of comparing names.
func BenchmarkJavaObjectMethod(b *testing.B) {
	for _, group := range []struct {
		name  string
		names []string
		hit   bool
	}{
		{"hit", objectMethodNames, true},
		{"miss", []string{"start", "wire", "observe", "setup", "list", "install", "check", "inspect", "stop"}, false},
		{"near", []string{"Clone", "Equals", "finalizeX", "getclass", "hashcode", "Notify", "notifyall", "tostring", "Wait"}, false},
	} {
		b.Run(group.name, func(b *testing.B) {
			inputs := make([]string, len(group.names))
			for i, n := range group.names {
				inputs[i] = strings.Clone(n)
			}
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				if inheritedObjectMethod(inputs[i]) != group.hit {
					b.Fatal(inputs[i])
				}
				i++
				if i == len(inputs) {
					i = 0
				}
			}
		})
	}
}

// BenchmarkJavaObjectClass starts each walk with a fresh collector so repeated names
// exercise the same work on each iteration.
func BenchmarkJavaObjectClass(b *testing.B) {
	for _, tc := range []struct {
		label, src string
		uses       int
	}{
		{"mixed", objectMethodPair, 1},
		{"ordinary", strings.ReplaceAll(objectMethodPair, "equals", "equaLs"), 2},
		{"public", strings.ReplaceAll(objectMethodPair, "private", "public"), 0},
		{"repeated", strings.Replace(objectMethodPair, "void wire()", "private void Equals(int i) {} void wire()", 1), 0},
	} {
		b.Run(tc.label, func(b *testing.B) {
			parser, err := parse.OpenParser(java.Language())
			if err != nil {
				b.Fatal(err)
			}
			defer parser.Close()
			s := source{raw: []byte(tc.src), imports: map[string]importBinding{}, remaining: maxExpansion}
			var out analysis.AnalysisReport
			if _, err := s.readCallables(parser, &out, "C.java", nil); err != nil || len(out.Gaps) != 0 {
				b.Fatalf("setup %v %+v", err, out.Gaps)
			}
			methods := make(map[int]analysis.Callable)
			for _, c := range out.Callables {
				methods[c.Definition.Span.StartByte] = c
			}
			tree := parser.Parse(s.raw, nil)
			if tree == nil {
				b.Fatal("no syntax tree")
			}
			defer tree.Close()
			node := tree.RootNode().NamedChild(0)
			if node.Kind() != "class_declaration" || s.text(node.ChildByFieldName("name")) != "Hooks" {
				b.Fatal("class not found")
			}
			f := registrationFile{src: &s, classes: map[string]bool{"Hooks": true, "Bus": true}, methods: methods}
			b.ReportAllocs()
			for b.Loop() {
				var r registrationCollector
				f.readClass(&r, node)
				if len(r.uses.Uses) != tc.uses {
					b.Fatal(r.uses.Uses)
				}
			}
		})
	}
}

// BenchmarkJavaObjectCollection includes parsing and saving the registration to put
// the lookup cost in context.
func BenchmarkJavaObjectCollection(b *testing.B) {
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		b.Fatal(err)
	}
	defer parser.Close()
	data := []byte(objectMethodPair)
	b.ReportAllocs()
	for b.Loop() {
		var r registrationCollector
		s := source{raw: data, imports: map[string]importBinding{}, remaining: maxExpansion, registrations: &r}
		var out analysis.AnalysisReport
		functions, err := s.readCallables(parser, &out, "C.java", nil)
		if err != nil || len(out.Gaps) != 0 {
			b.Fatalf("read %v, %+v", err, out.Gaps)
		}
		if err := out.MergeFunctions(functions); err != nil {
			b.Fatal(err)
		}
		g := r.save(&out)
		if len(g.Rows) != 1 || len(g.CollectedCandidates) != 1 || out.Registered == nil || len(out.Registered.Registrations) != 1 {
			b.Fatal("missing handoff")
		}
	}
}
