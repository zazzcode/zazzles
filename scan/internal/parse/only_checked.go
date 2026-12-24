package parse

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// MarkOnlyChecked sets OnlyChecked on each guarded path of shell text whose
// value arrives unchanged and is read on its way by the path's own controls
// only. A helper, a lookup, a declared type, a middleware or another branch can
// be the real protection, so everything that is not known leaves the mark off.
// Without a shell a check of a part can be all that is needed ('/' in a name).
func MarkOnlyChecked(u *analysis.CandidateUse, scan *CommandGuardScan, root *sitter.Node) {
	if !slices.ContainsFunc(u.Command.Paths, func(p analysis.CommandPath) bool { return p.Protection == "guarded" }) {
		return
	}
	derived, functions := scan.Derived(u.Dependencies), map[uint]*functionNames{}
	for i := range u.Command.Paths {
		p := &u.Command.Paths[i]
		if p.Protection != "guarded" || p.Operand != analysis.CommandSlotShell && !u.Command.JoinedShellText {
			continue
		}
		dep := u.Dependencies[p.Dependency]
		t := valueTrace{scan: scan, source: dep.Source.Span, names: map[string]bool{}, functions: functions, known: map[uintptr]bool{}, held: map[string]heldValue{}, done: map[string]bool{}, turned: map[valueScope][]*sitter.Node{}}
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
		p.OnlyChecked = ok && t.arrives(scan.call.ChildByFieldName("arguments"), valueScope{scan.Scope, scan.call.EndByte()}, nil, false) && t.entersPlainly() && t.nothingElseReads() && !t.readElsewhere(u.Context)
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
	turned    map[valueScope][]*sitter.Node // see passed
	origin    *heldValue                    // where the value enters
}

// functionNames indexes one function in one pass, so the time of a trace does
// not grow with the product of its steps and the length of the function.
type functionNames struct {
	defined map[string]definition
	used    map[string][]*sitter.Node
	calls   []*sitter.Node
	ifs     []*sitter.Node
	inner   map[uintptr]bool         // the names inside a nested function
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
	name   string
	keys   []string
	origin bool
}

func (t *valueTrace) text(n *sitter.Node) string { return t.scan.lang.text(n) }

func (t *valueTrace) hold(name string, in valueScope, keys []string, origin bool) {
	h := heldValue{in, name, keys, origin}
	t.held[fmt.Sprint(in.node.StartByte(), in.end, name, keys)] = h
	if origin {
		t.origin = &h
	}
}

var joiningOperators = regexp.MustCompile(`^(?:\+|\|\||\?\?|or)$`)

// textCall and textMethod keep every character a shell reads. A project's own
// function can have the name of the method.
var textCall = regexp.MustCompile(`^(?:String|str)$`)
var textMethod = regexp.MustCompile(`^(?:trim|strip)(?:\(\))?$`)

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
		t.known[n.Id()] = true
		t.hold(t.text(n), in, keys, origin)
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
			return textCall.MatchString(t.text(fn)) && args.NamedChildCount() == 1 && t.arrives(args.NamedChild(0), in, keys, origin)
		}
		if base, method := t.field(fn); args != nil && args.NamedChildCount() == 0 && textMethod.MatchString(method) {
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
		switches := true
		for i := uint(0); i < args.NamedChildCount(); i++ {
			value := args.NamedChild(i).ChildByFieldName("value")
			switches = switches && args.NamedChild(i).Kind() == "keyword_argument" && (value.Kind() == "true" || value.Kind() == "false")
		}
		if switches {
			return base, method + "()"
		}
		for i := uint(0); i < args.NamedChildCount(); i++ {
			// Any other argument, such as a converter, can check the value.
			if k := args.NamedChild(i).Kind(); k != "string" && (i == 0 || k != "none") {
				return nil, ""
			}
		}
		if method == "get" {
			return base, strings.Trim(t.text(args.NamedChild(0)), "'\"")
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
	f := &functionNames{map[string]definition{}, map[string][]*sitter.Node{}, nil, nil, map[uintptr]bool{}, map[uintptr]*sitter.Node{}}
	t.functions[node.StartByte()] = f
	body := node.ChildByFieldName("body")
	if body == nil {
		return f
	}
	t.eachNode(body, nil, false, func(n, parent *sitter.Node, inner bool) {
		f.parent[n.Id()] = parent
		if isValueName(n, parent) {
			f.used[t.text(n)] = append(f.used[t.text(n)], n)
			f.inner[n.Id()] = inner
		}
		var to, from *sitter.Node
		switch n.Kind() {
		case "call_expression", "call", "new_expression":
			f.calls = append(f.calls, n)
		case "if_statement":
			f.ifs = append(f.ifs, n)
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
	p, i := t.findParameter(in.node, name)
	if p == nil {
		return false
	}
	if int(p.StartByte()) == t.source.StartByte && int(p.EndByte()) == t.source.EndByte {
		t.hold(name, in, keys, true)
		return t.text(p) == name || len(keys) == 0 && textParameter.MatchString(t.text(p))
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

func (t *valueTrace) findParameter(function *sitter.Node, name string) (*sitter.Node, uint) {
	params := function.ChildByFieldName("parameters")
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		if p := params.NamedChild(i); t.text(parameterName(p)) == name {
			return p, i
		}
	}
	return nil, 0
}

func parameterName(p *sitter.Node) *sitter.Node {
	for p.Kind() != "identifier" && p.NamedChildCount() > 0 {
		p = p.NamedChild(0)
	}
	return p
}

// textParameter is a parameter that is declared as a text or not at all,
// plainParameter one whose declaration can check only itself.
var textParameter = regexp.MustCompile(`^\w+(?:\s*:\s*(?:str(?:\s*\|\s*None)?|Optional\[str\]|string))?(?:\s*=\s*(?:'[^']*'|"[^"]*"|None))?$`)
var plainParameter = regexp.MustCompile(`^\w+(?:\s*:\s*(?:int|float|bool))?(?:\s*=\s*(?:\d+|None|True|False))?$`)

// entersPlainly reports that nothing outside the function's own statements can
// check the value where it enters. A declared type, a default that is a call
// and a dependency in the signature can. A request that is not handed to the
// function is open to every call in it, so there every call must be known.
func (t *valueTrace) entersPlainly() bool {
	if t.origin == nil {
		return false
	}
	params := t.origin.node.ChildByFieldName("parameters")
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		call := false
		t.eachNode(p, nil, false, func(n, _ *sitter.Node, _ bool) {
			call = call || n.Kind() == "call" || n.Kind() == "call_expression"
		})
		declared := strings.HasPrefix(p.Kind(), "typed_") || p.Kind() == "default_parameter"
		if call || declared && !textParameter.MatchString(t.text(p)) && !plainParameter.MatchString(t.text(p)) {
			return false
		}
	}
	if p, _ := t.findParameter(t.origin.node, t.origin.name); p != nil {
		return true
	}
	for _, h := range t.held {
		passed := t.passed(h.valueScope)
		for _, call := range t.function(h.node).calls {
			if call.EndByte() < h.end && !nodeInAny(call, passed) && !t.knownCall(call, h.node) {
				return false
			}
		}
	}
	return true
}

// knownCall accepts a conversion and a reading of an object that is traced.
func (t *valueTrace) knownCall(call, function *sitter.Node) bool {
	fn := call.ChildByFieldName("function")
	if fn != nil && fn.Kind() == "identifier" {
		return textCall.MatchString(t.text(fn))
	}
	base, key := t.field(call)
	for base != nil && base.Kind() != "identifier" {
		if inner, _ := t.field(base); inner != nil {
			base = inner
			continue
		}
		// str(value).strip(): the inner call is judged on its own.
		return textMethod.MatchString(key)
	}
	return base != nil && slices.ContainsFunc(t.scopes(function), func(h heldValue) bool { return h.name == t.text(base) })
}

func (t *valueTrace) scopes(function *sitter.Node) []heldValue {
	var out []heldValue
	for _, h := range t.held {
		if h.node.StartByte() == function.StartByte() {
			out = append(out, h)
		}
	}
	return out
}

// passed lists the code that cannot be another protection: the controls of the
// path, tests that a value exists or has a type, and what a request does that
// such a test turns away.
func (t *valueTrace) passed(in valueScope) []*sitter.Node {
	if done, ok := t.turned[in]; ok {
		return done
	}
	passed := slices.Clone(t.controls)
	for _, n := range t.function(in.node).ifs {
		condition, then := n.ChildByFieldName("condition"), n.ChildByFieldName("consequence")
		if condition == nil || then == nil || !nodeInAny(condition, t.controls) && !t.existence(condition) {
			continue
		}
		passed = append(passed, condition)
		if (then.EndByte() < in.end || then.StartByte() > in.end) && t.scan.lang.Exits(then) {
			passed = append(passed, then)
		}
	}
	t.turned[in] = passed
	return passed
}

// existence reports a condition that asks only whether a value is there or is a
// text, or which method a request has. Any call, lookup or other comparison can
// be the protection.
func (t *valueTrace) existence(n *sitter.Node) bool {
	kind := n.Kind()
	switch kind {
	case "parenthesized_expression", "not_operator", "unary_expression", "boolean_operator", "binary_expression", "comparison_operator":
	default:
		return t.traced(n)
	}
	each := func(test func(*sitter.Node) bool) (all, any bool) {
		all = n.NamedChildCount() > 0
		for i := uint(0); i < n.NamedChildCount(); i++ {
			ok := test(n.NamedChild(i))
			all, any = all && ok, any || ok
		}
		return all, any
	}
	operator := n.ChildByFieldName("operator")
	if kind == "comparison_operator" || kind == "binary_expression" && !strings.Contains("&&||", t.text(operator)) {
		all, _ := each(func(c *sitter.Node) bool {
			return t.traced(c) || nothing(c) || c.Kind() == "string" || c.Kind() == "unary_expression" && t.existence(c)
		})
		_, plain := each(func(c *sitter.Node) bool {
			_, key := t.field(c)
			return nothing(c) || key == "method" || c.Kind() == "unary_expression"
		})
		return all && plain
	}
	all, _ := each(t.existence)
	return all
}

func nothing(n *sitter.Node) bool {
	return n.Kind() == "none" || n.Kind() == "null" || n.Kind() == "undefined"
}

// traced reports a name of the trace, itself or with literal keys.
func (t *valueTrace) traced(n *sitter.Node) bool {
	for n != nil && n.Kind() != "identifier" {
		base, key := t.field(n)
		if strings.HasSuffix(key, "()") {
			return false
		}
		n = base
	}
	return n != nil && (t.names[t.text(n)] || t.origin != nil && t.text(n) == t.origin.name)
}

func nodeInAny(n *sitter.Node, list []*sitter.Node) bool {
	return slices.ContainsFunc(list, func(c *sitter.Node) bool {
		return c.StartByte() <= n.StartByte() && n.EndByte() <= c.EndByte()
	})
}

// nothingElseReads looks for each held name in the body of its function. Code
// inside a nested function can run at any time, wherever it stands.
func (t *valueTrace) nothingElseReads() bool {
	for _, h := range t.held {
		f, passed := t.function(h.node), t.passed(h.valueScope)
		for _, n := range f.used[h.name] {
			if (n.StartByte() < h.end || f.inner[n.Id()]) && !t.known[n.Id()] && !nodeInAny(n, passed) && !t.otherField(n, h, f.parent) {
				return false
			}
		}
	}
	return true
}

// otherField reports the reading of one other field with a literal key. The
// object that holds the fields, read as a whole, is no other field, and neither
// is the value's own key in a second view of the same request.
func (t *valueTrace) otherField(n *sitter.Node, h heldValue, parent map[uintptr]*sitter.Node) bool {
	depth, last := 0, ""
	for len(h.keys) > 0 && last != h.keys[len(h.keys)-1] {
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
		depth, last, n = depth+1, key, access
	}
	return (depth > 1 || depth == 1 && (!h.origin || last == "method")) && !slices.Contains(h.keys, last) && !strings.HasSuffix(last, "()")
}

// plainCall is a route or an application that is created with literals, and with
// middleware by name. A call, a dependency or a path in a constant can check.
var plainCall = regexp.MustCompile(`^[\w.$]+\((?:\s*(?:'',?|[\w.$]+,?|\w+\s*=\s*(?:''|\d+|True|False|\[(?:'',?\s*)*\]),?))*\s*\);?$`)
var literalText = regexp.MustCompile("'[^']*'|\"[^\"]*\"|`[^`$]*`")

// plainPath is a segment of a route path without a pattern of its own.
var plainPath = regexp.MustCompile("/:?[\\w.-]*(['\"`/])")

// readElsewhere reports recorded code outside the functions of the trace, such
// as a middleware or the route itself, that names the field, or that uses the
// request for anything but one field of another part of it.
func (t *valueTrace) readElsewhere(context []analysis.Evidence) bool {
	fields, request := []string{regexp.QuoteMeta(t.origin.name)}, regexp.MustCompile(`\b`+regexp.QuoteMeta(t.origin.name)+`\b`)
	for i, key := range t.origin.keys {
		// The first key names a part of the request (query, body), the others the value.
		if i == 0 {
			fields = nil
		}
		if i > 0 || len(t.origin.keys) == 1 {
			fields = append(fields, regexp.QuoteMeta(key))
		}
	}
	word := regexp.MustCompile(`\b(?:` + strings.Join(fields, "|") + `)\b`)
	for _, e := range context {
		text, separate := t.outside(e)
		if e.Kind == "receiver_binding" || strings.HasSuffix(e.Kind, "registration") && e.Kind != "middleware_registration" {
			call := literalText.ReplaceAllString(text, "''")
			// A route that is a file, not a call, has nothing outside the handler.
			if strings.Contains(call, "(") && (!plainCall.MatchString(call) || e.Kind != "receiver_binding" && !strings.Contains(call, "(''")) {
				return true
			}
		}
		text = plainPath.ReplaceAllString(plainPath.ReplaceAllString(text, "$1"), "$1")
		if word.MatchString(text) {
			return true
		}
		uses := request.FindAllStringIndex(text, -1)
		if separate && len(uses) == 0 && len(t.origin.keys) > 0 && (strings.Contains(e.Kind, "callable") || strings.Contains(e.Kind, "handler")) {
			return true
		}
		for _, use := range uses {
			if len(t.origin.keys) > 0 && !twoFields.MatchString(text[use[1]:]) {
				return true
			}
		}
	}
	return false
}

var twoFields = regexp.MustCompile(`^(?:\.method\b|(?:\??\.\w+|\[['"][\w-]+['"]\]){2})`)

// outside returns the part of recorded code that stands outside the functions
// of the trace, and whether that is all of it.
func (t *valueTrace) outside(e analysis.Evidence) (string, bool) {
	text, separate := e.Text, true
	for _, h := range t.held {
		start, end := int(h.node.StartByte())-e.Span.StartByte, int(h.node.EndByte())-e.Span.StartByte
		if e.Span.File != t.source.File || end <= 0 || start >= e.Span.EndByte-e.Span.StartByte {
			continue
		}
		separate = false
		if start <= 0 {
			return "", false
		}
		if start < len(text) {
			text = text[:start] + strings.Repeat(" ", min(end, len(text))-start) + text[min(end, len(text)):]
		}
	}
	return text, separate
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

// eachNode visits n and all nodes below it; inner is set inside a nested function.
func (t *valueTrace) eachNode(n, parent *sitter.Node, inner bool, visit func(n, parent *sitter.Node, inner bool)) {
	visit(n, parent, inner)
	inner = inner || t.scan.lang.Function(n)
	for i := uint(0); i < n.NamedChildCount(); i++ {
		t.eachNode(n.NamedChild(i), n, inner, visit)
	}
}
