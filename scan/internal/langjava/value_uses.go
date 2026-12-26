package langjava

import (
	"bytes"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

type registrationFile struct {
	src     *source
	classes map[string]bool
	methods map[int]analysis.Callable
}

type registrationClass struct {
	*registrationFile
	targets map[string]analysis.Span
	shadows map[string]bool
}

func (f *registrationFile) readClass(r *registrationCollector, node *sitter.Node) {
	// Inherited member types can hide the top-level receiver class.
	if node.ChildByFieldName("superclass") != nil || node.ChildByFieldName("interfaces") != nil {
		return
	}
	s := f.src
	c := registrationClass{registrationFile: f, targets: make(map[string]analysis.Span), shadows: typeParameters(s, node)}
	members := parse.Children(node.ChildByFieldName("body"))
	seen := make(map[string]bool)
	for _, member := range members {
		name := s.text(member.ChildByFieldName("name"))
		switch member.Kind() {
		case "method_declaration":
			if seen[name] || inheritedObjectMethod(name) {
				delete(c.targets, name)
			} else if def, ok := f.methods[int(member.StartByte())]; ok && privateTarget(member) {
				c.targets[name] = def.Definition.Span
			}
			seen[name] = true
		case "class_declaration", "interface_declaration", "enum_declaration", "annotation_type_declaration", "record_declaration":
			c.shadows[name] = true
		}
	}
	if len(c.targets) == 0 {
		return
	}
	start := len(r.uses.Uses)
	for _, member := range members {
		if member.Kind() == "method_declaration" {
			c.readMethod(r, member)
		}
	}
	if len(r.uses.Uses) == start {
		return
	}
	if r.calls == nil {
		r.calls = make(map[analysis.Span]callExtent)
	}
	cursor := node.Walk()
	defer cursor.Close()
	c.indexCalls(r, cursor)
}

func hasModifier(node *sitter.Node, kind string) bool {
	mods := modifiersOf(node)
	if mods == nil {
		return false
	}
	cursor := mods.Walk()
	defer cursor.Close()
	for ok := cursor.GotoFirstChild(); ok; ok = cursor.GotoNextSibling() {
		if cursor.Node().Kind() == kind {
			return true
		}
	}
	return false
}

// Even without an extends clause, the target type of a method reference
// can select an overload inherited from java.lang.Object.
func inheritedObjectMethod(name string) bool {
	switch name {
	case "clone", "equals", "finalize", "getClass", "hashCode", "notify", "notifyAll", "toString", "wait":
		return true
	}
	return false
}

func privateTarget(node *sitter.Node) bool {
	return hasModifier(node, "private") && !hasModifier(node, "static") &&
		node.ChildByFieldName("type_parameters") == nil && len(codeChildren(node.ChildByFieldName("parameters"))) == 0
}

// A zero-argument invocation of that name in the nest can rule out an untied row, even
// when its receiver is unclear. It cannot supply a positive identity.
func (c *registrationClass) indexCalls(r *registrationCollector, cursor *sitter.TreeCursor) {
	n := cursor.Node()
	kind := n.Kind()
	// Match the bounded callable walk. A declaration without a body
	// cannot invoke the private method, even in a deeply nested type.
	if kind == "method_declaration" && n.ChildByFieldName("body") == nil {
		return
	}
	if kind == "method_invocation" {
		if def, ok := c.targets[c.src.text(n.ChildByFieldName("name"))]; ok && len(codeChildren(n.ChildByFieldName("arguments"))) == 0 {
			extent, seen := r.calls[def]
			if !seen {
				extent.first = int(n.StartByte())
			}
			extent.last = max(extent.last, int(n.EndByte()))
			r.calls[def] = extent
		}
	}
	if cursor.GotoFirstChild() {
		for {
			c.indexCalls(r, cursor)
			if !cursor.GotoNextSibling() {
				break
			}
		}
		cursor.GotoParent()
	}
}

type registrationMethod struct {
	*registrationClass
	within  analysis.Span
	shadows map[string]bool
	locals  map[string]analysis.Span
}

func (c *registrationClass) readMethod(r *registrationCollector, node *sitter.Node) {
	def, ok := c.methods[int(node.StartByte())]
	body := node.ChildByFieldName("body")
	if !ok || body == nil || !bytes.Contains(c.src.raw[body.StartByte():body.EndByte()], []byte("::")) || hasModifier(node, "static") {
		return
	}
	m := registrationMethod{registrationClass: c, within: def.Definition.Span, shadows: typeParameters(c.src, node), locals: make(map[string]analysis.Span)}
	for _, param := range parse.Children(node.ChildByFieldName("parameters")) {
		if param.Kind() == "spread_parameter" {
			return
		}
		if param.Kind() == "formal_parameter" {
			m.locals[c.src.text(param.ChildByFieldName("name"))] = analysis.Span{}
		}
	}
	statements := codeChildren(body)
	for _, stmt := range statements {
		switch stmt.Kind() {
		case "class_declaration", "interface_declaration", "enum_declaration", "annotation_type_declaration", "record_declaration":
			m.shadows[c.src.text(stmt.ChildByFieldName("name"))] = true
		case "local_variable_declaration":
			m.bind(stmt)
		}
	}
	for _, stmt := range statements {
		m.readStatement(r, stmt, false)
	}
}

func (m *registrationMethod) bind(stmt *sitter.Node) {
	children := codeChildren(stmt)
	for _, decl := range children {
		if decl.Kind() != "variable_declarator" {
			continue
		}
		name := m.src.text(decl.ChildByFieldName("name"))
		_, duplicate := m.locals[name]
		m.locals[name] = analysis.Span{}
		if duplicate || len(children) != 3 || !hasModifier(stmt, "final") || decl.ChildByFieldName("dimensions") != nil {
			continue
		}
		typ := stmt.ChildByFieldName("type")
		if typ == nil || typ.Kind() != "type_identifier" {
			continue
		}
		className := m.src.text(typ)
		if !m.classes[className] || m.registrationClass.shadows[className] || m.shadows[className] {
			continue
		}
		value := decl.ChildByFieldName("value")
		if value == nil || value.Kind() != "object_creation_expression" {
			continue
		}
		parts := codeChildren(value)
		if len(parts) == 2 && parts[0].Kind() == "type_identifier" && m.src.text(parts[0]) == className &&
			parts[1].Kind() == "argument_list" && len(codeChildren(parts[1])) == 0 {
			m.locals[name] = parse.Span(m.within.File, stmt)
		}
	}
}

// Only direct statements inherit a local binding. An if arm can preserve
// that identity, but its execution remains conditional.
func (m *registrationMethod) readStatement(r *registrationCollector, stmt *sitter.Node, conditional bool) {
	switch stmt.Kind() {
	case "if_statement":
		for _, field := range []string{"consequence", "alternative"} {
			if arm := stmt.ChildByFieldName(field); arm != nil {
				m.readStatement(r, arm, true)
			}
		}
	case "block":
		children := codeChildren(stmt)
		for _, child := range children {
			if child.Kind() == "local_variable_declaration" {
				return
			}
		}
		for _, child := range children {
			m.readStatement(r, child, conditional)
		}
	case "expression_statement":
		parts := codeChildren(stmt)
		if len(parts) == 1 && parts[0].Kind() == "method_invocation" {
			m.readCall(r, parts[0], conditional)
		}
	}
}

func (m *registrationMethod) readCall(r *registrationCollector, call *sitter.Node, conditional bool) {
	parts := codeChildren(call)
	if len(parts) != 3 || parts[0].Kind() != "identifier" || parts[1].Kind() != "identifier" || parts[2].Kind() != "argument_list" {
		return
	}
	name := m.src.text(parts[0])
	line := parse.Span(m.within.File, call)
	var binding *analysis.Span
	if at := m.locals[name]; at.File != "" && at.EndByte <= line.StartByte {
		binding = &at
	}
	for _, arg := range parse.Children(parts[2]) {
		if arg.Kind() != "method_reference" {
			continue
		}
		parts := codeChildren(arg)
		if len(parts) != 2 || parts[0].Kind() != "this" || parts[1].Kind() != "identifier" {
			continue
		}
		target := m.src.text(parts[1])
		def, ok := m.targets[target]
		if !ok {
			continue
		}
		if r.names == nil {
			r.names = make(map[analysis.Span]string)
		}
		r.names[def] = target
		r.uses.Add(parse.ValueUse{
			Definition: def, DefinitionKind: parse.ValueMethod, Site: parse.SiteValue, HandedTo: parse.HandedCall,
			Line: line, Value: parse.Span(m.within.File, arg), Within: m.within, Receiver: name, ReceiverAt: binding, Conditional: conditional,
		})
	}
}
