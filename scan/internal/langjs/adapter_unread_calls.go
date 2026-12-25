package langjs

import "github.com/zazzcode/zazzles/scan/internal/parse"

func jsUnreadCallForms() parse.UnreadCallForms {
	return parse.UnreadCallForms{
		Await: "await_expression",
		Later: map[string]bool{"arrow_function": true, "function_expression": true, "function": true, "generator_function": true,
			"method_definition": true, "class_body": true, "statement_block": true},
	}
}
