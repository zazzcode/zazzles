package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// importRefs lists the values an import of name from a module path of the
// repository refers to. name is an export, "default", "default.member" or "*",
// which takes the export from fields.
func (s *moduleSet) importRefs(m *sourceModule, path, name string, fields []string) []originRef {
	target := s.importModule(m, path)
	if target == nil {
		return nil
	}
	if member, ok := strings.CutPrefix(name, "default."); ok {
		name, fields = "default", prepend(member, fields)
	}
	if name == "*" {
		if len(fields) == 0 {
			// The module itself as a value: what a CommonJS module assigns to
			// module.exports, or its default export.
			name = "default"
		} else {
			name, fields = fields[0], fields[1:]
		}
	}
	refs := s.exportRefs(target, name, 0)
	if len(refs) == 0 && name == "default" && len(fields) > 0 {
		// A default import of a module with named exports reads them as members.
		refs, fields = s.exportRefs(target, fields[0], 0), fields[1:]
	}
	out := make([]originRef, 0, len(refs))
	for _, r := range refs {
		out = append(out, originRef{r.m, r.n, append(append([]string{}, r.fields...), fields...)})
	}
	return out
}

// exportRefs lists the values a module exports under name.
func (s *moduleSet) exportRefs(target *sourceModule, name string, depth int) []originRef {
	if depth > 4 {
		return nil
	}
	// What export * brings counts only when the module does not export the name itself.
	var out []originRef
	var stars []string
	root := target.tree.RootNode()
	for i := uint(0); i < root.NamedChildCount(); i++ {
		n := root.NamedChild(i)
		switch n.Kind() {
		case "export_statement":
			byDefault := false
			var clause *sitter.Node
			for j := uint(0); j < n.ChildCount(); j++ {
				byDefault = byDefault || n.Child(j).Kind() == "default"
				if n.Child(j).Kind() == "export_clause" {
					clause = n.Child(j)
				}
			}
			decl, value := n.ChildByFieldName("declaration"), n.ChildByFieldName("value")
			source, hasSource := stringLiteral(n.ChildByFieldName("source"), target.src)
			switch {
			case byDefault:
				if name != "default" {
					continue
				}
				if value != nil {
					out = append(out, originRef{m: target, n: value})
				} else if decl != nil {
					out = append(out, originRef{m: target, n: decl})
				}
			case decl != nil && (decl.Kind() == "lexical_declaration" || decl.Kind() == "variable_declaration"):
				for j := uint(0); j < decl.NamedChildCount(); j++ {
					d := decl.NamedChild(j)
					if path, ok := patternPath(d.ChildByFieldName("name"), name, target.src); ok {
						out = append(out, originRef{target, d.ChildByFieldName("value"), path})
					}
				}
			case decl != nil:
				if id := decl.ChildByFieldName("name"); id != nil && id.Utf8Text(target.src) == name {
					out = append(out, originRef{m: target, n: decl})
				}
			case clause != nil:
				for j := uint(0); j < clause.NamedChildCount(); j++ {
					spec := clause.NamedChild(j)
					id, alias := spec.ChildByFieldName("name"), spec.ChildByFieldName("alias")
					visible := alias
					if visible == nil {
						visible = id
					}
					if id == nil || visible.Utf8Text(target.src) != name {
						continue
					}
					if hasSource {
						if next := s.importModule(target, source); next != nil {
							out = append(out, s.exportRefs(next, id.Utf8Text(target.src), depth+1)...)
						}
					} else {
						out = append(out, originRef{m: target, n: id})
					}
				}
			case hasSource:
				// export * from './module'
				stars = append(stars, source)
			}
		case "expression_statement":
			left, right := assignmentOf(n)
			if left == nil || right == nil {
				continue
			}
			text := strings.Join(strings.Fields(left.Utf8Text(target.src)), "")
			switch {
			case text == "module.exports" && name == "default":
				out = append(out, originRef{m: target, n: right})
			case text == "module.exports":
				out = append(out, originRef{target, right, []string{name}})
			case text == "exports."+name || text == "module.exports."+name:
				out = append(out, originRef{m: target, n: right})
			}
		}
	}
	if len(out) == 0 {
		for _, source := range stars {
			if next := s.importModule(target, source); next != nil {
				out = append(out, s.exportRefs(next, name, depth+1)...)
			}
		}
	}
	if other := target.otherExports(); other[name] || other["*"] {
		s.resolveOpen++
	}
	return out
}

