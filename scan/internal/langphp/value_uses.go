package langphp

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file is what PHP's grammar gives to the collection of value uses
// (parse/value_uses.go): the walk of functionUses fills it when it is asked for. In PHP a
// function stands as a value as a callable array ([$this, 'm'], [A::class, 'm']), a
// first-class callable (m(...)), a text that names it ('A::m') or a variable that one
// assignment gives one of these or a closure; a class as A::class. A text that only
// equals the name of a function ('run') is kept with the limit text_name: nothing says
// that it is used as a function. A call of the project or new A stands as a value when
// its result is handed over. Marks are the attributes of a function or a class and the
// base class and interfaces of a class. A class gets its own line: an object or a class
// is never read as one of its methods (phpInvokeMethods).
//
// What gets a value is read by one rule (phpValuePlace): the nearest call around the
// value that holds it in its arguments, at any depth of expression, up to the next
// function body. When an attribute holds it, the mark gets the value. Nothing lists the
// expressions that may lie between. The resolvers and the exclusion of the language
// (phpLanguageCallback) are those of the uses; nothing here names a framework.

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
	return ph.withValueUses(entry, checks)
}

// withValueUses builds the report of an open set with the collection switched on.
func (ph *phpSet) withValueUses(entry string, checks []analysis.Check) (*analysis.AnalysisReport, parse.ValueUses, error) {
	ph.values = &phpValues{}
	r, err := ph.report(entry, checks)
	if err != nil {
		return nil, parse.ValueUses{}, err
	}
	if !ph.values.read {
		ph.functionUses() // the scan did not ask for the uses, so the walk did not run
	}
	// The walk of the uses can run before the report has its entries, so the files that it
	// skipped are read here, once the report says which of them the collection reads.
	ph.values.scope = parse.ScopeOfReport(r, entry)
	for _, file := range ph.values.skipped {
		ph.valuesOfSkipped(file, ph.modules[file])
	}
	ph.noteTexts()
	ph.noteCallValues()
	ph.values.uses.Sort()
	return r, ph.values.uses, nil
}

// valuesOfSkipped is called for a file that the walk of the uses skipped. The collection
// follows the report (parse.ValueScope): a file of tests in which the report has an entry
// is read here, for the collection alone, and one without an entry is listed as such. A
// file that did not load, or that has syntax errors, is listed with that reason. No file
// of this language is out of the scan's scope (parse.UnreadOutOfScope).
func (s *phpSet) valuesOfSkipped(file string, m *phpModule) {
	switch {
	case !s.values.uses.InScope(s.values.scope, file, phpTestFile(file)):
		// listed as a test without an entry
	case m == nil:
		s.values.uses.Unread(file, parse.UnreadLoad)
	case m.tree.RootNode().HasError():
		s.values.uses.Unread(file, parse.UnreadSyntax)
	default:
		phpWalk(m.tree.RootNode(), func(n *sitter.Node) { s.noteValue(m, n, n.Kind()) })
	}
}

// phpValues is the collection while the walk fills it.
type phpValues struct {
	uses parse.ValueUses
	read bool
	// skipped are the files that the walk of the uses skipped, and scope says which of
	// them the collection reads.
	skipped []string
	scope   parse.ValueScope
	// calls are the calls that the walk met, kept for step 06: by the last name of what
	// they call or make (calledBy), and all of them for the values on calls
	// (noteCallValues).
	calls    []phpCall
	calledBy map[string][]int
	// texts are the quoted texts that can spell the full name of a class (noteText).
	texts []phpQuoted
	// written keeps, by function, the variables that it writes (variablesWritten).
	written map[phpNodeKey]map[string]bool
}

// phpCall is one call, or one new, that the walk met, in its module.
type phpCall struct {
	module *phpModule
	call   *sitter.Node
}

