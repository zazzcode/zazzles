package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// moduleNames holds the writes of each outermost function of a module, and the
// constants of the module that hold only known text or numbers.
type moduleNames struct {
	functions []*sitter.Node
	writes    map[uint]*parse.NameWrites
	known     map[string]bool
}

func argumentNodes(call *sitter.Node) []*sitter.Node {
	var out []*sitter.Node
	args := call.ChildByFieldName("arguments")
	if args == nil {
		return nil
	}
	if args.Kind() != "arguments" {
		return []*sitter.Node{args}
	}
	for i := uint(0); i < args.NamedChildCount(); i++ {
		if c := args.NamedChild(i); c.Kind() != "comment" {
			out = append(out, c)
		}
	}
	return out
}

func (m *sourceModule) nameIndex() *moduleNames {
	if m.names == nil {
		m.names = &moduleNames{writes: map[uint]*parse.NameWrites{}, known: map[string]bool{}}
		var find func(*sitter.Node)
		find = func(n *sitter.Node) {
			for i := uint(0); i < n.NamedChildCount(); i++ {
				if c := n.NamedChild(i); isFunctionNode(c) {
					m.names.functions = append(m.names.functions, c)
				} else {
					find(c)
				}
			}
		}
		find(m.tree.RootNode())
	}
	return m.names
}

// nameWrites returns the writes of the function around n. It is nil outside of functions.
func (m *sourceModule) nameWrites(n *sitter.Node) *parse.NameWrites {
	names := m.nameIndex()
	for _, fn := range names.functions {
		if fn.StartByte() > n.StartByte() || fn.EndByte() < n.EndByte() {
			continue
		}
		w := names.writes[fn.StartByte()]
		if w == nil {
			var scope parse.NameScope
			w, scope = parse.NewNameWrites(fn)
			walk := &writeWalk{m: m}
			walk.function(fn, scope)
			w.Resolve(func(n *sitter.Node, name func(string) bool) bool {
				return m.plain(n, func(used string) bool { return name(used) || !w.Binds(used) && m.knownName(used) })
			})
			names.writes[fn.StartByte()] = w
		}
		return w
	}
	return nil
}

// knownName reports a constant of the module that is text or a number and is
// built of literals.
func (m *sourceModule) knownName(name string) bool {
	if name == "undefined" || name == "NaN" || name == "Infinity" || name == "__filename" || name == "__dirname" {
		return !moduleBinds(m, name)
	}
	names := m.nameIndex()
	known, done := names.known[name]
	if !done {
		names.known[name] = false
		value := topConstInitializer(m, name)
		known = value != nil && !m.mutable(value) && m.plain(value, m.knownName)
		names.known[name] = known
	}
	return known
}

// writeWalk lists the writes of a function for parse.NameWrites.
type writeWalk struct{ m *sourceModule }

func (w *writeWalk) text(n *sitter.Node) string {
	if n == nil {
		return ""
	}
	return n.Utf8Text(w.m.src)
}

func (w *writeWalk) function(fn *sitter.Node, s parse.NameScope) {
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		params = fn.ChildByFieldName("parameter")
	}
	x := parse.NameWrite{At: fn.StartByte(), Mutable: true}
	if params != nil && params.Kind() == "identifier" {
		w.bind(params, true, true, x, s)
	}
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		if pattern := p.ChildByFieldName("pattern"); pattern != nil {
			p = pattern
		}
		if p.Kind() == "assignment_pattern" {
			p = p.ChildByFieldName("left")
		}
		// The flow binds a plain parameter. It binds the names of a pattern only
		// for some calls.
		y := x
		y.Shadow = p.Kind() != "identifier"
		w.bind(p, true, p.Kind() == "identifier", y, s)
	}
	w.walk(fn.ChildByFieldName("body"), s)
}

// bind adds a write of each name in a target. read marks a target that the flow
// binds itself.
func (w *writeWalk) bind(target *sitter.Node, declare, read bool, x parse.NameWrite, s parse.NameScope) {
	if target == nil {
		return
	}
	x.Read = read
	switch target.Kind() {
	case "identifier", "shorthand_property_identifier_pattern":
		x.Name = w.text(target)
		if declare {
			s.Declare(x.Name)
		}
		s.Add(x)
	case "member_expression", "subscript_expression", "non_null_expression":
		x.Name, x.Object = w.root(target), true
		s.Add(x)
	case "pair_pattern":
		w.bind(target.ChildByFieldName("value"), declare, false, x, s)
	case "assignment_pattern", "object_assignment_pattern":
		x.Values = nil // the value or its default
		w.bind(target.ChildByFieldName("left"), declare, read && target.Kind() == "object_assignment_pattern", x, s)
	default:
		for i := uint(0); i < target.NamedChildCount(); i++ {
			c := target.NamedChild(i)
			w.bind(c, declare, read && target.Kind() == "object_pattern" && (c.Kind() == "shorthand_property_identifier_pattern" || c.Kind() == "object_assignment_pattern"), x, s)
		}
	}
}

