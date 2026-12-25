package langpy

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file follows a call to the method of a project class, and a call of a function with a
// bare * among its parameters. It only adds records: a call is noted with the state at the call
// while an entry is read as before, and the noted calls run when every other record of the
// report is finished. So nothing that they find can change a value, a gap, a limit or a record
// of the earlier reading. The contract is .zazz/specifications/scan/python-reading-repairs.md.

// methodCalls is the limit of calls that one entry follows here. The depth is that of boundHelper.
const methodCalls = 24

// followMethodsOff switches this file off. Only tests set it.
var followMethodsOff bool

type followedMethods struct {
	noted   []notedCall
	budgets map[string]*methodBudget // by invocation
	targets map[callSite]*methodTarget
	facts   *classFacts
}

type methodBudget struct {
	noted, work int
	cut         *analysis.Span // the first call that was left out
}

// notedCall is a call to run later. values are its arguments.
type notedCall struct {
	flow   *pythonFlow
	call   *sitter.Node
	target methodTarget
	values []pythonValue
}

// methodTarget is the function that a call runs. bound: it gets the object or the class first.
type methodTarget struct {
	callable *pythonBoundCallable
	bound    bool
}

// noteMethod notes a call of a method that the flow itself does not enter.
func (f *pythonFlow) noteMethod(call *sitter.Node, values []pythonValue) {
	fn := unwrapped(pyField(call, "function"))
	if !f.notes(call) || fn == nil || fn.Kind() != "attribute" {
		return
	}
	object, name := pyField(fn, "object"), pyText(f.module, pyField(fn, "attribute"))
	if object.Kind() == "identifier" && f.env[pyText(f.module, object)].methods[name] != nil {
		return // self of a class that handles a route: the flow enters the method
	}
	if t := f.set.methodCalled(f.module, call); t != nil {
		f.note(notedCall{call: call, target: *t, values: values})
	}
}

// bindsKeywordOnly reports whether the parameters after a bare * are bound by their names. The
// earlier reading stops at such a function, so there the call is noted and its value stays
// unknown. Only the noted call itself goes on.
func (f *pythonFlow) bindsKeywordOnly(call *sitter.Node, callable *pythonBoundCallable, values []pythonValue) bool {
	params := callable.fn.ChildByFieldName("parameters")
	if params == nil || !strings.Contains(pyText(callable.module, params), "*") || hasSplat(params) || hasSplat(call.ChildByFieldName("arguments")) {
		return false
	}
	if f.entered == call.Id() {
		return true
	}
	if f.notes(call) {
		inside := pythonDefinition{callable.module, callable.fn}.key()
		delete(f.stack, inside) // the flow is in the function already, and the noted call is not
		f.note(notedCall{call: call, target: methodTarget{callable: callable}, values: values})
		f.stack[inside] = true
	}
	return false
}

// hasSplat reports *args or **kwargs directly in a list of parameters or arguments.
func hasSplat(list *sitter.Node) bool {
	for i := uint(0); list != nil && i < list.NamedChildCount(); i++ {
		c := list.NamedChild(i)
		if c.Kind() == "typed_parameter" && c.NamedChildCount() > 0 {
			c = c.NamedChild(0)
		}
		if strings.Contains(c.Kind(), "splat") {
			return true
		}
	}
	return false
}

// notes reports a flow whose calls are noted: that of an entry with a route. A function that is
// read on its own already has the records of what it calls, with their parameters from outside.
func (f *pythonFlow) notes(call *sitter.Node) bool {
	return !followMethodsOff && !f.repeats && f.report != nil && f.route.function == nil && f.invocation.ID != "" && !hasSplat(call.ChildByFieldName("arguments"))
}

func (f *pythonFlow) note(c notedCall) {
	m := &f.set.methods
	if m.budgets == nil {
		m.budgets = map[string]*methodBudget{}
	}
	b := m.budgets[f.invocation.ID]
	if b == nil {
		b = &methodBudget{}
		m.budgets[f.invocation.ID] = b
	}
	if b.noted >= methodCalls || f.depth >= 3 {
		b.leaveOut(f.module, c.call)
		return
	}
	b.noted++
	s := f.clone()
	s.entered, s.repeats = c.call.Id(), true
	s.report, s.work, s.lateWork = nil, &b.work, nil
	s.stack, s.inputs = maps.Clone(f.stack), maps.Clone(f.inputs)
	s.entryGaps, s.configuredLogs, s.followed = &[]analysis.Gap{}, &parse.ConfiguredLogging{}, &wsgiFollowed{}
	s.templateUsed, s.sqlWork, s.sqlDepth = nil, nil, 0
	c.flow, s.budget = s, b
	m.noted = append(m.noted, c)
}

