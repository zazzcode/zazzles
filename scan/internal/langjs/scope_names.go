package langjs

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// scopeNames is the lazily built index of what a module declares, by scope and name.
// Without it each question about a name walks over all statements of each scope around
// it, so the time grows with the square of the number of functions: a bundle with
// thousands of them takes minutes. Each scope is read once, when a name is looked up in it.
type scopeNames struct {
	blocks map[uintptr]map[string][]originDef // the statements of a block, in their order
	vars   map[uintptr]map[string][]originDef // each var of a function, also of its inner blocks
	// requires holds the names of import name = require('module').
	requires map[string]importBinding
	members  map[uintptr]map[string][]originRef // what a class gives its instances, by its body
}

func (m *sourceModule) scopes() *scopeNames {
	if m.scopeIndex == nil {
		m.scopeIndex = &scopeNames{blocks: map[uintptr]map[string][]originDef{}, vars: map[uintptr]map[string][]originDef{}, members: map[uintptr]map[string][]originRef{}}
	}
	return m.scopeIndex
}

// declaredBy adds the names that a declaration binds.
func (m *sourceModule) declaredBy(names map[string][]originDef, decl *sitter.Node) {
	if decl == nil || decl.Kind() != "lexical_declaration" && decl.Kind() != "variable_declaration" {
		return
	}
	for i := uint(0); i < decl.NamedChildCount(); i++ {
		d := decl.NamedChild(i)
		if d.Kind() != "variable_declarator" {
			continue
		}
		pattern := d.ChildByFieldName("name")
		var found []string
		walkNodes(pattern, func(n *sitter.Node) {
			if k := n.Kind(); k != "identifier" && k != "shorthand_property_identifier_pattern" {
				return
			}
			name := n.Utf8Text(m.src)
			if slices.Contains(found, name) {
				return
			}
			found = append(found, name)
			if path, ok := patternPath(pattern, name, m.src); ok {
				names[name] = append(names[name], originDef{ref: originRef{m, d.ChildByFieldName("value"), path}, at: d})
			}
		})
	}
}

// blockNames are the names that the statements of a block declare.
func (m *sourceModule) blockNames(block *sitter.Node) map[string][]originDef {
	index := m.scopes()
	if names, ok := index.blocks[block.Id()]; ok {
		return names
	}
	names := map[string][]originDef{}
	for i := uint(0); i < block.NamedChildCount(); i++ {
		c := block.NamedChild(i)
		if c.Kind() == "export_statement" {
			if d := c.ChildByFieldName("declaration"); d != nil {
				c = d
			}
		}
		switch c.Kind() {
		case "function_declaration", "class_declaration", "generator_function_declaration":
			if n := c.ChildByFieldName("name"); n != nil {
				name := n.Utf8Text(m.src)
				names[name] = append(names[name], originDef{ref: originRef{m: m, n: c}})
			}
		default:
			m.declaredBy(names, c)
		}
	}
	index.blocks[block.Id()] = names
	return names
}

// varNames are the names of each var in a function, without those of inner functions.
func (m *sourceModule) varNames(fn *sitter.Node) map[string][]originDef {
	index := m.scopes()
	if names, ok := index.vars[fn.Id()]; ok {
		return names
	}
	names := map[string][]originDef{}
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if n != fn && scopeFunction(n) {
			return
		}
		if n.Kind() == "variable_declaration" {
			m.declaredBy(names, n)
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(fn)
	index.vars[fn.Id()] = names
	return names
}

// classMembers lists what a class gives the member key of its instances: a
// method, a field value, and every assignment to this.key in the class.
func classMembers(m *sourceModule, body *sitter.Node, key string) []originRef {
	if body == nil {
		return nil
	}
	index := m.scopes()
	if members, ok := index.members[body.Id()]; ok {
		return members[key]
	}
	members := map[string][]originRef{}
	for i := uint(0); i < body.NamedChildCount(); i++ {
		c := body.NamedChild(i)
		name := c.ChildByFieldName("name")
		if name == nil {
			name = c.ChildByFieldName("property")
		}
		if name == nil {
			continue
		}
		at := name.Utf8Text(m.src)
		switch c.Kind() {
		case "method_definition":
			members[at] = append(members[at], originRef{m: m, n: c})
		case "field_definition", "public_field_definition":
			if v := c.ChildByFieldName("value"); v != nil {
				members[at] = append(members[at], originRef{m: m, n: v})
			}
		}
	}
	walkNodes(body, func(n *sitter.Node) {
		if n.Kind() != "assignment_expression" && n.Kind() != "augmented_assignment_expression" {
			return
		}
		if left := n.ChildByFieldName("left"); left != nil && left.Kind() == "member_expression" {
			obj, prop := left.ChildByFieldName("object"), left.ChildByFieldName("property")
			if obj != nil && prop != nil && obj.Kind() == "this" {
				at := prop.Utf8Text(m.src)
				members[at] = append(members[at], originRef{m: m, n: n.ChildByFieldName("right")})
			}
		}
	})
	index.members[body.Id()] = members
	return members[key]
}

// importEquals reads TypeScript's `import name = require('module')`.
func importEquals(m *sourceModule, name string) (importBinding, bool) {
	index := m.scopes()
	if index.requires == nil {
		index.requires = map[string]importBinding{}
		root := m.tree.RootNode()
		for i := uint(0); i < root.NamedChildCount(); i++ {
			n := root.NamedChild(i)
			if n.Kind() != "import_statement" {
				continue
			}
			for j := uint(0); j < n.NamedChildCount(); j++ {
				clause := n.NamedChild(j)
				if clause.Kind() != "import_require_clause" || clause.NamedChildCount() < 2 {
					continue
				}
				bound := clause.NamedChild(0).Utf8Text(m.src)
				if path, ok := stringLiteral(clause.ChildByFieldName("source"), m.src); ok && index.requires[bound].module == "" {
					index.requires[bound] = importBinding{path, "*", n}
				}
			}
		}
	}
	imp, ok := index.requires[name]
	return imp, ok
}
