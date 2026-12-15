package langjs

import (
	"sort"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// unmodeledCall keeps what entered a call or construction in a helper body
// whose result the scanner does not model: its argument nodes and, for a call,
// their values.
type unmodeledCall struct {
	args   *sitter.Node
	values []value
}

type callSpan struct{ start, end int }

// noteUnmodeledCall records a call or construction whose result is not
// modeled. Only a helper body's flow records them; see carryUnmodeledInputs.
func (f *flow) noteUnmodeledCall(n, args *sitter.Node, values []value) {
	if f.unmodeled == nil {
		return
	}
	f.unmodeled[callSpan{int(n.StartByte()), int(n.EndByte())}] = unmodeledCall{args, append([]value{}, values...)}
}

// carryUnmodeledInputs keeps a helper's return value and its gaps, and adds
// what may enter it when the helper's return value holds, itself or in a
// member or element at any depth, the result of a call or a construction in
// its own body that the scanner does not model, such as a query's rows or a
// promise around one. Such a result is not known to be
// harmless, so by default it may carry every argument of the helper, with the
// call transfer and an unknown_transfer gap, as for a call that is not
// followed. Only a form proven narrower carries less: a call whose function
// arguments are all predicates (predicateCallback) carries its direct
// argument values.
func (f *flow) carryUnmodeledInputs(ret value, child *flow, hm *sourceModule, helper, call *sitter.Node, name string, args []value) value {
	seen := map[callSpan]bool{}
	unmodeled, broad := false, false
	carried := value{}
	consider := func(k callSpan) {
		if seen[k] || k.start < int(helper.StartByte()) || k.end > int(helper.EndByte()) {
			return
		}
		c, recorded := child.unmodeled[k]
		seen[k] = true
		unmodeled = true
		if !recorded {
			broad = true
			return
		}
		for i := uint(0); i < c.args.NamedChildCount(); i++ {
			arg := c.args.NamedChild(i)
			switch {
			case isFunction(arg):
				if !predicateCallback(arg, hm.src) {
					broad = true
				}
			case int(i) < len(c.values):
				carried = combine(carried, c.values[i])
			default:
				broad = true
			}
		}
	}
	for _, r := range child.returns {
		for _, g := range unmodeledResults(r, 0) {
			if g.At.File == hm.file {
				consider(callSpan{g.At.StartByte, g.At.EndByte})
			}
		}
	}
	if !unmodeled {
		return ret
	}
	if broad {
		for _, a := range args {
			carried = combine(carried, a)
		}
	}
	if len(carried.deps) == 0 && len(carried.gaps) == 0 {
		return ret
	}
	carried = f.transfer(carried, "call_argument_dependency", call)
	if len(carried.deps) > 0 {
		carried.gaps = append(carried.gaps, f.gap("unknown_transfer", "helper result ends in a call that is not modeled and may carry its arguments: "+name, call))
	}
	return withCarried(ret, carried, 0)
}

// withCarried adds a carried value to a value and to each of its fields at any
// depth, so a member read of the result keeps what the result may carry.
func withCarried(v, carried value, depth int) value {
	v = combine(v, carried)
	if depth < 8 && len(v.fields) > 0 {
		fields := make(map[string]value, len(v.fields))
		for k, field := range v.fields {
			fields[k] = withCarried(field, carried, depth+1)
		}
		v.fields = fields
	}
	return v
}

func hasFunctionArgument(args *sitter.Node) bool {
	for i := uint(0); i < args.NamedChildCount(); i++ {
		if isFunction(args.NamedChild(i)) {
			return true
		}
	}
	return false
}

// unmodeledResults collects the unknown_call_result gaps of a value and of its
// fields at any depth: a result the scanner does not model may sit in a member
// or element of what a helper returns.
func unmodeledResults(v value, depth int) []analysis.Gap {
	var out []analysis.Gap
	for _, g := range v.gaps {
		if g.Kind == "unknown_call_result" {
			out = append(out, g)
		}
	}
	if depth < 8 {
		keys := make([]string, 0, len(v.fields))
		for k := range v.fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			out = append(out, unmodeledResults(v.fields[k], depth+1)...)
		}
	}
	return out
}

// predicateCallback reports a function the language guarantees to return
// only a boolean or nothing, and that neither assigns nor passes on a value:
// every return is a boolean expression (booleanResult), and its body holds no
// assignment, update, call, construction or nested function. Such a callback,
// for example a lookup by comparison, cannot put a captured value into the
// result of the call that receives it.
func predicateCallback(fn *sitter.Node, src []byte) bool {
	body := fn.ChildByFieldName("body")
	if body == nil {
		return false
	}
	if body.Kind() != "statement_block" {
		return booleanResult(body, src) && !writesOrPasses(body, fn)
	}
	if writesOrPasses(body, fn) {
		return false
	}
	ok := true
	var visit func(*sitter.Node)
	visit = func(n *sitter.Node) {
		if n.Kind() == "return_statement" {
			ok = ok && (n.NamedChildCount() == 0 || booleanResult(n.NamedChild(0), src))
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			visit(n.NamedChild(i))
		}
	}
	visit(body)
	return ok
}

func writesOrPasses(n, fn *sitter.Node) bool {
	switch n.Kind() {
	case "assignment_expression", "augmented_assignment_expression", "update_expression", "call_expression", "new_expression", "yield_expression", "await_expression":
		return true
	}
	if isFunctionNode(n) && n != fn {
		return true
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if writesOrPasses(n.NamedChild(i), fn) {
			return true
		}
	}
	return false
}

// booleanResult reports an expression the language defines to produce a
// boolean: a comparison, instanceof, in, logical not, a boolean literal, or
// && and || of such expressions.
func booleanResult(n *sitter.Node, src []byte) bool {
	switch n.Kind() {
	case "true", "false":
		return true
	case "parenthesized_expression":
		return n.NamedChildCount() == 1 && booleanResult(n.NamedChild(0), src)
	case "unary_expression":
		op := n.ChildByFieldName("operator")
		return op != nil && op.Utf8Text(src) == "!"
	case "binary_expression":
		op, l, r := n.ChildByFieldName("operator"), n.ChildByFieldName("left"), n.ChildByFieldName("right")
		if op == nil || l == nil || r == nil {
			return false
		}
		switch op.Utf8Text(src) {
		case "===", "!==", "==", "!=", "<", ">", "<=", ">=", "instanceof", "in":
			return true
		case "&&", "||":
			return booleanResult(l, src) && booleanResult(r, src)
		}
	}
	return false
}