func (b *methodBudget) leaveOut(m *pythonModule, call *sitter.Node) {
	if b.cut == nil {
		at := parse.Span(m.file, call)
		b.cut = &at
	}
}

// followMethods runs the noted calls, also those that they note themselves, and adds the
// records that the entries do not have. Every other record of the report is finished.
func (s *pythonSet) followMethods(out *analysis.AnalysisReport) {
	type path struct {
		entry, kind string
		at          analysis.Span
		values      string
	}
	pathOf := func(u analysis.CandidateUse) path {
		values, _ := json.Marshal(u.Dependencies)
		return path{u.EntryID, u.Kind, u.Sink.Span, string(values)}
	}
	invocations, known := map[string]bool{}, map[path]bool{}
	for _, c := range out.InvocationContexts {
		invocations[c.ID] = true
	}
	for _, u := range out.Uses {
		known[pathOf(u)] = true
	}
	gaps := map[analysis.Gap]bool{}
	for _, g := range out.Gaps {
		gaps[g] = true
	}
	writes := maps.Clone(s.writes)
	added, same := &analysis.AnalysisReport{Entries: out.Entries, InvocationContexts: out.InvocationContexts}, map[string]bool{}
	for i := 0; i < len(s.methods.noted); i++ {
		c := s.methods.noted[i]
		s.methods.noted[i] = notedCall{} // its state is not needed again
		if !invocations[c.flow.invocation.ID] {
			continue // a method that was read for a route and gave no record
		}
		if c.flow.budget.work >= methodCalls {
			c.flow.budget.leaveOut(c.flow.module, c.call)
			continue
		}
		found := s.runNoted(c)
		for _, u := range found.Uses {
			text, err := json.Marshal(u)
			if known[pathOf(u)] || err != nil || same[string(text)] {
				continue
			}
			same[string(text)] = true
			u.Added = true
			added.Uses = append(added.Uses, u)
		}
		for _, g := range found.Gaps {
			if !gaps[g] {
				gaps[g] = true
				out.Gaps = append(out.Gaps, g)
			}
		}
	}
	for _, c := range out.InvocationContexts {
		if b := s.methods.budgets[c.ID]; b != nil && b.cut != nil {
			out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", Detail: fmt.Sprintf("An entry calls more methods than are followed: the limit is %d calls and a depth of 3", methodCalls), At: *b.cut})
		}
	}
	s.writes = writes // what the methods store is not linked to a page
	s.linkStorage(added)
	parse.AssembleXSSClaims(added)
	s.assemblePythonInputs(added)
	out.Uses = append(out.Uses, added.Uses...)
}

// runNoted runs one call into a report of its own.
func (s *pythonSet) runNoted(c notedCall) (out *analysis.AnalysisReport) {
	out = &analysis.AnalysisReport{}
	s.completeUses = 0
	defer func() {
		if cause := recover(); cause != nil {
			out.Uses = out.Uses[:s.completeUses]
			out.Gaps = append(out.Gaps, s.failed("following a method", cause, parse.Span(c.flow.module.file, c.call)))
		}
	}()
	f, values := c.flow, c.values
	f.report = out
	if c.target.bound {
		// self or cls. It has no source of its own: what an object holds is not read here.
		values = append([]pythonValue{{unknown: true}}, values...)
	}
	f.boundHelper(c.call, c.target.callable, values)
	out.Uses = append(out.Uses, f.configuredLogs.Uses()...)
	return out
}

// methodCalled returns the method that a call object.name(...) runs, or nil. The object is a
// class, an object that the code makes, a parameter with a declared type, or self or cls.
// Every name on the way has one binding, as in calledDefinition.
func (s *pythonSet) methodCalled(m *pythonModule, call *sitter.Node) *methodTarget {
	site := callSite{m.file, call.StartByte(), call.EndByte()}
	if t, ok := s.methods.targets[site]; ok {
		return t
	}
	if s.methods.targets == nil {
		s.methods.targets = map[callSite]*methodTarget{}
	}
	s.methods.targets[site] = nil
	fn := unwrapped(call.ChildByFieldName("function"))
	name := pyText(m, fn.ChildByFieldName("attribute"))
	r, ok := s.receiverOf(m, unwrapped(fn.ChildByFieldName("object")))
	if !ok {
		return nil
	}
	method := s.methodIn(r.class, name)
	if method.unsure || method.node == nil || s.replaced(r, name, method) {
		return nil
	}
	t := &methodTarget{callable: &pythonBoundCallable{module: method.module, fn: method.node}}
	switch marks := decoratorNames(method.module, method.node); {
	case slices.Contains(marks, "staticmethod"):
	case slices.Contains(marks, "classmethod"):
		t.bound = true
	default:
		t.bound = !r.isClass // Repo.find(repo, x) gives the object itself
	}
	s.methods.targets[site] = t
	return t
}

