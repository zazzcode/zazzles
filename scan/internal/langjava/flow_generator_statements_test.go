package langjava

import (
	"fmt"
	"slices"
)

// This part of the generator writes statements and keeps the scopes of Java.

func (g *gen) block(size int) *genNode {
	mark := len(g.scope)
	n := &genNode{kind: "block"}
	for range 1 + g.r.IntN(size) {
		if len(n.parts) > 0 && genEnds(n.parts[len(n.parts)-1]) {
			break // Java refuses a statement that nothing reaches.
		}
		n.parts = append(n.parts, g.statement())
		if last := n.parts[len(n.parts)-1]; len(last.parts) > 1 && !genEnds(last) && g.chance(30) {
			n.parts = append(n.parts, g.after())
		}
		if last := n.parts[len(n.parts)-1]; len(last.parts) > 1 && !genEnds(last) && g.chance(20) {
			n.parts = append(n.parts, g.probe())
		}
	}
	g.close(mark)
	return n
}

// after is a call that shows what a statement left behind: a name that ended with
// it, or a variable that it can have changed. The second argument gives the call a
// record also when nothing arrives at the first.
func (g *gen) after() *genNode {
	first := g.variable()
	if g.chance(60) {
		first = g.field()
	}
	return g.mark(first, g.variable())
}

// probe is a call behind a test on a number, which a statement above can have changed.
func (g *gen) probe() *genNode {
	return &genNode{kind: "if", parts: []*genNode{g.compare(), {kind: "block", parts: []*genNode{g.mark(g.variable())}}, nil}}
}

// disturb changes a number in the body of a loop or in a part of a try, where the
// change can come late, twice or not at all. A probe in front sees a later round.
func (g *gen) disturb(body *genNode) *genNode {
	if !g.chance(50) {
		return body
	}
	if body.kind == "empty" {
		body = &genNode{kind: "block"}
	} else if body.kind != "block" {
		body = &genNode{kind: "block", parts: []*genNode{body}}
	}
	last := len(body.parts)
	if last > 0 && genEnds(body.parts[last-1]) {
		last--
	}
	body.parts = slices.Insert(body.parts, g.r.IntN(last+1), g.change())
	if g.chance(50) {
		body.parts = slices.Insert(body.parts, 0, g.probe())
	}
	return body
}

// assert has a test that often assigns, and at times a message that does.
func (g *gen) assert() *genNode {
	n := &genNode{kind: "assert"}
	if g.chance(60) {
		parts := []*genNode{g.number(1), g.number(1)}
		n.parts = append(n.parts, &genNode{kind: "set compare", name: g.pick(genCompares), slot: g.r.IntN(genCounter), parts: parts})
	} else {
		test, _, _ := g.condition(1)
		n.parts = append(n.parts, test)
	}
	if g.chance(30) {
		n.parts = append(n.parts, &genNode{kind: "=", parts: []*genNode{g.variable(), g.expression(0)}})
	}
	return n
}

func (g *gen) mark(args ...*genNode) *genNode {
	g.calls++
	return &genNode{kind: "mark", id: g.calls, parts: args, flag: g.chance(50)}
}

// body is a block or one statement without braces. A declaration needs braces.
func (g *gen) body(size int, braces bool) *genNode {
	if g.chance(8) {
		return &genNode{kind: "empty"}
	}
	if braces || g.chance(60) {
		return g.block(size)
	}
	mark := len(g.scope)
	n := g.statement()
	g.close(mark)
	if n.kind == "declare" {
		return &genNode{kind: "block", parts: []*genNode{n}}
	}
	return n
}

// genEnds follows Java's rule for a statement that cannot complete, as far as
// the generated forms need it.
func genEnds(n *genNode) bool {
	switch n.kind {
	case "return", "throw", "break", "continue", "yield":
		return true
	case "block":
		return len(n.parts) > 0 && genEnds(n.parts[len(n.parts)-1]) && !genNamed(n, "break", n.label)
	case "if":
		return n.parts[2] != nil && genEnds(n.parts[1]) && genEnds(n.parts[2])
	case "do":
		return genEnds(n.parts[0]) && !genLeft(n, "break") && !genLeft(n, "continue")
	case "switch":
		last := n.parts[len(n.parts)-1]
		return !n.flag && last.flag && genEnds(last.parts[len(last.parts)-1]) &&
			!slices.ContainsFunc(n.parts, func(group *genNode) bool { return genLeaves(group, "break") }) && !genNamed(n, "break", n.label)
	case "try":
		if n.parts[2] != nil && genEnds(n.parts[2]) {
			return true
		}
		return genEnds(n.parts[0]) && (n.parts[1] == nil || genEnds(n.parts[1]))
	}
	return false
}

