package langphp

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// attachFunctions gives the uses of out.Uses[from:] whose operation lies in a
// module of this set the named callable around it.
func (s *phpSet) attachFunctions(out *analysis.AnalysisReport, from int) error {
	_, err := parse.AttachFunctions(out, from, func(file string) (parse.FunctionSource, bool) {
		m := s.modules[file]
		if m == nil || m.tree == nil {
			return parse.FunctionSource{}, false
		}
		return parse.FunctionSource{Root: m.tree.RootNode(), SHA256: m.hash, Label: func(n *sitter.Node) (parse.Callable, bool) {
			return phpCallable(n, m.src)
		}, Decorator: phpAttribute}, true
	})
	return err
}

// phpCallable says whether a PHP node is a callable and gives the label its
// own syntax gives it, or "" for an unnamed one, with its parameters and
// body: a function by its name; a method as Class::method, with the class,
// trait, enum or interface as its node declares it and no namespace, or by
// its name alone in an anonymous class; a closure or arrow function by the
// left side of the plain assignment whose value it is, by parse.NameTarget:
// a variable, a member or a static member of names as written ($h,
// $this->cb, self::$cb). Any other closure, such as one in a call's
// arguments, a returned one or one after ??=, has no label, and neither has
// a property hook (get, set), which runs when the property is read or
// written.
func phpCallable(n *sitter.Node, src []byte) (parse.Callable, bool) {
	c := parse.Callable{Parameters: n.ChildByFieldName("parameters"), Body: n.ChildByFieldName("body")}
	switch n.Kind() {
	case "function_definition":
		if name := n.ChildByFieldName("name"); name != nil {
			c.Label = phpNodeText(name, src)
		}
	case "method_declaration":
		c.Label = phpMethodLabel(n, src)
	case "anonymous_function", "arrow_function":
		value, p := n, n.Parent()
		for p != nil && p.Kind() == "parenthesized_expression" {
			value, p = p, p.Parent()
		}
		if p == nil || p.Kind() != "assignment_expression" {
			break
		}
		right, left := p.ChildByFieldName("right"), p.ChildByFieldName("left")
		if right != nil && left != nil && right.StartByte() == value.StartByte() && right.EndByte() == value.EndByte() {
			c.Label, _ = parse.NameTarget(left, src, phpNameToken)
		}
	case "property_hook":
	default:
		return parse.Callable{}, false
	}
	return c, true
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
