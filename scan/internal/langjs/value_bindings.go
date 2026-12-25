package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// callReceiver returns the object that a call is made on: bus in bus.before(f), this.bus
// in this.bus.before(f), and the object that a chain starts on: app in
// app.route('/x').get(f), this.bus in this.bus.route('/x').get(f). A call on anything else
// (an element, the result of a function) has that object as its text, without a binding:
// app.items[0] in app.items[0].use(f), make() in make().use(f). For a call of a name that
// is no definition of the project, it is what the result is bound to (jsBoundResult).
func (x *rootSearch) callReceiver(m *sourceModule, call *sitter.Node) (string, *analysis.Span) {
	callee := calleeOf(call)
	if callee == nil {
		return "", nil
	}
	if callee.Kind() == "member_expression" {
		object := jsChainStart(unwrapTS(callee.ChildByFieldName("object")))
		if object == nil {
			return "", nil
		}
		if object.Kind() == "identifier" {
			return textNode(object, m.src), x.binding(m, object)
		}
		return textNode(object, m.src), nil
	}
	if callee.Kind() != "identifier" {
		return "", nil
	}
	if targets, _ := x.valueTargets(m, callee); len(targets) > 0 {
		return "", nil
	}
	return jsBoundResult(m, call)
}

// jsBoundResult returns what the result of a call is bound to: server in
// const server = makeServer(f) and in server = await makeServer(f). A plain name is a
// binding of the project; anything else (this.server) is given as its text.
func jsBoundResult(m *sourceModule, call *sitter.Node) (string, *analysis.Span) {
	target, bound := jsBoundTarget(call)
	if target == nil {
		return "", nil
	}
	if target.Kind() != "identifier" {
		return textNode(target, m.src), nil
	}
	at := parse.Span(m.file, bound)
	return textNode(target, m.src), &at
}

// jsBoundTarget returns the target that an expression is bound to, with the binding: the
// nearest declaration or assignment around the expression whose value holds it, up to the
// arguments of another call or the next function body.
func jsBoundTarget(value *sitter.Node) (target, bound *sitter.Node) {
	for at, p := value, value.Parent(); p != nil && p.Kind() != "arguments" && !jsPlaceEnds(p); at, p = p, p.Parent() {
		switch {
		case p.Kind() == "variable_declarator" && sameNode(p.ChildByFieldName("value"), at):
			// The declarator is the binding, as for every other use of the name
			// (declarationOf): const server = make(f) and server.on(g) name one object.
			target, bound = p.ChildByFieldName("name"), p
		case (p.Kind() == "assignment_expression" || p.Kind() == "augmented_assignment_expression") && sameNode(p.ChildByFieldName("right"), at):
			target, bound = p.ChildByFieldName("left"), p
		default:
			continue
		}
		if target == nil {
			return nil, nil
		}
		return target, bound
	}
	return nil, nil
}

// jsAssignedTo returns the target of the assignment whose value holds a value that no call
// and no mark gets, when the target is a field or an element of an object: bus.onError in
// bus.onError = helper, this.hooks in this.hooks = [helper]. The object takes the value
// as a call on it would. A plain name only names the value and is no receiver, and neither
// is an export of the module (module.exports = { handlers: [f] }).
func jsAssignedTo(m *sourceModule, value *sitter.Node) string {
	if target, _ := jsBoundTarget(value); target != nil && (target.Kind() == "member_expression" || target.Kind() == "subscript_expression") {
		if text := textNode(target, m.src); !exportTarget(text) {
			return text
		}
	}
	return ""
}

// leftmostReceiver returns the leftmost name of an expression, with its binding.
func (x *rootSearch) leftmostReceiver(m *sourceModule, n *sitter.Node) (string, *analysis.Span) {
	for n = unwrapTS(n); n != nil; n = unwrapTS(n) {
		switch n.Kind() {
		case "call_expression", "new_expression":
			n = calleeOf(n)
		case "member_expression":
			n = n.ChildByFieldName("object")
		case "identifier":
			return textNode(n, m.src), x.binding(m, n)
		case "this":
			return "this", nil
		default:
			return "", nil
		}
	}
	return "", nil
}

