package parse

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// MarkOnlyChecked sets OnlyChecked on each guarded command path whose value arrives
// unchanged and is read on its way by the path's own controls only. A helper,
// a lookup, a stored result or another branch that reads the value can be the
// real protection, so any reading that is not known leaves the mark off.
func MarkOnlyChecked(u *analysis.CandidateUse, scan *CommandGuardScan, root *sitter.Node) {
	if !slices.ContainsFunc(u.Command.Paths, func(p analysis.CommandPath) bool { return p.Protection == "guarded" }) {
		return
	}
	derived, functions := scan.Derived(u.Dependencies), map[uint]*functionNames{}
	for i := range u.Command.Paths {
		p := &u.Command.Paths[i]
		if p.Protection != "guarded" {
			continue
		}
		dep := u.Dependencies[p.Dependency]
		t := valueTrace{scan: scan, source: dep.Source.Span, names: map[string]bool{}, functions: functions, known: map[uintptr]bool{}, held: map[string]heldValue{}, done: map[string]bool{}}
		for _, name := range derived[p.Dependency] {
			t.names[name] = true
		}
		ok := dep.Source.Span.File == u.Sink.Span.File
		for _, c := range p.Controls {
			at := u.Context[c].Span
			n := NodeAt(root, at.StartByte, at.EndByte)
			if n != nil && n.Kind() == "if_statement" {
				// Only the test is the control: a later branch is another reader.
				n = n.ChildByFieldName("condition")
			}
			ok = ok && n != nil && at.File == u.Sink.Span.File
			t.controls = append(t.controls, n)
		}
		p.OnlyChecked = ok && t.arrives(scan.call.ChildByFieldName("arguments"), valueScope{scan.Scope, scan.call.EndByte()}, nil, false) && t.nothingElseReads() && !t.readElsewhere(u.Context)
	}
}

// valueTrace follows one value from the command back to its origin and keeps
// where it was held.
type valueTrace struct {
	scan   *CommandGuardScan
	source analysis.Span
	names  map[string]bool

	controls  []*sitter.Node
	known     map[uintptr]bool // the places the trace itself went through
	held      map[string]heldValue
	done      map[string]bool
	functions map[uint]*functionNames
}

// functionNames indexes one function in one pass, so the time of a trace does
// not grow with the product of its steps and the length of the function.
type functionNames struct {
	defined map[string]definition
	used    map[string][]*sitter.Node
	parent  map[uintptr]*sitter.Node // Node.Parent searches from the root each time
}

// definition is the last one of a name; key is set for { name } = value.
type definition struct {
	target, value *sitter.Node
	key           string
}

// valueScope is a function up to the position where the value leaves it.
type valueScope struct {
	node *sitter.Node
	end  uint
}

// heldValue is a name that holds the value, itself or under the last of keys.
type heldValue struct {
	valueScope
	name string
	keys []string
}

func (t *valueTrace) text(n *sitter.Node) string { return t.scan.lang.text(n) }

func (t *valueTrace) hold(n *sitter.Node, in valueScope, keys []string) {
	t.known[n.Id()] = true
	t.held[fmt.Sprint(in.node.StartByte(), in.end, t.text(n), keys)] = heldValue{in, t.text(n), keys}
}

var joiningOperators = regexp.MustCompile(`^(?:\+|\|\||\?\?|or)$`)

// sameText are the calls that keep every character a shell reads.
var sameText = regexp.MustCompile(`^(?:String|str|trim|strip)$`)

// arrives reports an expression that hands the value on unchanged, alone or
// joined with other text. keys are the fields still to be read from n; origin
// says that the origin was already met. An unknown expression hands nothing on.
func (t *valueTrace) arrives(n *sitter.Node, in valueScope, keys []string, origin bool) bool {
	if n == nil {
		return false
	}
	origin = origin || int(n.StartByte()) == t.source.StartByte && int(n.EndByte()) == t.source.EndByte
	switch n.Kind() {
	case "identifier":
		if !origin && (!t.names[t.text(n)] || !t.defined(t.text(n), in, keys)) {
			return false
		}
		t.hold(n, in, keys)
		return true
	case "parenthesized_expression", "as_expression", "non_null_expression", "await_expression", "await":
		return t.arrives(n.NamedChild(0), in, keys, origin)
	case "template_substitution", "interpolation":
		return n.NamedChildCount() == 1 && t.arrives(n.NamedChild(0), in, keys, origin)
	case "keyword_argument":
		return t.arrives(n.ChildByFieldName("value"), in, keys, origin)
	case "binary_expression", "binary_operator", "boolean_operator":
		if !joiningOperators.MatchString(t.text(n.ChildByFieldName("operator"))) {
			return false
		}
		return t.anyArrives(n, in, keys)
	case "arguments", "argument_list", "array", "list", "template_string", "string":
		return t.anyArrives(n, in, keys)
	case "call_expression", "call":
		fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
		if fn != nil && args != nil && fn.Kind() == "identifier" {
			return sameText.MatchString(t.text(fn)) && args.NamedChildCount() == 1 && t.arrives(args.NamedChild(0), in, keys, origin)
		}
		if base, method := t.field(fn); args != nil && args.NamedChildCount() == 0 && sameText.MatchString(method) {
			return t.arrives(base, in, keys, origin)
		}
	}
	base, key := t.field(n)
	if key == "length" || strings.HasSuffix(key, "()") && !origin {
		return false
	}
	return t.arrives(base, in, append([]string{key}, keys...), origin)
}

