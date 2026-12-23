package parse

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// This file decides, while the syntax trees are open, which function runs for a request by a
// registration row (contract 06 section 4, "Which function runs"; the table is in contract 07
// section 4). The answer is saved on the row as runs, and no reader decides it again. It is
// read from the language alone: what a function returns, and that Python puts the result of a
// mark in the place of the function below it. What the code does not prove gives no answer: a
// missing route is no failure, a wrong one is.
//
// The two questions err in opposite directions. "This function returns that one"
// (returnsOnly) gives an entry to a function, so it is strict. "This function returns none of
// its own" (returnsOwn) keeps an entry at the function handed over, so it is loose in finding
// one.

// runsReader answers for the rows of one collection.
type runsReader struct {
	source func(file string) (FunctionSource, bool)
	upward bool // RegistrationFacts.MarksWrapUpward
	uses   *ValueUses
	files  map[string]*FunctionSource
	bodies map[analysis.Span]*functionBody
	// marked are the definitions that each mark line stands on, and marks, by the definition
	// that they stand on, the uses that are a mark by its own name.
	marked map[analysis.Span][]*ValueUse
	marks  map[analysis.Span][]*ValueUse
}

func newRunsReader(uses *ValueUses, facts RegistrationFacts) *runsReader {
	x := &runsReader{source: facts.Source, upward: facts.MarksWrapUpward, uses: uses, files: map[string]*FunctionSource{}, bodies: map[analysis.Span]*functionBody{}}
	if x.upward && uses != nil {
		x.readMarks()
	}
	return x
}

// of gives the function that the line of u proves to run for a request, or nil.
func (x *runsReader) of(u ValueUse) *analysis.Span {
	fn := x.function(u.Definition, u.DefinitionKind)
	if fn == nil || u.MarkUnclear || x.dropped(u) {
		return nil
	}
	if u.MarkSelf {
		return x.span(u.Definition.File, x.ofMark(u, fn))
	}
	if u.ResultHanded {
		if fn.async && !x.awaited(u) {
			return nil // the line hands over a promise, not the function
		}
		if fn = x.returned(u.Definition.File, fn); fn == nil {
			return nil
		}
	}
	if fn.returnsOwn() {
		return nil // the receiver may call it once, to get the function that then runs
	}
	return x.span(u.Definition.File, fn)
}

// ofMark gives the function that takes the place of the function below the mark u: what the
// mark returns, or, for a mark that is a call, what the result of the call returns. A language
// whose marks do not work so (RegistrationFacts.MarksWrapUpward) proves nothing, and neither
// does a mark on a class.
func (x *runsReader) ofMark(u ValueUse, fn *functionBody) *functionBody {
	on := x.marked[u.Line] // none in a language whose marks work otherwise
	if len(on) == 0 || slices.ContainsFunc(on, func(m *ValueUse) bool { return m.DefinitionKind == ValueClass }) {
		return nil
	}
	if fn = x.markFunction(u, fn); fn == nil || fn.async {
		return nil
	}
	return x.returned(u.Definition.File, fn)
}

// dropped reports a mark of the project that is not proved to pass on what u hands over: one
// that stands on the definition of u or, when u stands in a mark, one above this mark on the
// same function. Then nothing proves that the function of u runs for a request.
func (x *runsReader) dropped(u ValueUse) bool {
	if slices.ContainsFunc(x.marks[u.Definition], func(m *ValueUse) bool { return !x.passesOn(*m) }) {
		return true
	}
	for _, on := range x.marked[u.Line] {
		if slices.ContainsFunc(x.marks[on.Definition], func(m *ValueUse) bool { return m.Line.EndByte <= u.Line.StartByte && !x.passesOn(*m) }) {
			return true
		}
	}
	return false
}

// markFunction gives the function that gets the function below the mark: the mark's own, or
// the one that its call returns.
func (x *runsReader) markFunction(u ValueUse, fn *functionBody) *functionBody {
	if !u.ResultHanded || fn == nil {
		return fn
	}
	if fn.async {
		return nil
	}
	return x.returned(u.Definition.File, fn)
}

