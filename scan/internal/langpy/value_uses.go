package langpy

import (
	"slices"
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
	return py.withValueUses(entry, checks)
}

// withValueUses builds the report of an open set with the collection switched on.
func (py *pythonSet) withValueUses(entry string, checks []analysis.Check) (*analysis.AnalysisReport, parse.ValueUses, error) {
	py.values = &pythonValues{resolved: map[uintptr]bool{}, local: map[localKey]*sitter.Node{}}
	r, err := py.report(entry, checks)
	if err != nil {
		return nil, parse.ValueUses{}, err
	}
	if !py.values.read {
		// generalEntries has set the scope already when the report came that far; it is set
		// again from the finished report, so that this walk never runs without one.
		py.values.scope = parse.ScopeOfReport(r, entry)
		py.functionUses() // the scan had no dangerous call, so the walk did not run
	}
	py.values.entriesAfterWalk(r)
	py.noteTexts()
	py.noteCallValues()
	py.values.uses.Sort()
	return r, py.values.uses, nil
}

// entriesAfterWalk checks the scope against the finished report. The walk ran inside the
// report, with the entries that the report had then (generalEntries). A file of tests
// that got an entry after it was not read: it is a file in which a use is hidden
// (parse.UnreadFailed), never a silent one.
func (v *pythonValues) entriesAfterWalk(r *analysis.AnalysisReport) {
	for _, e := range r.Entries {
		if file := e.Location.Span.File; testCode(file) && !v.scope.HasEntry(file) {
			v.uses.Unread(file, parse.UnreadFailed)
			v.uses.UnreadWhy[file] = parse.UnreadFailed
		}
	}
}

// valuesOfSkipped is called for a file that the walk of the uses skips. The collection
// follows the report (parse.ValueScope): a file of tests in which the report has an entry
// is read here, for the collection alone, and one without an entry is listed as such. A
// file that did not load, or that has syntax errors, is listed with that reason. No file
// of this language is out of the scan's scope (parse.UnreadOutOfScope).
func (s *pythonSet) valuesOfSkipped(file string, m *pythonModule) {
	switch {
	case !s.values.uses.InScope(s.values.scope, file, testCode(file)):
		// listed as a test without an entry
	case m == nil:
		s.values.uses.Unread(file, parse.UnreadLoad)
	case m.tree.RootNode().HasError():
		s.values.uses.Unread(file, parse.UnreadSyntax)
	default:
		pyWalkScoped(m.tree.RootNode(), func(n *sitter.Node, kind string, at pyPlace) { s.noteValue(m, n, kind, at) })
	}
}

// indexValueNames gives the collection its family of methods and its index of names:
// those of the uses, and with them the definitions in the files of tests that the
// collection reads (parse.ValueScope), which the walk of the uses leaves out. The uses
// keep their own.
func (s *pythonSet) indexValueNames(family map[string][]*pythonOwner, names *nameIndex) {
	v := s.values
	v.family, v.names = family, names
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || !testCode(file) || !v.scope.HasEntry(file) || m.tree.RootNode().HasError() {
			continue
		}
		if v.names == names {
			// The first file of tests: from here on the collection has copies. What is kept
			// for each module (defined, imported, star) is shared, since a module asks for
			// its own only.
			v.family = make(map[string][]*pythonOwner, len(family))
			for name, owners := range family {
				v.family[name] = slices.Clip(owners)
			}
			top := make(map[string][]pythonDefinition, len(names.top))
			for name, defs := range names.top {
				top[name] = slices.Clip(defs)
			}
			v.names = &nameIndex{defined: names.defined, imported: names.imported, star: names.star, top: top, folders: names.folders}
		}
		func() {
			defer v.uses.Recover(file)
			s.indexNames(m, v.family, v.names, func(visit func(*sitter.Node)) { pyWalk(m.tree.RootNode(), visit) })
		}()
	}
}

// pythonValues is the collection while the walk fills it.
type pythonValues struct {
	uses parse.ValueUses
	// scope says which files of tests the collection reads. It is set before the walk.
	scope parse.ValueScope
	// read is set once the walk has run.
	read bool
	// resolved are the dotted names that name a definition: their first part is no use of
	// its own (Auth in Auth.check).
	resolved map[uintptr]bool
	// local holds the one assignment of a name in a function, read once (localAssignment).
	local map[localKey]*sitter.Node
	// binds keeps, by function and name, what localBindings found.
	binds map[localKey]pyLocalBindings
	// family and names are the methods by name and the index of names of every file that
	// the collection reads (indexValueNames).
	family map[string][]*pythonOwner
	names  *nameIndex
	// calls are the calls that the walk met, kept for step 06: by the last name of what
	// they call (calledBy), and all of them for the values on calls (noteCallValues).
	calls    []pyCall
	calledBy map[string][]int
	// texts are the quoted texts that can spell a full name (noteText).
	texts []pyQuoted
}

