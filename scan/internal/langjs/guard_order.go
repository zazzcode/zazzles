package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
)

// What guards an Express route: a registration on the same application or router
// that runs before it, or one on a receiver that mounts this router, before the
// mount. Two receivers of one file have nothing to do with each other otherwise.

// receiverPlace is a receiver where a module makes it, and the call through which
// code works on it: the call itself, or for a parameter the call that passes the
// receiver to the function.
type receiverPlace struct {
	object string        // file and name of the receiver
	in     *sourceModule // the module of at
	at     *sitter.Node
}

func placeOf(m *sourceModule, name string, at *sitter.Node) receiverPlace {
	return receiverPlace{m.file + ":" + name, m, at}
}

// receiverPlaces lists what the receiver name means at call. It is empty when the
// name is no verified receiver there.
func receiverPlaces(m *sourceModule, call *sitter.Node, name string) []receiverPlace {
	switch {
	case !m.receivers[name]:
		return nil
	case !shadowed(call, name, m.src):
		return []receiverPlace{placeOf(m, name, call)}
	default:
		return parameterReceivers(m, call, name)
	}
}

// receiverCall is one use call on a verified receiver.
type receiverCall struct {
	call   *sitter.Node
	places []receiverPlace
}

// useCalls lists the use calls of the module, in the order of the walk.
func (m *sourceModule) useCalls() []receiverCall {
	if m.usesRead {
		return m.uses
	}
	m.usesRead = true
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		fn, name := memberCall(call)
		if name == nil || name.Utf8Text(m.src) != "use" {
			return
		}
		on := registrationReceiver(m.src, fn.ChildByFieldName("object"))
		receiver := on.Utf8Text(m.src)
		if d := on.Parent(); on.Kind() == "call_expression" {
			// const r = express.Router().use(login)
			for d != nil && d.Kind() != "variable_declarator" && d.Kind() != "statement_block" {
				d = d.Parent()
			}
			if d != nil && d.Kind() == "variable_declarator" {
				receiver = textNode(d.ChildByFieldName("name"), m.src)
			}
		}
		if places := receiverPlaces(m, call, receiver); len(places) > 0 {
			m.uses = append(m.uses, receiverCall{call, places})
		}
	})
	return m.uses
}

// mountsOf lists the use calls that get the named router, in any argument.
func (m *sourceModule) mountsOf(router string) []receiverCall {
	if m.mounts == nil {
		m.mounts = map[string][]receiverCall{}
		for _, use := range m.useCalls() {
			seen := map[string]bool{}
			var walk func(*sitter.Node)
			walk = func(n *sitter.Node) {
				if n.Kind() == "identifier" {
					for _, p := range receiverPlaces(m, n, n.Utf8Text(m.src)) {
						if !seen[p.object] {
							seen[p.object] = true
							m.mounts[p.object] = append(m.mounts[p.object], use)
						}
					}
				}
				for i := uint(0); i < n.NamedChildCount(); i++ {
					walk(n.NamedChild(i))
				}
			}
			walk(use.call.ChildByFieldName("arguments"))
		}
	}
	return m.mounts[router]
}

// maxMountDepth bounds routers that are mounted on routers.
const maxMountDepth = 4

// usesBefore lists the use calls that guard the registration at target on the
// named receiver.
func (s *moduleSet) usesBefore(m *sourceModule, target *sitter.Node, receiver string) []receiverCall {
	var out []receiverCall
	places := receiverPlaces(m, target, receiver)
	for _, c := range m.useCalls() {
		if runsBefore(c.call, target) && s.guardsPlaces(m, c, target, places, maxMountDepth) {
			out = append(out, c)
		}
	}
	return out
}

// usesPerhapsBefore lists the use calls on the named receiver that stand before
// the registration but do not surely run before it: in a condition, in a callback,
// or in a function whose call is later or not known.
func (s *moduleSet) usesPerhapsBefore(m *sourceModule, target *sitter.Node, receiver string) []receiverCall {
	var out []receiverCall
	places := receiverPlaces(m, target, receiver)
	for _, c := range m.useCalls() {
		if runsBefore(c.call, target) && c.sharesObject(places) && !s.guardsPlaces(m, c, target, places, maxMountDepth) {
			out = append(out, c)
		}
	}
	return out
}

func (c receiverCall) sharesObject(places []receiverPlace) bool {
	for _, p := range places {
		for _, q := range c.places {
			if p.object == q.object {
				return true
			}
		}
	}
	return false
}

