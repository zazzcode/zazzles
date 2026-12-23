package langpy

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// attachFunctions gives the uses of out.Uses[from:] whose operation lies in a
// module of this set the callable around it.
func (s *pythonSet) attachFunctions(out *analysis.AnalysisReport, from int) error {
	_, err := parse.AttachFunctions(out, from, s.functionSource)
	return err
}

// functionSource is a file of this set as parse reads its callables, or false for a file that
// was not parsed.
func (s *pythonSet) functionSource(file string) (parse.FunctionSource, bool) {
	m := s.modules[file]
	if m == nil || m.tree == nil {
		return parse.FunctionSource{}, false
	}
	return parse.FunctionSource{Root: m.tree.RootNode(), Source: m.src, SHA256: m.hash, Returns: pyReturnGrammar, Label: func(n *sitter.Node) (parse.Callable, bool) {
		return pyCallable(n, m.src)
	}}, true
}

// pyCallable says whether a Python node is a callable and gives the label
// its own syntax gives it, or "" for an unnamed one, with its parameters and
// body: a def by its name, as Class.name when the nearest class or function
// around it is a class; a lambda by the left side of the plain assignment
// whose value it is, by parse.NameTarget: one identifier in the same way as a
// def, or an attribute of names (obj.cb, self.handler) as written. Any other
// lambda, such as one in a call's arguments or one after :=, has no label;
// a returned one (pyReturnGrammar) says so, so that parse names it after the
// function that returns it. Python writes a decorator before the def,
// outside its parameters and body, and has none on a parameter, so the
// adapter gives parse no decorator test. A def or a lambda in the body of a
// class binds a member of the class, so it has no Bound.
func pyCallable(n *sitter.Node, src []byte) (parse.Callable, bool) {
	c := parse.Callable{Parameters: n.ChildByFieldName("parameters"), Body: n.ChildByFieldName("body")}
	switch n.Kind() {
	case "function_definition":
		if name := n.ChildByFieldName("name"); name != nil {
			owner := pyOwner(n, src)
			c.Label = owner + pyNodeText(name, src)
			if owner == "" {
				c.Bound = name
			}
		}
	case "lambda":
		var left *sitter.Node
		c.Label, left = pyLambdaLabel(n, src)
		if left != nil && left.Kind() == "identifier" && pyOwner(n, src) == "" {
			c.Bound = left
		}
		c.Returned = c.Label == "" && parse.Returned(n, pyReturnGrammar)
	default:
		return parse.Callable{}, false
	}
	return c, true
}

// pyLambdaLabel is the label of a lambda by the left side of the plain
// assignment whose value it is, with that side, or "".
func pyLambdaLabel(n *sitter.Node, src []byte) (string, *sitter.Node) {
	value, p := n, n.Parent()
	for p != nil && p.Kind() == "parenthesized_expression" {
		value, p = p, p.Parent()
	}
	if p == nil || p.Kind() != "assignment" {
		return "", nil
	}
	right, left := p.ChildByFieldName("right"), p.ChildByFieldName("left")
	if right == nil || left == nil || right.StartByte() != value.StartByte() || right.EndByte() != value.EndByte() {
		return "", nil
	}
	label, ok := parse.NameTarget(left, src, pyNameToken)
	if ok && left.Kind() == "identifier" {
		label = pyOwner(n, src) + label
	}
	return label, left
}

// pyReturnGrammar is the grammar table of parse.Returned for Python: the
// operand of a return statement or the body of a lambda, read through
// parentheses, either branch of a conditional expression (a if c else b: its
// first and last operand; the condition stands between them), the value of
// an assignment expression (name := value), either operand of or, whose
// value is one of its operands, and the right operand of and. The left
// operand of and is no place: a function is truthy, so the value of f and x
// is x. A statement that is nothing but a binding (Binding) is an expression
// statement, around an assignment, and a definition with its decorators,
// which binds what the decorators give.
var pyReturnGrammar = &parse.ReturnGrammar{
	Return:  "return_statement",
	Yield:   "yield",
	Await:   "await",
	Name:    "identifier",
	Binding: map[string]bool{"expression_statement": true, "decorated_definition": true},
	Body:    map[string]bool{"lambda": true},
	Value: map[string][]parse.Operand{
		"parenthesized_expression": parse.AnyOperand,
		"conditional_expression":   {{First: true}, {Last: true}},
		"named_expression":         {{Field: "value"}},
	},
	Operators: map[string]map[string][]parse.Operand{
		"boolean_operator": {
			"and": {{Field: "right"}},
			"or":  {{Field: "left"}, {Field: "right"}},
		},
	},
}

func pyNodeText(n *sitter.Node, src []byte) string { return string(src[n.StartByte():n.EndByte()]) }

// pyOwner returns "Class." when the nearest class or function around n is a
// class, else "".
func pyOwner(n *sitter.Node, src []byte) string {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "class_definition":
			if name := p.ChildByFieldName("name"); name != nil {
				return pyNodeText(name, src) + "."
			}
			return ""
		case "function_definition", "lambda":
			return ""
		}
	}
	return ""
}

// pyNameToken reports a token of a Python name target: an identifier or the
// dot of an attribute.
func pyNameToken(kind, _ string) bool { return kind == "identifier" || kind == "." }
