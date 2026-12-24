package langpy

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// pyPartTest reads text.startswith(x), text.endswith(x) and `x in text`.
func pyPartTest(n *sitter.Node, src []byte) (parse.PartTest, bool) {
	switch n.Kind() {
	case "call":
		callee, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
		if callee == nil || callee.Kind() != "attribute" || args == nil || args.NamedChildCount() == 0 {
			return parse.PartTest{}, false
		}
		switch callee.ChildByFieldName("attribute").Utf8Text(src) {
		case "startswith", "endswith":
			return parse.PartTest{Value: callee.ChildByFieldName("object"), Part: args}, true
		}
	case "comparison_operator":
		// `x in text`, not a chain and not `not in`.
		if n.ChildCount() == 3 && n.Child(1).Kind() == "in" {
			return parse.PartTest{Value: n.Child(2), Part: n.Child(0), Contains: true}, true
		}
	}
	return parse.PartTest{}, false
}

// controlNode returns the syntax node of a control recorded in this module.
func (f *pythonFlow) controlNode(e analysis.Evidence) (*sitter.Node, []byte) {
	if e.Span.File != f.module.file {
		return nil, nil
	}
	return parse.NodeAt(f.module.tree.RootNode(), e.Span.StartByte, e.Span.EndByte), f.module.src
}
