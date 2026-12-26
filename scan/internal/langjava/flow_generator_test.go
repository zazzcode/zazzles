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
	name    string
	slot    int
	pattern bool
}

// A gen knows which names Java has in scope, so that it writes legal bodies.
type gen struct {
	r       *rand.Rand
	scope   []genName
	taken   []genName // In scope and without a value.
	gone    []string  // Names that ended. Each of them is a field again.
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
	return genName{name: name, slot: g.slots}, true
}

// close ends the scope of a body.
func (g *gen) close(mark int) {
	for _, n := range g.scope[mark:] {
		g.gone = append(g.gone, n.name)
	}
	g.scope = g.scope[:mark]
}

// field gives a name of the class. One that a body has just ended is the most
// interesting.
func (g *gen) field() *genNode {
	name := genNames[g.r.IntN(len(genNames))]
	if len(g.gone) > 0 && g.chance(80) {
		name = g.gone[len(g.gone)-1]
	}
	if slices.ContainsFunc(slices.Concat(g.scope, g.taken), func(n genName) bool { return n.name == name }) {
		return &genNode{kind: "literal"}
	}
	return &genNode{kind: "name", name: name}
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
	case pick < 46:
		return g.variable()
	case pick < 52:
		return &genNode{kind: "literal"}
	case pick < 62:
		return g.field()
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
	g.close(mark)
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
			v.pattern = true
			return &genNode{kind: "instanceof", name: v.name, slot: v.slot, parts: []*genNode{g.variable()}}, []genName{v}, nil
		}
	case pick < 75:
		return &genNode{kind: "= null", parts: []*genNode{g.variable(), g.expression(0)}}, nil, nil
	}
	return &genNode{kind: "test"}, nil, nil
}

func newGenProgram(seed uint64) []*genMethod {
	r := rand.New(rand.NewPCG(seed, 760))
	var methods []*genMethod
	for i := range max(0, r.IntN(4)-1) {
		g := &gen{r: r, scope: []genName{{name: "x", slot: 1}, {name: "y", slot: 2}}, slots: 2, methods: methods, budget: 3, helper: true, calls: 1000 * (i + 1)}
		m := &genMethod{name: fmt.Sprintf("m%d", i), overridable: r.IntN(8) == 0}
		m.body = g.block(2)
		if !genEnds(m.body) {
			m.body.parts = append(m.body.parts, &genNode{kind: "return", parts: []*genNode{{kind: "name", name: "x", slot: 1}}})
		}
		methods = append(methods, m)
	}
	g := &gen{r: r, scope: []genName{{name: "a", slot: 1}, {name: "b", slot: 2}}, slots: 2, methods: methods, budget: 7}
	return append(methods, &genMethod{body: g.block(5)})
}
