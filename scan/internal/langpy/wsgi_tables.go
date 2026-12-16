package langpy

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// wsgiTable is a module variable that a WSGI callable reads with a value of the
// request path.
type wsgiTable struct {
	module *pythonModule
	name   string
	used   bool
	// prefix is the literal start of the path where the table is first read.
	prefix string
	// nested: the path also selects inside the value that it selected.
	nested bool
	// read: the path reads inside that value, it does not only test its keys.
	read bool
}

// wsgiCallback follows the request path through one WSGI callable and the
// functions it calls. It collects names only; register evaluates the tables.
type wsgiCallback struct {
	set    *pythonSet
	module *pythonModule
	fn     *sitter.Node
	// environment: a name of the WSGI standard is read from the first parameter.
	environment bool
	prefix      string
	// within is the literal start of the path in the branch that is being read.
	within string
	tables []*wsgiTable
	// selectors are the functions called with two parts of the path, the inner
	// one of two nested calls first.
	selectors []*pythonStaticValue
	variables map[string]*wsgiTable
	// followed holds the functions read, results what each gave for its arguments.
	followed map[string]bool
	results  map[string]wsgiMark
	frozen   *pythonStaticValue
	ids      map[string]*wsgiTable
	work     int
}

// wsgiMark is what one value means for the search. A zero mark means nothing.
type wsgiMark struct {
	environ, path bool
	refs          []wsgiRef
}

// wsgiRef is a value taken from a table: from the table (group false) or from
// one of its values (group true).
type wsgiRef struct {
	table *wsgiTable
	group bool
	form  string // map (also iterates over keys), key, values or items
}

type wsgiFrame struct {
	module *pythonModule
	env    map[string]wsgiMark
	result wsgiMark
	depth  int
}

// wsgiPassThrough are functions whose result still holds the parts of their argument.
var wsgiPassThrough = map[string]bool{"str": true, "int": true, "list": true, "tuple": true, "sorted": true, "set": true, "reversed": true, "iter": true, "next": true, "filter": true, "dict": true,
	"urllib.parse.unquote": true, "urllib.parse.unquote_plus": true, "posixpath.normpath": true, "os.path.normpath": true}

// wsgiStandardNames are the environment keys that PEP 3333 defines. HTTP_ starts
// the name of each request header.
var wsgiStandardNames = []string{"PATH_INFO", "QUERY_STRING", "REQUEST_METHOD", "SCRIPT_NAME", "CONTENT_TYPE", "CONTENT_LENGTH", "SERVER_NAME", "SERVER_PORT", "SERVER_PROTOCOL",
	"HTTP_", "wsgi.version", "wsgi.url_scheme", "wsgi.input", "wsgi.errors", "wsgi.multithread", "wsgi.multiprocess", "wsgi.run_once"}

func wsgiStandardName(key string) bool {
	return slices.Contains(wsgiStandardNames, key) || strings.HasPrefix(key, "HTTP_")
}

// namesWSGIKeys is the cheap test before any function is read: without one of
// these names in some source there is neither an entry nor a gap.
func (s *pythonSet) namesWSGIKeys() bool {
	for _, file := range s.files {
		for _, name := range wsgiStandardNames {
			if m := s.modules[file]; m != nil && bytes.Contains(m.src, []byte(name)) {
				return true
			}
		}
	}
	return false
}

func (a wsgiMark) union(b wsgiMark) wsgiMark {
	a.environ = a.environ || b.environ
	a.path = a.path || b.path
	if len(b.refs) == 0 {
		return a
	}
	refs := append([]wsgiRef{}, a.refs...)
	for _, ref := range b.refs {
		found := false
		for _, old := range a.refs {
			found = found || old == ref
		}
		if !found {
			refs = append(refs, ref)
		}
	}
	a.refs = refs
	return a
}

// read walks the callback. It only follows names, so it costs one walk of each
// function that receives the environment or a part of the path.
func (c *wsgiCallback) read() {
	c.follow(c.module, c.fn, []wsgiMark{{environ: true}}, 0)
}

