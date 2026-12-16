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
	// prefix is the literal start of the path that a key of the table lacks.
	prefix string
	// selected: the path reads a value, it does not only test the keys.
	selected bool
	// nested: the path also selects inside the value that it selected.
	nested bool
	// read: the path reads inside that value, it does not only test its keys.
	read bool
}

func (t *wsgiTable) id() string { return t.module.file + ":" + t.name }

// wsgiCallback follows the request path through one WSGI callable and the
// functions it calls. It collects names only; register evaluates the tables.
type wsgiCallback struct {
	set    *pythonSet
	module *pythonModule
	fn     *sitter.Node
	// environment: a name of the WSGI standard is read from the first parameter.
	environment bool
	// given: the first parameter is the only argument of a call that is not read,
	// such as the request class of a library.
	given bool
	// callback: the second parameter is called or handed to a handler. path: the
	// request path is read. answers: the call has a status and a list of headers.
	// pair: it has two arguments that are not known. handed: a handler gets both
	// parameters and its result is used. See isWSGI.
	callback, path, answers, pair, handed bool
	// incomplete: a path is handled that no listed table holds.
	incomplete bool
	// within is the literal start of the path in the code that is being read.
	within string
	tables []*wsgiTable
	// uses counts the reads and tests of a table, names the functions that the code
	// names or gives the callback, limited the calls that are too deep to be read.
	uses, names, limited int
	// rest is set while the rest of a block runs for single paths only: uses+1 at
	// its start.
	rest int
	// selectors are the functions called with two parts of the path, the inner
	// one of two nested calls first.
	selectors []*pythonStaticValue
	variables map[string]*wsgiTable
	// followed holds the functions read, named those that are only named, also in a
	// table; results holds what each function read gave for its arguments.
	followed, named map[string]bool
	results         map[string]wsgiResult
	frozen          *pythonStaticValue
	// ids holds the table and the function of each entry ID.
	ids  map[string]string
	work int
}

// wsgiResult is what a function gave when it was read at this depth. A limited
// result says nothing about a call that is less deep.
type wsgiResult struct {
	mark          wsgiMark
	depth         int
	limited, uses bool
}

// wsgiMark is what one value means for the search. A zero mark means nothing.
type wsgiMark struct {
	environ, path bool
	// start is the callback that sends the status and the headers; list is a list.
	start, list bool
	// cut: this part of the path lacks the start of the path.
	cut bool
	// unlisted: the path selected this value, or a loop gave it, from something that
	// is no table here, such as a local dictionary.
	unlisted bool
	refs     []wsgiRef
	// test is set on a condition. A union of values is no condition.
	test wsgiTest
}

// wsgiTest says what the path is when a condition holds and when it does not.
type wsgiTest struct{ yes, no wsgiStart }