// noteValue reads one node of the walk of functionUses. A failure here leaves the file
// unread for the collection and never stops the walk of the uses.
func (s *pythonSet) noteValue(m *pythonModule, n *sitter.Node, kind string, at pyPlace) {
	defer s.values.uses.Recover(m.file)
	family, names := s.values.family, s.values.names
	switch kind {
	case "call":
		s.values.keepCall(m, n)
	case "string":
		s.values.noteText(m, n)
	case "function_definition", "class_definition":
		s.noteMarksOf(m, n)
	case "identifier", "attribute":
		s.noteName(m, n, family, names, &at)
	case "lambda":
		// A lambda that an assignment names is a definition; its uses come by its name.
		if use := useOfIn(n, at.parent); use != notAUse && use != isCalled && valueKind(n) == parse.ValueInline && !(use == isArgument && s.languageCallback(m, enclosingCall(n))) {
			line, call, handed := valuePlace(m, n)
			s.addValue(m, pythonDefinition{m, n}, parse.SiteInline, n, line, call, handed, false, false)
		}
	}
}

// noteMarksOf notes the decorators of a function or a class, and the bases of a class: for
// the class and for each of its methods. A decorator of the language marks nothing
// (languageDecorator); a decorator of the project marks, also one that only wraps.
func (s *pythonSet) noteMarksOf(m *pythonModule, def *sitter.Node) {
	targets := []pythonDefinition{{m, def}}
	if def.Kind() == "class_definition" {
		for _, fn := range classFunctions(def) {
			targets = append(targets, pythonDefinition{m, fn})
		}
	}
	for _, d := range decorators(def) {
		if s.languageDecorator(m, d) {
			continue
		}
		receiver, at := s.leftmostReceiver(m, d)
		object := s.markObject(m, d)
		for _, t := range targets {
			s.addUse(m, parse.ValueUse{Definition: parse.Span(t.module.file, t.node), DefinitionKind: valueKind(t.node), Site: parse.SiteMark,
				HandedTo: parse.HandedMark, Line: parse.Span(m.file, d.Parent()), Receiver: receiver, ReceiverAt: at, MarkObject: object}, d.Parent())
		}
	}
	if bases := def.ChildByFieldName("superclasses"); def.Kind() == "class_definition" && bases != nil && bases.NamedChildCount() > 0 {
		for _, t := range targets {
			s.addUse(m, parse.ValueUse{Definition: parse.Span(t.module.file, t.node), DefinitionKind: valueKind(t.node), Site: parse.SiteBase, Line: parse.Span(m.file, bases)}, bases)
		}
	}
}

// noteName notes a name or a dotted name of a definition that stands as a value, and a
// call of one whose result is handed over.
func (s *pythonSet) noteName(m *pythonModule, n *sitter.Node, family map[string][]*pythonOwner, names *nameIndex, at *pyPlace) {
	if !names.mayName(m, n, family) {
		return
	}
	p := at.parent
	if p != nil && p.Kind() == "attribute" && sameNode(p.ChildByFieldName("object"), n) && s.values.resolved[p.Id()] {
		return // Auth in Auth.check: a part of the name of the method
	}
	targets, unclear := s.valueTargets(m, n, family, at)
	if n.Kind() == "attribute" && len(targets) > 0 && !unclear {
		s.values.resolved[n.Id()] = true
	}
	if len(targets) == 0 {
		return
	}
	use, result, handed := useOfIn(n, p), false, ""
	line, call, value := (*sitter.Node)(nil), (*sitter.Node)(nil), n
	switch {
	case use == notAUse:
		return
	case use == isCalled && p.Kind() == "decorator":
		line = p // @register: the name of a definition in a mark
		if !s.markObject(m, n) {
			handed = parse.HandedMark // the decorator's own name: a value that the mark gets
		}
	case use == isCalled && p.Kind() == "call" && p.Parent() != nil && p.Parent().Kind() == "decorator":
		line, result, value = p.Parent(), true, p // @limit(10)
		if !s.markObject(m, p) {
			handed = parse.HandedMark
		}
	case use == isCalled && p.Kind() == "call":
		if line, call, handed = valuePlace(m, p); !parse.Handed(handed) {
			return // a call of the definition, also when only a part of its result is handed
		}
		result, value = true, p // bus.use(limit(10))
	case use == isCalled:
		return
	case use == isArgument && s.languageCallback(m, enclosingCall(n)):
		return
	default:
		line, call, handed = valuePlace(m, n)
	}
	for _, d := range targets {
		s.addValue(m, d, parse.SiteValue, value, line, call, handed, result, unclear)
	}
}

