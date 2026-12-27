package langpy

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// This file reads the calls of a statement that no other reader has read, wherever they stand:
// in a key, a slice, an unpacking, a target or a default value. After a statement it looks which
// of its calls were read, so no place is named here. As followed_methods.go does, it only adds:
// for a route such a call is noted and runs when every old record is finished.

// aloneCalls is the limit of calls that one entry reads here. Most of them enter no function of
// the project, as str(i) in a key, and those that do have the limit methodCalls.
const aloneCalls = 256

// openedScopes is how many comprehensions around a call are read for their loop variables.
const openedScopes = 8

// readCalls notes when a call was read: the number of the statement that ran last.
type readCalls struct {
	at  map[uintptr]int
	now int
}

// begin starts a statement, or a part of one that runs by itself, and returns its number.
func (f *pythonFlow) begin() int {
	if f.read == nil {
		f.read = &readCalls{at: map[uintptr]int{}}
	}
	f.read.now++
	return f.read.now
}

// markRead notes that a call is read now.
func (f *pythonFlow) markRead(call *sitter.Node) {
	if f.read != nil {
		f.read.at[call.Id()] = f.read.now
	}
}

// readRest reads the calls in the parts of a statement that were not read since it began.
// before holds the values of the names that the statement itself has set.
func (f *pythonFlow) readRest(since int, before map[string]pythonValue, parts ...*sitter.Node) {
	if followMethodsOff || f.repeats || f.report == nil || f.invocation.ID == "" {
		return
	}
	for _, part := range parts {
		done := uint(0)
		for _, call := range f.module.callsIn(part) {
			if f.read.at[call.Id()] >= since {
				continue
			}
			f.markRead(call) // also a call in one that is noted: that one reads it
			if call.StartByte() >= done {
				done = call.EndByte()
				f.readAlone(call, before)
			}
		}
	}
}

// blockInMatch reads the statements of a match case. The reading of the values takes them as parts
// of one expression, and each statement has its own state before it.
func (f *pythonFlow) blockInMatch(n *sitter.Node) pythonValue {
	var v pythonValue
	for i := uint(0); i < n.NamedChildCount(); i++ {
		part := n.NamedChild(i)
		since, before := f.begin(), f.valuesBefore(part)
		v = pyCombine(v, f.eval(part))
		f.readRest(since, before, part)
	}
	return v
}

// contextPlaces are the numbers with which a record points into its own context.
var contextPlaces = regexp.MustCompile(`"context":\[[0-9,]*\]`)

// apartFromCall is what a record says without the call in the entry that leads to it: its values,
// the conditions around it and its gaps. Two such calls that agree in it need one record. What a
// later step derives from these is left out.
func apartFromCall(u analysis.CandidateUse) string {
	if len(u.CallPath) == 0 {
		return ""
	}
	// The operation itself is named too when an earlier call has run it with the same value.
	ofCall := func(at analysis.Span) bool { return inSpan(at, u.CallPath[0].Span) || at == u.Sink.Span }
	u.ID, u.InvocationContextID, u.Added = "", "", false
	u.InputFacts, u.Components, u.Completeness, u.ControlEdges, u.Check = nil, nil, nil, nil, nil
	u.Dependencies = slices.Clone(u.Dependencies)
	for i, d := range u.Dependencies {
		u.Dependencies[i].Transfers = slices.DeleteFunc(slices.Clone(d.Transfers), func(e analysis.Evidence) bool { return ofCall(e.Span) })
	}
	u.Context = slices.DeleteFunc(slices.Clone(u.Context), func(e analysis.Evidence) bool {
		return ofCall(e.Span) || e.Kind == "helper_definition" || e.Kind == "call_binding" // how other calls were read
	})
	u.Gaps = slices.DeleteFunc(slices.Clone(u.Gaps), func(g analysis.Gap) bool { return ofCall(g.At) })
	text, err := json.Marshal(u)
	if err != nil {
		return ""
	}
	return contextPlaces.ReplaceAllString(string(text), "")
}

// readAlone reads one call with a copy of the state, for its records alone. A function that is
// read on its own exists only when it has a record, so there the call is read at once.
func (f *pythonFlow) readAlone(call *sitter.Node, before map[string]pythonValue) {
	at := f
	if before != nil {
		copy := *f
		copy.env = maps.Clone(f.env)
		maps.Copy(copy.env, before)
		at = &copy
	}
	if f.route.function == nil {
		at.note(notedCall{call: call, alone: true})
		return
	}
	b := f.aloneBudget
	if b.noted >= aloneCalls {
		b.leaveOut(f.module, call)
		return
	}
	b.noted++
	s, uses := at.clone(), len(f.report.Uses)
	s.budget, s.work, s.lateWork, s.inputs = b, &b.work, nil, maps.Clone(f.inputs)
	s.runAlone(call)
	for i := uses; i < len(f.report.Uses); i++ {
		f.report.Uses[i].Added = true
	}
}

// runAlone reads a call that readRest found, and then the calls that this has left in it.
func (f *pythonFlow) runAlone(call *sitter.Node) {
	since := f.begin()
	f.alone = true
	f.openScopes(call)
	f.eval(call)
	f.readRest(since, nil, call)
}

