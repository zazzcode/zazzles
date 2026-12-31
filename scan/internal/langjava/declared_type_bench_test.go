package langjava

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

// BenchmarkJavaTypeResolution includes the source's import search and
// qualified-name path. Clone each key once outside the timer.
func BenchmarkJavaTypeResolution(b *testing.B) {
	for _, tc := range []struct{ label, pre, key, want string }{
		{"implicit", "", "String", "java.lang.String"},
		{"miss", "", "Strung", ""},
		{"other", "", "Object", ""},
		{"dotted", "", "java.lang.String", "java.lang.String"},
		{"import", "import app.String;", "String", "app.String"},
		{"local", "class String {}", "String", ""},
	} {
		b.Run(tc.label, func(b *testing.B) {
			c := elementClass(b, tc.pre+"class C {}")
			key := strings.Clone(tc.key)
			var got string
			b.ReportAllocs()
			for b.Loop() {
				got = c.src.resolve(key)
			}
			if got != tc.want {
				b.Fatal(got)
			}
		})
	}
}

const typePair = `@custom.web.RequestParam("a") String x, @custom.web.Header("b") java.lang.String y`

// BenchmarkJavaTypeReader measures the actual binding and conversion
// sites. Reset each walk's remaining work before the next observation.
func BenchmarkJavaTypeReader(b *testing.B) {
	b.Run("inputs", func(b *testing.B) {
		m := elementMethod(elementClass(b, elementStart+typePair+") {} }"))
		var h handler
		var ok bool
		b.ReportAllocs()
		for b.Loop() {
			h, ok = httpInputs(m, "custom.web")
		}
		if !ok || len(h.inputs) != 2 || len(h.gaps) != 0 || h.inputs[0].Parameter != "x" || h.inputs[1].Parameter != "y" {
			b.Fatal(h)
		}
	})
	b.Run("helper", func(b *testing.B) {
		c := elementClass(b, `class C { private void f(String item) {} void g() { f("one"); } }`)
		m := elementMethod(c)
		g := c.node.ChildByFieldName("body").NamedChild(1)
		call := g.ChildByFieldName("body").NamedChild(0).NamedChild(0)
		args := []argument{{node: call.ChildByFieldName("arguments").NamedChild(0), key: "tone"}}
		var result map[string]argument
		b.ReportAllocs()
		for b.Loop() {
			c.src.remaining = 100000
			result = m.bind(args)
		}
		if len(result) != 1 || len(result["item"].dep.Transfers) != 2 {
			b.Fatal(result)
		}
	})
	b.Run("fixed", func(b *testing.B) {
		c := elementClass(b, `class C { void f() { String item=(java.lang.String)"green"; } }`)
		m := elementMethod(c)
		a := m.body.NamedChild(0).ChildByFieldName("declarator")
		f := flow{valueWalk: &valueWalk{src: c.src}, method: m}
		var got fixed
		b.ReportAllocs()
		for b.Loop() {
			c.src.remaining = 100000
			got = f.fixedAt(a)
		}
		if got != fixedText("green") {
			b.Fatal(got)
		}
	})
}

// BenchmarkJavaTypeCollection includes both route discovery and the
// report. Each input exercises the implicit and qualified spellings.
func BenchmarkJavaTypeCollection(b *testing.B) {
	for _, tc := range []struct {
		label, src string
		uses       int
	}{
		{"form", elementStart + typePair + `) {} }`, 0},
		{"array", commandImports + commandHandler + `Runtime.getRuntime().exec(new java.lang.String[]{item});}}`, 1},
	} {
		b.Run(tc.label, func(b *testing.B) {
			root := b.TempDir()
			if err := os.WriteFile(filepath.Join(root, "C.java"), []byte(tc.src), 0600); err != nil {
				b.Fatal(err)
			}
			inv := func() parse.Inventory {
				return parse.Inventory{Root: root, Inputs: analysis.NewInputRecorder(root), Files: []walk.File{{Path: "C.java", Language: lang.Java}}}
			}
			var routes []analysis.Route
			var gaps []analysis.Gap
			var r *analysis.AnalysisReport
			var err error
			b.ReportAllocs()
			for b.Loop() {
				routes, gaps, err = Routes(inv())
				if err != nil {
					b.Fatal(err)
				}
				r, _, err = RunWithRegistrations(inv(), "C.java")
				if err != nil {
					b.Fatal(err)
				}
			}
			if len(routes) != 1 || len(gaps)+len(r.Gaps) != 0 || len(r.Entries) != 1 || len(r.InvocationContexts) != 1 || len(r.InvocationContexts[0].Inputs) != 2 || len(r.Uses) != tc.uses {
				b.Fatal(routes, gaps, r.Entries, r.Gaps, r.Uses)
			}
		})
	}
}
