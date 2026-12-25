package langjava

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Only the first component can be shadowed by a declaration in this scope.
func (c *class) resolve(name string) string {
	if c.shadows == nil {
		c.shadows = typeParameters(c.src, c.node)
		for _, member := range parse.Children(c.node.ChildByFieldName("body")) {
			switch member.Kind() {
			case "class_declaration", "interface_declaration", "annotation_type_declaration", "enum_declaration", "record_declaration":
				c.shadows[c.src.text(member.ChildByFieldName("name"))] = true
			}
		}
	}
	first, _, _ := strings.Cut(name, ".")
	if c.shadows[first] {
		return ""
	}
	return c.src.resolve(name)
}

func (m *method) resolve(name string) string {
	if m.shadows == nil {
		m.shadows = typeParameters(m.class.src, m.node)
	}
	first, _, _ := strings.Cut(name, ".")
	if m.shadows[first] {
		return ""
	}
	return m.class.resolve(name)
}

func typeParameters(s *source, declaration *sitter.Node) map[string]bool {
	names := make(map[string]bool)
	for _, param := range parse.Children(declaration.ChildByFieldName("type_parameters")) {
		for _, child := range parse.Children(param) {
			if child.Kind() == "type_identifier" {
				names[s.text(child)] = true
			}
		}
	}
	return names
}
