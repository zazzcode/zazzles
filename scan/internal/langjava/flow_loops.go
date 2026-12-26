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

// A counter in the head changes in every round and brings no input.
func (l *openLoop) assigned(name string, v value) {
	if l.outside[name] != nil {
		l.changed, l.names[name] = true, true
	}
	l.changed = l.changed || l.head[name] != nil && len(v.inputs) > 0
}

func (f *flow) loop(n *sitter.Node) {
	cursor := n.Walk()
	defer cursor.Close()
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
	around, first := f.loops, len(f.out.Uses)
	before := f.leaving()
	f.loops = append(slices.Clip(around), open)
	f.round(n, items, n.ChildrenByFieldName("update", cursor))
	f.loops = around
	// Without work left the rest of the round is not known.
	if !open.changed && f.src.remaining >= 0 {
		return
	}
	gap := f.place(loopGap, n, "Java loop changes a name from outside it. Its body is read once, so a later round can bring another value.")
	f.markLoop(open.names, gap, before)
	for _, u := range f.out.Uses[first:] {
		f.write(gap)
		if !slices.Contains(u.Completeness.Judged, gap) {
			u.Completeness.Coverage = append(u.Completeness.Coverage, gap)
			u.Completeness.Judged = append(slices.Clip(u.Completeness.Judged), gap)
		}
	}
}

const loopGap = "java_loop_unresolved"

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
	for i, e := range f.exits {
		for _, way := range slices.Concat(e.breaks[len(before.exits[i].breaks):], e.continues[len(before.exits[i].continues):]) {
			mark(way.env)
		}
		for j := len(before.exits[i].yields); j < len(e.yields); j++ {
			e.yields[j].addGap(gap)
		}
	}
	if f.returns != nil {
		for i := before.returns; i < len(*f.returns); i++ {
			(*f.returns)[i].addGap(gap)
		}
	}
}

func (f *flow) round(n *sitter.Node, items value, updates []sitter.Node) {
	if n.Kind() == "enhanced_for_statement" {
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
		for _, update := range updates {
			body.discard(&update)
		}
	}
	before := *f
	f.merge(n, append(leave.breaks, &before, body)...)
	if n.Kind() == "do_statement" {
		f.discard(n.ChildByFieldName("condition"))
	}
}
