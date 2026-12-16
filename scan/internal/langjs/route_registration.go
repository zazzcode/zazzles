package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// routeRegistration is one call that registers handlers: the direct form
// receiver.verb(path, ...handlers), or one verb of the chain
// receiver.route(path).verb(...handlers).verb(...handlers).
//
// In a chain the call node of a verb starts at the receiver and contains the
// handlers of every verb before it. So a reader takes the span, the evidence and
// the handlers from here, not from the call node. The start of the call node is
// right for one thing: what is registered before it runs before the whole chain.
type routeRegistration struct {
	call     *sitter.Node // the call of the verb
	verb     *sitter.Node // the name of the verb
	receiver *sitter.Node // the object that the route is registered on
	path     *sitter.Node // the path argument, nil when there is none
	route    *sitter.Node // the route(path) call of a chain, nil in the direct form
	first    uint         // index of the first handler argument of call
}

// readRegistration reads a call of a known Express verb. It looks at the syntax
// only: the caller checks that the receiver is an Express application or router.
func readRegistration(src []byte, call *sitter.Node) (routeRegistration, bool) {
	fn, verb := memberCall(call)
	if verb == nil || methods[verb.Utf8Text(src)] == "" {
		return routeRegistration{}, false
	}
	if verb.Utf8Text(src) != "use" {
		for link := fn.ChildByFieldName("object"); ; {
			member, name := memberCall(link)
			if name == nil {
				break
			}
			if name.Utf8Text(src) == "route" {
				r := routeRegistration{call: call, verb: verb, receiver: member.ChildByFieldName("object"), route: link}
				if args := namedArgs(link.ChildByFieldName("arguments")); len(args) > 0 {
					r.path = args[0]
				}
				return r, true
			}
			link = member.ChildByFieldName("object")
		}
	}
	r := routeRegistration{call: call, verb: verb, receiver: fn.ChildByFieldName("object"), first: 1}
	r.path = call.ChildByFieldName("arguments").NamedChild(0)
	return r, true
}

// memberCall returns the callee and the method name of a call object.name(...).
func memberCall(n *sitter.Node) (fn, name *sitter.Node) {
	if n == nil || n.Kind() != "call_expression" || n.ChildByFieldName("arguments") == nil {
		return nil, nil
	}
	fn = n.ChildByFieldName("function")
	if fn == nil || fn.Kind() != "member_expression" || fn.ChildByFieldName("object") == nil {
		return nil, nil
	}
	return fn, fn.ChildByFieldName("property")
}

// registrationAt finds the registration that a saved span names. A call that is
// no Express verb, such as one that generates endpoints, has its handlers where
// the direct form has them.
func (m *sourceModule) registrationAt(span analysis.Span) (routeRegistration, bool) {
	root := m.tree.RootNode()
	if n := parse.NodeAt(root, span.StartByte, span.EndByte); n != nil {
		r, ok := readRegistration(m.src, n)
		if !ok {
			r = routeRegistration{call: n, first: 1}
		}
		return r, true
	}
	// The span of a verb in a chain starts at its name, so no node has it.
	verb := root.NamedDescendantForByteRange(uint(span.StartByte), uint(span.StartByte)+1)
	if verb == nil || verb.Parent() == nil {
		return routeRegistration{}, false
	}
	r, ok := readRegistration(m.src, verb.Parent().Parent())
	return r, ok && r.route != nil && r.span(m.file) == span
}

// span is the place of the registration: the call, or in a chain the name of
// the verb with its arguments.
func (r routeRegistration) span(file string) analysis.Span {
	span := parse.Span(file, r.call)
	if r.route != nil {
		at := parse.Span(file, r.verb)
		span.StartLine, span.StartByte = at.StartLine, at.StartByte
	}
	return span
}

// registrationEvidence is the source of the registration, without the other
// verbs of its chain. routeCallEvidence adds the path of a chain.
func (m *sourceModule) registrationEvidence(kind string, r routeRegistration) analysis.Evidence {
	e := m.evidence(kind, r.call)
	if r.route != nil {
		e.Span = r.span(m.file)
		e.Text = string(m.src[e.Span.StartByte:e.Span.EndByte])
		e.ModelText = parse.ModelSource(m.src, uint(e.Span.StartByte), uint(e.Span.EndByte), m.comments)
	}
	return e
}

