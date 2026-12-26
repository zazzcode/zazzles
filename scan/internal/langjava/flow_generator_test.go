package langjava

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

// A genNode is a statement or an expression. Its kind decides what the parts are.
type genNode struct {
	kind  string
	name  string // Of a variable, field or method.
	slot  int    // Of a variable, unique in a method. A field has none.
	parts []*genNode
	id    int // Of a call.
	flag  bool
}

type genMethod struct {
	name        string
	overridable bool
	body        *genNode
}

type genName struct {
	name string
	slot int
}

// A gen knows which names Java has in scope, so that it writes legal bodies.
type gen struct {
	r       *rand.Rand
	scope   []genName
	taken   []genName // In scope and without a value.
	slots   int
	calls   int
	methods []*genMethod
	budget  int
	loops   int
	breaks  int
	yields  int
	helper  bool
}

var genNames = []string{"p", "q", "r", "s", "t", "u"}

func (g *gen) chance(percent int) bool { return g.r.IntN(100) < percent }

func (g *gen) fresh() (genName, bool) {
	name := genNames[g.r.IntN(len(genNames))]
	if slices.ContainsFunc(slices.Concat(g.scope, g.taken), func(n genName) bool { return n.name == name }) {
		return genName{}, false
	}
	g.slots++
	return genName{name, g.slots}, true
}

func (g *gen) variable() *genNode {
	n := g.scope[g.r.IntN(len(g.scope))]
	return &genNode{kind: "name", name: n.name, slot: n.slot}
}

func (g *gen) expression(depth int) *genNode {
	pick := g.r.IntN(100)
	if depth == 0 {
		pick %= 62
	}
	switch {
	case pick < 50:
		return g.variable()
	case pick < 58:
		return &genNode{kind: "literal"}
	case pick < 62:
		// A name that is not in scope is a field, also when it was a local before.
		if n, ok := g.fresh(); ok {
			return &genNode{kind: "name", name: n.name}
		}
		return &genNode{kind: "literal"}
	case pick < 72:
		return &genNode{kind: "+", parts: []*genNode{g.expression(depth - 1), g.expression(depth - 1)}}
	case pick < 80:
		return g.conditional(depth)
	case pick < 85:
		v := g.variable()
		return &genNode{kind: "=", parts: []*genNode{v, g.expression(depth - 1)}}
	case pick < 87:
		return &genNode{kind: "trim", parts: []*genNode{g.expression(depth - 1)}}
	case pick < 91 && g.budget > 0:
		return g.choose(true)
	case len(g.methods) > 0:
		return g.invoke(depth)
	}
	return g.variable()
}

func (g *gen) invoke(depth int) *genNode {
	m := g.methods[g.r.IntN(len(g.methods))]
	g.calls++
	id := g.calls
	return &genNode{kind: "invoke", name: m.name, id: id, parts: []*genNode{g.expression(depth - 1), g.expression(depth - 1)}}
}

func (g *gen) conditional(depth int) *genNode {
	test, yes, no := g.condition(1)
	n := &genNode{kind: "?", parts: []*genNode{test, nil, nil}}
	n.parts[1] = g.with(yes, func() *genNode { return g.expression(depth - 1) })
	n.parts[2] = g.with(no, func() *genNode { return g.expression(depth - 1) })
	return n
}

func (g *gen) with(names []genName, write func() *genNode) *genNode {
	mark := len(g.scope)
	g.scope = append(g.scope, names...)
	n := write()
	g.scope = g.scope[:mark]
	return n
}

// condition returns the pattern variables that exist when it is true and when it
// is false.
func (g *gen) condition(depth int) (n *genNode, yes, no []genName) {
	pick := g.r.IntN(100)
	switch {
	case depth > 0 && pick < 30:
		left, ly, ln := g.condition(depth - 1)
		kind, known := "&&", ly
		if g.chance(50) {
			kind, known = "||", ln
		}
		n = &genNode{kind: kind, parts: []*genNode{left, nil}}
		var ry, rn []genName
		// A pattern name of the left side is not free on the right, whatever its
		// answer: Java refuses the same name twice in one condition.
		n.parts[1] = g.with(known, func() (right *genNode) { right, ry, rn = g.condition(depth - 1); return })
		names := func(l []genName) (s []string) {
			for _, x := range l {
				s = append(s, x.name)
			}
			return s
		}
		for _, name := range names(slices.Concat(ly, ln)) {
			if slices.Contains(names(slices.Concat(ry, rn)), name) {
				return left, ly, ln
			}
		}
		if kind == "&&" {
			return n, slices.Concat(ly, ry), nil
		}
		return n, nil, slices.Concat(ln, rn)
	case depth > 0 && pick < 40:
		inner, y, x := g.condition(depth - 1)
		return &genNode{kind: "!", parts: []*genNode{inner}}, x, y
	case pick < 60:
		if v, ok := g.fresh(); ok {
			return &genNode{kind: "instanceof", name: v.name, slot: v.slot, parts: []*genNode{g.variable()}}, []genName{v}, nil
		}
	case pick < 75:
		return &genNode{kind: "= null", parts: []*genNode{g.variable(), g.expression(0)}}, nil, nil
	}
	return &genNode{kind: "test"}, nil, nil
}

