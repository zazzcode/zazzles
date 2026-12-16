package langpy

import (
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

func (c *wsgiCallback) eval(f *wsgiFrame, n *sitter.Node) wsgiMark {
	c.work++
	if n == nil || c.work > staticWorkLimit {
		return wsgiMark{}
	}
	m := f.module
	switch n.Kind() {
	case "identifier":
		name := pyText(m, n)
		if v, local := f.env[name]; local {
			return v
		}
		return c.variable(m, name)
	case "attribute":
		if name := pyText(m, n); !f.shadows(name) {
			if v := c.variable(m, name); len(v.refs) > 0 {
				return v
			}
		}
		c.eval(f, n.ChildByFieldName("object"))
		return wsgiMark{}
	case "subscript":
		base, key := c.eval(f, n.ChildByFieldName("value")), n.ChildByFieldName("subscript")
		if base.environ {
			return c.environmentRead(m, key)
		}
		v := c.item(base, c.eval(f, key))
		v.cut = v.cut || v.path && cutsStart(pyText(m, key))
		return v
	case "call":
		return c.call(f, n)
	case "comparison_operator":
		return c.comparison(f, n)
	case "if_statement", "elif_clause":
		c.conditional(f, n)
		return wsgiMark{}
	case "match_statement":
		subject := c.eval(f, n.ChildByFieldName("subject"))
		for _, clause := range named(n.ChildByFieldName("body")) {
			start := wsgiStart{}
			if pattern := clause.NamedChild(0); subject.path && pattern != nil {
				if text, literal := pyLiteral(m, pattern.NamedChild(0)); literal {
					start = subject.startsWith(text)
				}
			}
			c.branch(f, clause, start)
		}
		return wsgiMark{}
	case "conditional_expression":
		if parts := named(n); len(parts) == 3 {
			test := c.eval(f, parts[1]).test
			return c.branch(f, parts[0], test.yes).union(c.branch(f, parts[2], test.no))
		}
	case "boolean_operator":
		// The right side runs only when the left one holds (and) or does not (or).
		left, or := c.eval(f, n.ChildByFieldName("left")), pyText(m, n.ChildByFieldName("operator")) == "or"
		start := left.test.yes.text
		if or {
			start = left.test.no.text
		}
		right := c.under(start, func() wsgiMark { return c.eval(f, n.ChildByFieldName("right")) })
		v := left.union(right)
		if or {
			v.test.no = left.test.no.or(right.test.no)
			v.test.yes.one = left.test.yes.one && right.test.yes.one
		} else {
			v.test.yes = left.test.yes.or(right.test.yes)
		}
		return v
	case "not_operator":
		test := c.eval(f, n.ChildByFieldName("argument")).test
		return wsgiMark{test: wsgiTest{yes: test.no, no: test.yes}}
	case "parenthesized_expression":
		if parts := named(n); len(parts) == 1 {
			return c.eval(f, parts[0])
		}
	case "assignment", "augmented_assignment", "named_expression":
		return c.assignment(f, n)
	case "for_statement":
		c.bindItems(f, n.ChildByFieldName("left"), c.eval(f, n.ChildByFieldName("right")))
		c.eval(f, n.ChildByFieldName("body"))
		return c.eval(f, n.ChildByFieldName("alternative"))
	case "list_comprehension", "set_comprehension", "dictionary_comprehension", "generator_expression":
		saved := f.env
		f.env = f.copyEnv()
		for i := uint(1); i < n.NamedChildCount(); i++ {
			if clause := n.NamedChild(i); clause.Kind() == "for_in_clause" {
				c.bindItems(f, clause.ChildByFieldName("left"), c.eval(f, clause.ChildByFieldName("right")))
			} else {
				c.eval(f, clause)
			}
		}
		v := c.eval(f, n.NamedChild(0))
		f.env = saved
		out := wsgiMark{path: v.path, cut: v.cut, list: n.Kind() == "list_comprehension"}
		for _, ref := range v.refs {
			if ref.form == "key" {
				out.refs = append(out.refs, ref)
			}
		}
		return out
	case "dictionary", "list", "tuple":
		// Functions in a literal are selected from something that is no table here.
		names := c.names
		v := c.children(f, n)
		v.list, v.environ, v.start = n.Kind() == "list", false, false
		v.unlisted = v.unlisted || c.names > names
		return v
	case "binary_operator", "string":
		v := c.children(f, n)
		v.environ = false // a value made of it is no environment
		return v
	case "return_statement":
		f.result = f.result.union(c.children(f, n))
		return wsgiMark{}
	case "block":
		// A block may not run: what its names meant before stays possible, and what
		// it tells about the start of the path ends with it.
		before, within, rest := f.copyEnv(), c.within, c.rest
		c.rest = 0
		c.children(f, n)
		c.incomplete = c.incomplete || c.rest == c.uses+1
		c.rest = rest
		for name, v := range before {
			f.env[name] = v.union(f.env[name])
		}
		c.within = within
		return wsgiMark{}
	case "function_definition", "lambda":
		inner := &wsgiFrame{module: m, env: f.copyEnv(), depth: f.depth}
		for _, name := range pyParameterNames(m, n.ChildByFieldName("parameters")) {
			inner.env[name] = wsgiMark{}
		}
		before := c.callback
		c.callback = false
		c.eval(inner, n.ChildByFieldName("body"))
		if name := n.ChildByFieldName("name"); c.callback && name != nil {
			f.env[pyText(m, name)] = wsgiMark{start: true} // it stands for the callback
		}
		c.callback = c.callback || before
		return wsgiMark{}
	}
	return c.children(f, n)
}

func (c *wsgiCallback) children(f *wsgiFrame, n *sitter.Node) wsgiMark {
	var v wsgiMark
	for i := uint(0); i < n.NamedChildCount(); i++ {
		v = v.union(c.eval(f, n.NamedChild(i)))
	}
	return v
}

// named returns the named children of a node without its comments.
func named(n *sitter.Node) []*sitter.Node {
	var out []*sitter.Node
	for i := uint(0); n != nil && i < n.NamedChildCount(); i++ {
		if child := n.NamedChild(i); child.Kind() != "comment" {
			out = append(out, child)
		}
	}
	return out
}

func (c *wsgiCallback) assignment(f *wsgiFrame, n *sitter.Node) wsgiMark {
	target, right := n.ChildByFieldName("left"), n.ChildByFieldName("right")
	if n.Kind() == "named_expression" {
		target, right = n.ChildByFieldName("name"), n.ChildByFieldName("value")
	}
	if targets, values := named(target), named(right); right != nil && right.Kind() == "expression_list" && len(targets) == len(values) {
		marks := make([]wsgiMark, len(values))
		for i, value := range values {
			marks[i] = c.eval(f, value)
		}
		for i, target := range targets {
			f.bind(target, marks[i])
		}
		return wsgiMark{}
	}
	v := c.eval(f, right)
	if n.Kind() == "augmented_assignment" {
		v = v.union(c.eval(f, target))
	}
	f.bind(target, v)
	return v
}

// cutsStart reports an index that gives a part of the path without its start:
// any but [0], [:n] and [0:n].
func cutsStart(index string) bool {
	first, _, slice := strings.Cut(index, ":")
	first = strings.TrimSpace(first)
	return first != "0" && !(slice && first == "")
}

// startsWith is the start of the path that a literal tells about this part of it.
// The start of a part that was cut is not known.
func (v wsgiMark) startsWith(text string) wsgiStart {
	if v.cut {
		text = ""
	}
	return wsgiStart{text: text, one: true}
}

func (a wsgiStart) or(b wsgiStart) wsgiStart {
	if a.text == "" {
		a.text = b.text
	}
	a.one = a.one || b.one
	return a
}

// literal returns the text of a string, also of one that a module variable holds.
func (f *wsgiFrame) literal(n *sitter.Node) (string, bool) {
	if n != nil && n.Kind() == "identifier" && !f.shadows(pyText(f.module, n)) {
		n = f.module.vars[pyText(f.module, n)]
	}
	return pyStaticString(f.module, n)
}

func (c *wsgiCallback) comparison(f *wsgiFrame, n *sitter.Node) wsgiMark {
	parts := named(n)
	marks := make([]wsgiMark, len(parts))
	for i, part := range parts {
		marks[i] = c.eval(f, part)
		if i > 0 {
			c.compare(marks[i-1], marks[i])
		}
	}
	if len(parts) != 2 {
		return wsgiMark{}
	}
	path, other := marks[0], parts[1]
	if !path.path {
		path, other = marks[1], parts[0]
	}
	if !path.path {
		return wsgiMark{}
	}
	text, literal := f.literal(other)
	start := path.startsWith(text)
	operator := strings.Join(strings.Fields(pyText(f.module, n.ChildByFieldName("operators"))), " ")
	if strings.HasSuffix(operator, "in") {
		start, literal = wsgiStart{one: true}, other.Kind() == "tuple" || other.Kind() == "list" || other.Kind() == "set"
	}
	if literal {
		switch operator {
		case "==", "in":
			return wsgiMark{test: wsgiTest{yes: start}}
		case "!=", "not in":
			return wsgiMark{test: wsgiTest{no: start}}
		}
	}
	return wsgiMark{}
}

// conditional reads the branches of an if statement, each with the start that the
// path has there. When the first branch leaves the function, the code after the
// statement runs only when the condition does not hold.
func (c *wsgiCallback) conditional(f *wsgiFrame, n *sitter.Node) {
	test, consequence := c.eval(f, n.ChildByFieldName("condition")).test, n.ChildByFieldName("consequence")
	c.branch(f, consequence, test.yes)
	for _, part := range named(n) {
		if part.Kind() == "elif_clause" || part.Kind() == "else_clause" {
			c.branch(f, part, test.no)
		}
	}
	if n.Kind() == "if_statement" && endsWith(consequence, "return_statement", "raise_statement", "continue_statement", "break_statement") {
		if test.no.text != "" {
			c.within = test.no.text
		}
		if test.no.one && f.answers() {
			c.rest = c.uses + 1
		}
	}
}

// branch reads code that runs only when the path has this start. A branch for
// single paths that answers, or names a function, without a table handles a path
// that has no entry.
func (c *wsgiCallback) branch(f *wsgiFrame, n *sitter.Node, start wsgiStart) wsgiMark {
	uses, names := c.uses, c.names
	v := c.under(start.text, func() wsgiMark { return c.eval(f, n) })
	if start.one && c.uses == uses && (c.names > names || f.answers() && endsWith(n, "return_statement")) {
		c.incomplete = true
	}
	return v
}

// under reads code in which the path has this start, when one is known.
func (c *wsgiCallback) under(start string, read func() wsgiMark) wsgiMark {
	outer := c.within
	if start != "" {
		c.within = start
	}
	v := read()
	c.within = outer
	return v
}

// endsWith reports a block, or a clause with a block, whose last statement is of
// one of these kinds.
func endsWith(n *sitter.Node, kinds ...string) bool {
	if n != nil && n.Kind() != "block" {
		n = pyBody(n)
	}
	statements := named(n)
	return len(statements) > 0 && slices.Contains(kinds, statements[len(statements)-1].Kind())
}

// wsgiStatus is the text of a status line, such as "200 OK".
var wsgiStatus = regexp.MustCompile(`^\d{3}( |$)`)

func (c *wsgiCallback) call(f *wsgiFrame, n *sitter.Node) wsgiMark {
	m, fn, arguments := f.module, n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
	if arguments != nil && arguments.Kind() == "generator_expression" {
		return c.eval(f, arguments)
	}
	var nodes []*sitter.Node
	var args []wsgiMark
	var all wsgiMark
	for _, a := range named(arguments) {
		if a.Kind() != "keyword_argument" {
			nodes, args = append(nodes, a), append(args, c.eval(f, a))
			all = all.union(args[len(args)-1])
		}
	}
	name := pyText(m, fn)
	root := strings.Split(name, ".")[0]
	if !f.shadows(name) && !c.set.staticInvalid[m.file+":"+root] {
		target, key := c.set.resolve(m, name, 0)
		if target != nil && target.funcs[key] != nil && !c.set.staticInvalid[target.file+":"+key] {
			return c.helper(f, n, target, target.funcs[key], args)
		}
	}
	handed := all
	for _, a := range named(arguments) {
		if a.Kind() == "keyword_argument" {
			handed = handed.union(c.eval(f, a.ChildByFieldName("value")))
		}
	}
	callee := c.callee(f, n, handed)
	if callee.start {
		status := ""
		if len(nodes) > 0 {
			status, _ = f.literal(nodes[0])
		}
		c.callback, c.pair = true, c.pair || len(args) == 2
		c.answers = c.answers || len(args) > 1 && (args[1].list || wsgiStatus.MatchString(status))
		return wsgiMark{}
	}
	all.start, all.environ = false, all.environ && wsgiPassThrough[name]
	if fn.Kind() == "attribute" {
		base := c.eval(f, fn.ChildByFieldName("object"))
		method := pyText(m, fn.ChildByFieldName("attribute"))
		switch {
		case base.environ && method == "get" && len(nodes) > 0:
			return c.environmentRead(m, nodes[0]).union(args[len(args)-1])
		case base.path || method == "format" || method == "join":
			return c.pathMethod(f, fn, method, nodes, base, all)
		case (method == "get" || method == "pop") && len(args) > 0:
			return c.item(base, args[0]).union(wsgiMark{unlisted: len(args) > 1 && args[1].unlisted})
		case method == "keys" || method == "copy":
			return base
		case method == "values" || method == "items":
			out := wsgiMark{unlisted: base.unlisted}
			for _, ref := range base.refs {
				out.refs = append(out.refs, wsgiRef{ref.table, ref.group, method})
			}
			return out
		}
	}
	if !f.shadows(name) && (wsgiPassThrough[name] || wsgiPassThrough[c.set.qualified(m, name)]) {
		all.list = name == "list"
		return all
	}
	return wsgiMark{unlisted: all.path && name == "getattr" && !f.shadows(name)}
}

// callee reads what a call runs that is no function of the project, and records
// what the call gives it.
func (c *wsgiCallback) callee(f *wsgiFrame, n *sitter.Node, handed wsgiMark) wsgiMark {
	fn := n.ChildByFieldName("function")
	var v wsgiMark
	_, imported := f.module.imports[pyText(f.module, fn)]
	single := len(named(n.ChildByFieldName("arguments"))) == 1
	switch fn.Kind() {
	case "attribute": // call reads the object
	case "identifier":
		v = f.env[pyText(f.module, fn)]
		c.callback = c.callback || handed.start && (f.shadows(pyText(f.module, fn)) || imported && single)
	default:
		v = c.eval(f, fn)
		c.callback = c.callback || handed.start
	}
	c.incomplete = c.incomplete || v.unlisted
	if handed.environ && handed.start {
		c.callback = true
		c.handed = c.handed || n.Parent() != nil && n.Parent().Kind() != "expression_statement"
	}
	c.given = c.given || handed.environ && !handed.start && single
	return v
}

// pathMethod is a string method, also the test of a key such as path.startswith(key).
func (c *wsgiCallback) pathMethod(f *wsgiFrame, fn *sitter.Node, method string, nodes []*sitter.Node, base, all wsgiMark) wsgiMark {
	c.compare(base, all)
	v := base.union(all)
	first, last := "", ""
	literal := false
	if len(nodes) > 0 {
		first, literal = f.literal(nodes[0])
		last, _ = f.literal(nodes[len(nodes)-1])
	}
	switch method {
	case "startswith":
		if literal {
			v.test.yes = base.startsWith(first)
		}
	case "removeprefix":
		v.cut = true
	case "replace":
		v.cut = v.cut || len(nodes) > 1 && last == ""
	case "pop":
		v.cut = v.cut || len(nodes) == 0 || pyText(f.module, nodes[0]) != "0"
		if object := pyText(f.module, fn.ChildByFieldName("object")); f.shadows(object) {
			rest := f.env[object]
			rest.cut = true
			f.env[object] = rest
		}
	}
	return v
}

// helper reads a function of the project when an argument carries a mark.
func (c *wsgiCallback) helper(f *wsgiFrame, call *sitter.Node, m *pythonModule, fn *sitter.Node, args []wsgiMark) wsgiMark {
	names := pyParameterNames(m, fn.ChildByFieldName("parameters"))
	selector := len(args) == 2 && len(names) == 2 && args[0].selects() && args[1].selects()
	if selector {
		// A function that only passes both parts on comes after the one that selects.
		defer c.addSelector(m, fn)
	}
	for len(args) < len(names) {
		args = append(args, c.eval(f, pyKeywordIn(f.module, call, names[len(args)])))
	}
	request, marked := false, false
	for _, a := range args {
		request = request || a.environ || a.path || len(a.refs) > 0
		marked = marked || a.start
	}
	if !request && !marked {
		return wsgiMark{}
	}
	if marked {
		c.names++ // a handler, as if it were named
	}
	if f.depth >= 4 {
		c.limited++
		c.incomplete, c.callback = c.incomplete || request, c.callback || marked
		return wsgiMark{}
	}
	v := c.follow(m, fn, args, f.depth+1)
	v.unlisted = v.unlisted && !selector // register finds what it selects
	return v
}

func (c *wsgiCallback) addSelector(m *pythonModule, fn *sitter.Node) {
	if parent := fn.Parent(); parent != nil && parent.Kind() == "decorated_definition" {
		return
	}
	for _, old := range c.selectors {
		if old.fn.Id() == fn.Id() {
			return
		}
	}
	c.selectors = append(c.selectors, &pythonStaticValue{module: m, fn: fn})
}
