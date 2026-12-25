package langjs

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// addUse adds a use with facts about its line: whether the line
// stands in a branch, a loop or an exception handler, and whether its receiver is a name
// of a package.
func (x *rootSearch) addUse(m *sourceModule, u parse.ValueUse, line *sitter.Node) {
	u.Conditional = jsConditional(line)
	if fn := jsWithin(line); fn != nil {
		u.Within = parse.Span(m.file, fn)
	}
	u.ReceiverPackage = u.Receiver != "" && u.ReceiverAt == nil && x.set.packageName(m, u.Receiver)
	x.set.valueUses.uses.Add(u)
}

// jsConditional reports a line that stands in a branch, a loop or an exception handler: an
// ancestor between the line and the next function body, or the top of the file, that the
// grammar calls a conditional, a loop or an exception handler. What lies inside the line
// (a ternary, a short-circuit) is no branch of the line.
func jsConditional(line *sitter.Node) bool {
	for p := line.Parent(); p != nil; p = p.Parent() {
		if aFunction(p) {
			return false
		}
		switch p.Kind() {
		case "if_statement", "switch_statement", "ternary_expression", // conditionals
			"for_statement", "for_in_statement", "while_statement", "do_statement", // loops
			"catch_clause": // exception handlers
			return true
		}
	}
	return false
}

// jsWithin returns the innermost function whose body holds a line: a decorator, a
// parameter and a class header are outside the function they belong to.
func jsWithin(line *sitter.Node) *sitter.Node {
	for at, p := line, line.Parent(); p != nil; at, p = p, p.Parent() {
		if aFunction(p) && sameNode(p.ChildByFieldName("body"), at) {
			return p
		}
	}
	return nil
}

// packageName reports a name, or a member of one, whose leftmost name is an import from
// outside the project: Guarded in @Guarded(AdminGuard), cors in cors.allow.
func (s *moduleSet) packageName(m *sourceModule, name string) bool {
	first := name
	if i := strings.IndexAny(name, ".[("); i >= 0 {
		first = name[:i]
	}
	imp, ok := m.imports[first]
	return ok && s.importModule(m, imp.module) == nil
}

// jsGrammarLiteral reports a literal of the grammar: a text, a number, a constant, a regular
// expression, or an array or an object written in place. A definition in it is a use of
// the collection already.
func jsGrammarLiteral(n *sitter.Node) bool {
	switch n.Kind() {
	case "string", "template_string", "number", "true", "false", "null", "undefined", "regex", "array", "object":
		return true
	}
	return false
}

// noteCallValues reads the values on calls (parse.CallValue): the direct arguments of a
// call made on an object that a use of the collection has as its receiver, and a name of
// such an object handed to a call on another binding of the project. The calls are found
// through the places of the names of those objects, in the index of names that the
// searches keep: where the name starts the chain of a call, is a direct argument, or is
// bound to the result of a call.
func noteCallValues(set *moduleSet, searches []*rootSearch) {
	v := set.valueUses
	objects, names := map[analysis.Span]bool{}, map[string]bool{}
	held := map[string][]analysis.Span{}
	for _, u := range v.uses.Uses {
		if u.ReceiverAt != nil {
			objects[*u.ReceiverAt] = true
			first := u.Receiver
			if i := strings.IndexAny(first, ".[("); i >= 0 {
				first = first[:i]
			}
			names[first] = true
		}
		if u.Value.File != "" {
			held[u.Value.File] = append(held[u.Value.File], u.Value)
		}
	}
	for file := range held {
		slices.SortFunc(held[file], func(a, b analysis.Span) int { return a.StartByte - b.StartByte })
	}
	sorted := slices.Sorted(maps.Keys(names))
	type callAt struct {
		file  string
		start uint
	}
	for _, x := range searches {
		seen := map[callAt]bool{}
		for _, name := range sorted {
			for _, at := range x.named(name) {
				for _, call := range callsAround(at.n) {
					if key := (callAt{at.m.file, call.StartByte()}); !seen[key] {
						seen[key] = true
						func() {
							defer v.uses.Recover(at.m.file)
							x.noteValuesOf(at.m, call, objects, held[at.m.file])
						}()
					}
				}
			}
		}
	}
	slices.SortFunc(v.uses.Values, func(a, b parse.CallValue) int {
		return cmp.Or(strings.Compare(a.Line.File, b.Line.File), a.Line.StartByte-b.Line.StartByte, a.Value.StartByte-b.Value.StartByte)
	})
}