// pyParameterNames returns the name of each parameter, "" for a form without one.
func pyParameterNames(m *pythonModule, params *sitter.Node) []string {
	var out []string
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		if p.Kind() != "identifier" {
			if name := p.ChildByFieldName("name"); name != nil {
				p = name
			} else {
				p = p.NamedChild(0)
			}
		}
		out = append(out, pyText(m, p))
	}
	return out
}

// follow reads a function with the marks of its arguments and returns the mark
// of its result.
func (c *wsgiCallback) follow(m *pythonModule, fn *sitter.Node, args []wsgiMark, depth int) wsgiMark {
	key := functionKey(m, fn)
	c.followed[key] = true
	for _, a := range args {
		key += fmt.Sprintf(" %t %t", a.environ, a.path)
		for _, ref := range a.refs {
			key += " " + ref.table.module.file + ":" + ref.table.name + ":" + ref.form + strconv.FormatBool(ref.group)
		}
		key += ","
	}
	if v, done := c.results[key]; done {
		return v
	}
	c.results[key] = wsgiMark{} // a recursive call adds nothing
	f := &wsgiFrame{module: m, env: map[string]wsgiMark{}, depth: depth}
	for i, name := range pyParameterNames(m, fn.ChildByFieldName("parameters")) {
		f.env[name] = wsgiMark{}
		if i < len(args) {
			f.env[name] = args[i]
		}
	}
	c.eval(f, fn.ChildByFieldName("body"))
	c.results[key] = f.result
	return f.result
}

// use records that the path selects from a table, or inside one of its values.
func (c *wsgiCallback) use(ref wsgiRef) {
	if !ref.table.used {
		ref.table.used, ref.table.prefix = true, c.within
		c.tables = append(c.tables, ref.table)
	}
	ref.table.nested = ref.table.nested || ref.group
}

// compare records a part of the path that is tested against the keys of a table.
func (c *wsgiCallback) compare(a, b wsgiMark) {
	for _, pair := range [][2]wsgiMark{{a, b}, {b, a}} {
		for _, ref := range pair[1].refs {
			if pair[0].path && (ref.form == "map" || ref.form == "key") {
				c.use(ref)
			}
		}
	}
}

// selects reports a value that the path chose: a part of the path itself, or a
// key of a table whose keys were tested against the path.
func (v wsgiMark) selects() bool {
	for _, ref := range v.refs {
		if ref.form == "key" && ref.table.used {
			return true
		}
	}
	return v.path
}

// item is what a read with this index gives.
func (c *wsgiCallback) item(base, index wsgiMark) wsgiMark {
	out := wsgiMark{path: base.path}
	for _, ref := range base.refs {
		if ref.form == "key" {
			out.refs = append(out.refs, ref) // an element of a list of keys
		}
		selected := index.path
		for _, key := range index.refs {
			selected = selected || key.form == "key" && key.table == ref.table && key.group == ref.group
		}
		if !selected || ref.form != "map" {
			continue
		}
		if index.selects() {
			c.use(ref)
			ref.table.read = ref.table.read || ref.group
		}
		if !ref.group {
			out.refs = append(out.refs, wsgiRef{ref.table, true, "map"})
		}
	}
	return out
}

func (c *wsgiCallback) environmentRead(m *pythonModule, key *sitter.Node) wsgiMark {
	name, _ := pyLiteral(m, key)
	c.environment = c.environment || wsgiStandardName(name)
	return wsgiMark{path: name == "PATH_INFO"}
}

// bindItems binds the target of a loop over a value.
func (c *wsgiCallback) bindItems(f *wsgiFrame, target *sitter.Node, v wsgiMark) {
	key, value := wsgiMark{path: v.path}, wsgiMark{path: v.path}
	for _, ref := range v.refs {
		if ref.form != "values" {
			key.refs = append(key.refs, wsgiRef{ref.table, ref.group, "key"})
		}
		if (ref.form == "values" || ref.form == "items") && !ref.group {
			value.refs = append(value.refs, wsgiRef{ref.table, true, "map"})
		}
	}
	if target != nil && target.NamedChildCount() == 2 {
		f.bind(target.NamedChild(0), key)
		f.bind(target.NamedChild(1), value)
		return
	}
	f.bind(target, key.union(value))
}

