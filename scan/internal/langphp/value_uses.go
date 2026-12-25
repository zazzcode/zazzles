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
	// calls are the calls that the walk met, indexed by the last name of what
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
		s.values.keepCall(m, n)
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
			s.values.noteText(m, n, text) // the namespaced name of a class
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

// addUse adds a use with the facts about its line: whether the line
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
