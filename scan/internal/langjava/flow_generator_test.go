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
	sign  string // In front of the ++ or -- of a change.
	label string // Of a loop, a switch statement or a block, and of a jump to one.
	// The number that a switch selects by. Without one it asks the port.
	selector *genNode
	// The source fixes the answer of this test, so the walk has to know it.
	settled bool
	// It decides alone or with others whether a loop goes on. The walk settles no such
	// test, also when the source fixes its answer.
	loop, fixed bool
	// The number that a call gives to a method that calls itself.
	count *genNode
}

type genMethod struct {
	name        string
	overridable bool
	recursive   bool // It has a number more, and calls itself with the next one.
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
	labels  []genLabel // That a jump can name here.
	labeled int
	helper  bool
}

type genLabel struct {
	name string
	loop bool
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
	n := &genNode{kind: "invoke", name: m.name, id: id, parts: []*genNode{g.expression(depth - 1), g.expression(depth - 1)}}
	if m.recursive {
		n.count = &genNode{kind: "integer", name: g.pick([]string{"0", "1", "2"})}
	}
	return n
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
	case pick < 72:
		return &genNode{kind: "= null", parts: []*genNode{g.variable(), g.expression(0)}}, nil, nil
	case pick < 90:
		return g.compare(), nil, nil
	}
	return &genNode{kind: "test"}, nil, nil
}

// Every method has two numbers of its own, and one that calls itself a counter. They stand beside its variables, which
// hold inputs.
var (
	genNumbers   = []string{"i", "j", "k"}
	genIntegers  = []string{"0", "1", "2", "7", "42", "86", "106", "196", "200", "500", "2147483647", "0x7f", "'A'"}
	genComputes  = []string{"+", "-", "*", "&", "|", "^", "<<", ">>", ">>>"}
	genCompares  = []string{"<", ">", "<=", ">=", "==", "!="}
	genChanges   = []string{"=", "+=", "-=", "*=", "++", "--"}
	genDivisions = []string{"/", "%"}
	genSigns     = []string{"", "-", "(byte) ", "", "~", "+", "(int) -"}
)

// The place of the counter of a method that calls itself.
const genCounter = 2

// recurse puts a call behind a test on the counter, which a run reaches only when it
// counted that far, and a call of the method itself with the next number.
func (g *gen) recurse(m *genMethod) {
	counter := &genNode{kind: "number", slot: genCounter}
	last := g.r.IntN(6)
	when := func(operator string, then *genNode) *genNode {
		limit := &genNode{kind: "integer", name: fmt.Sprint(last)}
		return &genNode{kind: "if", parts: []*genNode{{kind: "compare", name: operator, parts: []*genNode{counter, limit}}, {kind: "block", parts: []*genNode{then}}, nil}}
	}
	mark := when("==", g.mark(&genNode{kind: "name", name: "x", slot: 1}))
	g.calls++
	again := &genNode{kind: "invoke", name: m.name, id: g.calls, parts: []*genNode{{kind: "name", name: "x", slot: 1}, {kind: "name", name: "y", slot: 2}}}
	again.count = &genNode{kind: "compute", name: "+", parts: []*genNode{counter, {kind: "integer", name: "1"}}}
	m.body.parts = append([]*genNode{mark, when("<", &genNode{kind: "drop value", parts: []*genNode{again}})}, m.body.parts...)
}

func (g *gen) pick(names []string) string { return names[g.r.IntN(len(names))] }

func (g *gen) integer() *genNode { return &genNode{kind: "integer", name: g.pick(genIntegers)} }

func (g *gen) held() *genNode { return &genNode{kind: "number", slot: g.r.IntN(genCounter)} }