// noteValue reads one node of the walk of functionUses. A failure here leaves the file
// unread for the collection and never stops the walk of the uses.
func (s *phpSet) noteValue(m *phpModule, n *sitter.Node, kind string) {
	defer s.values.uses.Recover(m.file)
	switch kind {
	case "function_call_expression", "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression", "object_creation_expression":
		s.values.keepCall(m, n) // for step 06
	}
	switch kind {
	case "array_creation_expression":
		if h := s.callableArray(m, n); h != nil && !phpCallbackOf(m, n) {
			s.addFunctionValue(m, h, n, false, false)
		}
	case "string", "encapsed_string":
		if phpNamesElement(n) || phpPartOf(n).Kind() == "binary_expression" || !s.standsAsValue(m, n) {
			return // a key, a part of a longer text, or a text that nothing gets
		}
		if h, bare := s.textFunction(m, n); h != nil {
			s.addFunctionValue(m, h, n, false, bare)
		} else if text, ok := s.textOf(m, n, 0); ok {
			s.values.noteText(m, n, text) // the namespaced name of a class, for step 06
		}
	case "class_constant_access_expression":
		if phpText(m, n.NamedChild(1)) == "class" && !s.inCallableArray(m, n) && !phpCallbackOf(m, n) {
			if d := s.classNamed(m, phpText(m, n.NamedChild(0)), n.NamedChild(0), false); d != nil {
				line, call, handed := phpValuePlace(m, n)
				s.addValue(m, phpDefinition{d.module, d.node}, parse.SiteValue, n, line, call, handed, false, false)
			}
		}
	case "object_creation_expression":
		if line, call, handed := phpValuePlace(m, n); parse.Handed(handed) && !s.inCallableArray(m, n) {
			if d := s.classOf(m, n, 0); d != nil {
				s.addValue(m, phpDefinition{d.module, d.node}, parse.SiteValue, n, line, call, handed, true, false)
			}
		}
	case "function_call_expression", "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression":
		if phpCallablePlaceholder(n) {
			if h := s.calledFunction(m, n); h != nil && !phpCallbackOf(m, n) {
				s.addFunctionValue(m, h, n, false, false) // m(...)
			}
		} else if _, _, handed := phpValuePlace(m, n); parse.Handed(handed) {
			if h := s.calledFunction(m, n); h != nil {
				s.addFunctionValue(m, h, n, true, false) // $bus->use(limit(10))
			}
		}
	case "variable_name":
		// $bus->before($h) after $h = function (...) {...}: the function that the one
		// assignment of the variable gives.
		if !phpNamesElement(n) && s.standsAsValue(m, n) {
			if h, bare := s.variableFunction(m, n); h != nil {
				s.addFunctionValue(m, h, n, false, bare)
			}
		}
	case "anonymous_function", "arrow_function":
		// A closure that an assignment names is a definition; its uses come by its name.
		if !phpCallbackOf(m, n) && phpPartOf(n).Kind() != "function_call_expression" && phpValueKind(n) == parse.ValueInline {
			line, call, handed := phpValuePlace(m, n)
			s.addValue(m, phpDefinition{m, n}, parse.SiteInline, n, line, call, handed, false, false)
		}
	case "method_declaration", "function_definition":
		s.noteAttributes(m, []phpDefinition{{m, n}}, phpField(n, "attributes"))
	case "class_declaration", "interface_declaration", "trait_declaration", "enum_declaration":
		s.noteClassHeader(m, n)
	}
}