// openScopes gives the names of each lambda and comprehension around a call the values that they
// have at the call.
func (f *pythonFlow) openScopes(call *sitter.Node) {
	holds := func(n *sitter.Node) bool {
		return n != nil && n.StartByte() <= call.StartByte() && call.EndByte() <= n.EndByte()
	}
	var around []*sitter.Node
	deep := 0
	for p := call.Parent(); p != nil && !sameNode(p, f.route.fn) && !(p.Kind() == "function_definition" && holds(p.ChildByFieldName("body"))); p = p.Parent() {
		around = append(around, p)
		if comprehensions[p.Kind()] {
			deep++
		}
	}
	for _, scope := range slices.Backward(around) {
		if scope.Kind() == "lambda" && holds(scope.ChildByFieldName("body")) {
			f.ownNames(scope.ChildByFieldName("parameters"))
		}
		if scope.Kind() == "class_definition" && holds(scope.ChildByFieldName("body")) {
			f.classNames(scope, call)
		}
		if !comprehensions[scope.Kind()] {
			continue
		}
		for i := uint(1); i < scope.NamedChildCount(); i++ {
			c := scope.NamedChild(i)
			if c.Kind() != "for_in_clause" {
				continue
			}
			if holds(c) {
				break
			}
			var items pythonValue
			if deep <= openedScopes {
				quiet := f.clone()
				quiet.report, quiet.work, quiet.repeats, quiet.read = &analysis.AnalysisReport{}, new(int), true, nil
				items = quiet.eval(c.ChildByFieldName("right"))
			} else if f.budget != nil {
				f.budget.leaveOut(f.module, call)
			}
			f.ownNames(c.ChildByFieldName("left"))
			f.loopItems(c.ChildByFieldName("left"), items)
		}
	}
}

// classNames takes the values from outside from the names in a call that the class around it has
// bound before: they are those of the class.
func (f *pythonFlow) classNames(class, call *sitter.Node) {
	f.env = maps.Clone(f.env)
	pyWalk(call, func(n *sitter.Node) {
		if n.Kind() != "identifier" {
			return
		}
		name := pyText(f.module, n)
		if slices.ContainsFunc(f.module.bindingsIn(class, name), func(b *sitter.Node) bool {
			return b.EndByte() <= call.StartByte() || b.Kind() != "assignment" && b.StartByte() < call.StartByte()
		}) {
			f.env[name] = pythonValue{unknown: true}
		}
	})
}

// ownNames opens a scope: the names that it binds no longer have the values from outside.
func (f *pythonFlow) ownNames(binds *sitter.Node) {
	f.env = maps.Clone(f.env)
	pyWalk(binds, func(n *sitter.Node) {
		if n.Kind() == "identifier" && !defaultValue(n) {
			f.env[pyText(f.module, n)] = pythonValue{unknown: true}
		}
	})
}

// defaultValue reports a name in the default value of a parameter.
func defaultValue(n *sitter.Node) bool {
	for at, p := n, n.Parent(); p != nil && p.Kind() != "lambda_parameters"; at, p = p, p.Parent() {
		if p.Kind() == "default_parameter" {
			return !sameNode(p.ChildByFieldName("name"), at)
		}
	}
	return false
}

var comprehensions = map[string]bool{"list_comprehension": true, "set_comprehension": true, "dictionary_comprehension": true, "generator_expression": true}

// valuesBefore returns what the names in a part hold before it runs.
func (f *pythonFlow) valuesBefore(part *sitter.Node) map[string]pythonValue {
	if len(f.module.callsIn(part)) == 0 {
		return nil
	}
	out := map[string]pythonValue{}
	pyWalk(part, func(n *sitter.Node) {
		if n.Kind() == "identifier" {
			if v, ok := f.env[pyText(f.module, n)]; ok {
				out[pyText(f.module, n)] = v
			}
		}
	})
	return out
}

// callsIn returns the calls that run with a part of the code, an outer one before those in it.
// What stands in the body of a function runs when it is called, and a type does not run.
func (m *pythonModule) callsIn(part *sitter.Node) []*sitter.Node {
	if part == nil {
		return nil
	}
	if calls, ok := m.calls[part.Id()]; ok {
		return calls
	}
	var out []*sitter.Node
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		body := uintptr(0)
		switch n.Kind() {
		case "type":
			return
		case "call":
			out = append(out, n)
		case "function_definition":
			if b := n.ChildByFieldName("body"); b != nil {
				body = b.Id()
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Id() != body {
				walk(c)
			}
		}
	}
	walk(part)
	if m.calls == nil {
		m.calls = map[uintptr][]*sitter.Node{}
	}
	m.calls[part.Id()] = out
	return out
}

// followedCall marks what a call runs as followed, so that it gets no entry of its own. What only
// this file reads leaves such an entry as it is: its record comes in addition.
func (f *pythonFlow) followedCall(call *sitter.Node) {
	if !f.alone {
		f.set.followedCall(f.module, call)
	}
}
