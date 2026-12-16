package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// visiblyHarmless reports whether a logged expression is built only of literals,
// lengths, comparisons, facts that the flow recorded, such as the host of an
// address, and constants that are set to one of these. It reads the source of the
// expression and follows no value. names counts the constants on the way. An array
// or object in a constant can change, so it is not harmless there. See
// .zazz/specifications/scan/python-log-calls.md, rule 1.
func (m *sourceModule) visiblyHarmless(n *sitter.Node, paths parse.ConfigurationPaths, names int) bool {
	n = unwrapTS(n)
	if n == nil || names > 4 {
		return false
	}
	if nonContentNode(n, m.src) && (n.Kind() != "call_expression" || len(m.nameBindings().All("Boolean")) == 0) || paths.FactAt(parse.Span(m.file, n)) {
		return true
	}
	all := func(nodes ...*sitter.Node) bool {
		for _, c := range nodes {
			if c == nil || c.Kind() != "comment" && !m.visiblyHarmless(c, paths, names) {
				return false
			}
		}
		return true
	}
	children := func(n *sitter.Node) bool {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if !all(n.NamedChild(i)) {
				return false
			}
		}
		return true
	}
	switch n.Kind() {
	case "string", "number", "true", "false", "null", "string_fragment", "escape_sequence":
		return true
	case "undefined":
		return true
	case "template_string", "template_substitution", "parenthesized_expression":
		return children(n)
	case "array", "object":
		return names == 0 && children(n)
	case "pair":
		key := n.ChildByFieldName("key")
		return key != nil && (key.Kind() != "computed_property_name" || children(key)) && all(n.ChildByFieldName("value"))
	case "unary_expression":
		return all(n.ChildByFieldName("argument"))
	case "binary_expression":
		return all(n.ChildByFieldName("left"), n.ChildByFieldName("right"))
	case "ternary_expression":
		return all(n.ChildByFieldName("consequence"), n.ChildByFieldName("alternative"))
	case "identifier", "shorthand_property_identifier":
		return m.visiblyHarmless(m.constant(n), paths, names+1)
	case "call_expression":
		fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
		name, _, _ := strings.Cut(fn.Utf8Text(m.src), ".")
		if text := fn.Utf8Text(m.src); text != "String" && text != "JSON.stringify" {
			return false
		}
		return args != nil && args.Kind() == "arguments" && len(m.nameBindings().All(name)) == 0 && children(args)
	}
	return false
}

// declared returns the value of a name that is read at n, when one declaration in
// the function around it, or in the file, is all that binds it.
func (m *sourceModule) declared(n *sitter.Node) *sitter.Node {
	b := m.nameBindings().Once(n.Utf8Text(m.src), n.StartByte())
	if b == nil || b.Parent.Kind() != "variable_declarator" || b.Field != "name" {
		return nil
	}
	return b.Parent.ChildByFieldName("value")
}

// constant returns the value of a name that one const declaration binds.
func (m *sourceModule) constant(n *sitter.Node) *sitter.Node {
	value := m.declared(n)
	if value == nil {
		return nil
	}
	d := value.Parent().Parent()
	if d == nil || d.Kind() != "lexical_declaration" || d.ChildCount() == 0 || d.Child(0).Kind() != "const" {
		return nil
	}
	return value
}

// nameBindings returns the bindings of the names of the file, read once.
func (m *sourceModule) nameBindings() *parse.Bindings {
	if m.names == nil {
		m.names = parse.NewBindings(m.tree.RootNode(), m.src, jsBindingForms)
	}
	return m.names
}

