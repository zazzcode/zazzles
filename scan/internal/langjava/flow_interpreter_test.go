package langjava

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

const (
	genInputA = 1 << iota
	genInputB
	genInputC // The witness.
)

// The place of the witness beside the variables, which count from 1. A field has 0.
const genWitness = -1

// genRun runs a program once. Every condition takes the next choice.
type genRun struct {
	methods []*genMethod
	choices []int
	widths  []int
	next    int
	random  *rand.Rand
	work    int
	later   bool // A second round of some loop has begun.
	// The run took a way that Java does not take, and that the walk need not know to
	// be closed.
	unreal bool
	// The run gave a loop test the answer that it does not have. The walk must go this
	// way too, because its one round stands for every round.
	otherAnswer bool
	fixedLoop   int // The rounds of a loop that a real run began behind a test that the source fixes.
	asserts     int // Whether assertions run: not chosen yet, off or on.
	path        []int
	arrived     map[string]genArrival // Per path and argument.
}

// genArrival holds inputs. A record must have those that arrive, and those that are
// walked: they arrive in one round when a loop test can have either answer. It can also have
// those that only arrive on a way that the walk need not know to be closed.
type genArrival struct{ any, once, walked, allowed int }

// genStop ends a run that is too long to finish.
type genStop struct{}

func (r *genRun) choose(n int) int {
	if r.work++; r.work > 4000 {
		panic(genStop{})
	}
	if r.next == len(r.choices) {
		c := 0
		if r.random != nil {
			c = r.random.IntN(n)
		}
		r.choices, r.widths = append(r.choices, c), append(r.widths, n)
	}
	r.next++
	return r.choices[r.next-1]
}

type genFrame struct {
	*genRun
	env   map[int]int
	nums  [3]int32
	try   int
	given int // The value of a return or yield on its way.
}

// eval gives the inputs that a value holds. It returns "throw" when a switch or a
// method in it ends that way, and "endless" when a loop in it goes on past the bound.
func (f *genFrame) eval(n *genNode) (value int, how string) {
	switch n.kind {
	case "name":
		return f.env[n.slot], ""
	case "literal":
		return 0, ""
	case "test":
		return f.choose(2), ""
	case "compare":
		real := 0
		if f.compare(n) {
			real = 1
		}
		if n.loop {
			given := (real + f.choose(2)) % 2
			f.otherAnswer = f.otherAnswer || given != real
			return given, ""
		}
		return f.answer(n.settled, real, 2), ""
	case "set compare":
		f.nums[n.slot] = f.number(n.parts[0])
		return f.answer(false, map[bool]int{true: 1}[genCompare(n.name, f.nums[n.slot], f.number(n.parts[1]))], 2), ""
	case "?":
		test, how := f.eval(n.parts[0])
		if how != "" {
			return 0, how
		}
		return f.eval(n.parts[2-test])
	case "&&", "||":
		left, how := f.eval(n.parts[0])
		if how != "" || (left == 1) == (n.kind == "||") {
			return left, how
		}
		return f.eval(n.parts[1])
	case "!":
		v, how := f.eval(n.parts[0])
		return 1 - v, how
	case "instanceof":
		yes := f.choose(2)
		if yes == 1 {
			f.env[n.slot] = f.env[n.parts[0].slot]
		}
		return yes, ""
	case "=", "= null":
		v, how := f.eval(n.parts[1])
		if how != "" {
			return 0, how
		}
		f.env[n.parts[0].slot] = v
		if f.try > 0 && f.choose(2) == 1 {
			return 0, "throw" // The walk lets an exception follow every assignment.
		}
		if n.kind == "= null" {
			return f.choose(2), ""
		}
		return v, ""
	case "switch":
		how := f.run(n)
		if how == "yield" {
			return f.given, ""
		}
		return 0, how
	}
	var values []int
	for _, p := range n.parts {
		v, how := f.eval(p)
		if how != "" {
			return 0, how
		}
		values, value = append(values, v), value|v
	}
	if n.kind == "invoke" {
		f.path = append(f.path, n.id)
		inner := &genFrame{genRun: f.genRun, env: map[int]int{genWitness: f.env[genWitness], 1: values[0], 2: values[1]}, try: f.try}
		m := f.methods[slices.IndexFunc(f.methods, func(m *genMethod) bool { return m.name == n.name })]
		if n.count != nil {
			inner.nums[genCounter] = f.number(n.count)
		}
		how := inner.run(m.body)
		f.path = f.path[:len(f.path)-1]
		if how == "throw" || how == "endless" {
			if m.overridable && f.choose(2) == 1 {
				return 0, "" // The method of a subclass can return.
			}
			return 0, how
		}
		return inner.given, ""
	}
	return value, ""
}