// addValue adds one use of a definition at a line, with what gets it and its receiver: the
// object of the call, the leftmost name of the mark, or the field that the value is
// assigned to. value is the value itself; call is what valuePlace returns as holder.
func (s *pythonSet) addValue(m *pythonModule, d pythonDefinition, site string, value, line, call *sitter.Node, handed string, result, unclear bool) {
	u := parse.ValueUse{Definition: parse.Span(d.module.file, d.node), DefinitionKind: valueKind(d.node), Site: site, HandedTo: handed, Line: parse.Span(m.file, line), ResultHanded: result,
		Value: parse.Span(m.file, value)}
	switch handed {
	case parse.HandedCall:
		u.Receiver, u.ReceiverAt = s.callReceiver(m, call)
	case parse.HandedMark:
		u.Receiver, u.ReceiverAt = s.leftmostReceiver(m, call)
		u.MarkSubject = pyMarkSubject(value)
	case parse.HandedPart:
		if d := call.Parent(); d != nil && d.Kind() == "decorator" {
			u.Receiver, u.ReceiverAt = s.leftmostReceiver(m, call)
		} else {
			u.Receiver, u.ReceiverAt = s.callReceiver(m, call)
		}
	default:
		if call != nil {
			u.Receiver = assignedTo(m, call) // bus.on_error = helper
		}
	}
	if unclear {
		u.Limits = []string{parse.LimitUnclear}
	}
	s.addUse(m, u, line)
}

// pyMarkSubject reports a value that a mark gets that is what the mark is or is about
// (parse.ValueUse.MarkSubject): the decorator's own name or call, or a value standing by
// itself as a positional argument of the decorator's call. A lambda written there is none.
func pyMarkSubject(value *sitter.Node) bool {
	if value == nil || value.Kind() == "lambda" {
		return false
	}
	p := value.Parent()
	if p != nil && p.Kind() == "decorator" {
		return true // @any_owner, @limit(5)
	}
	if p == nil || p.Kind() != "argument_list" {
		return false // a keyword argument, or a value inside another value
	}
	c := p.Parent()
	return c != nil && c.Kind() == "call" && c.Parent() != nil && c.Parent().Kind() == "decorator"
}

// addUse adds a use with the facts that step 06 reads about its line: whether the line
// stands in a branch, a loop or an exception handler, and whether its receiver is a name
// of a package.
func (s *pythonSet) addUse(m *pythonModule, u parse.ValueUse, line *sitter.Node) {
	u.Conditional = pyConditional(line)
	if fn := pyWithin(line); fn != nil {
		u.Within = parse.Span(m.file, fn)
	}
	u.ReceiverPackage = u.Receiver != "" && u.ReceiverAt == nil && s.packageName(m, u.Receiver)
	s.values.uses.Add(u)
}

