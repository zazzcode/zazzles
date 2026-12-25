package langpy

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

type localKey struct {
	fn   uintptr
	name string
}

// bindingOf returns the value that a name is assigned, with the assignment and its file.
// A name that a function around binds has the one assignment of that function, and none
// when it is a parameter or bound more than once. Any other name has the assignment of
// its module, also of a module of the project that it comes from.
func (s *pythonSet) bindingOf(m *pythonModule, n *sitter.Node) (value, assignment *sitter.Node, file string) {
	if n.Kind() != "identifier" {
		return nil, nil, ""
	}
	name := pyText(m, n)
	for p := n.Parent(); p != nil; p = p.Parent() {
		if p.Kind() == "lambda" && namesIn(m, p.ChildByFieldName("parameters"), name) > 0 {
			return nil, nil, "" // a parameter of the lambda: no binding
		}
		if p.Kind() != "function_definition" {
			continue
		}
		names := m.localNamesOf(p)
		if names.functions[name] != nil {
			return nil, nil, ""
		}
		if names.others[name] {
			if a := s.localAssignment(m, p, name); a != nil {
				return a.ChildByFieldName("right"), a, m.file
			}
			return nil, nil, ""
		}
	}
	target, key := s.resolve(m, name, 0)
	if target == nil || key == "" {
		return nil, nil, ""
	}
	value = target.vars[key]
	if value == nil {
		return nil, nil, ""
	}
	assignment = value
	if p := value.Parent(); p != nil && p.Kind() == "assignment" {
		assignment = p
	}
	return value, assignment, target.file
}

// localAssignment returns the assignment name = value of a function when nothing else in
// the function binds the name: no parameter, no second assignment, no loop, no capture of
// a case, no other binding of the grammar. Only a target that is the plain name binds it; an assignment to
// a part of the object does not. A function inside has names of its own.
func (s *pythonSet) localAssignment(m *pythonModule, fn *sitter.Node, name string) *sitter.Node {
	key := localKey{fn.Id(), name}
	if a, ok := s.values.local[key]; ok {
		return a
	}
	binds, plain := s.localBindings(m, fn, name)
	if binds != 1 {
		plain = nil
	}
	s.values.local[key] = plain
	return plain
}

// localBindings counts what binds a name in a function, its parameters included, and
// returns the plain assignment name = value among them. A function inside has names of
// its own.
func (s *pythonSet) localBindings(m *pythonModule, fn *sitter.Node, name string) (int, *sitter.Node) {
	key := localKey{fn.Id(), name}
	if s.values.binds == nil {
		s.values.binds = map[localKey]pyLocalBindings{}
	}
	if b, ok := s.values.binds[key]; ok {
		return b.count, b.plain
	}
	binds, plain := 0, (*sitter.Node)(nil)
	count := func(target *sitter.Node) { binds += namesIn(m, target, name) }
	count(fn.ChildByFieldName("parameters"))
	var look func(*sitter.Node)
	look = func(n *sitter.Node) {
		for i := uint(0); n != nil && i < n.NamedChildCount(); i++ {
			c := n.NamedChild(i)
			switch c.Kind() {
			case "function_definition", "class_definition", "lambda":
				continue
			case "assignment", "augmented_assignment", "for_statement", "for_in_clause":
				if declaresOnly(c) {
					continue
				}
				left := c.ChildByFieldName("left")
				count(left)
				if c.Kind() == "assignment" && left != nil && left.Kind() == "identifier" && pyText(m, left) == name && c.ChildByFieldName("right") != nil {
					plain = c
				}
			case "named_expression":
				count(c.ChildByFieldName("name"))
			case "as_pattern_target", "global_statement", "nonlocal_statement", "aliased_import":
				count(c)
			case "case_clause":
				// case app: captures the subject under that name. Each name in the patterns
				// counts, so a name that a pattern only reads is unresolved too.
				for j := uint(0); j < c.NamedChildCount(); j++ {
					if pattern := c.NamedChild(j); pattern.Kind() == "case_pattern" {
						count(pattern)
					}
				}
			}
			look(c)
		}
	}
	look(pyBody(fn))
	s.values.binds[key] = pyLocalBindings{binds, plain}
	return binds, plain
}

// pyLocalBindings is what binds a name in a function: how many bindings, and the plain
// assignment among them.
type pyLocalBindings struct {
	count int
	plain *sitter.Node
}