// methodReceiver is the class that a method is called on. isClass: on the class itself and not
// on an object. below: the class can also be one that extends it.
type methodReceiver struct {
	class          pythonDefinition
	isClass, below bool
}

func (s *pythonSet) receiverOf(m *pythonModule, object *sitter.Node) (methodReceiver, bool) {
	if object == nil {
		return methodReceiver{}, false
	}
	made := pythonDefinition{m, object}
	if object.Kind() != "call" {
		if object.Kind() == "identifier" {
			if bindings := m.bindingsOf(object); len(bindings) == 1 {
				if r, ok := s.receiverParameter(m, bindings[0], pyText(m, object)); ok {
					return r, true
				}
			}
		}
		d, ok := s.boundTo(m, object)
		if ok && d.node.Kind() == "class_definition" {
			return methodReceiver{class: d, isClass: true}, true
		}
		if !ok || d.node.Kind() != "call" {
			return methodReceiver{}, false
		}
		if left := d.node.Parent().ChildByFieldName("left"); scopeAround(d.node) == nil && s.classes().replaced[pyText(d.module, left)] {
			return methodReceiver{}, false // another file can put another object in the module
		}
		made = d
	}
	class, ok := s.boundTo(made.module, unwrapped(made.node.ChildByFieldName("function")))
	return methodReceiver{class: class}, ok && class.node.Kind() == "class_definition"
}

// receiverParameter reads the class of a parameter: its declared type, or for the first one of
// a method the class around it.
func (s *pythonSet) receiverParameter(m *pythonModule, binding *sitter.Node, name string) (methodReceiver, bool) {
	switch binding.Kind() {
	case "typed_parameter", "typed_default_parameter":
		class, ok := s.declaredClass(m, binding.ChildByFieldName("type"))
		if ok && slices.ContainsFunc(s.basesOf(class), func(b classBase) bool { return b.plain && b.name == "Protocol" }) {
			ok = false // a class that fits a protocol does not name it
		}
		return methodReceiver{class: class, below: true}, ok
	case "parameters":
		fn := binding.Parent()
		class := scopeAround(fn)
		if class == nil || class.Kind() != "class_definition" || binding.NamedChildCount() == 0 || pyText(m, binding.NamedChild(0)) != name {
			return methodReceiver{}, false
		}
		marks := decoratorNames(m, fn)
		return methodReceiver{class: pythonDefinition{m, class}, isClass: slices.Contains(marks, "classmethod"), below: true}, !slices.Contains(marks, "staticmethod")
	}
	return methodReceiver{}, false
}

// declaredClass reads a type that names one class: X, "X", mod.X, Optional[X], X | None and
// Annotated[X, ...].
func (s *pythonSet) declaredClass(m *pythonModule, n *sitter.Node) (pythonDefinition, bool) {
	n = unwrapped(n)
	if n == nil {
		return pythonDefinition{}, false
	}
	var d pythonDefinition
	ok := false
	switch n.Kind() {
	case "type":
		return s.declaredClass(m, n.NamedChild(0))
	case "identifier", "attribute":
		if d, ok = s.boundTo(m, n); ok && (d.node.Kind() == "subscript" || d.node.Kind() == "generic_type") {
			return s.declaredClass(d.module, d.node) // Dep = Annotated[X, ...]
		}
	case "string":
		text, _ := pyLiteral(m, n)
		first, rest, dotted := strings.Cut(text, ".")
		if d, ok = s.memberOf(m, first, 0); ok && dotted {
			if d.node.Kind() != "module" || m.bindingIndex().attributes[rest] {
				return pythonDefinition{}, false
			}
			d, ok = s.memberOf(d.module, rest, 0)
		}
	case "generic_type", "subscript":
		head, inner := n.NamedChild(0), n.ChildByFieldName("subscript")
		if inner == nil && n.NamedChildCount() > 1 {
			inner = n.NamedChild(1).NamedChild(0)
		}
		switch s.qualified(m, pyText(m, head)) {
		case "typing.Optional", "typing.Annotated", "typing_extensions.Annotated":
			return s.declaredClass(m, inner)
		}
	case "binary_operator", "union_type":
		if n.NamedChildCount() == 2 {
			left, right := n.NamedChild(0), n.NamedChild(1)
			if pyText(m, right) == "None" {
				return s.declaredClass(m, left)
			} else if pyText(m, left) == "None" {
				return s.declaredClass(m, right)
			}
		}
	}
	return d, ok && d.node.Kind() == "class_definition"
}

