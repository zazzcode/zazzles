package parse

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Callable is a callable syntax node (a function, a method, an arrow
// function, a lambda, a closure or a property hook) as its adapter reads it:
// the label that the language's own syntax gives it, as written, or "" for a
// callable without a name, and its parameters and body. The parameters and
// the body hold the callable's own code; its name, its decorators or
// attributes and a computed key are written outside them and run with the
// definition, not with the callable.
//
// Returned says, for a callable without a name, that it is the value that
// the callable around it returns, by the grammar of its language: the
// operand of a return statement, or the expression body of an arrow
// function or a lambda, read through the expressions whose value can be it
// (parentheses, type wrappers, a branch of a conditional, an operand of an
// operator whose value is one of its operands). A call of it, an argument
// and any other place are not. The adapter sets it with Returned and its
// ReturnGrammar; the walk has that one owner.
type Callable struct {
	Label            string
	Parameters, Body *sitter.Node
	Returned         bool
}

// ReturnGrammar is what an adapter says of its grammar for Returned. It is a
// table of node kinds and field names of the language's syntax and names no
// framework or library. Every form that Returned reads is one entry here,
// with one row in the adapter's TestReturnedFunctionReference.
//
//   - Return is the kind of a return statement: an expression that reaches
//     it is its operand.
//   - Body holds the kinds of a callable with an expression body, under the
//     field "body" (an arrow function, a lambda).
//   - Value holds the kinds of an expression whose value is, or can be, the
//     value of one of its operands, with the places of those operands:
//     parentheses, a type wrapper, a conditional and its branches, a comma
//     expression and its last operand.
//   - Operators holds the kinds of an operator expression, whose operator
//     token stands under the field "operator", and for each operator token
//     whose value can be an operand the places of those operands. An
//     operator that is not listed gives another value, such as a boolean.
//
// A place is listed only when the node's value can be a callable standing
// there. A callable is truthy, so the left operand of an operator that
// gives its right operand when the left one is truthy (a && b, a and b) is
// no place, and neither is the condition of a conditional.
type ReturnGrammar struct {
	Return    string
	Body      map[string]bool
	Value     map[string][]Operand
	Operators map[string]map[string][]Operand
}

// Operand is a place of an operand in its node: any child (Any), the child
// under a field (Field), or the first or the last named child, comments
// aside (First, Last). Without, when set, limits the place to a node that
// has no child under that field (the condition of PHP's a ?: b, which has no
// middle branch).
type Operand struct {
	Any, First, Last bool
	Field, Without   string
}

// AnyOperand is the place list of a kind with one operand, such as
// parentheses.
var AnyOperand = []Operand{{Any: true}}

// Returned is the one walk behind Callable.Returned: it reports whether the
// callable n is the value that the callable around it returns, by the
// adapter's grammar g. It climbs from n while each node around it has the
// value of the node below (ReturnGrammar.Value, ReturnGrammar.Operators)
// and says yes at a return statement or at the expression body of a
// callable. Any other node, such as a call, an argument list, an array or
// an assignment, ends the climb with no. The test of the body field is
// defence: a callable in a parameter default or a return type ends the
// climb at its parameter or type node before it reaches the callable.
func Returned(n *sitter.Node, g *ReturnGrammar) bool {
	value := n
	for p := n.Parent(); p != nil; value, p = p, p.Parent() {
		kind := p.Kind()
		switch {
		case kind == g.Return:
			return true
		case g.Body[kind]:
			return SameNode(p.ChildByFieldName("body"), value)
		}
		places, listed := g.Value[kind]
		if operators, operator := g.Operators[kind]; operator {
			op := p.ChildByFieldName("operator")
			if op == nil {
				return false
			}
			places, listed = operators[op.Kind()]
		}
		if !listed || !operandAt(p, value, places) {
			return false
		}
	}
	return false
}

// operandAt reports whether the child value of p stands at one of places.
func operandAt(p, value *sitter.Node, places []Operand) bool {
	for _, place := range places {
		if place.Without != "" && p.ChildByFieldName(place.Without) != nil {
			continue
		}
		switch {
		case place.Any:
			return true
		case place.Field != "":
			if SameNode(p.ChildByFieldName(place.Field), value) {
				return true
			}
		case place.First, place.Last:
			var first, last *sitter.Node
			for i := uint(0); i < p.NamedChildCount(); i++ {
				if child := p.NamedChild(i); !child.IsExtra() {
					if first == nil {
						first = child
					}
					last = child
				}
			}
			if place.First && SameNode(first, value) || place.Last && SameNode(last, value) {
				return true
			}
		}
	}
	return false
}

// SameNode reports whether a and b are the same syntax node of one tree:
// the same kind over the same bytes. It is false for a nil node.
func SameNode(a, b *sitter.Node) bool {
	return a != nil && b != nil && a.StartByte() == b.StartByte() && a.EndByte() == b.EndByte() && a.Kind() == b.Kind()
}

// CallableLabel returns the callable that a syntax node is, or false. Each
// adapter supplies one from its grammar; it names no framework or library.
type CallableLabel func(n *sitter.Node) (Callable, bool)

// Decorator reports a decorator or attribute node of a grammar: syntax
// attached to a definition or to a parameter that runs with the definition.
type Decorator func(n *sitter.Node) bool

// enclosingStepLimit bounds the climb from an operation to its callable.
const enclosingStepLimit = 4096

// nameTargetBytes bounds a label built by NameTarget: 120 characters of at
// most 4 bytes.
const nameTargetBytes = 480

// NameTarget is the one rule by which a callable bound by a plain assignment
// or declaration, or written under a key, gets a name; a key is read as a
// left side. It returns the label of the left side when that side consists
// of name tokens only: every leaf of its subtree, comments and other extras
// aside, is a token for which name reports true, given the kind of the token
// before it ("" for the first). The label is those tokens joined as written,
// without the white space or comments between them. A side with a syntax
// error or any other token, such as a bracket, a call, a string, a number or
// a computed part, gives none, and so does a label that cannot be saved. The
// walk stops once the label passes 480 bytes. Each adapter supplies the name
// tokens of its grammar.
func NameTarget(left *sitter.Node, src []byte, name func(kind, prev string) bool) (string, bool) {
	if left == nil || left.HasError() {
		return "", false
	}
	var label strings.Builder
	prev, ok := "", true
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		switch {
		case n.IsExtra():
		case n.ChildCount() == 0:
			kind := n.Kind()
			if !name(kind, prev) || label.Len()+int(n.EndByte()-n.StartByte()) > nameTargetBytes {
				ok = false
				return
			}
			label.Write(src[n.StartByte():n.EndByte()])
			prev = kind
		default:
			for i := uint(0); i < n.ChildCount() && ok; i++ {
				walk(n.Child(i))
			}
		}
	}
	walk(left)
	if !ok || !analysis.ValidFunctionLabel(label.String()) {
		return "", false
	}
	return label.String(), true
}