// routeCallEvidence shows the route(path) call that the verb of a chain belongs
// to. The direct form has none: its registration shows the path.
func (m *sourceModule) routeCallEvidence(r routeRegistration) []analysis.Evidence {
	if r.route == nil {
		return nil
	}
	return []analysis.Evidence{m.evidence("route_registration", r.route)}
}

// handlers returns the handler arguments of the call.
func (r routeRegistration) handlers() []*sitter.Node {
	args := r.call.ChildByFieldName("arguments")
	if args == nil {
		return nil
	}
	var out []*sitter.Node
	for i := r.first; i < args.NamedChildCount(); i++ {
		out = append(out, args.NamedChild(i))
	}
	return out
}

// last is the argument index of the last handler.
func (r routeRegistration) last() uint {
	if n := uint(len(r.handlers())); n > 0 {
		return r.first + n - 1
	}
	return r.first
}

// stagesBefore returns the handlers of this route that run before the handler at
// an argument index: those of the earlier calls of the chain that match the verb,
// then the earlier arguments of the call.
func (r routeRegistration) stagesBefore(src []byte, index uint) []*sitter.Node {
	var out []*sitter.Node
	for _, e := range r.earlier(src) {
		out = append(out, e.handlers()...)
	}
	for i, h := range r.handlers() {
		if r.first+uint(i) < index {
			out = append(out, h)
		}
	}
	return out
}

// earlier returns the calls of the same chain whose handlers run before this
// verb, in the order they run: earlier calls of all and of the same verb. A call
// of another verb never runs for this one, and a later call runs after it.
func (r routeRegistration) earlier(src []byte) []routeRegistration {
	if r.route == nil {
		return nil
	}
	var out []routeRegistration
	verb := r.verb.Utf8Text(src)
	for link := r.call; ; {
		link = link.ChildByFieldName("function").ChildByFieldName("object")
		if sameNode(link, r.route) {
			return out
		}
		if e, ok := readRegistration(src, link); ok {
			if name := e.verb.Utf8Text(src); name == "all" || name == verb {
				out = append([]routeRegistration{e}, out...)
			}
		}
	}
}

// routeObjectGaps reports each route(path) call on an Express receiver whose
// handlers are not all read: its path is not literal, or the route object is kept
// for later use instead of being chained to the end. expanded holds the calls
// whose path a literal table gave.
func routeObjectGaps(out *analysis.AnalysisReport, m *sourceModule, expanded map[uintptr]bool) {
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		fn, name := memberCall(call)
		if name == nil || name.Utf8Text(m.src) != "route" {
			return
		}
		receiver := fn.ChildByFieldName("object")
		if receiver.Kind() != "identifier" || !receiverUsable(m, call, receiver.Utf8Text(m.src)) {
			return
		}
		end := call
		for {
			member := end.Parent()
			if member == nil || member.Kind() != "member_expression" || member.Parent().Kind() != "call_expression" {
				break
			}
			end = member.Parent()
		}
		var path *sitter.Node
		if args := namedArgs(call.ChildByFieldName("arguments")); len(args) > 0 {
			path = args[0]
		}
		paths, _, _ := pathArgs(path, m.src)
		switch {
		case end != call && len(paths) == 0:
			if !expanded[call.Id()] {
				out.Gaps = append(out.Gaps, analysis.Gap{Kind: "dynamic_path", Detail: "path of the route chain is not a string literal starting with /", At: parse.Span(m.file, call)})
			}
		case !valueUnused(end):
			out.Gaps = append(out.Gaps, analysis.Gap{Kind: "route_object_unresolved", Detail: "the route object is stored, passed or returned; handlers added to it later are not read", At: parse.Span(m.file, call)})
		}
	})
}

// valueUnused reports an expression whose value no other code receives.
func valueUnused(n *sitter.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "parenthesized_expression", "sequence_expression", "binary_expression", "ternary_expression", "unary_expression":
		default:
			return p.Kind() == "expression_statement"
		}
	}
	return false
}