// foundMethod is the one definition of a method in a class, or none. unsure: code that is not
// read can give another one.
type foundMethod struct {
	pythonDefinition
	unsure bool
}

type classMember struct{ class, name string }

// methodIn finds the method that an object of exactly this class has.
func (s *pythonSet) methodIn(class pythonDefinition, name string) foundMethod {
	facts, key := s.classes(), classMember{class.key(), name}
	if found, ok := facts.methods[key]; ok {
		return found
	}
	facts.methods[key] = foundMethod{unsure: true} // for a class that extends itself
	found := s.findMethod(class, name)
	facts.methods[key] = found
	return found
}

func (s *pythonSet) findMethod(class pythonDefinition, name string) foundMethod {
	m, unsure := class.module, foundMethod{unsure: true}
	if s.openClass(class) || declaresName(m, class.node, name) {
		return unsure
	}
	if own := m.bindingsIn(class.node, name); len(own) > 0 {
		d := pythonDefinition{m, own[0]}
		if len(own) == 1 && d.node.Kind() == "function_definition" && standsIn(d.node, class.node) && s.keepsCode(d) {
			return foundMethod{pythonDefinition: d}
		}
		return unsure
	}
	var found foundMethod
	for _, b := range s.basesOf(class) {
		switch {
		case b.class.node != nil:
			next := s.methodIn(b.class, name)
			if !b.certain || next.unsure || found.node != nil && next.node != nil && found.key() != next.key() {
				return unsure // two bases with a method each: their order alone does not decide
			}
			if found.node == nil {
				found = next
			}
		case found.node == nil && !b.plain:
			return unsure // a package can have it too
		}
	}
	return found
}

// standsIn reports a function that is a statement of the class itself, and of no if or try in it.
func standsIn(fn, class *sitter.Node) bool {
	at := fn.Parent()
	if at != nil && at.Kind() == "decorated_definition" {
		at = at.Parent()
	}
	return at != nil && at.Id() == class.ChildByFieldName("body").Id()
}

// declaresName reports a field name: type without a value in the class. An object gets it later.
func declaresName(m *pythonModule, class *sitter.Node, name string) bool {
	body := class.ChildByFieldName("body")
	for i := uint(0); body != nil && i < body.NamedChildCount(); i++ {
		if c := body.NamedChild(i); c.Kind() == "expression_statement" && c.NamedChildCount() > 0 && declaresOnly(c.NamedChild(0)) &&
			pyText(m, c.NamedChild(0).ChildByFieldName("left")) == name {
			return true
		}
	}
	return false
}

// keepsCode reports a function or class whose marks are all known to run its own code.
func (s *pythonSet) keepsCode(d pythonDefinition) bool {
	return !slices.ContainsFunc(decoratorNames(d.module, d.node), func(mark string) bool {
		switch mark {
		case "staticmethod", "classmethod":
			return false
		}
		switch q := s.qualified(d.module, mark); q {
		case "functools.cache", "functools.lru_cache", "functools.total_ordering":
			return false
		default:
			root := strings.Split(q, ".")[0]
			return root != "abc" && root != "typing" && root != "contextlib" && root != "dataclasses"
		}
	})
}

// openClass reports a class whose code, or that of a project base, can decide at run time what a
// name of it is or what making an object gives: then no method of it is certain.
func (s *pythonSet) openClass(class pythonDefinition) bool {
	facts, key := s.classes(), class.key()
	if open, ok := facts.open[key]; ok {
		return open
	}
	facts.open[key] = false // for a class that extends itself
	m := class.module
	// A class in a function can use the values of that function, which are not read here.
	open := m.bindingIndex().dynamic || scopeAround(class.node) != nil || !s.keepsCode(class) || len(m.bindingsIn(class.node, "__new__")) > 0 || len(m.bindingsIn(class.node, "__getattribute__")) > 0
	for _, b := range s.basesOf(class) {
		open = open || (b.meta || b.made) && !b.plain || b.class.node != nil && s.openClass(b.class)
	}
	facts.open[key] = open
	return open
}