// otherExports lists the names that a CommonJS module exports in another way than by a
// statement of its own at the top level: in a condition, in a function, inside another
// expression, or by a call that receives the exports. "*" stands for every name. Which value
// such a name has is decided when the program runs.
func (m *sourceModule) otherExports() map[string]bool {
	if m.lateExports != nil {
		return m.lateExports
	}
	m.lateExports = map[string]bool{}
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		text := ""
		if n.Kind() == "identifier" || n.Kind() == "member_expression" {
			text = strings.Join(strings.Fields(n.Utf8Text(m.src)), "")
		}
		if text == "exports" || text == "module.exports" {
			m.noteExport(n)
			return
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(m.tree.RootNode())
	return m.lateExports
}

// noteExport adds what one mention of the exports object sets, unless exportRefs reads it.
func (m *sourceModule) noteExport(exports *sitter.Node) {
	place, name := exports, "*"
	parent := exports.Parent()
	if parent != nil && (parent.Kind() == "member_expression" || parent.Kind() == "subscript_expression") && parent.ChildByFieldName("object").Id() == exports.Id() {
		place = parent
		if key, ok := memberKey(parent, m.src); ok {
			name = key
		}
		parent = place.Parent()
	}
	if parent == nil {
		return
	}
	switch parent.Kind() {
	case "assignment_expression", "augmented_assignment_expression":
		if parent.ChildByFieldName("left").Id() != place.Id() {
			return
		}
		statement := parent.Parent()
		if left, _ := assignmentOf(statement); left != nil && statement.Parent().Kind() == "program" {
			return
		}
		m.lateExports[name] = true
	case "arguments":
		if place.Id() != exports.Id() {
			return
		}
		// Object.defineProperty(exports, "name", …) sets one name.
		if next := place.NextNamedSibling(); next != nil {
			if key, ok := stringLiteral(next, m.src); ok {
				name = key
			}
		}
		m.lateExports[name] = true
	}
}

// resolveRefs follows names, members and imports of the repository to the
// values they are defined as: functions, classes, objects and other expressions.
// It does not follow a parameter to its arguments.
func (s *moduleSet) resolveRefs(m *sourceModule, n *sitter.Node, fields []string, depth int) []originRef {
	n = unwrapTS(n)
	if n == nil || m == nil || depth > maxOriginDepth {
		return nil
	}
	s.resolveSteps++
	var out []originRef
	follow := func(refs []originRef) {
		if len(refs) == 0 {
			s.resolveOpen++
		}
		for _, r := range refs {
			found := s.resolveRefs(r.m, r.n, r.fields, depth+1)
			if len(found) == 0 {
				s.resolveOpen++
			}
			out = append(out, found...)
		}
	}
	switch n.Kind() {
	case "await_expression":
		if n.NamedChildCount() == 1 {
			return s.resolveRefs(m, n.NamedChild(0), fields, depth+1)
		}
	case "identifier", "shorthand_property_identifier":
		for _, d := range s.nameDefs(m, n) {
			switch {
			case d.imp != nil:
				follow(s.importRefs(m, d.imp.module, d.imp.name, fields))
			case d.param == nil && d.ref.n != nil && d.ref.n.Id() != n.Id():
				follow([]originRef{{d.ref.m, d.ref.n, append(append([]string{}, d.ref.fields...), fields...)}})
			case d.param != nil:
				s.resolveOpen++
			}
		}
		return out
	case "member_expression", "subscript_expression":
		obj := unwrapTS(n.ChildByFieldName("object"))
		key, ok := memberKey(n, m.src)
		if obj == nil || !ok {
			return nil
		}
		if obj.Kind() == "this" {
			for _, r := range classMembers(m, enclosingClass(n), key) {
				follow([]originRef{{r.m, r.n, fields}})
			}
			return out
		}
		return s.resolveRefs(m, obj, prepend(key, fields), depth+1)
	case "call_expression":
		if path, ok := moduleLoad(m, n); ok {
			follow(s.importRefs(m, path, "*", fields))
			return out
		}
	case "new_expression":
		if len(fields) > 0 {
			for _, c := range s.resolveRefs(m, n.ChildByFieldName("constructor"), nil, depth+1) {
				for _, r := range classMembers(c.m, instanceBody(c.n), fields[0]) {
					follow([]originRef{{r.m, r.n, fields[1:]}})
				}
			}
			return out
		}
	case "object":
		if len(fields) > 0 {
			for i := uint(0); i < n.NamedChildCount(); i++ {
				p := n.NamedChild(i)
				switch p.Kind() {
				case "pair":
					if k, v := p.ChildByFieldName("key"), p.ChildByFieldName("value"); k != nil && v != nil && strings.Trim(k.Utf8Text(m.src), `"'`) == fields[0] {
						follow([]originRef{{m, v, fields[1:]}})
					}
				case "shorthand_property_identifier":
					if p.Utf8Text(m.src) == fields[0] {
						follow([]originRef{{m, p, fields[1:]}})
					}
				case "method_definition":
					if k := p.ChildByFieldName("name"); k != nil && k.Utf8Text(m.src) == fields[0] && len(fields) == 1 {
						out = append(out, originRef{m: m, n: p})
					}
				case "spread_element":
					if len(out) > 0 {
						s.resolveOpen++ // it can set the field again
					}
				}
			}
			return out
		}
	}
	if len(fields) > 0 {
		return nil
	}
	return []originRef{{m: m, n: n}}
}

// calleeKey names a callee expression of a loaded module.
type calleeKey struct {
	file string
	id   uintptr
}

// calleeTargets is a cached answer of functionTargets, with the number of
// imports of the callee's module when it was found.
type calleeTargets struct {
	refs    []originRef
	imports int
}

// functionsOf lists the functions of the repository a callee expression names.
//
// The answer depends only on the sources, so it is computed once per callee:
// a search that follows a parameter to the calls of every loaded module asks it
// for every imported name of every module, and every search asks again. An
// answer found while summaries are built is not kept, because loading is off
// then and a later question may load the module the answer needs. A template
// module gains imports when it is rendered; an answer for a callee of a module
// whose imports changed is found again. Only the callee's own module is checked,
// though the answer also depends on the imports of the modules on the way (a
// module that re-exports a name, as an index file does). That is exact in practice:
// only template modules gain imports after loading and no module imports a
// template. Each caller gets its own copy.
func (s *moduleSet) functionsOf(m *sourceModule, callee *sitter.Node) []originRef {
	return append([]originRef(nil), s.functionTargets(m, callee)...)
}

// functionTargets is functionsOf without the copy; the caller only reads it.
func (s *moduleSet) functionTargets(m *sourceModule, callee *sitter.Node) []originRef {
	if m == nil || callee == nil {
		return nil
	}
	key := calleeKey{m.file, callee.Id()}
	if c, ok := s.functionRefs[key]; ok && c.imports == len(m.imports) {
		return c.refs
	}
	var out []originRef
	for _, r := range s.resolveRefs(m, callee, nil, 0) {
		if r.n.Kind() == "function_declaration" || r.n.Kind() == "method_definition" || r.n.Kind() == "generator_function_declaration" || isFunction(r.n) {
			out = append(out, r)
		}
	}
	if !s.summaryNoLoad {
		if s.functionRefs == nil {
			s.functionRefs = map[calleeKey]calleeTargets{}
		}
		s.functionRefs[key] = calleeTargets{out, len(m.imports)}
	}
	return out
}
