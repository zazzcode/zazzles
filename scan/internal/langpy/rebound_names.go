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
// (limitOpenNames). What a call of one gives has no protection (underOpenName).
//
// Two other places ask whether a name is open. Under an open loader that is safe there would be no
// record (deserializationYAML), and a function that is summed up is not entered (buildSummary).

// noteRead notes a definition or an assignment that declarations takes a name of the file from.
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
// here: one that the index does not know as a plain read counts. declarations reads each import of
// the file, but none of a function.
func (m *pythonModule) boundUnread(name string) bool {
	found := m.bindingsByScope(name)
	reads := func(at *sitter.Node) bool {
		return m.read[at.Id()] || inComprehension(at) || notOwn[at.Kind()] && (!isImport(at) || scopeAround(at) == nil)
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

// openPlace is a name, or a dotted name, that a function of a file has. fn can also be wholeFile or
// anyScope.
type openPlace struct {
	pythonPlace
	fn uintptr
}

const (
	wholeFile uintptr = 0           // the name of the file
	anyScope          = ^uintptr(0) // the name wherever it is bound, without a look at the scopes
)

// openAt reports a name, or a dotted name, that is open where the code reads it, or that leads to
// an open one.
func (s *pythonSet) openAt(m *pythonModule, n *sitter.Node, name string) bool {
	return s.keep(func(seen map[openPlace]bool) bool { return s.readsOpen(m, n, name, seen) })
}

// keep answers one question. leads keeps the answer of each place on the way, so that a long way
// is walked once. Only a search that found nothing knows that none of its places leads there.
func (s *pythonSet) keep(search func(seen map[openPlace]bool) bool) bool {
	if s.leads == nil {
		s.leads = map[openPlace]bool{}
	}
	seen := map[openPlace]bool{}
	if search(seen) {
		return true
	}
	for at := range seen {
		s.leads[at] = false
	}
	return false
}

// readsOpen finds whose name it is. Python decides that by the text: a name of a function is not
// the one of the file. The search for the functions around a place is slow in a deep expression.
// Nearly every name leads to no open one in any scope, and needs none.
func (s *pythonSet) readsOpen(m *pythonModule, n *sitter.Node, name string, seen map[openPlace]bool) bool {
	at := pythonPlace{m, name}
	if !s.keep(func(seen map[openPlace]bool) bool { return s.leadsToOpen(openPlace{at, anyScope}, seen) }) {
		return false
	}
	root, _, _ := strings.Cut(name, ".")
	for fn := readIn(n); fn != nil; fn = readIn(fn) {
		bound, global := m.boundIn(fn, root)
		if global {
			break
		}
		if s.leadsToOpen(openPlace{at, fn.Id()}, seen) {
			return true
		}
		if slices.ContainsFunc(bound, settles) {
			return false
		}
	}
	return s.leadsToOpen(openPlace{at, wholeFile}, seen)
}

// leadsToOpen reports an open name on the way from a name to what it stands for. It follows each
// import of the name and each assignment to the name alone, because any of them can be the one that
// a handler sees: the last statement of a file need not be. It follows no other binding.
func (s *pythonSet) leadsToOpen(at openPlace, seen map[openPlace]bool) bool {
	if open, known := s.leads[at]; known || seen[at] {
		return open
	}
	seen[at] = true
	root, _, _ := strings.Cut(at.name, ".")
	var bound []*sitter.Node
	switch at.fn {
	case anyScope:
		for _, in := range at.module.bindingsByScope(root).in {
			bound = append(bound, in...)
		}
	case wholeFile:
		bound = slices.DeleteFunc(at.module.bindingsIn(nil, root), func(b *sitter.Node) bool { return b.Kind() == "nonlocal_statement" })
	default:
		bound = at.module.bindingsByScope(root).functions[at.fn].bound
	}
	open := (at.fn == anyScope || at.fn == wholeFile) && at.module.nameOpen(root) ||
		slices.ContainsFunc(bound, func(b *sitter.Node) bool { return s.bindsOpen(at, b, seen) })
	if open {
		s.leads[at] = true
	}
	return open
}

// bindsOpen asks it of one binding. An import leads to the file that it names. An assignment leads
// to each name that it reads: env = Environment(autoescape=True, loader=FileSystemLoader(folder)).
// A global or nonlocal statement leads to what its function does with the name.
func (s *pythonSet) bindsOpen(at openPlace, b *sitter.Node, seen map[openPlace]bool) bool {
	m := at.module
	root, rest, _ := strings.Cut(at.name, ".")
	switch b.Kind() {
	case "global_statement", "nonlocal_statement":
		fn := scopeAround(b)
		if fn == nil {
			return false
		}
		bound, _ := m.boundIn(fn, root)
		return slices.ContainsFunc(bound, func(b *sitter.Node) bool { return s.bindsOpen(at, b, seen) })
	case "assignment":
		open := false
		if !declaresOnly(b) {
			readNames(m, b.ChildByFieldName("right"), func(n *sitter.Node, name string) {
				if at.fn == anyScope {
					open = open || s.leadsToOpen(openPlace{pythonPlace{m, name}, anyScope}, seen)
				} else {
					open = open || s.readsOpen(m, n, name, seen)
				}
			})
		}
		return open
	}
	imp, _ := m.importedBy([]*sitter.Node{b}, root) // what is no import leads to no file
	to, ok := s.importedPlace(m, imp, rest)
	in := wholeFile
	if at.fn == anyScope {
		in = anyScope
	}
	return ok && s.leadsToOpen(openPlace{to, in}, seen)
}

// settles reports a statement that makes a name one of its function for sure. The index of
// bindings also has forms that need not, such as except name. Then the name of the file counts.
func settles(at *sitter.Node) bool {
	return isImport(at) || at.Kind() == "function_definition" || at.Kind() == "class_definition" ||
		pyBindingForms.Inner(at.Kind(), "name") || pyBindingForms.Inner(at.Kind(), "left")
}

// readIn returns the function or lambda in whose body a node stands. The marks of a function, the
// default values and the types of its parameters are read outside of it.
func readIn(n *sitter.Node) *sitter.Node {
	for p := n.Parent(); p != nil; n, p = p, p.Parent() {
		if (p.Kind() == "function_definition" || p.Kind() == "lambda") && sameNode(p.ChildByFieldName("body"), n) {
			return p
		}
	}
	return nil
}

// readNames visits each name that a part of the code reads, with the dotted name that starts
// there. It leaves out a name that the code gives to something. One that it does not leave out can
// only add a limit.
func readNames(m *pythonModule, n *sitter.Node, visit func(n *sitter.Node, name string)) {
	switch n.Kind() {
	case "identifier":
		visit(n, pyText(m, n))
		return
	case "attribute":
		start := n
		for start.Kind() == "attribute" {
			start = start.ChildByFieldName("object")
		}
		if start.Kind() == "identifier" {
			visit(start, pyText(m, n))
		} else {
			readNames(m, start, visit)
		}
		return
	case "dotted_name":
		return // of an import or a pattern
	}
	given := n.ChildByFieldName("name")
	parameters := pyBindingForms.Inner(n.Kind(), "")
	for i := uint(0); i < n.NamedChildCount(); i++ {
		c := n.NamedChild(i)
		if given != nil && c.Id() == given.Id() || parameters && c.Kind() == "identifier" {
			continue
		}
		readNames(m, c, visit)
	}
}

// limitOpenNames gives the entry two gaps for each open name that the text of a function reads: one
// names it, and the other is the limit of an entry, so none of its records is Protected. This does
// not depend on what the scan evaluates of the function. The text counts with the marks of the
// function, its parameters and the functions in it, and it is read once.
func (f *pythonFlow) limitOpenNames(fn *sitter.Node) {
	m := f.module
	gaps, known := m.openText[fn.Id()]
	if !known {
		text := fn
		if p := fn.Parent(); p != nil && p.Kind() == "decorated_definition" {
			text = p
		}
		noted := map[string]bool{}
		readNames(m, text, func(n *sitter.Node, name string) {
			root := pyText(m, n)
			if noted[root] || !f.set.openAt(m, n, name) {
				return
			}
			noted[root] = true
			gaps = append(gaps, f.unresolvedName(n),
				f.gap(analysis.ImportUncertain, "a file also gives this name a value in a way that is not read: "+root, n))
		})
		if m.openText == nil {
			m.openText = map[uintptr][]analysis.Gap{}
		}
		m.openText[fn.Id()] = gaps
	}
	if len(gaps) > 0 {
		f.keepGaps(gaps)
	}
}

func (f *pythonFlow) unresolvedName(n *sitter.Node) analysis.Gap {
	return f.gap("python_value_unresolved", "Value definition is not resolved: "+pyText(f.module, n), n)
}

// rebound reports an expression that starts with an open name.
func (f *pythonFlow) rebound(n *sitter.Node) bool {
	start := leftmostName(n)
	if start == nil {
		return false
	}
	whole := start
	for whole.Parent().Kind() == "attribute" {
		whole = whole.Parent()
	}
	return f.set.openAt(f.module, start, pyText(f.module, whole))
}

// underOpenName takes from the result of a call what an open name would protect. The data that the
// call gets can be in the result, also when the known function drops it. Raw data stays raw. An
// answer that is no page, such as JSON, counts as one when the call has no record. own is the
// number of records before the call. A page that the call itself writes is not escaped for sure.
func (f *pythonFlow) underOpenName(fn *sitter.Node, v pythonValue, arguments []pythonValue, own int) pythonValue {
	page := v.rendered && len(f.report.Uses) == own
	if page {
		v = pythonValue{}
	}
	for i := range arguments {
		if page {
			arguments[i] = withoutNumbers(arguments[i])
		}
		arguments[i] = pyProtect(arguments[i], "unknown")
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
	gap := f.unresolvedName(leftmostName(fn))
	v.unnamed = &gap // a template that comes from the call is not known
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