func (g *gen) statement() *genNode {
	g.budget--
	pick := g.r.IntN(100)
	if g.budget <= 0 {
		pick %= 50
	}
	switch {
	case pick < 12:
		if v, ok := g.fresh(); ok {
			n := &genNode{kind: "declare", name: v.name, slot: v.slot, parts: []*genNode{g.expression(2)}}
			g.scope = append(g.scope, v)
			return n
		}
	case pick < 26:
		return &genNode{kind: "assign", parts: []*genNode{g.variable(), g.expression(2)}, flag: g.chance(25)}
	case pick < 31:
		return g.change()
	case pick < 32:
		return g.assert()
	case pick < 44:
	case pick < 47:
		return &genNode{kind: "drop", parts: []*genNode{g.conditional(2)}}
	case pick < 50:
		if n := g.leave(); n != nil {
			return n
		}
	case pick < 64:
		test, yes, no := g.condition(2)
		n := &genNode{kind: "if", parts: []*genNode{test, nil, nil}}
		// With an else, a branch without braces could take it for its own if.
		both := g.chance(40)
		n.parts[1] = g.with(yes, func() *genNode { return g.body(3, both) })
		if both {
			n.parts[2] = g.with(no, func() *genNode { return g.body(3, false) })
		} else if genEnds(n.parts[1]) {
			g.scope = append(g.scope, no...)
		}
		return n
	case pick < 65:
		return g.labeledBlock()
	case pick < 78:
		return g.loop()
	case pick < 82:
		if n := g.unless(); n != nil {
			return n
		}
	case pick < 92:
		n := &genNode{kind: "try", parts: []*genNode{g.disturb(g.block(2)), nil, nil}}
		if last := g.leave(); last != nil && g.chance(70) && !genEnds(n.parts[0]) {
			// The way out takes what the finally block changes.
			n.parts[0] = &genNode{kind: "block", parts: []*genNode{n.parts[0], last}}
			n.parts[2] = g.block(2)
			v := g.variable()
			n.parts[2].parts = slices.Insert(n.parts[2].parts, 0, &genNode{kind: "assign", parts: []*genNode{v, g.expression(0)}})
			return n
		}
		if g.chance(60) {
			n.parts[1] = g.disturb(g.block(2))
		}
		if n.parts[1] == nil || g.chance(50) {
			n.parts[2] = g.block(2)
		}
		return n
	default:
		return g.choose(false)
	}
	args := []*genNode{g.expression(2)}
	if g.chance(40) {
		args = append(args, g.expression(1))
	}
	return g.mark(args...)
}

// unless leaves when a pattern does not match. What follows knows its name.
func (g *gen) unless() *genNode {
	v, ok := g.fresh()
	last := g.leave()
	if !ok || last == nil {
		return nil
	}
	v.pattern = true
	n := &genNode{kind: "if", parts: []*genNode{g.mismatch(v), last, nil}}
	g.scope = append(g.scope, v)
	return n
}

func (g *gen) mismatch(v genName) *genNode {
	return &genNode{kind: "!", parts: []*genNode{{kind: "instanceof", name: v.name, slot: v.slot, parts: []*genNode{g.variable()}}}}
}

func (g *gen) leave() *genNode {
	if len(g.labels) > 0 && g.chance(50) {
		to := g.labels[g.r.IntN(len(g.labels))]
		if to.loop && g.chance(50) {
			return &genNode{kind: "continue", label: to.name}
		}
		return &genNode{kind: "break", label: to.name}
	}
	switch g.r.IntN(5) {
	case 0:
		if g.yields == 0 {
			if g.helper {
				return &genNode{kind: "return", parts: []*genNode{g.expression(1)}}
			}
			return &genNode{kind: "return"}
		}
	case 1:
		return &genNode{kind: "throw"}
	case 2:
		if g.loops > 0 {
			return &genNode{kind: "continue"}
		}
	case 3:
		if g.breaks > 0 {
			return &genNode{kind: "break"}
		}
	case 4:
		if g.yields > 0 {
			return &genNode{kind: "yield", parts: []*genNode{g.expression(1)}}
		}
	}
	return nil
}

func (g *gen) loop() *genNode {
	mark := len(g.scope)
	kind := []string{"while", "do", "for", "each"}[g.r.IntN(4)]
	n := &genNode{kind: kind, parts: make([]*genNode, 4)} // body, test, head, update
	defer g.labelTo(n, true, 10)()
	body := func() *genNode {
		g.loops++
		g.breaks++
		defer func() { g.loops--; g.breaks-- }()
		mark := len(g.scope)
		if g.chance(20) {
			if n := g.unless(); n != nil {
				g.close(mark)
				return n
			}
		}
		return g.disturb(g.body(3, false))
	}
	var yes, no []genName
	switch kind {
	case "each":
		v, ok := g.fresh()
		if !ok {
			return &genNode{kind: "drop", parts: []*genNode{g.conditional(1)}}
		}
		n.name, n.slot = v.name, v.slot
		n.parts[2] = &genNode{kind: "+", parts: []*genNode{g.expression(1), g.expression(1)}}
		n.parts[0] = g.with([]genName{v}, body)
		return n
	case "do":
		n.parts[0] = body()
		n.parts[1], _, no = g.condition(1)
	case "for":
		if v, ok := g.fresh(); ok {
			n.parts[2] = &genNode{kind: "declare", name: v.name, slot: v.slot, parts: []*genNode{g.expression(1)}}
			g.scope = append(g.scope, v)
		}
		fallthrough
	default:
		n.parts[1], yes, no = g.condition(1)
		if v, ok := g.fresh(); ok && g.chance(25) {
			v.pattern = true
			n.parts[1], yes, no = g.mismatch(v), nil, []genName{v}
		}
		if kind == "for" && g.chance(70) {
			n.parts[3] = g.with(yes, func() *genNode {
				updates := &genNode{kind: "updates"}
				if g.chance(60) {
					updates.parts = append(updates.parts, &genNode{kind: "=", parts: []*genNode{g.variable(), g.expression(1)}})
				}
				if len(updates.parts) == 0 || g.chance(40) {
					updates.parts = append(updates.parts, &genNode{kind: "use", parts: []*genNode{g.compare(), g.mark(g.expression(0))}})
				}
				return updates
			})
		}
		n.parts[0] = g.with(yes, body)
	}
	g.close(mark)
	// The walk drops the names of a loop with a label.
	if !genLeaves(n.parts[0], "break") && n.label == "" {
		g.scope = append(g.scope, no...)
	}
	return n
}