// classBase is one base of a class: a class of the project, or a name that is not one. plain: it
// has no methods that code calls. meta: it is no base but the metaclass, or another named argument,
// which can change every method.
type classBase struct {
	class       pythonDefinition
	name        string
	plain, meta bool
	// made: the base is no name but the result of a call, which can be anything.
	made bool
	// certain: the name has one binding. Without it the class only counts as one that can extend.
	certain bool
	// outside: the base is certainly a class of a package or of the language.
	outside bool
}

func (s *pythonSet) basesOf(class pythonDefinition) []classBase {
	var out []classBase
	m, list := class.module, class.node.ChildByFieldName("superclasses")
	for i := uint(0); list != nil && i < list.NamedChildCount(); i++ {
		n := list.NamedChild(i)
		if n.Kind() == "comment" {
			continue
		}
		if n.Kind() == "keyword_argument" {
			value := n.ChildByFieldName("value")
			constant := value != nil && (value.Kind() == "true" || value.Kind() == "false" || value.Kind() == "none")
			out = append(out, classBase{meta: true, plain: constant || strings.HasPrefix(s.qualified(m, pyText(m, value)), "abc.")})
			continue
		}
		if n.Kind() == "subscript" {
			n = n.ChildByFieldName("value") // Generic[T]
		}
		if d, ok := s.definition(m, n); ok && d.node.Kind() == "class_definition" {
			one, sure := s.boundTo(m, n)
			out = append(out, classBase{class: d, certain: sure && one.key() == d.key()})
			continue
		}
		text := pyText(m, n)
		made := n.Kind() != "identifier" && n.Kind() != "attribute"
		if made {
			text = pyText(m, n.ChildByFieldName("function"))
		}
		q := s.qualified(m, text)
		if q == "" {
			q = text
		}
		out = append(out, classBase{name: q[strings.LastIndexByte(q, '.')+1:], made: made, outside: !made && s.outsideBase(m, n, q != text),
			plain: text == "object" || q == "collections.namedtuple" || plainBases[strings.Split(q, ".")[0]]})
	}
	return out
}

// outsideBase reports a base that is certainly a class of a package or of the language: a name
// that is imported once from no file of the project, a name that nothing binds, or what a call of
// a package gave that got no class of the project: Base = declarative_base(), db.Model.
func (s *pythonSet) outsideBase(m *pythonModule, n *sitter.Node, imported bool) bool {
	dotted := n.Kind() == "attribute"
	for n.Kind() == "attribute" {
		n = n.ChildByFieldName("object")
	}
	if n.Kind() != "identifier" || (pyLine{f: &pythonFlow{module: m}}).bindings().Opened(0) {
		return false
	}
	named := m.bindingsIn(nil, pyText(m, n))
	if len(named) != 1 {
		return len(named) == 0 && !dotted
	}
	if imported {
		return true
	}
	d, ok := s.boundTo(m, n)
	if !ok || d.node.Kind() != "call" || s.qualified(d.module, pyText(d.module, d.node.ChildByFieldName("function"))) == "" {
		return false
	}
	project := false
	pyWalk(d.node.ChildByFieldName("arguments"), func(a *sitter.Node) {
		given, ok := s.definition(d.module, a)
		project = project || ok && given.node.Kind() == "class_definition"
	})
	return !project
}

// classFacts are the classes of the project outside its tests, and what its code writes to them.
type classFacts struct {
	methods map[classMember]foundMethod
	open    map[string]bool // see openClass
	// below keeps whether a class below one can have another method; see replacedBelow.
	below map[classMember]bool
	// extends are the classes below a class, by its key, and below the name of a package's class,
	// which can be a file of the project that was not found.
	extends, named map[string][]pythonDefinition
	// loose are the classes with a base that is not known: it can be any class.
	loose []pythonDefinition
	// written are the names of attributes that any file sets on an object, and replaced those
	// that it sets on another one than self.
	written, replaced map[string]bool
	// unread are the files that the parser could not read whole. anything: a class can exist that
	// no statement shows.
	unread   []*pythonModule
	anything bool
}

