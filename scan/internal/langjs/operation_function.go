package langjs

import (
	"strings"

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
		return parse.FunctionSource{Root: m.tree.RootNode(), SHA256: m.hash, Label: func(n *sitter.Node) (bool, string) {
			return jsCallableLabel(n, m.src)
		}}, true
	})
	return err
}

// jsCallableLabel says whether a JavaScript or TypeScript node is a callable
// and gives the label its own syntax gives it, or "" for an unnamed one:
//
//   - a declared function by its name;
//   - a method as Class.method, or by its key in an object literal or an
//     unnamed class;
//   - a function or arrow function by what it is bound to, looking through
//     parentheses and type wrappers: a declared identifier, an assigned
//     identifier or member with fixed names (exports.send, this.x), a fixed
//     key of an object literal, a class field as Class.field, or default for
//     an unnamed default export; else by its own name if it has one.
//
// A callable written in a call's arguments, returned, in an array, behind a
// computed key or in any other place has no label.
func jsCallableLabel(n *sitter.Node, src []byte) (bool, string) {
	switch n.Kind() {
	case "function_declaration", "generator_function_declaration":
		if id := n.ChildByFieldName("name"); id != nil {
			return true, jsText(id, src)
		}
		return true, jsDefaultExport(n)
	case "method_definition":
		key, ok := jsFixedKey(n.ChildByFieldName("name"), src)
		if !ok {
			return true, ""
		}
		return true, jsClassOwner(n.Parent(), src) + key
	case "function_expression", "function", "generator_function", "arrow_function":
		if name := jsBinding(n, src); name != "" {
			return true, name
		}
		if id := n.ChildByFieldName("name"); id != nil && n.Kind() != "arrow_function" {
			return true, jsText(id, src)
		}
		return true, ""
	}
	return false, ""
}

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
		if id := p.ChildByFieldName("name"); id != nil && id.Kind() == "identifier" && jsSame(p.ChildByFieldName("value"), value) {
			return jsText(id, src)
		}
	case "assignment_expression":
		left := p.ChildByFieldName("left")
		if left == nil || !jsSame(p.ChildByFieldName("right"), value) {
			return ""
		}
		if left.Kind() == "identifier" || left.Kind() == "member_expression" && jsFixedMember(left) {
			return strings.Join(strings.Fields(jsText(left, src)), "")
		}
	case "pair":
		if jsSame(p.ChildByFieldName("value"), value) {
			if key, ok := jsFixedKey(p.ChildByFieldName("key"), src); ok {
				return key
			}
		}
	case "field_definition", "public_field_definition":
		if !jsSame(p.ChildByFieldName("value"), value) {
			return ""
		}
		k := p.ChildByFieldName("property")
		if k == nil {
			k = p.ChildByFieldName("name")
		}
		if key, ok := jsFixedKey(k, src); ok {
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

// jsFixedMember reports a member target made of fixed names only, such as
// exports.send or this.cache.load: no index, no computed part, no call.
func jsFixedMember(n *sitter.Node) bool {
	for n != nil && n.Kind() == "member_expression" {
		p := n.ChildByFieldName("property")
		if p == nil || p.Kind() != "property_identifier" && p.Kind() != "private_property_identifier" {
			return false
		}
		n = n.ChildByFieldName("object")
	}
	return n != nil && (n.Kind() == "identifier" || n.Kind() == "this")
}

// jsFixedKey returns a key that the source writes as a fixed name, string or
// number. A computed key has none.
func jsFixedKey(k *sitter.Node, src []byte) (string, bool) {
	if k == nil {
		return "", false
	}
	switch k.Kind() {
	case "property_identifier", "private_property_identifier", "identifier", "number":
		return jsText(k, src), true
	case "string":
		text := jsText(k, src)
		if len(text) >= 2 {
			return text[1 : len(text)-1], true
		}
	}
	return "", false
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
