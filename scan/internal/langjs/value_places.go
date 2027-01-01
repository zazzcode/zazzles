package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// jsValuePlace returns the line of a value and what gets it, by one rule: the nearest call
// around the value that holds it in its arguments, at any depth of expression, up to the
// next function body. Then handed is parse.HandedCall, and line and holder are that call.
// When the call is a decorator, the mark gets the value: handed is parse.HandedMark, line
// is the decorator and holder its expression. Without such a call the line is the
// heritage of a class, or the statement that holds the value, handed is empty and holder
// is the value itself.
//
// The value itself must be what the call holds. Where the code around takes something
// from it (jsTakenFrom), the nearest call or mark gets a part of it: handed is
// parse.HandedPart, with the same line and holder. Without such a call the line is the
// statement, or the heritage, and holder is nil.
func jsValuePlace(m *sourceModule, n *sitter.Node) (line, holder *sitter.Node, handed string) {
	holder = n
	for at, p := n, n.Parent(); p != nil && !jsPlaceEnds(p); at, p = p, p.Parent() {
		if holder != nil && jsTakenFrom(p, at) {
			// helper.bind(obj): the bound function is the value. The way to bind is read on
			// the definition itself, not on the result of a call.
			if bound := jsBoundFunction(m, p); bound != nil && n.Kind() != "call_expression" && n.Kind() != "new_expression" {
				p = bound
				continue
			}
			holder = nil
		}
		switch p.Kind() {
		case "arguments":
			c := p.Parent()
			if c == nil || c.Kind() != "call_expression" && c.Kind() != "new_expression" {
				continue
			}
			line, handed = c, parse.HandedCall
			if d := c.Parent(); d != nil && d.Kind() == "decorator" {
				line, handed = d, parse.HandedMark
			}
			if holder == nil {
				handed = parse.HandedPart
			}
			return line, c, handed
		case "class_heritage":
			return p, nil, ""
		}
	}
	at := n
	for at.Parent() != nil && !statementKind(at.Kind()) {
		at = at.Parent()
	}
	return at, holder, ""
}

// jsTakenFrom reports that p takes something from its child at and does not pass it on: at
// is the object of a member or of an element, or what a call runs. In
// render({ users: Guard.objects.all() }), bus.use(new Guard().check) and
// bus.use(limit(10).x) the call gets what is read off the class or the result, not the
// class or the result.
func jsTakenFrom(p, at *sitter.Node) bool {
	switch p.Kind() {
	case "member_expression", "subscript_expression":
		return sameNode(p.ChildByFieldName("object"), at)
	case "call_expression":
		return sameNode(p.ChildByFieldName("function"), at)
	case "new_expression":
		return sameNode(p.ChildByFieldName("constructor"), at)
	}
	return false
}

// jsBoundFunction returns the call f.bind(obj) when member is its f.bind: the language's
// own way to bind a function to an object, whose result is that function.
func jsBoundFunction(m *sourceModule, member *sitter.Node) *sitter.Node {
	if member.Kind() != "member_expression" || textNode(member.ChildByFieldName("property"), m.src) != "bind" {
		return nil
	}
	if c := member.Parent(); c != nil && c.Kind() == "call_expression" && sameNode(c.ChildByFieldName("function"), member) {
		return c
	}
	return nil
}

// jsPlaceEnds reports where the way up from a value ends: a function body, a statement, a
// declaration, a decorator.
func jsPlaceEnds(p *sitter.Node) bool {
	return aFunction(p) || statementKind(p.Kind())
}

func statementKind(kind string) bool {
	switch kind {
	case "decorator", "public_field_definition", "field_definition":
		return true
	}
	return strings.HasSuffix(kind, "_statement") || strings.HasSuffix(kind, "_declaration")
}

// wrapperKind reports an expression that only wraps another: parentheses and types.
func wrapperKind(kind string) bool {
	switch kind {
	case "parenthesized_expression", "as_expression", "satisfies_expression", "non_null_expression", "type_assertion":
		return true
	}
	return false
}

// ownDefinition reports a name at a place that binds it: the name of a declaration, a
// parameter, a pattern, the left side of an assignment. Such a place is no expression.
// The name of a JSX element (<Panel />) is the name of that element too: the element
// shows the component, which is a call of it and no value.
func ownDefinition(p, e *sitter.Node) bool {
	if strings.HasSuffix(p.Kind(), "assignment_pattern") && sameNode(p.ChildByFieldName("right"), e) {
		return false // the default of a pattern is an expression: { h = helper }, (handler = helper)
	}
	if p.Kind() == "formal_parameters" || strings.HasSuffix(p.Kind(), "_pattern") {
		return true
	}
	for _, field := range []string{"name", "pattern", "parameter", "label", "alias"} {
		if sameNode(p.ChildByFieldName(field), e) {
			return true
		}
	}
	switch p.Kind() {
	case "assignment_expression", "augmented_assignment_expression", "for_in_statement":
		return sameNode(p.ChildByFieldName("left"), e)
	}
	return false
}

