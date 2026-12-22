package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// attachFunctions gives the uses of out.Uses[from:] whose operation lies in a
// module of this set the named callable around it.
func (s *moduleSet) attachFunctions(out *analysis.AnalysisReport, from int) error {
	_, err := parse.AttachFunctions(out, from, func(file string) (parse.FunctionSource, bool) {
		m := s.modules[file]
		if m == nil || m.tree == nil {
			return parse.FunctionSource{}, false
		}
		return parse.FunctionSource{Root: m.tree.RootNode(), SHA256: m.hash, Label: func(n *sitter.Node) (parse.Callable, bool) {
			return jsCallable(n, m.src)
		}, Decorator: jsDecorator}, true
	})
	return err
}

// jsCallable says whether a JavaScript or TypeScript node is a callable and
// gives the label its own syntax gives it, or "" for an unnamed one, with its
// parameters and body:
//
//   - a declared function by its name;
//   - a method as Class.method, or by its key in an object literal or an
//     unnamed class;
//   - a function or arrow function by what it is bound to, looking through
//     parentheses and type wrappers: the left side of a plain assignment or
//     a declarator (send, exports.send, this.#cache), the key of an object
//     literal property, a class field as Class.field, or default for an
//     unnamed default export; else by its own name if it has one, wherever
//     it is written.
//
// Every key and left side is read by the one rule parse.NameTarget, so a key
// names a callable only when it is a name: a string, number or computed key
// gives none. A callable without a name of its own that is written in a
// call's arguments, in an array, after a logical or other compound
// assignment (x ||= ...), after export = or in any other place has no label.
// One that is returned (jsReturned) has none either and says so, so that
// parse names it after the function that returns it.
func jsCallable(n *sitter.Node, src []byte) (parse.Callable, bool) {
	c := parse.Callable{Parameters: n.ChildByFieldName("parameters"), Body: n.ChildByFieldName("body")}
	if c.Parameters == nil {
		c.Parameters = n.ChildByFieldName("parameter")
	}
	switch n.Kind() {
	case "function_declaration", "generator_function_declaration":
		if id := n.ChildByFieldName("name"); id != nil {
			c.Label = jsText(id, src)
		} else {
			c.Label = jsDefaultExport(n)
		}
	case "method_definition":
		if key := jsTarget(n.ChildByFieldName("name"), src); key != "" {
			c.Label = jsClassOwner(n.Parent(), src) + key
		}
	case "function_expression", "function", "generator_function", "arrow_function":
		c.Label = jsBinding(n, src)
		if id := n.ChildByFieldName("name"); c.Label == "" && id != nil && n.Kind() != "arrow_function" {
			c.Label = jsText(id, src)
		}
		c.Returned = c.Label == "" && jsReturned(n)
	default:
		return parse.Callable{}, false
	}
	return c, true
}

// jsReturned reports a function expression or arrow function that is the
// value the callable around it returns: the operand of a return statement or
// the body of an arrow function, read through parentheses, type wrappers,
// either branch of a conditional and either operand of &&, || and ??, whose
// value is one of their operands.
func jsReturned(n *sitter.Node) bool {
	value := n
	for p := n.Parent(); p != nil; value, p = p, p.Parent() {
		switch p.Kind() {
		case "parenthesized_expression", "as_expression", "satisfies_expression", "non_null_expression", "type_assertion":
		case "ternary_expression":
			if jsSame(p.ChildByFieldName("condition"), value) {
				return false
			}
		case "binary_expression":
			if op := p.ChildByFieldName("operator"); op == nil || op.Kind() != "&&" && op.Kind() != "||" && op.Kind() != "??" {
				return false
			}
		case "return_statement":
			return true
		case "arrow_function":
			return jsSame(p.ChildByFieldName("body"), value)
		default:
			return false
		}
	}
	return false
}

// jsDecorator reports a decorator, attached to a class, a member or a
// parameter.
func jsDecorator(n *sitter.Node) bool { return n.Kind() == "decorator" }

func jsText(n *sitter.Node, src []byte) string { return string(src[n.StartByte():n.EndByte()]) }

func jsSame(a, b *sitter.Node) bool {
	return a != nil && b != nil && a.StartByte() == b.StartByte() && a.EndByte() == b.EndByte() && a.Kind() == b.Kind()
}

// jsBinding returns the name that a function expression is bound to, or "".
func jsBinding(n *sitter.Node, src []byte) string {
	value, p := n, n.Parent()
	for p != nil {
		switch p.Kind() {
		case "parenthesized_expression", "as_expression", "satisfies_expression", "non_null_expression", "type_assertion":
			value, p = p, p.Parent()
			continue
		}
		break
	}
	if p == nil {
		return ""
	}
	switch p.Kind() {
	case "variable_declarator":
		if jsSame(p.ChildByFieldName("value"), value) {
			return jsTarget(p.ChildByFieldName("name"), src)
		}
	case "assignment_expression":
		if jsSame(p.ChildByFieldName("right"), value) {
			return jsTarget(p.ChildByFieldName("left"), src)
		}
	case "pair":
		if jsSame(p.ChildByFieldName("value"), value) {
			return jsTarget(p.ChildByFieldName("key"), src)
		}
	case "field_definition", "public_field_definition":
		if !jsSame(p.ChildByFieldName("value"), value) {
			return ""
		}
		k := p.ChildByFieldName("property")
		if k == nil {
			k = p.ChildByFieldName("name")
		}
		if key := jsTarget(k, src); key != "" {
			return jsClassOwner(p.Parent(), src) + key
		}
	case "export_statement":
		if jsSame(p.ChildByFieldName("value"), value) {
			return "default"
		}
	}
	return ""
}

// jsDefaultExport is the label of a declaration without a name: default when
// it is the default export.
func jsDefaultExport(n *sitter.Node) string {
	if p := n.Parent(); p != nil && p.Kind() == "export_statement" {
		for i := uint(0); i < p.ChildCount(); i++ {
			if p.Child(i).Kind() == "default" {
				return "default"
			}
		}
	}
	return ""
}

// jsTarget is the label of a name target or key (parse.NameTarget), or "".
func jsTarget(left *sitter.Node, src []byte) string {
	label, _ := parse.NameTarget(left, src, jsNameToken)
	return label
}

// jsNameToken reports a token of a JavaScript name target: an identifier, a
// property or private property name, this, or the dot between two of them.
func jsNameToken(kind, _ string) bool {
	switch kind {
	case "identifier", "property_identifier", "private_property_identifier", "this", ".":
		return true
	}
	return false
}

// jsClassOwner returns "Class." for a member of a class body whose class has
// a name, by declaration or by the one identifier it is bound to, and "" for
// any other body.
func jsClassOwner(body *sitter.Node, src []byte) string {
	if body == nil || body.Kind() != "class_body" {
		return ""
	}
	c := body.Parent()
	if c == nil {
		return ""
	}
	if id := c.ChildByFieldName("name"); id != nil {
		return jsText(id, src) + "."
	}
	if name := jsBinding(c, src); name != "" && name != "default" {
		return name + "."
	}
	return ""
}
