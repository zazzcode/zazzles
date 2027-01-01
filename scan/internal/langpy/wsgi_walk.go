package langpy

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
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
			return c.environmentRead(f, key)
		}
		return c.item(base, c.eval(f, key)).part(pyText(m, key))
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
		if declaresOnly(n) {
			return wsgiMark{}
		}
		return c.assignment(f, n)
	case "for_statement":
		c.bindItems(f, n.ChildByFieldName("left"), c.eval(f, n.ChildByFieldName("right")))
		c.eval(f, n.ChildByFieldName("body"))
		return c.eval(f, n.ChildByFieldName("alternative"))
	case "list_comprehension", "set_comprehension", "dictionary_comprehension", "generator_expression":
		saved, filtered := f.env, false
		f.env = maps.Clone(f.env)
		for i := uint(1); i < n.NamedChildCount(); i++ {
			if clause := n.NamedChild(i); clause.Kind() == "for_in_clause" {
				c.bindItems(f, clause.ChildByFieldName("left"), c.eval(f, clause.ChildByFieldName("right")))
			} else {
				c.eval(f, clause)
				filtered = true // the empty part before the first slash too
			}
		}
		v := c.eval(f, n.NamedChild(0))
		f.env = saved
		v.raw, v.headers, v.environ, v.start = v.raw && !filtered, false, false, false
		v.refs = slices.DeleteFunc(slices.Clone(v.refs), func(ref wsgiRef) bool { return ref.form != "key" })
		return v
	case "dictionary", "list", "tuple", "binary_operator", "string":
		// A value made of both parameters is neither. Functions in a literal are
		// selected from something that is no table here.
		names := c.names
		v := c.children(f, n)
		c.gives(v)
		v.headers, v.environ, v.start = wsgiHeaders(n), false, false
		v.unlisted = v.unlisted || c.names > names
		return v
	case "return_statement":
		f.result = f.result.union(c.children(f, n))
		return wsgiMark{}
	case "block":
		// A block may not run: what its names meant before stays possible, and what
		// it tells about the start of the path ends with it.
		before, within, rest := maps.Clone(f.env), c.within, c.rest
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
		inner := &wsgiFrame{module: m, env: maps.Clone(f.env), depth: f.depth}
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
	if target != nil && (target.Kind() == "attribute" || target.Kind() == "subscript") {
		c.gives(v) // an object keeps it
	}
	f.bind(target, v)
	return v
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
	var all, handed wsgiMark // without and with the keyword arguments
	keywords, given := map[string]wsgiMark{}, named(arguments)
	for i, a := range given {
		if a.Kind() == "keyword_argument" {
			given[i] = a.ChildByFieldName("value")
			v := c.eval(f, given[i])
			keywords[pyText(m, a.ChildByFieldName("name"))], handed = v, handed.union(v)
		} else {
			nodes, args = append(nodes, a), append(args, c.eval(f, a))
			all = all.union(args[len(args)-1])
		}
	}
	handed = handed.union(all)
	name := pyText(m, fn)
	root := strings.Split(name, ".")[0]
	if !f.shadows(name) && !c.set.staticInvalid[m.file+":"+root] {
		target, key := c.set.resolve(m, name, 0)
		if target != nil && target.funcs[key] != nil && !c.set.staticInvalid[target.file+":"+key] {
			return c.helper(f, target, target.funcs[key], args, keywords)
		}
	}
	var base, callee wsgiMark
	if fn.Kind() == "attribute" {
		base = c.eval(f, fn.ChildByFieldName("object"))
		callee.chosen = base.chosen
	} else {
		callee = c.eval(f, fn)
	}
	if callee.start {
		text, literal := "", false
		if len(nodes) > 0 {
			text, literal = f.literal(nodes[0])
		}
		status := wsgiStatus.MatchString(text)
		c.callback = c.callback || (status || !literal) && (len(given) > 1 || len(given) == 1 && given[0].Kind() == "list_splat")
		c.standard = c.standard || len(args) > 1 && (args[1].headers || status)
		return wsgiMark{}
	}
	if name == analysispacks.PythonPrint {
		handed = wsgiMark{} // it answers no request
	}
	c.gives(handed)
	c.incomplete = c.incomplete || callee.unlisted || handed.environ && handed.start && !callee.chosen
	all.start, all.environ = false, all.environ && wsgiPassThrough[name]
	if fn.Kind() == "attribute" {
		method := pyText(m, fn.ChildByFieldName("attribute"))
		c.environment = c.environment || base.environ
		switch {
		case base.environ && (method == "get" || method == analysispacks.PythonPop || method == analysispacks.PythonSetDefault) && len(nodes) > 0:
			return c.environmentRead(f, nodes[0]).union(args[len(args)-1])
		case base.path || method == "format" || method == "join":
			return c.pathMethod(f, fn, method, nodes, base, all)
		case (method == "get" || method == analysispacks.PythonPop) && len(args) > 0:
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
		all.raw = all.raw && name != analysispacks.PythonFilter
		return all
	}
	for _, a := range given {
		if a.Kind() == "identifier" || a.Kind() == "attribute" {
			c.wrapped[c.function(m, pyText(m, a))] = true
		}
	}
	return wsgiMark{unlisted: all.path, chosen: all.chosen}
}