// run gives how a statement ends: "" when the next one runs.
func (f *genFrame) run(n *genNode) string {
	if n == nil {
		return ""
	}
	// Inside a try, any statement can fail before or after its effect.
	fail := 0
	if f.try > 0 && n.kind != "block" {
		fail = f.choose(3)
	}
	if fail == 1 {
		return "throw"
	}
	how := f.effect(n)
	if n.label != "" && n.kind != "break" && how == "break "+n.label {
		how = ""
	}
	if fail == 2 && (how == "" || how == "yield" || how == "return") {
		return "throw" // Such as a call around an assignment.
	}
	return how
}

func (f *genFrame) sequence(parts []*genNode) string {
	for _, p := range parts {
		if how := f.run(p); how != "" {
			return how
		}
	}
	return ""
}

func (f *genFrame) effect(n *genNode) string {
	switch n.kind {
	case "block":
		return f.sequence(n.parts)
	case "declare number":
		f.nums[n.slot] = f.number(n.parts[0])
	case "change":
		f.change(n)
	case "declare":
		v, how := f.eval(n.parts[0])
		f.env[n.slot] = v
		return how
	case "assign":
		slot := n.parts[0].slot
		before := f.env[slot]
		v, how := f.eval(n.parts[1])
		if how == "" {
			if n.flag {
				v |= before
			}
			f.env[slot] = v
		}
		return how
	case "drop value":
		_, how := f.eval(n.parts[0])
		return how
	case "assert":
		if f.asserts == 0 {
			f.asserts = 1 + f.choose(2)
		}
		if f.asserts == 1 {
			return ""
		}
		test, how := f.eval(n.parts[0])
		if how != "" || test == 1 {
			return how
		}
		if len(n.parts) > 1 {
			if _, how := f.eval(n.parts[1]); how != "" {
				return how
			}
		}
		return "throw"
	case "drop":
		_, how := f.eval(n.parts[0])
		return how
	case "mark":
		values := make([]int, len(n.parts))
		for i, p := range n.parts {
			v, how := f.eval(p)
			if how != "" {
				return how
			}
			values[i] = v
		}
		for i, v := range append(values, f.env[genWitness]) {
			key := genKey(append(slices.Clone(f.path), n.id), i)
			seen := f.arrived[key]
			seen.allowed |= v
			if !f.unreal && !f.later {
				seen.walked |= v
			}
			if !f.unreal && !f.otherAnswer {
				seen.any |= v
				if !f.later {
					seen.once |= v
				}
			}
			f.arrived[key] = seen
		}
	case "if":
		test, how := f.eval(n.parts[0])
		if how != "" {
			return how
		}
		return f.run(n.parts[2-test])
	case "while", "do", "for", "each":
		return f.loop(n)
	case "try":
		f.try++
		how := f.run(n.parts[0])
		if how == "throw" && n.parts[1] != nil {
			how = f.run(n.parts[1])
		}
		f.try--
		if how == "endless" {
			return how // Nothing after it runs, also not the finally block.
		}
		given := f.given
		if last := f.run(n.parts[2]); last != "" {
			return last
		}
		f.given = given
		return how
	case "switch":
		return f.pick(n)
	case "return", "yield":
		f.given = 0
		if len(n.parts) == 1 {
			v, how := f.eval(n.parts[0])
			if how != "" {
				return how
			}
			f.given = v
		}
		return n.kind
	case "throw", "break", "continue":
		return strings.TrimSpace(n.kind + " " + n.label)
	case "updates":
		for _, p := range n.parts {
			if p.kind == "use" {
				test, _ := f.eval(p.parts[0])
				if test == 1 {
					if how := f.effect(p.parts[1]); how != "" {
						return how
					}
				}
			} else if _, how := f.eval(p); how != "" {
				return how
			}
		}
	}
	return ""
}

func (f *genFrame) pick(n *genNode) string {
	at := 0
	if n.selector == nil {
		at = f.choose(len(n.parts) + 1)
	} else {
		// The label of a group is its place, but a default arm has none.
		at = int(f.number(n.selector) & 3)
		if at >= len(n.parts) || n.parts[at].flag {
			at = len(n.parts)
		}
		at = f.answer(n.settled, at, len(n.parts)+1)
	}
	if at == len(n.parts) {
		at-- // No case fits. Only a default arm runs then.
		if !n.parts[at].flag {
			return ""
		}
	}
	groups := n.parts[at:]
	if n.flag {
		groups = groups[:1]
	}
	for _, group := range groups {
		if how := f.sequence(group.parts); how != "" {
			if how == "break" {
				return ""
			}
			return how
		}
	}
	return ""
}

