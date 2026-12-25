package langphp

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// variableFunction returns the function that a variable stands for: its one assignment
// gives a closure, a callable array, a first-class callable or a text that names one. A
// variable that holds an object or the name of a class stands for no function. bare says
// that only a text equal to the name of a function names it.
func (s *phpSet) variableFunction(m *phpModule, n *sitter.Node) (h *phpFunction, bare bool) {
	value := s.soleValue(m, n)
	if value == nil {
		return nil, false
	}
	switch value.Kind() {
	case "anonymous_function", "arrow_function":
		return &phpFunction{m, value, s.classAt(m, value)}, false
	case "array_creation_expression":
		return s.callableArray(m, value), false
	case "function_call_expression", "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression":
		if phpCallablePlaceholder(value) {
			return s.calledFunction(m, value), false
		}
	case "string", "encapsed_string":
		return s.textFunction(m, value)
	}
	return nil, false
}

// attributeReceiver returns the name of an attribute, with the class of the project that
// it names.
func (s *phpSet) attributeReceiver(m *phpModule, a *sitter.Node) (string, *analysis.Span) {
	if a.NamedChildCount() == 0 {
		return "", nil
	}
	name := a.NamedChild(0)
	if d := s.classNamed(m, phpText(m, name), name, false); d != nil {
		at := parse.Span(d.module.file, d.node)
		return phpText(m, name), &at
	}
	return phpText(m, name), nil
}

// callReceiver returns the object that a call is made on: $bus in $bus->before(f),
// $this->bus in $this->bus->before(f), Pipeline in Pipeline::guard(f), and the object
// that a chain starts on: $bus in $bus->add(A::class)->add(f), Pipeline in
// Pipeline::of('x')->then(f). For a call of a
// function or a class that is no definition of the project, it is what the result is
// bound to (phpBoundResult).
func (s *phpSet) callReceiver(m *phpModule, call *sitter.Node) (string, *analysis.Span) {
	switch call.Kind() {
	case "member_call_expression", "nullsafe_member_call_expression":
		object := phpField(call, "object")
		start := phpChainStart(object)
		switch {
		case start == nil:
			return phpText(m, object), nil
		case start.Kind() == "variable_name":
			return phpText(m, start), s.variableBinding(m, start)
		case start.Kind() == "scoped_call_expression":
			return s.callReceiver(m, start) // Pipeline::of('x')->then(f): the class
		}
		return phpText(m, start), nil
	case "scoped_call_expression":
		scope := phpField(call, "scope")
		if scope == nil {
			return "", nil
		}
		if d := s.classNamed(m, phpText(m, scope), scope, false); d != nil {
			at := parse.Span(d.module.file, d.node)
			return phpText(m, scope), &at
		}
		return phpText(m, scope), nil
	case "function_call_expression":
		if s.calledFunction(m, call) != nil {
			return "", nil
		}
	case "object_creation_expression":
		if s.classOf(m, call, 0) != nil {
			return "", nil
		}
	default:
		return "", nil
	}
	return phpBoundResult(m, call)
}

// phpChainStart returns what a chain of calls starts on: the variable or the chain of
// fields ($bus, $this->bus) that its first call is made on, or the static call that it
// starts with. An object that is no such chain is returned as it is.
func phpChainStart(object *sitter.Node) *sitter.Node {
	fields := func(n *sitter.Node) bool {
		for n != nil && (n.Kind() == "member_access_expression" || n.Kind() == "nullsafe_member_access_expression") {
			n = phpField(n, "object")
		}
		return n != nil && n.Kind() == "variable_name"
	}
	for n := object; n != nil; {
		switch n.Kind() {
		case "parenthesized_expression":
			n = n.NamedChild(0)
		case "member_call_expression", "nullsafe_member_call_expression":
			n = phpField(n, "object")
		case "member_access_expression", "nullsafe_member_access_expression":
			if fields(n) {
				return n
			}
			n = phpField(n, "object")
		case "variable_name", "scoped_call_expression":
			return n
		default:
			return object
		}
	}
	return object
}

