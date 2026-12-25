package langpy

import (
	"cmp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// pyCall is one call that the walk met, in its module.
type pyCall struct {
	module *pythonModule
	call   *sitter.Node
}

// keepCall keeps a call that the walk meets, by the last name of what it calls.
func (v *pythonValues) keepCall(m *pythonModule, call *sitter.Node) {
	name := ""
	switch fn := call.ChildByFieldName("function"); {
	case fn == nil:
	case fn.Kind() == "identifier":
		name = pyText(m, fn)
	case fn.Kind() == "attribute":
		name = pyText(m, fn.ChildByFieldName("attribute"))
	}
	if v.calledBy == nil {
		v.calledBy = map[string][]int{}
	}
	if name != "" {
		v.calledBy[name] = append(v.calledBy[name], len(v.calls))
	}
	v.calls = append(v.calls, pyCall{m, call})
}

// pyModuleAttribute says that n is a name that the import system binds in every module, as
// __name__ in Flask(__name__): a value of the language, so no value of the project that
// names no definition (06, lead decision 5).
func pyModuleAttribute(m *pythonModule, n *sitter.Node) bool {
	if n.Kind() != "identifier" {
		return false
	}
	switch pyText(m, n) {
	case "__name__", "__file__", "__package__", "__spec__", "__loader__", "__cached__", "__doc__", "__builtins__":
		return true
	}
	return false
}

// pyGrammarLiteral reports a literal of the grammar: a text, a number, a constant, or a list, a
// tuple, a set or a dictionary written in place. A value of a literal is read where it
// stands; a definition in it is a use of the collection already.
func pyGrammarLiteral(n *sitter.Node) bool {
	switch n.Kind() {
	case "string", "concatenated_string", "integer", "float", "true", "false", "none", "ellipsis",
		"list", "tuple", "set", "dictionary":
		return true
	}
	return false
}

// noteCallValues reads the values on the calls that the walk met (parse.CallValue): the
// direct arguments, and the values of keyword arguments, of a call made on an object that
// a use of the collection has as its receiver, and a name of such an object handed to a
// call on another binding of the project. A call on a name that no use has is passed by its
// text first, so that most calls are not resolved.
func (s *pythonSet) noteCallValues() {
	v := s.values
	objects, names := map[analysis.Span]bool{}, map[string]bool{}
	held := map[string][]analysis.Span{}
	for _, u := range v.uses.Uses {
		if u.ReceiverAt != nil {
			objects[*u.ReceiverAt] = true
			first, _, _ := strings.Cut(u.Receiver, ".")
			names[first] = true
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

// noteObjectsToParameters reads a call of a function of the project that passes an object
// of the collection, by position, to a parameter: the object is handed over to the
// parameter's binding (parameterBinding), one step (06, the owner's revision of 2026-12-21).
func (s *pythonSet) noteObjectsToParameters(m *pythonModule, call *sitter.Node, objects map[analysis.Span]bool) {
	callee := call.ChildByFieldName("function")
	if callee == nil || callee.Kind() != "identifier" {
		return
	}
	d, ok := s.definition(m, callee)
	if !ok || d.node.Kind() != "function_definition" {
		return
	}
	list, params := call.ChildByFieldName("arguments"), d.node.ChildByFieldName("parameters")
	if list == nil || params == nil {
		return
	}
	for i := uint(0); i < list.NamedChildCount() && i < params.NamedChildCount(); i++ {
		a, p := list.NamedChild(i), params.NamedChild(i)
		if a.Kind() != "identifier" || p.Kind() != "identifier" {
			continue
		}
		object := s.receiverBinding(m, a)
		if object == nil || !objects[*object] {
			continue
		}
		param := s.parameterOf(d.module, d.node, pyText(d.module, p))
		if param == nil {
			continue
		}
		s.values.uses.Values = append(s.values.uses.Values, parse.CallValue{Kind: parse.CallValueObject, Value: parse.Span(m.file, a), Line: parse.Span(m.file, call),
			Receiver: pyText(d.module, p), ReceiverAt: param, Object: object, Conditional: pyConditional(call)})
	}
}

// noteValuesOf reads the values on one call.
func (s *pythonSet) noteValuesOf(m *pythonModule, call *sitter.Node, objects map[analysis.Span]bool, names map[string]bool, held []analysis.Span) {
	var args []*sitter.Node
	list := call.ChildByFieldName("arguments")
	for i := uint(0); list != nil && list.Kind() == "argument_list" && i < list.NamedChildCount(); i++ {
		a := list.NamedChild(i)
		if a.Kind() == "keyword_argument" {
			a = a.ChildByFieldName("value")
		}
		if a != nil && a.Kind() != "comment" {
			args = append(args, a)
		}
	}
	if len(args) == 0 {
		return
	}
	asked := names[s.receiverName(m, call)]
	for _, a := range args {
		asked = asked || a.Kind() == "identifier" && names[pyText(m, a)]
	}
	if !asked {
		return
	}
	s.noteObjectsToParameters(m, call, objects)
	receiver, at := s.callReceiver(m, call)
	if at == nil {
		return
	}
	known := objects[*at]
	for _, a := range args {
		if pyGrammarLiteral(a) || pyModuleAttribute(m, a) || parse.HoldsUse(held, parse.Span(m.file, a)) {
			continue
		}
		value := parse.CallValue{Value: parse.Span(m.file, a), Line: parse.Span(m.file, call), Receiver: receiver, ReceiverAt: at, Conditional: pyConditional(call)}
		if a.Kind() == "identifier" {
			if object := s.receiverBinding(m, a); object != nil && objects[*object] {
				value.Kind, value.Object = parse.CallValueObject, object
				s.values.uses.Values = append(s.values.uses.Values, value)
				continue
			}
		}
		if !known {
			continue
		}
		value.Kind = parse.CallValueUnresolved
		if first := pyLeftmostName(a); first != nil && s.packageName(m, pyText(m, first)) {
			value.Kind = parse.CallValuePackage
		}
		s.values.uses.Values = append(s.values.uses.Values, value)
	}
}

// receiverName returns the leftmost name of the receiver that callReceiver gives, read
// from the text alone: bus in bus.route('/x').get(f), server in server = make(f).
func (s *pythonSet) receiverName(m *pythonModule, call *sitter.Node) string {
	fn := call.ChildByFieldName("function")
	var at *sitter.Node
	switch {
	case fn == nil:
	case fn.Kind() == "attribute":
		at = chainStart(unwrapped(fn.ChildByFieldName("object")))
	case fn.Kind() == "identifier":
		at, _ = boundTarget(call)
	}
	if at == nil {
		return ""
	}
	first, _, _ := strings.Cut(pyText(m, at), ".")
	return first
}

// pyLeftmostName returns the name that a value starts with: cors in cors(), in cors.allow
// and in cors.allow['x']; hooks in *hooks.
func pyLeftmostName(n *sitter.Node) *sitter.Node {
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
		case "list_splat", "dictionary_splat", "await", "parenthesized_expression":
			n = n.NamedChild(0)
		default:
			return nil
		}
	}
	return nil
}

// calledInProject reports whether the project calls a definition: a function or a method
// called by a call that resolves to it, a class whose object a call makes. The calls are
// kept by name in the walk and resolved here, for the definitions asked for only. A call
// that can name it but is not resolved (a method of an object that is not known, a name
// of an own import that is not resolved) counts as a call: unknown counts as called. A call
// inside the definition itself does not start it.
func (s *pythonSet) calledInProject(def, line analysis.Span) bool {
	v := s.values
	m := s.modules[def.File]
	if v == nil || m == nil {
		return true
	}
	node := m.tree.RootNode().NamedDescendantForByteRange(uint(def.StartByte), uint(def.EndByte))
	for node != nil && (node.Kind() != "function_definition" && node.Kind() != "class_definition" && node.Kind() != "lambda" || int(node.StartByte()) != def.StartByte) {
		node = node.Parent()
	}
	if node == nil {
		return true
	}
	if node.Kind() == "lambda" {
		return false // a function written in place has no name to be called by
	}
	key := pythonDefinition{m, node}.key()
	for _, i := range v.calledBy[pyText(m, node.ChildByFieldName("name"))] {
		c := v.calls[i]
		if c.module.file == def.File && int(c.call.StartByte()) >= def.StartByte && int(c.call.EndByte()) <= def.EndByte {
			continue
		}
		if c.module.file == line.File && int(c.call.StartByte()) >= line.StartByte && int(c.call.EndByte()) <= line.EndByte {
			continue // the call at the row's own line is the registration
		}
		if s.callNames(c.module, c.call.ChildByFieldName("function"), key) {
			return true
		}
	}
	return false
}

// callNames reports that what a call runs can be the definition with this key.
func (s *pythonSet) callNames(m *pythonModule, fn *sitter.Node, key string) (named bool) {
	defer func() {
		if recover() != nil {
			named = true // unknown counts as called
		}
	}()
	targets, unclear := s.valueTargets(m, fn, s.values.family, nil)
	if unclear && len(targets) > 0 {
		return slices.ContainsFunc(targets, func(d pythonDefinition) bool { return d.key() == key })
	}
	for _, d := range targets {
		if d.key() == key {
			return true
		}
	}
	if len(targets) == 0 && fn.Kind() == "identifier" {
		// An import of the project that is not resolved can name it.
		_, imported := m.imports[pyText(m, fn)]
		return imported && !s.packageName(m, pyText(m, fn))
	}
	return false
}
