package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// lexicalBinding is the declaration a reference resolves to by scope, never by
// comparing it with names in other scopes. decl holds the nodes whose spans
// identify the declaration: the bound name, its declarator, its parameter.
type lexicalBinding struct {
	name  string
	decl  []*sitter.Node
	scope *sitter.Node
}

func (b *lexicalBinding) declares(s analysis.Span) bool {
	for _, n := range b.decl {
		if int(n.StartByte()) == s.StartByte && int(n.EndByte()) == s.EndByte {
			return true
		}
	}
	return false
}

// written reports any write of the name in the binding's scope: an
// assignment, update, loop target or another declaration of it, nested
// scopes included. Counting a same-named write in a nested scope only makes
// the answer more cautious.
func (b *lexicalBinding) written(m *sourceModule) bool {
	found := false
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if found {
			return
		}
		switch n.Kind() {
		case "assignment_expression", "augmented_assignment_expression":
			found = bindsName(m, n.ChildByFieldName("left"), b.name)
		case "update_expression":
			arg := n.ChildByFieldName("argument")
			found = arg != nil && arg.Kind() == "identifier" && arg.Utf8Text(m.src) == b.name
		case "for_in_statement":
			found = n.ChildByFieldName("kind") == nil && bindsName(m, n.ChildByFieldName("left"), b.name)
		case "variable_declarator":
			for _, id := range patternBindingNodes(n.ChildByFieldName("name")) {
				if id.Utf8Text(m.src) == b.name && !b.declares(spanOf(id)) {
					found = true
				}
			}
		case "function_declaration", "generator_function_declaration", "class_declaration":
			if id := n.ChildByFieldName("name"); id != nil && id.Utf8Text(m.src) == b.name && !b.declares(spanOf(id)) {
				found = true
			}
		}
		for i := uint(0); i < n.NamedChildCount() && !found; i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(b.scope)
	return found
}

func spanOf(n *sitter.Node) analysis.Span {
	return analysis.Span{StartByte: int(n.StartByte()), EndByte: int(n.EndByte())}
}

func bindsName(m *sourceModule, target *sitter.Node, name string) bool {
	if target == nil {
		return false
	}
	if target.Kind() == "identifier" {
		return target.Utf8Text(m.src) == name
	}
	if target.Kind() != "object_pattern" && target.Kind() != "array_pattern" {
		return false
	}
	for _, id := range patternBindingNodes(target) {
		if id.Utf8Text(m.src) == name {
			return true
		}
	}
	return false
}

// patternBindingNodes lists the name nodes a binding pattern or parameter
// list binds.
func patternBindingNodes(p *sitter.Node) []*sitter.Node {
	if p == nil {
		return nil
	}
	switch p.Kind() {
	case "identifier", "shorthand_property_identifier_pattern":
		return []*sitter.Node{p}
	case "assignment_pattern", "object_assignment_pattern":
		return patternBindingNodes(p.ChildByFieldName("left"))
	case "pair_pattern":
		return patternBindingNodes(p.ChildByFieldName("value"))
	case "required_parameter", "optional_parameter":
		return patternBindingNodes(p.ChildByFieldName("pattern"))
	case "object_pattern", "array_pattern", "formal_parameters", "rest_pattern":
		var out []*sitter.Node
		for i := uint(0); i < p.NamedChildCount(); i++ {
			out = append(out, patternBindingNodes(p.NamedChild(i))...)
		}
		return out
	}
	return nil
}

func functionLike(kind string) bool {
	switch kind {
	case "function_declaration", "generator_function_declaration", "function_expression", "function", "generator_function", "arrow_function", "method_definition":
		return true
	}
	return false
}

