package langjava

import (
	"os"
	"path/filepath"
	"testing"

	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

// BenchmarkJavaEntryClass measures the two class decisions on the same
// parsed input so parsing cannot hide a change in either walk.
func BenchmarkJavaEntryClass(b *testing.B) {
	const web = `@custom.web.annotation.WebServlet("/a")`
	for _, tc := range []struct {
		name, marks         string
		controller, servlet bool
	}{
		{"controller", "@custom.web.RestController", true, false},
		{"unknown", "@custom.web.RestControllex", false, false},
		{"servlet", web, false, true},
		{"both", web + " @custom.web.Controller", true, false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			parser, err := parse.OpenParser(java.Language())
			if err != nil {
				b.Fatal(err)
			}
			defer parser.Close()
			s := source{raw: []byte(tc.marks + " class C {}"), imports: map[string]importBinding{}}
			tree := parser.Parse(s.raw, nil)
			if tree == nil {
				b.Fatal("missing tree")
			}
			defer tree.Close()
			s.root = tree.RootNode()
			if s.root.HasError() || s.root.NamedChildCount() != 1 {
				b.Fatal(s.root.ToSexp())
			}
			c := &class{src: &s, node: s.root.NamedChild(0)}
			var info *controllerInfo
			var mapping *servletInfo
			b.ReportAllocs()
			for b.Loop() {
				info = readController(c)
				mapping = readServlet(c)
			}
			if (info.mark != nil) != tc.controller || (mapping != nil) != tc.servlet {
				b.Fatalf("unexpected class result %+v %+v", info, mapping)
			}
		})
	}
}

// BenchmarkJavaEntryCollection includes both route discovery and report
// collection because they share the selectors but save different data.
func BenchmarkJavaEntryCollection(b *testing.B) {
	const class = `@custom.web.RestController class C { `
	const method = `@custom.web.Get("/tile") public void tile(@custom.web.QueryValue("tone") String value) {} }`
	for _, tc := range []struct {
		name, src string
		want      int
	}{
		{"known", class + method, 1},
		{"unknown", class + "@custom.web.Pux " + method, 1},
		{"unsupported", class + "@custom.web.Put " + method, 0},
		{"competing", class + `@custom.web.Post("/tile") ` + method, 0},
		{"servlet", servletImports("custom.web") + `@WebServlet("/tile") class C extends Base { public void doGet(HttpServletRequest req, HttpServletResponse res) {} }`, 1},
	} {
		b.Run(tc.name, func(b *testing.B) {
			root := b.TempDir()
			if err := os.WriteFile(filepath.Join(root, "C.java"), []byte(tc.src), 0600); err != nil {
				b.Fatal(err)
			}
			inventory := func() parse.Inventory {
				return parse.Inventory{Root: root, Inputs: analysis.NewInputRecorder(root), Files: []walk.File{{Path: "C.java", Language: lang.Java}}}
			}
			var routes []analysis.Route
			var gaps []analysis.Gap
			var report *analysis.AnalysisReport
			var err error
			b.ReportAllocs()
			for b.Loop() {
				routes, gaps, err = Routes(inventory())
				if err != nil {
					b.Fatal(err)
				}
				report, _, err = RunWithRegistrations(inventory(), "C.java")
				if err != nil {
					b.Fatal(err)
				}
			}
			if len(routes) != tc.want || len(report.Entries) != tc.want || len(report.Gaps)+len(gaps) != 0 {
				b.Fatalf("unexpected routes %+v, entries %+v, gaps %+v %+v", routes, report.Entries, gaps, report.Gaps)
			}
		})
	}
}
