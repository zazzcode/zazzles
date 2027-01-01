package langpy

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (s *pythonSet) readUnreadCalls(out *analysis.AnalysisReport) {
	parse.ReadUnreadCalls(out, parse.UnreadCallForms{
		Root: func(file string) *sitter.Node {
			if m := s.modules[file]; m != nil {
				return m.tree.RootNode()
			}
			return nil
		},
		Await: "await",
		Later: map[string]bool{"lambda": true, "block": true, "generator_expression": true},
		Definition: func(file string, call *sitter.Node) *analysis.Evidence {
			m, definitions := s.calledDefinition(s.modules[file], call)
			if m == nil {
				return nil
			}
			return parse.DefinitionEvidence(m.file, m.hash, m.src, definitions...)
		},
	})
}

// calledDefinition returns the function that a call runs, or for a method of the object's own
// class the class and then the method, which stands for it when the class is too long to show.
// It resolves only names with one binding, so a name that a parameter, a second assignment or
// an import * can change gives nothing (analysis.UnreadCall).
func (s *pythonSet) calledDefinition(m *pythonModule, call *sitter.Node) (*pythonModule, []*sitter.Node) {
	fn := unwrapped(call.ChildByFieldName("function"))
	if d, ok := s.boundTo(m, fn, true); ok && d.node.Kind() == "function_definition" && s.runsAsWritten(d) {
		return d.module, []*sitter.Node{d.node}
	}
	if fn == nil || fn.Kind() != "attribute" {
		return nil, nil
	}
	object, name := pythonDefinition{m, unwrapped(fn.ChildByFieldName("object"))}, pyText(m, fn.ChildByFieldName("attribute"))
	if object.node.Kind() != "call" {
		var ok bool
		if object, ok = s.boundTo(m, object.node, true); !ok || object.node.Kind() != "call" {
			return nil, nil
		}
	}
	class, ok := s.boundTo(object.module, unwrapped(object.node.ChildByFieldName("function")), true)
	if !ok || class.node.Kind() != "class_definition" || !s.runsAsWritten(class) || m.bindingIndex().attributes[name] || class.module.bindingIndex().attributes[name] {
		return nil, nil
	}
	methods := class.module.bindingsIn(class.node, name)
	if len(methods) != 1 || methods[0].Kind() != "function_definition" || !s.runsAsWritten(pythonDefinition{class.module, methods[0]}) {
		return nil, nil
	}
	method := methods[0]
	if p := method.Parent(); p.Kind() == "decorated_definition" {
		method = p
	}
	return class.module, []*sitter.Node{class.node, method}
}

// boundTo returns what the only binding of a name stands for: a function, a class, the value of
// an assignment, or a module, as the root of its tree. A dotted name is a name of a module.
// unchanged: a file on the way that can change the name while the program runs gives nothing.
func (s *pythonSet) boundTo(m *pythonModule, n *sitter.Node, unchanged bool) (pythonDefinition, bool) {
	switch {
	case n == nil:
	case n.Kind() == "identifier":
		return s.boundBy(m, pyText(m, n), m.bindingsOf(n), 0, unchanged)
	case n.Kind() == "attribute":
		name := pyText(m, n.ChildByFieldName("attribute"))
		if d, ok := s.boundTo(m, n.ChildByFieldName("object"), unchanged); ok && d.node.Kind() == "module" && !(unchanged && m.bindingIndex().attributes[name]) {
			return s.memberOf(d.module, name, 0, unchanged)
		}
	}
	return pythonDefinition{}, false
}

// bindingsOf returns the statements that bind the name of an identifier where it stands.
func (m *pythonModule) bindingsOf(n *sitter.Node) []*sitter.Node {
	name := pyText(m, n)
	for scope := scopeAround(n); ; scope = scopeAround(scope) {
		if scope != nil && scope.Kind() == "class_definition" {
			continue // the names of a class are not seen in its functions
		}
		if bindings := m.bindingsIn(scope, name); len(bindings) > 0 || scope == nil {
			return bindings
		}
	}
}

func (s *pythonSet) memberOf(m *pythonModule, name string, depth int, unchanged bool) (pythonDefinition, bool) {
	return s.boundBy(m, name, m.bindingsIn(nil, name), depth, unchanged)
}