// passesOn reports a mark of the project whose result uses the function below it, its first
// parameter: each value that the mark returns is that parameter, or a function written in the
// mark that uses it (functionBody.names), by itself or in a call. That a use is a call that
// every request makes is not proved (a limit of the contract).
func (x *runsReader) passesOn(u ValueUse) bool {
	fn := x.markFunction(u, x.function(u.Definition, u.DefinitionKind))
	if fn == nil || u.MarkUnclear || fn.generator || len(fn.values) == 0 {
		return false
	}
	name := fn.firstParameter()
	if name == "" {
		return false
	}
	if only := fn.returnsOnly(); only != nil {
		return fn.f.body(only).names(name)
	}
	return !slices.ContainsFunc(fn.values, func(v *sitter.Node) bool { return !fn.givesOn(v, name) })
}

// givesOn reports a returned value of a mark that is the parameter name, a function written in
// the mark that uses it, or a call that gets such functions only. Any other value, such as a
// list or a choice, is not proved to be something that uses it.
func (b *functionBody) givesOn(v *sitter.Node, name string) bool {
	if _, callable := b.f.Label(v); callable {
		return b.f.body(v).names(name)
	}
	words, _ := b.f.valueTokens(v)
	call, found := v.ChildByFieldName("arguments") != nil, false
	if !call && v.ChildCount() > 0 {
		return false
	}
	if !call && slices.Contains(words, name) {
		return true
	}
	for _, w := range words {
		for _, n := range b.inner {
			if c, _ := b.f.Label(n); c.Bound != nil && b.f.lastToken(c.Bound) == w {
				if !b.f.body(n).names(name) {
					return false
				}
				found = true
			}
		}
	}
	return found
}

// names reports that the own code of b uses name, a name of the function around b, in a call:
// it calls name or hands it over, and reads no member of it. A function written in b counts
// when b uses it so. A b that returns one of its own is not proved to use name itself.
func (b *functionBody) names(name string) bool {
	if b == nil || b.returnsOwn() || b.c.Parameters != nil && slices.Contains(b.f.tokens(b.c.Parameters), name) {
		return false
	}
	own := map[string]bool{}
	var walk func(n *sitter.Node, call bool)
	walk = func(n *sitter.Node, call bool) {
		if _, callable := b.f.Label(n); callable {
			return
		}
		if d := n.ChildByFieldName("definition"); d != nil {
			walk(d, false) // the marks on a function are none of its uses
			return
		}
		call = call || n.ChildByFieldName("arguments") != nil
		if call && n.ChildCount() == 0 {
			if p := n.Parent(); p == nil || !SameNode(n, p.ChildByFieldName("object")) && !SameNode(n, p.ChildByFieldName("name")) {
				own[b.f.word(n)] = true
			}
		}
		for i := uint(0); i < n.ChildCount(); i++ {
			walk(n.Child(i), call)
		}
	}
	walk(b.c.Body, false)
	return own[name] || slices.ContainsFunc(b.inner, func(n *sitter.Node) bool {
		c, _ := b.f.Label(n)
		return (c.Bound == nil || own[b.f.lastToken(c.Bound)]) && b.f.body(n).names(name)
	})
}

// readMarks reads the marks of the collection by the line and the definition they stand on.
func (x *runsReader) readMarks() {
	x.marked, x.marks = map[analysis.Span][]*ValueUse{}, map[analysis.Span][]*ValueUse{}
	for i := range x.uses.Uses {
		if u := &x.uses.Uses[i]; u.Site == SiteMark {
			x.marked[u.Line] = append(x.marked[u.Line], u)
		}
	}
	for i := range x.uses.Uses {
		if u := &x.uses.Uses[i]; u.Site != SiteMark && (u.MarkSelf || u.MarkUnclear) {
			for _, on := range x.marked[u.Line] {
				x.marks[on.Definition] = append(x.marks[on.Definition], u)
			}
		}
	}
}

// awaited reports that the line hands over what the call of u resolves to: await make().
func (x *runsReader) awaited(u ValueUse) bool {
	f := x.file(u.Value.File)
	if f == nil || f.Returns == nil {
		return false
	}
	n := nodeSpanning(f.Root, u.Value)
	return n != nil && n.Parent() != nil && n.Parent().Kind() == f.Returns.Await
}

func (x *runsReader) file(name string) *FunctionSource {
	f, known := x.files[name]
	if !known {
		if x.source != nil {
			if src, ok := x.source(name); ok && src.Root != nil && src.Returns != nil {
				f = &src
			}
		}
		x.files[name] = f
	}
	return f
}

