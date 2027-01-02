package langphp

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	php "github.com/tree-sitter/tree-sitter-php/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Keep parsing and lazy source preparation out of the enclosing call cost.
func BenchmarkPHPAccountSource(b *testing.B) {
	for _, tc := range []struct {
		name, expr, strength string
	}{
		{"bytes", "random_bytes(4)", analysis.SecretCSPRNG},
		{"interval", "random_int(2,10)", analysis.SecretCSPRNG},
		{"weak", "time()", analysis.SecretWeak},
		{"miss", "another()", ""},
	} {
		b.Run(tc.name, func(b *testing.B) {
			parser, err := parse.OpenParser(php.LanguagePHP())
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(parser.Close)
			src := []byte("<?php " + tc.expr + ";")
			tree := parser.Parse(src, nil)
			b.Cleanup(tree.Close)
			m := &phpModule{file: "source.php", src: src, tree: tree}
			f := newPHPWitnessFlow(&phpSet{}, m)
			var call *sitter.Node
			phpWalk(tree.RootNode(), func(n *sitter.Node) {
				if n.Kind() == "function_call_expression" {
					call = n
				}
			})
			if call == nil || phpText(m, call) != tc.expr {
				b.Fatal("missing call")
			}
			nodes := phpArgs(call)
			values := make([]phpValue, len(nodes))
			got := f.accountCall(call, nodes, values, phpValue{})
			b.ReportAllocs()
			for b.Loop() {
				got = f.accountCall(call, nodes, values, phpValue{})
			}
			if (got.secret == nil) != (tc.strength == "") || got.secret != nil && got.secret.strength != tc.strength {
				b.Fatalf("got %+v", got.secret)
			}
		})
	}
}