// bind gives every name of an assignment target the mark. A write to a field or
// an element binds no name.
func (f *wsgiFrame) bind(target *sitter.Node, v wsgiMark) {
	if target == nil || target.Kind() == "attribute" || target.Kind() == "subscript" {
		return
	}
	if target.Kind() == "identifier" {
		f.env[pyText(f.module, target)] = v
	}
	for i := uint(0); i < target.NamedChildCount(); i++ {
		f.bind(target.NamedChild(i), v)
	}
}

func (f *wsgiFrame) copyEnv() map[string]wsgiMark {
	out := make(map[string]wsgiMark, len(f.env))
	for k, v := range f.env {
		out[k] = v
	}
	return out
}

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
		return c.item(base, c.eval(f, key))
	case "call":
		return c.call(f, n)
	case "comparison_operator":
		for i := uint(0); i+1 < n.NamedChildCount(); i++ {
			left, right := n.NamedChild(i), n.NamedChild(i+1)
			a := c.eval(f, left)
			c.compare(a, c.eval(f, right))
			if a.path && c.prefix == "" && left.Kind() == "subscript" && pyText(m, left.ChildByFieldName("subscript")) == "0" {
				// A literal first segment, as in parts[0] != "app".
				c.prefix, _ = pyLiteral(m, right)
			}
		}
		return wsgiMark{}
	case "if_statement", "elif_clause":
		// In the branch of path.startswith("/desk/") the path has that start.
		condition, outer := n.ChildByFieldName("condition"), c.within
		c.eval(f, condition)
		if start := c.literalStart(f, condition); start != "" {
			c.within = start
		}
		c.eval(f, n.ChildByFieldName("consequence"))
		c.within = outer
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if part := n.NamedChild(i); part.Kind() == "elif_clause" || part.Kind() == "else_clause" {
				c.eval(f, part)
			}
		}
		return wsgiMark{}
	case "not_operator":
		c.eval(f, n.ChildByFieldName("argument"))
		return wsgiMark{}
	case "assignment", "augmented_assignment", "named_expression":
		target, right := n.ChildByFieldName("left"), n.ChildByFieldName("right")
		if n.Kind() == "named_expression" {
			target, right = n.ChildByFieldName("name"), n.ChildByFieldName("value")
		}
		v := c.eval(f, right)
		if n.Kind() == "augmented_assignment" {
			v = v.union(c.eval(f, target))
		}
		f.bind(target, v)
		return v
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
		out := wsgiMark{path: v.path}
		for _, ref := range v.refs {
			if ref.form == "key" {
				out.refs = append(out.refs, ref)
			}
		}
		return out
	case "binary_operator", "string":
		v := c.children(f, n)
		v.environ = false // a value made of it is no environment
		return v
	case "return_statement":
		f.result = f.result.union(c.children(f, n))
		return wsgiMark{}
	case "block":
		// A block may not run: what its names meant before stays possible.
		before := f.copyEnv()
		c.children(f, n)
		for name, v := range before {
			f.env[name] = v.union(f.env[name])
		}
		return wsgiMark{}
	case "function_definition", "lambda":
		inner := &wsgiFrame{module: m, env: f.copyEnv(), depth: f.depth}
		for _, name := range pyParameterNames(m, n.ChildByFieldName("parameters")) {
			inner.env[name] = wsgiMark{}
		}
		c.eval(inner, n.ChildByFieldName("body"))
		return wsgiMark{}
	}
	return c.children(f, n)
}

// literalStart returns the text of a condition path.startswith("text").
func (c *wsgiCallback) literalStart(f *wsgiFrame, n *sitter.Node) string {
	fn, args := pyField(n, "function"), pyArgs(n)
	if n.Kind() != "call" || len(args) != 1 || pyText(f.module, pyField(fn, "attribute")) != "startswith" || !c.eval(f, pyField(fn, "object")).path {
		return ""
	}
	start, _ := pyLiteral(f.module, args[0])
	return start
}

func (c *wsgiCallback) children(f *wsgiFrame, n *sitter.Node) wsgiMark {
	var v wsgiMark
	for i := uint(0); i < n.NamedChildCount(); i++ {
		v = v.union(c.eval(f, n.NamedChild(i)))
	}
	return v
}

