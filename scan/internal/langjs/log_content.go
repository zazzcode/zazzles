package langjs

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// contentOf returns what is known about the content of an expression with the
// value v. A name, a property or a call result without any known origin has
// unknown content: it can be a credential that the scan does not see.
func (f *flow) contentOf(n *sitter.Node, v value) parse.Content {
	src := f.module.src
	if nonContentNode(n, src) {
		return parse.ContentKnown
	}
	switch n.Kind() {
	case "string", "template_string", "number", "true", "false", "null", "undefined", "array", "object":
		return max(v.content, parse.ContentKnown)
	case "yield_expression":
		return parse.ContentUnknown
	case "new_expression":
		if v.configuredURL {
			return parse.ContentUnstated // the name URL is resolved, and its argument is a configured value
		}
		return v.content
	case "identifier", "shorthand_property_identifier":
		if _, local := f.env[n.Utf8Text(src)]; !local && f.plainConstant(n) {
			return parse.ContentKnown
		}
	case "this", "member_expression", "subscript_expression", "call_expression":
	default:
		return v.content
	}
	if v.content != parse.ContentUnstated || len(v.configuration) > 0 || f.ofRequest(n) ||
		slices.ContainsFunc(v.deps, func(d analysis.Dependency) bool { return d.Source.Kind == "input_source" }) {
		return v.content
	}
	return parse.ContentUnknown
}

// plainConstant reports a constant of the module that is set to a literal.
func (f *flow) plainConstant(n *sitter.Node) bool {
	name := n.Utf8Text(f.module.src)
	init := unwrapTS(topConstInitializer(f.module, name))
	if init == nil || shadowed(n, name, f.module.src) {
		return false
	}
	if init.Kind() == "unary_expression" {
		init = init.ChildByFieldName("argument")
	}
	switch init.Kind() {
	case "string", "number", "true", "false", "null":
		return true
	case "template_string":
		for i := uint(0); i < init.NamedChildCount(); i++ {
			if init.NamedChild(i).Kind() == "template_substitution" {
				return false
			}
		}
		return true
	}
	return false
}

// ofRequest reports the request object or a property of it.
func (f *flow) ofRequest(n *sitter.Node) bool {
	for n.Kind() == "member_expression" || n.Kind() == "subscript_expression" {
		n = n.ChildByFieldName("object")
	}
	return f.request != "" && n.Kind() == "identifier" && n.Utf8Text(f.module.src) == f.request
}

// callContent returns the content state of the result of a call that is not
// followed. joined is the state of the arguments and the receiver together.
func (f *flow) callContent(call, fn *sitter.Node, values []value, joined parse.Content) parse.Content {
	arguments := parse.ContentKnown
	for _, v := range values {
		arguments = max(arguments, v.content)
	}
	if f.configuredContentCall(call, fn) {
		switch fn.Utf8Text(f.module.src) {
		case "String", "JSON.stringify":
			return arguments
		}
		return max(joined, parse.ContentKnown)
	}
	if f.set != nil && f.independentCall(call) {
		switch f.set.callResolution(f.module, call).Receiver {
		case "builtin:Date", "builtin:Date#instance":
			return parse.ContentKnown
		case "builtin:Math":
			return arguments
		}
	}
	// The object of the call can now hold the arguments.
	if fn.Kind() == "member_expression" {
		f.stored(fn.ChildByFieldName("object"), arguments)
	}
	return parse.ContentUnknown
}

// stored raises the content state of a local name whose object now also holds a
// value with this state.
func (f *flow) stored(target *sitter.Node, content parse.Content) {
	for target != nil && (target.Kind() == "member_expression" || target.Kind() == "subscript_expression") {
		target = target.ChildByFieldName("object")
	}
	if target == nil || target.Kind() != "identifier" {
		return
	}
	name := target.Utf8Text(f.module.src)
	if v, ok := f.env[name]; ok && v.content < content {
		v.content = content
		f.env[name] = v
	}
}

// rebound gives the names that a loop or a catch clause binds for this body
// unknown content. The flow does not bind them, so an earlier value would stay.
func (f *flow) rebound(body *sitter.Node) {
	owner := body.Parent()
	if owner == nil {
		return
	}
	var name func(*sitter.Node)
	name = func(n *sitter.Node) {
		if n == nil {
			return
		}
		if n.Kind() == "identifier" || n.Kind() == "shorthand_property_identifier_pattern" {
			if v, ok := f.env[n.Utf8Text(f.module.src)]; ok {
				v.content = parse.ContentUnknown
				f.env[n.Utf8Text(f.module.src)] = v
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			name(n.NamedChild(i))
		}
	}
	switch owner.Kind() {
	case "for_in_statement":
		name(owner.ChildByFieldName("left"))
	case "catch_clause":
		name(owner.ChildByFieldName("parameter"))
	}
}
