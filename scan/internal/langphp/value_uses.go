package langphp

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file is what PHP's grammar gives to the collection of value uses
// (parse/value_uses.go): the walk of functionUses fills it when it is asked for. In PHP a
// function stands as a value as a text that names it ('run', 'A::m'), a callable array
// ([$this, 'm'], [A::class, 'm']) or a first-class callable (m(...)); a class as A::class.
// A call of the project or new A stands as a value when it is handed over: inside the
// arguments of a call or of an attribute, also in an array there. Marks are the attributes
// of a function or a class and the base class and interfaces of a class. A class gets its
// own line: it is never read as one of its methods (phpInvokeMethods). The resolvers and
// the exclusion of the language (phpLanguageCallback) are those of the uses; nothing here
// names a framework.

// RunWithValueUses runs the PHP scan with the collection of value uses switched on. The
// report is the one Run gives.
func RunWithValueUses(inv parse.Inventory, entry string, checks []analysis.Check) (*analysis.AnalysisReport, parse.ValueUses, error) {
	if entry == "" && !inv.HasLanguage(lang.PHP) {
		return nil, parse.ValueUses{}, nil
	}
	ph, err := openPHPSet(inv)
	if err != nil {
		return nil, parse.ValueUses{}, err
	}
	defer ph.close()
	ph.values = &phpValues{}
	r, err := ph.report(entry, checks)
	if err != nil {
		return nil, parse.ValueUses{}, err
	}
	if !ph.values.read {
		ph.functionUses() // the scan did not ask for the uses, so the walk did not run
	}
	ph.values.uses.Sort()
	return r, ph.values.uses, nil
}

// phpValues is the collection while the walk fills it.
type phpValues struct {
	uses parse.ValueUses
	read bool
}

// noteValue reads one node of the walk of functionUses. A failure here leaves the file
// unread for the collection and never stops the walk of the uses.
func (s *phpSet) noteValue(m *phpModule, n *sitter.Node, kind string) {
	defer func() {
		if recover() != nil {
			s.values.uses.Unread(m.file)
		}
	}()
	switch kind {
	case "array_creation_expression":
		if h := s.callableArray(m, n); h != nil && !phpCallbackOf(m, n) {
			s.addFunctionValue(m, h, n, false)
		}
	case "string", "encapsed_string":
		if k := phpPartOf(n).Kind(); (k == "argument" || k == "array_element_initializer" && !phpArrayKey(n)) && !s.inCallableArray(m, n) && !phpCallbackOf(m, n) {
			if h := s.textFunction(m, n); h != nil {
				s.addFunctionValue(m, h, n, false)
			}
		}
	case "class_constant_access_expression":
		if phpText(m, n.NamedChild(1)) == "class" && !s.inCallableArray(m, n) && !phpCallbackOf(m, n) {
			if d := s.classNamed(m, phpText(m, n.NamedChild(0)), n.NamedChild(0), false); d != nil {
				line, call, _ := phpValuePlace(n)
				s.addValue(m, phpDefinition{d.module, d.node}, parse.SiteValue, line, call, false)
			}
		}
	case "object_creation_expression":
		if line, call, handed := phpValuePlace(n); handed {
			if d := s.classOf(m, n, 0); d != nil {
				s.addValue(m, phpDefinition{d.module, d.node}, parse.SiteValue, line, call, true)
			}
		}
	case "function_call_expression", "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression":
		if phpCallablePlaceholder(n) {
			if h := s.calledFunction(m, n); h != nil && !phpCallbackOf(m, n) {
				s.addFunctionValue(m, h, n, false) // m(...)
			}
		} else if _, _, handed := phpValuePlace(n); handed {
			if h := s.calledFunction(m, n); h != nil {
				s.addFunctionValue(m, h, n, true) // $bus->use(limit(10))
			}
		}
	case "variable_name":
		// $bus->before($h) after $h = function (...) {...}: the function that the one
		// assignment of the variable gives.
		if k := phpPartOf(n).Kind(); (k == "argument" || k == "array_element_initializer") && !s.inCallableArray(m, n) && !phpCallbackOf(m, n) {
			if h := s.functionOf(m, n, 0); h != nil {
				s.addFunctionValue(m, h, n, false)
			}
		}
	case "anonymous_function", "arrow_function":
		// A closure that an assignment names is a definition; its uses come by its name.
		if !phpCallbackOf(m, n) && phpPartOf(n).Kind() != "function_call_expression" && phpValueKind(n) == parse.ValueInline {
			line, call, _ := phpValuePlace(n)
			s.addValue(m, phpDefinition{m, n}, parse.SiteInline, line, call, false)
		}
	case "method_declaration", "function_definition":
		s.noteAttributes(m, []phpDefinition{{m, n}}, phpField(n, "attributes"))
	case "class_declaration", "interface_declaration", "trait_declaration", "enum_declaration":
		s.noteClassHeader(m, n)
	}
}