func (t *valueTrace) anyArrives(n *sitter.Node, in valueScope, keys []string) bool {
	found := false
	for i := uint(0); i < n.NamedChildCount(); i++ {
		found = t.arrives(n.NamedChild(i), in, keys, false) || found
	}
	return found
}

// field reads one access with a literal key: x.key, x['key'], x.get('key', …)
// and, as the key "name()", x.name(). A position or a computed key is none.
func (t *valueTrace) field(n *sitter.Node) (base *sitter.Node, key string) {
	if n == nil {
		return nil, ""
	}
	first := func(fields ...string) *sitter.Node {
		for _, f := range fields {
			if c := n.ChildByFieldName(f); c != nil {
				return c
			}
		}
		return nil
	}
	switch n.Kind() {
	case "member_expression", "attribute":
		return n.ChildByFieldName("object"), t.text(first("property", "attribute"))
	case "subscript_expression", "subscript":
		if index := first("index", "subscript"); index != nil && index.Kind() == "string" {
			return first("object", "value"), strings.Trim(t.text(index), "'\"")
		}
	case "call_expression", "call":
		base, method := t.field(n.ChildByFieldName("function"))
		args := n.ChildByFieldName("arguments")
		if base == nil || args == nil {
			return nil, ""
		}
		if args.NamedChildCount() == 0 {
			return base, method + "()"
		}
		if key := args.NamedChild(0); method == "get" && key.Kind() == "string" {
			return base, strings.Trim(t.text(key), "'\"")
		}
	}
	return nil, ""
}

// defined accepts a name through whose definition the value arrives. A second
// definition is one more reading of the name, so it leaves the mark off.
func (t *valueTrace) defined(name string, in valueScope, keys []string) bool {
	id := fmt.Sprint(in.node.StartByte(), name, keys)
	if result, ok := t.done[id]; ok {
		return result
	}
	t.done[id] = false
	d, ok := t.function(in.node).defined[name]
	if !ok {
		t.done[id] = t.parameter(name, in, keys)
		return t.done[id]
	}
	t.known[d.target.Id()] = true
	if d.key != "" {
		keys = append([]string{d.key}, keys...)
	}
	t.done[id] = t.arrives(d.value, in, keys, false)
	return t.done[id]
}

// function reads the definitions and the uses of all names in one function.
func (t *valueTrace) function(node *sitter.Node) *functionNames {
	if f := t.functions[node.StartByte()]; f != nil {
		return f
	}
	f := &functionNames{map[string]definition{}, map[string][]*sitter.Node{}, map[uintptr]*sitter.Node{}}
	t.functions[node.StartByte()] = f
	body := node.ChildByFieldName("body")
	if body == nil {
		return f
	}
	eachNode(body, nil, func(n, parent *sitter.Node) {
		f.parent[n.Id()] = parent
		if isValueName(n, parent) {
			f.used[t.text(n)] = append(f.used[t.text(n)], n)
		}
		var to, from *sitter.Node
		switch n.Kind() {
		case "variable_declarator":
			to, from = n.ChildByFieldName("name"), n.ChildByFieldName("value")
		case "assignment", "assignment_expression":
			to, from = n.ChildByFieldName("left"), n.ChildByFieldName("right")
		}
		if to == nil {
			return
		}
		if to.Kind() == "identifier" {
			f.defined[t.text(to)] = definition{to, from, ""}
		}
		for i := uint(0); to.Kind() == "object_pattern" && i < to.NamedChildCount(); i++ {
			if c := to.NamedChild(i); c.Kind() == "shorthand_property_identifier_pattern" {
				f.defined[t.text(c)] = definition{c, from, t.text(c)}
			}
		}
	})
	return f
}