// valueTargets resolves a name or a dotted name to the definitions it names: a function, a
// class, a method through self, cls, its class or an object that one assignment makes of a
// project class. A method of an object that is not known can be each method of that name:
// then unclear is set, as for the root search. at is the place of n in the scoped walk, or
// nil.
func (s *pythonSet) valueTargets(m *pythonModule, n *sitter.Node, family map[string][]*pythonOwner, at *pyPlace) ([]pythonDefinition, bool) {
	if n.Kind() == "attribute" {
		object, name := n.ChildByFieldName("object"), lastName(m, n)
		if o := pyText(m, object); o == "self" || o == "cls" {
			return methodsNamed(m, n, name, family), false
		}
		if class := s.classBehind(m, object, at); class != nil {
			if fn := s.ownerOf(*class).methods[name]; fn != nil {
				return []pythonDefinition{{fn.module, fn.fn}}, false
			}
			return nil, false
		}
	}
	if d, ok := s.definitionAt(m, n, at); ok {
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
// at is the place in the scoped walk of the name whose object it is, or nil.
func (s *pythonSet) classBehind(m *pythonModule, object *sitter.Node, at *pyPlace) *pythonDefinition {
	if object == nil {
		return nil
	}
	value := object
	switch object.Kind() {
	case "call":
	case "identifier", "attribute":
		if d, ok := s.definitionAt(m, object, at); ok { // the object has the functions around of its name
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

// valuePlace returns the line of a value and what gets it, by one rule: the nearest call
// around the value that holds it in its arguments, at any depth of expression, up to the
// next function body. Then handed is parse.HandedCall, and line and holder are that call.
// When the call is a decorator, the mark gets the value: handed is parse.HandedMark, line
// is the decorator and holder its expression. Without such a call the line is the base
// list of a class, or the statement that holds the value, handed is empty and holder is
// the value itself.
//
// The value itself must be what the call holds. Where the code around takes something
// from it (takenFrom), the nearest call or mark gets a part of it: handed is
// parse.HandedPart, with the same line and holder. Without such a call the line is the
// statement and holder is nil.
func valuePlace(m *pythonModule, n *sitter.Node) (line, holder *sitter.Node, handed string) {
	holder = n
	for at, p := n, n.Parent(); p != nil && !placeEnds(p.Kind()); at, p = p, p.Parent() {
		if holder != nil && takenFrom(p, at) {
			// helper.__get__(obj): the bound function is the value. The way to bind is read
			// on the definition itself, not on the result of a call.
			if bound := boundFunction(m, p); bound != nil && n.Kind() != "call" {
				p = bound
				continue
			}
			holder = nil
		}
		if !pyArguments(p) {
			continue
		}
		c := p.Parent()
		if p.Kind() == "argument_list" && c.Kind() != "call" {
			return p, nil, "" // class A(Base)
		}
		handed = parse.HandedCall
		if d := c.Parent(); d != nil && d.Kind() == "decorator" {
			line, handed = d, parse.HandedMark
		} else {
			line = c
		}
		if holder == nil {
			handed = parse.HandedPart
		}
		return line, c, handed
	}
	at := n
	for at.Parent() != nil && at.Kind() != "decorator" && !strings.HasSuffix(at.Kind(), "_statement") && !strings.HasSuffix(at.Kind(), "_definition") {
		at = at.Parent()
	}
	return at, holder, ""
}

// takenFrom reports that p takes something from its child at and does not pass it on: at
// is the object of an attribute or of a subscript, or what a call runs. In
// render(Guard.objects.all()), bus.before(Guard().check) and bus.use(limit(10).x) the
// call gets what is read off the class or the result, not the class or the result.
func takenFrom(p, at *sitter.Node) bool {
	switch p.Kind() {
	case "attribute":
		return sameNode(p.ChildByFieldName("object"), at)
	case "subscript":
		return sameNode(p.ChildByFieldName("value"), at)
	case "call":
		return sameNode(p.ChildByFieldName("function"), at)
	}
	return false
}

// boundFunction returns the call f.__get__(obj) when attribute is its f.__get__: the
// language's own way to bind a function to an object, whose result is that function.
func boundFunction(m *pythonModule, attribute *sitter.Node) *sitter.Node {
	if attribute.Kind() != "attribute" || pyText(m, attribute.ChildByFieldName("attribute")) != "__get__" {
		return nil
	}
	if c := attribute.Parent(); c != nil && c.Kind() == "call" && sameNode(c.ChildByFieldName("function"), attribute) {
		return c
	}
	return nil
}

// pyArguments reports the arguments of a call, or the base list of a class. A generator
// that is the only argument stands without the brackets of a list: bus.use(h for h in hs).
func pyArguments(p *sitter.Node) bool {
	if p.Kind() == "argument_list" {
		return p.Parent() != nil
	}
	c := p.Parent()
	return p.Kind() == "generator_expression" && c != nil && c.Kind() == "call" && sameNode(c.ChildByFieldName("arguments"), p)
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

// pyConditional reports a line that stands in a branch, a loop or an exception handler: an
// ancestor between the line and the next function body, or the top of the file, that the
// grammar calls a conditional, a loop or an exception handler. What lies inside the line
// (a ternary, a short-circuit) is no branch of the line.
func pyConditional(line *sitter.Node) bool {
	for p := line.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "function_definition", "lambda":
			return false
		case "if_statement", "conditional_expression", "match_statement", // conditionals
			"for_statement", "while_statement", "list_comprehension", "set_comprehension", "dictionary_comprehension", "generator_expression", // loops
			"except_clause", "except_group_clause": // exception handlers
			return true
		}
	}
	return false
}

// pyWithin returns the innermost function or lambda whose body holds a line: a decorator,
// a parameter and a class header are outside the function they belong to.
func pyWithin(line *sitter.Node) *sitter.Node {
	for at, p := line, line.Parent(); p != nil; at, p = p, p.Parent() {
		if (p.Kind() == "function_definition" || p.Kind() == "lambda") && sameNode(p.ChildByFieldName("body"), at) {
			return p
		}
	}
	return nil
}

// packageName reports a name, or a dotted name, whose leftmost part is an import from
// outside the project: guarded in @guarded(AdminGuard), cors in cors.allow.
func (s *pythonSet) packageName(m *pythonModule, name string) bool {
	first, _, _ := strings.Cut(name, ".")
	imp, ok := m.imports[first]
	if !ok || strings.HasPrefix(imp.module, ".") {
		return false
	}
	if imp.name != "" && s.importModule(m, imp.module+"."+imp.name) != nil {
		return false
	}
	return s.importModule(m, imp.module) == nil
}
