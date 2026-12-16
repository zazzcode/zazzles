package langpy

import (
	"sort"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// wsgiEntries registers WSGI callables whose request path selects a function
// from a table. Each item of the table is a separate entry with that item's
// function bound to what the path selects. The table, the path prefix and the
// selecting function come from how the callable uses them, never from names.
func (s *pythonSet) wsgiEntries(out *[]pythonRoute) {
	if !s.namesWSGIKeys() {
		return
	}
	// covered holds the functions that some entry runs: they are no application
	// of their own, so they leave no gap of their own.
	covered := map[string]bool{}
	var unresolved []*wsgiCallback
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || m.tree.RootNode().HasError() || testHarnessFile(file) {
			continue
		}
		s.contain("WSGI entry discovery", m, func() {
			for _, fn := range m.wsgiCallables() {
				c := &wsgiCallback{set: s, module: m, fn: fn, followed: map[string]bool{}, results: map[string]wsgiMark{}, variables: map[string]*wsgiTable{}, ids: map[string]*wsgiTable{}}
				c.read()
				before := len(*out)
				complete := c.register(out, covered)
				if len(*out) > before {
					for key := range c.followed {
						covered[key] = true
					}
					if !complete {
						s.gaps = append(s.gaps, c.gap("The path table of this WSGI function is listed only in part; the remaining paths have no entry"))
					}
				} else if c.environment {
					unresolved = append(unresolved, c)
				}
			}
		})
	}
	for _, c := range unresolved {
		if !covered[functionKey(c.module, c.fn)] {
			s.gaps = append(s.gaps, c.gap("No path of this WSGI function is resolved; the function has no entry"))
		}
	}
}

func functionKey(m *pythonModule, fn *sitter.Node) string {
	return m.file + ":" + strconv.Itoa(int(fn.StartByte()))
}

// wsgiCallables returns, in source order, the functions of two parameters that
// call the second one, pass both on in one call, or pass the second one alone to a
// function. These forms are common to many callbacks: only a WSGI name that it
// reads, found later, makes it a WSGI callable.
func (m *pythonModule) wsgiCallables() []*sitter.Node {
	var out []*sitter.Node
	for _, fn := range m.funcs {
		params := fn.ChildByFieldName("parameters")
		if params == nil || params.NamedChildCount() != 2 {
			continue
		}
		if m.usesCallback(fn.ChildByFieldName("body"), pyText(m, params.NamedChild(0)), pyText(m, params.NamedChild(1))) {
			out = append(out, fn)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartByte() < out[j].StartByte() })
	return out
}

