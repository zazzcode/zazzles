package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// independentCall reports whether the indexed call has an independent result.
func (f *flow) independentCall(call *sitter.Node) bool {
	if f.set == nil || call.Kind() != "call_expression" {
		return false
	}
	return f.set.callResolution(f.module, call).independentResult()
}

// independentResult checks the existing binding before using a method
// name. Flow consults this only for a call with no dependencies. A match
// supplies no evidence of validation or protection.
func (r callResolution) independentResult() bool {
	switch r.Kind {
	case callKnownClass, callBuiltinMethod, callPackageMember:
		row, ok := analysispacks.JSIndependentResults.Get(r.Method)
		return ok && r.Receiver == row.Receiver
	}
	return false
}
