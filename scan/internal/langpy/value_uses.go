package langpy

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file is what Python's grammar gives to the collection of value uses
// (parse/value_uses.go): the walk of functionUses fills it when it is asked for. A name
// of a definition of the project stands as a value everywhere but at its definition, in an
// import and as the function of a call (useOf). A call stands as a value when its result
// is handed over. Marks are the decorators of a function or a class and the bases of a
// class.
//
// What gets a value is read by one rule (valuePlace): the nearest call around the value
// that holds it in its arguments, at any depth of expression, up to the next function
// body. When that call is a decorator, the mark gets the value. Nothing lists the
// expressions that may lie between. The resolvers and the exclusions of the language are
// those of the root search; nothing here names a framework.

// RunWithValueUses runs the Python scan with the collection of value uses switched on. The
// report is the one Run gives.
func RunWithValueUses(inv parse.Inventory, entry string, checks []analysis.Check) (*analysis.AnalysisReport, parse.ValueUses, error) {
	if entry == "" && !inv.HasLanguage(lang.Python) {
		return nil, parse.ValueUses{}, nil
	}
	py, err := openPythonSet(inv)
	if err != nil {
		return nil, parse.ValueUses{}, err
	}
	defer py.close()
	py.values = &pythonValues{resolved: map[uintptr]bool{}, local: map[localKey]*sitter.Node{}}
	r, err := py.report(entry, checks)
	if err != nil {
		return nil, parse.ValueUses{}, err
	}
	if !py.values.read {
		py.functionUses() // the scan had no dangerous call, so the walk did not run
	}
	py.values.uses.Sort()
	return r, py.values.uses, nil
}

// pythonValues is the collection while the walk fills it.
type pythonValues struct {
	uses parse.ValueUses
	// read is set once the walk has run.
	read bool
	// resolved are the dotted names that name a definition: their first part is no use of
	// its own (Auth in Auth.check).
	resolved map[uintptr]bool
	// local holds the one assignment of a name in a function, read once (localAssignment).
	local map[localKey]*sitter.Node
}

type localKey struct {
	fn   uintptr
	name string
}

// noteValue reads one node of the walk of functionUses. A failure here leaves the file
// unread for the collection and never stops the walk of the uses.
func (s *pythonSet) noteValue(m *pythonModule, n *sitter.Node, family map[string][]*pythonOwner, names *nameIndex) {
	defer s.values.uses.Recover(m.file)
	switch n.Kind() {
	case "function_definition", "class_definition":
		s.noteMarksOf(m, n)
	case "identifier", "attribute":
		s.noteName(m, n, family, names)
	case "lambda":
		// A lambda that an assignment names is a definition; its uses come by its name.
		if use := useOf(n); use != notAUse && use != isCalled && valueKind(n) == parse.ValueInline && !(use == isArgument && s.languageCallback(m, enclosingCall(n))) {
			line, call, handed := valuePlace(n)
			s.addValue(m, pythonDefinition{m, n}, parse.SiteInline, line, call, handed, false, false)
		}
	}
}

// noteMarksOf notes the decorators of a function or a class, and the bases of a class: for
// the class and for each of its methods. A decorator of the language marks nothing
// (plainDecorator).
func (s *pythonSet) noteMarksOf(m *pythonModule, def *sitter.Node) {
	targets := []pythonDefinition{{m, def}}
	if def.Kind() == "class_definition" {
		for _, fn := range classFunctions(def) {
			targets = append(targets, pythonDefinition{m, fn})
		}
	}
	for _, d := range decorators(def) {
		if s.plainDecorator(m, d) {
			continue
		}
		receiver, at := s.leftmostReceiver(m, d)
		for _, t := range targets {
			s.values.uses.Add(parse.ValueUse{Definition: parse.Span(t.module.file, t.node), DefinitionKind: valueKind(t.node), Site: parse.SiteMark,
				HandedTo: parse.HandedMark, Line: parse.Span(m.file, d.Parent()), Receiver: receiver, ReceiverAt: at})
		}
	}
	if bases := def.ChildByFieldName("superclasses"); def.Kind() == "class_definition" && bases != nil && bases.NamedChildCount() > 0 {
		for _, t := range targets {
			s.values.uses.Add(parse.ValueUse{Definition: parse.Span(t.module.file, t.node), DefinitionKind: valueKind(t.node), Site: parse.SiteBase, Line: parse.Span(m.file, bases)})
		}
	}
}