// wsgiStart is a literal that the path starts with. one: the condition names
// single paths, also without a start that is known here.
type wsgiStart struct {
	text string
	one  bool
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

// namesWSGI reports a name of the standard in the source of a module. It is also
// the cheap test before any function is read: without such a name in some module
// there is neither an entry nor a gap.
func (m *pythonModule) namesWSGI() bool {
	return bytes.Contains(m.src, []byte("start_response")) || slices.ContainsFunc(wsgiStandardNames, func(name string) bool { return bytes.Contains(m.src, []byte(name)) })
}

func (a wsgiMark) union(b wsgiMark) wsgiMark {
	a.environ = a.environ || b.environ
	a.path = a.path || b.path
	a.start = a.start || b.start
	a.list = a.list || b.list
	a.cut = a.cut || b.cut
	a.unlisted = a.unlisted || b.unlisted
	a.test = wsgiTest{}
	if len(b.refs) == 0 {
		return a
	}
	refs := append([]wsgiRef{}, a.refs...)
	for _, ref := range b.refs {
		if !slices.Contains(refs, ref) {
			refs = append(refs, ref)
		}
	}
	a.refs = refs
	return a
}

// read walks the callback. It only follows names, so it costs one walk of each
// function that receives the environment, the callback or a part of the path.
func (c *wsgiCallback) read() {
	c.follow(c.module, c.fn, []wsgiMark{{environ: true}, {start: true}}, 0)
}

// pyParameterNames returns the name of each parameter, "" for a form without one.
func pyParameterNames(m *pythonModule, params *sitter.Node) []string {
	var out []string
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		if p.Kind() == "comment" {
			continue
		}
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
	key += " " + c.within
	for _, a := range args {
		key += fmt.Sprintf(" %t%t%t%t%t%t", a.environ, a.path, a.start, a.list, a.cut, a.unlisted)
		for _, ref := range a.refs {
			key += " " + ref.table.id() + ":" + ref.form + strconv.FormatBool(ref.group)
		}
		key += ","
	}
	if r, done := c.results[key]; done && (!r.limited || r.depth <= depth) {
		if r.uses {
			c.uses++
		}
		return r.mark
	}
	c.results[key] = wsgiResult{depth: depth} // a recursive call adds nothing
	uses, limited := c.uses, c.limited
	f := &wsgiFrame{module: m, env: map[string]wsgiMark{}, depth: depth}
	for i, name := range pyParameterNames(m, fn.ChildByFieldName("parameters")) {
		f.env[name] = wsgiMark{}
		if i < len(args) {
			f.env[name] = args[i]
		}
	}
	c.eval(f, fn.ChildByFieldName("body"))
	c.results[key] = wsgiResult{f.result, depth, c.limited > limited, c.uses > uses}
	return f.result
}

// use records that the path selects from a table, or inside one of its values. A
// test of the keys gives the start of the path only until a value is read.
func (c *wsgiCallback) use(ref wsgiRef, index wsgiMark, read bool) {
	c.uses++
	t, start := ref.table, ""
	if index.cut {
		start = strings.Trim(c.within, "/")
	}
	if !t.used {
		c.tables = append(c.tables, t)
	}
	switch {
	case ref.group && t.used:
	case read && t.selected && t.prefix != start:
		c.incomplete = true // one table under two starts
	case !t.used || read && !t.selected:
		t.prefix = start
	}
	t.used = true
	t.selected = t.selected || read && !ref.group
	t.nested = t.nested || ref.group
	t.read = t.read || ref.group && read
}

// compare records a part of the path that is tested against the keys of a table.
func (c *wsgiCallback) compare(a, b wsgiMark) {
	for _, pair := range [][2]wsgiMark{{a, b}, {b, a}} {
		for _, ref := range pair[1].refs {
			if pair[0].path && (ref.form == "map" || ref.form == "key") {
				c.use(ref, pair[0], false)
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
	out := wsgiMark{path: base.path, cut: base.cut, unlisted: base.unlisted || index.path && !base.path && len(base.refs) == 0}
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
		if index.path {
			c.use(ref, index, true)
		} else if index.selects() {
			// A key of the table: the test that chose it told the start of the path.
			c.use(ref, index, false)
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
	c.path = c.path || name == "PATH_INFO"
	return wsgiMark{path: name == "PATH_INFO"}
}

// bindItems binds the target of a loop over a value.
func (c *wsgiCallback) bindItems(f *wsgiFrame, target *sitter.Node, v wsgiMark) {
	key, value := wsgiMark{path: v.path, cut: v.cut, unlisted: v.unlisted}, wsgiMark{path: v.path, cut: v.cut, unlisted: v.unlisted}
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

// bind gives every name of an assignment target the mark; of several names only
// the first one can hold the start of the path. A write to a field or an element
// binds no name.
func (f *wsgiFrame) bind(target *sitter.Node, v wsgiMark) {
	if target == nil || target.Kind() == "attribute" || target.Kind() == "subscript" {
		return
	}
	if target.Kind() == "identifier" {
		f.env[pyText(f.module, target)] = v
	}
	for i := uint(0); i < target.NamedChildCount(); i++ {
		v.cut = v.cut || v.path && i > 0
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

// answers reports a function that has the callback, so it can answer a request.
func (f *wsgiFrame) answers() bool {
	for _, v := range f.env {
		if v.start {
			return true
		}
	}
	return false
}

func (f *wsgiFrame) shadows(name string) bool {
	_, local := f.env[strings.Split(name, ".")[0]]
	return local
}

// variable marks a module variable, which becomes a table when the path reads it.
func (c *wsgiCallback) variable(m *pythonModule, name string) wsgiMark {
	target, key, ok := c.set.moduleVariable(m, name)
	if !ok {
		c.name(m, name)
		return wsgiMark{}
	}
	if _, text := pyStaticString(target, target.vars[key]); text {
		return wsgiMark{}
	}
	id := target.file + ":" + key
	if c.variables[id] == nil {
		c.variables[id] = &wsgiTable{module: target, name: key}
		names := c.names
		c.nameItems(target, key)
		c.names = names
	}
	return wsgiMark{list: target.vars[key].Kind() == "list", refs: []wsgiRef{{c.variables[id], false, "map"}}}
}

// name records a function that is named and not called.
func (c *wsgiCallback) name(m *pythonModule, name string) {
	if target, key := c.set.resolve(m, name, 0); target != nil && target.funcs[key] != nil {
		c.named[functionKey(target, target.funcs[key])] = true
		c.names++
	}
}

// nameItems reads the statements that fill a module variable for the functions
// and the other variables in them.
func (c *wsgiCallback) nameItems(m *pythonModule, name string) {
	for _, statement := range m.fillings(name) {
		pyWalk(statement, func(n *sitter.Node) {
			c.work++
			if c.work <= staticWorkLimit && (n.Kind() == "identifier" || n.Kind() == "attribute") {
				c.variable(m, pyText(m, n))
			}
		})
	}
}

// fillings returns the statements outside functions that start with a name:
// NAME = ..., NAME[key] = ..., NAME.update(...).
func (m *pythonModule) fillings(name string) []*sitter.Node {
	if m.fills == nil {
		m.fills = map[string][]*sitter.Node{}
		var walk func(*sitter.Node)
		walk = func(n *sitter.Node) {
			switch n.Kind() {
			case "function_definition", "class_definition":
				return
			case "expression_statement":
				text := pyText(m, n)
				if end := strings.IndexAny(text, " =[.:"); end > 0 {
					m.fills[text[:end]] = append(m.fills[text[:end]], n)
				}
				return
			}
			for i := uint(0); i < n.NamedChildCount(); i++ {
				walk(n.NamedChild(i))
			}
		}
		walk(m.tree.RootNode())
	}
	return m.fills[name]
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
