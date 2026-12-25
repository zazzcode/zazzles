package langphp

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// keepCall indexes calls and constructors by their final name so calledInProject
// only resolves candidates for the definition being queried.
func (v *phpValues) keepCall(m *phpModule, call *sitter.Node) {
	name := ""
	switch call.Kind() {
	case "function_call_expression":
		name = phpText(m, phpField(call, "function"))
		name = name[strings.LastIndex(name, `\`)+1:]
	case "object_creation_expression":
		if c := call.NamedChild(0); c != nil && (c.Kind() == "name" || c.Kind() == "qualified_name") {
			name = phpText(m, c)
			name = name[strings.LastIndex(name, `\`)+1:]
		}
	default:
		name = phpText(m, phpField(call, "name"))
	}
	if v.calledBy == nil {
		v.calledBy = map[string][]int{}
	}
	if name != "" {
		key := strings.ToLower(name) // PHP names of functions and classes ignore case
		v.calledBy[key] = append(v.calledBy[key], len(v.calls))
	}
	v.calls = append(v.calls, phpCall{m, call})
}

// phpConditional reports a line that stands in a branch, a loop or an exception handler:
// an ancestor between the line and the next function body, or the top of the file, that
// the grammar calls a conditional, a loop or an exception handler. What lies inside the
// line (a ternary, a short-circuit) is no branch of the line.
func phpConditional(line *sitter.Node) bool {
	for p := line.Parent(); p != nil; p = p.Parent() {
		if phpIsFunction(p) {
			return false
		}
		switch p.Kind() {
		case "if_statement", "switch_statement", "match_expression", "conditional_expression", // conditionals
			"for_statement", "foreach_statement", "while_statement", "do_statement", // loops
			"catch_clause": // exception handlers
			return true
		}
	}
	return false
}

// phpPackageName reports a receiver that is a name of a class or a function that is no
// definition of the project (the reader gave it no binding): Guarded in
// #[Guarded(AdminGuard::class)], Pipeline in Pipeline::guard(f). PHP has no import of a
// module; a name outside the project's own classes is a name of a package or of the
// language. A variable is a name of the project.
func phpPackageName(receiver string) bool {
	if receiver == "" {
		return false
	}
	for _, r := range receiver {
		if r != '\\' && r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// phpGrammarLiteral reports a literal of the grammar: a text, a number, a constant, or an
// array written in place. A definition in it is a use of the collection already.
func phpGrammarLiteral(n *sitter.Node) bool {
	switch n.Kind() {
	case "string", "encapsed_string", "integer", "float", "boolean", "null", "heredoc", "nowdoc", "array_creation_expression":
		return true
	}
	return false
}

// noteCallValues reads the values on the calls that the walk met (parse.CallValue): the
// direct arguments of a call made on an object that a use of the collection has as its
// receiver, and a variable of such an object handed to a call on another binding of the
// project. A call on a receiver that no use has is passed by its text first, so that most
// calls are not resolved.
func (s *phpSet) noteCallValues() {
	v := s.values
	objects, names := map[analysis.Span]bool{}, map[string]bool{}
	held := map[string][]analysis.Span{}
	for _, u := range v.uses.Uses {
		if u.ReceiverAt != nil {
			objects[*u.ReceiverAt] = true
			names[phpFirstName(u.Receiver)] = true
		}
		if u.Value.File != "" {
			held[u.Value.File] = append(held[u.Value.File], u.Value)
		}
	}
	for file := range held {
		slices.SortFunc(held[file], func(a, b analysis.Span) int { return a.StartByte - b.StartByte })
	}
	for _, c := range v.calls {
		func() {
			defer v.uses.Recover(c.module.file)
			s.noteValuesOf(c.module, c.call, objects, names, held[c.module.file])
		}()
	}
	slices.SortFunc(v.uses.Values, func(a, b parse.CallValue) int {
		return cmp.Or(strings.Compare(a.Line.File, b.Line.File), a.Line.StartByte-b.Line.StartByte, a.Value.StartByte-b.Value.StartByte)
	})
}

// phpFirstName returns the leftmost name of a receiver: $bus in $bus->routes.
func phpFirstName(text string) string {
	if i := strings.IndexAny(text, "-:([ "); i > 0 {
		return text[:i]
	}
	return text
}

// noteValuesOf reads the values on one call.
func (s *phpSet) noteValuesOf(m *phpModule, call *sitter.Node, objects map[analysis.Span]bool, names map[string]bool, held []analysis.Span) {
	var args []*sitter.Node
	list := phpField(call, "arguments")
	for i := uint(0); list != nil && i < list.NamedChildCount(); i++ {
		if a := list.NamedChild(i); a.Kind() == "argument" && a.NamedChildCount() > 0 {
			args = append(args, a.NamedChild(a.NamedChildCount()-1)) // the value, after a name
		}
	}
	if len(args) == 0 {
		return
	}
	asked := names[phpFirstName(s.receiverText(m, call))]
	for _, a := range args {
		asked = asked || a.Kind() == "variable_name" && names[phpText(m, a)]
	}
	if !asked {
		return
	}
	s.noteObjectsToParameters(m, call, args, objects)
	receiver, at := s.callReceiver(m, call)
	if at == nil {
		return
	}
	known := objects[*at]
	for _, a := range args {
		value := a
		if value.Kind() == "variadic_unpacking" && value.NamedChildCount() > 0 {
			value = value.NamedChild(0)
		}
		if phpGrammarLiteral(value) || parse.HoldsUse(held, parse.Span(m.file, a)) {
			continue
		}
		cv := parse.CallValue{Value: parse.Span(m.file, a), Line: parse.Span(m.file, call), Receiver: receiver, ReceiverAt: at, Conditional: phpConditional(call)}
		if a.Kind() == "variable_name" {
			if object := s.variableBinding(m, a); object != nil && objects[*object] {
				cv.Kind, cv.Object = parse.CallValueObject, object
				v := s.values
				v.uses.Values = append(v.uses.Values, cv)
				continue
			}
		}
		if !known {
			continue
		}
		cv.Kind = parse.CallValueUnresolved
		if s.packageValue(m, value) {
			cv.Kind = parse.CallValuePackage
		}
		s.values.uses.Values = append(s.values.uses.Values, cv)
	}
}

// noteObjectsToParameters reads a call of a function of the project that passes an object
// of the collection, by position, to a parameter: the object is handed over to the
// parameter's binding (parameterBinding).
func (s *phpSet) noteObjectsToParameters(m *phpModule, call *sitter.Node, args []*sitter.Node, objects map[analysis.Span]bool) {
	if call.Kind() == "object_creation_expression" || !slices.ContainsFunc(args, func(a *sitter.Node) bool { return a.Kind() == "variable_name" }) {
		return
	}
	h := s.calledFunction(m, call)
	if h == nil {
		return
	}
	params := phpParameters(h.fn)
	for i, a := range args {
		if i >= len(params) || a.Kind() != "variable_name" || a.Parent() == nil || phpField(a.Parent(), "name") != nil {
			continue
		}
		object := s.variableBinding(m, a)
		if object == nil || !objects[*object] {
			continue
		}
		name := phpField(params[i], "name")
		if name == nil || params[i].Kind() != "simple_parameter" {
			continue
		}
		param := phpParameterNamed(h.module, h.fn, phpText(h.module, name))
		if param == nil || s.variablesWritten(h.module, h.fn)[phpText(h.module, name)] {
			continue
		}
		at := parse.Span(h.module.file, param)
		s.values.uses.AddParameter(at)
		s.values.uses.Values = append(s.values.uses.Values, parse.CallValue{Kind: parse.CallValueObject, Value: parse.Span(m.file, a), Line: parse.Span(m.file, call),
			Receiver: phpText(h.module, name), ReceiverAt: &at, Object: object, Conditional: phpConditional(call)})
	}
}

// receiverText returns the text of the receiver that callReceiver gives, read from the
// syntax alone: $bus in $bus->add(f), Pipeline in Pipeline::guard(f), $server in
// $server = make_server(f).
func (s *phpSet) receiverText(m *phpModule, call *sitter.Node) string {
	switch call.Kind() {
	case "member_call_expression", "nullsafe_member_call_expression":
		if start := phpChainStart(phpField(call, "object")); start != nil {
			if start.Kind() == "scoped_call_expression" {
				return phpText(m, phpField(start, "scope"))
			}
			return phpText(m, start)
		}
	case "scoped_call_expression":
		return phpText(m, phpField(call, "scope"))
	case "function_call_expression", "object_creation_expression":
		if target, _ := phpBoundTarget(call); target != nil {
			return phpText(m, target)
		}
	}
	return ""
}

// packageValue reports a value whose leftmost name is a class or a function that is no
// definition of the project: new Cors(), cors_handler(), Cors::strict(). A variable
// leads to the project.
func (s *phpSet) packageValue(m *phpModule, n *sitter.Node) bool {
	for n != nil {
		switch n.Kind() {
		case "object_creation_expression":
			return s.classOf(m, n, 0) == nil && n.NamedChild(0) != nil && (n.NamedChild(0).Kind() == "name" || n.NamedChild(0).Kind() == "qualified_name")
		case "function_call_expression":
			callee := phpField(n, "function")
			if callee == nil || callee.Kind() != "name" && callee.Kind() != "qualified_name" {
				return false
			}
			return s.calledFunction(m, n) == nil
		case "scoped_call_expression", "class_constant_access_expression", "scoped_property_access_expression":
			scope := phpField(n, "scope")
			if scope == nil {
				scope = n.NamedChild(0)
			}
			if scope == nil || scope.Kind() != "name" && scope.Kind() != "qualified_name" {
				return false
			}
			return s.classNamed(m, phpText(m, scope), scope, false) == nil
		case "member_call_expression", "nullsafe_member_call_expression", "member_access_expression", "nullsafe_member_access_expression":
			n = phpField(n, "object")
		case "subscript_expression", "parenthesized_expression":
			n = n.NamedChild(0)
		default:
			return false
		}
	}
	return false
}

// calledInProject reports whether the project calls a definition: a function or a method
// that a call resolves to, a class whose object new makes. The calls are kept by name in
// the walk and resolved here, for the definitions asked for only. A call of a method on
// an object that is not known can be it: unknown counts as called. A call inside the
// definition itself does not start it.
func (s *phpSet) calledInProject(def, line analysis.Span) (called bool) {
	v := s.values
	m := s.modules[def.File]
	if v == nil || m == nil {
		return true
	}
	defer func() {
		if recover() != nil {
			called = true // unknown counts as called
		}
	}()
	node := m.tree.RootNode().NamedDescendantForByteRange(uint(def.StartByte), uint(def.EndByte))
	for node != nil && (int(node.StartByte()) != def.StartByte || int(node.EndByte()) != def.EndByte) {
		node = node.Parent()
	}
	if node == nil {
		return true
	}
	if phpIsClosure(node) {
		return false // a function written in place has no name to be called by
	}
	class := node.Kind() != "function_definition" && node.Kind() != "method_declaration"
	for _, i := range v.calledBy[strings.ToLower(phpText(m, phpField(node, "name")))] {
		c := v.calls[i]
		if c.module.file == def.File && int(c.call.StartByte()) >= def.StartByte && int(c.call.EndByte()) <= def.EndByte {
			continue
		}
		if c.module.file == line.File && int(c.call.StartByte()) >= line.StartByte && int(c.call.EndByte()) <= line.EndByte {
			continue // the call at the row's own line is the registration
		}
		if class {
			if d := s.classOf(c.module, c.call, 0); c.call.Kind() == "object_creation_expression" && d != nil && d.module == m && d.node.StartByte() == node.StartByte() {
				return true
			}
			continue
		}
		if c.call.Kind() == "object_creation_expression" {
			continue
		}
		if h := s.calledFunction(c.module, c.call); h != nil {
			if h.module == m && h.fn.StartByte() == node.StartByte() {
				return true
			}
			continue
		}
		if c.call.Kind() != "function_call_expression" && node.Kind() == "method_declaration" {
			return true // a method of an object that is not known can be this one
		}
	}
	return false
}
