package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// jsPartTest reads text.startsWith(x), text.endsWith(x) and text.includes(x).
func jsPartTest(n *sitter.Node, src []byte) (parse.PartTest, bool) {
	if n.Kind() != "call_expression" {
		return parse.PartTest{}, false
	}
	callee, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
	if callee == nil || callee.Kind() != "member_expression" || args == nil || args.NamedChildCount() == 0 {
		return parse.PartTest{}, false
	}
	test := parse.PartTest{Value: callee.ChildByFieldName("object"), Part: args}
	switch callee.ChildByFieldName("property").Utf8Text(src) {
	case "startsWith", "endsWith":
		return test, true
	case "includes":
		test.Contains = true
		return test, true
	}
	return parse.PartTest{}, false
}

// controlNode returns the syntax node of a recorded control.
func (s *moduleSet) controlNode(e analysis.Evidence) (*sitter.Node, []byte) {
	m := s.modules[e.Span.File]
	if m == nil {
		return nil, nil
	}
	return parse.NodeAt(m.tree.RootNode(), e.Span.StartByte, e.Span.EndByte), m.src
}
