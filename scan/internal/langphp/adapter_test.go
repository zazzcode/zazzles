package langphp

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	php "github.com/tree-sitter/tree-sitter-php/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func TestSameFactEveryLanguage(t *testing.T) {
	parser, err := parse.OpenParser(php.LanguagePHP())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()

	const arrow = "fn() => sink()"
	for _, c := range []struct {
		name, value string
		returned    bool
		label       string
	}{
		{"returned", "(" + arrow + ")", true, "function returned by make"},
		{"argument", "wrap(" + arrow + ")", false, ""},
		{"spread argument", "wrap(...[" + arrow + "])", false, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := "<?php function make() { return " + c.value + "; }"
			tree := parser.Parse([]byte(src), nil)
			defer tree.Close()
			root := tree.RootNode()
			inner := phpSyntaxWitness(t, root, src, arrow, "arrow_function")
			if got := parse.Returned(inner, phpReturnGrammar); got != c.returned {
				t.Fatalf("Returned = %t, want %t", got, c.returned)
			}
			sink := phpSyntaxWitness(t, root, src, "sink()", "function_call_expression")
			fn, label, ok := enclosingPHPCallable(root, []byte(src), sink.StartByte(), sink.EndByte())
			if !ok || !parse.SameNode(fn, inner) || label != c.label {
				t.Fatalf("enclosing callable %v, label %q, want %s with label %q", fn, label, arrow, c.label)
			}
		})
	}

	// PHP has syntax for these three questions but no shared bindings for them.
	t.Run("unimplemented shared bindings", func(t *testing.T) {
		const src = "<?php function run($bad, $fn) { if ($bad) { return; } $x = seed(); $fn($x); }"
		tree := parser.Parse([]byte(src), nil)
		defer tree.Close()
		root := tree.RootNode()
		phpSyntaxWitness(t, root, src, "if ($bad) { return; }", "if_statement")
		phpSyntaxWitness(t, root, src, "$x = seed()", "assignment_expression")
		phpSyntaxWitness(t, root, src, "$fn($x)", "function_call_expression")
	})
}

func phpSyntaxWitness(t *testing.T, root *sitter.Node, src, text, kind string) *sitter.Node {
	t.Helper()
	if root.HasError() {
		t.Fatalf("invalid PHP: %s", src)
	}
	start := strings.Index(src, text)
	if start < 0 {
		t.Fatalf("missing %q in %s", text, src)
	}
	end := uint(start + len(text))
	n := root.NamedDescendantForByteRange(uint(start), end)
	if n == nil || n.Kind() != kind || n.StartByte() != uint(start) || n.EndByte() != end {
		t.Fatalf("got %v, want %s at bytes [%d, %d)", n, kind, start, end)
	}
	return n
}