func (f *genFrame) loop(n *genNode) string {
	body, test, head, update := n.parts[0], n.parts[1], n.parts[2], n.parts[3]
	var items [2]int
	if n.kind == "each" {
		for i, p := range head.parts {
			v, how := f.eval(p)
			if how != "" {
				return how
			}
			items[i] = v
		}
	} else if head != nil {
		if how := f.effect(head); how != "" {
			return how
		}
	}
	fixed := false
	if test != nil {
		genVisit(test, func(p *genNode) { fixed = fixed || p.loop && p.fixed })
	}
	for round := range 3 {
		f.later = f.later || round > 0
		if fixed && !f.unreal && !f.otherAnswer {
			f.fixedLoop = max(f.fixedLoop, round+1)
		}
		if n.kind == "each" {
			if round == 2 {
				return ""
			}
			if f.choose(2) == 0 {
				return "" // The walk does not know how many elements there are.
			}
			f.env[n.slot] = items[f.choose(2)] // Nor does it know the order.
		} else if n.kind != "do" {
			if v, how := f.eval(test); how != "" || v == 0 {
				return how
			}
		}
		switch how := f.run(body); how {
		case "", "continue", "continue " + n.label:
		case "break":
			return ""
		default:
			return how
		}
		if update != nil {
			if how := f.effect(update); how != "" {
				return how
			}
		}
		if n.kind == "do" {
			if v, how := f.eval(test); how != "" || v == 0 {
				return how
			}
		}
	}
	return "endless" // More rounds than the bound.
}

func genKey(path []int, argument int) string { return fmt.Sprint(path, argument) }

// genArrivals runs a program with every choice, or with many random ones when
// there are too many. The second result says that it saw every run, and the third how
// many rounds of a loop with a fixed test it began.
func genArrivals(methods []*genMethod, seed uint64) (arrived map[string]genArrival, all bool, fixedLoop int) {
	const limit = 120
	r := &genRun{methods: methods, arrived: map[string]genArrival{}}
	complete := true
	once := func() {
		defer func() {
			if cause := recover(); cause != nil {
				if _, ok := cause.(genStop); !ok {
					panic(cause)
				}
				complete = false
			}
		}()
		r.next, r.work, r.later, r.unreal, r.otherAnswer, r.asserts, r.path = 0, 0, false, false, false, 0, nil
		f := &genFrame{genRun: r, env: map[int]int{genWitness: genInputC, 1: genInputA, 2: genInputB}}
		f.run(methods[len(methods)-1].body)
	}
	for range limit {
		once()
		// The next run differs in the last choice that has another answer.
		last := r.next - 1
		for last >= 0 && r.choices[last] == r.widths[last]-1 {
			last--
		}
		if last < 0 {
			return r.arrived, complete, r.fixedLoop
		}
		r.choices, r.widths = r.choices[:last+1], r.widths[:last+1]
		r.choices[last]++
	}
	r.random = rand.New(rand.NewPCG(seed, 1))
	for range limit {
		r.choices, r.widths = nil, nil
		once()
	}
	return r.arrived, false, r.fixedLoop
}

// answer is what a test on numbers gives. When the walk need not know the numbers,
// each other answer is tried too, on a way that is not real.
func (f *genFrame) answer(settled bool, real, width int) int {
	if settled {
		return real
	}
	given := (real + f.choose(width)) % width // The first choice is the real one.
	f.unreal = f.unreal || given != real
	return given
}

func (f *genFrame) compare(n *genNode) bool {
	return genCompare(n.name, f.number(n.parts[0]), f.number(n.parts[1]))
}

func genCompare(operator string, a, b int32) bool {
	switch operator {
	case "<":
		return a < b
	case ">":
		return a > b
	case "<=":
		return a <= b
	case ">=":
		return a >= b
	case "==":
		return a == b
	case "!=":
		return a != b
	}
	panic(operator)
}

// number computes with the int of Java, which is the int32 of Go but for the count
// of a shift.
func (f *genFrame) number(n *genNode) int32 {
	switch n.kind {
	case "number":
		return f.nums[n.slot]
	case "unknown number":
		return []int32{0, 1, 200}[f.choose(3)]
	case "integer":
		if n.name == "'A'" {
			return 65
		}
		v, err := strconv.ParseInt(n.name, 0, 32)
		if err != nil {
			panic(err)
		}
		return int32(v)
	}
	return genCompute(n.name, f.number(n.parts[0]), f.number(n.parts[1]))
}

func genCompute(operator string, a, b int32) int32 {
	count := uint(b & 31)
	switch operator {
	case "+":
		return a + b
	case "-":
		return a - b
	case "*":
		return a * b
	case "/":
		return a / b
	case "%":
		return a % b
	case "&":
		return a & b
	case "|":
		return a | b
	case "^":
		return a ^ b
	case "<<":
		return a << count
	case ">>":
		return a >> count
	case ">>>":
		return int32(uint32(a) >> count)
	}
	panic(operator)
}

func (f *genFrame) change(n *genNode) {
	held := &f.nums[n.slot]
	switch n.name {
	case "++":
		*held++
	case "--":
		*held--
	case "=":
		*held = f.number(n.parts[0])
	default:
		*held = genCompute(n.name[:1], *held, f.number(n.parts[0]))
	}
}