// phpDefinition is a function, method, closure or class of the project.
type phpDefinition struct {
	module *phpModule
	node   *sitter.Node
}

// noteClassHeader notes the attributes, the base class and the interfaces of a class: for
// the class and for each of its methods. A class of the project named there stands as a
// value too.
func (s *phpSet) noteClassHeader(m *phpModule, class *sitter.Node) {
	targets := []phpDefinition{{m, class}}
	if body := phpField(class, "body"); body != nil {
		for i := uint(0); i < body.NamedChildCount(); i++ {
			if c := body.NamedChild(i); c.Kind() == "method_declaration" {
				targets = append(targets, phpDefinition{m, c})
			}
		}
	}
	s.noteAttributes(m, targets, phpField(class, "attributes"))
	for _, kind := range []string{"base_clause", "class_interface_clause"} {
		clause := firstChildOfKind(class, kind)
		if clause == nil {
			continue
		}
		for _, t := range targets {
			s.values.uses.Add(parse.ValueUse{Definition: parse.Span(t.module.file, t.node), DefinitionKind: phpValueKind(t.node), Site: parse.SiteBase, Line: parse.Span(m.file, clause)})
		}
		for i := uint(0); i < clause.NamedChildCount(); i++ {
			if above, _ := s.classIndex().resolve(m, phpText(m, clause.NamedChild(i)), clause.StartByte()); above != nil {
				s.addValue(m, phpDefinition{above.module, above.node}, parse.SiteValue, clause, nil, false)
			}
		}
	}
}

// noteAttributes notes each attribute of a list as a mark of the targets. Its receiver is
// the leftmost name, the name of the attribute.
func (s *phpSet) noteAttributes(m *phpModule, targets []phpDefinition, list *sitter.Node) {
	if list == nil {
		return
	}
	phpWalk(list, func(a *sitter.Node) {
		if a.Kind() != "attribute" || a.NamedChildCount() == 0 {
			return
		}
		name := a.NamedChild(0)
		var at *analysis.Span
		if d := s.classNamed(m, phpText(m, name), name, false); d != nil {
			span := parse.Span(d.module.file, d.node)
			at = &span
		}
		for _, t := range targets {
			s.values.uses.Add(parse.ValueUse{Definition: parse.Span(t.module.file, t.node), DefinitionKind: phpValueKind(t.node), Site: parse.SiteMark,
				Line: parse.Span(m.file, a), Receiver: phpText(m, name), ReceiverAt: at})
		}
	})
}

// addFunctionValue adds a use of a function or method at the place of the value n.
func (s *phpSet) addFunctionValue(m *phpModule, h *phpFunction, n *sitter.Node, result bool) {
	line, call, _ := phpValuePlace(n)
	s.addValue(m, phpDefinition{h.module, h.fn}, parse.SiteValue, line, call, result)
}

// addValue adds one use of a definition at a line, with the receiver of the call that gets
// it.
func (s *phpSet) addValue(m *phpModule, d phpDefinition, site string, line, call *sitter.Node, result bool) {
	u := parse.ValueUse{Definition: parse.Span(d.module.file, d.node), DefinitionKind: phpValueKind(d.node), Site: site, Line: parse.Span(m.file, line), ResultHanded: result}
	if call != nil {
		u.Receiver, u.ReceiverAt = s.callReceiver(m, call)
	}
	s.values.uses.Add(u)
}

// callableArray returns the method that an array of an object or a class and a name stands for.
func (s *phpSet) callableArray(m *phpModule, n *sitter.Node) *phpFunction {
	parts := phpElements(n)
	if len(parts) != 2 || parts[0].key != nil || parts[1].key != nil {
		return nil
	}
	return s.functionOf(m, n, 0)
}

// inCallableArray reports a part of a callable array: [A::class, 'm'] names the method, not
// the class or a function m.
func (s *phpSet) inCallableArray(m *phpModule, n *sitter.Node) bool {
	p := phpPartOf(n)
	return p.Kind() == "array_element_initializer" && p.Parent() != nil && s.callableArray(m, p.Parent()) != nil
}

