package langpy

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// openEnclosingNames marks in the environment of a handler, or of a function that it calls, each
// name that a function around it binds. Python decides by the text of a function which names are
// its own, and such a name hides the one of the file, whatever a call hands over. So the name is
// taken before anything else is read, and only what a followed call hands over makes its value
// known (pythonRoute.closures).
//
// The function is walked once. Of the expression that alone sets such a name (made) only the name
// that it starts with is looked up, because that shows what kind of object it makes.
func (f *pythonFlow) openEnclosingNames(fn *sitter.Node) {
	around := scopeAround(fn)
	for around != nil && around.Kind() == "class_definition" {
		around = scopeAround(around)
	}
	if around == nil {
		return
	}
	seen := map[string]bool{}
	pyWalk(fn, func(n *sitter.Node) {
		if n.Kind() == "identifier" {
			f.openName(fn, n, seen, 0)
		}
	})
}

// openName takes one name. The kind of an object is read through at most four names
// (packageLogger), so no more are looked up.
func (f *pythonFlow) openName(fn, n *sitter.Node, seen map[string]bool, depth int) {
	m := f.module
	name := pyText(m, n)
	if seen[name] || depth > 5 {
		return
	}
	seen[name] = true
	if _, known := f.env[name]; known {
		return // a function defined in the handler takes along what the handler has
	}
	scope, bound := m.enclosingBindings(fn, name)
	if len(bound) == 0 {
		return
	}
	handler := f.route.fn
	v := pythonValue{unknown: true, taken: true, inner: m != f.route.module || handler.StartByte() < scope.StartByte() || handler.EndByte() > scope.EndByte() || sameNode(handler, scope)}
	if imp, ok := m.importedBy(bound, name); ok {
		if imp.sameAs(m.imports[name]) && m.vars[name] == nil && m.funcs[name] == nil {
			return // the function repeats the import of the file
		}
		f.imports[name] = imp
	} else if at := bound[0]; len(bound) == 1 {
		switch at.Kind() {
		case "function_definition":
			v.made = at
		case "assignment":
			if at.ChildByFieldName("left").Kind() == "identifier" {
				v.made = at.ChildByFieldName("right")
			}
		}
	}
	f.env[name] = v
	if start := leftmostName(v.made); start != nil {
		f.openName(fn, start, seen, depth+1)
	}
}

// leftmostName returns the name that an expression starts with: thing in thing['a']().go.
func leftmostName(n *sitter.Node) *sitter.Node {
	for n != nil {
		switch n.Kind() {
		case "identifier":
			return n
		case "call":
			n = n.ChildByFieldName("function")
		case "attribute":
			n = n.ChildByFieldName("object")
		case "subscript":
			n = n.ChildByFieldName("value")
		case "parenthesized_expression":
			n = n.NamedChild(0)
		default:
			return nil
		}
	}
	return nil
}

// open reports a name of a function around whose value no followed call gave.
func (v pythonValue) open() bool { return v.taken && v.unknown }

// madeByPackage reports a name that the function around sets once, to what a call of an installed
// package returns: app = Flask(__name__).
func (f *pythonFlow) madeByPackage(name string) bool {
	made := f.env[name].made
	return made != nil && made.Kind() == "call" && f.installed(made.ChildByFieldName("function")) != ""
}

// hidesKnown reports that the scan reads something under a name where no function binds it: an
// import, a function or a variable of the file, or a function of the language.
func (f *pythonFlow) hidesKnown(name string) bool {
	m := f.module
	return m.imports[name].node != nil || m.funcs[name] != nil || m.vars[name] != nil || pyBuiltinNames[name] || pyCodeBuiltins[name]
}

// noteOpen keeps a gap of the entry where the code reads an open name, and returns it: what the
// name stands for is not known, so a call that names it, a part of it or a call that gets it can
// do what no record shows. There is none for a function that the handler defines. There is none for
// an import, an object of a package or a name of the handler itself either, when it hides nothing
// that is known. n is the name, or the expression that a call runs.
func (f *pythonFlow) noteOpen(n *sitter.Node) *analysis.Gap {
	if n = leftmostName(n); n == nil {
		return nil
	}
	name := pyText(f.module, n)
	v := f.env[name]
	switch {
	case !v.open(), v.inner && v.made != nil && v.made.Kind() == "function_definition",
		(v.inner || f.importedAround(name) || f.madeByPackage(name)) && !f.hidesKnown(name):
		return nil
	}
	gap := f.gap("python_value_unresolved", "Value definition is not resolved: "+name, n)
	f.keepGaps([]analysis.Gap{gap})
	return &gap
}

// importedAround reports an open name that the function around, or the handler itself, imports.
func (f *pythonFlow) importedAround(name string) bool {
	return f.env[name].open() && f.imports[name].node != nil
}

// makers returns the expressions that show what kind of object a name stands for: the one that
// alone sets it in the function around, and the one of the file. For an open name both are asked,
// because the kind (a logger, an application) only adds records; it never makes a value known.
func (f *pythonFlow) makers(name string) []*sitter.Node {
	var out []*sitter.Node
	for _, n := range []*sitter.Node{f.env[name].made, f.module.vars[name]} {
		if n != nil {
			out = append(out, n)
		}
	}
	return out
}