func (g *gen) block(size int) *genNode {
	mark := len(g.scope)
	n := &genNode{kind: "block"}
	for range 1 + g.r.IntN(size) {
		if len(n.parts) > 0 && genEnds(n.parts[len(n.parts)-1]) {
			break // Java refuses a statement that nothing reaches.
		}
		n.parts = append(n.parts, g.statement())
	}
	g.scope = g.scope[:mark]
	return n
}

// genEnds follows Java's rule for a statement that cannot complete, as far as
// the generated forms need it.
func genEnds(n *genNode) bool {
	switch n.kind {
	case "return", "throw", "break", "continue", "yield":
		return true
	case "block":
		return len(n.parts) > 0 && genEnds(n.parts[len(n.parts)-1])
	case "if":
		return n.parts[2] != nil && genEnds(n.parts[1]) && genEnds(n.parts[2])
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
		n.parts[1] = g.with(yes, func() *genNode { return g.block(3) })
		if g.chance(40) {
			n.parts[2] = g.with(no, func() *genNode { return g.block(3) })
		} else if genEnds(n.parts[1]) {
			g.scope = append(g.scope, no...)
		}
		return n
	case pick < 78:
		return g.loop()
	case pick < 88:
		n := &genNode{kind: "try", parts: []*genNode{g.block(3), nil, nil}}
		if g.chance(60) {
			n.parts[1] = g.block(2)
		}
		if n.parts[1] == nil || g.chance(50) {
			n.parts[2] = g.block(2)
		}
		return n
	case pick < 96:
		return g.choose(false)
	}
	g.calls++
	id := g.calls
	n := &genNode{kind: "mark", id: id, parts: []*genNode{g.expression(2)}, flag: g.chance(50)}
	if g.chance(40) {
		n.parts = append(n.parts, g.expression(1))
	}
	return n
}

func (g *gen) leave() *genNode {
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
	body := func() *genNode {
		g.loops++
		g.breaks++
		defer func() { g.loops--; g.breaks-- }()
		return g.block(3)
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
		if kind == "for" && g.chance(70) {
			n.parts[3] = &genNode{kind: "assign", parts: []*genNode{g.variable(), g.expression(1)}}
		}
		n.parts[0] = g.with(yes, body)
	}
	g.scope = g.scope[:mark]
	if !genBreaks(n.parts[0]) {
		g.scope = append(g.scope, no...)
	}
	return n
}

// genBreaks finds a break that leaves the loop around the body.
func genBreaks(n *genNode) bool {
	if n == nil || n.kind == "while" || n.kind == "do" || n.kind == "for" || n.kind == "each" || n.kind == "switch" {
		return false
	}
	return n.kind == "break" || slices.ContainsFunc(n.parts, genBreaks)
}

// choose writes a switch statement with groups that can fall through, or a
// switch expression whose rules yield.
func (g *gen) choose(value bool) *genNode {
	g.budget--
	n := &genNode{kind: "switch", flag: value}
	mark := len(g.scope)
	loops, breaks, yields, taken := g.loops, g.breaks, g.yields, g.taken
	defer func() {
		g.loops, g.breaks, g.yields, g.taken, g.scope = loops, breaks, yields, taken, g.scope[:mark]
	}()
	count := 1 + g.r.IntN(3)
	if value {
		g.loops, g.breaks, g.yields = 0, 0, 1
		for i := range count {
			rule := &genNode{kind: "case", flag: i == count-1}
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
	for i := range count {
		group := &genNode{kind: "case", flag: i == count-1 && g.chance(50)}
		for range 1 + g.r.IntN(3) {
			if len(group.parts) > 0 && genEnds(group.parts[len(group.parts)-1]) {
				break
			}
			group.parts = append(group.parts, g.statement())
		}
		n.parts = append(n.parts, group)
		// Java keeps the names for the next group, but without a value.
		g.taken = append(g.taken, g.scope[mark:]...)
		g.scope = g.scope[:mark]
	}
	return n
}

func newGenProgram(seed uint64) []*genMethod {
	r := rand.New(rand.NewPCG(seed, 760))
	var methods []*genMethod
	for i := range max(0, r.IntN(4)-1) {
		g := &gen{r: r, scope: []genName{{"x", 1}, {"y", 2}}, slots: 2, methods: methods, budget: 3, helper: true, calls: 1000 * (i + 1)}
		m := &genMethod{name: fmt.Sprintf("m%d", i), overridable: r.IntN(8) == 0}
		m.body = g.block(2)
		if !genEnds(m.body) {
			m.body.parts = append(m.body.parts, &genNode{kind: "return", parts: []*genNode{{kind: "name", name: "x", slot: 1}}})
		}
		methods = append(methods, m)
	}
	g := &gen{r: r, scope: []genName{{"a", 1}, {"b", 2}}, slots: 2, methods: methods, budget: 7}
	return append(methods, &genMethod{body: g.block(5)})
}