// boundBy follows the binding of a name. With unchanged, a module that sets names or attributes by their text,
// as with setattr or globals(), can replace any of them, so it gives nothing.
func (s *pythonSet) boundBy(m *pythonModule, name string, bindings []*sitter.Node, depth int, unchanged bool) (pythonDefinition, bool) {
	if len(bindings) != 1 || depth > 8 || unchanged && m.bindingIndex().dynamic {
		return pythonDefinition{}, false
	}
	switch at := bindings[0]; at.Kind() {
	case "function_definition", "class_definition":
		return pythonDefinition{m, at}, true
	case "assignment":
		if left, right := at.ChildByFieldName("left"), unwrapped(at.ChildByFieldName("right")); left.Kind() == "identifier" && right != nil {
			return pythonDefinition{m, right}, true
		}
	case "import_statement", "import_from_statement":
		// The statement itself: the module lists only the last import of a name, and none of a function.
		only := *m
		only.imports = map[string]pythonImport{}
		only.declarations(at, false)
		imp, ok := only.imports[name]
		if !ok {
			return pythonDefinition{}, false
		}
		load := func(module string) *pythonModule {
			if from := s.importModule(m, module); from != nil && !from.tree.RootNode().HasError() {
				return from
			}
			return nil
		}
		from := load(imp.module)
		if imp.name == "" {
			return moduleDefinition(from)
		}
		// from lib import b is a name of lib or the file lib/b.py; with both it is not certain.
		path := imp.module + "."
		if strings.HasSuffix(imp.module, ".") {
			path = imp.module
		}
		file := load(path + imp.name)
		if file == nil && from != nil {
			return s.memberOf(from, imp.name, depth+1, unchanged)
		}
		if file != nil && (from == nil || len(from.bindingsIn(nil, imp.name)) == 0) {
			return moduleDefinition(file)
		}
	}
	return pythonDefinition{}, false
}

func moduleDefinition(m *pythonModule) (pythonDefinition, bool) {
	if m == nil {
		return pythonDefinition{}, false
	}
	return pythonDefinition{m, m.tree.RootNode()}, true
}

// scopeAround returns the nearest function, lambda or class around a node, nil for the module.
func scopeAround(n *sitter.Node) *sitter.Node {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "function_definition", "lambda", "class_definition":
			return p
		}
	}
	return nil
}

// bindingsIn returns the statements that bind a name in a function, a class or, with nil, in
// the module. Every use of the name that is not known to only read it counts as a binding, and
// so does what can change the name from elsewhere: a global or nonlocal statement, and in the
// module an import * after it.
func (m *pythonModule) bindingsIn(scope *sitter.Node, name string) []*sitter.Node {
	found := m.bindingsByScope(name)
	in := found.in[0]
	if scope != nil {
		in = found.in[scope.Id()]
	}
	return slices.Concat(in, found.anywhere)
}

func (m *pythonModule) bindingsByScope(name string) *scopedBindings {
	if m.scoped == nil {
		m.scoped = map[string]*scopedBindings{}
	}
	found := m.scoped[name]
	if found == nil {
		found = m.scopedBindings(name)
		m.scoped[name] = found
	}
	return found
}

// scopedBindings are the bindings of one name by the ID of their function or class, 0 for the
// module, and those that count in each.
type scopedBindings struct {
	in        map[uintptr][]*sitter.Node
	anywhere  []*sitter.Node
	functions map[uintptr]functionBindings // immutable after the first lexical lookup
}

func (m *pythonModule) scopedBindings(name string) *scopedBindings {
	names := pyLine{f: &pythonFlow{module: m}}.bindings()
	out := &scopedBindings{in: map[uintptr][]*sitter.Node{}}
	for _, b := range names.All(name) {
		at := b.Parent
		in := scopeAround(at)
		if at.Kind() == "dotted_name" && at.NamedChild(0).StartByte() != b.At {
			continue // import a.b binds a
		}
		switch at.Kind() {
		case "function_definition", "class_definition":
			if b.Field != "name" {
				in = at
			}
		case "global_statement", "nonlocal_statement":
			out.anywhere = append(out.anywhere, at)
			continue
		case "lambda":
			in = at
		}
		for p := at; p != nil; p = p.Parent() {
			if k := p.Kind(); k == "import_statement" || k == "import_from_statement" {
				at = p
			}
		}
		if in != nil {
			out.in[in.Id()] = append(out.in[in.Id()], at)
			continue
		}
		out.in[0] = append(out.in[0], at)
		if names.Opened(b.At) {
			out.in[0] = append(out.in[0], at)
		}
	}
	return out
}

// runsAsWritten reports a definition without a mark that can put other code in its place: one of
// the project or of a package, and the language's own that picks a function by the argument.
func (s *pythonSet) runsAsWritten(d pythonDefinition) bool {
	for _, mark := range decorators(d.node) {
		if mark.Kind() == "call" {
			mark = mark.ChildByFieldName("function")
		}
		q := s.qualified(d.module, pyText(d.module, mark))
		if pyText(d.module, mark) == "property" || strings.HasPrefix(q, analysispacks.PythonFunctools+".singledispatch") || !s.languageDecorator(d.module, mark) && !strings.HasPrefix(q, "dataclasses.") {
			return false
		}
	}
	return true
}
