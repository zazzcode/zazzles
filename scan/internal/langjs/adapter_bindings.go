package langjs

import "github.com/zazzcode/zazzles/scan/internal/parse"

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