// usesCallback reports a call of name, or a call that hands it on: f(first, name),
// or f(name) with f a function of the module or an imported one. A helper such as
// value(environ, name), which looks name up in the query string, does neither.
func (m *pythonModule) usesCallback(n *sitter.Node, first, name string) bool {
	if n == nil {
		return false
	}
	if n.Kind() == "call" {
		callee, args := pyText(m, n.ChildByFieldName("function")), pyArgs(n)
		if callee == name {
			return true
		}
		for i, arg := range args {
			if arg.Kind() != "identifier" || pyText(m, arg) != name {
				continue
			}
			_, imported := m.imports[callee]
			if i > 0 && pyText(m, args[i-1]) == first || len(args) == 1 && (imported || m.funcs[callee] != nil) {
				return true
			}
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if m.usesCallback(n.NamedChild(i), first, name) {
			return true
		}
	}
	return false
}

func (c *wsgiCallback) gap(detail string) analysis.Gap {
	return analysis.Gap{Kind: "python_wsgi_paths_unresolved", Detail: detail, At: parse.Span(c.module.file, c.fn)}
}

// register adds the entries of every path table the callback uses. It reports
// whether every item of those tables has its entry.
func (c *wsgiCallback) register(out *[]pythonRoute, covered map[string]bool) bool {
	complete := c.work <= staticWorkLimit
	if len(c.tables) == 0 {
		return complete
	}
	count := 0
	// Reading a table must not register routes of other frameworks a second time.
	f := &pythonStatic{set: c.set, module: c.module, env: map[string]*pythonStaticValue{}, stack: map[string]bool{}, work: &count, routes: &[]pythonRoute{}}
	for _, table := range c.tables {
		values, listed := f.pathTable(table)
		keys, ok := staticItems(values)
		complete = complete && listed && ok
		c.frozen = cloneFiniteRegistry(values)
		before := len(*out)
		unselected := false
		for _, key := range keys {
			value := values.fields[key.text]
			items, group := staticItems(value)
			switch {
			case !pathKey(key):
				complete = false
			case value.fn != nil && value.module != nil:
				complete = c.entry(out, covered, table, key, nil, value, nil) && complete
			case group:
				for i, item := range items {
					target := item
					if value.fields != nil {
						target = value.fields[item.text]
					} else if item.fn != nil {
						item = staticText(strconv.Itoa(i))
					}
					direct := target.fn != nil && target.module != nil
					var selector, selected *pythonStaticValue
					if !direct || !table.read {
						selector, selected = c.selection(f, key, item)
					}
					switch {
					case selector != nil:
						complete = c.entry(out, covered, table, key, item, selected, selector) && complete
					case direct && table.nested:
						complete = c.entry(out, covered, table, key, item, target, nil) && complete
					case direct || !staticScalar(target):
						complete = false
					default:
						unselected = true
					}
				}
			default:
				complete = complete && staticScalar(value)
			}
		}
		// Names that nothing selects matter only in a table that selects functions.
		complete = complete && (!unselected || len(*out) == before)
	}
	return complete && count <= staticWorkLimit
}

// pathKey reports a key that a part of a path can equal. Other keys, such as a
// tuple, have no text of their own here.
func pathKey(key *pythonStaticValue) bool {
	_, err := strconv.Atoi(key.text)
	return key.proofString || err == nil
}

// staticScalar reports plain data: a value that is certainly no handler.
func staticScalar(v *pythonStaticValue) bool {
	return v.known && v.module == nil && v.class == nil && v.instance == nil && !v.receiver && v.items == nil && v.fields == nil
}

// selection runs the functions that the callback calls with two parts of the
// path until one of them returns the function for this key and item.
func (c *wsgiCallback) selection(f *pythonStatic, key, item *pythonStaticValue) (selector, selected *pythonStaticValue) {
	for _, sel := range c.selectors {
		if v := f.invoke(c.fn, sel, []*pythonStaticValue{staticText(key.text), staticText(item.text)}); v.fn != nil && v.module != nil {
			return sel, v
		}
	}
	return nil, nil
}

// entry registers one item of a table and the function it stands for: target
// itself, or what selector returns. It returns false when the scan limit drops it.
func (c *wsgiCallback) entry(out *[]pythonRoute, covered map[string]bool, table *wsgiTable, key, item, target, selector *pythonStaticValue) bool {
	if len(*out) >= 3333 {
		return false
	}
	covered[functionKey(target.module, target.fn)] = true
	m, fn := c.module, c.fn
	path, id := key.text, ":"+key.text
	if !strings.HasPrefix(path, "/") {
		prefix := c.prefix
		if table.prefix != "" {
			prefix = strings.TrimRight(table.prefix, "/")
		}
		if !strings.HasPrefix("/"+path+"/", prefix+"/") || prefix == "" {
			path = prefix + "/" + path // else the key holds the start itself
		}
	}
	if item != nil {
		path, id = path+"/"+item.text, id+":"+item.text
	}
	if item != nil || !strings.HasPrefix(key.text, "/") {
		path = "/" + strings.Trim(path, "/")
	}
	recv := pythonReceiver{kind: "wsgi", evidence: []analysis.Evidence{m.evidence("receiver_binding", fn)}}
	reg := pythonRegistration{m, fn, fn, fn, fn.ChildByFieldName("name"), recv, "", path, ""}
	route := c.set.routeFromRegistration(reg, fn, "GET")
	route.generated = true
	route.dispatch = &pythonBoundCallable{module: target.module, fn: target.fn, evidence: []analysis.Evidence{m.evidence("registry_item", fn)}}
	if selector == nil {
		route.table = table
	} else {
		route.dispatch.evidence = append([]analysis.Evidence{selector.module.evidence("registry_selector", selector.fn)}, route.dispatch.evidence...)
		if c.frozen != nil && key.proofString && item.proofString {
			route.selector = &pythonSelectorBinding{selector: &pythonBoundCallable{module: selector.module, fn: selector.fn}, arguments: []string{key.text, item.text}, target: route.dispatch, registry: c.frozen, registryModule: table.module, registryName: table.name}
		}
	}
	route.provenance = append([]analysis.Evidence{m.evidence("entry_registration", fn)}, key.evidence...)
	route.instance = m.file + ":" + m.hash + ":wsgi"
	route.route.ID += id
	if other := c.ids[route.route.ID]; other != nil && other != table {
		// Two tables hold this path: their functions stay apart.
		route.route.ID += ":" + table.module.file + ":" + table.name
	} else {
		c.ids[route.route.ID] = table
	}
	*out = append(*out, route)
	return true
}

// pathTable lists a table. A table that also changes after its definition, or
// that has a key nothing here can name, gives the pairs of its literal and false.
func (f *pythonStatic) pathTable(table *wsgiTable) (*pythonStaticValue, bool) {
	h := *f
	h.module = table.module
	if v := h.lookup(table.name); v.fields != nil {
		return v, true
	}
	n := table.module.vars[table.name]
	if n.Kind() != "dictionary" {
		return nil, false
	}
	out := &pythonStaticValue{known: true, fields: map[string]*pythonStaticValue{}, keys: map[string][]analysis.Evidence{}, keyStrings: map[string]bool{}}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		pair := n.NamedChild(i)
		if key := h.eval(pair.ChildByFieldName("key")); key.known {
			out.fields[key.text] = h.eval(pair.ChildByFieldName("value"))
			out.keys[key.text] = key.evidence
			out.keyStrings[key.text] = key.proofString
		}
	}
	return out, false
}
