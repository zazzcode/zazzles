package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
)

// What guards an Express route: a registration on the same application or router
// that runs before it, or one on a receiver that mounts this router, before the
// mount. Two receivers of one file have nothing to do with each other otherwise.

// receiverPlace is a receiver at module level, and the call through which code
// works on it: the call itself, or for a parameter the call that passes the
// receiver to the function.
type receiverPlace struct {
	object string
	at     *sitter.Node
}

// receiverPlaces lists what the receiver name means at call. It is empty when the
// name is no verified receiver there.
func receiverPlaces(m *sourceModule, call *sitter.Node, name string) []receiverPlace {
	switch {
	case !m.receivers[name]:
		return nil
	case !shadowed(call, name, m.src):
		return []receiverPlace{{name, call}}
	default:
		return parameterReceivers(m, call, name)
	}
}

// receiverCall is one use call on a verified receiver.
type receiverCall struct {
	call   *sitter.Node
	args   []*sitter.Node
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
		receiver := registrationReceiver(m.src, fn.ChildByFieldName("object")).Utf8Text(m.src)
		if places := receiverPlaces(m, call, receiver); len(places) > 0 {
			m.uses = append(m.uses, receiverCall{call, namedArgs(call.ChildByFieldName("arguments")), places})
		}
	})
	return m.uses
}

// maxMountDepth bounds routers that are mounted on routers.
const maxMountDepth = 4

// usesBefore lists the use calls that guard the registration at target on the
// named receiver.
func (m *sourceModule) usesBefore(target *sitter.Node, receiver string) []receiverCall {
	var out []receiverCall
	places := receiverPlaces(m, target, receiver)
	for _, c := range m.useCalls() {
		if runsBefore(c.call, target) && m.guardsPlaces(c, target, places, maxMountDepth) {
			out = append(out, c)
		}
	}
	return out
}

func (m *sourceModule) guardsPlaces(c receiverCall, target *sitter.Node, places []receiverPlace, depth int) bool {
	for _, p := range places {
		if !c.before(target, p) && !m.guardsMounts(c, p.object, depth) {
			return false
		}
	}
	return len(places) > 0
}

// before reports that c works on the receiver of the place p of target, earlier.
func (c receiverCall) before(target *sitter.Node, p receiverPlace) bool {
	for _, q := range c.places {
		if q.object != p.object {
			continue
		}
		if sameNode(q.at, p.at) && runsBefore(c.call, target) || runsBefore(q.at, p.at) {
			return true
		}
	}
	return false
}

// guardsMounts reports that c runs before every mount of the router in this file.
// Below a mount path the paths of both receivers differ, so a use call that has a
// path of its own is not taken over.
func (m *sourceModule) guardsMounts(c receiverCall, router string, depth int) bool {
	if depth == 0 {
		return false
	}
	found := false
	for _, mount := range m.useCalls() {
		if !mount.mounts(m, router) {
			continue
		}
		found = true
		if c.hasPath(m) && mount.hasPath(m) || !m.guardsPlaces(c, mount.call, mount.places, depth-1) {
			return false
		}
	}
	return found
}

func (c receiverCall) mounts(m *sourceModule, router string) bool {
	for _, arg := range c.args {
		if arg.Kind() != "identifier" {
			continue
		}
		for _, p := range receiverPlaces(m, c.call, arg.Utf8Text(m.src)) {
			if p.object == router {
				return true
			}
		}
	}
	return false
}

// hasPath reports a use call that is limited to a path. A name in front of
// other arguments can be a path.
func (c receiverCall) hasPath(m *sourceModule) bool {
	path, read := usePath(m, c.args)
	if read != noPath {
		return path != "/" && path != "*"
	}
	return len(c.args) > 1 && (c.args[0].Kind() == "identifier" || c.args[0].Kind() == "member_expression")
}