func (f *wsgiFrame) shadows(name string) bool {
	_, local := f.env[strings.Split(name, ".")[0]]
	return local
}

// variable marks a module variable, which becomes a table when the path reads it.
func (c *wsgiCallback) variable(m *pythonModule, name string) wsgiMark {
	target, key, ok := c.set.moduleVariable(m, name)
	if !ok {
		return wsgiMark{}
	}
	id := target.file + ":" + key
	if c.variables[id] == nil {
		c.variables[id] = &wsgiTable{module: target, name: key}
	}
	return wsgiMark{refs: []wsgiRef{{c.variables[id], false, "map"}}}
}

// moduleVariable resolves a name to the module variable it reads. An imported
// name that its module binds again is not followed.
func (s *pythonSet) moduleVariable(m *pythonModule, name string) (*pythonModule, string, bool) {
	target, key := s.resolve(m, name, 0)
	if target == nil || target.vars[key] == nil || target != m && m.vars[strings.Split(name, ".")[0]] != nil {
		return nil, "", false
	}
	return target, key, true
}

func (c *wsgiCallback) call(f *wsgiFrame, n *sitter.Node) wsgiMark {
	m, fn, arguments := f.module, n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
	if arguments != nil && arguments.Kind() == "generator_expression" {
		return c.eval(f, arguments)
	}
	nodes := pyArgs(n)
	args := make([]wsgiMark, len(nodes))
	var all wsgiMark
	for i, a := range nodes {
		args[i] = c.eval(f, a)
		all = all.union(args[i])
	}
	name := pyText(m, fn)
	root := strings.Split(name, ".")[0]
	if !f.shadows(name) && !c.set.staticInvalid[m.file+":"+root] {
		target, key := c.set.resolve(m, name, 0)
		if target != nil && target.funcs[key] != nil && !c.set.staticInvalid[target.file+":"+key] {
			return c.helper(f, n, target, target.funcs[key], args)
		}
	}
	for i := uint(0); arguments != nil && i < arguments.NamedChildCount(); i++ {
		if a := arguments.NamedChild(i); a.Kind() == "keyword_argument" {
			c.eval(f, a.ChildByFieldName("value"))
		}
	}
	if fn.Kind() == "attribute" {
		base := c.eval(f, fn.ChildByFieldName("object"))
		method := pyText(m, fn.ChildByFieldName("attribute"))
		switch {
		case base.environ && method == "get" && len(nodes) > 0:
			return c.environmentRead(m, nodes[0]).union(args[len(args)-1])
		case base.path || method == "format" || method == "join":
			// A string method, also the test of a key such as path.startswith(key).
			c.compare(base, all)
			return base.union(all)
		case (method == "get" || method == "pop") && len(args) > 0:
			return c.item(base, args[0])
		case method == "keys" || method == "copy":
			return base
		case method == "values" || method == "items":
			out := wsgiMark{}
			for _, ref := range base.refs {
				out.refs = append(out.refs, wsgiRef{ref.table, ref.group, method})
			}
			return out
		}
	} else if fn.Kind() != "identifier" {
		c.eval(f, fn)
	}
	if !f.shadows(name) && (wsgiPassThrough[name] || wsgiPassThrough[c.set.qualified(m, name)]) {
		return all
	}
	return wsgiMark{}
}

// helper reads a function of the project when an argument carries a mark.
func (c *wsgiCallback) helper(f *wsgiFrame, call *sitter.Node, m *pythonModule, fn *sitter.Node, args []wsgiMark) wsgiMark {
	names := pyParameterNames(m, fn.ChildByFieldName("parameters"))
	if len(args) == 2 && len(names) == 2 && args[0].selects() && args[1].selects() {
		// A function that only passes both parts on comes after the one that selects.
		defer c.addSelector(m, fn)
	}
	for len(args) < len(names) {
		args = append(args, c.eval(f, pyKeywordIn(f.module, call, names[len(args)])))
	}
	marked := false
	for _, a := range args {
		marked = marked || a.environ || a.path || len(a.refs) > 0
	}
	if !marked || f.depth >= 4 {
		return wsgiMark{}
	}
	return c.follow(m, fn, args, f.depth+1)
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
