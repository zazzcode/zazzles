package langphp

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// attachFunctions gives the uses of out.Uses[from:] whose operation lies in a
// module of this set the callable around it.
func (s *phpSet) attachFunctions(out *analysis.AnalysisReport, from int) error {
	_, err := parse.AttachFunctions(out, from, s.functionSource)
	return err
}

// functionSource is a file of this set as parse reads its callables, or false for a file that
// was not parsed.
func (s *phpSet) functionSource(file string) (parse.FunctionSource, bool) {
	m := s.modules[file]
	if m == nil || m.tree == nil {
		return parse.FunctionSource{}, false
	}
	return parse.FunctionSource{Root: m.tree.RootNode(), Source: m.src, SHA256: m.hash, Returns: phpReturnGrammar, Label: func(n *sitter.Node) (parse.Callable, bool) {
		return phpCallable(n, m.src)
	}, Decorator: phpAttribute}, true
}

// phpCallable says whether a PHP node is a callable and gives the label its
// own syntax gives it, or "" for an unnamed one, with its parameters and
// body: a function by its name; a method as Class::method, with the class,
// trait, enum or interface as its node declares it and no namespace, or by
// its name alone in an anonymous class; a closure or arrow function by the
// left side of the plain assignment whose value it is, by parse.NameTarget:
// a variable, a member or a static member of names as written ($h,
// $this->cb, self::$cb). Any other closure, such as one in a call's
// arguments or one after ??=, has no label, and neither has a property hook
// (get, set), which runs when the property is read or written. A returned
// closure (phpReturnGrammar) has none either and says so, so that parse names it
// after the function that returns it.
func phpCallable(n *sitter.Node, src []byte) (parse.Callable, bool) {
	c := parse.Callable{Parameters: n.ChildByFieldName("parameters"), Body: n.ChildByFieldName("body")}
	switch n.Kind() {
	case "function_definition":
		if name := n.ChildByFieldName("name"); name != nil {
			c.Label = phpNodeText(name, src)
		}
	case "method_declaration":
		c.Method = true
		c.Label = phpMethodLabel(n, src)
	case "anonymous_function", "arrow_function":
		var left *sitter.Node
		c.Label, left = phpClosureLabel(n, src)
		if left != nil && left.Kind() == "variable_name" {
			c.Bound = left
		}
		c.Returned = c.Label == "" && parse.Returned(n, phpReturnGrammar)
	case "property_hook":
		c.Method = true
	default:
		return parse.Callable{}, false
	}
	return c, true
}

// phpClosureLabel is the label of a closure or arrow function by the left
// side of the plain assignment whose value it is, with that side, or "".
func phpClosureLabel(n *sitter.Node, src []byte) (string, *sitter.Node) {
	value, p := n, n.Parent()
	for p != nil && p.Kind() == "parenthesized_expression" {
		value, p = p, p.Parent()
	}
	if p == nil || p.Kind() != "assignment_expression" {
		return "", nil
	}
	right, left := p.ChildByFieldName("right"), p.ChildByFieldName("left")
	if right == nil || left == nil || right.StartByte() != value.StartByte() || right.EndByte() != value.EndByte() {
		return "", nil
	}
	label, _ := parse.NameTarget(left, src, phpNameToken)
	return label, left
}

// phpReturnGrammar is the grammar table of parse.Returned for PHP: the
// operand of a return statement or the body of an arrow function, read
// through parentheses, either branch of a conditional, the condition of a
// short conditional (a ?: b), either operand of ??, whose value is one of
// their operands, and the result of an arm of match, the default arm
// included. The operands of ||, &&, or and and give a boolean. The subject of
// match and the conditions of an arm are no places. A statement that is
// nothing but a binding (Binding) is an expression statement, around an
// assignment.
var phpReturnGrammar = &parse.ReturnGrammar{
	Return:  "return_statement",
	Yield:   "yield_expression",
	Name:    "variable_name",
	Binding: map[string]bool{"expression_statement": true},
	Body:    map[string]bool{"arrow_function": true},
	Value: map[string][]parse.Operand{
		"parenthesized_expression":     parse.AnyOperand,
		"conditional_expression":       {{Field: "body"}, {Field: "alternative"}, {Field: "condition", Without: "body"}},
		"match_expression":             {{Field: "body"}},
		"match_block":                  {{Any: true, Several: true}},
		"match_conditional_expression": {{Field: "return_expression"}},
		"match_default_expression":     {{Field: "return_expression"}},
	},
	Operators: map[string]map[string][]parse.Operand{
		"binary_expression": {"??": {{Field: "left"}, {Field: "right"}}},
	},
}

// phpMethodLabel is the label of a method: Class::method, or its name alone
// in an anonymous class or a class without a name.
func phpMethodLabel(n *sitter.Node, src []byte) string {
	name := n.ChildByFieldName("name")
	if name == nil {
		return ""
	}
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "class_declaration", "trait_declaration", "enum_declaration", "interface_declaration":
			if owner := p.ChildByFieldName("name"); owner != nil {
				return phpNodeText(owner, src) + "::" + phpNodeText(name, src)
			}
			return phpNodeText(name, src)
		case "anonymous_class", "function_definition", "anonymous_function", "arrow_function":
			return phpNodeText(name, src)
		}
	}
	return phpNodeText(name, src)
}

// phpAttribute reports an attribute list (#[...]), attached to a
// declaration or a parameter.
func phpAttribute(n *sitter.Node) bool { return n.Kind() == "attribute_list" }

func phpNodeText(n *sitter.Node, src []byte) string { return string(src[n.StartByte():n.EndByte()]) }

// phpNameToken reports a token of a PHP name target: a name, the operators
// -> and ::, the namespace separator, a scope keyword (self, static,
// parent), and the $ of a variable where it begins the target or follows ::.
// A $ after -> or after another $ makes a dynamic name ($o->$p, $$v), which
// is none.
func phpNameToken(kind, prev string) bool {
	switch kind {
	case "name", "->", "::", "\\", "self", "static", "parent":
		return true
	case "$":
		return prev == "" || prev == "::"
	}
	return false
}
