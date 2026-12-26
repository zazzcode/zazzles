package langpy

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	python "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/parse/reachtest"
)

// TestPageReach compares with programs that really run; see .zazz/evaluation/page-reach/README.md.
func TestPageReach(t *testing.T) {
	reachtest.Run(t, reachtest.Language{
		Name: "py", Grammar: python.Language(), Before: "def f(v, a):\n    ", After: "\n", Call: "call",
		Code: func(source []byte, tree *sitter.Tree) parse.MapCode {
			return (&pythonFlow{module: &pythonModule{file: "f", src: source, tree: tree}}).mapCode()
		},
	})
}
