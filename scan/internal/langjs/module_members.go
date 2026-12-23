package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// memberAccess is how the caller holds the module whose member it reads.
type memberAccess uint8

const (
	// accessDefault is a default import or a `default.` destructuring: only the
	// members of the exported object.
	accessDefault memberAccess = iota
	// accessRequire is a CommonJS require: the named exports and the members of
	// the exported object.
	accessRequire
	// accessNamespace is an ES namespace or named import: the named exports, and
	// the members of the exported object only when module.exports holds it.
	accessNamespace
)

// maxExportHops bounds re-export chains to the helper depth, so a cycle or a
// longer chain ends without a target.
const maxExportHops = 3

// importAccess returns the access an import binding gives to its module.
func importAccess(imp importBinding) memberAccess {
	if imp.declaration != nil && imp.declaration.Kind() == "import_statement" {
		return accessNamespace
	}
	return accessRequire
}

// moduleMember resolves the function a scanned module exposes as key: a named
// export, an export clause, a re-export, or a member of its exported object
// literal. Every way of reaching a module's function uses it, so a function
// resolves the same whether the caller destructures it, imports it by name or
// calls it through the module object. A member that is not a single, never
// replaced function has no target.
func (s *moduleSet) moduleMember(target *sourceModule, key string, access memberAccess, hops int) (*sourceModule, *sitter.Node) {
	if target == nil || hops > maxExportHops || key == "" || key == "default" {
		return nil, nil
	}
	if access != accessDefault {
		if fn := target.exports[key]; fn != nil {
			if supportedCallee(fn) {
				return target, fn
			}
			return nil, nil
		}
		if hm, fn, found := s.exportClauseMember(target, key, hops); found {
			return hm, fn
		}
	}
	if target.requireExport != "" {
		if !soleExportWrite(target) {
			return nil, nil
		}
		return s.moduleMember(s.importModule(target, target.requireExport), key, accessRequire, hops+1)
	}
	obj := defaultObject(target)
	if obj == nil || obj.Kind() != "object" || (access == accessNamespace && !commonJSExport(obj)) || exportedObjectWritten(target, obj, key) {
		return nil, nil
	}
	v := objectMember(obj, key, target.src)
	if v == nil {
		return nil, nil
	}
	if isFunction(v) || v.Kind() == "method_definition" {
		return target, v
	}
	if v.Kind() == "shorthand_property_identifier" || v.Kind() == "identifier" {
		name := v.Utf8Text(target.src)
		if fn := target.funcs[name]; fn != nil && !bindingReassigned(target, name) {
			return target, fn
		}
	}
	return nil, nil
}

// defaultObject is the object module.exports holds: the exports table's
// literal, or the top-level object a `module.exports = store` names.
func defaultObject(m *sourceModule) *sitter.Node {
	if obj := m.exports["default"]; obj != nil {
		return obj
	}
	return m.exportHolder
}

// memberModule resolves a member of a module's exported object that is itself a
// scanned module: `{ users: require('./users') }`.
func (s *moduleSet) memberModule(target *sourceModule, key string, access memberAccess) *sourceModule {
	if target == nil || target.requireExport != "" {
		return nil
	}
	obj := defaultObject(target)
	if obj == nil || obj.Kind() != "object" || (access == accessNamespace && !commonJSExport(obj)) || exportedObjectWritten(target, obj, key) {
		return nil
	}
	v := objectMember(obj, key, target.src)
	if v == nil {
		return nil
	}
	path, member, ok := requireBinding(target, v)
	if !ok || member != "*" {
		return nil
	}
	return s.importModule(target, path)
}

