package langjs

import (
	"sort"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// unmodeledCall keeps the argument nodes of a call or construction in a helper
// body whose result the scanner does not model.
type unmodeledCall struct {
	args *sitter.Node
}

type callSpan struct{ start, end int }

// noteUnmodeledCall records a call or construction whose result is not
// modeled. Only a helper body's flow records them; see carryUnmodeledInputs.
func (f *flow) noteUnmodeledCall(n, args *sitter.Node) {
	if f.unmodeled == nil {
		return
	}
	f.unmodeled[callSpan{int(n.StartByte()), int(n.EndByte())}] = unmodeledCall{args}
}

// carryUnmodeledInputs keeps a helper's return value and its gaps. When that
// value holds, itself or in a member or element at any depth, the result of a
// call or construction in the helper's own body that the scanner does not
// model, such as a query's rows or a promise around one, the result is not
// known to be harmless: it and each of its members may carry every argument of
// the helper, with the call transfer and an unknown_transfer gap, as for a call
// that is not followed. The one exception is a call whose arguments are all
// inline callbacks that only compare (predicateCallback), such as a lookup
// by comparison: it puts no argument into its result.
func (f *flow) carryUnmodeledInputs(ret value, child *flow, hm *sourceModule, helper, call *sitter.Node, name string, args []value) value {
	unknown := false
	for _, r := range child.returns {
		for _, g := range unmodeledResults(r, 0) {
			if g.At.File != hm.file || g.At.StartByte < int(helper.StartByte()) || g.At.EndByte > int(helper.EndByte()) {
				continue
			}
			if c, ok := child.unmodeled[callSpan{g.At.StartByte, g.At.EndByte}]; !ok || !comparisonOnly(c.args, hm.src) {
				unknown = true
			}
		}
	}
	if !unknown {
		return ret
	}
	carried := value{}
	for _, a := range args {
		carried = combine(carried, a)
	}
	// The result may hold what the arguments carry, not their member
	// structure: only the dependencies and gaps travel.
	carried = value{deps: carried.deps, gaps: carried.gaps}
	if len(carried.deps) == 0 && len(carried.gaps) == 0 {
		return ret
	}
	carried = f.transfer(carried, "call_argument_dependency", call)
	if len(carried.deps) > 0 {
		carried.gaps = append(carried.gaps, f.gap("unknown_transfer", "helper result ends in a call that is not modeled and may carry its arguments: "+name, call))
	}
	return withCarried(ret, carried, 0)
}

// comparisonOnly reports arguments that are all inline predicate callbacks.
func comparisonOnly(args *sitter.Node, src []byte) bool {
	if args == nil || args.NamedChildCount() == 0 {
		return false
	}
	for i := uint(0); i < args.NamedChildCount(); i++ {
		if arg := args.NamedChild(i); !isFunction(arg) || !predicateCallback(arg, src) {
			return false
		}
	}
	return true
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

// localReceives records, in a helper body, that a call on a local such as
// rows.push(x) may store its arguments in that local: an argument that holds an
// unmodeled result, or depends on one, stays with the local from then on.
func (f *flow) localReceives(fn *sitter.Node, values []value) {
	if f.unmodeled == nil || fn.Kind() != "member_expression" {
		return
	}
	obj := fn.ChildByFieldName("object")
	if obj == nil || obj.Kind() != "identifier" {
		return
	}
	name := obj.Utf8Text(f.module.src)
	local, ok := f.env[name]
	if !ok {
		return
	}
	changed := false
	for _, v := range values {
		if holdsUnmodeled(v, 0) {
			if added, ok := newToLocal(local, v); ok {
				local, changed = combine(local, added), true
			}
		}
	}
	if changed {
		f.env[name] = local
	}
}

// newToLocal keeps the part of a received value that the local does not
// already hold: dependencies on a source it has no dependency on, and
// unmodeled results it does not carry. A source the local already depends on
// adds no second path.
func newToLocal(local, v value) (value, bool) {
	sources := map[analysis.Span]bool{}
	for _, d := range local.deps {
		sources[d.Source.Span] = true
	}
	results := map[analysis.Span]bool{}
	for _, g := range unmodeledResults(local, 0) {
		results[g.At] = true
	}
	var out value
	for _, d := range v.deps {
		if !sources[d.Source.Span] {
			sources[d.Source.Span] = true
			out.deps = append(out.deps, d)
		}
	}
	for _, g := range unmodeledResults(v, 0) {
		if !results[g.At] {
			results[g.At] = true
			out.gaps = append(out.gaps, g)
		}
	}
	return out, len(out.deps)+len(out.gaps) > 0
}

// holdsUnmodeled reports a value that is, or depends on, a result the scanner
// does not model, at any depth of its fields.
func holdsUnmodeled(v value, depth int) bool {
	for _, g := range v.gaps {
		if g.Kind == "unknown_call_result" || g.Kind == "unknown_transfer" {
			return true
		}
	}
	if depth < 8 {
		for _, field := range v.fields {
			if holdsUnmodeled(field, depth+1) {
				return true
			}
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