// EnclosingCallable climbs from the smallest named node that covers the bytes
// [start, end) to the first callable that holds the operation as its own code
// and returns it with its label. An operation is a callable's own code when
// it is the callable itself, lies in its body, or lies in its parameters and
// not in a decorator attached to one of them. An operation in the callable's
// name, its decorators or attributes, or a computed key is not, so the climb
// goes on past that callable to the one around the definition. A callable
// without a name that is returned (Callable.Returned) is found with its own
// range and the label of a returned function (returnedLabel). Any other
// callable without a name, and a returned one that no function can name, is
// found with its own range and the name "", and the caller says how it is
// labelled. The search never returns a callable further up, because the
// work of an unnamed callable is not its wrapper's. ok is false
// when the callable found has a name that cannot be saved or a
// syntax error, for code
// outside any callable and past the step bound. steps counts the nodes
// visited.
func EnclosingCallable(root *sitter.Node, start, end uint, label CallableLabel, decorator Decorator) (fn *sitter.Node, name string, ok bool, steps int) {
	n := root.NamedDescendantForByteRange(start, end)
	var decorators []*sitter.Node
	for ; n != nil && steps < enclosingStepLimit; n = n.Parent() {
		steps++
		if decorator != nil && decorator(n) {
			decorators = append(decorators, n)
		}
		c, callable := label(n)
		if !callable || !ownCode(n, c, start, end, decorators) {
			continue
		}
		name := c.Label
		if name == "" && c.Returned {
			name, steps = returnedLabel(n, label, decorator, steps)
		}
		if name != "" && !analysis.ValidFunctionLabel(name) || n.HasError() || n.StartByte() > start || end > n.EndByte() {
			return nil, "", false, steps
		}
		return n, name, true, steps
	}
	return nil, "", false, steps
}

