package langjs

import (
	"regexp"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// What a request value can be when it reaches a database package operation.
//
// The judge answers in one pass. In a measured run it acted on a fact that
// stated the consequence for the value's type ("it can be any JSON value") and
// did not act on facts that left that last step to it ("the check neither
// returns nor throws"). These facts state the shape a value can have at the
// call, or what a helper on its way does to keys, where the syntax settles it:
//
//   - a value of the JSON request body that reaches the call by reads and
//     assignments only, with no check that stops the request and no conversion;
//   - a value that passes through a helper that removes keys that begin with $
//     (at the top level only, or at every depth), or through a JSON.parse
//     reviver that removes such keys or builds regular expressions;
//   - the output of a closed zod object schema of primitive fields;
//   - a lookup in a constant object of literals, guarded by an own-key test,
//     with a literal fallback;
//   - a computed key that is one of the string literals the code lists;
//   - the operand of $in or $nin.
//
// A fact describes the value; it never says whether the call is safe.

var dollarKeyTest = regexp.MustCompile(`!\s*[A-Za-z_$][\w$]*\.startsWith\(\s*['"]\$['"]\s*\)|[A-Za-z_$][\w$]*\[0\]\s*!==?\s*['"]\$['"]|[A-Za-z_$][\w$]*\.startsWith\(\s*['"]\$['"]\s*\)\s*\?\s*undefined`)

var requestBody = regexp.MustCompile(`^[A-Za-z_$][\w$]*\.body\b`)

// plainKinds are transfers that move a value without changing it.
var plainKinds = map[string]bool{"expression": true, "field_projection": true, "assignment": true, "property_read": true, "parameter_binding": true, "await": true}

func (s *moduleSet) valueShapeFacts(hm *sourceModule, prior []*sitter.Node, located bool, sm *sourceModule, call, site *sitter.Node, values []operandValue) []operandFact {
	var out []operandFact
	if hm != nil && located {
		out = append(out, s.bodyValueFacts(hm, prior, site, values)...)
	}
	out = append(out, s.helperKeyFacts(values)...)
	if hm != nil {
		var filters []operandValue
		for _, v := range values {
			if !wholeData(sm, call, v) {
				filters = append(filters, v)
			}
		}
		out = append(out, s.schemaFacts(hm, filters)...)
		out = append(out, s.lookupFacts(values)...)
	}
	out = append(out, literalKeyFacts(sm, call)...)
	if site != nil && hm != nil && site.Id() != call.Id() {
		out = append(out, literalKeyFacts(hm, site)...)
	}
	out = append(out, s.setOperandFacts(values)...)
	return out
}

// bodyValueFacts: a JSON body value that reaches the call unchanged and that no
// earlier check that stops the request tests can be any JSON value.
func (s *moduleSet) bodyValueFacts(m *sourceModule, prior []*sitter.Node, site *sitter.Node, values []operandValue) []operandFact {
	var out []operandFact
	for _, v := range values {
		if !requestBody.MatchString(v.dep.Source.Text) || len(v.names) == 0 || v.converted() {
			continue
		}
		plain := true
		for _, t := range v.dep.Transfers {
			text := strings.TrimSpace(t.Text)
			if t.Kind == "conditional_value" && s.objectChoice(t) {
				continue
			}
			if !plainKinds[t.Kind] || comparedOperand(text) != "" || strings.HasPrefix(text, "$in:") || strings.HasPrefix(text, "$nin:") || strings.HasPrefix(text, "$literal:") {
				plain = false
				break
			}
		}
		if !plain {
			continue
		}
		tested := false
		for _, st := range prior {
			for _, test := range stoppingTests(m, st) {
				for _, name := range v.names {
					for _, use := range mentions(m, test, name) {
						tested = tested || !emptinessTest(m, use, test)
					}
				}
			}
		}
		if tested || reassigned(m, prior, v.names) {
			continue
		}
		out = append(out, operandFact{m, site, "`" + v.label + "` is a value of the JSON request body that reaches the call through reads and assignments only, with no conversion; no earlier check that stops the request tests its type (a test of whether it is empty does not): it can be any JSON value, an object or an array included."})
	}
	return out
}

// objectChoice reports a conditional transfer that chooses between two object
// literals: the value stays itself inside the chosen object.
func (s *moduleSet) objectChoice(t analysis.Evidence) bool {
	m := s.modules[t.Span.File]
	if m == nil {
		return false
	}
	n := parseNodeAt(m, t.Span.StartByte, t.Span.EndByte)
	if n == nil || n.Kind() != "ternary_expression" {
		return false
	}
	a, b := unwrapParens(n.ChildByFieldName("consequence")), unwrapParens(n.ChildByFieldName("alternative"))
	return a != nil && b != nil && a.Kind() == "object" && b.Kind() == "object"
}

// emptinessTest reports a use of a value in a test that only asks whether it
// is empty: !x, x == null, x === undefined. Objects and arrays pass such a test.
func emptinessTest(m *sourceModule, use, test *sitter.Node) bool {
	p := use.Parent()
	for p != nil && p.Kind() == "parenthesized_expression" {
		p = p.Parent()
	}
	if p == nil {
		return false
	}
	switch p.Kind() {
	case "unary_expression":
		return strings.HasPrefix(p.Utf8Text(m.src), "!")
	case "binary_expression":
		op := p.ChildByFieldName("operator")
		if op == nil {
			return false
		}
		other := p.ChildByFieldName("right")
		if other != nil && other.Id() == use.Id() {
			other = p.ChildByFieldName("left")
		}
		switch op.Utf8Text(m.src) {
		case "==", "===", "!=", "!==":
			t := other.Utf8Text(m.src)
			return t == "null" || t == "undefined"
		case "||", "&&":
			return true // the value itself used as a condition
		}
	case "if_statement":
		return true
	}
	return p.Id() == test.Id()
}

// reassigned reports a prior statement that assigns one of names again, so the
// value at the call may not be the one read. A try whose catch neither stops
// the request nor assigns the name still lets the value read through.
func reassigned(m *sourceModule, prior []*sitter.Node, names []string) bool {
	for _, st := range prior {
		for _, name := range names {
			if !assigns(m, st, name) {
				continue
			}
			if st.Kind() == "try_statement" {
				h := st.ChildByFieldName("handler")
				if h != nil && h.ChildByFieldName("body") != nil && !exitsBlock(m, h.ChildByFieldName("body")) && !assigns(m, h, name) && st.ChildByFieldName("finalizer") == nil {
					continue
				}
			}
			return true
		}
	}
	return false
}

// stoppingTests are the tests of if statements in n, at any depth outside
// nested functions, whose consequence returns or throws, and of the try
// statements' catch blocks: any of them may stop the request for a value.
func stoppingTests(m *sourceModule, n *sitter.Node) []*sitter.Node {
	var out []*sitter.Node
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		switch x.Kind() {
		case "arrow_function", "function_expression", "function", "function_declaration":
			return
		case "if_statement":
			if test, cons := x.ChildByFieldName("condition"), x.ChildByFieldName("consequence"); test != nil && cons != nil && exitsBlock(m, cons) {
				out = append(out, test)
			}
			if alt := x.ChildByFieldName("alternative"); alt != nil {
				// An else that stops leaves the request only when the test holds.
				if test := x.ChildByFieldName("condition"); test != nil && exitsBlock(m, alt) {
					out = append(out, test)
				}
			}
		case "switch_statement":
			if v := x.ChildByFieldName("value"); v != nil {
				out = append(out, v)
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(n)
	return out
}

// functionNode returns the function a resolved definition names.
func functionNode(n *sitter.Node) *sitter.Node {
	for i := 0; n != nil && i < 4; i++ {
		switch n.Kind() {
		case "function_declaration", "function_expression", "function", "arrow_function", "method_definition":
			return n
		case "variable_declarator":
			n = n.ChildByFieldName("value")
			continue
		case "identifier":
			n = n.Parent()
			continue
		}
		return nil
	}
	return nil
}

// resolveFunction resolves the callee or argument node to a function of the
// repository: a local or module function, or one imported from another module.
func (s *moduleSet) resolveFunction(m *sourceModule, n *sitter.Node) (*sourceModule, *sitter.Node) {
	if n == nil || n.Kind() != "identifier" {
		return nil, nil
	}
	if f := functionNode(n); f != nil {
		return m, f
	}
	for _, r := range s.resolveRefs(m, n, nil, 0) {
		if f := functionNode(r.n); f != nil {
			return r.m, f
		}
	}
	return nil, nil
}

func functionName(m *sourceModule, f *sitter.Node) string {
	if id := f.ChildByFieldName("name"); id != nil {
		return id.Utf8Text(m.src)
	}
	if d := f.Parent(); d != nil && d.Kind() == "variable_declarator" {
		if id := d.ChildByFieldName("name"); id != nil {
			return id.Utf8Text(m.src)
		}
	}
	return ""
}

// keyFilter describes a function that rebuilds an object without keys that
// begin with $: whether it calls itself on nested values.
func keyFilter(m *sourceModule, f *sitter.Node) (filters, recursive bool) {
	body := f.ChildByFieldName("body")
	if body == nil {
		return false, false
	}
	text := body.Utf8Text(m.src)
	if !strings.Contains(text, "Object.entries(") || !strings.Contains(text, "Object.fromEntries(") || !strings.Contains(text, ".filter(") || !dollarKeyTest.MatchString(text) {
		return false, false
	}
	name := functionName(m, f)
	return true, name != "" && callsName(m, body, name)
}

// helperKeyFacts reads the helpers and revivers a value passes through.
func (s *moduleSet) helperKeyFacts(values []operandValue) []operandFact {
	var out []operandFact
	seen := map[*sitter.Node]bool{}
	for _, v := range values {
		for _, t := range v.dep.Transfers {
			m := s.modules[t.Span.File]
			if m == nil {
				continue
			}
			n := parse.NodeAt(m.tree.RootNode(), t.Span.StartByte, t.Span.EndByte)
			if n == nil {
				continue
			}
			var fm *sourceModule
			var f *sitter.Node
			reviver := false
			switch t.Kind {
			case "call_argument_dependency":
				if n.Kind() != "call_expression" {
					continue
				}
				fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
				if fn == nil || args == nil {
					continue
				}
				if fn.Utf8Text(m.src) == "JSON.parse" && nativeCall(m, n, "JSON.parse") {
					if a := namedArgs(args); len(a) == 2 {
						fm, f = s.resolveFunction(m, a[1])
						reviver = true
					}
				} else if fn.Kind() == "identifier" {
					fm, f = s.resolveFunction(m, fn)
				}
			case "parameter_binding":
				for p := n.Parent(); p != nil; p = p.Parent() {
					if fn := functionNode(p); fn != nil {
						fm, f = m, fn
						break
					}
				}
			}
			if f == nil || seen[f] {
				continue
			}
			seen[f] = true
			name := functionName(fm, f)
			if name == "" {
				name = "the function"
			} else {
				name = "`" + name + "`"
			}
			body := f.ChildByFieldName("body")
			if body == nil {
				continue
			}
			if reviver {
				text := body.Utf8Text(fm.src)
				if strings.Contains(text, "new RegExp(") {
					out = append(out, operandFact{fm, f, "The JSON.parse reviver " + name + " (line " + lineOf(f) + ") can return `new RegExp(...)`: the parsed value can hold regular expression objects, which MongoDB matches as patterns where a value is compared."})
				}
				if dollarKeyTest.MatchString(text) && strings.Contains(text, "undefined") {
					out = append(out, operandFact{fm, f, "JSON.parse calls the reviver " + name + " (line " + lineOf(f) + ") for every key at every depth of the parsed value, and a key for which it returns undefined is deleted: " + name + " returns undefined for keys that begin with $, so none is left at any depth."})
				}
				continue
			}
			if filters, recursive := keyFilter(fm, f); filters {
				if recursive {
					out = append(out, operandFact{fm, f, name + " (line " + lineOf(f) + ") rebuilds objects without keys that begin with $ and calls itself on every remaining value: no key that begins with $ is left at any depth; strings, numbers and booleans pass unchanged."})
				} else {
					out = append(out, operandFact{fm, f, name + " (line " + lineOf(f) + ") removes keys that begin with $ from the top-level object only: the values of the other keys, nested objects with their own $ keys included, pass unchanged."})
				}
			}
		}
	}
	return out
}

// zodTypes are the zod constructors of primitive values.
var zodTypes = map[string]string{"string": "a string", "number": "a number", "boolean": "a boolean", "bigint": "a bigint", "date": "a Date"}

// zodChecks are zod methods that refine or default a value without changing
// its type to something else.
var zodChecks = map[string]bool{"min": true, "max": true, "length": true, "trim": true, "toLowerCase": true, "toUpperCase": true, "email": true, "url": true, "uuid": true, "cuid": true,
	"regex": true, "startsWith": true, "endsWith": true, "includes": true, "int": true, "positive": true, "negative": true, "nonnegative": true, "nonpositive": true, "finite": true,
	"gt": true, "gte": true, "lt": true, "lte": true, "multipleOf": true, "nonempty": true, "optional": true, "nullable": true, "nullish": true, "default": true, "describe": true, "refine": true}

// zodField returns the type of a zod field schema of primitives, or "".
func zodField(m *sourceModule, z string, n *sitter.Node) string {
	n = unwrapParens(n)
	for n.Kind() == "call_expression" {
		fn := n.ChildByFieldName("function")
		if fn == nil || fn.Kind() != "member_expression" {
			return ""
		}
		obj, prop := fn.ChildByFieldName("object"), memberName(m, fn)
		root := obj.Utf8Text(m.src)
		if root == z || root == z+".coerce" {
			if t, ok := zodTypes[prop]; ok {
				return t
			}
			args := n.ChildByFieldName("arguments")
			switch prop {
			case "literal":
				if a := namedArgs(args); len(a) == 1 && (a[0].Kind() == "string" || a[0].Kind() == "number" || a[0].Kind() == "true" || a[0].Kind() == "false") {
					return "the literal " + a[0].Utf8Text(m.src)
				}
			case "enum":
				if a := namedArgs(args); len(a) == 1 && a[0].Kind() == "array" {
					for _, el := range namedArgs(a[0]) {
						if el.Kind() != "string" {
							return ""
						}
					}
					return "one of " + strings.Join(strings.Fields(a[0].Utf8Text(m.src)), " ")
				}
			case "union":
				if a := namedArgs(args); len(a) == 1 && a[0].Kind() == "array" {
					var types []string
					for _, el := range namedArgs(a[0]) {
						t := zodField(m, z, el)
						if t == "" {
							return ""
						}
						types = append(types, t)
					}
					return strings.Join(types, " or ")
				}
			}
			return ""
		}
		if !zodChecks[prop] {
			return ""
		}
		n = obj
	}
	return ""
}

// schemaFacts: a value that is the data of a closed zod object schema of
// primitive fields has only those keys, each a primitive.
func (s *moduleSet) schemaFacts(m *sourceModule, values []operandValue) []operandFact {
	var out []operandFact
	for _, v := range values {
		found := -1
		for i, t := range v.dep.Transfers {
			if t.Kind == "validated_parse" && t.Span.File == m.file {
				found = i
			}
		}
		if found < 0 {
			continue
		}
		if updateData(v) {
			// In update data the keys name the fields that change. The request
			// chooses which of the listed fields it sends, so a statement that the
			// value has only listed primitive keys says less than the call does.
			continue
		}
		vp := v.dep.Transfers[found]
		if !strings.HasSuffix(v.label, ".data") && !strings.Contains(vp.Text, ".parse(") {
			continue
		}
		call := parseNodeAt(m, vp.Span.StartByte, vp.Span.EndByte)
		if call == nil || call.Kind() != "call_expression" {
			continue
		}
		fn := call.ChildByFieldName("function")
		if fn == nil || fn.Kind() != "member_expression" {
			continue
		}
		method := memberName(m, fn)
		if method != "safeParse" && method != "parse" {
			continue
		}
		schemaID := fn.ChildByFieldName("object")
		if schemaID == nil || schemaID.Kind() != "identifier" {
			continue
		}
		decl := topConst(m, schemaID.Utf8Text(m.src))
		if decl == nil {
			continue
		}
		value := unwrapParens(decl.ChildByFieldName("value"))
		zname := ""
		for name, imp := range m.imports {
			if imp.module == "zod" && (imp.name == "z" || imp.name == "default" || imp.name == "*") {
				zname = name
			}
		}
		if zname == "" || value == nil {
			continue
		}
		// z.object({...}) with optional .strict(); passthrough and catchall keep unknown keys.
		obj := value
		if obj.Kind() == "call_expression" {
			if f := obj.ChildByFieldName("function"); f != nil && f.Kind() == "member_expression" && memberName(m, f) == "strict" {
				obj = f.ChildByFieldName("object")
			}
		}
		if obj.Kind() != "call_expression" {
			continue
		}
		f := obj.ChildByFieldName("function")
		if f == nil || f.Utf8Text(m.src) != zname+".object" {
			continue
		}
		a := namedArgs(obj.ChildByFieldName("arguments"))
		if len(a) != 1 || a[0].Kind() != "object" {
			continue
		}
		var fields []string
		ok := true
		for i := uint(0); i < a[0].NamedChildCount() && ok; i++ {
			p := a[0].NamedChild(i)
			if p.Kind() != "pair" {
				ok = false
				break
			}
			k, val := p.ChildByFieldName("key"), p.ChildByFieldName("value")
			t := zodField(m, zname, val)
			if k == nil || t == "" {
				ok = false
				break
			}
			fields = append(fields, "`"+strings.Trim(k.Utf8Text(m.src), "'\"")+"`: "+t)
		}
		if !ok || len(fields) == 0 {
			continue
		}
		sort.Strings(fields)
		out = append(out, operandFact{m, decl, "`" + v.label + "` is the output of the zod schema `" + schemaID.Utf8Text(m.src) + "` (line " + lineOf(decl) + ") after a successful `" + method + "`: `" + zname + ".object` keeps only the keys it lists and drops unknown keys, so the value has only these keys, each a primitive: " + strings.Join(fields, "; ") + "."})
	}
	return out
}

func parseNodeAt(m *sourceModule, start, end int) *sitter.Node {
	return parse.NodeAt(m.tree.RootNode(), start, end)
}

var updateOperatorOperand = regexp.MustCompile(`^\$(set|setOnInsert|inc|mul|min|max|push|addToSet|pull|pullAll|unset|rename|currentDate)\s*:`)

// updateData reports a value that reaches an update operator's operand, or
// that is passed whole as the update, replacement or stored document.
func updateData(v operandValue) bool {
	for _, t := range v.dep.Transfers {
		if updateOperatorOperand.MatchString(strings.TrimSpace(t.Text)) {
			return true
		}
	}
	return false
}

// wholeData reports a value passed whole as the update, replacement or stored
// document of the call.
func wholeData(m *sourceModule, call *sitter.Node, v operandValue) bool {
	fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
	if fn == nil || args == nil || fn.Kind() != "member_expression" {
		return false
	}
	first := 1
	switch memberName(m, fn) {
	case "updateOne", "updateMany", "findOneAndUpdate", "update", "replaceOne", "findOneAndReplace":
	case "insertOne", "insertMany", "insert":
		first = 0
	default:
		return false
	}
	for i, a := range namedArgs(args) {
		if i >= first && i <= 1 && (a.Utf8Text(m.src) == v.label || v.named(a.Utf8Text(m.src))) {
			return true
		}
	}
	return false
}

// topConst returns the declarator of a module-level const of name.
func topConst(m *sourceModule, name string) *sitter.Node {
	root := m.tree.RootNode()
	for i := uint(0); i < root.NamedChildCount(); i++ {
		st := root.NamedChild(i)
		if st.Kind() == "export_statement" {
			if d := st.ChildByFieldName("declaration"); d != nil {
				st = d
			}
		}
		if st.Kind() != "lexical_declaration" || !strings.HasPrefix(st.Utf8Text(m.src), "const") {
			continue
		}
		for j := uint(0); j < st.NamedChildCount(); j++ {
			d := st.NamedChild(j)
			if d.Kind() != "variable_declarator" {
				continue
			}
			if id := d.ChildByFieldName("name"); id != nil && id.Kind() == "identifier" && id.Utf8Text(m.src) == name {
				return d
			}
		}
	}
	return nil
}

// literalObject returns the literal values of a module-level const object of
// string, number or boolean literals that the module never writes to.
func literalObject(m *sourceModule, name string) (*sitter.Node, map[string]string) {
	d := topConst(m, name)
	if d == nil {
		return nil, nil
	}
	v := unwrapParens(d.ChildByFieldName("value"))
	if v == nil || v.Kind() != "object" {
		return nil, nil
	}
	out := map[string]string{}
	for i := uint(0); i < v.NamedChildCount(); i++ {
		p := v.NamedChild(i)
		if p.Kind() != "pair" {
			return nil, nil
		}
		k, val := p.ChildByFieldName("key"), p.ChildByFieldName("value")
		if k == nil || val == nil || (k.Kind() != "property_identifier" && k.Kind() != "string") {
			return nil, nil
		}
		switch val.Kind() {
		case "string", "number", "true", "false":
		default:
			return nil, nil
		}
		out[strings.Trim(k.Utf8Text(m.src), "'\"")] = val.Utf8Text(m.src)
	}
	// A write through the name, or a call that can change it, keeps no fact.
	if writesThrough(m, name) {
		return nil, nil
	}
	return d, out
}

// writesThrough reports an assignment, update or delete through name.x or
// name[k], or a call of Object.assign or Object.defineProperty on name.
func writesThrough(m *sourceModule, name string) bool {
	through := func(n *sitter.Node) bool {
		n = unwrapParens(n)
		if n == nil || (n.Kind() != "member_expression" && n.Kind() != "subscript_expression") {
			return false
		}
		o := unwrapParens(n.ChildByFieldName("object"))
		return o != nil && o.Kind() == "identifier" && o.Utf8Text(m.src) == name
	}
	found := false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if found {
			return
		}
		switch x.Kind() {
		case "assignment_expression", "augmented_assignment_expression":
			found = through(x.ChildByFieldName("left"))
		case "update_expression":
			found = through(x.ChildByFieldName("argument"))
		case "unary_expression":
			found = strings.HasPrefix(x.Utf8Text(m.src), "delete") && x.NamedChildCount() == 1 && through(x.NamedChild(0))
		case "call_expression":
			if fn := x.ChildByFieldName("function"); fn != nil && (fn.Utf8Text(m.src) == "Object.assign" || fn.Utf8Text(m.src) == "Object.defineProperty" || fn.Utf8Text(m.src) == "Object.setPrototypeOf") {
				if a := namedArgs(x.ChildByFieldName("arguments")); len(a) > 0 && a[0].Utf8Text(m.src) == name {
					found = true
				}
			}
		}
		for i := uint(0); i < x.NamedChildCount() && !found; i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(m.tree.RootNode())
	return found
}

// lookupFacts: a value set from C[k] behind an own-key test of C and k, with a
// literal or C.x fallback, is one of C's literal values.
func (s *moduleSet) lookupFacts(values []operandValue) []operandFact {
	var out []operandFact
	for _, v := range values {
		for _, t := range v.dep.Transfers {
			if t.Kind != "conditional_value" {
				continue
			}
			m := s.modules[t.Span.File]
			if m == nil {
				continue
			}
			n := parseNodeAt(m, t.Span.StartByte, t.Span.EndByte)
			if n == nil || n.Kind() != "ternary_expression" {
				continue
			}
			cond, cons, alt := unwrapParens(n.ChildByFieldName("condition")), unwrapParens(n.ChildByFieldName("consequence")), unwrapParens(n.ChildByFieldName("alternative"))
			if cond == nil || cons == nil || alt == nil || cond.Kind() != "call_expression" || cons.Kind() != "subscript_expression" {
				continue
			}
			args := namedArgs(cond.ChildByFieldName("arguments"))
			cf := cond.ChildByFieldName("function")
			if cf == nil || len(args) != 2 || !nativeCall(m, cond, "Object.hasOwn") {
				continue
			}
			obj, idx := cons.ChildByFieldName("object"), cons.ChildByFieldName("index")
			if obj == nil || idx == nil || obj.Utf8Text(m.src) != args[0].Utf8Text(m.src) || idx.Utf8Text(m.src) != args[1].Utf8Text(m.src) || obj.Kind() != "identifier" {
				continue
			}
			decl, lits := literalObject(m, obj.Utf8Text(m.src))
			if decl == nil || len(lits) == 0 {
				continue
			}
			fallback := ""
			switch alt.Kind() {
			case "string", "number", "true", "false":
				fallback = alt.Utf8Text(m.src)
			case "member_expression":
				if o := alt.ChildByFieldName("object"); o != nil && o.Utf8Text(m.src) == obj.Utf8Text(m.src) {
					fallback = lits[memberName(m, alt)]
				}
			}
			if fallback == "" {
				continue
			}
			set := []string{fallback}
			for _, l := range lits {
				set = append(set, l)
			}
			set = uniqueSorted(set)
			out = append(out, operandFact{m, n, "`" + v.label + "` is set by " + codeText(m, n) + " (line " + lineOf(n) + "): an own key of the constant `" + obj.Utf8Text(m.src) + "` (line " + lineOf(decl) + "), which the module never writes to, selects one of its literal values, else the fallback; the value is always one of " + strings.Join(set, ", ") + "."})
		}
	}
	return out
}

// literalKeyFacts: a computed key in an object literal argument whose
// expression is a conditional of string literals is one of those literals.
func literalKeyFacts(m *sourceModule, call *sitter.Node) []operandFact {
	args := call
	if call.Kind() == "call_expression" {
		args = call.ChildByFieldName("arguments")
	}
	if args == nil {
		return nil
	}
	var out []operandFact
	var literals func(*sitter.Node) ([]string, bool)
	literals = func(n *sitter.Node) ([]string, bool) {
		n = unwrapParens(n)
		switch n.Kind() {
		case "string":
			return []string{n.Utf8Text(m.src)}, true
		case "ternary_expression":
			a, ok1 := literals(n.ChildByFieldName("consequence"))
			b, ok2 := literals(n.ChildByFieldName("alternative"))
			return append(a, b...), ok1 && ok2
		}
		return nil, false
	}
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		switch x.Kind() {
		case "arrow_function", "function_expression", "function":
			return
		case "computed_property_name":
			if x.NamedChildCount() == 1 {
				e := unwrapParens(x.NamedChild(0))
				if e.Kind() == "ternary_expression" {
					if lits, ok := literals(e); ok {
						out = append(out, operandFact{m, x, "The computed key " + codeText(m, x) + " (line " + lineOf(x) + ") is always one of the string literals the code lists: " + strings.Join(uniqueSorted(lits), ", ") + "."})
					}
				}
			}
			return
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(args)
	return out
}

// comparedOperators take one value that MongoDB compares; an object operand is
// a document to compare, not operators.
var comparedOperators = []string{"$eq", "$ne", "$gt", "$gte", "$lt", "$lte"}

// comparedOperand returns the operator of a transfer text "$op: operand".
func comparedOperand(text string) string {
	for _, op := range comparedOperators {
		if strings.HasPrefix(text, op+":") {
			return op
		}
	}
	return ""
}

// setOperandFacts: a value used as the whole operand of $in or $nin.
func (s *moduleSet) setOperandFacts(values []operandValue) []operandFact {
	var out []operandFact
	for _, v := range values {
		reviver := false
		for _, t := range v.dep.Transfers {
			text := strings.TrimSpace(t.Text)
			if strings.HasPrefix(text, "JSON.parse(") && strings.Count(text, ",") > 0 {
				reviver = true
			}
		}
		for _, t := range v.dep.Transfers {
			text := strings.TrimSpace(t.Text)
			// A scalar comparison operand gets no sentence: the query-language note
			// already says it is a compared value, and restating it moved safe
			// answers away from data_only in a measured run. An array built in
			// code is compared element by element, which the note does not spell out.
			for _, op := range []string{"$in", "$nin"} {
				rest, ok := strings.CutPrefix(text, op+":")
				if !ok {
					continue
				}
				operand := strings.TrimSpace(rest)
				if operand != v.label && !v.named(operand) {
					continue
				}
				fact := "`" + operand + "` is the whole operand of `" + op + "`: MongoDB compares each element of the array as a value; an object element is compared as a whole document, not read as operators."
				if !reviver {
					fact += " JSON request data cannot hold a regular expression object."
				}
				m := s.modules[t.Span.File]
				if m == nil {
					continue
				}
				if n := parseNodeAt(m, t.Span.StartByte, t.Span.EndByte); n != nil {
					out = append(out, operandFact{m, n, fact})
				}
			}
		}
	}
	return out
}
