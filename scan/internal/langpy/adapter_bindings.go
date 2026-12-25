package langpy

import "github.com/zazzcode/zazzles/scan/internal/parse"

var pyBindingForms = parse.BindingForms{
	Names:     func(kind, _ string) bool { return kind == "identifier" },
	Functions: map[string]bool{"function_definition": true, "lambda": true},
	Scopes:    map[string]bool{"class_definition": true},
	Open:      map[string]bool{"wildcard_import": true},
	Through:   map[string]bool{"parenthesized_expression": true, "tuple": true, "list": true, "expression_list": true, "dotted_name": true},
	Reads: func(parent, field string) bool {
		switch parent {
		case "argument_list", "binary_operator", "boolean_operator", "comparison_operator", "not_operator", "unary_operator", "interpolation",
			"conditional_expression", "return_statement", "set", "pair", "subscript", "slice", "if_statement",
			"elif_clause", "while_statement", "assert_statement", "attribute", "call", "keyword_argument", "yield", "list_splat", "expression_statement", "type", "generic_type", "union_type":
			return true
		case "assignment", "augmented_assignment", "for_statement", "for_in_clause":
			return field == "right"
		case "named_expression", "default_parameter", "typed_default_parameter":
			return field == "value"
		case "lambda":
			return field == "body"
		case "import_from_statement":
			return field == "module_name"
		case "aliased_import":
			return field == "name"
		}
		return false
	},
	Inner: func(parent, field string) bool {
		switch parent {
		case "parameters", "lambda_parameters", "typed_parameter":
			return true
		case "default_parameter", "typed_default_parameter":
			return field == "name"
		case "assignment": // a name that is global there has one more occurrence
			return field == "left"
		}
		return false
	},
	Declares: declaresOnly,
}
