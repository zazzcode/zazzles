package langjs

import (
	"fmt"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// An Express application passed to a function of another module.
//
// `routes(app, db)` in the server file, with `module.exports = (app, db) => {
// app.get(...) }` in the routes file, registers routes on a parameter. The
// parameter is a receiver when a call in a scanned module passes a verified,
// unshadowed module-level receiver at that position, and the callee resolves to
// exactly one function. The rule names no application and no file layout.

// passReceivers marks such parameters before routes are read.
func (s *moduleSet) passReceivers(selected []string) {
	for _, file := range selected {
		m, err := s.load(file)
		if err != nil {
			continue
		}
		if len(m.receivers) == 0 || m.tree.RootNode().HasError() {
			continue
		}
		walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
			fn, args := unwrapTS(call.ChildByFieldName("function")), call.ChildByFieldName("arguments")
			if fn == nil || args == nil || fn.Kind() != "identifier" || callHasSpread(call) {
				return
			}
			for i := uint(0); i < args.NamedChildCount(); i++ {
				arg := args.NamedChild(i)
				if arg.Kind() != "identifier" || !m.receivers[arg.Utf8Text(m.src)] || shadowed(call, arg.Utf8Text(m.src), m.src) {
					continue
				}
				targets := s.functionsOf(m, fn)
				if len(targets) != 1 || targets[0].m == m {
					continue
				}
				tm, target := targets[0].m, targets[0].n
				params := parameterPatterns(target)
				if int(i) >= len(params) || params[i] == nil || params[i].Kind() != "identifier" {
					continue
				}
				name := params[i].Utf8Text(tm.src)
				// A module-level binding of the same name would become a receiver too.
				if topLevelBinding(tm, name) {
					continue
				}
				if tm.passedReceivers == nil {
					tm.passedReceivers = map[uintptr]map[string][]receiverPlace{}
				}
				if tm.passedReceivers[target.Id()] == nil {
					tm.passedReceivers[target.Id()] = map[string][]receiverPlace{}
				}
				place := placeOf(m, fmt.Sprintf("argument:%d", call.StartByte()), call, target)
				if passed := receiverPlaces(m, arg, arg.Utf8Text(m.src)); oneObject(passed) {
					place.object = passed[0].object
				}
				tm.passedReceivers[target.Id()][name] = append(tm.passedReceivers[target.Id()][name], place)
				tm.receivers[name] = true
			}
		})
	}
	for _, file := range selected {
		if m, err := s.load(file); err == nil && !m.tree.RootNode().HasError() {
			s.unreadPasses(m)
		}
	}
}

// unreadPasses adds an unread receiver to a function that gets a verified one in
// another call: a call that passes something else still runs the function.
func (s *moduleSet) unreadPasses(m *sourceModule) {
	add := func(tm *sourceModule, target, at *sitter.Node) {
		for name, places := range tm.passedReceivers[target.Id()] {
			if !slices.ContainsFunc(places, func(p receiverPlace) bool { return p.in == m && encloses(p.at, at) }) {
				tm.passedReceivers[target.Id()][name] = append(places, placeOf(m, fmt.Sprintf("argument:%d", at.StartByte()), at, target))
			}
		}
	}
	for _, parameters := range m.passedReceivers {
		var fn *sitter.Node
		for _, places := range parameters {
			fn = places[0].fn
		}
		calls, others := s.callSites(m, fn)
		for _, at := range append(calls, others...) {
			add(m, fn, at)
		}
	}
	targets := map[string][]originRef{} // by the text of the callee
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		fn := unwrapTS(call.ChildByFieldName("function"))
		root := fn
		if fn != nil && fn.Kind() == "member_expression" {
			root = fn.ChildByFieldName("object")
		}
		if root == nil || root.Kind() != "identifier" || m.imports[root.Utf8Text(m.src)].module == "" {
			return
		}
		text := fn.Utf8Text(m.src)
		if _, known := targets[text]; !known {
			targets[text] = s.functionsOf(m, fn)
		}
		for _, t := range targets[text] {
			if t.m != m && t.m.passedReceivers[t.n.Id()] != nil {
				add(t.m, t.n, call)
			}
		}
	})
}

// instanceMethods lists the functions a handler expression names when the flow's
// own resolution cannot: a member of an object constructed from a class or
// constructor function of the repository (handler.show), or a name bound once,
// inside a function, to such a member (const check = handler.check).
func (s *moduleSet) instanceMethods(m *sourceModule, n *sitter.Node) []originRef {
	member := n
	if n.Kind() == "identifier" {
		defs := s.nameDefs(m, n)
		if len(defs) != 1 || defs[0].imp != nil || defs[0].param != nil || defs[0].ref.n == nil || len(defs[0].ref.fields) > 0 {
			return nil
		}
		if at := defs[0].at; at == nil || at.Parent() == nil || at.Parent().Parent() == nil || at.Parent().Parent().Kind() == "program" {
			return nil // a module-level name is resolved by the flow's own rule
		}
		member = unwrapTS(defs[0].ref.n)
	}
	if member == nil || member.Kind() != "member_expression" {
		return nil
	}
	obj := unwrapTS(member.ChildByFieldName("object"))
	if obj == nil || obj.Kind() != "identifier" {
		return nil
	}
	constructed := false
	for _, d := range s.nameDefs(m, obj) {
		if d.ref.n == nil || unwrapTS(d.ref.n).Kind() != "new_expression" {
			return nil
		}
		constructed = true
	}
	if !constructed {
		return nil
	}
	return s.functionsOf(m, member)
}
