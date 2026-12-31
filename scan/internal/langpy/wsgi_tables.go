package langpy

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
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
	// open is the name of an import of the table, when another import of it can apply.
	open string
}

func (t *wsgiTable) id() string { return t.module.file + ":" + t.name }

// wsgiCallback follows the request path through one WSGI callable and the
// functions it calls. It collects names only; register evaluates the tables.
type wsgiCallback struct {
	set    *pythonSet
	module *pythonModule
	fn     *sitter.Node
	// environment: the first parameter is read or given to code that is not read.
	// callback: the second one is called with a status and headers, or given to such
	// code. official: it has the name of the WSGI standard. standard: a
	// name of the standard is read from the first one, or the second one is called
	// with the text of a status or a list.
	environment, callback, official, standard bool
	// incomplete: a path is handled that no listed table holds.
	incomplete bool
	// within is the literal start of the path in the code that is being read.
	within string
	tables []*wsgiTable
	// uses counts the reads and tests of a table, names the functions that the code
	// names or gives the callback.
	uses, names int
	// rest is set while the rest of a block runs for single paths only: uses+1 at
	// its start.
	rest int
	// selectors are the functions called with two parts of the path, the inner
	// one of two nested calls first.
	selectors []*pythonStaticValue
	variables map[string]*wsgiTable
	// followed holds the functions read, named those that are only named, also in a
	// table, wrapped those that code which is not read gets; results holds what each
	// function read gave for its arguments.
	followed, named, wrapped map[string]bool
	results                  map[string]wsgiResult
	frozen                   *pythonStaticValue
	guessed                  string // of the table that is read now, see pythonStatic
	// ids holds the table and the function of each entry ID.
	ids  map[string]string
	work int
}

// wsgiResult is what a function gave when it was read. uses is 1 when it used a table.
type wsgiResult struct {
	mark wsgiMark
	uses int
}