// noteName notes a name or a dotted name of a definition that stands as a value, and a
// call of one whose result is handed over.
func (s *pythonSet) noteName(m *pythonModule, n *sitter.Node, family map[string][]*pythonOwner, names *nameIndex) {
	if !names.mayName(m, n, family) {
		return
	}
	p := n.Parent()
	if p != nil && p.Kind() == "attribute" && sameNode(p.ChildByFieldName("object"), n) && s.values.resolved[p.Id()] {
		return // Auth in Auth.check: a part of the name of the method
	}
	targets, unclear := s.valueTargets(m, n, family)
	if n.Kind() == "attribute" && len(targets) > 0 && !unclear {
		s.values.resolved[n.Id()] = true
	}
	if len(targets) == 0 {
		return
	}
	use, result, handed := useOf(n), false, ""
	line, call := (*sitter.Node)(nil), (*sitter.Node)(nil)
	switch {
	case use == notAUse:
		return
	case use == isCalled && p.Kind() == "decorator":
		line = p // @register: the name of a definition in a mark
	case use == isCalled && p.Kind() == "call" && p.Parent() != nil && p.Parent().Kind() == "decorator":
		line, result = p.Parent(), true // @limit(10)
	case use == isCalled && p.Kind() == "call":
		if line, call, handed = valuePlace(p); handed == "" {
			return // a call of the definition
		}
		result = true // bus.use(limit(10))
	case use == isCalled:
		return
	case use == isArgument && s.languageCallback(m, enclosingCall(n)):
		return
	default:
		line, call, handed = valuePlace(n)
	}
	for _, d := range targets {
		s.addValue(m, d, parse.SiteValue, line, call, handed, result, unclear)
	}
}

// addValue adds one use of a definition at a line, with what gets it and its receiver: the
// object of the call, or the leftmost name of the mark.
func (s *pythonSet) addValue(m *pythonModule, d pythonDefinition, site string, line, call *sitter.Node, handed string, result, unclear bool) {
	u := parse.ValueUse{Definition: parse.Span(d.module.file, d.node), DefinitionKind: valueKind(d.node), Site: site, HandedTo: handed, Line: parse.Span(m.file, line), ResultHanded: result}
	switch handed {
	case parse.HandedCall:
		u.Receiver, u.ReceiverAt = s.callReceiver(m, call)
	case parse.HandedMark:
		u.Receiver, u.ReceiverAt = s.leftmostReceiver(m, call)
	}
	if unclear {
		u.Limits = []string{parse.LimitUnclear}
	}
	s.values.uses.Add(u)
}

// valueTargets resolves a name or a dotted name to the definitions it names: a function, a
// class, a method through self, cls, its class or an object that one assignment makes of a
// project class. A method of an object that is not known can be each method of that name:
// then unclear is set, as for the root search.
func (s *pythonSet) valueTargets(m *pythonModule, n *sitter.Node, family map[string][]*pythonOwner) ([]pythonDefinition, bool) {
	if n.Kind() == "attribute" {
		object, name := n.ChildByFieldName("object"), lastName(m, n)
		if o := pyText(m, object); o == "self" || o == "cls" {
			return methodsNamed(m, n, name, family), false
		}
		if class := s.classBehind(m, object); class != nil {
			if fn := s.ownerOf(*class).methods[name]; fn != nil {
				return []pythonDefinition{{fn.module, fn.fn}}, false
			}
			return nil, false
		}
	}
	if d, ok := s.definition(m, n); ok {
		return []pythonDefinition{d}, false
	}
	if n.Kind() == "attribute" {
		name := lastName(m, n)
		if strings.HasPrefix(name, "__") || family[name] == nil {
			return nil, false
		}
		var out []pythonDefinition
		for _, o := range family[name] {
			bound := o.methods[name]
			out = append(out, pythonDefinition{bound.module, bound.fn})
		}
		return out, true
	}
	return nil, false
}

// classBehind returns the class of the project that a name stands for, or of which the
// one assignment of the name, or a call on the spot, makes an object (g = Auth(), Auth()).
func (s *pythonSet) classBehind(m *pythonModule, object *sitter.Node) *pythonDefinition {
	if object == nil {
		return nil
	}
	value := object
	switch object.Kind() {
	case "call":
	case "identifier", "attribute":
		if d, ok := s.definition(m, object); ok {
			if d.node.Kind() == "class_definition" {
				return &d
			}
			return nil
		}
		value, _, _ = s.bindingOf(m, object)
	default:
		return nil
	}
	if value == nil || value.Kind() != "call" {
		return nil
	}
	if d, ok := s.definition(m, value.ChildByFieldName("function")); ok && d.node.Kind() == "class_definition" {
		return &d
	}
	return nil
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
// the function binds the name: no parameter, no second assignment, no loop, no other
// binding of the grammar. A function inside has names of its own.
func (s *pythonSet) localAssignment(m *pythonModule, fn *sitter.Node, name string) *sitter.Node {
	key := localKey{fn.Id(), name}
	if a, ok := s.values.local[key]; ok {
		return a
	}
	binds, plain := 0, (*sitter.Node)(nil)
	count := func(target *sitter.Node) {
		pyWalk(target, func(n *sitter.Node) {
			if n.Kind() == "identifier" && pyText(m, n) == name {
				binds++
			}
		})
	}
	count(fn.ChildByFieldName("parameters"))
	var look func(*sitter.Node)
	look = func(n *sitter.Node) {
		for i := uint(0); n != nil && i < n.NamedChildCount(); i++ {
			c := n.NamedChild(i)
			switch c.Kind() {
			case "function_definition", "class_definition", "lambda":
				continue
			case "assignment", "augmented_assignment", "for_statement", "for_in_clause":
				left := c.ChildByFieldName("left")
				count(left)
				if c.Kind() == "assignment" && left != nil && left.Kind() == "identifier" && pyText(m, left) == name && c.ChildByFieldName("right") != nil {
					plain = c
				}
			case "named_expression":
				count(c.ChildByFieldName("name"))
			case "as_pattern_target", "global_statement", "nonlocal_statement", "aliased_import":
				count(c)
			}
			look(c)
		}
	}
	look(pyBody(fn))
	if binds != 1 {
		plain = nil
	}
	s.values.local[key] = plain
	return plain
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
		return nil
	}
	at := parse.Span(file, assignment)
	return &at
}

