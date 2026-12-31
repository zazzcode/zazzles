package langjava

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

// BenchmarkJavaLogField separates factory recognition from later method
// selection. A missing field suppresses every call on that receiver.
func BenchmarkJavaLogField(b *testing.B) {
	for _, tc := range []struct {
		name, method string
		bound        bool
	}{
		{"hit", "getLogger", true}, {"near", "getLoggex", false}, {"other", "read", false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			parser, err := parse.OpenParser(java.Language())
			if err != nil {
				b.Fatal(err)
			}
			defer parser.Close()
			s := source{raw: []byte("class C { " + strings.Replace(loggingField, "getLogger", tc.method, 1) + " }")}
			tree := parser.Parse(s.raw, nil)
			if tree == nil {
				b.Fatal("missing tree")
			}
			defer tree.Close()
			s.root = tree.RootNode()
			if s.root.HasError() {
				b.Fatal(s.root.ToSexp())
			}
			c := &class{src: &s, node: s.root.NamedChild(0)}
			var fields classFields
			b.ReportAllocs()
			for b.Loop() {
				fields = indexFields(c)
			}
			if len(fields) != 1 || (fields["LOG"].logger != nil) != tc.bound {
				b.Fatalf("unexpected binding %v", fields)
			}
		})
	}
}

// BenchmarkJavaLogCollection includes the real caller and its saved result
// because a selector alone omits the cost of resolving a receiver.
func BenchmarkJavaLogCollection(b *testing.B) {
	for _, tc := range []struct {
		method string
		uses   int
	}{
		{"debug", 1}, {"error", 1}, {"fine", 1}, {"info", 1}, {"severe", 1}, {"trace", 1}, {"warn", 1}, {"warning", 1},
		{"infx", 0}, {"paint", 0}, {"getLogger", 0},
	} {
		b.Run(tc.method, func(b *testing.B) {
			root := b.TempDir()
			call := "LOG." + tc.method + "(label)"
			src := logExample("", loggingField, call+";")
			if err := os.WriteFile(filepath.Join(root, "C.java"), []byte(src), 0600); err != nil {
				b.Fatal(err)
			}
			var report *analysis.AnalysisReport
			var err error
			b.ReportAllocs()
			for b.Loop() {
				inv := parse.Inventory{Root: root, Inputs: analysis.NewInputRecorder(root), Files: []walk.File{{Path: "C.java", Language: lang.Java}}}
				report, _, err = RunWithRegistrations(inv, "C.java")
				if err != nil {
					b.Fatal(err)
				}
			}
			if len(report.Entries) != 1 || len(report.Uses) != tc.uses || tc.uses == 1 && report.Uses[0].Sink.Text != call {
				b.Fatalf("entries %v uses %v", report.Entries, report.Uses)
			}
		})
	}
}
