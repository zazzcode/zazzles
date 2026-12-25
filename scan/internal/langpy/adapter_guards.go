package langpy

import (
	sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// guardLang returns the guard engine adapter for the flow's Python module; call
// terminators are verified against the flow's imports and shadowing.
func (f *pythonFlow) guardLang() parse.GuardForms {
	m := f.module
	return parse.GuardForms{
		Src:      m.src,
		Blocks:   map[string]bool{"block": true, "module": true},
		Function: func(n *sitter.Node) bool { return n.Kind() == "function_definition" },
		Exits:    f.pyAlwaysExits,
		Binding: func(n *sitter.Node) (*sitter.Node, *sitter.Node) {
			if n.Kind() != "assignment" {
				return nil, nil
			}
			left, right := n.ChildByFieldName("left"), n.ChildByFieldName("right")
			if left == nil || right == nil || left.Kind() != "identifier" {
				return nil, nil
			}
			return left, right
		},
		Writes: func(n *sitter.Node) []*sitter.Node {
			var field string
			if declaresOnly(n) {
				return nil
			}
			switch n.Kind() {
			case "assignment", "augmented_assignment", "for_statement":
				field = "left"
			case "named_expression":
				field = "name"
			default:
				return nil
			}
			if target := n.ChildByFieldName(field); target != nil {
				return []*sitter.Node{target}
			}
			return nil
		},
	}
}
