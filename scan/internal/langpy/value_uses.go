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
// import and as the function of a call (useOf). A call stands as a value when it is
// handed over: inside the arguments of a call, also in a list or a dictionary there. Marks
// are the decorators of a function or a class and the bases of a class. The resolvers
// and the exclusions of the language are those of the root search; nothing here names a
// framework.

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
	py.values = &pythonValues{resolved: map[uintptr]bool{}}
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
}

// noteValue reads one node of the walk of functionUses. A failure here leaves the file
// unread for the collection and never stops the walk of the uses.
func (s *pythonSet) noteValue(m *pythonModule, n *sitter.Node, family map[string][]*pythonOwner, names *nameIndex) {
	defer func() {
		if recover() != nil {
			s.values.uses.Unread(m.file)
		}
	}()
	switch n.Kind() {
	case "function_definition", "class_definition":
		s.noteMarksOf(m, n)
	case "identifier", "attribute":
		s.noteName(m, n, family, names)
	case "lambda":
		// A lambda that an assignment names is a definition; its uses come by its name.
		if use := useOf(n); use != notAUse && use != isCalled && valueKind(n) == parse.ValueInline && !(use == isArgument && s.languageCallback(m, enclosingCall(n))) {
			line, call := valuePlace(n)
			s.addValue(m, pythonDefinition{m, n}, parse.SiteInline, line, call, false)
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
				Line: parse.Span(m.file, d.Parent()), Receiver: receiver, ReceiverAt: at})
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
	use, result := useOf(n), false
	line, call := (*sitter.Node)(nil), (*sitter.Node)(nil)
	switch {
	case use == notAUse:
		return
	case use == isCalled && p.Kind() == "decorator":
		line = p // @register: the name of a definition in a mark
	case use == isCalled && p.Kind() == "call" && p.Parent() != nil && p.Parent().Kind() == "decorator":
		line, result = p.Parent(), true // @limit(10)
	case use == isCalled && p.Kind() == "call":
		if line, call = valuePlace(p); call == nil {
			return // a call of the definition
		}
		result = true // bus.use(limit(10))
	case use == isCalled:
		return
	case use == isArgument && s.languageCallback(m, enclosingCall(n)):
		return
	default:
		line, call = valuePlace(n)
	}
	for _, d := range targets {
		s.addValue(m, d, parse.SiteValue, line, call, result, unclear)
	}
}

// addValue adds one use of a definition at a line, with the receiver of the call that gets
// it.
func (s *pythonSet) addValue(m *pythonModule, d pythonDefinition, site string, line, call *sitter.Node, result bool, unclear ...bool) {
	u := parse.ValueUse{Definition: parse.Span(d.module.file, d.node), DefinitionKind: valueKind(d.node), Site: site, Line: parse.Span(m.file, line), ResultHanded: result}
	if call != nil {
		u.Receiver, u.ReceiverAt = s.callReceiver(m, call)
	}
	if len(unclear) > 0 && unclear[0] {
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
// one assignment of the name makes an object (g = Auth()).
func (s *pythonSet) classBehind(m *pythonModule, object *sitter.Node) *pythonDefinition {
	if object == nil || object.Kind() != "identifier" && object.Kind() != "attribute" {
		return nil
	}
	if d, ok := s.definition(m, object); ok {
		if d.node.Kind() == "class_definition" {
			return &d
		}
		return nil
	}
	value := s.moduleBinding(m, object)
	if value == nil || value.Kind() != "call" {
		return nil
	}
	if d, ok := s.definition(m, value.ChildByFieldName("function")); ok && d.node.Kind() == "class_definition" {
		return &d
	}
	return nil
}

// moduleBinding returns the value that a name of the module, or of a module of the
// project it comes from, is assigned. A name that a function around binds has none.
func (s *pythonSet) moduleBinding(m *pythonModule, n *sitter.Node) *sitter.Node {
	if n.Kind() != "identifier" {
		return nil
	}
	name := pyText(m, n)
	for p := n.Parent(); p != nil; p = p.Parent() {
		if p.Kind() == "function_definition" {
			if names := m.localNamesOf(p); names.others[name] || names.functions[name] != nil {
				return nil
			}
		}
	}
	target, key := s.resolve(m, name, 0)
	if target == nil || key == "" {
		return nil
	}
	return target.vars[key]
}

// receiverBinding returns the place that binds a receiver: a definition of the project, or
// the assignment of a name of a module. A parameter, a local name and an import of a
// package have none.
func (s *pythonSet) receiverBinding(m *pythonModule, n *sitter.Node) *analysis.Span {
	if n == nil || n.Kind() != "identifier" {
		return nil
	}
	if d, ok := s.definition(m, n); ok {
		at := parse.Span(d.module.file, d.node)
		return &at
	}
	value := s.moduleBinding(m, n)
	if value == nil {
		return nil
	}
	if p := value.Parent(); p != nil && p.Kind() == "assignment" {
		value = p
	}
	target, _ := s.resolve(m, pyText(m, n), 0)
	at := parse.Span(target.file, value)
	return &at
}

// callReceiver returns the object that a call is made on: bus in bus.before(f), self.bus
// in self.bus.before(f), app in app.route('/x').get(f). For a call of a name that is no
// definition of the project, it is the name that the result is assigned to:
// server = make_server(interceptors=[audit]).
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
	if p := call.Parent(); p != nil && p.Kind() == "assignment" && sameNode(p.ChildByFieldName("right"), call) {
		if left := p.ChildByFieldName("left"); left != nil && left.Kind() == "identifier" {
			at := parse.Span(m.file, p)
			return pyText(m, left), &at
		}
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

// valuePlace returns the line of a value: the call that gets it, also through a list, a
// tuple, a set or a dictionary in its arguments; the base list of a class; else the
// statement that holds it. call is the call that gets it, or nil.
func valuePlace(n *sitter.Node) (line, call *sitter.Node) {
	at := n
	for p := n.Parent(); p != nil; at, p = p, p.Parent() {
		switch p.Kind() {
		case "argument_list":
			if c := p.Parent(); c != nil && c.Kind() == "call" {
				return c, c
			}
			return p, nil // class A(Base)
		case "keyword_argument", "list", "tuple", "set", "dictionary", "pair", "parenthesized_expression":
			continue
		}
		break
	}
	for at.Parent() != nil && at.Kind() != "decorator" && !strings.HasSuffix(at.Kind(), "_statement") {
		at = at.Parent()
	}
	return at, nil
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
