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

// notedCall is a call to run later. values are its arguments, and named those with a name.
type notedCall struct {
	flow   *pythonFlow
	call   *sitter.Node
	target methodTarget
	values []pythonValue
	named  []pythonValue
	unread bool // the arguments are read when the call runs
}

// methodTarget is the function that a call runs. bound: it gets the object or the class first.
type methodTarget struct {
	callable *pythonBoundCallable
	bound    bool
}

// noteMethod notes a call of a method that the flow itself does not enter.
// unread: the earlier reading did not read its arguments.
func (f *pythonFlow) noteMethod(call *sitter.Node, values, named []pythonValue, unread bool) {
	fn := unwrapped(pyField(call, "function"))
	if !f.notes(call) || fn == nil || fn.Kind() != "attribute" {
		return
	}
	object, name := pyField(fn, "object"), pyText(f.module, pyField(fn, "attribute"))
	if object.Kind() == "identifier" && f.env[pyText(f.module, object)].methods[name] != nil {
		return // self of a class that handles a route: the flow enters the method
	}
	if t := f.set.methodCalled(f.module, call); t != nil {
		f.note(notedCall{call: call, target: *t, values: values, named: named, unread: unread})
	}
}

// bindsKeywordOnly reports whether the parameters after a bare * are bound by their names. The
// earlier reading stops at such a function, so there the call is noted and its value stays
// unknown. Only the noted call itself goes on.
func (f *pythonFlow) bindsKeywordOnly(call *sitter.Node, callable *pythonBoundCallable, values, named []pythonValue) bool {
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
		f.note(notedCall{call: call, target: methodTarget{callable: callable}, values: values, named: named})
		f.stack[inside] = true
	}
	return false
}

// keywordValue is the value of a named argument. For a noted call it was read before.
func (f *pythonFlow) keywordValue(call, value *sitter.Node, named []pythonValue) pythonValue {
	if f.entered == call.Id() {
		args, at := call.ChildByFieldName("arguments"), 0
		for i := uint(0); i < args.NamedChildCount(); i++ {
			if a := args.NamedChild(i); a.Kind() == "keyword_argument" {
				if a.ChildByFieldName("value").Id() == value.Id() && at < len(named) {
					return named[at]
				}
				at++
			}
		}
	}
	return f.eval(value)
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
		entry, kind   string
		at            analysis.Span
		values, calls string
	}
	pathOf := func(u analysis.CandidateUse) path {
		values, _ := json.Marshal(u.Dependencies)
		return path{u.EntryID, u.Kind, u.Sink.Span, string(values), analysis.CallPathKey(u.CallPath)}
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
		found := s.runNoted(c, out.Entries)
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

// runNoted runs one call into a report of its own. Only an uncertain import in it changes the
// entry: the limit is for all that the entry does, and its old records get it too.
func (s *pythonSet) runNoted(c notedCall, entries []analysis.EntryPoint) (out *analysis.AnalysisReport) {
	out = &analysis.AnalysisReport{}
	s.completeUses = 0
	defer func() {
		if cause := recover(); cause != nil {
			out.Uses = out.Uses[:min(s.completeUses, len(out.Uses))]
			out.Gaps = append(out.Gaps, s.failed("following a method", cause, parse.Span(c.flow.module.file, c.call)))
		}
		for _, g := range *c.flow.entryGaps {
			if i := slices.IndexFunc(entries, func(e analysis.EntryPoint) bool { return e.ID == c.flow.invocation.EntryID }); i >= 0 && uncertainImport(g) {
				entries[i].Gaps = pythonMergeGaps(entries[i].Gaps, []analysis.Gap{g})
			}
		}
	}()
	if f := c.flow; c.unread {
		// Only now, because reading them marks what they call as followed. Only the values count.
		work := f.work
		f.report, f.work = &analysis.AnalysisReport{}, new(int)
		_, c.values, _, _, c.named = f.callArgumentsKW(c.call)
		f.work, f.configuredLogs, s.completeUses = work, &parse.ConfiguredLogging{}, 0
	}
	f, values := c.flow, c.values
	f.report = out
	if c.target.bound {
		// self or cls. It has no source of its own: what an object holds is not read here.
		values = append([]pythonValue{{unknown: true}}, values...)
	}
	f.boundHelper(c.call, c.target.callable, values, c.named...)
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
	if method.unsure || method.node == nil || r.below && s.overridden(r.class, name, method) {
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
		d, ok := s.boundTo(m, object, false)
		if ok && d.node.Kind() == "class_definition" {
			return methodReceiver{class: d, isClass: true}, true
		}
		if !ok || d.node.Kind() != "call" {
			return methodReceiver{}, false
		}
		made = d
	}
	class, ok := s.boundTo(made.module, unwrapped(made.node.ChildByFieldName("function")), false)
	return methodReceiver{class: class}, ok && class.node.Kind() == "class_definition"
}

// receiverParameter reads the class of a parameter: its declared type, or for the first one of
// a method the class around it.
func (s *pythonSet) receiverParameter(m *pythonModule, binding *sitter.Node, name string) (methodReceiver, bool) {
	switch binding.Kind() {
	case "typed_parameter", "typed_default_parameter":
		class, ok := s.declaredClass(m, binding.ChildByFieldName("type"), 0)
		if ok && slices.ContainsFunc(s.basesOf(class), func(b classBase) bool { return b.kind == harmlessBase && b.name == "Protocol" }) {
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
func (s *pythonSet) declaredClass(m *pythonModule, n *sitter.Node, depth int) (pythonDefinition, bool) {
	n = unwrapped(n)
	if n == nil || depth > 8 {
		return pythonDefinition{}, false
	}
	var d pythonDefinition
	ok := false
	switch n.Kind() {
	case "type":
		return s.declaredClass(m, n.NamedChild(0), depth+1)
	case "identifier", "attribute":
		if d, ok = s.boundTo(m, n, false); ok && (d.node.Kind() == "subscript" || d.node.Kind() == "generic_type") {
			return s.declaredClass(d.module, d.node, depth+1) // Dep = Annotated[X, ...]
		}
	case "string":
		text, _ := pyLiteral(m, n)
		first, rest, dotted := strings.Cut(text, ".")
		if d, ok = s.memberOf(m, first, 0, false); ok && dotted {
			if d.node.Kind() != "module" {
				return pythonDefinition{}, false
			}
			d, ok = s.memberOf(d.module, rest, 0, false)
		}
	case "generic_type", "subscript":
		head, inner := n.NamedChild(0), n.ChildByFieldName("subscript")
		if inner == nil && n.NamedChildCount() > 1 {
			inner = n.NamedChild(1).NamedChild(0)
		}
		switch s.qualified(m, pyText(m, head)) {
		case "typing.Optional", "typing.Annotated", "typing_extensions.Annotated":
			return s.declaredClass(m, inner, depth+1)
		}
	case "binary_operator", "union_type":
		if n.NamedChildCount() == 2 {
			left, right := n.NamedChild(0), n.NamedChild(1)
			if pyText(m, right) == "None" {
				return s.declaredClass(m, left, depth+1)
			} else if pyText(m, left) == "None" {
				return s.declaredClass(m, right, depth+1)
			}
		}
	}
	return d, ok && d.node.Kind() == "class_definition"
}
