package langjava

import (
	"maps"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A loop body is walked once. When a round changes a name that the next round
// reads, a call in the loop or after it can get a value that this walk did not see.
type openLoop struct {
	// The names set before the loop, and those of the head of a for statement.
	outside, head map[string]*value
	changed       bool
	// The changed names that stay in scope after the loop.
	names map[string]bool
}

// A counter in the head changes in every round. While its value is fully read, a
// later round brings nothing that this walk did not see.
func (l *openLoop) assigned(name string, v value) {
	if l.outside[name] != nil {
		l.changed, l.names[name] = true, true
	}
	l.changed = l.changed || l.head[name] != nil && !v.read()
}

func (f *flow) loop(n *sitter.Node) {
	cursor := n.Walk()
	defer cursor.Close()
	mark := len(f.locals)
	open := &openLoop{outside: maps.Clone(f.env), names: map[string]bool{}}
	f.spend(len(f.env))
	for _, init := range n.ChildrenByFieldName("init", cursor) {
		if init.Kind() == "local_variable_declaration" {
			f.statement(&init)
		} else {
			f.discard(&init)
		}
	}
	if n.Kind() == "for_statement" {
		open.head = maps.Clone(f.env)
	}
	var items value
	if n.Kind() == "enhanced_for_statement" {
		items = f.eval(n.ChildByFieldName("value"))
		items.texts = nil
	}
	// Everything above runs once, and what follows runs in every round.
	updates := n.ChildrenByFieldName("update", cursor)
	f.forget(n.ChildByFieldName("condition"))
	f.forget(n.ChildByFieldName("body"))
	for i := range updates {
		f.forget(&updates[i])
	}
	around, first := f.loops, len(f.out.Uses)
	before := f.leaving()
	f.loops = append(slices.Clip(around), open)
	f.round(n, items, updates)
	f.loops = around
	// Without work left the rest of the round is not known.
	if open.changed || f.src.remaining < 0 {
		for _, l := range f.locals[mark:] {
			if l.pattern {
				open.names[l.name] = true // Matched against a value of the last round.
			}
		}
		f.unresolved(n, open.names, first, before)
	}
	// The names of the head end here. A pattern variable that the last test left
	// belongs to the body around the loop.
	_, patterns := f.leaveScope(mark)
	for _, p := range patterns {
		f.bind(p.name, p.value, true)
	}
}

// unresolved marks the records of the calls in a loop and the values that come
// out of it.
func (f *flow) unresolved(n *sitter.Node, names map[string]bool, first int, before leaving) {
	gap := f.place(loopGap, n, "Java loop changes a name from outside it. Its body is read once, so a later round can bring another value.")
	f.markLoop(names, gap, before)
	for _, u := range f.out.Uses[first:] {
		f.write(gap)
		if !slices.Contains(u.Completeness.Judged, gap) {
			u.Completeness.Coverage = append(u.Completeness.Coverage, gap)
			u.Completeness.Judged = append(slices.Clip(u.Completeness.Judged), gap)
		}
	}
}

const loopGap = "java_loop_unresolved"

// markLoop puts the gap of a loop on the values that can come out of it: those
// of the names that it changed, on every way, and those that it returned.
func (f *flow) markLoop(names map[string]bool, gap analysis.Gap, before leaving) {
	mark := func(env map[string]*value) {
		f.spend(len(names))
		for name := range names {
			if held := env[name]; held != nil {
				v := *held
				v.addGap(gap)
				env[name] = &v
			}
		}
	}
	mark(f.env)
	for _, seen := range f.tries {
		mark(seen)
	}
	for _, way := range f.waysSince(before) {
		mark(way.env)
	}
	for i, e := range f.exits {
		for j := len(before.exits[i].yields); j < len(e.yields); j++ {
			e.yields[j].value.addGap(gap)
		}
	}
	if f.returns != nil {
		for i := before.returns; i < len(*f.returns); i++ {
			(*f.returns)[i].addGap(gap)
		}
	}
}

// round walks a loop once. A pattern variable of a test that is false stays when
// no break skips the test.
func (f *flow) round(n *sitter.Node, items value, updates []sitter.Node) {
	test := n.ChildByFieldName("condition")
	body, done := f.clone(), f.clone()
	switch n.Kind() {
	case "enhanced_for_statement":
		body.declare(n.ChildByFieldName("name"), f.step(items, "assignment", n.ChildByFieldName("value")))
	case "for_statement", "while_statement":
		body, done = f.condition(test)
	}
	leave := &exit{kind: loopExit}
	body.exits = append(slices.Clip(f.exits), leave)
	body.scope(n.ChildByFieldName("body"))
	again := *body
	body.merge(n, append(leave.continues, &again)...)
	if !body.ended {
		for _, update := range updates {
			body.discard(&update)
		}
	}
	if n.Kind() == "do_statement" {
		// The body ran before the test, whatever the answer is.
		_, done = body.condition(test)
		f.merge(n, append(leave.breaks, done)...)
	} else {
		f.merge(n, append(leave.breaks, done, body)...)
	}
	if f.matched(done) && !f.left(n, "break_statement") {
		for _, l := range done.locals[len(f.locals):] {
			f.bind(l.name, done.env[l.name], true)
		}
	}
}