// parameter accepts a parameter that is the origin, and one of a local helper
// whose only call site hands the value on.
func (t *valueTrace) parameter(name string, in valueScope, keys []string) bool {
	params := in.node.ChildByFieldName("parameters")
	if params == nil {
		return false
	}
	for i := uint(0); i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		target := p
		for target.Kind() != "identifier" && target.NamedChildCount() > 0 {
			target = target.NamedChild(0)
		}
		if target.Kind() != "identifier" || t.text(target) != name {
			continue
		}
		if int(p.StartByte()) == t.source.StartByte && int(p.EndByte()) == t.source.EndByte {
			return true
		}
		if in.node.StartByte() != t.scan.Scope.StartByte() || len(t.scan.sites) != 1 {
			return false
		}
		site := t.scan.sites[0]
		args := site.ChildByFieldName("arguments")
		if args == nil {
			return false
		}
		return t.arrives(args.NamedChild(i), valueScope{t.scan.lang.Scope(site), site.EndByte()}, keys, false)
	}
	return false
}

// nothingElseReads looks for each held name in the body of its function.
func (t *valueTrace) nothingElseReads() bool {
	for _, h := range t.held {
		f := t.function(h.node)
		for _, n := range f.used[h.name] {
			if n.StartByte() < h.end && !t.known[n.Id()] && !t.inControl(n) && !t.harmless(n, h.keys, f.parent) {
				return false
			}
		}
	}
	return true
}

func (t *valueTrace) inControl(n *sitter.Node) bool {
	return slices.ContainsFunc(t.controls, func(c *sitter.Node) bool {
		return c.StartByte() <= n.StartByte() && n.EndByte() <= c.EndByte()
	})
}

// readElsewhere reports recorded code outside the functions of the trace, such
// as a middleware of the route, that names the field the value comes from.
func (t *valueTrace) readElsewhere(context []analysis.Evidence) bool {
	for _, h := range t.held {
		field := h.name
		if len(h.keys) > 0 {
			field = h.keys[len(h.keys)-1]
		}
		word := regexp.MustCompile(`\b` + regexp.QuoteMeta(field) + `\b`)
		for _, e := range context {
			if !t.inTrace(e.Span) && word.MatchString(e.Text) {
				return true
			}
		}
	}
	return false
}

// inTrace reports code that shares text with a function of the trace.
func (t *valueTrace) inTrace(at analysis.Span) bool {
	for _, h := range t.held {
		if at.File == t.source.File && at.StartByte < int(h.node.EndByte()) && int(h.node.StartByte()) < at.EndByte {
			return true
		}
	}
	return false
}

// harmless reports a plain test that the value exists, and the reading of
// another field of the object that holds it. The value's own key under another
// object, such as a second view of the same request, is no other field.
func (t *valueTrace) harmless(n *sitter.Node, keys []string, parent map[uintptr]*sitter.Node) bool {
	other := false
	for len(keys) > 0 {
		access := parent[n.Id()]
		if access == nil {
			break
		}
		if call := parent[access.Id()]; call != nil {
			if fn := call.ChildByFieldName("function"); fn != nil && fn.Id() == access.Id() {
				access = call
			}
		}
		base, key := t.field(access)
		if base == nil || base.Id() != n.Id() {
			break
		}
		if key == keys[len(keys)-1] {
			other, n = false, access
			break
		}
		other, n = !slices.Contains(keys, key) && !strings.HasSuffix(key, "()"), access
	}
	return other || isPresenceTest(n, parent)
}

// isPresenceTest reports a condition that is nothing but n or its negation.
func isPresenceTest(n *sitter.Node, parent map[uintptr]*sitter.Node) bool {
	for p := parent[n.Id()]; p != nil; n, p = p, parent[p.Id()] {
		if c := p.ChildByFieldName("condition"); c != nil && c.Id() == n.Id() {
			return true
		}
		switch p.Kind() {
		case "parenthesized_expression", "unary_expression", "not_operator":
		default:
			return false
		}
	}
	return false
}

// isValueName excludes the name of an attribute and of a keyword argument.
func isValueName(n, parent *sitter.Node) bool {
	switch n.Kind() {
	case "shorthand_property_identifier":
		return true
	case "identifier":
		if parent == nil {
			return true
		}
		field := parent.ChildByFieldName(map[string]string{"attribute": "attribute", "keyword_argument": "name"}[parent.Kind()])
		return field == nil || field.Id() != n.Id()
	}
	return false
}

func eachNode(n, parent *sitter.Node, visit func(n, parent *sitter.Node)) {
	visit(n, parent)
	for i := uint(0); i < n.NamedChildCount(); i++ {
		eachNode(n.NamedChild(i), n, visit)
	}
}