// callsAround returns the calls that a place of a name can have values on: each call of
// the chain that the name starts (app in app.route('/x').get(f)), the call that has the
// name as a direct argument, and the call whose result the name is bound to.
func callsAround(id *sitter.Node) []*sitter.Node {
	var out []*sitter.Node
	at, member := id, false
	for {
		p := at.Parent()
		for p != nil && wrapperKind(p.Kind()) {
			at, p = p, p.Parent()
		}
		if p == nil {
			break
		}
		if p.Kind() == "member_expression" && sameNode(unwrapTS(p.ChildByFieldName("object")), unwrapTS(at)) {
			at, member = p, true
			continue
		}
		if member && (p.Kind() == "call_expression" || p.Kind() == "new_expression") && sameNode(calleeOf(p), unwrapTS(at)) {
			out = append(out, p)
			at = p
			continue
		}
		break
	}
	if p := id.Parent(); p != nil && p.Kind() == "arguments" && p.Parent() != nil {
		out = append(out, p.Parent())
	}
	if p := id.Parent(); p != nil && (p.Kind() == "variable_declarator" && sameNode(p.ChildByFieldName("name"), id) || p.Kind() == "assignment_expression" && sameNode(p.ChildByFieldName("left"), id)) {
		value := p.ChildByFieldName("value")
		if value == nil {
			value = p.ChildByFieldName("right")
		}
		for value != nil && (wrapperKind(value.Kind()) || value.Kind() == "await_expression") {
			value = value.NamedChild(0)
		}
		if value != nil && (value.Kind() == "call_expression" || value.Kind() == "new_expression") {
			out = append(out, value)
		}
	}
	return out
}

// noteValuesOf reads the values on one call.
func (x *rootSearch) noteValuesOf(m *sourceModule, call *sitter.Node, objects map[analysis.Span]bool, held []analysis.Span) {
	list := call.ChildByFieldName("arguments")
	if list == nil || list.Kind() != "arguments" || list.NamedChildCount() == 0 {
		return
	}
	x.noteObjectsToParameters(m, call, list, objects)
	receiver, at := x.callReceiver(m, call)
	if at == nil {
		return
	}
	known := objects[*at]
	for i := uint(0); i < list.NamedChildCount(); i++ {
		a := list.NamedChild(i)
		if a.Kind() == "comment" || jsGrammarLiteral(unwrapTS(a)) || parse.HoldsUse(held, parse.Span(m.file, a)) {
			continue
		}
		value := parse.CallValue{Value: parse.Span(m.file, a), Line: parse.Span(m.file, call), Receiver: receiver, ReceiverAt: at, Conditional: jsConditional(call)}
		if id := unwrapTS(a); id.Kind() == "identifier" {
			if object := x.binding(m, id); object != nil && objects[*object] {
				value.Kind, value.Object = parse.CallValueObject, object
				x.set.valueUses.uses.Values = append(x.set.valueUses.uses.Values, value)
				continue
			}
		}
		if !known {
			continue
		}
		value.Kind = parse.CallValueUnresolved
		if first := jsLeftmostName(a); first != nil && x.set.packageName(m, textNode(first, m.src)) {
			value.Kind = parse.CallValuePackage
		}
		x.set.valueUses.uses.Values = append(x.set.valueUses.uses.Values, value)
	}
}

// noteObjectsToParameters reads a call of one function of the project that passes an
// object of the collection to a parameter: the object is handed over to the parameter's
// binding (parameterBinding), one step.
func (x *rootSearch) noteObjectsToParameters(m *sourceModule, call, list *sitter.Node, objects map[analysis.Span]bool) {
	callee := unwrapTS(calleeOf(call))
	if callee == nil || callee.Kind() != "identifier" || call.Kind() != "call_expression" {
		return
	}
	targets, unclear := x.valueTargets(m, callee)
	if unclear || len(targets) != 1 || !aFunction(targets[0].n) {
		return
	}
	fn := targets[0]
	params := parameterPatterns(fn.n)
	for i := uint(0); i < list.NamedChildCount() && int(i) < len(params); i++ {
		id, p := unwrapTS(list.NamedChild(i)), params[i]
		if id == nil || id.Kind() != "identifier" || p == nil || p.Kind() != "identifier" {
			continue
		}
		object := x.binding(m, id)
		if object == nil || !objects[*object] {
			continue
		}
		param := x.parameterAt(fn.m, fn.n, p)
		if param == nil {
			continue
		}
		x.set.valueUses.uses.Values = append(x.set.valueUses.uses.Values, parse.CallValue{Kind: parse.CallValueObject, Value: parse.Span(m.file, id), Line: parse.Span(m.file, call),
			Receiver: textNode(p, fn.m.src), ReceiverAt: param, Object: object, Conditional: jsConditional(call)})
	}
}

