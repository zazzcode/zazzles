package langjs

import (
	"slices"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// originRef is a value expression in a module, with the property path wanted of it.
type originRef struct {
	m      *sourceModule
	n      *sitter.Node
	fields []string
}

// originDef is one definition of a name: a value, a parameter or an import.
type originDef struct {
	ref   originRef
	at    *sitter.Node // the statement that binds the name, as evidence
	param *sitter.Node // the function whose parameter the name is
	index int
	imp   *importBinding
}

func scopeFunction(n *sitter.Node) bool {
	switch n.Kind() {
	case "function_declaration", "function_expression", "function", "arrow_function", "method_definition", "generator_function", "generator_function_declaration", "class_body":
		return true
	}
	return false
}

// callableName is the name a function is called by, and whether it is a class
// constructor, which is called by the name of its class.
func callableName(m *sourceModule, fn *sitter.Node) (string, bool) {
	if fn.Kind() == "method_definition" {
		name := fn.ChildByFieldName("name")
		if name == nil {
			return "", false
		}
		if name.Utf8Text(m.src) != "constructor" {
			return name.Utf8Text(m.src), false
		}
		if body := fn.Parent(); body != nil && body.Parent() != nil {
			class := body.Parent()
			if id := class.ChildByFieldName("name"); id != nil {
				return id.Utf8Text(m.src), true
			}
			if d := class.Parent(); d != nil && d.Kind() == "variable_declarator" {
				if id := d.ChildByFieldName("name"); id != nil {
					return id.Utf8Text(m.src), true
				}
			}
		}
		return "", false
	}
	if id := fn.ChildByFieldName("name"); id != nil && fn.Kind() != "arrow_function" {
		return id.Utf8Text(m.src), false
	}
	parent := fn.Parent()
	if parent == nil {
		return "", false
	}
	switch parent.Kind() {
	case "variable_declarator":
		if id := parent.ChildByFieldName("name"); id != nil && id.Kind() == "identifier" {
			return id.Utf8Text(m.src), false
		}
	case "pair":
		if k := parent.ChildByFieldName("key"); k != nil {
			return strings.Trim(k.Utf8Text(m.src), `"'`), false
		}
	case "assignment_expression":
		if left := parent.ChildByFieldName("left"); left != nil {
			if left.Kind() == "identifier" {
				return left.Utf8Text(m.src), false
			}
			if p := left.ChildByFieldName("property"); p != nil {
				return p.Utf8Text(m.src), false
			}
		}
	}
	return "", false
}

// originIndex holds the assignments, calls and constructions of a module.
type originIndex struct {
	assignments []*sitter.Node
	assigned    map[string][]*sitter.Node // those to a plain name
	// calls maps the last name of a callee to its call and new expressions.
	calls map[string][]*sitter.Node
	// imported lists the imported names the module calls; see importedCallees.
	imported []importedCallee
	// importedFrom is the number of imports the list was built from, or -1.
	importedFrom int
}

// importedCallee is an imported name a module calls, with the identifier of
// its first call or construction.
type importedCallee struct {
	local  string
	callee *sitter.Node
}

// importedCallees lists, in name order, the imported names the module calls
// or constructs by a plain identifier. It depends on the source and on the
// imports, which a template module gains when it is rendered, so the list is
// rebuilt when their number changes.
func (m *sourceModule) importedCallees() []importedCallee {
	idx := m.originIndex()
	if idx.importedFrom == len(m.imports) {
		return idx.imported
	}
	idx.importedFrom, idx.imported = len(m.imports), nil
	for _, local := range sortedImportNames(m) {
		if len(idx.calls[local]) == 0 {
			continue
		}
		first := idx.calls[local][0]
		callee := first.ChildByFieldName("function")
		if first.Kind() == "new_expression" {
			callee = first.ChildByFieldName("constructor")
		}
		if callee = unwrapTS(callee); callee == nil || callee.Kind() != "identifier" {
			continue
		}
		idx.imported = append(idx.imported, importedCallee{local, callee})
	}
	return idx.imported
}

// moduleFiles lists the loaded modules in a fixed order. Modules are only
// added, so the list is rebuilt when their number changes; a caller keeps the
// list it was given.
func (s *moduleSet) moduleFiles() []string {
	if len(s.fileOrder) == len(s.modules) {
		return s.fileOrder
	}
	files := make([]string, 0, len(s.modules))
	for file := range s.modules {
		files = append(files, file)
	}
	sort.Strings(files)
	s.fileOrder = files[:len(files):len(files)]
	return s.fileOrder
}

// parameterPatterns lists a function's parameters: the identifier or pattern of each.
func parameterPatterns(fn *sitter.Node) []*sitter.Node {
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		if p := fn.ChildByFieldName("parameter"); p != nil {
			return []*sitter.Node{p}
		}
		return nil
	}
	var out []*sitter.Node
	for i := uint(0); i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		if p.Kind() == "comment" {
			continue
		}
		if p.Kind() == "required_parameter" || p.Kind() == "optional_parameter" {
			p = p.ChildByFieldName("pattern")
		}
		if p != nil && p.Kind() == "assignment_pattern" {
			p = p.ChildByFieldName("left")
		}
		out = append(out, p)
	}
	return out
}

