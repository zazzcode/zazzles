package parse

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// One function often shows a page in each of its branches, and every branch gives the page its own values. A line of a branch that
// has ended cannot reach the page call of a later one. Asked about such a line, the model often answered that its value arrives, so
// this is decided here.
//
// For one page call, Reaches goes through the function from its end to its start and notes for each part whether the program can
// still get to the call from there. It is about one run of the function (runsAgain has the others). Each doubt is a way to the call,
// and the model is asked: a condition can have any value, every line of a try can fail, a jump to a label can lead anywhere, and so can
// each statement with lines in it that MapCode.Step does not know.

// Step says how the program goes through a node. A language whose syntax tree has another shape than the one named here, or whose
// switch does not go on with the next case, needs a Step of its own. Compare the table of a new language
// with all small programs, really run: .zazz/evaluation/page-reach.
type Step int

const (
	Block   Step = iota + 1 // its lines, one after the other
	Branch                  // an if: a condition, one node with its lines, then the Arms
	Arm                     // runs instead of the ones before it: elif, else, a case of match. The last node in it is what runs, any other is a condition
	Loop                    // can run again, or not at all. An Arm in it runs when the loop ends without a break
	Switch                  // the last node in it has the cases, and each can run after the one before it
	Try                     // the first part can fail at each line, and then another part runs. The Finally is the last one
	Catches                 // its lines, but an error in one of them can end here: with
	Finally                 // runs after all other parts of a Try, whatever happened there
	Leaves                  // return, throw
	Breaks                  // goes on behind the Loop or Switch around it
	Again                   // goes on with the next turn of the Loop: continue
)

// part is a node that has a Step, with the parts in it. The code of a part that belongs to none of its parts is its own code.
type part struct {
	step Step // 0: nobody knows how the program goes through it
	stretch
	parts []*part
	other bool // an Arm without a condition: else
	jumps bool // the program can get from it to a place that is not known here

	// For the present page call, whether the program can get there: from the start, from its own code (of a Block: from its end), and
	// from everywhere in it.
	start, own, all bool
}

// ways says for the places where the program can go on from a part whether it can get from there to the page call.
// When fails is set, every place of the part can lead there.
type ways struct{ next, breaks, again, fails bool }

func (w ways) any() bool { return w.next || w.breaks || w.again || w.fails }

// reach has the parts of one function, and the page call for which they are noted.
type reach struct {
	root *part
	call stretch
}

// Reaches reports that the program can get from one place to a later one in the same function.
func (m *PageMaps) Reaches(c MapCode, from, to *sitter.Node) bool {
	fn := c.functionAround(to)
	key := functionPlace{c.File, stretchOf(fn)}
	r := m.reach[key]
	if r == nil {
		if r = (&reach{root: c.block(fn, Children(fn))}); m.reach == nil {
			m.reach = map[functionPlace]*reach{}
		}
		m.reach[key] = r
	}
	if call := stretchOf(to); r.call != call {
		r.call = call
		r.from(r.root, ways{})
	}
	return r.after(stretchOf(from))
}

// part returns the part of a node, or nil when the program goes through it without a turn.
func (c MapCode) part(n *sitter.Node) *part {
	if c.Function(n) {
		return nil // it runs at another time
	}
	children := slices.DeleteFunc(Children(n), func(child *sitter.Node) bool { return child.IsExtra() }) // comments
	p := &part{step: c.Step(n), stretch: stretchOf(n)}
	if p.step != 0 && p.step < Leaves && len(children) == 0 {
		p.step = Block // an empty part keeps its place: the first part of a Try is never the catch
		return p
	}
	switch p.step {
	case Block, Finally:
		p.parts = c.block(n, children).parts
		if len(p.parts) > 0 && p.parts[0].step == Arm {
			p.step = Branch // the cases of match
		}
	case Branch, Arm:
		var before, arms []*part
		body := c.block(n, nil) // what runs, after the condition
		for i, child := range children {
			one := c.block(child, []*sitter.Node{child})
			if len(one.parts) == 1 && one.parts[0].step == Arm {
				arms = append(arms, one.parts[0])
				continue
			}
			before, body, p.other = append(before, body.parts...), one, i == 0
		}
		switch {
		case len(before) > 0: // lines where the condition should be, as with an else that is no Arm
			p.step, p.parts = 0, append(append(before, body.parts...), arms...)
		case p.step == Arm:
			p.parts = []*part{body}
		default:
			p.parts = append([]*part{{step: Arm, stretch: stretch{p.stretch.start, body.end}, parts: []*part{body}, jumps: body.jumps}}, arms...)
		}
	case Switch:
		for _, child := range Children(children[len(children)-1]) {
			one := c.block(child, Children(child))
			if value := child.ChildByFieldName("value"); value != nil {
				one.stretch.start = value.EndByte()
			}
			p.parts = append(p.parts, one)
		}
	case Catches: // a try with a catch that does nothing
		p.step, p.parts = Try, []*part{c.block(n, children), {step: Block, stretch: stretch{p.stretch.end, p.stretch.end}}}
	case 0, Loop, Try:
		if p.parts = c.block(n, children).parts; len(p.parts) == 0 {
			return nil
		}
		if slices.ContainsFunc(p.parts, func(one *part) bool { return one.step == 0 }) {
			p.step = 0 // nobody knows when this part runs
		}
	}
	for _, one := range p.parts {
		p.jumps = p.jumps || one.jumps
	}
	switch p.step {
	case Breaks, Again:
		p.jumps = len(children) > 0 // break outer; break 2;
	case Finally:
		p.jumps = p.jumps || p.turns()
	}
	return p
}