// textFunction resolves a text that names a function or a method: 'run', 'A::m', 'A@m'. A
// text that names only a class is no value of this collection.
func (s *phpSet) textFunction(m *phpModule, n *sitter.Node) *phpFunction {
	text, ok := s.textOf(m, n, 0)
	if !ok || text == "" || strings.ContainsAny(text, " \t\n()$") {
		return nil
	}
	for _, sep := range []string{"::", "->", "@", ":"} {
		if class, method, found := strings.Cut(text, sep); found {
			return s.methodOf(s.classNamed(m, class, n, true), strings.Split(method, "/")[0])
		}
	}
	// A function by its name, as a call names it: 'App\run' is run (calledFunctionAt).
	if target := s.resolveFunction(m, text[strings.LastIndex(text, `\`)+1:]); target != nil {
		return &phpFunction{target.module, target.fn, nil}
	}
	return nil
}

// phpArrayKey reports the key of an element of an array: it names the element, and the
// value is what is handed over.
func phpArrayKey(n *sitter.Node) bool {
	p := phpPartOf(n)
	return p.Kind() == "array_element_initializer" && p.NamedChildCount() > 1 && p.NamedChild(0).Id() == n.Id()
}

// callReceiver returns the object that a call is made on: $bus in $bus->before(f),
// $this->bus in $this->bus->before(f), Pipeline in Pipeline::guard(f). For a call of a
// function or a class that is no definition of the project, it is the variable that the
// result is assigned to: $server = make_server([...]).
func (s *phpSet) callReceiver(m *phpModule, call *sitter.Node) (string, *analysis.Span) {
	switch call.Kind() {
	case "member_call_expression", "nullsafe_member_call_expression":
		object := phpField(call, "object")
		leftmost := object
		for leftmost != nil && (leftmost.Kind() == "member_access_expression" || leftmost.Kind() == "nullsafe_member_access_expression") {
			leftmost = phpField(leftmost, "object")
		}
		if leftmost == nil || leftmost.Kind() != "variable_name" {
			return phpText(m, object), nil
		}
		if object.Kind() != "variable_name" {
			return phpText(m, object), nil
		}
		return phpText(m, object), s.variableBinding(m, object)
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
	if p := phpPartOf(call); p.Kind() == "assignment_expression" {
		if left := phpField(p, "left"); left != nil && left.Kind() == "variable_name" && phpField(p, "right") != nil && phpField(p, "right").Id() != left.Id() {
			at := parse.Span(m.file, p)
			return phpText(m, left), &at
		}
	}
	return "", nil
}

// variableBinding returns the one assignment of a variable in its scope.
func (s *phpSet) variableBinding(m *phpModule, v *sitter.Node) *analysis.Span {
	value := s.soleValue(m, v)
	if value == nil || value.Parent() == nil || value.Parent().Kind() != "assignment_expression" {
		return nil
	}
	at := parse.Span(m.file, value.Parent())
	return &at
}

// phpValuePlace returns the line of a value: the call or the attribute that gets it, also
// through an array in its arguments; else the statement that holds it. call is the call
// that gets it, and handed says that a call or an attribute gets it.
func phpValuePlace(n *sitter.Node) (line, call *sitter.Node, handed bool) {
	at := n
	for p := n.Parent(); p != nil; at, p = p, p.Parent() {
		switch p.Kind() {
		case "arguments":
			switch c := p.Parent(); {
			case c == nil:
			case c.Kind() == "attribute":
				return c, nil, true
			case strings.HasSuffix(c.Kind(), "call_expression"), c.Kind() == "object_creation_expression":
				return c, c, true
			}
		case "argument", "array_element_initializer", "array_creation_expression", "parenthesized_expression":
			continue
		}
		break
	}
	for at.Parent() != nil && !strings.HasSuffix(at.Kind(), "_statement") && !strings.HasSuffix(at.Kind(), "_declaration") {
		at = at.Parent()
	}
	return at, nil, false
}

// phpValueKind says what a definition is.
func phpValueKind(n *sitter.Node) string {
	switch n.Kind() {
	case "method_declaration":
		return parse.ValueMethod
	case "function_definition":
		return parse.ValueFunction
	case "anonymous_function", "arrow_function":
		if p := phpPartOf(n); p.Kind() == "assignment_expression" && phpField(p, "right") != nil && phpField(p, "right").Id() == n.Id() {
			return parse.ValueFunction // $h = function (...) {...}
		}
		return parse.ValueInline
	}
	return parse.ValueClass
}
