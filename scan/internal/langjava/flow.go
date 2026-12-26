package langjava

import (
	"maps"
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
	locals []string
	ended  bool
	exits  []*exit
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
	loopExit exitKind = iota
	switchExit
	labelExit
)

// An exit collects the ways that leave a statement before its end.
type exit struct {
	kind              exitKind
	breaks, continues []*flow
	yields            []value
}

type valueHandler struct {
	method *method
	ctx    *analysis.InvocationContext
}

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
	for _, h := range handlers {
		if s.remaining < 0 {
			return
		}
		f := &flow{valueWalk: &valueWalk{src: s, out: out, ctx: h.ctx, handler: h.method, written: before}, method: h.method, env: map[string]*value{}}
		for _, p := range codeChildren(h.method.node.ChildByFieldName("parameters")) {
			_, name := parameterParts(s, p)
			f.env[name] = &value{}
		}
		for i := range h.ctx.Inputs {
			in := &h.ctx.Inputs[i]
			f.env[in.Parameter] = &value{inputs: []heldInput{{source: &in.Origin.Evidence[0]}}}
		}
		f.statement(h.method.body)
	}
}

func (w *valueWalk) spend(n int) bool {
	w.src.remaining -= n
	return w.src.remaining >= 0
}

func (w *valueWalk) gap(kind string, at *sitter.Node, detail string) analysis.Gap {
	g := analysis.Gap{Kind: kind, Detail: detail, At: parse.Span(w.src.file.Span.File, at)}
	if place := (gapPlace{kind, g.At}); !w.written.gaps[place] {
		w.written.gaps[place] = true
		w.out.Gaps = append(w.out.Gaps, g)
	}
	return g
}

func (f *flow) clone() *flow {
	f.spend(len(f.env))
	c := *f
	c.env = maps.Clone(f.env)
	c.locals = slices.Clip(f.locals)
	return &c
}

// merge continues with every branch that did not end. The names are those in
// scope before the branches.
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
		env[name] = held
	}
	f.env, f.ended = env, false
}

func (w *valueWalk) either(at *sitter.Node, a, b *value) *value {
	if a == b {
		return a
	}
	v := w.join(at, *a, *b)
	return &v
}

func (f *flow) declare(name *sitter.Node, v value) {
	id := f.src.text(name)
	f.env[id] = &v
	f.locals = append(f.locals, id)
}

// A name that is not in scope is a field, which holds no input.
func (f *flow) assign(at *sitter.Node, name string, v value) {
	if f.env[name] == nil {
		return
	}
	f.env[name] = &v
	for _, held := range f.tries {
		if old := held[name]; old != nil {
			held[name] = f.either(at, old, &v)
		}
	}
}

// leaveScope drops the names declared since the mark, so that a field with the
// same name is not read as a local.
func (f *flow) leaveScope(mark int) {
	for _, name := range f.locals[mark:] {
		delete(f.env, name)
	}
	f.locals = f.locals[:mark]
}

func (f *flow) statement(n *sitter.Node) {
	if n == nil || f.ended || !f.spend(1) {
		return
	}
	mark := len(f.locals)
	switch n.Kind() {
	case "block":
		for _, child := range codeChildren(n) {
			f.statement(child)
		}
		f.leaveScope(mark)
	case "expression_statement":
		for _, child := range codeChildren(n) {
			f.discard(child)
		}
	case "local_variable_declaration":
		for _, child := range codeChildren(n) {
			if child.Kind() == "variable_declarator" {
				v := f.eval(child.ChildByFieldName("value"))
				f.declare(child.ChildByFieldName("name"), f.step(v, "assignment", child))
			}
		}
	case "return_statement":
		for _, child := range codeChildren(n) {
			if f.returns == nil {
				f.discard(child)
			} else {
				*f.returns = append(*f.returns, f.step(f.eval(child), "return_value", child))
			}
		}
		f.ended = true
	case "throw_statement":
		for _, child := range codeChildren(n) {
			f.discard(child)
		}
		f.ended = true
	case "if_statement":
		f.discard(n.ChildByFieldName("condition"))
		yes, no := f.clone(), f.clone()
		yes.statement(n.ChildByFieldName("consequence"))
		no.statement(n.ChildByFieldName("alternative"))
		f.merge(n, yes, no)
	case "switch_expression":
		f.discard(n)
	case "try_statement", "try_with_resources_statement":
		f.try(n)
	case "for_statement", "enhanced_for_statement", "while_statement", "do_statement":
		f.loop(n)
		f.leaveScope(mark)
	case "break_statement", "continue_statement", "yield_statement":
		f.exit(n)
	default:
		f.unreadStatement(n)
	}
}

func (f *flow) unreadStatement(n *sitter.Node) {
	gap := f.gap("java_statement_unread", n, "Java "+strings.ReplaceAll(n.Kind(), "_", " ")+" is not read. Its expressions are.")
	if !slices.Contains(f.unread, gap) {
		f.unread = append(f.unread, gap)
	}
	if strings.HasSuffix(n.Kind(), "_declaration") {
		return // The members of a local class do not run here.
	}
	leave := &exit{kind: labelExit}
	inner := f.clone()
	inner.exits = append(slices.Clip(f.exits), leave)
	for _, child := range codeChildren(n) {
		switch {
		case child.Kind() == "block" || strings.HasSuffix(child.Kind(), "_statement"):
			inner.statement(child)
		case n.Kind() != "labeled_statement":
			inner.eval(child)
		}
	}
	f.merge(n, append(leave.breaks, inner)...)
}

func (f *flow) loop(n *sitter.Node) {
	cursor := n.Walk()
	defer cursor.Close()
	for _, init := range n.ChildrenByFieldName("init", cursor) {
		if init.Kind() == "local_variable_declaration" {
			f.statement(&init)
		} else {
			f.discard(&init)
		}
	}
	if n.Kind() == "enhanced_for_statement" {
		items := f.eval(n.ChildByFieldName("value"))
		items.texts = nil
		f.declare(n.ChildByFieldName("name"), f.step(items, "assignment", n.ChildByFieldName("value")))
	} else if n.Kind() != "do_statement" {
		f.discard(n.ChildByFieldName("condition"))
	}
	leave := &exit{kind: loopExit}
	body := f.clone()
	body.exits = append(slices.Clip(f.exits), leave)
	body.statement(n.ChildByFieldName("body"))
	again := *body
	body.merge(n, append(leave.continues, &again)...)
	if !body.ended {
		for _, update := range n.ChildrenByFieldName("update", cursor) {
			body.discard(&update)
		}
	}
	before := *f
	f.merge(n, append(leave.breaks, &before, body)...)
	if n.Kind() == "do_statement" {
		f.discard(n.ChildByFieldName("condition"))
	}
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
			if e.kind != switchExit {
				continue
			}
			e.breaks, e.yields = append(e.breaks, &state), append(e.yields, given)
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
	body.statement(n.ChildByFieldName("body"))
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
			b.statement(clause.ChildByFieldName("body"))
			branches = append(branches, b)
		case "finally_clause":
			final = clause
		}
	}
	if final == nil {
		f.merge(n, branches...)
		return
	}
	// The block runs on every way out, also after a return or an exception. Walk
	// it once for all of them and once for those that go on after it.
	always := f.clone()
	always.env = seen
	f.merge(n, branches...)
	for _, block := range codeChildren(final) {
		always.statement(block)
		f.statement(block)
	}
	f.ended = f.ended || always.ended
}