func (s *pythonSet) classes() *classFacts {
	if s.methods.facts != nil {
		return s.methods.facts
	}
	facts := &classFacts{methods: map[classMember]foundMethod{}, open: map[string]bool{}, below: map[classMember]bool{}, extends: map[string][]pythonDefinition{},
		named: map[string][]pythonDefinition{}, written: map[string]bool{}, replaced: map[string]bool{}}
	s.methods.facts = facts
	for _, file := range s.files {
		m := s.modules[file]
		if testCode(file) || !strings.HasSuffix(file, ".py") {
			continue
		}
		if m == nil {
			facts.anything = true
			continue
		}
		if m.tree.RootNode().HasError() {
			facts.unread = append(facts.unread, m)
		}
		maps.Copy(facts.written, m.bindingIndex().attributes)
		pyWalk(m.tree.RootNode(), func(n *sitter.Node) { facts.read(s, m, n) })
	}
	return facts
}

func (facts *classFacts) read(s *pythonSet, m *pythonModule, n *sitter.Node) {
	switch n.Kind() {
	case "class_definition":
		class := pythonDefinition{m, n}
		loose := false
		for _, b := range s.basesOf(class) {
			if b.class.node != nil {
				facts.extends[b.class.key()] = append(facts.extends[b.class.key()], class)
			} else if !b.meta {
				facts.named[b.name] = append(facts.named[b.name], class)
			}
			loose = loose || !b.certain && !b.outside && !b.plain && !b.meta
		}
		if loose {
			facts.loose = append(facts.loose, class)
		}
	case "assignment":
		pyWalk(n.ChildByFieldName("left"), func(t *sitter.Node) {
			if t.Kind() == "attribute" && pyText(m, t.ChildByFieldName("object")) != "self" {
				facts.replaced[pyText(m, t.ChildByFieldName("attribute"))] = true
			}
		})
	case "call":
		args := pyArgs(n)
		switch name := pyText(m, n.ChildByFieldName("function")); {
		case name == "type" && len(args) == 3:
			facts.anything = true
		case name == "setattr" && len(args) > 1:
			if name, ok := pyLiteral(m, args[1]); ok {
				facts.written[name], facts.replaced[name] = true, true
			} else if d, ok := s.definition(m, args[0]); ok && d.node.Kind() == "class_definition" {
				facts.open[d.key()] = true
			}
		}
	}
}

// replaced reports a method that other code can put in the place of this one: an assignment in
// any file, or for an object of a class below, the method that this class has.
func (s *pythonSet) replaced(r methodReceiver, name string, method foundMethod) bool {
	facts := s.classes()
	if facts.written[name] || facts.written[functionName(r.class)] {
		return true
	}
	if !r.below {
		return false
	}
	key := classMember{r.class.key(), name}
	other, ok := facts.below[key]
	if !ok {
		other = s.replacedBelow(r.class, name, method)
		facts.below[key] = other
	}
	return other
}

// replacedBelow reports that a class below can exist that has not certainly the same method.
func (s *pythonSet) replacedBelow(class pythonDefinition, name string, method foundMethod) bool {
	facts := s.classes()
	if facts.anything || slices.ContainsFunc(facts.unread, func(m *pythonModule) bool { return strings.Contains(string(m.src), name) }) {
		return true
	}
	// The classes that certainly extend it have the same method, and those that can extend it
	// have none of their own, also not from another base.
	seen, next := map[string]bool{class.key(): true}, slices.Clone(facts.extends[class.key()])
	for i := 0; i < len(next); i++ {
		if d := next[i]; !seen[d.key()] {
			seen[d.key()] = true
			next = append(next, facts.extends[d.key()]...)
			if other := s.methodIn(d, name); other.unsure || other.node == nil || other.key() != method.key() {
				return true
			}
		}
	}
	return s.anyHas(slices.Concat(facts.loose, facts.named[functionName(class)]), seen, name, method)
}

// anyHas reports a class of the list, or below one, with a method of this name that is another.
func (s *pythonSet) anyHas(list []pythonDefinition, seen map[string]bool, name string, method foundMethod) bool {
	facts := s.classes()
	for i := 0; i < len(list); i++ {
		d := list[i]
		if seen[d.key()] {
			continue
		}
		seen[d.key()] = true
		list = append(list, facts.extends[d.key()]...)
		if len(d.module.bindingsIn(d.node, name)) > 0 && d.key() != (pythonDefinition{method.module, scopeAround(method.node)}).key() {
			return true
		}
		for _, b := range s.basesOf(d) {
			if b.class.node != nil {
				if other := s.methodIn(b.class, name); other.node != nil && other.key() != method.key() {
					return true
				}
			}
		}
	}
	return false
}
