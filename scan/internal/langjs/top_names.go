package langjs

import sitter "github.com/tree-sitter/go-tree-sitter"

// topNames is the lazily built index of what the statements of a file outside of all
// functions declare. Without it each question about a name walks over all statements,
// which takes minutes in a bundle with thousands of functions.
type topNames struct {
	variables map[string][]topDeclarator // in the order of the file
	functions map[string]bool
	classes   map[string][]*sitter.Node
}

type topDeclarator struct {
	node      *sitter.Node
	statement uint // where the declaration starts
}

func (m *sourceModule) topLevel() *topNames {
	if m.top != nil {
		return m.top
	}
	m.top = &topNames{variables: map[string][]topDeclarator{}, functions: map[string]bool{}, classes: map[string][]*sitter.Node{}}
	root := m.tree.RootNode()
	for i := uint(0); i < root.NamedChildCount(); i++ {
		n := root.NamedChild(i)
		if id := n.ChildByFieldName("name"); id != nil && n.Kind() == "function_declaration" {
			m.top.functions[id.Utf8Text(m.src)] = true
		}
		if n.Kind() == "export_statement" {
			n = n.ChildByFieldName("declaration")
		}
		if n != nil && n.Kind() == "class_declaration" {
			if id := n.ChildByFieldName("name"); id != nil {
				m.top.classes[id.Utf8Text(m.src)] = append(m.top.classes[id.Utf8Text(m.src)], n)
			}
		}
		if n == nil || n.Kind() != "lexical_declaration" && n.Kind() != "variable_declaration" {
			continue
		}
		for j := uint(0); j < n.NamedChildCount(); j++ {
			d := n.NamedChild(j)
			if id := d.ChildByFieldName("name"); id != nil {
				name := id.Utf8Text(m.src)
				m.top.variables[name] = append(m.top.variables[name], topDeclarator{d, n.StartByte()})
			}
		}
	}
	return m.top
}
