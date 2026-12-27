package langpy

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// declarations reads what a file binds by an import, by a definition and by an assignment to one
// name. A file can bind a name in other ways: escape, other = raw, 1, a loop, a global statement
// in a function. When such a name is also an import, a function of the file or a function of the
// language, it need not stand for that one while a handler runs. Then the name is open.
//
// The scan still reads an open name as what it knows, because that can be right: an operation, a
// request object and a followed function keep their records. But an open name protects nothing.
// Two rules say so. An entry that reads one has a limit, and none of its records is Protected
// (noteRebound). What a call of one gives has no protection (underOpenName).
//
// What the scan takes from a name without a call of it, or without a record, asks rebound
// itself: a type of a parameter, a loader, a call that ends the request, a cleaned file name.

// noteRead notes a statement that declarations takes a name of the file from.
func (m *pythonModule) noteRead(n *sitter.Node) {
	if m.read == nil {
		m.read = map[uintptr]bool{}
	}
	m.read[n.Id()] = true
}

// nameOpen reports a name that the file binds in a way that declarations did not read, and under
// which the scan finds an import, a function of the file or one of the language. The order of the
// statements does not count.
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

// rebound reports an open name on the way from a name to what it stands for. The way goes through
// the imports of the project, as in resolve, and from an object of a file to the call that makes
// it: env = Environment(autoescape=True).
func (s *pythonSet) rebound(m *pythonModule, name string) bool {
	for range maxImportSteps + 1 { // each file that resolve looks at
		root, _, _ := strings.Cut(name, ".")
		if m.nameOpen(root) {
			return true
		}
		if target, rest, ok := s.importStep(m, name); ok {
			m, name = target, rest
		} else if maker := pyField(m.vars[root], "function"); maker != nil {
			name = pyText(m, maker)
		} else {
			return false
		}
	}
	return false
}

// rebound asks the same of an expression: of the whole dotted name that it starts with.
// A name of the function itself, or of one around it, is not the one of the file.
func (f *pythonFlow) rebound(n *sitter.Node) bool {
	name := leftmostName(n)
	if name == nil {
		return false
	}
	root := pyText(f.module, name)
	if _, local := f.env[root]; local || f.imports[root].node != nil {
		return false
	}
	for name.Parent().Kind() == "attribute" {
		name = name.Parent()
	}
	return f.set.rebound(f.module, pyText(f.module, name))
}

// noteRebound keeps two gaps of the entry where the code reads an open name, and returns the one
// that names it. The other is the limit of an entry: none of its records is Protected.
func (f *pythonFlow) noteRebound(n *sitter.Node) *analysis.Gap {
	if !f.rebound(n) {
		return nil
	}
	n = leftmostName(n)
	name := pyText(f.module, n)
	gap := f.gap("python_value_unresolved", "Value definition is not resolved: "+name, n)
	limit := f.gap(analysis.ImportUncertain, "a file also gives this name a value in a way that is not read: "+name, n)
	f.keepGaps([]analysis.Gap{gap, limit})
	return &gap
}

// underOpenName takes from a value what the call of an open name would protect. The data that the
// call gets can be in the result, also when the known function drops it. Raw data stays raw. An
// answer that is no page, such as JSON, counts as one when the call has no record. own is the
// number of records before the call. A page that the call itself writes is not escaped for sure.
func (f *pythonFlow) underOpenName(v pythonValue, arguments []pythonValue, own int) pythonValue {
	for i := range arguments {
		arguments[i] = pyProtect(arguments[i], "unknown")
	}
	if v.rendered && len(f.report.Uses) == own {
		v = pythonValue{}
	}
	for i := own; i < len(f.report.Uses); i++ {
		// A record of a function that was followed has a longer path. It keeps what that function does.
		if u := &f.report.Uses[i]; u.XSS != nil && len(u.CallPath) == len(f.path) {
			u.XSS.Protection = withoutProtection(u.XSS.Protection)
			for j := range u.XSS.Paths {
				u.XSS.Paths[j].Protection = withoutProtection(u.XSS.Paths[j].Protection)
			}
		}
	}
	return markGuessed(withArguments(v, arguments), func(v pythonValue) pythonValue {
		v.deps = slices.Clone(v.deps)
		for i := range v.deps {
			v.deps[i].protection = withoutProtection(v.deps[i].protection)
		}
		if v.templateEscape == "encoded" {
			v.templateEscape = "unknown"
		}
		return v
	})
}

func withoutProtection(p string) string {
	if p == "raw" {
		return p
	}
	return "unknown"
}

// sameNameStart reports two dotted names that start with the same name: when one is what the
// scan takes it for, so is the other.
func sameNameStart(m *pythonModule, a, b *sitter.Node) bool {
	a, b = leftmostName(a), leftmostName(b)
	return a != nil && b != nil && pyText(m, a) == pyText(m, b)
}