func (g *gen) number(depth int) *genNode {
	pick := g.r.IntN(100)
	switch {
	case depth > 0 && pick < 35:
		return &genNode{kind: "compute", name: g.pick(genComputes), parts: []*genNode{g.number(depth - 1), g.number(depth - 1)}}
	case depth > 0 && pick < 43:
		by := &genNode{kind: "integer", name: g.pick([]string{"2", "7", "42"})}
		return &genNode{kind: "compute", name: g.pick(genDivisions), parts: []*genNode{g.number(depth - 1), by}}
	case pick < 70:
		return g.held()
	case pick < 74:
		return &genNode{kind: "unknown number"}
	}
	return g.integer()
}

// compare has a variable on one side. Java refuses the code behind a test that has
// only literals when it cannot run.
func (g *gen) compare() *genNode {
	parts := []*genNode{g.held(), g.number(2)}
	if g.chance(50) {
		slices.Reverse(parts)
	}
	return &genNode{kind: "compare", name: g.pick(genCompares), parts: parts}
}

func (g *gen) change() *genNode {
	n := &genNode{kind: "change", name: g.pick(genChanges), slot: g.r.IntN(genCounter)}
	if n.name != "++" && n.name != "--" {
		n.parts = []*genNode{g.number(1)}
	} else {
		// Java applies the ++ first, whatever stands in front of the name.
		n.sign = genSigns[(g.calls+g.slots)%len(genSigns)]
	}
	return n
}

// declareNumbers puts the numbers of a method in front of its body and finds the
// tests that the walk has to settle: those on literals and on numbers that have such
// a value and are never assigned.
func (g *gen) declareNumbers(body *genNode) {
	first := &genNode{kind: "declare number", slot: 0, parts: []*genNode{g.integer()}}
	second := &genNode{kind: "declare number", slot: 1, parts: []*genNode{g.integer()}}
	switch g.r.IntN(6) {
	case 0:
		first.parts[0] = &genNode{kind: "unknown number"}
	case 1:
		second.parts[0] = &genNode{kind: "compute", name: g.pick([]string{"+", "-", "*"}), parts: []*genNode{{kind: "number", slot: 0}, g.integer()}}
	}
	var assigned [2]bool
	genVisit(body, func(n *genNode) {
		if n.kind == "change" || n.kind == "set compare" {
			assigned[n.slot] = true
		}
	})
	var known [3]bool // Never the counter.
	settled := func(n *genNode) bool {
		open := false
		genVisit(n, func(p *genNode) {
			open = open || p.kind == "unknown number" || p.kind == "number" && !known[p.slot]
		})
		return !open
	}
	for i, declared := range []*genNode{first, second} {
		known[i] = !assigned[i] && settled(declared.parts[0])
	}
	genVisit(body, func(n *genNode) {
		if n.kind == "while" || n.kind == "do" || n.kind == "for" {
			genLoopTest(n.parts[1])
		}
	})
	genVisit(body, func(n *genNode) {
		n.fixed = n.kind == "compare" && settled(n) || n.selector != nil && settled(n.selector)
		n.settled = n.fixed && !n.loop
	})
	body.parts = append([]*genNode{first, second}, body.parts...)
}

// genLoopTest marks the comparisons that a loop test consists of.
func genLoopTest(n *genNode) {
	switch n.kind {
	case "compare":
		n.loop = true
	case "&&", "||", "!":
		for _, p := range n.parts {
			genLoopTest(p)
		}
	}
}

func genVisit(n *genNode, see func(*genNode)) {
	if n == nil {
		return
	}
	see(n)
	genVisit(n.selector, see)
	for _, p := range n.parts {
		genVisit(p, see)
	}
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
		if m.recursive = r.IntN(5) == 0; m.recursive {
			g.recurse(m)
		}
		g.declareNumbers(m.body)
		methods = append(methods, m)
	}
	g := &gen{r: r, scope: []genName{{name: "a", slot: 1}, {name: "b", slot: 2}}, slots: 2, methods: methods, budget: 7}
	body := g.block(5)
	g.declareNumbers(body)
	return append(methods, &genMethod{body: body})
}