// resolveLexical resolves a reference to the nearest enclosing declaration of
// its name, or nil when no scope in the module declares it.
func resolveLexical(m *sourceModule, ref *sitter.Node) *lexicalBinding {
	name := ref.Utf8Text(m.src)
	bind := func(id, scope *sitter.Node) *lexicalBinding {
		b := &lexicalBinding{name: name, decl: []*sitter.Node{id}, scope: scope}
		if p := id.Parent(); p != nil {
			switch p.Kind() {
			case "variable_declarator":
				if sameNode(p.ChildByFieldName("name"), id) {
					b.decl = append(b.decl, p)
				}
			case "required_parameter", "optional_parameter":
				b.decl = append(b.decl, p)
			case "pair_pattern":
				// `{ key: name }`: the flow records the projection at the key.
				if sameNode(p.ChildByFieldName("value"), id) && p.ChildByFieldName("key") != nil {
					b.decl = append(b.decl, p.ChildByFieldName("key"))
				}
			}
		}
		return b
	}
	match := func(pattern *sitter.Node) *sitter.Node {
		for _, id := range patternBindingNodes(pattern) {
			if id.Utf8Text(m.src) == name {
				return id
			}
		}
		return nil
	}
	declarators := func(d, scope *sitter.Node) *lexicalBinding {
		if d.Kind() == "variable_declaration" {
			scope = functionScope(scope)
		}
		for i := uint(0); i < d.NamedChildCount(); i++ {
			if c := d.NamedChild(i); c.Kind() == "variable_declarator" {
				if id := match(c.ChildByFieldName("name")); id != nil {
					return bind(id, scope)
				}
			}
		}
		return nil
	}
	statements := func(block *sitter.Node) *lexicalBinding {
		for i := uint(0); i < block.NamedChildCount(); i++ {
			st := block.NamedChild(i)
			if st.Kind() == "export_statement" {
				if d := st.ChildByFieldName("declaration"); d != nil {
					st = d
				}
			}
			switch st.Kind() {
			case "lexical_declaration", "variable_declaration":
				if b := declarators(st, block); b != nil {
					return b
				}
			case "function_declaration", "generator_function_declaration", "class_declaration":
				if id := st.ChildByFieldName("name"); id != nil && id.Utf8Text(m.src) == name {
					return bind(id, block)
				}
			case "import_statement":
				if id := importedName(m, st, name); id != nil {
					return bind(id, block)
				}
			}
		}
		return nil
	}
	for p := ref.Parent(); p != nil; p = p.Parent() {
		switch kind := p.Kind(); {
		case kind == "statement_block" || kind == "program":
			if b := statements(p); b != nil {
				return b
			}
		case kind == "switch_body":
			for i := uint(0); i < p.NamedChildCount(); i++ {
				if b := statements(p.NamedChild(i)); b != nil {
					return &lexicalBinding{name: b.name, decl: b.decl, scope: p}
				}
			}
		case kind == "for_statement":
			if init := p.ChildByFieldName("initializer"); init != nil && (init.Kind() == "lexical_declaration" || init.Kind() == "variable_declaration") {
				if b := declarators(init, p); b != nil {
					return b
				}
			}
		case kind == "for_in_statement":
			if p.ChildByFieldName("kind") != nil {
				if id := match(p.ChildByFieldName("left")); id != nil {
					return bind(id, p)
				}
			}
		case kind == "catch_clause":
			if id := match(p.ChildByFieldName("parameter")); id != nil {
				return bind(id, p)
			}
		case kind == "class_declaration" || kind == "class":
			if id := p.ChildByFieldName("name"); id != nil && id.Utf8Text(m.src) == name {
				return bind(id, p)
			}
		case functionLike(kind):
			for _, field := range []string{"parameters", "parameter"} {
				if id := match(p.ChildByFieldName(field)); id != nil {
					return bind(id, p)
				}
			}
			if kind != "function_declaration" && kind != "generator_function_declaration" {
				if id := p.ChildByFieldName("name"); id != nil && id.Kind() == "identifier" && id.Utf8Text(m.src) == name {
					return bind(id, p)
				}
			}
			if b := functionVar(p.ChildByFieldName("body"), p, match, bind); b != nil {
				return b
			}
		}
	}
	return nil
}

// functionVar finds a var declaration of the name anywhere in a function
// body outside nested functions.
func functionVar(body, fn *sitter.Node, match func(*sitter.Node) *sitter.Node, bind func(id, scope *sitter.Node) *lexicalBinding) *lexicalBinding {
	if body == nil {
		return nil
	}
	var found *lexicalBinding
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if found != nil || functionLike(n.Kind()) || n.Kind() == "class" || n.Kind() == "class_declaration" {
			return
		}
		if n.Kind() == "variable_declaration" {
			for i := uint(0); i < n.NamedChildCount(); i++ {
				if c := n.NamedChild(i); c.Kind() == "variable_declarator" {
					if id := match(c.ChildByFieldName("name")); id != nil {
						found = bind(id, fn)
						return
					}
				}
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(body)
	return found
}

func functionScope(n *sitter.Node) *sitter.Node {
	for p := n; p != nil; p = p.Parent() {
		if functionLike(p.Kind()) || p.Kind() == "program" {
			return p
		}
	}
	return n
}

// importedName is the local name node an import statement binds for name.
func importedName(m *sourceModule, st *sitter.Node, name string) *sitter.Node {
	var found *sitter.Node
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if found != nil || n.Kind() == "string" {
			return
		}
		if n.Kind() == "identifier" && n.Utf8Text(m.src) == name {
			if p := n.Parent(); p == nil || p.Kind() != "import_specifier" || n.Utf8Text(m.src) == p.ChildByFieldName("name").Utf8Text(m.src) && p.ChildByFieldName("alias") == nil || sameNode(p.ChildByFieldName("alias"), n) {
				found = n
				return
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(st)
	return found
}