// function gives the body of a definition, or nil for a class and for a file that the
// language did not parse.
func (x *runsReader) function(at analysis.Span, kind string) *functionBody {
	if kind == ValueClass {
		return nil
	}
	f := x.file(at.File)
	if f == nil {
		return nil
	}
	return x.body(at, f, nodeSpanning(f.Root, at))
}

func (x *runsReader) body(at analysis.Span, f *FunctionSource, n *sitter.Node) *functionBody {
	b, known := x.bodies[at]
	if !known {
		b = f.body(n)
		x.bodies[at] = b
	}
	return b
}

// returned gives the one function that fn returns, or nil.
func (x *runsReader) returned(file string, fn *functionBody) *functionBody {
	n := fn.returnsOnly()
	if n == nil {
		return nil
	}
	return x.body(Span(file, n), fn.f, n)
}

func (x *runsReader) span(file string, fn *functionBody) *analysis.Span {
	if fn == nil {
		return nil
	}
	at := Span(file, fn.node)
	return &at
}

// nodeSpanning returns the outermost node that spans exactly at, or nil.
func nodeSpanning(root *sitter.Node, at analysis.Span) *sitter.Node {
	if root == nil || at.EndByte > int(root.EndByte()) || at.StartByte < 0 || at.EndByte <= at.StartByte {
		return nil
	}
	n := root.NamedDescendantForByteRange(uint(at.StartByte), uint(at.EndByte))
	for n != nil && (int(n.StartByte()) != at.StartByte || int(n.EndByte()) != at.EndByte) {
		if int(n.StartByte()) < at.StartByte || int(n.EndByte()) > at.EndByte {
			return nil
		}
		n = n.Parent()
	}
	return n
}

// functionBody is what a function's own code says of what it returns: the code of its body
// without that of the functions written in it.
type functionBody struct {
	f    *FunctionSource
	node *sitter.Node
	c    Callable
	// values are the expressions that it returns: the operands of its return statements, or
	// its expression body. yields are the expressions that it yields.
	values, yields []*sitter.Node
	// inner are the functions written directly in it, and bindings the nodes of its own code
	// that bind a value to a name, also a function or a class with a name.
	inner, bindings  []*sitter.Node
	async, generator bool
}

// body reads the callable that n is; nil when it is none, or has a syntax error.
func (f *FunctionSource) body(n *sitter.Node) *functionBody {
	if n == nil || f.Returns == nil || n.HasError() {
		return nil
	}
	c, callable := f.Label(n)
	if !callable || c.Body == nil {
		return nil
	}
	b := &functionBody{f: f, node: n, c: c}
	for i := uint(0); i < n.ChildCount(); i++ {
		switch n.Child(i).Kind() {
		case "async":
			b.async = true
		case "*":
			b.generator = true
		}
	}
	if f.Returns.Body[n.Kind()] && c.Body.Kind() != f.Returns.Block {
		b.values = append(b.values, c.Body)
	}
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if _, callable := f.Label(n); callable {
			b.inner = append(b.inner, n)
			return
		}
		switch n.Kind() {
		case f.Returns.Return:
			if v := firstOperand(n); v != nil {
				b.values = append(b.values, v)
			}
		case f.Returns.Yield:
			b.generator = true
			if v := firstOperand(n); v != nil {
				b.yields = append(b.yields, v)
			}
		}
		if n.ChildByFieldName("name") != nil || n.ChildByFieldName("left") != nil {
			b.bindings = append(b.bindings, n)
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(c.Body)
	return b
}

func firstOperand(n *sitter.Node) *sitter.Node {
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if c := n.NamedChild(i); !c.IsExtra() {
			return c
		}
	}
	return nil
}

// returnsOnly gives the one function written in b that a call of b gives: b returns one
// value, by one return statement or its expression body, and that value is the function, by
// itself or by the name that b binds it to (returnsBound). A return without a value gives no
// function at all, so it is no second answer. nil when that is not proved: a second return
// with a value, a choice between values, a generator.
func (b *functionBody) returnsOnly() *sitter.Node {
	if len(b.values) != 1 || b.generator {
		return nil
	}
	for _, n := range b.inner {
		if c, _ := b.f.Label(n); c.Method {
			continue
		}
		if returnedBy(n, b.f.Returns, true) {
			return n
		}
		if bound, _ := b.f.returnsBound(b.node, n, 0, true); bound {
			return n
		}
	}
	return nil
}