// namesIn counts the plain names equal to name in a target, also inside a tuple or a list.
// A subscript or an attribute on the name (app.config['K'] = 1, app.debug = True) sets a
// part of the object and binds no name.
func namesIn(m *pythonModule, target *sitter.Node, name string) int {
	if target == nil {
		return 0
	}
	n := 0
	switch target.Kind() {
	case "attribute", "subscript":
		return 0
	case "identifier":
		if pyText(m, target) == name {
			n++
		}
	}
	for i := uint(0); i < target.NamedChildCount(); i++ {
		n += namesIn(m, target.NamedChild(i), name)
	}
	return n
}

// receiverBinding returns the place that binds a receiver: a definition of the project, or
// the one assignment of the name in its function or in its module. A parameter and an
// import of a package have none.
func (s *pythonSet) receiverBinding(m *pythonModule, n *sitter.Node) *analysis.Span {
	if n == nil || n.Kind() != "identifier" {
		return nil
	}
	if d, ok := s.definition(m, n); ok {
		at := parse.Span(d.module.file, d.node)
		return &at
	}
	_, assignment, file := s.bindingOf(m, n)
	if assignment == nil {
		return s.parameterBinding(m, n)
	}
	at := parse.Span(file, assignment)
	return &at
}

// parameterBinding returns the binding of a name that is a parameter of the function or
// lambda around it, when nothing else in that function binds it: one binding inside its
// body (06, the owner's revision of 2026-12-21). The binding is the parameter's name.
func (s *pythonSet) parameterBinding(m *pythonModule, n *sitter.Node) *analysis.Span {
	name := pyText(m, n)
	for p := n.Parent(); p != nil; p = p.Parent() {
		if p.Kind() != "function_definition" && p.Kind() != "lambda" {
			continue
		}
		if parameterNamed(m, p.ChildByFieldName("parameters"), name) != nil {
			return s.parameterOf(m, p, name)
		}
		if p.Kind() == "function_definition" && m.localNamesOf(p).others[name] {
			return nil // a local name that is no parameter
		}
	}
	return nil
}

// parameterOf returns the binding of the parameter name of a function or lambda, when
// nothing else in the function binds it.
func (s *pythonSet) parameterOf(m *pythonModule, fn *sitter.Node, name string) *analysis.Span {
	param := parameterNamed(m, fn.ChildByFieldName("parameters"), name)
	if param == nil {
		return nil
	}
	if fn.Kind() == "function_definition" {
		if binds, _ := s.localBindings(m, fn, name); binds != 1 {
			return nil
		}
	}
	at := parse.Span(m.file, param)
	if s.values != nil {
		s.values.uses.AddParameter(at)
	}
	return &at
}

// parameterNamed returns the name of a parameter in a list of parameters: a plain
// parameter, also with a type or a default.
func parameterNamed(m *pythonModule, params *sitter.Node, name string) *sitter.Node {
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		switch p.Kind() {
		case "default_parameter", "typed_default_parameter":
			p = p.ChildByFieldName("name")
		case "typed_parameter":
			p = p.NamedChild(0)
		}
		if p != nil && p.Kind() == "identifier" && pyText(m, p) == name {
			return p
		}
	}
	return nil
}

// callReceiver returns the object that a call is made on: bus in bus.before(f), self.bus
// in self.bus.before(f), and the object that a chain starts on: app in
// app.route('/x').get(f), self.bus in self.bus.route('/x').get(f). A call on anything else
// (an element, the result of a function) has that object as its text, without a binding:
// app.items[0] in app.items[0].use(f), make() in make().use(f). For a call of a name that
// is no definition of the project, it is what the result is bound to (boundResult).
func (s *pythonSet) callReceiver(m *pythonModule, call *sitter.Node) (string, *analysis.Span) {
	fn := call.ChildByFieldName("function")
	if fn == nil {
		return "", nil
	}
	if fn.Kind() == "attribute" {
		object := chainStart(unwrapped(fn.ChildByFieldName("object")))
		if object == nil {
			return "", nil
		}
		return pyText(m, object), s.receiverBinding(m, object) // a binding for a plain name only
	}
	if fn.Kind() != "identifier" {
		return "", nil
	}
	if _, ok := s.definition(m, fn); ok {
		return "", nil
	}
	return boundResult(m, call)
}