// importedHere reports a name in an import, also in const run = require('./x').run. A
// require anywhere else gives a value: bus.use(require('./x').run).
func importedHere(m *sourceModule, e *sitter.Node) bool {
	for p := e.Parent(); p != nil && !strings.HasSuffix(p.Kind(), "_statement"); p = p.Parent() {
		if p.Kind() == "import_clause" || p.Kind() == "import_specifier" || p.Kind() == "namespace_import" {
			return true
		}
	}
	object := e
	for object.Kind() == "member_expression" {
		object = unwrapTS(object.ChildByFieldName("object"))
	}
	if object.Kind() != "call_expression" {
		return false
	}
	if callee := calleeOf(object); callee == nil || callee.Kind() != "identifier" || textNode(callee, m.src) != analysispacks.JSRequire {
		return false
	}
	p := e.Parent()
	for p != nil && wrapperKind(p.Kind()) {
		e, p = p, p.Parent()
	}
	return p != nil && p.Kind() == "variable_declarator" && sameNode(p.ChildByFieldName("value"), e)
}

// exportsIt reports a name, or a function written in place, that an export gives out:
// export { f }, export default f, module.exports = f, exports.f = f, and a direct member
// of the object that is exported (module.exports = { f }, export default { run: f }).
// Anything deeper in an exported value, such as a list of handlers, is handed over with
// that value and stands as a value.
func exportsIt(m *sourceModule, e *sitter.Node) bool {
	up := func(n *sitter.Node) (*sitter.Node, *sitter.Node) {
		p := n.Parent()
		for p != nil && wrapperKind(p.Kind()) {
			n, p = p, p.Parent()
		}
		return n, p
	}
	n, p := up(e)
	if p != nil && p.Kind() == "export_specifier" {
		return true
	}
	if p != nil && p.Kind() == "pair" && sameNode(p.ChildByFieldName("value"), n) {
		n, p = up(p)
	}
	if p != nil && p.Kind() == "object" {
		n, p = up(p)
	}
	if p == nil {
		return false
	}
	switch p.Kind() {
	case "export_statement":
		return true
	case "assignment_expression":
		return sameNode(p.ChildByFieldName("right"), n) && exportTarget(textNode(p.ChildByFieldName("left"), m.src))
	}
	return false
}

// exportTarget reports the target of an assignment that gives a value out of the module:
// module.exports or exports as the whole object, alone or with a member or an element
// (module.exports, exports.f, exports['f']). A name that only starts so is another name.
func exportTarget(text string) bool {
	for _, object := range []string{"module.exports", "exports"} {
		if rest, ok := strings.CutPrefix(text, object); ok && (rest == "" || rest[0] == '.' || rest[0] == '[') {
			return true
		}
	}
	return false
}

// namesOnly reports a name or a chain of names: bus, this.bus.
func namesOnly(n *sitter.Node) bool {
	for n != nil && n.Kind() == "member_expression" {
		n = unwrapTS(n.ChildByFieldName("object"))
	}
	return n != nil && (n.Kind() == "identifier" || n.Kind() == "this")
}

func classNode(n *sitter.Node) bool {
	switch n.Kind() {
	case "class_declaration", "class", "abstract_class_declaration":
		return true
	}
	return false
}

// jsValueKind says what a definition is. A function written as the value of a declaration,
// an assignment or a field is named by it. A method written in an object literal is a
// function written in place, like the value of a key.
func jsValueKind(n *sitter.Node) string {
	switch n.Kind() {
	case "method_definition":
		if p := n.Parent(); p != nil && p.Kind() == "object" {
			return parse.ValueInline // a method written in an object literal, as key: function () {} is
		}
		return parse.ValueMethod
	case "class_declaration", "class", "abstract_class_declaration":
		return parse.ValueClass
	case "function_declaration", "generator_function_declaration":
		return parse.ValueFunction
	}
	p := n.Parent()
	for p != nil && wrapperKind(p.Kind()) {
		p = p.Parent()
	}
	if p != nil {
		switch p.Kind() {
		case "variable_declarator", "assignment_expression", "public_field_definition", "field_definition":
			return parse.ValueFunction
		}
	}
	return parse.ValueInline
}