// callReceiver returns the object that a call is made on: bus in bus.before(f), self.bus
// in self.bus.before(f), app in app.route('/x').get(f). For a call of a name that is no
// definition of the project, it is what the result is bound to (boundResult).
func (s *pythonSet) callReceiver(m *pythonModule, call *sitter.Node) (string, *analysis.Span) {
	fn := call.ChildByFieldName("function")
	if fn == nil {
		return "", nil
	}
	if fn.Kind() == "attribute" {
		object := fn.ChildByFieldName("object")
		if dottedNames(object) {
			return pyText(m, object), s.receiverBinding(m, object)
		}
		return s.leftmostReceiver(m, object)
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
// with make_server(f) as server. The binding is the nearest one around the call whose
// value holds it, up to the arguments of another call or the next function body. A plain
// name is a binding of the project; anything else (self.server) is given as its text.
func boundResult(m *pythonModule, call *sitter.Node) (string, *analysis.Span) {
	for at, p := call, call.Parent(); p != nil; at, p = p, p.Parent() {
		var target *sitter.Node
		switch kind := p.Kind(); {
		case kind == "assignment" && sameNode(p.ChildByFieldName("right"), at):
			target = p.ChildByFieldName("left")
		case kind == "named_expression" && sameNode(p.ChildByFieldName("value"), at):
			target = p.ChildByFieldName("name")
		case kind == "as_pattern":
			if target = p.ChildByFieldName("alias"); target != nil && target.NamedChildCount() == 1 {
				target = target.NamedChild(0)
			}
		case kind == "argument_list", placeEnds(kind):
			return "", nil
		default:
			continue
		}
		if target == nil || sameNode(target, at) {
			return "", nil
		}
		if target.Kind() != "identifier" {
			return pyText(m, target), nil
		}
		bound := parse.Span(m.file, p)
		return pyText(m, target), &bound
	}
	return "", nil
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

// dottedNames reports a name or a chain of names: bus, self.bus.
func dottedNames(n *sitter.Node) bool {
	for n != nil && n.Kind() == "attribute" {
		n = n.ChildByFieldName("object")
	}
	return n != nil && n.Kind() == "identifier"
}

// valuePlace returns the line of a value and what gets it, by one rule: the nearest call
// around the value that holds it in its arguments, at any depth of expression, up to the
// next function body. Then handed is parse.HandedCall, and line and call are that call.
// When the call is a decorator, the mark gets the value: handed is parse.HandedMark, line
// is the decorator and call its expression. Without such a call the line is the base list
// of a class, or the statement that holds the value, and handed is empty.
func valuePlace(n *sitter.Node) (line, call *sitter.Node, handed string) {
	for p := n.Parent(); p != nil && !placeEnds(p.Kind()); p = p.Parent() {
		if p.Kind() != "argument_list" {
			continue
		}
		c := p.Parent()
		if c == nil || c.Kind() != "call" {
			return p, nil, "" // class A(Base)
		}
		if d := c.Parent(); d != nil && d.Kind() == "decorator" {
			return d, c, parse.HandedMark
		}
		return c, c, parse.HandedCall
	}
	at := n
	for at.Parent() != nil && at.Kind() != "decorator" && !strings.HasSuffix(at.Kind(), "_statement") && !strings.HasSuffix(at.Kind(), "_definition") {
		at = at.Parent()
	}
	return at, nil, ""
}

// placeEnds reports where the way up from a value ends: a function body, a class, a
// decorator, a statement.
func placeEnds(kind string) bool {
	switch kind {
	case "lambda", "function_definition", "class_definition", "decorator":
		return true
	}
	return strings.HasSuffix(kind, "_statement")
}

// valueKind says what a definition is.
func valueKind(n *sitter.Node) string {
	switch n.Kind() {
	case "class_definition":
		return parse.ValueClass
	case "lambda":
		if p := n.Parent(); p != nil && p.Kind() == "assignment" && sameNode(p.ChildByFieldName("right"), n) {
			return parse.ValueFunction // handler = lambda req: req
		}
		return parse.ValueInline
	}
	p := n.Parent()
	if p != nil && p.Kind() == "decorated_definition" {
		p = p.Parent()
	}
	if p != nil && p.Kind() == "block" && p.Parent() != nil && p.Parent().Kind() == "class_definition" {
		return parse.ValueMethod
	}
	return parse.ValueFunction
}

func sameNode(a, b *sitter.Node) bool {
	return a != nil && b != nil && a.StartByte() == b.StartByte() && a.EndByte() == b.EndByte() && a.Kind() == b.Kind()
}
