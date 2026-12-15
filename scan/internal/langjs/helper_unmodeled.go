package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// unmodeledCall keeps what entered a call in a helper body whose result the
// scanner does not model: its argument nodes and their values.
type unmodeledCall struct {
	args   *sitter.Node
	values []value
}

type callSpan struct{ start, end int }

// noteUnmodeledCall records the inputs of a call whose result is not modeled.
// Only a helper body's flow records them; see carryUnmodeledInputs.
func (f *flow) noteUnmodeledCall(n, args *sitter.Node, values []value) {
	if f.unmodeled == nil || args == nil {
		return
	}
	f.unmodeled[callSpan{int(n.StartByte()), int(n.EndByte())}] = unmodeledCall{args, append([]value{}, values...)}
}

// carryUnmodeledInputs adds to a helper's return value what entered a call in
// the helper's own body whose result the scanner does not model, such as a
// query's result rows. That result is not known to be harmless: it may carry
// the call's direct arguments, and what a callback passed to it returns. A
// value only read inside such a callback, for example in a comparison, does not
// enter the result through it. The returned value and its gaps are kept, the
// carried value gets the call transfer and, with a dependency, an
// unknown_transfer gap, as for a call that is not followed. A receiver needs no
// entry: a call with a dependency in its receiver is not an unmodeled result.
func (f *flow) carryUnmodeledInputs(ret value, child *flow, hm *sourceModule, helper *sitter.Node, call *sitter.Node, name string) value {
	carried := value{}
	seen := map[callSpan]bool{}
	for _, r := range child.returns {
		for _, g := range r.gaps {
			k := callSpan{g.At.StartByte, g.At.EndByte}
			if g.Kind != "unknown_call_result" || g.At.File != hm.file || k.start < int(helper.StartByte()) || k.end > int(helper.EndByte()) || seen[k] {
				continue
			}
			seen[k] = true
			if c, ok := child.unmodeled[k]; ok {
				carried = combine(carried, child.unmodeledInputs(c))
			}
		}
	}
	if len(carried.deps) == 0 && len(carried.gaps) == 0 {
		return ret
	}
	ret = combine(ret, f.transfer(carried, "call_argument_dependency", call))
	if len(carried.deps) > 0 {
		ret.gaps = append(ret.gaps, f.gap("unknown_transfer", "helper result ends in a call that is not modeled and may carry its arguments: "+name, call))
	}
	return ret
}

// unmodeledInputs combines a recorded call's direct argument values and the
// dependencies of what its callback arguments return.
func (f *flow) unmodeledInputs(c unmodeledCall) value {
	v := value{}
	for i := uint(0); i < c.args.NamedChildCount(); i++ {
		arg := c.args.NamedChild(i)
		if isFunction(arg) {
			v = combine(v, value{deps: f.callbackReturn(arg).deps})
		} else if int(i) < len(c.values) {
			v = combine(v, c.values[i])
		}
	}
	return v
}

// callbackReturn evaluates the one expression a callback returns, in a scratch
// copy of the flow that records nothing, with the callback's parameters bound
// to nothing. A callback with any other body, or one whose result the
// language defines as a boolean, contributes nothing.
func (f *flow) callbackReturn(fn *sitter.Node) value {
	body := fn.ChildByFieldName("body")
	if body == nil {
		return value{}
	}
	expr := body
	if body.Kind() == "statement_block" {
		if body.NamedChildCount() != 1 || body.NamedChild(0).Kind() != "return_statement" || body.NamedChild(0).NamedChildCount() != 1 {
			return value{}
		}
		expr = body.NamedChild(0).NamedChild(0)
	}
	params, ok := functionParameters(fn, f.module.src)
	if !ok || booleanResult(expr, f.module.src) {
		return value{}
	}
	scratch := *f
	scratch.env = copyValues(f.env)
	for _, p := range params {
		scratch.env[p.name] = value{}
	}
	scratch.uses, scratch.returns, scratch.heapWrites = nil, nil, nil
	scratch.gaps = append([]analysis.Gap{}, f.gaps...)
	scratch.context = append([]analysis.Evidence{}, f.context...)
	scratch.helpers, scratch.facts, scratch.conditions, scratch.unmodeled = nil, newInputFacts(), nil, nil
	return scratch.eval(expr)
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