// boundResult returns what the result of a call is bound to: server in
// server = make_server(f), in server = await make_server(f) and in
// with make_server(f) as server. A plain name is a binding of the project; anything else
// (self.server) is given as its text.
func boundResult(m *pythonModule, call *sitter.Node) (string, *analysis.Span) {
	target, binding := boundTarget(call)
	if target == nil {
		return "", nil
	}
	if target.Kind() != "identifier" {
		return pyText(m, target), nil
	}
	bound := parse.Span(m.file, binding)
	return pyText(m, target), &bound
}

// boundTarget returns the target that an expression is bound to, with the binding: the
// nearest one around the expression whose value holds it, up to the arguments of another
// call or the next function body.
func boundTarget(value *sitter.Node) (target, binding *sitter.Node) {
	for at, p := value, value.Parent(); p != nil; at, p = p, p.Parent() {
		switch kind := p.Kind(); {
		case (kind == "assignment" || kind == "augmented_assignment") && sameNode(p.ChildByFieldName("right"), at):
			target = p.ChildByFieldName("left")
		case kind == "named_expression" && sameNode(p.ChildByFieldName("value"), at):
			target = p.ChildByFieldName("name")
		case kind == "as_pattern":
			if target = p.ChildByFieldName("alias"); target != nil && target.NamedChildCount() == 1 {
				target = target.NamedChild(0)
			}
		case pyArguments(p), placeEnds(kind):
			return nil, nil
		default:
			continue
		}
		if target == nil || sameNode(target, at) {
			return nil, nil
		}
		return target, p
	}
	return nil, nil
}

// assignedTo returns the target of the assignment whose value holds a value that no call
// and no mark gets, when the target is a field or an element of an object: bus.on_error
// in bus.on_error = helper, self.hooks in self.hooks = [helper]. The object takes the
// value as a call on it would. A plain name only names the value and is no receiver.
func assignedTo(m *pythonModule, value *sitter.Node) string {
	if target, _ := boundTarget(value); target != nil && (target.Kind() == "attribute" || target.Kind() == "subscript") {
		return pyText(m, target)
	}
	return ""
}

// markObject reports a decorator expression that reads a member of its leftmost name, a
// name bound to an object of the project that is no definition of the project: bus in
// @bus.before (parse.ValueUse.MarkObject).
func (s *pythonSet) markObject(m *pythonModule, d *sitter.Node) bool {
	n := d
	if n != nil && n.Kind() == "call" {
		n = n.ChildByFieldName("function")
	}
	if n == nil || n.Kind() != "attribute" {
		return false
	}
	for n != nil && n.Kind() == "attribute" {
		n = n.ChildByFieldName("object")
	}
	if n == nil || n.Kind() != "identifier" {
		return false
	}
	if _, ok := s.definition(m, n); ok {
		return false
	}
	return s.receiverBinding(m, n) != nil
}

// leftmostReceiver returns the leftmost name of an expression, with its binding: bus in
// @bus.before, app in app.route('/x').
func (s *pythonSet) leftmostReceiver(m *pythonModule, n *sitter.Node) (string, *analysis.Span) {
	for n != nil {
		switch n.Kind() {
		case "call":
			n = n.ChildByFieldName("function")
		case "attribute":
			n = n.ChildByFieldName("object")
		case "identifier":
			return pyText(m, n), s.receiverBinding(m, n)
		default:
			return "", nil
		}
	}
	return "", nil
}

// unwrapped returns an expression without the brackets around it.
func unwrapped(n *sitter.Node) *sitter.Node {
	for n != nil && n.Kind() == "parenthesized_expression" && n.NamedChildCount() == 1 {
		n = n.NamedChild(0)
	}
	return n
}

// chainStart returns the object that a chain of calls starts on: app in
// app.route('/x').get, self.bus in self.bus.route('/x').sub.get. An expression that is no
// such chain is returned as it is.
func chainStart(object *sitter.Node) *sitter.Node {
	for n := object; n != nil && !dottedNames(n); {
		switch n.Kind() {
		case "call":
			if n = n.ChildByFieldName("function"); n == nil || n.Kind() != "attribute" {
				return object
			}
			n = n.ChildByFieldName("object")
		case "attribute":
			n = n.ChildByFieldName("object")
		default:
			return object
		}
		if dottedNames(n) {
			return n
		}
	}
	return object
}

// dottedNames reports a name or a chain of names: bus, self.bus.
func dottedNames(n *sitter.Node) bool {
	for n != nil && n.Kind() == "attribute" {
		n = n.ChildByFieldName("object")
	}
	return n != nil && n.Kind() == "identifier"
}
