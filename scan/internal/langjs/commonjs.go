package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// loadCall reads the two calls that load a module by name, require('path') and
// import('path'). loader is "require" or "import", and "" for another call. ok says that
// the call has one argument and that it is a literal; a comment is no argument. The callee
// is the plain name: (require as any)('path') and new require('path') are other calls here.
// Whether the file binds require itself is a question of the caller.
func loadCall(call *sitter.Node, src []byte) (loader, path string, ok bool) {
	fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
	if fn == nil || fn.Kind() != "import" && (fn.Kind() != "identifier" || fn.Utf8Text(src) != analysispacks.JSRequire) {
		return "", "", false
	}
	loader = fn.Utf8Text(src)
	if args == nil {
		return loader, "", false
	}
	if given := namedChildren(args); len(given) == 1 {
		path, ok = stringLiteral(given[0], src)
	}
	return loader, path, ok
}

// assignmentOf gives both sides of a statement that is one assignment, as an export of
// CommonJS is. A comment is no part of it.
func assignmentOf(statement *sitter.Node) (left, right *sitter.Node) {
	if statement.Kind() != "expression_statement" {
		return nil, nil
	}
	parts := namedChildren(statement)
	if len(parts) != 1 || parts[0].Kind() != "assignment_expression" {
		return nil, nil
	}
	return parts[0].ChildByFieldName("left"), parts[0].ChildByFieldName("right")
}

// requireBinding recognizes only the unshadowed CommonJS loader with a literal
// module argument. No source is executed to discover imports or exports.
func requireBinding(m *sourceModule, n *sitter.Node) (string, string, bool) {
	member := "*"
	if n != nil && n.Kind() == "member_expression" {
		p := n.ChildByFieldName("property")
		if p == nil {
			return "", "", false
		}
		member = p.Utf8Text(m.src)
		n = n.ChildByFieldName("object")
	}
	if n == nil || n.Kind() != "call_expression" || topLevelBinding(m, analysispacks.JSRequire) {
		return "", "", false
	}
	loader, path, ok := loadCall(n, m.src)
	if loader != analysispacks.JSRequire || !ok {
		return "", "", false
	}
	return path, member, true
}

func (m *sourceModule) readRequire(name string, v, declaration *sitter.Node) {
	path, member, ok := requireBinding(m, v)
	if !ok || bindingReassigned(m, name) {
		return
	}
	m.imports[name] = importBinding{path, member, declaration}
	if path == "express" && (member == "*" || member == "Router") {
		m.express[name] = true
	}
}

// readRequireDestructuring records `const { createLogger, Sequelize: S } = require('mod')`
// into imports the same way ESM named imports do. Specialized child_process/fs maps stay
// on readCommandDestructuring / readFSDestructuring.
func (m *sourceModule) readRequireDestructuring(pattern, v, declaration *sitter.Node) {
	path, member, ok := requireBinding(m, v)
	if !ok || member != "*" {
		return
	}
	for i := uint(0); i < pattern.NamedChildCount(); i++ {
		c := pattern.NamedChild(i)
		local, name := "", ""
		switch c.Kind() {
		case "shorthand_property_identifier_pattern":
			local = c.Utf8Text(m.src)
			name = local
		case "pair_pattern":
			key, value := c.ChildByFieldName("key"), c.ChildByFieldName("value")
			if key != nil && value != nil && value.Kind() == "identifier" {
				local, name = value.Utf8Text(m.src), key.Utf8Text(m.src)
			}
		}
		if local != "" && !bindingReassigned(m, local) {
			m.imports[local] = importBinding{path, name, declaration}
		}
	}
}

func (m *sourceModule) readCommonJSExport(n *sitter.Node) {
	left, right := assignmentOf(n)
	if left == nil || right == nil {
		return
	}
	name := left.Utf8Text(m.src)
	key := ""
	switch {
	case strings.HasPrefix(name, "exports.") && !topLevelBinding(m, "exports"):
		key = strings.TrimPrefix(name, "exports.")
	case strings.HasPrefix(name, "module.exports.") && !topLevelBinding(m, "module"):
		key = strings.TrimPrefix(name, "module.exports.")
	case name == "module.exports" && !topLevelBinding(m, "module"):
		key = "default"
	}
	if key == "" {
		return
	}
	delete(m.exports, key)
	if key == "default" {
		m.exports = map[string]*sitter.Node{}
		m.requireExport, m.exportHolder = "", nil
		// module.exports = require('./x') exposes that module's exports.
		if path, member, ok := requireBinding(m, right); ok && member == "*" {
			m.requireExport = path
		}
	}
	if isFunction(right) || right.Kind() == "object" {
		m.exports[key] = right
	} else if right.Kind() == "identifier" {
		// module.exports = store, where store is a top-level object literal. Only
		// the shared module lookup reads it; the exports table stays as before.
		if v := topVariable(m, right.Utf8Text(m.src)); key == "default" && v != nil && v.Kind() == "object" && !bindingReassigned(m, right.Utf8Text(m.src)) {
			m.exportHolder = v
		}
		root := m.tree.RootNode()
		for i := uint(0); i < root.NamedChildCount(); i++ {
			candidate := root.NamedChild(i)
			id := candidate.ChildByFieldName("name")
			if candidate.Kind() == "function_declaration" && id != nil && id.Utf8Text(m.src) == right.Utf8Text(m.src) {
				m.exports[key] = candidate
			}
		}
	}
}

func topLevelBinding(m *sourceModule, name string) bool {
	if _, ok := m.imports[name]; ok {
		return true
	}
	return topVariable(m, name) != nil || m.topLevel().functions[name]
}

func bindingReassigned(m *sourceModule, name string) bool {
	return m.bindingWrites().assigned[name]
}

// readDefaultDestructuring records `const { endpoint } = http` where `http` is a
// default import (ESM interop with a CommonJS `module.exports = { ... }`). The
// binding resolves only through that module's exported object, never through a
// same-named ESM export.
func (m *sourceModule) readDefaultDestructuring(pattern, v, declaration *sitter.Node) {
	if v.Kind() != "identifier" {
		return
	}
	imp, ok := m.imports[v.Utf8Text(m.src)]
	if !ok || imp.name != "default" || bindingReassigned(m, v.Utf8Text(m.src)) {
		return
	}
	for i := uint(0); i < pattern.NamedChildCount(); i++ {
		c := pattern.NamedChild(i)
		local, name := "", ""
		switch c.Kind() {
		case "shorthand_property_identifier_pattern":
			local = c.Utf8Text(m.src)
			name = local
		case "pair_pattern":
			key, value := c.ChildByFieldName("key"), c.ChildByFieldName("value")
			if key != nil && value != nil && value.Kind() == "identifier" {
				local, name = value.Utf8Text(m.src), key.Utf8Text(m.src)
			}
		}
		if local != "" && !bindingReassigned(m, local) {
			m.imports[local] = importBinding{imp.module, "default." + name, declaration}
		}
	}
}