// genLeaves finds a break or continue for the statement around n.
func genLeaves(n *genNode, kind string) bool {
	if n == nil || n.kind == "while" || n.kind == "do" || n.kind == "for" || n.kind == "each" || n.kind == "switch" && (n.flag || kind == "break") {
		return false
	}
	return n.kind == kind && n.label == "" || slices.ContainsFunc(n.parts, func(p *genNode) bool { return genLeaves(p, kind) })
}

// genLeft finds a break or continue for the loop n, with or without its label.
func genLeft(n *genNode, kind string) bool {
	return genLeaves(n.parts[0], kind) || genNamed(n, kind, n.label)
}

func genNamed(n *genNode, kind, label string) bool {
	found := false
	genVisit(n, func(p *genNode) { found = found || label != "" && p.kind == kind && p.label == label })
	return found
}

// labelTo gives a statement a label at times. The jumps to it stand inside it, until
// the function that it returns is called.
func (g *gen) labelTo(n *genNode, loop bool, percent int) func() {
	before := g.labels
	if g.chance(percent) {
		g.labeled++
		n.label = fmt.Sprintf("to%d", g.labeled)
		g.labels = append(slices.Clip(before), genLabel{n.label, loop})
	}
	return func() { g.labels = before }
}

func (g *gen) labeledBlock() *genNode {
	n := &genNode{kind: "block"}
	defer g.labelTo(n, false, 100)()
	n.parts = g.block(3).parts
	return n
}

// label is how the default arm is written, when a case is one.
func (g *gen) label() string {
	if g.chance(50) {
		return "case null, default"
	}
	return "default"
}

// choose writes a switch statement with groups that can fall through, or a
// switch expression whose rules yield.
func (g *gen) choose(value bool) *genNode {
	g.budget--
	n := &genNode{kind: "switch", flag: value}
	if g.chance(50) {
		n.selector = g.number(1)
	}
	mark := len(g.scope)
	loops, breaks, yields, taken, labels := g.loops, g.breaks, g.yields, g.taken, g.labels
	defer func() {
		g.loops, g.breaks, g.yields, g.taken, g.labels = loops, breaks, yields, taken, labels
		g.close(mark)
	}()
	count := 1 + g.r.IntN(3)
	if value {
		g.loops, g.breaks, g.yields, g.labels = 0, 0, 1, nil
		for i := range count {
			rule := &genNode{kind: "case", name: g.label(), flag: i == count-1}
			body := g.block(3)
			if !genEnds(body) {
				body = &genNode{kind: "block", parts: []*genNode{body, {kind: "yield", parts: []*genNode{g.expression(0)}}}}
			}
			rule.parts = []*genNode{body}
			n.parts = append(n.parts, rule)
		}
		return n
	}
	g.breaks++
	g.labelTo(n, false, 30)
	for i := range count {
		group := &genNode{kind: "case", name: g.label(), flag: i == count-1 && g.chance(50)}
		if i > 0 && g.chance(40) {
			group.parts = append(group.parts, g.after())
		}
		// A name that a group above declared is in scope, and this group can set it.
		if above := g.taken[len(taken):]; len(above) > 0 && g.chance(60) {
			v := above[g.r.IntN(len(above))]
			set := &genNode{kind: "assign", parts: []*genNode{{kind: "name", name: v.name, slot: v.slot}, g.variable()}}
			group.parts = append(group.parts, set)
			g.scope = append(g.scope, v)
		}
		for range 1 + g.r.IntN(3) {
			if len(group.parts) > 0 && genEnds(group.parts[len(group.parts)-1]) {
				break
			}
			group.parts = append(group.parts, g.statement())
		}
		n.parts = append(n.parts, group)
		// Java keeps a declaration for the next group, but without a value.
		for _, d := range g.scope[mark:] {
			if !d.pattern {
				g.taken = append(g.taken, d)
			}
		}
		g.close(mark)
	}
	return n
}
