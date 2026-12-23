package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// attachFunctions gives the uses of out.Uses[from:] whose operation lies in a
// module of this set the callable around it.
func (s *moduleSet) attachFunctions(out *analysis.AnalysisReport, from int) error {
	_, err := parse.AttachFunctions(out, from, s.functionSource)
	return err
}

// functionSource is a file of this set as parse reads its callables, or false for a file that
// was not parsed.
func (s *moduleSet) functionSource(file string) (parse.FunctionSource, bool) {
	m := s.modules[file]
	if m == nil || m.tree == nil {
		return parse.FunctionSource{}, false
	}
	return parse.FunctionSource{Root: m.tree.RootNode(), Source: m.src, SHA256: m.hash, Returns: jsReturnGrammar, Label: func(n *sitter.Node) (parse.Callable, bool) {
		return jsCallable(n, m.src)
	}, Decorator: jsDecorator}, true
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
// One that is returned (jsReturnGrammar) has none either and says so, so that
// parse names it after the function that returns it.
func jsCallable(n *sitter.Node, src []byte) (parse.Callable, bool) {
	c := parse.Callable{Parameters: n.ChildByFieldName("parameters"), Body: n.ChildByFieldName("body")}
	if c.Parameters == nil {
		c.Parameters = n.ChildByFieldName("parameter")
	}
	switch n.Kind() {
	case "function_declaration", "generator_function_declaration":
		if id := n.ChildByFieldName("name"); id != nil {
			c.Label, c.Bound = jsText(id, src), id
		} else {
			c.Label = jsDefaultExport(n)
		}
	case "method_definition":
		c.Method = true
		if key := jsTarget(n.ChildByFieldName("name"), src); key != "" {
			c.Label = jsClassOwner(n.Parent(), src) + key
		}
	case "function_expression", "function", "generator_function", "arrow_function":
		c.Label = jsBinding(n, src)
		c.Bound = jsBound(n)
		if id := n.ChildByFieldName("name"); c.Label == "" && id != nil && n.Kind() != "arrow_function" {
			c.Label = jsText(id, src)
		}
		c.Returned = c.Label == "" && parse.Returned(n, jsReturnGrammar)
	default:
		return parse.Callable{}, false
	}
	return c, true
}

// jsReturnGrammar is the grammar table of parse.Returned for JavaScript and
// TypeScript: the operand of a return statement or the body of an arrow
// function, read through parentheses, type wrappers, either branch of a
// conditional, the last operand of the comma operator, either operand of ||
// and ??, whose value is one of their operands, and the right operand of &&.
// The left operand of && is no place: a function is truthy, so the value of
// f && x is x. A statement that is nothing but a binding (Binding) is a
// declaration with const, let or var and an expression statement, around an
// assignment. A block, a label and the branch of an if are none: a name
// declared there can end with the block.
var jsReturnGrammar = &parse.ReturnGrammar{
	Return:  "return_statement",
	Block:   "statement_block",
	Yield:   "yield_expression",
	Await:   "await_expression",
	Name:    "identifier",
	Binding: map[string]bool{"lexical_declaration": true, "variable_declaration": true, "expression_statement": true},
	Body:    map[string]bool{"arrow_function": true},
	Value: map[string][]parse.Operand{
		"parenthesized_expression": parse.AnyOperand,
		"as_expression":            parse.AnyOperand,
		"satisfies_expression":     parse.AnyOperand,
		"non_null_expression":      parse.AnyOperand,
		"type_assertion":           parse.AnyOperand,
		"ternary_expression":       {{Field: "consequence"}, {Field: "alternative"}},
		"sequence_expression":      {{Last: true}},
	},
	Operators: map[string]map[string][]parse.Operand{
		"binary_expression": {
			"&&": {{Field: "right"}},
			"||": {{Field: "left"}, {Field: "right"}},
			"??": {{Field: "left"}, {Field: "right"}},
		},
	},
}

// jsDecorator reports a decorator, attached to a class, a member or a
// parameter.
func jsDecorator(n *sitter.Node) bool { return n.Kind() == "decorator" }

func jsText(n *sitter.Node, src []byte) string { return string(src[n.StartByte():n.EndByte()]) }

// jsHolder looks through the parentheses and type wrappers around an expression
// and returns the outermost of them and the node that holds it.
func jsHolder(n *sitter.Node) (value, p *sitter.Node) {
	for value, p = n, n.Parent(); p != nil; value, p = p, p.Parent() {
		switch p.Kind() {
		case "parenthesized_expression", "as_expression", "satisfies_expression", "non_null_expression", "type_assertion":
			continue
		}
		break
	}
	return value, p
}

// jsBound returns the variable that a function expression is the value of, when
// it is the whole left side of the declarator or the plain assignment.
func jsBound(n *sitter.Node) *sitter.Node {
	value, p := jsHolder(n)
	if p == nil {
		return nil
	}
	var left *sitter.Node
	switch {
	case p.Kind() == "variable_declarator" && parse.SameNode(p.ChildByFieldName("value"), value):
		left = p.ChildByFieldName("name")
	case p.Kind() == "assignment_expression" && parse.SameNode(p.ChildByFieldName("right"), value):
		left = p.ChildByFieldName("left")
	}
	if left == nil || left.Kind() != "identifier" {
		return nil
	}
	return left
}

// jsBinding returns the name that a function expression is bound to, or "".
func jsBinding(n *sitter.Node, src []byte) string {
	value, p := jsHolder(n)
	if p == nil {
		return ""
	}
	switch p.Kind() {
	case "variable_declarator":
		if parse.SameNode(p.ChildByFieldName("value"), value) {
			return jsTarget(p.ChildByFieldName("name"), src)
		}
	case "assignment_expression":
		if parse.SameNode(p.ChildByFieldName("right"), value) {
			return jsTarget(p.ChildByFieldName("left"), src)
		}
	case "pair":
		if parse.SameNode(p.ChildByFieldName("value"), value) {
			return jsTarget(p.ChildByFieldName("key"), src)
		}
	case "field_definition", "public_field_definition":
		if !parse.SameNode(p.ChildByFieldName("value"), value) {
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
		if parse.SameNode(p.ChildByFieldName("value"), value) {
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