// exportClauseMember resolves an ES export clause for key: `export { local as
// key }`, `export { name as key } from './x'` or `export * from './x'`. found
// reports that the module names key, with or without a single function. Two
// star re-exports that give different functions give none.
func (s *moduleSet) exportClauseMember(target *sourceModule, key string, hops int) (*sourceModule, *sitter.Node, bool) {
	root := target.tree.RootNode()
	var stars []string
	for i := uint(0); i < root.NamedChildCount(); i++ {
		n := root.NamedChild(i)
		if n.Kind() != "export_statement" {
			continue
		}
		path, fromModule := stringLiteral(n.ChildByFieldName("source"), target.src)
		clause := false
		for j := uint(0); j < n.NamedChildCount(); j++ {
			c := n.NamedChild(j)
			if c.Kind() == "namespace_export" {
				clause = true
			}
			if c.Kind() != "export_clause" {
				continue
			}
			clause = true
			for k := uint(0); k < c.NamedChildCount(); k++ {
				spec := c.NamedChild(k)
				name, alias := spec.ChildByFieldName("name"), spec.ChildByFieldName("alias")
				if alias == nil {
					alias = name
				}
				if name == nil || alias.Utf8Text(target.src) != key {
					continue
				}
				local := name.Utf8Text(target.src)
				if fromModule {
					hm, fn := s.moduleMember(s.importModule(target, path), local, accessNamespace, hops+1)
					return hm, fn, true
				}
				if fn := target.funcs[local]; fn != nil && !bindingReassigned(target, local) {
					return target, fn, true
				}
				return nil, nil, true
			}
		}
		if fromModule && !clause {
			stars = append(stars, path)
		}
	}
	var hm *sourceModule
	var fn *sitter.Node
	for _, path := range stars {
		m, f := s.moduleMember(s.importModule(target, path), key, accessNamespace, hops+1)
		if f == nil {
			continue
		}
		if fn != nil && (m != hm || f.Id() != fn.Id()) {
			return nil, nil, true
		}
		hm, fn = m, f
	}
	return hm, fn, fn != nil
}

// commonJSExport reports an exported object that module.exports holds, directly
// or through a top-level binding, rather than an ES default export.
func commonJSExport(obj *sitter.Node) bool {
	p := obj.Parent()
	return p != nil && (p.Kind() == "assignment_expression" || p.Kind() == "variable_declarator")
}

// memberWritten reports a write in the caller's module that may replace the
// member it calls on a module binding: root.member = ... or root[key] = ....
func memberWritten(m *sourceModule, root, member string) bool {
	for _, t := range m.bindingWrites().targets {
		text := strings.Join(strings.Fields(t.Utf8Text(m.src)), "")
		if text == root+"."+member || strings.HasPrefix(text, root+"[") {
			return true
		}
	}
	return false
}

// exportedObjectWritten reports that a member of the exported object may not
// be the one the literal names: module.exports is not written exactly once
// (soleExportWrite), or the binding that holds the object is reassigned,
// written through, aliased or passed on.
func exportedObjectWritten(m *sourceModule, obj *sitter.Node, key string) bool {
	if commonJSExport(obj) && !soleExportWrite(m) {
		return true
	}
	p := obj.Parent()
	if p == nil || p.Kind() != "variable_declarator" || p.ChildByFieldName("name") == nil {
		return false
	}
	holder := p.ChildByFieldName("name").Utf8Text(m.src)
	idx := m.bindingWrites()
	if idx.aliased[holder] || len(idx.escapes[holder]) > 0 {
		return true
	}
	for _, t := range idx.targets {
		text := strings.Join(strings.Fields(t.Utf8Text(m.src)), "")
		if text == holder || text == holder+"."+key || strings.HasPrefix(text, holder+"[") {
			return true
		}
	}
	return false
}

// soleExportWrite reports a CommonJS module whose only reference to
// module.exports, exports, module[...] or a top-level this is one top-level
// assignment of module.exports. Any other write, a member of either at any
// depth, an alias, or either passed to a call such as Object.assign may change
// what the module exports. A write from another module is not seen.
func soleExportWrite(m *sourceModule) bool {
	sole := false
	if refs := exportReferences(m); len(refs) == 1 && refs[0].Kind() == "member_expression" {
		only := refs[0]
		if a := only.Parent(); a != nil && a.Kind() == "assignment_expression" && a.ChildByFieldName("left") != nil && a.ChildByFieldName("left").Id() == only.Id() {
			st := a.Parent()
			sole = st != nil && st.Kind() == "expression_statement" && st.Parent() != nil && st.Parent().Kind() == "program"
		}
	}
	return sole
}