func (w *writeWalk) walk(n *sitter.Node, s parse.NameScope) {
	if n == nil {
		return
	}
	x := parse.NameWrite{At: n.StartByte()}
	if isFunctionNode(n) {
		w.function(n, s.Function(n))
		return
	}
	switch n.Kind() {
	case "variable_declarator":
		name, value := n.ChildByFieldName("name"), n.ChildByFieldName("value")
		if value == nil {
			x.Number = true // let x; is undefined, which is known like a number
		} else {
			x.Values, x.Mutable = []*sitter.Node{value}, w.m.mutable(value)
		}
		if name != nil && name.Kind() != "identifier" {
			x.Shadow = true
			if requestPart(w.m, value) {
				x.Mutable = false
			}
		}
		w.bind(name, true, true, x, s)
		w.alias(value, x, s)
	case "assignment_expression", "augmented_assignment_expression":
		left, right := n.ChildByFieldName("left"), n.ChildByFieldName("right")
		x.Values, x.Mutable = []*sitter.Node{right}, w.m.mutable(right)
		plain := left != nil && (left.Kind() == "identifier" || n.Kind() == "assignment_expression" && left.Kind() != "object_pattern" && left.Kind() != "array_pattern" && left.Kind() != "non_null_expression")
		w.bind(left, false, plain, x, s)
		w.alias(right, x, s)
	case "update_expression":
		x.Number = true
		if arg := n.ChildByFieldName("argument"); arg != nil && arg.Kind() == "identifier" {
			x.Values = []*sitter.Node{arg}
			w.bind(arg, false, true, x, s)
		}
	case "for_statement", "while_statement", "do_statement":
		s = s.Loop(n)
	case "for_in_statement":
		s = s.Loop(n)
		x.Mutable = true
		if right := n.ChildByFieldName("right"); right != nil {
			x.Values = []*sitter.Node{right}
		}
		declared := n.ChildByFieldName("kind") != nil
		if declared {
			x.From, x.To = n.StartByte(), n.EndByte()
		}
		w.bind(n.ChildByFieldName("left"), false, false, x, s)
	case "try_statement":
		body := n.ChildByFieldName("body")
		w.walk(body, s.Try(n, body))
		w.walk(n.ChildByFieldName("handler"), s)
		w.walk(n.ChildByFieldName("finalizer"), s)
		return
	case "catch_clause":
		x.From, x.To, x.Mutable = n.StartByte(), n.EndByte(), true
		w.bind(n.ChildByFieldName("parameter"), false, false, x, s)
	case "call_expression":
		w.call(n, s)
	case "new_expression":
		switch w.text(n.ChildByFieldName("constructor")) {
		case "Date", "Error", "URL":
		default:
			w.alias(n.ChildByFieldName("arguments"), parse.NameWrite{At: n.EndByte()}, s)
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		w.walk(n.NamedChild(i), s)
	}
}

// readMethods do not change the object that they belong to.
var readMethods = map[string]bool{"get": true, "has": true, "at": true, "keys": true, "values": true, "entries": true, "toString": true, "slice": true, "split": true, "join": true, "replace": true,
	"includes": true, "startsWith": true, "endsWith": true, "indexOf": true, "map": true, "filter": true, "forEach": true, "find": true, "some": true, "every": true, "concat": true, "padStart": true, "padEnd": true}

// logMethod reports the name of a method that writes a log line.
func logMethod(name string) bool {
	return consoleMethods[name] || winstonMethods[name] || pinoMethods[name]
}

// call adds what a call can do to its object and its arguments.
func (w *writeWalk) call(n *sitter.Node, s parse.NameScope) {
	fn := n.ChildByFieldName("function")
	if fn == nil {
		return
	}
	method := ""
	if fn.Kind() == "member_expression" {
		method = w.text(fn.ChildByFieldName("property"))
		if values := argumentNodes(n); len(values) > 0 && !readMethods[method] && !logMethod(method) {
			s.Add(parse.NameWrite{Name: w.root(fn), At: n.EndByte(), Object: true, Values: values})
		}
	}
	name := w.text(fn)
	object, _, _ := strings.Cut(name, ".")
	switch object {
	case "JSON", "String", "Number", "Boolean", "Math", "Array", "fetch", "axios", "http", "https":
		return
	}
	if !readMethods[method] && !logMethod(method) && name != "Object.keys" && name != "Object.values" && name != "Object.entries" {
		w.alias(n.ChildByFieldName("arguments"), parse.NameWrite{At: n.EndByte()}, s)
	}
}

// alias adds a write without a value for each name whose object gets a second
// name here, or goes into a call: what happens to it there is not seen.
func (w *writeWalk) alias(n *sitter.Node, x parse.NameWrite, s parse.NameScope) {
	if n == nil {
		return
	}
	switch n.Kind() {
	case "identifier", "shorthand_property_identifier", "member_expression", "subscript_expression":
		s.Add(parse.NameWrite{Name: w.root(n), At: x.At, Object: true})
	case "pair":
		w.alias(n.ChildByFieldName("value"), x, s)
	case "arguments", "array", "object", "ternary_expression", "parenthesized_expression", "binary_expression", "spread_element", "as_expression", "satisfies_expression", "non_null_expression", "await_expression":
		if nonContentNode(n, w.m.src) {
			return
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			w.alias(n.NamedChild(i), x, s)
		}
	}
}

// root returns the name at the start of a chain of properties.
func (w *writeWalk) root(n *sitter.Node) string {
	for n != nil {
		switch n.Kind() {
		case "identifier", "shorthand_property_identifier":
			return w.text(n)
		case "member_expression", "subscript_expression":
			n = n.ChildByFieldName("object")
		case "non_null_expression", "parenthesized_expression", "as_expression":
			n = n.NamedChild(0)
		default:
			return ""
		}
	}
	return ""
}

// requestPart reports a part of a request such as req.body, or the environment.
// Its fields are text.
func requestPart(m *sourceModule, n *sitter.Node) bool {
	n = unwrapTS(n)
	if n == nil || n.Kind() != "member_expression" {
		return false
	}
	name := memberName(m, n)
	return requestContainers[name] || name == "env"
}

// mutable reports whether a value can be changed in place.
func (m *sourceModule) mutable(n *sitter.Node) bool {
	n = unwrapTS(n)
	if n == nil || nonContentNode(n, m.src) {
		return n == nil
	}
	switch n.Kind() {
	case "string", "template_string", "number", "true", "false", "null", "undefined", "unary_expression", "update_expression", "regex":
		return false
	case "member_expression", "subscript_expression":
		return !requestPart(m, n.ChildByFieldName("object"))
	case "binary_expression":
		switch n.ChildByFieldName("operator").Utf8Text(m.src) {
		case "||", "&&", "??":
			return m.mutable(n.ChildByFieldName("left")) || m.mutable(n.ChildByFieldName("right"))
		}
		return false
	case "ternary_expression":
		return m.mutable(n.ChildByFieldName("consequence")) || m.mutable(n.ChildByFieldName("alternative"))
	case "await_expression":
		return n.NamedChildCount() == 0 || m.mutable(n.NamedChild(0))
	case "call_expression":
		fn := n.ChildByFieldName("function")
		switch fn.Utf8Text(m.src) {
		case "String", "Number", "parseInt", "parseFloat", "JSON.stringify", "Date.now":
			return false
		}
		switch memberName(m, fn) {
		case "toString", "trim", "toLowerCase", "toUpperCase", "slice", "substring", "replace", "join", "repeat", "toFixed", "get", "header":
			return false
		}
	}
	return true
}

// plain reports whether an expression is built only of literals and facts such as
// a length. known answers for the names in it.
func (m *sourceModule) plain(n *sitter.Node, known func(string) bool) bool {
	n = unwrapTS(n)
	if n == nil {
		return false
	}
	if nonContentNode(n, m.src) {
		return true
	}
	all := func(nodes ...*sitter.Node) bool {
		for _, c := range nodes {
			if !m.plain(c, known) {
				return false
			}
		}
		return true
	}
	children := func(n *sitter.Node) bool {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Kind() != "comment" && !m.plain(c, known) {
				return false
			}
		}
		return true
	}
	switch n.Kind() {
	case "string", "number", "true", "false", "null", "undefined", "regex", "string_fragment", "escape_sequence":
		return true
	case "identifier", "shorthand_property_identifier":
		return known(n.Utf8Text(m.src))
	case "template_string", "template_substitution", "unary_expression", "update_expression", "array", "object":
		return children(n)
	case "pair":
		key := n.ChildByFieldName("key")
		return (key.Kind() != "computed_property_name" || children(key)) && all(n.ChildByFieldName("value"))
	case "binary_expression":
		return all(n.ChildByFieldName("left"), n.ChildByFieldName("right"))
	case "ternary_expression":
		return all(n.ChildByFieldName("consequence"), n.ChildByFieldName("alternative"))
	case "assignment_expression":
		return all(n.ChildByFieldName("right"))
	case "member_expression", "subscript_expression":
		return all(n.ChildByFieldName("object"))
	case "new_expression":
		return n.ChildByFieldName("constructor").Utf8Text(m.src) == "Date" && !moduleBinds(m, "Date")
	case "call_expression":
		fn := n.ChildByFieldName("function")
		name := fn.Utf8Text(m.src)
		object, _, _ := strings.Cut(name, ".")
		switch {
		case fn.Kind() == "member_expression" && object != "Math" && object != "JSON" && object != "Date":
			return all(fn.ChildByFieldName("object")) && all(argumentNodes(n)...)
		case object == "Math" || name == "JSON.stringify" || name == "Date.now" || name == "String" || name == "Number" || name == "parseInt" || name == "parseFloat":
			return !moduleBinds(m, object) && all(argumentNodes(n)...)
		}
	}
	return false
}
