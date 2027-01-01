package langpy

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file follows a call to the method of a project class, a call of a function with a bare *
// among its parameters, and a call that only an import * resolves (star_imports.go). It only
// adds records: a call is noted with the state at the call while an entry is read as before, and
// the noted calls run when every other record of the report is finished. So nothing that they
// find can change a value, a gap, a limit or a record of the earlier reading. The contract is
// .zazz/specifications/scan/python-reading-repairs.md.

// methodCalls is the limit of calls that one entry follows here. The depth is that of boundHelper.
const methodCalls = 24

// followMethodsOff switches this file off. Only tests set it.
var followMethodsOff bool

type followedMethods struct {
	noted []notedCall
	// starred are the noted calls that go through a star. They run after all others.
	starred []notedCall
	// alone are the calls that no other reader has read (statement_calls.go). They run last.
	alone   []notedCall
	budgets map[budgetOf]*methodBudget
	beyond  []analysis.Span // calls of a name that the search through the stars did not finish
	targets map[callSite]*methodTarget
	facts   *classFacts
}

// budgetOf is one limit of an entry. Each kind of call has its own, with all that runs in them.
type budgetOf struct {
	invocation, what string
	second           bool // a walk has limits of its own
}

// The kinds of calls, as the gap of the limit names them.
const (
	budgetMethods = "methods"
	budgetStars   = "functions of an import *"
	budgetAlone   = "functions in a key, a target or a similar place"
)

type methodBudget struct {
	what        string
	noted, work int           // functions that were noted, and those that were entered
	alone       int           // calls that were noted to be read alone
	cut         *analysis.Gap // the limit at the first call that was left out
}

// notedCall is a call to run later. values are its arguments, and named those with a name.
type notedCall struct {
	flow   *pythonFlow
	call   *sitter.Node
	target methodTarget
	values []pythonValue
	named  []pythonValue
	unread bool // the arguments are read when the call runs
	alone  bool // the whole call is read when it runs; it has no target
}

// methodTarget is the function that a call runs. bound: it gets the object or the class first.
// star: only an import * gives the function or the class.
type methodTarget struct {
	callable    *pythonBoundCallable
	bound, star bool
}