// exportReferences lists where a CommonJS module mentions the object that it exports.
func exportReferences(m *sourceModule) []*sitter.Node {
	if m.exportRefsKnown {
		return m.exportRefs
	}
	m.exportRefsKnown = true
	// ownThis marks code inside a function with its own this; at the top level,
	// and in arrow functions there, this is the module's exports object.
	var visit func(n *sitter.Node, ownThis bool)
	visit = func(n *sitter.Node, ownThis bool) {
		switch {
		case n.Kind() == "identifier" && n.Utf8Text(m.src) == "exports",
			n.Kind() == "this" && !ownThis:
			m.exportRefs = append(m.exportRefs, n)
		case n.Kind() == "member_expression" && strings.Join(strings.Fields(n.Utf8Text(m.src)), "") == "module.exports":
			m.exportRefs = append(m.exportRefs, n)
			return
		case n.Kind() == "subscript_expression":
			if o := n.ChildByFieldName("object"); o != nil && o.Kind() == "identifier" && o.Utf8Text(m.src) == "module" {
				m.exportRefs = append(m.exportRefs, n)
			}
		}
		if isFunctionNode(n) && n.Kind() != "arrow_function" {
			ownThis = true
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			visit(n.NamedChild(i), ownThis)
		}
	}
	visit(m.tree.RootNode(), false)
	return m.exportRefs
}

// objectMember returns the value an object literal holds under key: a pair's
// value, a method or a shorthand name. A later spread or computed key may
// replace it, so either gives nil, as do a duplicate key, an accessor and a
// generator. An earlier spread or computed key is replaced by the member.
func objectMember(obj *sitter.Node, key string, src []byte) *sitter.Node {
	var found *sitter.Node
	seen := false
	for i := uint(0); i < obj.NamedChildCount(); i++ {
		p := obj.NamedChild(i)
		var name, value *sitter.Node
		switch p.Kind() {
		case "spread_element":
			if seen {
				return nil
			}
			continue
		case "pair":
			name, value = p.ChildByFieldName("key"), p.ChildByFieldName("value")
		case "method_definition":
			name, value = p.ChildByFieldName("name"), p
			for j := uint(0); j < p.ChildCount(); j++ {
				if c := p.Child(j); c != nil && !c.IsNamed() && (c.Kind() == "get" || c.Kind() == "set" || c.Kind() == "*") {
					value = nil
				}
			}
		case "shorthand_property_identifier":
			name, value = p, p
		default:
			continue
		}
		if name == nil {
			continue
		}
		if name.Kind() == "computed_property_name" {
			if seen {
				return nil
			}
			continue
		}
		if strings.Trim(name.Utf8Text(src), `"'`) != key {
			continue
		}
		if seen {
			return nil
		}
		seen, found = true, value
	}
	return found
}

// exportedMember is the resolution destructured and default-import callers
// had before moduleMember, kept unchanged: a property of the exported object
// literal (`module.exports = { endpoint }` or `export default { endpoint }`)
// resolves to an inline function, or a top-level function or const function
// the shorthand or identifier names. It applies where moduleMember refuses.
func exportedMember(target *sourceModule, key string) *sitter.Node {
	obj := target.exports["default"]
	if obj == nil || obj.Kind() != "object" {
		return nil
	}
	v := property(obj, key, target.src)
	if v == nil {
		return nil
	}
	if isFunction(v) {
		return v
	}
	if v.Kind() == "shorthand_property_identifier" || v.Kind() == "identifier" {
		if fn := target.funcs[v.Utf8Text(target.src)]; fn != nil {
			return fn
		}
	}
	return nil
}