// pathMethod is a string method, also the test of a key such as path.startswith(key).
func (c *wsgiCallback) pathMethod(f *wsgiFrame, fn *sitter.Node, method string, nodes []*sitter.Node, base, all wsgiMark) wsgiMark {
	c.compare(base, all)
	v := base.union(all)
	var first, last *sitter.Node
	if len(nodes) > 0 {
		first, last = nodes[0], nodes[len(nodes)-1]
	}
	text, literal := f.literal(first)
	switch method {
	case "startswith":
		if literal {
			v.test.yes = base.startsWith(text)
		}
	case "strip", "lstrip", "rsplit", "partition", "rpartition":
		v.raw = false
	case "removeprefix":
		v.cut, v.raw = v.cut || text != "/", false
	case "replace":
		text, _ = f.literal(last)
		v.cut = v.cut || len(nodes) > 1 && text == ""
	case analysispacks.PythonPop:
		v = v.part(pyText(f.module, first))
		if object := pyText(f.module, fn.ChildByFieldName("object")); f.shadows(object) {
			f.env[object] = f.env[object].part("1:")
		}
	}
	return v
}

// helper reads a function of the project when an argument carries a mark.
func (c *wsgiCallback) helper(f *wsgiFrame, m *pythonModule, fn *sitter.Node, args []wsgiMark, keywords map[string]wsgiMark) wsgiMark {
	names := pyParameterNames(m, fn.ChildByFieldName("parameters"))
	selector := len(args) == 2 && len(names) == 2 && args[0].selects() && args[1].selects()
	if selector {
		// A function that only passes both parts on comes after the one that selects.
		defer c.addSelector(m, fn)
	}
	defaults := &wsgiFrame{module: m, env: map[string]wsgiMark{}}
	for i := len(args); i < len(names); i++ {
		v, found := keywords[names[i]]
		if !found {
			v = c.eval(defaults, named(fn.ChildByFieldName("parameters"))[i].ChildByFieldName("value"))
		}
		args = append(args, v)
	}
	var all wsgiMark
	for _, a := range args {
		all = all.union(a)
	}
	request := all.environ || all.path || all.chosen || len(all.refs) > 0
	if !request && !all.start {
		c.nameReturns(m, fn)
		return wsgiMark{}
	}
	if all.start {
		c.names++ // a handler, as if it were named
	}
	if f.depth >= 4 {
		c.gives(all)
		c.incomplete, c.callback = c.incomplete || request, c.callback || all.start
		return wsgiMark{}
	}
	v := c.follow(m, fn, args, f.depth+1)
	v.unlisted, v.chosen = v.unlisted && !selector, v.chosen || all.chosen || selector // register finds what it selects
	return v
}

// nameReturns names the functions that a function returns. It is not read: no
// argument has a mark.
func (c *wsgiCallback) nameReturns(m *pythonModule, fn *sitter.Node) {
	names, key := c.names, functionKey(m, fn)
	if !c.named[key] {
		c.named[key] = true
		pyWalk(fn.ChildByFieldName("body"), func(n *sitter.Node) {
			if n.Kind() == "return_statement" {
				for _, name := range m.valueNames(n) {
					c.variable(m, name)
				}
			}
		})
	}
	c.names = names
}

func (c *wsgiCallback) addSelector(m *pythonModule, fn *sitter.Node) {
	if parent := fn.Parent(); parent != nil && parent.Kind() == "decorated_definition" {
		return
	}
	if !slices.ContainsFunc(c.selectors, func(old *pythonStaticValue) bool { return old.fn.Id() == fn.Id() }) {
		c.selectors = append(c.selectors, &pythonStaticValue{module: m, fn: fn})
	}
}