// binding returns the place that binds a name in the project: its declaration, also in
// another file of the project that it is imported from, by import or by require. A
// parameter, the name of a loop and an import of a package have none. An object imported
// from another file is one object: the place is the declaration that binds it in
// its own file (const router = Router()), the same that a name there resolves to, also
// when the module exports it by its name (module.exports = router).
func (x *rootSearch) binding(m *sourceModule, id *sitter.Node) *analysis.Span {
	defs := x.set.nameDefs(m, id)
	if len(defs) != 1 {
		return nil
	}
	d := defs[0]
	if d.param != nil {
		return x.parameterBinding(m, d)
	}
	imp := d.imp
	if imp == nil && d.at != nil {
		// const sub = require('./sub'): the module keeps it as an import of that name.
		if i, ok := m.imports[textNode(id, m.src)]; ok && i.declaration != nil && d.at.StartByte() >= i.declaration.StartByte() && d.at.EndByte() <= i.declaration.EndByte() && x.set.importModule(m, i.module) != nil {
			imp = &i
		}
	}
	if imp != nil {
		refs := x.set.importRefs(m, imp.module, imp.name, nil)
		if len(refs) != 1 || refs[0].n == nil {
			return nil
		}
		at := parse.Span(refs[0].m.file, x.declarationOf(refs[0].m, refs[0].n))
		return &at
	}
	n := d.at
	if n == nil {
		n = d.ref.n
	}
	if n == nil {
		return nil
	}
	if p := n.Parent(); p != nil && p.Kind() == "for_in_statement" && sameNode(p.ChildByFieldName("right"), n) {
		return nil // the name of a loop stands for each element: no one object
	}
	at := parse.Span(m.file, x.declarationOf(m, n))
	return &at
}

// parameterBinding returns the binding of a parameter, a plain name that the body of its
// function does not assign again: one binding inside that body. A pattern, and a name assigned again, have none.
func (x *rootSearch) parameterBinding(m *sourceModule, d originDef) *analysis.Span {
	params := parameterPatterns(d.param)
	if len(d.ref.fields) > 0 || d.index >= len(params) || params[d.index] == nil {
		return nil
	}
	return x.parameterAt(m, d.param, params[d.index])
}

// parameterAt returns the binding of the parameter p of the function fn: p itself, when it
// is a plain name that the body does not assign again.
func (x *rootSearch) parameterAt(m *sourceModule, fn, p *sitter.Node) *analysis.Span {
	if p == nil || p.Kind() != "identifier" {
		return nil
	}
	for _, a := range m.originIndex().assigned[textNode(p, m.src)] {
		if a.StartByte() >= fn.StartByte() && a.EndByte() <= fn.EndByte() {
			return nil
		}
	}
	at := parse.Span(m.file, p)
	if v := x.set.valueUses; v != nil {
		v.uses.AddParameter(at)
	}
	return &at
}

// declarationOf returns the declaration that binds a value in its own file: the
// declarator of const router = Router() for the value Router() and for an exported name
// router. Anything else is returned as it is.
func (x *rootSearch) declarationOf(m *sourceModule, n *sitter.Node) *sitter.Node {
	if n.Kind() == "identifier" {
		if defs := x.set.nameDefs(m, n); len(defs) == 1 && defs[0].param == nil && defs[0].imp == nil {
			if defs[0].at != nil {
				n = defs[0].at
			} else if defs[0].ref.n != nil {
				n = defs[0].ref.n
			}
		}
	}
	v := n
	for p := v.Parent(); p != nil && wrapperKind(p.Kind()); p = v.Parent() {
		v = p
	}
	if p := v.Parent(); p != nil && p.Kind() == "variable_declarator" && sameNode(p.ChildByFieldName("value"), v) {
		return p
	}
	return n
}

// jsChainStart returns the object that a chain of calls starts on: app in
// app.route('/x').get, this.bus in this.bus.route('/x').sub.get. An expression that is no
// such chain is returned as it is.
func jsChainStart(object *sitter.Node) *sitter.Node {
	for n := object; n != nil && !namesOnly(n); {
		switch n.Kind() {
		case "call_expression":
			if n = calleeOf(n); n == nil || n.Kind() != "member_expression" {
				return object
			}
			n = unwrapTS(n.ChildByFieldName("object"))
		case "member_expression":
			n = unwrapTS(n.ChildByFieldName("object"))
		default:
			return object
		}
		if namesOnly(n) {
			return n
		}
	}
	return object
}

// jsLeftmostName returns the name that a value starts with: cors in cors(), in cors.allow
// and in cors.allow['x']; hooks in ...hooks.
func jsLeftmostName(n *sitter.Node) *sitter.Node {
	for n = unwrapTS(n); n != nil; n = unwrapTS(n) {
		switch n.Kind() {
		case "identifier":
			return n
		case "call_expression", "new_expression":
			n = calleeOf(n)
		case "member_expression", "subscript_expression":
			n = n.ChildByFieldName("object")
		case "spread_element", "await_expression", "parenthesized_expression":
			n = n.NamedChild(0)
		default:
			return nil
		}
	}
	return nil
}
