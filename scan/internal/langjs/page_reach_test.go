package langjs

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	js "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/parse/reachtest"
)

// TestPageReach compares with programs that really run; see .zazz/evaluation/page-reach/README.md.
func TestPageReach(t *testing.T) {
	reachtest.Run(t, reachtest.Language{
		Name: "js", Grammar: js.Language(), Before: "function f(v, a) { ", After: " }", Call: "call_expression",
		Code: func(source []byte, tree *sitter.Tree) parse.MapCode {
			return (&flow{module: &sourceModule{file: "f", src: source, tree: tree}}).mapCode()
		},
	})
}