// enclosingBindings returns the nearest function around fn that has a name, and what binds it
// there. There is none for a name of the file: no function around binds it, or a global statement
// of fn or of a function around says so. A class around is no scope of its methods.
func (m *pythonModule) enclosingBindings(fn *sitter.Node, name string) (*sitter.Node, []*sitter.Node) {
	for p := fn; p != nil; p = scopeAround(p) {
		if p.Kind() == "class_definition" {
			continue
		}
		bound, global := m.boundIn(p, name)
		if global {
			return nil, nil
		}
		if p.Id() != fn.Id() && len(bound) > 0 {
			return p, bound
		}
	}
	return nil, nil
}

// boundIn returns what binds a name in a function, and whether a global statement of the
// function gives the name to the file. It reads bindingsIn, for which a use that is not known
// to only read the name binds it. A nonlocal statement of a function inside, which Python allows
// only when a function around has the name, and a type without a value count too.
func (m *pythonModule) boundIn(fn *sitter.Node, name string) (bound []*sitter.Node, global bool) {
	for _, at := range m.bindingsIn(fn, name) {
		switch kind := at.Kind(); {
		case kind == "global_statement":
			global = global || sameNode(scopeAround(at), fn)
		case kind == "nonlocal_statement":
			around := scopeAround(at)
			if around != nil {
				around = scopeAround(around)
			}
			for around != nil && around.Kind() == "class_definition" {
				around = scopeAround(around)
			}
			if sameNode(around, fn) {
				bound = append(bound, at)
			}
		case !inComprehension(at):
			bound = append(bound, at)
		}
	}
	if len(bound) > 0 {
		return bound, global
	}
	for _, at := range (pyLine{f: &pythonFlow{module: m}}).bindings().Declared(name) {
		if sameNode(scopeAround(at), fn) {
			bound = append(bound, at)
		}
	}
	return bound, global
}

// inComprehension reports a place in a comprehension, which has a scope of its own: of all that
// stands there, only := binds a name of the function around.
func inComprehension(at *sitter.Node) bool {
	if at.Kind() == "named_expression" {
		return false
	}
	for n := at; n != nil && n.Kind() != "block"; n = n.Parent() {
		switch n.Kind() {
		case "list_comprehension", "set_comprehension", "dictionary_comprehension", "generator_expression":
			return true
		}
	}
	return false
}

// importedBy returns the import that a name stands for when each of its bindings is an import
// of the same thing.
func (m *pythonModule) importedBy(bound []*sitter.Node, name string) (pythonImport, bool) {
	var out pythonImport
	for i, at := range bound {
		only := *m
		only.imports = map[string]pythonImport{}
		if at.Kind() == "import_statement" || at.Kind() == "import_from_statement" {
			only.declarations(at, false)
		}
		imp, ok := only.imports[name]
		if !ok || i > 0 && !imp.sameAs(out) {
			return pythonImport{}, false
		}
		out = imp
	}
	return out, true
}

func (i pythonImport) sameAs(o pythonImport) bool {
	return o.node != nil && i.module == o.module && i.name == o.name
}

// closeBoundNames drops from the environment of a followed function what the file or a function
// around has under a name that the function binds itself: until the function sets such a name
// it has no value, and a statement that is not read never sets it.
func (f *pythonStatic) closeBoundNames(fn *sitter.Node) {
	for name := range f.env {
		if bound, global := f.module.boundIn(fn, name); len(bound) > 0 && !global {
			f.env[name] = staticUnknown()
		}
	}
}

type captureName struct {
	scope uintptr
	name  string
}

// reboundAfter reports a possible later binding of the same name. An earlier
// assignment cannot spoil a final direct write. Index the last possible write
// once per scope and name, even in a factory called many times.
func (m *pythonModule) reboundAfter(n *sitter.Node, name string) bool {
	scope := scopeAround(n)
	key := captureName{name: name}
	if scope != nil {
		key.scope = scope.Id()
	}
	last, ok := m.lastWrite[key]
	if !ok {
		if m.lastWrite == nil {
			m.lastWrite = map[captureName]uint{}
		}
		last = m.lastPossibleWrite(scope, name)
		m.lastWrite[key] = last
	}
	return last > n.StartByte()
}

func (m *pythonModule) lastPossibleWrite(scope *sitter.Node, name string) uint {
	var writes []*sitter.Node
	end := m.tree.RootNode().EndByte()
	if scope == nil {
		if m.bindingIndex().dynamic {
			return end
		}
		writes = m.bindingsIn(nil, name)
	} else {
		var global bool
		writes, global = m.boundIn(scope, name)
		if global {
			return end
		}
	}
	var last uint
	for _, at := range writes {
		// Another function can run later wherever its definition stands.
		if at.Kind() == "global_statement" || at.Kind() == "nonlocal_statement" {
			return end
		}
		last = max(last, at.StartByte())
	}
	return last
}