// standsAsValue reports a text or a variable at a place where it can stand for a function:
// a call or a mark gets it or a part of it, or it is a value of an array. It is no part of a callable
// array and no callback of the language.
func (s *phpSet) standsAsValue(m *phpModule, n *sitter.Node) bool {
	if _, _, handed := phpValuePlace(m, n); handed == "" && phpPartOf(n).Kind() != "array_element_initializer" {
		return false
	}
	return !s.inCallableArray(m, n) && !phpCallbackOf(m, n)
}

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
			s.addUse(m, parse.ValueUse{Definition: parse.Span(t.module.file, t.node), DefinitionKind: phpValueKind(t.node), Site: parse.SiteBase, Line: parse.Span(m.file, clause)}, clause)
		}
		for i := uint(0); i < clause.NamedChildCount(); i++ {
			if above, _ := s.classIndex().resolve(m, phpText(m, clause.NamedChild(i)), clause.StartByte()); above != nil {
				s.addValue(m, phpDefinition{above.module, above.node}, parse.SiteValue, clause.NamedChild(i), clause, nil, "", false, false)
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
		receiver, at := s.attributeReceiver(m, a)
		for _, t := range targets {
			s.addUse(m, parse.ValueUse{Definition: parse.Span(t.module.file, t.node), DefinitionKind: phpValueKind(t.node), Site: parse.SiteMark,
				HandedTo: parse.HandedMark, Line: parse.Span(m.file, a), Receiver: receiver, ReceiverAt: at}, a)
		}
		if at != nil {
			// The attribute's own name, a class of the project: a value that the mark gets,
			// with no object. An attribute reads no member of an object, so it never hands
			// the definition to one (parse.ValueUse.MarkObject stays false).
			name := a.NamedChild(0)
			s.addUse(m, parse.ValueUse{Definition: *at, DefinitionKind: parse.ValueClass, Site: parse.SiteValue, HandedTo: parse.HandedMark, Line: parse.Span(m.file, a),
				Value: parse.Span(m.file, name), MarkSubject: true}, a)
		}
	})
}

