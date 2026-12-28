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
	// The file has a Unicode escape. Java replaces it before it reads anything else,
	// so one in a comment can hide an assignment. No value is fixed then.
	escapes bool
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
	// Of this walk of the method. Every state of it shares one.
	account *account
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
	escapes := bytes.Contains(s.raw, []byte(`\u`))
	for _, h := range handlers {
		if s.remaining < 0 {
			return
		}
		s.followHandler(&valueWalk{src: s, out: out, ctx: h.ctx, handler: h.method, written: before, reads: map[uint]*analysis.Evidence{}, escapes: escapes})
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
	f := &flow{valueWalk: w, method: w.handler, account: newAccount(w.handler), env: map[string]*value{}}
	for _, p := range codeChildren(w.handler.node.ChildByFieldName("parameters")) {
		_, name := parameterParts(s, p)
		f.env[name] = &value{fixed: fixed{kind: s.kindOf(p)}}
	}
	for i := range w.ctx.Inputs {
		in := &w.ctx.Inputs[i]
		if in.Role == "http.request" {
			f.env[in.Parameter] = &value{request: true}
			continue
		}
		f.env[in.Parameter] = &value{inputs: []heldInput{{source: &in.Origin.Evidence[0]}}, fixed: f.env[in.Parameter].fixed}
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
	v.fixed = a.fixed.either(b.fixed)
	return &v
}

// A name that is not in scope is a field, which holds no input.
func (f *flow) assign(at *sitter.Node, name string, v value, given fixed) {
	f.account.evaluated(at)
	if f.env[name] == nil {
		return
	}
	v.fixed = given.as(f.env[name].fixed.kind)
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

// leaveOut passes over code that no way reaches. What it assigns changes nothing.
func (f *flow) leaveOut(n *sitter.Node) bool {
	if f.ended {
		f.account.cover(n)
	}
	return f.ended
}

func (f *flow) statement(n *sitter.Node) {
	if n == nil || f.leaveOut(n) || !f.spend(1) {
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
				given := child.ChildByFieldName("value")
				fixed := f.constant(given).as(f.src.kindOf(child))
				v := f.step(f.eval(given), "assignment", child)
				v.fixed = fixed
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
	if n.Kind() == "assert_statement" {
		f.assert(codeChildren(n))
		return
	}
	leave := &exit{kind: labelExit}
	inner := f.clone()
	inner.exits = append(slices.Clip(f.exits), leave)
	for _, child := range codeChildren(n) {
		switch {
		case child.Kind() == "block" || strings.HasSuffix(child.Kind(), "_statement"):
			inner.scope(child)
		case n.Kind() != "labeled_statement":
			inner.eval(child)
		}
	}
	f.merge(n, append(leave.breaks, inner)...)
}

// assert joins the state in which assertions are off, which is the default, with the
// states of the test. The message is evaluated only when the test is false.
func (f *flow) assert(parts []*sitter.Node) {
	yes, no := f.clone().answers(parts[0], false)
	for _, message := range parts[1:] {
		no.discard(message)
	}
	off := *f
	f.merge(parts[0], &off, yes, no)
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
		walks := f.account.repeat(block)
		walks.walk(func() { always.scope(block) })
		if always.ended && f.returns != nil {
			*f.returns = slices.Delete(*f.returns, before.returns, returned)
		}
		for _, way := range ways {
			after := f.clone()
			after.ended = way.ended
			for name := range after.env {
				after.env[name] = way.env[name]
			}
			walks.walk(func() { after.scope(block) })
			way.env, way.ended = after.env, after.ended
		}
		walks.walk(func() { f.scope(block) })
		walks.end()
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