// noteMethod notes a call of a method, or of a function that only a star gives. The flow itself
// does not enter them.
// unread: the earlier reading did not read its arguments.
func (f *pythonFlow) noteMethod(call *sitter.Node, values, named []pythonValue, unread bool) {
	fn := unwrapped(pyField(call, "function"))
	if !f.notes() || fn == nil {
		return
	}
	if t := f.starredFunction(call, fn); t != nil {
		f.note(notedCall{call: call, target: *t, values: values, named: named, unread: unread})
		return
	}
	if fn.Kind() != "attribute" {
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
// unknown. Only the noted call itself goes on. With *args or **kwargs, among the parameters or in
// the call, the function is not followed.
func (f *pythonFlow) bindsKeywordOnly(call *sitter.Node, callable *pythonBoundCallable, values, named []pythonValue) bool {
	params := callable.fn.ChildByFieldName("parameters")
	if params == nil || !strings.Contains(pyText(callable.module, params), "*") {
		return false
	}
	if hasSplat(params) || hasSplat(call.ChildByFieldName("arguments")) {
		f.set.leavesCall(f.invocation)
		return false
	}
	if f.entered == call.Id() {
		return true
	}
	if f.notes() {
		inside := pythonDefinition{callable.module, callable.fn}.key()
		delete(f.stack, inside) // the flow is in the function already, and the noted call is not
		f.note(notedCall{call: call, target: methodTarget{callable: callable}, values: values, named: named})
		f.stack[inside] = true
	} else if !f.repeats { // the first reading noted it
		f.set.leavesCall(f.invocation)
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
func (f *pythonFlow) notes() bool {
	return !followMethodsOff && !f.repeats && f.report != nil && f.route.function == nil && f.invocation.ID != ""
}

// note keeps a call for followMethods. A target that is called with *args or **kwargs is not followed.
func (f *pythonFlow) note(c notedCall) {
	if !c.alone && hasSplat(c.call.ChildByFieldName("arguments")) {
		f.set.leavesCall(f.invocation)
		return
	}
	m := &f.set.methods
	key := budgetOf{f.invocation.ID, budgetMethods, f.route.second}
	switch {
	case c.alone:
		key.what = budgetAlone
	case f.budget != nil && f.budget.what != budgetMethods:
		key.what = f.budget.what
	case c.target.star:
		key.what = budgetStars
	}
	b := m.budget(key)
	count, limit, says := &b.noted, methodCalls, b.functionLimit()
	if c.alone {
		count, limit, says = &b.alone, aloneCalls, aloneLimit
	}
	if *count >= limit || !c.alone && f.depth >= 3 { // a call alone can enter no function
		b.leaveOut(f.module, c.call, says)
		f.set.leavesCall(f.invocation)
		return
	}
	*count++
	s := f.clone()
	s.entered, s.repeats = c.call.Id(), !c.alone
	s.report, s.work, s.lateWork = nil, &b.work, nil
	s.stack, s.inputs = maps.Clone(f.stack), maps.Clone(f.inputs)
	s.entryGaps, s.configuredLogs, s.followed = &[]analysis.Gap{}, &parse.ConfiguredLogging{}, &wsgiFollowed{}
	s.templateUsed, s.sqlWork, s.sqlDepth = nil, nil, 0
	c.flow, s.budget = s, b
	switch b.what {
	case budgetStars:
		m.starred = append(m.starred, c)
	case budgetAlone:
		m.alone = append(m.alone, c)
	default:
		m.noted = append(m.noted, c)
	}
}

// starredFunction returns the function that a call runs when only an import * gives it, or
// gives another one than the import by name that the flow follows.
func (f *pythonFlow) starredFunction(call, fn *sitter.Node) *methodTarget {
	root, _, _ := strings.Cut(pyText(f.module, fn), ".")
	if f.set.staticInvalid[f.module.file+":"+root] {
		return nil
	}
	found := f.set.starredAt(f.module, fn)
	if found.full {
		f.set.methods.beyond = append(f.set.methods.beyond, parse.Span(f.module.file, call))
	}
	if !found.star || found.node == nil || found.node.Kind() != "function_definition" || f.set.staticInvalid[found.module.file+":"+functionName(found.pythonDefinition)] {
		return nil
	}
	if m, key := f.set.resolve(f.module, pyText(f.module, fn), 0); m != nil && m.funcs[key] != nil && m.funcs[key].Id() == found.node.Id() {
		return nil
	}
	return &methodTarget{star: true, callable: &pythonBoundCallable{module: found.module, fn: found.node, open: !found.sure}}
}

// functionLimit is what the gap says when no further function is entered.
func (b *methodBudget) functionLimit() string {
	return fmt.Sprintf("An entry calls more %s than are followed: the limit is %d calls and a depth of 3", b.what, methodCalls)
}

func (b *methodBudget) leaveOut(m *pythonModule, call *sitter.Node, limit string) {
	if b.cut == nil {
		b.cut = &analysis.Gap{Kind: "work_limit", Detail: limit, At: parse.Span(m.file, call)}
	}
}

// followMethods runs the noted calls, also those that they note themselves, and adds the
// records that the entries do not have. Every other record of the report is finished. The calls
// through a star run after the others.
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
	leftOut := func(g analysis.Gap) {
		if !gaps[g] {
			gaps[g] = true
			out.Gaps = append(out.Gaps, g)
		}
	}
	writes := maps.Clone(s.writes)
	// The records without a framework root get the facts that the others have by now.
	bare := &analysis.AnalysisReport{Entries: out.Entries}
	var rooted []*unrootedPath
	for _, u := range out.Uses {
		if unrooted := s.unrooted[u.Path]; unrooted != nil {
			rooted, bare.Uses = append(rooted, unrooted), append(bare.Uses, unrooted.use)
		}
	}
	s.assemblePythonInputs(bare)
	for i, u := range bare.Uses {
		rooted[i].use = u
	}
	var reports []*analysis.AnalysisReport
	added, same := &analysis.AnalysisReport{Entries: out.Entries, InvocationContexts: out.InvocationContexts}, map[string]bool{}
	for i := 0; ; i++ {
		if i == len(s.methods.noted) {
			s.methods.noted, s.methods.starred = append(s.methods.noted, s.methods.starred...), nil
		}
		if i == len(s.methods.noted) {
			s.methods.noted, s.methods.alone = append(s.methods.noted, s.methods.alone...), nil
		}
		if i == len(s.methods.noted) {
			break
		}
		c := s.methods.noted[i]
		s.methods.noted[i] = notedCall{} // its state is not needed again
		if !invocations[c.flow.invocation.ID] {
			continue // a method that was read for a route and gave no record
		}
		if !c.alone && c.flow.budget.work >= methodCalls {
			c.flow.budget.leaveOut(c.flow.module, c.call, c.flow.budget.functionLimit())
			s.leavesCall(c.flow.invocation)
			continue
		}
		again := s.inSecondWalk(c)
		s.differs = false
		reports = append(reports, s.runNoted(c, out.Entries))
		if s.differs {
			s.methods.noted = append(s.methods.noted, again)
		}
	}
	s.dropRoots(out)
	for _, found := range reports {
		s.dropRoots(found)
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
			leftOut(g)
		}
	}
	for _, c := range out.InvocationContexts {
		for _, what := range []string{budgetMethods, budgetStars, budgetAlone} {
			for _, second := range []bool{false, true} {
				if b := s.methods.budgets[budgetOf{c.ID, what, second}]; b != nil && b.cut != nil {
					leftOut(*b.cut)
				}
			}
		}
	}
	if len(s.methods.beyond) > 0 {
		leftOut(analysis.Gap{Kind: "work_limit", Detail: fmt.Sprintf("A name leads through more than %d places of an import *, and its function is not followed", maxImportPlaces), At: s.methods.beyond[0]})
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
			s.leavesCall(c.flow.invocation)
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
	if c.alone {
		f.runAlone(c.call)
		out.Uses = append(out.Uses, f.configuredLogs.Uses()...)
		return out
	}
	if c.target.bound {
		// self or cls. It has no source of its own: what an object holds is not read here.
		values = append([]pythonValue{{unknown: true}}, values...)
	}
	if c.target.callable.open {
		f.openGap(c.call, pyText(f.module, c.call.ChildByFieldName("function")))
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
	object, star := unwrapped(fn.ChildByFieldName("object")), false
	open := false // an import * can give another class
	r, ok := s.receiverOf(m, object, func(m *pythonModule, n *sitter.Node) (pythonDefinition, bool) {
		d, ok := s.boundOnce(m, n)
		open = open || ok && s.replacedHere(m, n)
		return d, ok
	})
	if !ok && s.hasStars {
		r, star = s.receiverOf(m, object, s.starredOnce)
	}
	if !ok && !star {
		return nil
	}
	method := s.methodIn(r.class, name)
	if method.unsure || method.node == nil || r.below && s.overridden(r.class, name, method) {
		return nil
	}
	t := &methodTarget{star: star, callable: &pythonBoundCallable{module: method.module, fn: method.node, open: open || s.ownerOf(r.class).doubt != nil}}
	switch marks := decoratorNames(method.module, method.node); {
	case slices.Contains(marks, analysispacks.PythonStaticMethod):
	case slices.Contains(marks, analysispacks.PythonClassMethod):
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

// lookup finds what a name stands for when it has one binding.
type lookup func(*pythonModule, *sitter.Node) (pythonDefinition, bool)

func (s *pythonSet) boundOnce(m *pythonModule, n *sitter.Node) (pythonDefinition, bool) {
	return s.boundTo(m, n, false)
}

// starredOnce finds a name in a file with an import * too, when only one statement can give it.
func (s *pythonSet) starredOnce(m *pythonModule, n *sitter.Node) (pythonDefinition, bool) {
	if d, ok := s.boundOnce(m, n); ok {
		return d, true
	}
	found := s.starredAt(m, n)
	return found.pythonDefinition, found.sure && found.once
}

func (s *pythonSet) receiverOf(m *pythonModule, object *sitter.Node, look lookup) (methodReceiver, bool) {
	if object == nil {
		return methodReceiver{}, false
	}
	made := pythonDefinition{m, object}
	if object.Kind() != "call" {
		if object.Kind() == "identifier" {
			if bindings := m.bindingsOf(object); len(bindings) == 1 {
				if r, ok := s.receiverParameter(m, bindings[0], pyText(m, object), look); ok {
					return r, true
				}
			}
		}
		d, ok := look(m, object)
		if ok && d.node.Kind() == "class_definition" {
			return methodReceiver{class: d, isClass: true}, true
		}
		if !ok || d.node.Kind() != "call" {
			return methodReceiver{}, false
		}
		made = d
	}
	class, ok := look(made.module, unwrapped(made.node.ChildByFieldName("function")))
	return methodReceiver{class: class}, ok && class.node.Kind() == "class_definition"
}

// receiverParameter reads the class of a parameter: its declared type, or for the first one of
// a method the class around it.
func (s *pythonSet) receiverParameter(m *pythonModule, binding *sitter.Node, name string, look lookup) (methodReceiver, bool) {
	switch binding.Kind() {
	case "typed_parameter", "typed_default_parameter":
		class, ok := s.declaredClass(m, binding.ChildByFieldName("type"), look, 0)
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
		return methodReceiver{class: pythonDefinition{m, class}, isClass: slices.Contains(marks, analysispacks.PythonClassMethod), below: true}, !slices.Contains(marks, analysispacks.PythonStaticMethod)
	}
	return methodReceiver{}, false
}

// declaredClass reads a type that names one class: X, "X", mod.X, Optional[X], X | None and
// Annotated[X, ...].
func (s *pythonSet) declaredClass(m *pythonModule, n *sitter.Node, look lookup, depth int) (pythonDefinition, bool) {
	n = unwrapped(n)
	if n == nil || depth > 8 {
		return pythonDefinition{}, false
	}
	var d pythonDefinition
	ok := false
	switch n.Kind() {
	case "type":
		return s.declaredClass(m, n.NamedChild(0), look, depth+1)
	case "identifier", "attribute":
		if d, ok = look(m, n); ok && (d.node.Kind() == "subscript" || d.node.Kind() == "generic_type") {
			return s.declaredClass(d.module, d.node, look, depth+1) // Dep = Annotated[X, ...]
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
			return s.declaredClass(m, inner, look, depth+1)
		}
	case "binary_operator", "union_type":
		if n.NamedChildCount() == 2 {
			left, right := n.NamedChild(0), n.NamedChild(1)
			if pyText(m, right) == "None" {
				return s.declaredClass(m, left, look, depth+1)
			} else if pyText(m, left) == "None" {
				return s.declaredClass(m, right, look, depth+1)
			}
		}
	}
	return d, ok && d.node.Kind() == "class_definition"
}
