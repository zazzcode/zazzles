package langjava

import (
	"bytes"
	"fmt"
	"maps"
	"runtime"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// A valueWalk follows the inputs of one handler through its body and the
// methods of its class. It runs after every pass of the straight-line walk, on
// the work that they left, so it only adds to what they recorded.
type valueWalk struct {
	src     *source
	out     *analysis.AnalysisReport
	ctx     *analysis.InvocationContext
	handler *method
	written *written
	// Statements of this handler that were not read. They can hide a check or a
	// change of any value.
	unread []analysis.Gap
	// The reads from the request object, by position.
	reads map[uint]*analysis.Evidence
	// Java reads another text than the grammar, so a comment can hide an assignment:
	// Java replaces a Unicode escape before it reads anything else, and it ends a line
	// at a carriage return without a line feed. No value is fixed then.
	otherText bool
}

// written keeps one record for a call and one gap of a kind for a place, also
// when both walks, two callers or two ways through a finally block reach it.
type written struct {
	uses map[string]bool
	gaps map[gapPlace]bool
}

type gapPlace struct {
	kind string
	at   analysis.Span
}

// A flow is the state on one way through a method.
type flow struct {
	*valueWalk
	method *method
	path   []visit
	// Gaps of the calls on the path.
	limits []analysis.Gap
	// Every parameter and local in scope. Another name is a field or a type.
	env    map[string]*value
	locals []local
	ended  bool
	exits  []*exit
	loops  []*openLoop
	// For each open try, every value that a name had since its start: a catch
	// or finally block can begin after any statement.
	tries []map[string]*value
	// What the method or lambda gives back. Nil in the handler.
	returns *[]value
}

type visit struct {
	call   *sitter.Node
	method *method
}

type exitKind uint8

const (
	loopExit   exitKind = iota
	switchExit          // Of a statement. A yield passes through it.
	valueExit           // Of a switch that gives a value.
	labelExit
)

// An exit collects the ways that leave a statement before its end.
type exit struct {
	kind              exitKind
	breaks, continues []*flow
	yields            []yielded
}

// The value counts only while its way out is open. A finally block can end it.
type yielded struct {
	value value
	way   *flow
}

type valueHandler struct {
	method *method
	ctx    *analysis.InvocationContext
}

// A test sets it to make the walk fail at a statement.
var valueStatementHook func(*source, *sitter.Node)

func (s *source) followValues(out *analysis.AnalysisReport, handlers []valueHandler, uses []analysis.CandidateUse, gaps []analysis.Gap) {
	if len(handlers) == 0 {
		return
	}
	before := &written{uses: map[string]bool{}, gaps: map[gapPlace]bool{}}
	for i := range uses {
		before.uses[uses[i].ID] = true
	}
	for _, g := range gaps {
		before.gaps[gapPlace{g.Kind, g.At}] = true
	}
	otherText := bytes.Contains(s.raw, []byte(`\u`)) || bytes.Count(s.raw, []byte("\r")) > bytes.Count(s.raw, []byte("\r\n"))
	for _, h := range handlers {
		if s.remaining < 0 {
			return
		}
		s.followHandler(&valueWalk{src: s, out: out, ctx: h.ctx, handler: h.method, written: before, reads: map[uint]*analysis.Evidence{}, otherText: otherText})
	}
}

// A failure leaves a gap on the file instead of ending the scan. What the walk
// had added for the handler is taken back: a record can lack its last limits.
func (s *source) followHandler(w *valueWalk) {
	uses, gaps := len(w.out.Uses), len(w.out.Gaps)
	defer func() {
		cause := recover()
		if cause == nil {
			return
		}
		for _, g := range w.out.Gaps[gaps:] {
			delete(w.written.gaps, gapPlace{g.Kind, g.At})
		}
		w.out.Uses, w.out.Gaps = w.out.Uses[:uses], w.out.Gaps[:gaps]
		kind := fmt.Sprintf("%T", cause)
		if err, ok := cause.(runtime.Error); ok {
			kind = err.Error()
		}
		w.write(analysis.Gap{Kind: "java_value_walk_failed", Detail: "Following a request value through a Java handler of this file stopped: " + kind, At: s.file.Span})
	}()
	f := &flow{valueWalk: w, method: w.handler, env: map[string]*value{}}
	for _, p := range codeChildren(w.handler.node.ChildByFieldName("parameters")) {
		_, name := parameterParts(s, p)
		f.env[name] = &value{}
	}
	for i := range w.ctx.Inputs {
		in := &w.ctx.Inputs[i]
		if in.Role == "http.request" {
			f.env[in.Parameter] = &value{request: true}
			continue
		}
		f.env[in.Parameter] = &value{inputs: []heldInput{{source: &in.Origin.Evidence[0]}}}
	}
	f.scope(w.handler.body)
}

func (w *valueWalk) spend(n int) bool {
	w.src.remaining -= n
	return w.src.remaining >= 0
}

func (w *valueWalk) gap(kind string, at *sitter.Node, detail string) analysis.Gap {
	g := w.place(kind, at, detail)
	w.write(g)
	return g
}

func (w *valueWalk) place(kind string, at *sitter.Node, detail string) analysis.Gap {
	return analysis.Gap{Kind: kind, Detail: detail, At: parse.Span(w.src.file.Span.File, at)}
}

func (w *valueWalk) write(g analysis.Gap) {
	if place := (gapPlace{g.Kind, g.At}); !w.written.gaps[place] {
		w.written.gaps[place] = true
		w.out.Gaps = append(w.out.Gaps, g)
	}
}

func (f *flow) clone() *flow {
	f.spend(len(f.env))
	c := *f
	c.env = maps.Clone(f.env)
	c.locals = slices.Clip(f.locals)
	return &c
}

// merge continues with every branch that did not end. The names are those that
// are in scope before the branches and in each of them.
func (f *flow) merge(at *sitter.Node, branches ...*flow) {
	branches = slices.DeleteFunc(branches, func(b *flow) bool { return b.ended })
	if len(branches) == 0 {
		f.ended = true
		return
	}
	f.spend(len(f.env) * len(branches))
	env := make(map[string]*value, len(f.env))
	for name := range f.env {
		held := branches[0].env[name]
		for _, b := range branches[1:] {
			held = f.either(at, held, b.env[name])
		}
		if held != nil {
			env[name] = held
		}
	}
	f.env, f.ended = env, false
}

func (w *valueWalk) either(at *sitter.Node, a, b *value) *value {
	if a == b || a == nil {
		return a
	}
	if b == nil {
		return nil
	}
	v := w.join(at, *a, *b)
	return &v
}

// A name that is not in scope is a field, which holds no input.
func (f *flow) assign(at *sitter.Node, name string, v value) {
	if f.env[name] == nil {
		return
	}
	f.env[name] = &v
	for _, l := range f.loops {
		l.assigned(name, v)
	}
	for _, held := range f.tries {
		if old := held[name]; old != nil {
			held[name] = f.either(at, old, &v)
		}
	}
}

func (f *flow) statement(n *sitter.Node) {
	if n == nil || f.ended || !f.spend(1) {
		return
	}
	if valueStatementHook != nil {
		valueStatementHook(f.src, n)
	}
	switch n.Kind() {
	case ";": // An empty statement.
	case "block":
		f.scope(codeChildren(n)...)
	case "expression_statement":
		for _, child := range codeChildren(n) {
			if child.Kind() == "switch_expression" {
				f.choose(child, switchExit, true)
			} else {
				f.discard(child)
			}
		}
	case "local_variable_declaration":
		for _, child := range codeChildren(n) {
			if child.Kind() == "variable_declarator" {
				v := f.step(f.eval(child.ChildByFieldName("value")), "assignment", child)
				v.fixed = f.fixedAt(child)
				f.declare(child.ChildByFieldName("name"), v)
			}
		}
	case "return_statement":
		var given value
		for _, child := range codeChildren(n) {
			given = f.step(f.eval(child), "return_value", child)
		}
		if f.returns != nil && !f.ended {
			*f.returns = append(*f.returns, given)
		}
		f.ended = true
	case "throw_statement":
		for _, child := range codeChildren(n) {
			f.discard(child)
		}
		f.ended = true
	case "if_statement":
		f.branch(n)
	case "switch_expression":
		f.choose(n, switchExit, true)
	case "try_statement", "try_with_resources_statement":
		f.try(n)
	case "for_statement", "enhanced_for_statement", "while_statement", "do_statement":
		f.loop(n)
	case "break_statement", "continue_statement", "yield_statement":
		f.exit(n)
	default:
		f.unreadStatement(n)
	}
}

func (f *flow) branch(n *sitter.Node) {
	body, other := n.ChildByFieldName("consequence"), n.ChildByFieldName("alternative")
	yes, no := f.condition(n.ChildByFieldName("condition"))
	yes.scope(body)
	if other == nil && f.matched(no) && !f.completes(body) {
		// What follows runs only when the condition is false.
		f.env, f.locals, f.ended = no.env, no.locals, no.ended
		return
	}
	no.scope(other)
	f.merge(n, yes, no)
}

func (f *flow) unreadStatement(n *sitter.Node) {
	gap := f.gap("java_statement_unread", n, "Java "+strings.ReplaceAll(n.Kind(), "_", " ")+" is not read. Its expressions are.")
	if !slices.Contains(f.unread, gap) {
		f.unread = append(f.unread, gap)
	}
	if strings.HasSuffix(n.Kind(), "_declaration") {
		return // The members of a local class do not run here.
	}
	children := codeChildren(n)
	if n.Kind() == "assert_statement" {
		// It runs only when the program is started so. A false test evaluates the message.
		off := *f
		yes, no := f.clone().answers(children[0], storedAnswer)
		for _, message := range children[1:] {
			no.discard(message)
		}
		f.merge(n, &off, yes, no)
		return
	}
	leave := &exit{kind: labelExit}
	inner := f.clone()
	inner.exits = append(slices.Clip(f.exits), leave)
	if n.Kind() == "labeled_statement" {
		inner.scope(children[1:]...)
		children = nil
	}
	for _, child := range children {
		if child.Kind() == "block" {
			inner.scope(child)
		} else {
			inner.eval(child)
		}
	}
	f.merge(n, append(leave.breaks, inner)...)
}

// exit ends a way and hands its state to the statement that it leaves. With a
// label the target is not looked up, so every open statement gets the state.
func (f *flow) exit(n *sitter.Node) {
	children := codeChildren(n)
	var given value
	if n.Kind() == "yield_statement" && len(children) == 1 {
		given, children = f.eval(children[0]), nil
	}
	state := *f
	f.ended = true
	for _, e := range slices.Backward(f.exits) {
		switch {
		case n.Kind() == "yield_statement":
			if e.kind != valueExit {
				continue
			}
			e.breaks, e.yields = append(e.breaks, &state), append(e.yields, yielded{given, &state})
		case n.Kind() == "continue_statement":
			if e.kind != loopExit {
				continue
			}
			e.continues = append(e.continues, &state)
		case e.kind == labelExit && len(children) == 0:
			continue
		default:
			e.breaks = append(e.breaks, &state)
		}
		if len(children) == 0 {
			return
		}
	}
}

func (f *flow) try(n *sitter.Node) {
	f.spend(len(f.env))
	before := f.leaving()
	seen := maps.Clone(f.env)
	body := f.clone()
	body.tries = append(slices.Clip(f.tries), seen)
	for _, r := range codeChildren(n.ChildByFieldName("resources")) {
		opened := r.ChildByFieldName("value")
		if opened == nil {
			continue // An existing name. Nothing is evaluated.
		}
		body.declare(r.ChildByFieldName("name"), body.step(body.eval(opened), "assignment", r))
	}
	body.scope(n.ChildByFieldName("body"))
	branches := []*flow{body}
	caught := maps.Clone(seen)
	var final *sitter.Node
	for _, clause := range codeChildren(n) {
		switch clause.Kind() {
		case "catch_clause":
			b := f.clone()
			b.env, b.tries = maps.Clone(caught), body.tries
			for _, p := range codeChildren(clause) {
				if p.Kind() == "catch_formal_parameter" {
					b.declare(p.ChildByFieldName("name"), value{})
				}
			}
			b.scope(clause.ChildByFieldName("body"))
			branches = append(branches, b)
		case "finally_clause":
			final = clause
		}
	}
	if final == nil {
		f.merge(n, branches...)
		return
	}
	// The block runs on every way out. Walk it first for all of them together,
	// also after an exception, so that its records hold every value. Then each
	// way goes on with the state after it, or ends with it.
	ways, returned := f.waysSince(before), f.leaving().returns
	always := f.clone()
	always.env = seen
	f.merge(n, branches...)
	for _, block := range codeChildren(final) {
		always.scope(block)
		if always.ended && f.returns != nil {
			*f.returns = slices.Delete(*f.returns, before.returns, returned)
		}
		for _, way := range ways {
			after := f.clone()
			after.ended = way.ended
			for name := range after.env {
				after.env[name] = way.env[name]
			}
			after.scope(block)
			way.env, way.ended = after.env, after.ended
		}
		f.scope(block)
	}
}

// leaving counts what the open statements and the method have been given.
type leaving struct {
	exits   []exit
	returns int
}

func (f *flow) leaving() leaving {
	var l leaving
	for _, e := range f.exits {
		l.exits = append(l.exits, *e)
	}
	if f.returns != nil {
		l.returns = len(*f.returns)
	}
	return l
}

// waysSince lists the states that left through an open statement. One that has
// a label can be with several statements.
func (f *flow) waysSince(before leaving) (ways []*flow) {
	for i, e := range f.exits {
		for _, way := range slices.Concat(e.breaks[len(before.exits[i].breaks):], e.continues[len(before.exits[i].continues):]) {
			if !slices.Contains(ways, way) {
				ways = append(ways, way)
			}
		}
	}
	return ways
}