// returnsOwn reports that b can return a function written in it: an expression that it
// returns or yields holds one, or names one, or names what such a one was bound to, step by
// step. A call gives what it gives, which is not read: a function written in its arguments is
// no sign, as in return rows.then(() => next()), and neither is one of b that is only called,
// as in return check(req).
func (b *functionBody) returnsOwn() bool {
	if len(b.inner) == 0 {
		return false
	}
	// names name a function of b, wherever they stand; holders hold one, as an object with
	// a function on it does, and count only when they are the whole value.
	names, holders := map[string]bool{}, map[string]bool{}
	for _, n := range b.inner {
		if c, _ := b.f.Label(n); c.Bound != nil {
			names[b.f.lastToken(c.Bound)] = true
		}
	}
	gives := func(n *sitter.Node) bool {
		tokens, holds := b.f.valueTokens(n)
		return holds || slices.ContainsFunc(tokens, func(t string) bool { return names[t] }) || len(tokens) == 1 && holders[tokens[0]]
	}
	for grown := true; grown; {
		grown = false
		for _, n := range b.bindings {
			target, value := n.ChildByFieldName("left"), n.ChildByFieldName("right")
			if target == nil {
				target, value = n.ChildByFieldName("name"), n.ChildByFieldName("value")
			}
			if target == nil || names[b.f.lastToken(target)] {
				continue
			}
			if value != nil && !gives(value) {
				continue
			}
			if _, methods := b.f.valueTokens(n); value == nil && !methods {
				continue // no class with a method in it
			}
			grown = true
			names[b.f.lastToken(target)] = true
			for _, t := range b.f.tokens(target) {
				holders[t] = true
			}
		}
	}
	return slices.ContainsFunc(b.values, gives) || slices.ContainsFunc(b.yields, gives)
}

// firstParameter is the name of the first parameter, or "".
func (b *functionBody) firstParameter() string {
	name := ""
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if name == "" && n.Kind() == b.f.Returns.Name {
			name = b.f.lastToken(n)
		}
		for i := uint(0); i < n.NamedChildCount() && name == ""; i++ {
			walk(n.NamedChild(i))
		}
	}
	if b.c.Parameters != nil {
		walk(b.c.Parameters)
	}
	return name
}

// valueTokens gives the words of an expression without those of the functions written in it
// and without the plain name that a call calls, and whether it holds such a function outside
// a call.
func (f *FunctionSource) valueTokens(n *sitter.Node) (tokens []string, holds bool) {
	var walk func(n *sitter.Node, called bool)
	walk = func(n *sitter.Node, called bool) {
		if _, callable := f.Label(n); callable {
			holds = holds || !called
			return
		}
		if n.ChildCount() == 0 {
			if t := f.word(n); t != "" {
				tokens = append(tokens, t)
			}
		}
		call := n.ChildByFieldName("arguments") != nil
		if fn := n.ChildByFieldName("function"); call && fn != nil && fn.Kind() == n.Kind() {
			// wraps(view)(inner): the result of a call gets it, as a mark does.
			called, call = false, false
		}
		for i := uint(0); i < n.ChildCount(); i++ {
			c := n.Child(i)
			if call && len(f.tokens(c)) == 1 && SameNode(c, n.ChildByFieldName("function")) {
				continue
			}
			walk(c, called || call)
		}
	}
	walk(n, false)
	return tokens, holds
}

// tokens gives the words of a node, those of the functions in it included.
func (f *FunctionSource) tokens(n *sitter.Node) []string {
	var out []string
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if n.ChildCount() == 0 {
			if t := f.word(n); t != "" {
				out = append(out, t)
			}
		}
		for i := uint(0); i < n.ChildCount(); i++ {
			walk(n.Child(i))
		}
	}
	walk(n)
	return out
}

// lastToken is the last word of a name: x in this.x and in $x.
func (f *FunctionSource) lastToken(n *sitter.Node) string {
	if t := f.tokens(n); len(t) > 0 {
		return t[len(t)-1]
	}
	return ""
}

// word is the text of a leaf that is named by the grammar, and "" for punctuation, a keyword
// and a comment.
func (f *FunctionSource) word(n *sitter.Node) string {
	if !n.IsNamed() || n.IsExtra() {
		return ""
	}
	return string(f.Source[n.StartByte():n.EndByte()])
}
