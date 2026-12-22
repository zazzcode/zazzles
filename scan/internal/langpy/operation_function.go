package langpy

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// attachFunctions gives the uses of out.Uses[from:] whose operation lies in a
// module of this set the named callable around it.
func (s *pythonSet) attachFunctions(out *analysis.AnalysisReport, from int) error {
	_, err := parse.AttachFunctions(out, from, func(file string) (parse.FunctionSource, bool) {
		m := s.modules[file]
		if m == nil || m.tree == nil {
			return parse.FunctionSource{}, false
		}
		return parse.FunctionSource{Root: m.tree.RootNode(), SHA256: m.hash, Label: func(n *sitter.Node) (parse.Callable, bool) {
			return pyCallable(n, m.src)
		}}, true
	})
	return err
}

// pyCallable says whether a Python node is a callable and gives the label
// its own syntax gives it, or "" for an unnamed one, with its parameters and
// body: a def by its name, as Class.name when the nearest class or function
// around it is a class; a lambda by the left side of the plain assignment
// whose value it is, by parse.NameTarget: one identifier in the same way as a
// def, or an attribute of names (obj.cb, self.handler) as written. Any other
// lambda, such as one in a call's arguments or one after :=, has no label;
// a returned one (pyReturned) says so, so that parse names it after the
// function that returns it. Python writes a decorator before the def,
// outside its parameters and body, and has none on a parameter, so the
// adapter gives parse no decorator test.
func pyCallable(n *sitter.Node, src []byte) (parse.Callable, bool) {
	c := parse.Callable{Parameters: n.ChildByFieldName("parameters"), Body: n.ChildByFieldName("body")}
	switch n.Kind() {
	case "function_definition":
		if name := n.ChildByFieldName("name"); name != nil {
			c.Label = pyOwner(n, src) + pyNodeText(name, src)
		}
	case "lambda":
		c.Label = pyLambdaLabel(n, src)
		c.Returned = c.Label == "" && pyReturned(n)
	default:
		return parse.Callable{}, false
	}
	return c, true
}

// pyLambdaLabel is the label of a lambda by the left side of the plain
// assignment whose value it is, or "".
func pyLambdaLabel(n *sitter.Node, src []byte) string {
	value, p := n, n.Parent()
	for p != nil && p.Kind() == "parenthesized_expression" {
		value, p = p, p.Parent()
	}
	if p == nil || p.Kind() != "assignment" {
		return ""
	}
	right, left := p.ChildByFieldName("right"), p.ChildByFieldName("left")
	if right == nil || left == nil || right.StartByte() != value.StartByte() || right.EndByte() != value.EndByte() {
		return ""
	}
	label, ok := parse.NameTarget(left, src, pyNameToken)
	if ok && left.Kind() == "identifier" {
		label = pyOwner(n, src) + label
	}
	return label
}

// pyReturned reports a lambda that is the value the callable around it
// returns: the operand of a return statement or the body of a lambda, read
// through parentheses, either branch of a conditional expression and either
// operand of and and or, whose value is one of their operands.
func pyReturned(n *sitter.Node) bool {
	value := n
	for p := n.Parent(); p != nil; value, p = p, p.Parent() {
		switch p.Kind() {
		case "parenthesized_expression":
		case "conditional_expression":
			if pySame(pyCondition(p), value) {
				return false
			}
		case "boolean_operator":
			if op := p.ChildByFieldName("operator"); op == nil || op.Kind() != "and" && op.Kind() != "or" {
				return false
			}
		case "return_statement":
			return true
		case "lambda":
			return pySame(p.ChildByFieldName("body"), value)
		default:
			return false
		}
	}
	return false
}

// pyCondition is the condition of a conditional expression (a if c else b):
// the expression after if.
func pyCondition(n *sitter.Node) *sitter.Node {
	after := false
	for i := uint(0); i < n.ChildCount(); i++ {
		child := n.Child(i)
		switch {
		case child.Kind() == "if":
			after = true
		case after && child.IsNamed() && !child.IsExtra():
			return child
		}
	}
	return nil
}

func pySame(a, b *sitter.Node) bool {
	return a != nil && b != nil && a.StartByte() == b.StartByte() && a.EndByte() == b.EndByte() && a.Kind() == b.Kind()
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
