package langphp

import "github.com/zazzcode/zazzles/scan/internal/parse"

// phpReturnGrammar is the grammar table of parse.Returned for PHP: the
// operand of a return statement or the body of an arrow function, read
// through parentheses, either branch of a conditional, the condition of a
// short conditional (a ?: b), either operand of ??, whose value is one of
// their operands, and the result of an arm of match, the default arm
// included. The operands of ||, &&, or and and give a boolean. The subject of
// match and the conditions of an arm are no places. A statement that is
// nothing but a binding (Binding) is an expression statement, around an
// assignment.
var phpReturnGrammar = &parse.ReturnForms{
	Return:  "return_statement",
	Name:    "variable_name",
	Binding: map[string]bool{"expression_statement": true},
	Body:    map[string]bool{"arrow_function": true},
	Value: map[string][]parse.Operand{
		"parenthesized_expression":     parse.AnyOperand,
		"conditional_expression":       {{Field: "body"}, {Field: "alternative"}, {Field: "condition", Without: "body"}},
		"match_expression":             {{Field: "body"}},
		"match_block":                  parse.AnyOperand,
		"match_conditional_expression": {{Field: "return_expression"}},
		"match_default_expression":     {{Field: "return_expression"}},
	},
	Operators: map[string]map[string][]parse.Operand{
		"binary_expression": {"??": {{Field: "left"}, {Field: "right"}}},
	},
}
