package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// guardLang returns the guard engine adapter for a JavaScript or TypeScript module.
func (m *sourceModule) guardLang() parse.GuardForms {
	return parse.GuardForms{
		Src:      m.src,
		Blocks:   map[string]bool{"statement_block": true, "program": true},
		Function: func(n *sitter.Node) bool { return isFunction(n) || n.Kind() == "function_declaration" },
		Exits:    m.jsAlwaysExits,
		Binding: func(n *sitter.Node) (*sitter.Node, *sitter.Node) {
			if n.Kind() != "variable_declarator" {
				return nil, nil
			}
			id, v := n.ChildByFieldName("name"), n.ChildByFieldName("value")
			if id == nil || id.Kind() != "identifier" {
				return nil, nil
			}
			return id, v
		},
		Writes: func(n *sitter.Node) []*sitter.Node {
			switch n.Kind() {
			case "assignment_expression", "augmented_assignment_expression":
				if left := n.ChildByFieldName("left"); left != nil {
					return []*sitter.Node{left}
				}
			}
			return nil
		},
	}
}

// The component proof also cares about declarations that shadow a checked
// local and update operators that replace its string value.
func componentBindingLanguage(m *sourceModule) parse.GuardForms {
	lang := m.guardLang()
	writes := lang.Writes
	lang.Writes = func(n *sitter.Node) []*sitter.Node {
		switch n.Kind() {
		case "variable_declarator":
			if target := n.ChildByFieldName("name"); target != nil {
				return []*sitter.Node{target}
			}
		case "update_expression":
			if target := n.ChildByFieldName("argument"); target != nil {
				return []*sitter.Node{target}
			}
		}
		return writes(n)
	}
	return lang
}