// wsgiMark is what one value means for the search. A zero mark means nothing.
type wsgiMark struct {
	environ, path bool
	// start is the callback that sends a status and headers, headers a list of them.
	start, headers bool
	// cut: this part of the path lacks the start of the path. raw: it still has the
	// first slash, so a split gives the first part of the path as its item 1.
	cut, raw bool
	// chosen: the path selected this value from a table, or a selecting function
	// returned it.
	chosen bool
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
var wsgiPassThrough = map[string]bool{
	"str": true, "int": true, "list": true, "tuple": true, "set": true, "reversed": true, "next": true, "dict": true,
	analysispacks.PythonSorted: true, analysispacks.PythonIter: true, analysispacks.PythonFilter: true,
	analysispacks.PythonUnquote: true, analysispacks.PythonUnquotePlus: true, analysispacks.PythonPosixNormpath: true, analysispacks.PythonPathNormpath: true}

// wsgiStandardNames are the names that PEP 3333 defines: the second parameter and
// the environment keys. HTTP_ starts the name of each request header.
var wsgiStandardNames = []string{"start_response", "PATH_INFO", "QUERY_STRING", "REQUEST_METHOD", "SCRIPT_NAME", "CONTENT_TYPE", "CONTENT_LENGTH", "SERVER_NAME", "SERVER_PORT", "SERVER_PROTOCOL",
	"wsgi.version", "wsgi.url_scheme", "wsgi.input", "wsgi.errors", "wsgi.multithread", "wsgi.multiprocess", "wsgi.run_once"}

// namesWSGI reports a name of the standard in the source of a module. It is also
// the cheap test before any function is read: without such a name in some module
// there is neither an entry nor a gap.
func (m *pythonModule) namesWSGI() bool {
	return bytes.Contains(m.src, []byte("HTTP_")) || namesStandard(string(m.src))
}

func namesStandard(text string) bool {
	return slices.ContainsFunc(wsgiStandardNames, func(name string) bool { return strings.Contains(text, name) })
}

// wsgiHeaders reports a list with a pair that starts with a text, such as
// [("Content-Type", kind)].
func wsgiHeaders(n *sitter.Node) bool {
	return n.Kind() == "list" && slices.ContainsFunc(named(n), func(item *sitter.Node) bool {
		pair := named(item)
		return item.Kind() == "tuple" && len(pair) == 2 && pair[0].Kind() == "string"
	})
}

func (a wsgiMark) union(b wsgiMark) wsgiMark {
	a.environ = a.environ || b.environ
	a.path = a.path || b.path
	a.start = a.start || b.start
	a.headers = a.headers || b.headers
	a.cut = a.cut || b.cut
	a.raw = a.raw || b.raw
	a.chosen = a.chosen || b.chosen
	a.unlisted = a.unlisted || b.unlisted
	a.test = wsgiTest{}
	if len(b.refs) == 0 {
		return a
	}
	a.refs = slices.Clone(a.refs)
	for _, ref := range b.refs {
		if !slices.Contains(a.refs, ref) {
			a.refs = append(a.refs, ref)
		}
	}
	return a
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
	c.followed[functionKey(m, fn)] = true
	running := fmt.Sprint(functionKey(m, fn), c.within, args)
	key := fmt.Sprint(depth, running)
	for _, k := range []string{running, key} {
		if r, done := c.results[k]; done {
			c.uses += r.uses
			return r.mark
		}
	}
	c.results[running] = wsgiResult{} // a recursive call adds nothing
	defer delete(c.results, running)
	uses := c.uses
	f := &wsgiFrame{module: m, env: map[string]wsgiMark{}, depth: depth}
	for i, name := range pyParameterNames(m, fn.ChildByFieldName("parameters")) {
		f.env[name] = wsgiMark{}
		if i < len(args) {
			f.env[name] = args[i]
			c.official = c.official || args[i].start && name == "start_response"
		}
	}
	c.eval(f, fn.ChildByFieldName("body"))
	c.results[key] = wsgiResult{f.result, min(c.uses-uses, 1)}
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
	return v.path || slices.ContainsFunc(v.refs, func(ref wsgiRef) bool { return ref.form == "key" && ref.table.used })
}

// item is what a read with this index gives.
func (c *wsgiCallback) item(base, index wsgiMark) wsgiMark {
	out := wsgiMark{path: base.path, cut: base.cut, raw: base.raw, chosen: base.chosen, unlisted: base.unlisted || index.path && !base.path && len(base.refs) == 0}
	for _, ref := range base.refs {
		if ref.form == "key" {
			out.refs = append(out.refs, ref) // an element of a list of keys
		}
		if ref.form != "map" || !index.path && !slices.Contains(index.refs, wsgiRef{ref.table, ref.group, "key"}) {
			continue
		}
		if index.path {
			c.use(ref, index, true)
		} else if index.selects() {
			// A key of the table: the test that chose it told the start of the path.
			c.use(ref, index, false)
			ref.table.read = ref.table.read || ref.group
		}
		out.chosen = true
		if !ref.group {
			out.refs = append(out.refs, wsgiRef{ref.table, true, "map"})
		}
	}
	return out
}

// environmentRead reads a key of the environment. A request header is no sign of
// the standard: other code has mappings of them too.
func (c *wsgiCallback) environmentRead(f *wsgiFrame, key *sitter.Node) wsgiMark {
	name, _ := f.literal(key)
	c.environment = true
	c.standard = c.standard || slices.Contains(wsgiStandardNames, name)
	return wsgiMark{path: name == "PATH_INFO", raw: name == "PATH_INFO"}
}

// gives records that code which is not read gets a value. A second parameter that
// has not the name of the standard must be given together with the first one.
func (c *wsgiCallback) gives(v wsgiMark) {
	c.environment = c.environment || v.environ
	c.callback = c.callback || v.start && (v.environ || c.official)
}

// part is an item, or a slice, of a part of the path. Any but [0], [:n] and [0:n]
// lacks the start of the path; with the first slash still there, 1 is its start.
func (v wsgiMark) part(index string) wsgiMark {
	first, _, slice := strings.Cut(index, ":")
	switch first = strings.TrimSpace(first); {
	case !v.path || first == "0" || slice && first == "":
	case v.raw && first == "1":
		v.raw = false
	default:
		v.cut, v.raw = true, false
	}
	return v
}

// bindItems binds the target of a loop over a value.
func (c *wsgiCallback) bindItems(f *wsgiFrame, target *sitter.Node, v wsgiMark) {
	c.gives(v)
	key := wsgiMark{path: v.path, cut: v.cut, raw: v.raw, unlisted: v.unlisted}
	value := key
	for _, ref := range v.refs {
		if ref.form != "values" {
			key.refs = append(key.refs, wsgiRef{ref.table, ref.group, "key"})
		}
		if (ref.form == "values" || ref.form == "items") && !ref.group {
			value.refs, value.chosen = append(value.refs, wsgiRef{ref.table, true, "map"}), true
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
		f.bind(target.NamedChild(i), v.part(strconv.Itoa(int(i))))
	}
}

// answers reports a function that has the callback, so it can answer a request.
func (f *wsgiFrame) answers() bool {
	return slices.ContainsFunc(slices.Collect(maps.Values(f.env)), func(v wsgiMark) bool { return v.start })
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
		for _, filled := range target.fillings(key) {
			c.variable(target, filled)
		}
		c.names = names
	}
	if !c.set.certain(m, name) {
		c.variables[id].open = name
	}
	return wsgiMark{headers: wsgiHeaders(target.vars[key]), refs: []wsgiRef{{c.variables[id], false, "map"}}}
}

// name records a function that is named and not called.
func (c *wsgiCallback) name(m *pythonModule, name string) {
	if key := c.function(m, name); key != "" {
		c.named[key] = true
		c.names++
	}
}

// function returns the key of the project function that a name stands for, or "".
func (c *wsgiCallback) function(m *pythonModule, name string) string {
	if target, key := c.set.resolve(m, name, 0); target != nil && target.funcs[key] != nil {
		return functionKey(target, target.funcs[key])
	}
	return ""
}

// fillings returns the names in the statements outside functions that fill a
// variable: NAME = ..., NAME[key] = ..., NAME.update(...).
func (m *pythonModule) fillings(name string) []string {
	if m.fills == nil {
		m.fills = map[string][]string{}
		var walk func(*sitter.Node)
		walk = func(n *sitter.Node) {
			switch n.Kind() {
			case "function_definition", "class_definition":
				return
			case "expression_statement":
				text := pyText(m, n)
				if end := strings.IndexAny(text, " =[.:"); end > 0 {
					m.fills[text[:end]] = append(m.fills[text[:end]], m.valueNames(n)...)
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

// valueNames returns each name in a statement once, without the keys of
// dictionaries.
func (m *pythonModule) valueNames(n *sitter.Node) (out []string) {
	switch n.Kind() {
	case "string":
		return nil
	case "identifier", "attribute":
		return []string{pyText(m, n)}
	case "pair":
		return m.valueNames(n.ChildByFieldName("value"))
	}
	for _, child := range named(n) {
		out = append(out, m.valueNames(child)...)
	}
	slices.Sort(out)
	return slices.Compact(out)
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