// phpBoundResult returns what the result of a call is bound to: $server in
// $server = make_server(f). A plain variable is a binding of the project; anything else
// ($this->server) is given as its text.
func phpBoundResult(m *phpModule, call *sitter.Node) (string, *analysis.Span) {
	target, binding := phpBoundTarget(call)
	if target == nil {
		return "", nil
	}
	if target.Kind() != "variable_name" {
		return phpText(m, target), nil
	}
	bound := parse.Span(m.file, binding)
	return phpText(m, target), &bound
}

// phpBoundTarget returns the target that an expression is bound to, with the assignment:
// the nearest assignment around the expression whose value holds it, up to the arguments
// of another call or the next function body.
func phpBoundTarget(value *sitter.Node) (target, binding *sitter.Node) {
	for at, p := value, value.Parent(); p != nil && p.Kind() != "arguments" && !phpPlaceEnds(p); at, p = p, p.Parent() {
		if !strings.HasSuffix(p.Kind(), "assignment_expression") {
			continue
		}
		left, right := phpField(p, "left"), phpField(p, "right")
		if left == nil || right == nil || right.Id() != at.Id() {
			return nil, nil
		}
		return left, p
	}
	return nil, nil
}

// phpAssignedTo returns the target of the assignment whose value holds a value that no
// call and no mark gets, when the target is a field or an element of an object:
// $bus->onError in $bus->onError = run(...), $this->middleware[] in
// $this->middleware[] = A::class. The object takes the value as a call on it would. A
// plain variable only names the value and is no receiver.
func phpAssignedTo(m *phpModule, value *sitter.Node) string {
	if target, _ := phpBoundTarget(value); target != nil && target.Kind() != "variable_name" && target.Kind() != "list_literal" && target.Kind() != "array_creation_expression" {
		return phpText(m, target)
	}
	return ""
}

// variableBinding returns the one assignment of a variable in its scope.
func (s *phpSet) variableBinding(m *phpModule, v *sitter.Node) *analysis.Span {
	value := s.soleValue(m, v)
	if value == nil || value.Parent() == nil || value.Parent().Kind() != "assignment_expression" {
		return s.parameterBinding(m, v)
	}
	at := parse.Span(m.file, value.Parent())
	return &at
}

// parameterBinding returns the binding of a variable that is a plain parameter of the
// function around it, when the function does not assign it: one binding inside its body. The binding is the parameter's name.
func (s *phpSet) parameterBinding(m *phpModule, v *sitter.Node) *analysis.Span {
	fn := phpVariableScope(v)
	param := phpParameterNamed(m, fn, phpText(m, v))
	if param == nil || s.variablesWritten(m, fn)[phpText(m, v)] {
		return nil
	}
	at := parse.Span(m.file, param)
	if s.values != nil {
		s.values.uses.AddParameter(at)
	}
	return &at
}

// phpParameterNamed returns the name of a plain parameter of a function, by its text.
func phpParameterNamed(m *phpModule, fn *sitter.Node, name string) *sitter.Node {
	switch fn.Kind() {
	case "function_definition", "method_declaration", "anonymous_function", "anonymous_function_creation_expression", "arrow_function":
	default:
		return nil
	}
	for _, p := range phpParameters(fn) {
		if n := phpField(p, "name"); p.Kind() == "simple_parameter" && phpField(p, "reference_modifier") == nil && n != nil && phpText(m, n) == name {
			return n
		}
	}
	return nil
}

// variablesWritten returns the variables that a function writes, outside the functions inside it.
func (s *phpSet) variablesWritten(m *phpModule, fn *sitter.Node) map[string]bool {
	key := phpNodeKey{m, fn.Id()}
	if w, ok := s.values.written[key]; ok {
		return w
	}
	w := map[string]bool{}
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		switch n.Kind() {
		case "function_definition", "method_declaration", "anonymous_function", "anonymous_function_creation_expression", "arrow_function":
			if n.Id() != fn.Id() {
				return
			}
		case "assignment_expression", "augmented_assignment_expression", "reference_assignment_expression":
			if l := phpField(n, "left"); l != nil && l.Kind() == "variable_name" {
				w[phpText(m, l)] = true
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	if body := phpField(fn, "body"); body != nil {
		walk(body)
	}
	if s.values.written == nil {
		s.values.written = map[phpNodeKey]map[string]bool{}
	}
	s.values.written[key] = w
	return w
}

// phpValuePlace returns the line of a value and what gets it, by one rule: the nearest
// call around the value that holds it in its arguments, at any depth of expression, up to
