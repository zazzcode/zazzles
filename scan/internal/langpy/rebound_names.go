package langpy

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// declarations reads what a file binds by an import, by a definition and by an assignment to one
// name. A file can bind a name in other ways: escape, other = raw, 1, a loop, a global statement
// in a function. When such a name is also an import, a function of the file or a function of the
// language, it need not stand for that one while a handler runs. Then the name is open: resolve
// gives nothing for it, and noteOpen keeps a gap where the code reads it.

// noteRead notes a statement that declarations takes a name of the file from.
func (m *pythonModule) noteRead(n *sitter.Node) {
	if m.read == nil {
		m.read = map[uintptr]bool{}
	}
	m.read[n.Id()] = true
}

// nameOpen reports a name that the file binds in a way that declarations did not read, and under
// which the scan would find an import, a function of the file or one of the language. The order of
// the statements does not count.
func (m *pythonModule) nameOpen(name string) bool {
	if m.imports[name].node == nil && m.funcs[name] == nil && (m.vars[name] != nil || !pyBuiltinNames[name] && !pyCodeBuiltins[name]) {
		return false
	}
	open, known := m.opened[name]
	if !known {
		open = m.boundUnread(name)
		if m.opened == nil {
			m.opened = map[string]bool{}
		}
		m.opened[name] = open
	}
	return open
}

// boundUnread asks the index of bindings what binds the name. So there is no list of statements
// here: one that the index does not know as a plain read counts.
func (m *pythonModule) boundUnread(name string) bool {
	found := m.bindingsByScope(name)
	reads := func(at *sitter.Node) bool {
		return m.read[at.Id()] || inComprehension(at) || notOwn[at.Kind()] && !isImport(at)
	}
	if slices.ContainsFunc(found.in[0], func(at *sitter.Node) bool { return !reads(at) }) {
		return true
	}
	return slices.ContainsFunc(found.anywhere, func(at *sitter.Node) bool {
		scope := scopeAround(at)
		if at.Kind() != "global_statement" || scope == nil {
			return false
		}
		// A function can say global and only read the name, or repeat the import of the file.
		bound := slices.DeleteFunc(slices.Clone(found.in[scope.Id()]), reads)
		imp, imported := m.importedBy(bound, name)
		return len(bound) > 0 && !(imported && imp.sameAs(m.imports[name]))
	})
}

func isImport(n *sitter.Node) bool {
	return n.Kind() == "import_statement" || n.Kind() == "import_from_statement"
}
