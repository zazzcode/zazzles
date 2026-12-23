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
//
// Bound is the plain name that the callable's own syntax binds in the function
// around it: the name of its declaration, or the variable that is the whole left
// side of the assignment or declaration whose value it is. It is nil for a key of
// an object, a member, and the own name of a function expression, which only the
// expression itself sees.
//
// Method says that the callable is a member by its own syntax, such as a method
// or a property hook. It runs when the member is used, so it is part of no
// function around it, also under a string or computed key, which names none.
type Callable struct {
	Label            string
	Parameters, Body *sitter.Node
	Bound            *sitter.Node
	Returned         bool
	Method           bool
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
//
// Name is the kind of a node that is a plain name of the language (an
// identifier, a PHP variable), by which a function can return a function that
// it has bound before (returnsBound). Binding holds the kinds of a statement
// that is nothing but the binding of names standing directly in it: a
// declaration of variables, an expression statement around an assignment, a
// definition with its decorators. A kind that opens a block, a branch, a loop
// or a label is never one.
//
// Block is the kind of a body of Body that is a block and not an expression. Yield and Await
// are the kinds of an expression that hands a value out of a generator, and of one that waits
// for a value.
type ReturnGrammar struct {
	Return    string
	Name      string
	Block     string
	Yield     string
	Await     string
	Binding   map[string]bool
	Body      map[string]bool
	Value     map[string][]Operand
	Operators map[string]map[string][]Operand
}

// Operand is a place of an operand in its node: any child (Any), the child
// under a field (Field), or the first or the last named child, comments
// aside (First, Last). Without, when set, limits the place to a node that
// has no child under that field (the condition of PHP's a ?: b, which has no
// middle branch). Several says that the node holds several such places by its
// kind, as the arms of a match.
type Operand struct {
	Any, First, Last, Several bool
	Field, Without            string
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
func Returned(n *sitter.Node, g *ReturnGrammar) bool { return returnedBy(n, g, false) }

// returnedBy is Returned; with only, the climb ends with no at a node that gives one of
// several operands, so that n is the value whenever the return runs.
func returnedBy(n *sitter.Node, g *ReturnGrammar, only bool) bool {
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
			if only {
				return false
			}
		}
		if only && (len(places) != 1 || places[0].Several) {
			return false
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
		name, ok, steps := callableName(n, c, label, decorator, steps)
		if !ok || n.StartByte() > start || end > n.EndByte() {
			return nil, "", false, steps
		}
		return n, name, true, steps
	}
	return nil, "", false, steps
}

// callableName is the name of the callable n: its label, or that of a returned
// callable. ok is false for a callable that names no function: one with a name
// that cannot be saved or with a syntax error.
func callableName(n *sitter.Node, c Callable, label CallableLabel, decorator Decorator, steps int) (string, bool, int) {
	name := c.Label
	if name == "" && c.Returned {
		name, steps = returnedLabel(n, label, decorator, steps)
	}
	return name, (name == "" || analysis.ValidFunctionLabel(name)) && !n.HasError(), steps
}

// functionAround returns the callable directly around the callable n, with its
// name, when n is its own code. A callable in the name, a decorator or a
// computed key of another one runs with that one's definition, so it belongs
// to none, and neither does one inside a callable that names no function.
// steps goes on counting the nodes visited.
func (f *FunctionSource) functionAround(n *sitter.Node, steps int) (fn *sitter.Node, name string, ok bool, total int) {
	var decorators []*sitter.Node
	bound := steps + enclosingStepLimit
	for p := n.Parent(); p != nil && steps < bound; p = p.Parent() {
		steps++
		if f.Decorator != nil && f.Decorator(p) {
			decorators = append(decorators, p)
		}
		c, callable := f.Label(p)
		if !callable {
			continue
		}
		if !ownCode(p, c, n.StartByte(), n.EndByte(), decorators) {
			return nil, "", false, steps
		}
		name, ok, steps = callableName(p, c, f.Label, f.Decorator, steps)
		return p, name, ok, steps
	}
	return nil, "", false, steps
}

// returnsBound reports whether the callable fn returns the callable n that it
// binds to a plain name, as def limiter(): def check(): …; return check does.
// Three facts prove it together, and no list of the forms that can bind a name
// again is kept:
//
//   - n's own syntax binds the name (Callable.Bound);
//   - the binding is a statement of fn's body: the definition, or the smallest
//     node that holds it and the name, stands directly in the body, or directly
//     in a statement there whose kind the grammar lists as nothing but a binding
//     (ReturnGrammar.Binding). So it is in no block, branch, loop or other scope,
//     and it has run when a later statement of the body runs;
//   - the text of the name stands on exactly two tokens of fn, of whatever kind:
//     the bound one and, after it, the operand of a return statement that
//     stands directly in fn's body too, so that it is fn that returns.
//
// Anything else, and a function past the step bound, proves nothing: a missing
// route is no failure, a wrong one is. With only, the return statement gives the name and
// no choice between values (returnedBy). steps goes on counting the nodes visited.
func (f *FunctionSource) returnsBound(fn, n *sitter.Node, steps int, only bool) (bool, int) {
	c, _ := f.Label(n)
	factory, _ := f.Label(fn)
	if c.Bound == nil || factory.Body == nil {
		return false, steps
	}
	bound := n
	for bound != nil && (c.Bound.StartByte() < bound.StartByte() || bound.EndByte() < c.Bound.EndByte()) {
		bound = bound.Parent()
	}
	if bound == nil {
		return false, steps
	}
	if p := bound.Parent(); p != nil && f.Returns.Binding[p.Kind()] {
		bound = p
	}
	if !SameNode(bound.Parent(), factory.Body) {
		return false, steps
	}
	// The name's own token: PHP writes a variable as $ and a name.
	token := c.Bound
	for token.ChildCount() > 0 {
		token = token.Child(token.ChildCount() - 1)
	}
	name := string(f.Source[token.StartByte():token.EndByte()])
	limit, tokens := steps+enclosingStepLimit, 0
	// The last token must be the returned one, so the binding is the first.
	var last *sitter.Node
	var walk func(n *sitter.Node) bool
	walk = func(n *sitter.Node) bool {
		if steps++; steps >= limit {
			return false
		}
		if n.ChildCount() == 0 && string(f.Source[n.StartByte():n.EndByte()]) == name {
			tokens++
			last = n
		}
		for i := uint(0); i < n.ChildCount() && tokens <= 2; i++ {
			if !walk(n.Child(i)) {
				return false
			}
		}
		return true
	}
	if !walk(fn) || tokens != 2 {
		return false, steps
	}
	if last.Kind() != f.Returns.Name {
		last = last.Parent()
	}
	if last.Kind() != f.Returns.Name || !returnedBy(last, f.Returns, only) {
		return false, steps
	}
	for last.Kind() != f.Returns.Return {
		if last = last.Parent(); last == nil {
			return false, steps
		}
	}
	return SameNode(last.Parent(), factory.Body), steps
}

// outer is what the row of the callable n says of the function around it: a
// callable without a name names the callable directly around it, and says when
// that one returns it; a callable with a name is a function of its own and
// names the one around it only when that one returns it; a method names none.
func (f *FunctionSource) outer(n *sitter.Node, steps int) (fn *sitter.Node, name string, returned bool, total int) {
	c, _ := f.Label(n)
	if c.Method || c.Label != "" && f.Returns == nil {
		return nil, "", false, steps
	}
	fn, name, ok, steps := f.functionAround(n, steps)
	if !ok {
		return nil, "", false, steps
	}
	returned = c.Returned
	if c.Label != "" {
		if returned = Returned(n, f.Returns); !returned {
			returned, steps = f.returnsBound(fn, n, steps, false)
		}
		if !returned {
			return nil, "", false, steps
		}
	}
	return fn, name, returned, steps
}

// callableAt returns the callable that starts at the byte start and holds the
// range start..end: the function of an entry, whose location is the callable
// or its signature.
func (f *FunctionSource) callableAt(start, end uint) (*sitter.Node, bool) {
	n := f.Root.NamedDescendantForByteRange(start, end)
	for ; n != nil && n.StartByte() == start; n = n.Parent() {
		if _, callable := f.Label(n); callable {
			return n, true
		}
	}
	return nil, false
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
// whose byte offsets are the file's, the file's bytes and their SHA-256, and the
// adapter's callables, decorators and return grammar for it. Without a return
// grammar no callable with a name is read as returned.
type FunctionSource struct {
	Root      *sitter.Node
	Source    []byte
	SHA256    string
	Label     CallableLabel
	Decorator Decorator
	Returns   *ReturnGrammar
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
// has the label of its file and line (analysis.UnnamedFunctionLabel). A row
// that names the function around it (FunctionSource.outer) brings that
// function's row too, step by step outward. The function of an entry of the
// kind function that reaches a use gets its row when it names one around it:
// a reader then knows the block that a callback without an operation of its own
// belongs to. source returns the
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
	parsed := func(file, sha string, end int) *FunctionSource {
		f, known := files[file]
		if !known {
			if src, ok := source(file); ok && src.Root != nil {
				f = &src
			}
			files[file] = f
		}
		if f == nil || f.SHA256 != sha || end > int(f.Root.EndByte()) {
			return nil
		}
		return f
	}
	answers := map[sink]string{}
	added := map[string]bool{}
	var rows []analysis.EnclosingFunction
	// add adds the row of n and the rows of the functions around it that it names.
	add := func(file string, f *FunctionSource, n *sitter.Node, name string) string {
		first := ""
		for n != nil {
			at := Span(file, n)
			id := analysis.FunctionID(file, f.SHA256, at.StartByte, at.EndByte)
			if first == "" {
				first = id
			} else {
				rows[len(rows)-1].ParentID = id
			}
			if added[id] {
				break
			}
			added[id] = true
			if name == "" {
				name = analysis.UnnamedFunctionLabel(at)
			}
			row := analysis.EnclosingFunction{ID: id, Name: name, Span: at, SHA256: f.SHA256}
			n, name, row.Returned, counts.Nodes = f.outer(n, counts.Nodes)
			rows = append(rows, row)
		}
		return first
	}
	entries := map[string]*analysis.EntryPoint{}
	for i := range out.Entries {
		if e := &out.Entries[i]; e.Kind == analysis.FunctionEntryKind {
			entries[e.ID] = e
		}
	}
	for i := from; i < len(out.Uses); i++ {
		u := &out.Uses[i]
		if e := entries[u.EntryID]; e != nil {
			delete(entries, u.EntryID)
			at := e.Location.Span
			if f := parsed(at.File, e.Location.SHA256, at.EndByte); f != nil && at.StartByte >= 0 && at.EndByte > at.StartByte {
				if n, ok := f.callableAt(uint(at.StartByte), uint(at.EndByte)); ok {
					c, _ := f.Label(n)
					name, ok, steps := callableName(n, c, f.Label, f.Decorator, counts.Nodes)
					counts.Nodes = steps
					if ok {
						var fn *sitter.Node
						if fn, _, _, counts.Nodes = f.outer(n, counts.Nodes); fn != nil {
							add(at.File, f, n, name)
						}
					}
				}
			}
		}
		s := u.Sink.Span
		if u.FunctionID != "" || s.StartByte < 0 || s.EndByte <= s.StartByte {
			continue
		}
		key := sink{s.File, u.Sink.SHA256, s.StartByte, s.EndByte}
		id, seen := answers[key]
		if seen {
			counts.Reused++
		} else {
			if f := parsed(s.File, u.Sink.SHA256, s.EndByte); f != nil {
				counts.Lookups++
				n, name, ok, steps := EnclosingCallable(f.Root, uint(s.StartByte), uint(s.EndByte), f.Label, f.Decorator)
				counts.Nodes += steps
				if ok {
					id = add(s.File, f, n, name)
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