// patternPath finds name in a binding pattern and returns the property path it
// is bound from. An array element or a rest element has no path.
func patternPath(p *sitter.Node, name string, src []byte) ([]string, bool) {
	if p == nil {
		return nil, false
	}
	switch p.Kind() {
	case "identifier", "shorthand_property_identifier_pattern":
		return nil, p.Utf8Text(src) == name
	case "assignment_pattern":
		return patternPath(p.ChildByFieldName("left"), name, src)
	case "object_assignment_pattern":
		return patternPath(p.ChildByFieldName("left"), name, src)
	case "pair_pattern":
		k := p.ChildByFieldName("key")
		if path, ok := patternPath(p.ChildByFieldName("value"), name, src); ok && k != nil {
			return prepend(strings.Trim(k.Utf8Text(src), `"'`), path), true
		}
		return nil, false
	case "object_pattern":
		for i := uint(0); i < p.NamedChildCount(); i++ {
			c := p.NamedChild(i)
			if c.Kind() == "shorthand_property_identifier_pattern" && c.Utf8Text(src) == name {
				return []string{name}, true
			}
			if path, ok := patternPath(c, name, src); ok {
				return path, true
			}
		}
	case "array_pattern", "rest_pattern":
		for i := uint(0); i < p.NamedChildCount(); i++ {
			if _, ok := patternPath(p.NamedChild(i), name, src); ok {
				return nil, true
			}
		}
	}
	return nil, false
}

// nameDefs lists the definitions of the name an identifier reads: the binding
// of the nearest enclosing scope, and every assignment to it in that scope.
func (s *moduleSet) nameDefs(m *sourceModule, id *sitter.Node) []originDef {
	if s.defsMemo == nil {
		return defsOf(m, id, id.Utf8Text(m.src))
	}
	key := calledPlaceKey{m, id.Id()}
	if defs, ok := s.defsMemo[key]; ok {
		return defs
	}
	defs := slices.Clip(defsOf(m, id, id.Utf8Text(m.src)))
	s.defsMemo[key] = defs
	return defs
}

// defsOf is nameDefs for a name that stands at id.
func defsOf(m *sourceModule, id *sitter.Node, name string) []originDef {
	var defs []originDef
	var scope *sitter.Node
	for p := id.Parent(); p != nil && scope == nil; p = p.Parent() {
		switch p.Kind() {
		case "statement_block", "program", "switch_case", "switch_default":
			defs = append(defs, m.blockNames(p)[name]...)
		case "for_statement":
			names := map[string][]originDef{}
			m.declaredBy(names, p.ChildByFieldName("initializer"))
			defs = append(defs, names[name]...)
		case "for_in_statement":
			if left := p.ChildByFieldName("left"); left != nil {
				if _, ok := patternPath(left, name, m.src); ok {
					// An element of what is iterated.
					defs = append(defs, originDef{ref: originRef{m: m, n: p.ChildByFieldName("right")}, at: p.ChildByFieldName("right")})
				}
			}
		case "catch_clause":
			if param := p.ChildByFieldName("parameter"); param != nil {
				if _, ok := patternPath(param, name, m.src); ok {
					return nil
				}
			}
		}
		if scopeFunction(p) && p.Kind() != "class_body" {
			for i, param := range parameterPatterns(p) {
				if path, ok := patternPath(param, name, m.src); ok {
					return []originDef{{ref: originRef{m: m, fields: path}, param: p, index: i}}
				}
			}
			if len(defs) == 0 {
				defs = append(defs, m.varNames(p)[name]...)
			}
		}
		if len(defs) > 0 || p.Kind() == "program" {
			scope = p
		}
	}
	if scope == nil {
		return nil
	}
	if len(defs) == 0 {
		if imp, ok := m.imports[name]; ok {
			return []originDef{{imp: &imp, at: imp.declaration}}
		}
		if imp, ok := importEquals(m, name); ok {
			return []originDef{{imp: &imp, at: imp.declaration}}
		}
		return nil
	}
	for _, a := range m.originIndex().assigned[name] {
		if a.StartByte() >= scope.StartByte() && a.EndByte() <= scope.EndByte() {
			defs = append(defs, originDef{ref: originRef{m: m, n: a.ChildByFieldName("right")}, at: a})
		}
	}
	return defs
}

// enclosingClass is the body that defines the instance `this` names at n: the
// class body, or the body of the nearest function that is not an arrow function,
// which is a constructor function when it assigns to this.
func enclosingClass(n *sitter.Node) *sitter.Node {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "class_body":
			return p
		case "function_declaration", "function_expression", "function":
			return p.ChildByFieldName("body")
		}
	}
	return nil
}

// instanceBody is the body that defines the instances a constructor makes: a
// class body, or the body of a constructor function.
func instanceBody(ctor *sitter.Node) *sitter.Node {
	switch ctor.Kind() {
	case "class_declaration", "class", "function_declaration", "function_expression", "function":
		return ctor.ChildByFieldName("body")
	}
	return nil
}
