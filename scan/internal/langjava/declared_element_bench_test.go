package langjava

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

// BenchmarkJavaElementValue measures the named pairs on a parsed node.
// An unnamed argument bypasses the key comparison.
func BenchmarkJavaElementValue(b *testing.B) {
	for _, tc := range []struct{ name, args, want string }{
		{"implicit", "\"tone\"", "\"tone\""},
		{"default", "value=\"tone\"", "\"tone\""},
		{"alias", "name=\"tone\"", "\"tone\""},
		{"skip", "path=\"blue\", name=\"tone\"", "\"tone\""},
		{"miss", "namo=\"tone\"", ""},
	} {
		b.Run(tc.name, func(b *testing.B) {
			c := elementClass(b, "@custom.web.Mark("+tc.args+") class C {}")
			mark := httpAnnotations(modifiersOf(c.node))[0]
			alias := elementAlias("name")
			b.ReportAllocs()
			for b.Loop() {
				value, ok := annotationValue(c.src, mark, alias)
				if !ok || (value != nil) != (tc.want != "") {
					b.Fatal(tc.name)
				}
			}
			value, _ := annotationValue(c.src, mark, alias)
			if tc.want != "" && c.src.text(value) != tc.want {
				b.Fatal(c.src.text(value))
			}
		})
	}
}

const (
	elementController = "@custom.web.RestController @custom.web.RequestMapping(path=\"/base\") class C { @custom.web.Get(path=\"/tile\") public void amber(@custom.web.RequestParam(name=\"tone\") String item) {} }"
	elementServlet    = "@custom.web.annotation.WebServlet(urlPatterns=\"/tile\") class C { public void doGet(custom.web.http.HttpServletRequest item, custom.web.http.HttpServletResponse res) {} }"
)

// BenchmarkJavaElementReader separates each caller from parsing. The
// method case includes the real parameter reader as in an ordinary walk.
func BenchmarkJavaElementReader(b *testing.B) {
	b.Run("controller", func(b *testing.B) {
		c := elementClass(b, elementController)
		var info *controllerInfo
		b.ReportAllocs()
		for b.Loop() {
			info = readController(c)
		}
		if prefix, ok := info.prefix("custom.web"); !ok || prefix != "/base" {
			b.Fatal(prefix)
		}
	})
	b.Run("method", func(b *testing.B) {
		m := elementMethod(elementClass(b, elementController))
		var h handler
		var ok bool
		b.ReportAllocs()
		for b.Loop() {
			h, ok = httpHandler(m, nil)
		}
		if !ok || h.route.PathPattern != "/base/tile" || len(h.inputs) != 1 {
			b.Fatal(h)
		}
	})
	b.Run("field", func(b *testing.B) {
		m := elementMethod(elementClass(b, elementController))
		p := m.node.ChildByFieldName("parameters").NamedChild(0)
		var part, key string
		b.ReportAllocs()
		for b.Loop() {
			part, key = requestField(m, p, "custom.web", "item")
		}
		if part != "http.query" || key != "tone" {
			b.Fatal(part, key)
		}
	})
	b.Run("servlet", func(b *testing.B) {
		c := elementClass(b, elementServlet)
		var info *servletInfo
		b.ReportAllocs()
		for b.Loop() {
			info = readServlet(c)
		}
		if info == nil || info.namespace != "custom.web" || info.path != "/tile" {
			b.Fatal(info)
		}
	})
}

// BenchmarkJavaElementCollection measures both route and report collection
// on a named mapping. Implicit mappings do not reach the new lookup.
func BenchmarkJavaElementCollection(b *testing.B) {
	for _, tc := range []struct{ name, src, path string }{
		{"controller", elementController, "/base/tile"},
		{"servlet", elementServlet, "/tile"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			root := b.TempDir()
			if err := os.WriteFile(filepath.Join(root, "C.java"), []byte(tc.src), 0600); err != nil {
				b.Fatal(err)
			}
			inv := func() parse.Inventory {
				return parse.Inventory{Root: root, Inputs: analysis.NewInputRecorder(root), Files: []walk.File{{Path: "C.java", Language: lang.Java}}}
			}
			var routes []analysis.Route
			var gaps []analysis.Gap
			var report *analysis.AnalysisReport
			var err error
			b.ReportAllocs()
			for b.Loop() {
				routes, gaps, err = Routes(inv())
				if err != nil {
					b.Fatal(err)
				}
				report, _, err = RunWithRegistrations(inv(), "C.java")
				if err != nil {
					b.Fatal(err)
				}
			}
			if len(routes) != 1 || routes[0].PathPattern != tc.path || len(report.Entries) != 1 || len(report.Gaps)+len(gaps) != 0 || len(report.InvocationContexts) != 1 || len(report.InvocationContexts[0].Inputs) != 1 {
				b.Fatal(routes, gaps, report.Entries, report.Gaps)
			}
		})
	}
}
