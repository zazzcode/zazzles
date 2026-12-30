package langjava

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// How many methods of the class can be open below the handler.
const maxCallDepth = 3

func (f *flow) arguments(n *sitter.Node) ([]*sitter.Node, []value) {
	nodes := codeChildren(n.ChildByFieldName("arguments"))
	args := make([]value, len(nodes))
	for i, node := range nodes {
		args[i] = f.eval(node)
	}
	return nodes, args
}

// call enters a method of the same class. Any other call is an operation that
// can take SQL text, and its result holds what went into it.
func (f *flow) call(n *sitter.Node, discard bool) value {
	object := n.ChildByFieldName("object")
	receiver := f.eval(object)
	nodes, args := f.arguments(n)
	if f.src.remaining < 0 || f.ended {
		return value{}
	}
	if receiver.request {
		method, _ := analysispacks.JavaRequestMethods.Get(f.src.text(n.ChildByFieldName("name")))
		switch {
		case method.Read:
			return f.requestRead(n, receiver)
		case method.Returns != analysispacks.JavaRequestObject:
			// Numbers, booleans and void cannot hold the request. Other
			// objects can lead back to it, as the result of startAsync does.
			return value{}
		}
	}
	detail := "Java call is not read. Its result keeps the inputs of the receiver and the arguments."
	if object == nil || object.Kind() == "this" {
		if target, declared := f.method.class.methods[f.src.text(n.ChildByFieldName("name"))]; declared {
			if result, entered := f.enter(n, target, nodes, args); entered {
				return result
			}
			detail = "Java method of this class is not entered: it has several declarations, another form of parameters, or is past the depth limit."
			f.gap("java_call_unread", n, detail)
		}
	}
	f.recordSQL(n, nodes, args)
	if discard {
		return value{}
	}
	return f.unreadValue(n, detail, append(args, receiver)...)
}

func (f *flow) enter(n *sitter.Node, target *method, nodes []*sitter.Node, args []value) (value, bool) {
	if target == nil || len(f.path) == maxCallDepth {
		return value{}, false
	}
	formals := codeChildren(target.node.ChildByFieldName("parameters"))
	if len(formals) != len(args) || slices.ContainsFunc(formals, func(p *sitter.Node) bool { return p.Kind() != "formal_parameter" }) {
		return value{}, false
	}
	inner := &flow{valueWalk: f.valueWalk, method: target, limits: f.limits, env: make(map[string]*value, len(args)), returns: new([]value)}
	inner.path = append(slices.Clip(f.path), visit{n, target})
	if target.overridable() {
		inner.limits = append(slices.Clip(f.limits), f.gap("java_method_overridable", n, "A subclass can replace the Java method that this call enters."))
	}
	for i, p := range formals {
		v := f.step(f.step(args[i], "argument", nodes[i]), "parameter", p)
		inner.env[f.src.text(p.ChildByFieldName("name"))] = &v
	}
	inner.scope(target.body)
	var result value
	if len(*inner.returns) > 0 {
		result = f.join(n, *inner.returns...)
	} else {
		// A method that always throws ends the way of its caller.
		f.ended = inner.ended && !target.overridable()
	}
	result.addGap(inner.limits[len(f.limits):]...)
	return result, true
}

// The mapping of a servlet names the class that runs, so no subclass stands in.
func (m *method) overridable() bool {
	return m.class.servlet == nil && !hasModifier(m.node, "private") && !hasModifier(m.node, "final") && !m.isStatic() && !hasModifier(m.class.node, "final")
}