var jsBindingForms = parse.BindingForms{
	Names: func(kind, parent string) bool { // a type is no value, but a class in TypeScript is one
		return kind == "identifier" || kind == "shorthand_property_identifier_pattern" ||
			kind == "type_identifier" && (parent == "class" || parent == "class_declaration" || parent == "abstract_class_declaration")
	},
	Functions: map[string]bool{"function_declaration": true, "function_expression": true, "generator_function": true, "generator_function_declaration": true,
		"arrow_function": true, "method_definition": true},
	Scopes:  map[string]bool{"statement_block": true, "for_statement": true, "for_in_statement": true, "switch_body": true, "class_static_block": true, "class_body": true},
	Through: map[string]bool{"parenthesized_expression": true, "array": true},
	Reads: func(parent, field string) bool {
		switch parent {
		case "arguments", "binary_expression", "unary_expression", "ternary_expression", "template_substitution", "member_expression", "subscript_expression",
			"call_expression", "new_expression", "pair", "return_statement", "spread_element", "await_expression", "expression_statement", "if_statement",
			"while_statement", "do_statement", "switch_statement", "switch_case", "computed_property_name", "as_expression", "satisfies_expression",
			"non_null_expression", "export_specifier", "throw_statement", "yield_expression", "sequence_expression", "type_query",
			"nested_type_identifier", "nested_identifier":
			return true
		case "variable_declarator", "required_parameter", "optional_parameter", "public_field_definition", "field_definition", "export_statement":
			return field == "value"
		case "assignment_expression", "augmented_assignment_expression", "for_in_statement", "assignment_pattern":
			return field == "right"
		case "arrow_function":
			return field == "body"
		}
		return false
	},
	Inner: func(parent, field string) bool {
		switch parent {
		case "formal_parameters":
			return true
		case "required_parameter", "optional_parameter":
			return field == "pattern"
		case "arrow_function":
			return field == "parameter"
		case "variable_declarator":
			return field == "name"
		}
		return false
	},
}

// harmlessLogger checks that the call which makes a logger is in this file, and
// that the logger got only visibly harmless values: each of its lines can write
// them. How an imported logger was made is not read.
func (m *sourceModule) harmlessLogger(n *sitter.Node, names int) bool {
	n = unwrapTS(n)
	if n == nil || names > 4 {
		return false
	}
	switch n.Kind() {
	case "identifier":
		if n.Utf8Text(m.src) == "console" {
			return len(m.nameBindings().All("console")) == 0
		}
		return m.harmlessLogger(m.declared(n), names+1)
	case "call_expression":
		args := n.ChildByFieldName("arguments")
		if args == nil {
			return false
		}
		var given []*sitter.Node
		for i := uint(0); i < args.NamedChildCount(); i++ {
			if a := args.NamedChild(i); a.Kind() != "comment" {
				given = append(given, a)
			}
		}
		if pinoCreate(m, n) || winstonCreate(m, n) {
			return m.boundOnce(n) && (len(given) == 0 || m.harmlessLoggerOptions(given[0]))
		}
		fn := n.ChildByFieldName("function")
		return fn.Kind() == "member_expression" && memberName(m, fn) == "child" &&
			(len(given) < 1 || m.visiblyHarmless(given[0], nil, 0)) && (len(given) < 2 || m.harmlessLoggerOptions(given[1])) &&
			m.harmlessLogger(fn.ChildByFieldName("object"), names+1)
	}
	return false
}

// boundOnce reports whether only the import binds the name that a call starts
// with, such as winston in winston.createLogger().
func (m *sourceModule) boundOnce(n *sitter.Node) bool {
	for n.Kind() == "call_expression" || n.Kind() == "member_expression" {
		next := n.ChildByFieldName("function")
		if next == nil {
			next = n.ChildByFieldName("object")
		}
		n = next
	}
	return len(m.nameBindings().All(n.Utf8Text(m.src))) == 1
}

// unwrittenLoggerOptions are the options of pino and winston that a line does not
// write. Each other option has to be visibly harmless.
var unwrittenLoggerOptions = map[string]bool{"level": true, "levels": true, "format": true, "transport": true, "transports": true, "timestamp": true,
	"enabled": true, "silent": true, "exitOnError": true, "exceptionHandlers": true, "rejectionHandlers": true}

func (m *sourceModule) harmlessLoggerOptions(n *sitter.Node) bool {
	n = unwrapTS(n)
	if n.Kind() == "call_expression" { // pino(pino.destination(1)) has no options
		fn := n.ChildByFieldName("function")
		return fn.Kind() == "member_expression" && (memberName(m, fn) == "destination" || memberName(m, fn) == "transport") &&
			m.imports[fn.ChildByFieldName("object").Utf8Text(m.src)].module == "pino"
	}
	if n.Kind() != "object" {
		return false
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		c := n.NamedChild(i)
		name := c.Utf8Text(m.src)
		if c.Kind() == "pair" {
			name = strings.Trim(c.ChildByFieldName("key").Utf8Text(m.src), "'\"")
		}
		if c.Kind() != "comment" && !unwrittenLoggerOptions[name] && !m.visiblyHarmless(c, nil, 0) {
			return false
		}
	}
	return true
}
