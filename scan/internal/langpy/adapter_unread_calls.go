package langpy

import "github.com/zazzcode/zazzles/scan/internal/parse"

func pyUnreadCallForms() parse.UnreadCallForms {
	return parse.UnreadCallForms{
		Await: "await",
		Later: map[string]bool{"lambda": true, "block": true, "generator_expression": true},
	}
}
