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
		return parse.FunctionSource{Root: m.tree.RootNode(), SHA256: m.hash, Label: func(n *sitter.Node) (bool, string) {
			return pyCallableLabel(n, m.src)
		}}, true
	})
	return err
}

// pyCallableLabel says whether a Python node is a callable and gives the
// label its own syntax gives it, or "" for an unnamed one: a def by its name,
// as Class.name when the nearest class or function around it is a class; a
// lambda by the one identifier it is assigned to, in the same way, or by an
// assigned attribute with fixed names (obj.cb). Any other lambda has no label.
func pyCallableLabel(n *sitter.Node, src []byte) (bool, string) {
	switch n.Kind() {
	case "function_definition":
		name := n.ChildByFieldName("name")
		if name == nil {
			return true, ""
		}
		return true, pyOwner(n, src) + pyNodeText(name, src)
	case "lambda":
		value, p := n, n.Parent()
		for p != nil && p.Kind() == "parenthesized_expression" {
			value, p = p, p.Parent()
		}
		if p == nil || p.Kind() != "assignment" {
			return true, ""
		}
		right, left := p.ChildByFieldName("right"), p.ChildByFieldName("left")
		if right == nil || left == nil || right.StartByte() != value.StartByte() || right.EndByte() != value.EndByte() {
			return true, ""
		}
		switch {
		case left.Kind() == "identifier":
			return true, pyOwner(n, src) + pyNodeText(left, src)
		case left.Kind() == "attribute" && pyFixedAttribute(left):
			return true, pyNodeText(left, src)
		}
		return true, ""
	}
	return false, ""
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

// pyFixedAttribute reports an attribute target made of names only, such as
// self.handler or obj.cb.
func pyFixedAttribute(n *sitter.Node) bool {
	for n != nil && n.Kind() == "attribute" {
		if a := n.ChildByFieldName("attribute"); a == nil || a.Kind() != "identifier" {
			return false
		}
		n = n.ChildByFieldName("object")
	}
	return n != nil && n.Kind() == "identifier"
}
