package langpy

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// openEnclosingNames marks in the environment of a handler, or of a function that it calls, each
// name that a function around it binds. Python decides by the text of a function which names are its own, and such a name hides
// the one of the file, whatever a call hands over. So the name is taken before anything else is
// read, and only what a followed call hands over makes its value known (pythonRoute.closures).
//
// The function is walked once, and with it each expression that alone sets such a name (made).
func (f *pythonFlow) openEnclosingNames(fn *sitter.Node) {
	around := scopeAround(fn)
	for around != nil && around.Kind() == "class_definition" {
		around = scopeAround(around)
	}
	if around == nil {
		return
	}
	m, seen := f.module, map[string]bool{}
	var open func(*sitter.Node)
	open = func(n *sitter.Node) {
		pyWalk(n, func(n *sitter.Node) {
			if n.Kind() != "identifier" || seen[pyText(m, n)] {
				return
			}
			name := pyText(m, n)
			seen[name] = true
			if _, known := f.env[name]; known {
				return // a function defined in the handler takes along what the handler has
			}
			bound := m.enclosingBindings(fn, name)
			if len(bound) == 0 {
				return
			}
			v := pythonValue{unknown: true, taken: true}
			if imp, ok := m.importedBy(bound, name); ok {
				if imp.sameAs(m.imports[name]) && m.vars[name] == nil && m.funcs[name] == nil {
					return // the function repeats the import of the file
				}
				f.imports[name] = imp
			} else if len(bound) == 1 && bound[0].Kind() == "assignment" && bound[0].ChildByFieldName("left").Kind() == "identifier" {
				v.made = bound[0].ChildByFieldName("right")
			}
			f.env[name] = v
			if v.made != nil {
				open(v.made)
			}
		})
	}
	open(fn)
}

// open reports a name of a function around the handler whose value no followed call gave.
func (v pythonValue) open() bool { return v.taken && v.unknown }

// taken reports a name of a function around the handler, also one whose value is known.
func (f *pythonFlow) taken(name string) bool { return f.env[strings.TrimSpace(name)].taken }

// madeByPackage reports a name that the function around sets once, to what a call of an installed
// package returns: app = Flask(__name__).
func (f *pythonFlow) madeByPackage(name string) bool {
	made := f.env[name].made
	return made != nil && made.Kind() == "call" && f.installed(made.ChildByFieldName("function")) != ""
}

// noteOpen keeps a gap of the entry where the code reads an open name: what it stands for is not
// known, so a call of it, a part of it or a call that gets it can do what no record shows. A name
// with an object of a package is read like one of the file, which has no such gap either.
// n is the name, or the expression that a call runs: thing in thing['a']().
func (f *pythonFlow) noteOpen(n *sitter.Node) {
	n = unwrapped(n)
	for n != nil && (n.Kind() == "attribute" || n.Kind() == "subscript") {
		field := "object"
		if n.Kind() == "subscript" {
			field = "value"
		}
		n = unwrapped(n.ChildByFieldName(field))
	}
	if n == nil {
		return
	}
	if name := pyText(f.module, n); n.Kind() == "identifier" && f.env[name].open() && !f.importedAround(name) && !f.madeByPackage(name) {
		f.keepGaps([]analysis.Gap{f.gap("python_value_unresolved", "Value definition is not resolved: "+name, n)})
	}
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

// enclosingBindings returns what binds a name in the nearest function around fn that has it.
// It is empty for a name of the file: no function around binds it, or a global statement of
// fn or of a function around says so. A class around is no scope of its methods.
func (m *pythonModule) enclosingBindings(fn *sitter.Node, name string) []*sitter.Node {
	for p := fn; p != nil; p = scopeAround(p) {
		if p.Kind() == "class_definition" {
			continue
		}
		bound, global := m.boundIn(p, name)
		if global {
			return nil
		}
		if p.Id() != fn.Id() && len(bound) > 0 {
			return bound
		}
	}
	return nil
}

// boundIn returns what binds a name in a function, and whether a global statement of the
// function gives the name to the file. It reads bindingsIn, for which a use that is not known
// to only read the name binds it, so a form that is missed there leaves the name open.
func (m *pythonModule) boundIn(fn *sitter.Node, name string) (bound []*sitter.Node, global bool) {
	for _, at := range m.bindingsIn(fn, name) {
		switch kind := at.Kind(); {
		case kind == "global_statement":
			global = global || sameNode(scopeAround(at), fn)
		case kind != "nonlocal_statement" && !inComprehension(at):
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
