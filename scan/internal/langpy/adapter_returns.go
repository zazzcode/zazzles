package langpy

import "github.com/zazzcode/zazzles/scan/internal/parse"

// pyReturnGrammar is the grammar table of parse.Returned for Python: the
// operand of a return statement or the body of a lambda, read through
// parentheses, either branch of a conditional expression (a if c else b: its
// first and last operand; the condition stands between them), the value of
// an assignment expression (name := value), either operand of or, whose
// value is one of its operands, and the right operand of and. The left
// operand of and is no place: a function is truthy, so the value of f and x
// is x. A statement that is nothing but a binding (Binding) is an expression
// statement, around an assignment, and a definition with its decorators,
// which binds what the decorators give.
var pyReturnGrammar = &parse.ReturnForms{
	Return:  "return_statement",
	Name:    "identifier",
	Binding: map[string]bool{"expression_statement": true, "decorated_definition": true},
	Body:    map[string]bool{"lambda": true},
	Value: map[string][]parse.Operand{
		"parenthesized_expression": parse.AnyOperand,
		"conditional_expression":   {{First: true}, {Last: true}},
		"named_expression":         {{Field: "value"}},
	},
	Operators: map[string]map[string][]parse.Operand{
		"boolean_operator": {
			"and": {{Field: "right"}},
			"or":  {{Field: "left"}, {Field: "right"}},
		},
	},
}