// calledInProject reports whether the project calls a definition: a function or a method
// that a call or new resolves to, also by .call or .apply, a class that new makes. The
// places of its name are those of the index of names, with the names of its imports; they
// are resolved here, for the definitions asked for only. A call of a method of an object
// that is not known can be it (unclear): unknown counts as called. A call inside the
// definition itself does not start it, and neither does a call inside line, the row's own
// line: there the factory call whose result is handed over is the registration.
func calledInProject(set *moduleSet, searches []*rootSearch, def, line analysis.Span) (called bool) {
	m := set.modules[def.File]
	if m == nil {
		return true
	}
	defer func() {
		if recover() != nil {
			called = true // unknown counts as called
		}
	}()
	fn := m.tree.RootNode().NamedDescendantForByteRange(uint(def.StartByte), uint(def.EndByte))
	for fn != nil && (int(fn.StartByte()) != def.StartByte || int(fn.EndByte()) != def.EndByte || !isFunctionNode(fn) && !classNode(fn)) {
		fn = fn.Parent()
	}
	if fn == nil {
		return true
	}
	name, _ := callableName(m, fn)
	if classNode(fn) {
		if id := fn.ChildByFieldName("name"); id != nil {
			name = textNode(id, m.src)
		}
	}
	if name == "" {
		return false // a function written in place has no name to be called by
	}
	for _, x := range searches {
		places := slices.Concat(x.named(name), x.renamed(m, fn, name))
		for _, at := range places {
			if at.m == m && int(at.n.StartByte()) >= def.StartByte && int(at.n.EndByte()) <= def.EndByte {
				continue
			}
			if at.m.file == line.File && int(at.n.StartByte()) >= line.StartByte && int(at.n.EndByte()) <= line.EndByte {
				continue // the call at the row's own line is the registration
			}
			if slices.ContainsFunc(x.callTargets(at), func(t originRef) bool { return t.m == m && sameNode(t.n, fn) }) {
				return true
			}
		}
	}
	return false
}

// calledPlaceKey is one node of one module.
type calledPlaceKey struct {
	m  *sourceModule
	id uintptr
}

// callPlace is what a place of a name calls: nothing when the place is no call.
type callPlace struct{ targets []originRef }

// callTargets gives the definitions that the place of a name calls: a call or new of the
// name, or its .call or .apply. Each place is read once in a scan, at the first question
// that reaches it. A place whose reading fails is not kept, so that every
// question that reaches it fails as before.
func (x *rootSearch) callTargets(at originRef) []originRef {
	key := calledPlaceKey{at.m, at.n.Id()}
	if c, ok := x.callPlaces[key]; ok {
		return c.targets
	}
	c := &callPlace{}
	e := wholeName(at.n)
	for e.Parent() != nil && wrapperKind(e.Parent().Kind()) {
		e = e.Parent()
	}
	if p := e.Parent(); p != nil {
		isCall := (p.Kind() == "call_expression" || p.Kind() == "new_expression") && sameNode(calleeOf(p), unwrapTS(e))
		if p.Kind() == "member_expression" {
			if prop := textNode(p.ChildByFieldName("property"), at.m.src); prop == "call" || prop == "apply" {
				isCall = p.Parent() != nil && p.Parent().Kind() == "call_expression"
			}
		}
		if isCall {
			c.targets, _ = x.valueTargets(at.m, wholeName(at.n))
		}
	}
	if x.callPlaces == nil {
		x.callPlaces = map[calledPlaceKey]*callPlace{}
	}
	x.callPlaces[key] = c
	return c.targets
}