// block is a part with these lines.
func (c MapCode) block(n *sitter.Node, lines []*sitter.Node) *part {
	p := &part{step: Block, stretch: stretchOf(n)}
	for _, line := range lines {
		if one := c.part(line); one != nil {
			p.parts = append(p.parts, one)
			p.jumps = p.jumps || one.jumps
		}
	}
	return p
}

// turns reports a part in which the program can turn away from the line that comes next.
func (p *part) turns() bool {
	for _, one := range p.parts {
		if one.step >= Leaves || one.turns() {
			return true
		}
	}
	return false
}

// from notes for a part and all parts in it whether the program can get to the call, and reports it for the start of the part.
func (r *reach) from(p *part, w ways) bool {
	inside := p.has(r.call)
	p.all, p.own, p.start = w.fails, w.next, false
	switch p.step {
	case Block, Finally:
		p.start = r.lines(p, w)
	case Branch, Arm:
		p.start = r.arms(p, w)
	case Loop:
		p.own = w.next || p.jumps || inside
		for i := len(p.parts) - 1; i >= 0; i-- {
			if one := p.parts[i]; one.step == Arm { // the else of a loop, in Python
				p.own = r.from(one, w) || p.own
			} else {
				r.from(one, ways{next: p.own, breaks: w.next, again: p.own, fails: w.fails})
			}
		}
		p.start = p.own
	case Switch:
		next := w.next
		p.own = next || inside
		for i := len(p.parts) - 1; i >= 0; i-- {
			next = r.from(p.parts[i], ways{next: next, breaks: w.next, again: w.again || w.next, fails: w.fails}) // continue is break in a switch of PHP
			p.own = p.own || next
		}
		p.start = p.own
	case Try:
		p.start = r.try(p, w)
		p.own = p.start
	case Leaves, Breaks, Again:
		p.own = p.jumps || p.step == Breaks && w.breaks || p.step == Again && w.again
		p.start = p.own || inside
	default:
		p.all = w.any() || inside || p.jumps
	}
	p.start = p.start || p.all
	return p.start
}

// lines goes through the lines of a Block, the last one first.
func (r *reach) lines(p *part, w ways) bool {
	end := p.end
	for i := len(p.parts) - 1; i >= 0; i-- {
		one := p.parts[i]
		w.next = w.next || one.end <= r.call.start && r.call.start < end
		w.next = r.from(one, w)
		end = one.stretch.start
	}
	return w.next || p.stretch.start <= r.call.start && r.call.start < end
}

// arms goes through the parts that run instead of each other. The condition of each runs when no part before it did.
func (r *reach) arms(p *part, w ways) bool {
	if p.step == Arm {
		body := p.parts[0]
		p.own = r.from(body, w)
		return p.own || r.call.start < body.stretch.start && p.has(r.call)
	}
	none := w.next // no part ran
	for i := len(p.parts) - 1; i >= 0; i-- {
		one := p.parts[i]
		start := r.from(one, w)
		if !one.other {
			one.own, start = one.own || none, start || none
		}
		none = start
	}
	p.own = none
	return none
}

// try goes through a part that can fail at each line.
func (r *reach) try(p *part, w ways) bool {
	first, others := p.parts[0], p.parts[1:]
	if n := len(others); n > 0 && others[n-1].step == Finally {
		last := others[n-1]
		others = others[:n-1]
		r.from(last, ways{next: w.any() || p.jumps, breaks: w.breaks, again: w.again, fails: w.fails})
		if last.has(r.call) || last.jumps {
			w.fails = true // return and break lead there too
		}
	}
	after := w // of the first part
	for _, one := range others {
		if start := r.from(one, w); one.step == Arm {
			after.next = start // else: when nothing failed
		} else {
			after.fails = after.fails || start
		}
	}
	return r.from(first, after)
}

// after reports what was noted for the place behind some code.
func (r *reach) after(code stretch) bool {
	p := r.root
	for deeper := true; deeper; {
		if p.all {
			return true
		}
		deeper = false
		for _, one := range p.parts {
			if one.has(code) {
				p, deeper = one, true
				break
			}
		}
	}
	next, can := p.end, p.own
	for _, one := range p.parts {
		if one.stretch.start >= code.end {
			next = one.stretch.start
			if p.step == Block {
				can = one.start
			}
			break
		}
	}
	return can || code.end <= r.call.start && r.call.start < next
}

func stretchOf(n *sitter.Node) stretch { return stretch{n.StartByte(), n.EndByte()} }