// returnedLabel is the label of a returned callable fn without a name
// (analysis.ReturnedFunctionLabel): the climb goes on from fn to the
// callable that holds it as its own code, its factory. A factory with a
// label names fn. A factory without one that is itself returned passes the
// climb on to its own factory, so a returned callable inside another one is
// named after the nearest labelled factory and keeps its own range. Any
// other factory, a factory with a syntax error, no factory, a label that
// cannot be saved and the step bound give "". steps goes on counting the
// nodes visited. The own-code test and the list of decorators are defence:
// the nearest callable around a return statement or an expression body
// always holds it in its body, so the test cannot fail today; it is kept so
// that a later grammar entry cannot credit a callable for code in its name
// or decorators. Rule: contract 06, section 4, "a function returned without
// a name".
func returnedLabel(fn *sitter.Node, label CallableLabel, decorator Decorator, steps int) (string, int) {
	inner := fn
	var decorators []*sitter.Node
	for n := fn.Parent(); n != nil && steps < enclosingStepLimit; n = n.Parent() {
		steps++
		if decorator != nil && decorator(n) {
			decorators = append(decorators, n)
		}
		c, callable := label(n)
		if !callable || !ownCode(n, c, inner.StartByte(), inner.EndByte(), decorators) {
			continue
		}
		switch {
		case n.HasError():
			return "", steps
		case c.Label != "":
			name, ok := analysis.ReturnedFunctionLabel(c.Label)
			if !ok {
				return "", steps
			}
			return name, steps
		case !c.Returned:
			return "", steps
		}
		inner, decorators = n, nil
	}
	return "", steps
}

// ownCode reports whether the bytes [start, end) are the callable n's own
// code: n itself, or within its body, or within its parameters and outside
// a decorator attached to one of them. decorators are the decorator nodes
// climbed through so far.
func ownCode(n *sitter.Node, c Callable, start, end uint, decorators []*sitter.Node) bool {
	within := func(part *sitter.Node) bool {
		return part != nil && part.StartByte() <= start && end <= part.EndByte()
	}
	switch {
	case start <= n.StartByte() && n.EndByte() <= end, within(c.Body):
		return true
	case !within(c.Parameters):
		return false
	}
	for _, d := range decorators {
		if parameter := d.Parent(); parameter != nil {
			if list := parameter.Parent(); list != nil && list.Id() == c.Parameters.Id() {
				return false
			}
		}
	}
	return true
}

// FunctionSource is a parsed file of an adapter: the root of its live tree,
// whose byte offsets are the file's, the SHA-256 of the file's bytes, and the
// adapter's callables and decorators for it.
type FunctionSource struct {
	Root      *sitter.Node
	SHA256    string
	Label     CallableLabel
	Decorator Decorator
}

// FunctionCounts are the costs of AttachFunctions, for tests: syntax nodes
// visited, distinct operations looked up, uses that reused a look-up, and
// rows added.
type FunctionCounts struct {
	Nodes, Lookups, Reused, Rows int
}

// AttachFunctions gives each use of out.Uses[from:] that names no function
// yet the callable around its operation, and adds that callable's row
// to out.Functions, which it always leaves non-nil. A callable without a name
// has the label of its file and line (analysis.UnnamedFunctionLabel). source
// returns the
// adapter's parsed file, or false for a file the adapter did not parse. A use
// gets no reference when its operation has no byte range, lies in another
// file or revision than the parsed one, or EnclosingCallable finds none. The
// same rule holds for every kind of use. Each distinct operation asks the
// tree once.
func AttachFunctions(out *analysis.AnalysisReport, from int, source func(file string) (FunctionSource, bool)) (FunctionCounts, error) {
	type sink struct {
		file, sha  string
		start, end int
	}
	var counts FunctionCounts
	files := map[string]*FunctionSource{}
	answers := map[sink]string{}
	added := map[string]bool{}
	var rows []analysis.EnclosingFunction
	for i := from; i < len(out.Uses); i++ {
		u := &out.Uses[i]
		s := u.Sink.Span
		if u.FunctionID != "" || s.StartByte < 0 || s.EndByte <= s.StartByte {
			continue
		}
		key := sink{s.File, u.Sink.SHA256, s.StartByte, s.EndByte}
		id, seen := answers[key]
		if seen {
			counts.Reused++
		} else {
			f, known := files[s.File]
			if !known {
				if src, ok := source(s.File); ok && src.Root != nil {
					f = &src
				}
				files[s.File] = f
			}
			if f != nil && f.SHA256 == u.Sink.SHA256 && s.EndByte <= int(f.Root.EndByte()) {
				counts.Lookups++
				n, name, ok, steps := EnclosingCallable(f.Root, uint(s.StartByte), uint(s.EndByte), f.Label, f.Decorator)
				counts.Nodes += steps
				if ok {
					at := Span(s.File, n)
					id = analysis.FunctionID(s.File, f.SHA256, at.StartByte, at.EndByte)
					if !added[id] {
						added[id] = true
						if name == "" {
							name = analysis.UnnamedFunctionLabel(at)
						}
						rows = append(rows, analysis.EnclosingFunction{ID: id, Name: name, Span: at, SHA256: f.SHA256})
					}
				}
			}
			answers[key] = id
		}
		u.FunctionID = id
	}
	counts.Rows = len(rows)
	if out.Functions == nil {
		out.Functions = []analysis.EnclosingFunction{}
	}
	return counts, out.MergeFunctions(rows)
}
