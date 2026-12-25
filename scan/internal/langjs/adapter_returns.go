package langjs

import "github.com/zazzcode/zazzles/scan/internal/parse"

// jsReturnGrammar is the grammar table of parse.Returned for JavaScript and
// TypeScript: the operand of a return statement or the body of an arrow
// function, read through parentheses, type wrappers, either branch of a
// conditional, the last operand of the comma operator, either operand of ||
// and ??, whose value is one of their operands, and the right operand of &&.
// The left operand of && is no place: a function is truthy, so the value of
// f && x is x. A statement that is nothing but a binding (Binding) is a
// declaration with const, let or var and an expression statement, around an
// assignment. A block, a label and the branch of an if are none: a name
// declared there can end with the block.
var jsReturnGrammar = &parse.ReturnForms{
	Return:  "return_statement",
	Name:    "identifier",
	Binding: map[string]bool{"lexical_declaration": true, "variable_declaration": true, "expression_statement": true},
	Body:    map[string]bool{"arrow_function": true},
	Value: map[string][]parse.Operand{
		"parenthesized_expression": parse.AnyOperand,
		"as_expression":            parse.AnyOperand,
		"satisfies_expression":     parse.AnyOperand,
		"non_null_expression":      parse.AnyOperand,
		"type_assertion":           parse.AnyOperand,
		"ternary_expression":       {{Field: "consequence"}, {Field: "alternative"}},
		"sequence_expression":      {{Last: true}},
	},
	Operators: map[string]map[string][]parse.Operand{
		"binary_expression": {
			"&&": {{Field: "right"}},
			"||": {{Field: "left"}, {Field: "right"}},
			"??": {{Field: "left"}, {Field: "right"}},
		},
	},
}