// phpMarkSubject reports a value that an attribute gets that is what the attribute is
// about (parse.ValueUse.MarkSubject): a value standing by itself as a positional argument
// of the attribute. A named argument and a value inside another value are none. The
// attribute's own name is noted by noteAttributes.
func phpMarkSubject(value *sitter.Node) bool {
	p := value.Parent()
	if p == nil || p.Kind() != "argument" || phpField(p, "name") != nil {
		return false
	}
	args := p.Parent()
	return args != nil && args.Kind() == "arguments" && args.Parent() != nil && args.Parent().Kind() == "attribute"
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

// addFunctionValue adds a use of a function or method at the place of the value n. bare
// says that only a text equal to its name names it.
func (s *phpSet) addFunctionValue(m *phpModule, h *phpFunction, n *sitter.Node, result, bare bool) {
	line, call, handed := phpValuePlace(m, n)
	s.addValue(m, phpDefinition{h.module, h.fn}, parse.SiteValue, n, line, call, handed, result, bare)
}

// addValue adds one use of a definition at a line, with what gets it and its receiver: the
// object of the call, the name of the attribute, or the field that the value is assigned
// to. value is the value itself; call is what phpValuePlace returns as holder.
func (s *phpSet) addValue(m *phpModule, d phpDefinition, site string, value, line, call *sitter.Node, handed string, result, bare bool) {
	u := parse.ValueUse{Definition: parse.Span(d.module.file, d.node), DefinitionKind: phpValueKind(d.node), Site: site, HandedTo: handed, Line: parse.Span(m.file, line), ResultHanded: result,
		Value: parse.Span(m.file, value)}
	switch handed {
	case parse.HandedCall:
		u.Receiver, u.ReceiverAt = s.callReceiver(m, call)
	case parse.HandedMark:
		u.Receiver, u.ReceiverAt = s.attributeReceiver(m, call)
		u.MarkSubject = site != parse.SiteInline && phpMarkSubject(value)
	case parse.HandedPart:
		if call.Kind() == "attribute" {
			u.Receiver, u.ReceiverAt = s.attributeReceiver(m, call)
		} else {
			u.Receiver, u.ReceiverAt = s.callReceiver(m, call)
		}
	default:
		if call != nil {
			u.Receiver = phpAssignedTo(m, call) // $bus->onError = run(...)
		}
	}
	if bare {
		u.Limits = []string{parse.LimitTextName}
	}
	s.addUse(m, u, line)
}

// addUse adds a use with the facts that step 06 reads about its line: whether the line
// stands in a branch, a loop or an exception handler, and whether its receiver is a name
// of a package.
func (s *phpSet) addUse(m *phpModule, u parse.ValueUse, line *sitter.Node) {
	u.Conditional = phpConditional(line)
	if fn := phpWithin(line); fn != nil {
		u.Within = parse.Span(m.file, fn)
	}
	u.ReceiverPackage = u.Receiver != "" && u.ReceiverAt == nil && phpPackageName(u.Receiver)
	s.values.uses.Add(u)
}

// phpWithin returns the innermost function whose body holds a line: an attribute, a
// parameter and a class header are outside the function they belong to.
func phpWithin(line *sitter.Node) *sitter.Node {
	for at, p := line, line.Parent(); p != nil; at, p = p, p.Parent() {
		switch p.Kind() {
		case "function_definition", "method_declaration", "anonymous_function", "anonymous_function_creation_expression", "arrow_function":
			if b := phpField(p, "body"); b != nil && b.StartByte() == at.StartByte() && b.EndByte() == at.EndByte() {
				return p
			}
		}
	}
	return nil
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

// textFunction resolves a text that names a method ('A::m', and the other forms of
// phpCallableText) or a function ('run'). bare says that the text only equals the name of
// a function: nothing in it says that it is one. A text that names only a class is no
// value of this collection.
func (s *phpSet) textFunction(m *phpModule, n *sitter.Node) (h *phpFunction, bare bool) {
	text, ok := s.textOf(m, n, 0)
	if !ok || text == "" || strings.ContainsAny(text, " \t\n()$") {
		return nil, false
	}
	if class, method := phpCallableText(text); method != "" {
		return s.methodOf(s.classNamed(m, class, n, true), method), false
	}
	// A function by its name, as a call names it: 'App\run' is run (calledFunctionAt).
	if target := s.resolveFunction(m, text[strings.LastIndex(text, `\`)+1:]); target != nil {
		return &phpFunction{target.module, target.fn, nil}, true
	}
	return nil, false
}

// phpNamesElement reports the key of an element of an array, or the index of a subscript:
// it names the element, and the value is what is handed over.
func phpNamesElement(n *sitter.Node) bool {
	p := phpPartOf(n)
	switch p.Kind() {
	case "array_element_initializer":
		return p.NamedChildCount() > 1 && p.NamedChild(0).Id() == n.Id()
	case "subscript_expression":
		return p.NamedChildCount() > 1 && p.NamedChild(1).Id() == n.Id()
	}
	return false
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
// function around it, when the function does not assign it: one binding inside its body
// (06, the owner's revision of 2026-12-21). The binding is the parameter's name.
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
// the next function body. Then handed is parse.HandedCall, and line and holder are that
// call. When an attribute holds it, the mark gets the value: handed is parse.HandedMark,
// and line and holder are the attribute. Without either the line is the statement that
// holds the value, handed is empty and holder is the value itself.
//
// The value itself must be what the call holds. Where the code around takes something
// from it (phpTakenFrom), the nearest call or mark gets a part of it: handed is
// parse.HandedPart, with the same line and holder. Without such a call the line is the
// statement and holder is nil.
func phpValuePlace(m *phpModule, n *sitter.Node) (line, holder *sitter.Node, handed string) {
	holder = n
	for at, p := n, n.Parent(); p != nil && !phpPlaceEnds(p); at, p = p, p.Parent() {
		if holder != nil && phpTakenFrom(p, at) {
			// $f->bindTo($obj): the bound closure is the value. The way to bind is read on
			// the closure itself, not on the result of a call.
			if phpBoundClosure(m, p) && !phpResultOfCall(n) {
				continue
			}
			holder = nil
		}
		if p.Kind() != "arguments" {
			continue
		}
		switch c := p.Parent(); {
		case c == nil:
			continue
		case c.Kind() == "attribute":
			handed = parse.HandedMark
		case strings.HasSuffix(c.Kind(), "call_expression"), c.Kind() == "object_creation_expression":
			handed = parse.HandedCall
		default:
			continue
		}
		if holder == nil {
			handed = parse.HandedPart
		}
		return p.Parent(), p.Parent(), handed
	}
	at := n
	for at.Parent() != nil && !strings.HasSuffix(at.Kind(), "_statement") && !strings.HasSuffix(at.Kind(), "_declaration") {
		at = at.Parent()
	}
	return at, holder, ""
}

// phpTakenFrom reports that p takes something from its child at and does not pass it on:
// at is the object of a member, of a method call or of an element, the class of a static
// member, or what a call runs. In $bus->add((new Auth())->name) and $bus->add(make()->x)
// the call gets what is read off the object, not the object.
func phpTakenFrom(p, at *sitter.Node) bool {
	same := func(c *sitter.Node) bool { return c != nil && c.Id() == at.Id() }
	switch p.Kind() {
	case "member_access_expression", "nullsafe_member_access_expression", "member_call_expression", "nullsafe_member_call_expression":
		return same(phpField(p, "object"))
	case "scoped_call_expression", "scoped_property_access_expression":
		return same(phpField(p, "scope"))
	case "class_constant_access_expression", "subscript_expression":
		return same(p.NamedChild(0))
	case "function_call_expression":
		return same(phpField(p, "function"))
	}
	return false
}

// phpBoundClosure reports the call $f->bindTo($obj): the language's own way to bind a
// closure to an object, whose result is that closure.
func phpBoundClosure(m *phpModule, call *sitter.Node) bool {
	if call.Kind() != "member_call_expression" && call.Kind() != "nullsafe_member_call_expression" {
		return false
	}
	return strings.EqualFold(phpText(m, phpField(call, "name")), "bindTo")
}

// phpResultOfCall reports a value that is the result of a call: new A(), make(). A
// first-class callable, m(...), is written as a call and is the function itself.
func phpResultOfCall(n *sitter.Node) bool {
	return n.Kind() == "object_creation_expression" || strings.HasSuffix(n.Kind(), "call_expression") && !phpCallablePlaceholder(n)
}

// phpPlaceEnds reports where the way up from a value ends: a function body, a statement,
// a declaration.
func phpPlaceEnds(p *sitter.Node) bool {
	return phpIsFunction(p) || strings.HasSuffix(p.Kind(), "_statement") || strings.HasSuffix(p.Kind(), "_declaration")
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

// The facts below were added for step 06 (registered functions,
// .zazz/specifications/report-shared-code-middleware/06-middleware.md, section 2). Each is
// read in the walk that exists, by its own rule, and changes no report.

// runValueUses is RunWithValueUses with a step that runs while the files are still open:
// while gets the report, the collection and called, which says whether the project calls a
// definition (calledInProject).
func runValueUses(inv parse.Inventory, entry string, checks []analysis.Check, while func(*analysis.AnalysisReport, *parse.ValueUses, parse.RegistrationFacts)) (*analysis.AnalysisReport, parse.ValueUses, error) {
	if entry == "" && !inv.HasLanguage(lang.PHP) {
		return nil, parse.ValueUses{}, nil
	}
	ph, err := openPHPSet(inv)
	if err != nil {
		return nil, parse.ValueUses{}, err
	}
	defer ph.close()
	r, uses, err := ph.withValueUses(entry, checks)
	if err == nil && while != nil {
		while(r, &uses, parse.RegistrationFacts{Called: ph.calledInProject})
	}
	return r, uses, err
}

// keepCall keeps a call or a new that the walk meets, by the last name of what it calls or
// makes.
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
		if phpGrammarLiteral(value) || holdsUse(held, parse.Span(m.file, a)) {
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
// parameter's binding (parameterBinding), one step (06, the owner's revision of 2026-12-21).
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

// holdsUse reports a value that holds the value of a use: such a value names a
// definition of the project. held is sorted by start.
func holdsUse(held []analysis.Span, value analysis.Span) bool {
	i, _ := slices.BinarySearchFunc(held, value.StartByte, func(h analysis.Span, start int) int { return h.StartByte - start })
	for ; i < len(held) && held[i].StartByte < value.EndByte; i++ {
		if held[i].EndByte <= value.EndByte {
			return true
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