func (s *moduleSet) guardsPlaces(m *sourceModule, c receiverCall, target *sitter.Node, places []receiverPlace, depth int) bool {
	for _, p := range places {
		if !c.before(m, target, p) && !s.guardsMounts(m, c, p.object, depth) {
			return false
		}
	}
	return len(places) > 0
}

// before reports that c works on the receiver of the place p of target, earlier.
func (c receiverCall) before(m *sourceModule, target *sitter.Node, p receiverPlace) bool {
	for _, q := range c.places {
		switch {
		case q.object != p.object || q.in != p.in:
		case sameNode(q.at, p.at):
			if m.runsFirst(c.call, target, 0) {
				return true
			}
		case q.in.runsFirst(q.at, p.at, 0) && (sameNode(q.at, c.call) || !conditionalWithin(c.call, enclosingFunction(c.call))):
			return true
		}
	}
	return false
}

// guardsMounts reports that c runs before every mount of the router in this file.
// Below a mount path the paths of both receivers differ, so a use call that has a
// path of its own is not taken over.
func (s *moduleSet) guardsMounts(m *sourceModule, c receiverCall, router string, depth int) bool {
	if depth == 0 {
		return false
	}
	mounts := m.mountsOf(router)
	for _, mount := range mounts {
		if s.limitedToPath(m, c) && s.limitedToPath(m, mount) || !s.guardsPlaces(m, c, mount.call, mount.places, depth-1) {
			return false
		}
	}
	return len(mounts) > 0
}

func (s *moduleSet) limitedToPath(m *sourceModule, c receiverCall) bool {
	path, read := s.usePath(m, c.call)
	return read != noPath && path != "/" && path != "*"
}

// runsFirst reports that a always runs, and before b. A call in a condition, in a
// loop, or in a function whose call is not known, does not always run. A function
// that the code calls by its name runs at that call.
func (m *sourceModule) runsFirst(a, b *sitter.Node, depth int) bool {
	if depth > 4 {
		return false
	}
	for p := a.Parent(); p != nil; p = p.Parent() {
		if p.StartByte() <= b.StartByte() && b.EndByte() <= p.EndByte() {
			if conditional(p) && !sameBranch(p, a, b) {
				return false
			}
			break
		}
		if conditional(p) {
			return false
		}
		if scopeFunction(p) {
			for _, site := range m.callsOf(p) {
				if m.runsFirst(site, b, depth+1) {
					return true
				}
			}
			return false
		}
	}
	// The function around b that a is not in runs where it is called.
	var around *sitter.Node
	for p := b.Parent(); p != nil && !(p.StartByte() <= a.StartByte() && a.EndByte() <= p.EndByte()); p = p.Parent() {
		if scopeFunction(p) {
			around = p
		}
	}
	if sites := m.callsOf(around); len(sites) > 0 {
		for _, site := range sites {
			if !m.runsFirst(a, site, depth+1) {
				return false
			}
		}
		return true
	}
	return runsBefore(a, b)
}

func conditional(n *sitter.Node) bool {
	switch n.Kind() {
	case "if_statement", "ternary_expression", "switch_statement", "catch_clause", "for_statement", "for_in_statement", "while_statement", "do_statement":
		return true
	case "binary_expression": // production && app.use(login)
		return true
	}
	return false
}

// sameBranch reports that one part of a condition holds both nodes.
func sameBranch(condition, a, b *sitter.Node) bool {
	for i := uint(0); i < condition.NamedChildCount(); i++ {
		c := condition.NamedChild(i)
		if c.StartByte() <= a.StartByte() && a.EndByte() <= c.EndByte() {
			return c.StartByte() <= b.StartByte() && b.EndByte() <= c.EndByte()
		}
	}
	return false
}

// callsOf lists the calls of a function by its own name.
func (m *sourceModule) callsOf(fn *sitter.Node) []*sitter.Node {
	if fn == nil {
		return nil
	}
	name := fn.ChildByFieldName("name")
	if d := fn.Parent(); isFunction(fn) && d != nil && d.Kind() == "variable_declarator" {
		name = d.ChildByFieldName("name")
	}
	if name == nil || fn.Kind() == "method_definition" {
		return nil
	}
	if m.callsByName == nil {
		m.callsByName = map[string][]*sitter.Node{}
		walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
			if callee := call.ChildByFieldName("function"); callee != nil && callee.Kind() == "identifier" {
				text := callee.Utf8Text(m.src)
				m.callsByName[text] = append(m.callsByName[text], call)
			}
		})
	}
	return m.callsByName[name.Utf8Text(m.src)]
}
