package langpy

import (
	"slices"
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
	names := func(file string) bool { return s.modules[file] != nil && s.modules[file].namesWSGI() }
	if !slices.ContainsFunc(s.files, names) {
		return
	}
	var callbacks, others []*wsgiCallback
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || m.tree.RootNode().HasError() || testHarnessFile(file) {
			continue
		}
		s.contain("WSGI entry discovery", m, func() {
			for _, fn := range m.wsgiCallables() {
				c := &wsgiCallback{set: s, module: m, fn: fn, followed: map[string]bool{}, named: map[string]bool{}, results: map[string]wsgiResult{}, variables: map[string]*wsgiTable{}, ids: map[string]string{}}
				if c.read(); c.isWSGI() {
					callbacks = append(callbacks, c)
				} else if c.handed {
					others = append(others, c)
				}
			}
		})
	}
	for _, c := range others {
		// It gives both parameters to a handler, and names a WSGI callable as one.
		if slices.ContainsFunc(callbacks, func(d *wsgiCallback) bool { return c.named[d.key()] }) {
			callbacks = append(callbacks, c)
		}
	}
	// covered holds the functions that an entry runs: they are no application of
	// their own, so they leave no gap of their own.
	covered := map[string]bool{}
	var unresolved []*wsgiCallback
	for _, c := range callbacks {
		if c.partOf(callbacks) {
			continue
		}
		s.contain("WSGI entry discovery", c.module, func() {
			before := len(*out)
			complete := c.register(out, covered)
			if len(*out) == before {
				unresolved = append(unresolved, c)
			} else if !complete || c.incomplete {
				s.gaps = append(s.gaps, c.gap("Only a part of the paths of this WSGI function is listed; the other paths have no entry"))
			}
		})
	}
	for _, c := range unresolved {
		if !covered[c.key()] {
			s.gaps = append(s.gaps, c.gap("No path of this WSGI function is resolved; the function has no entry"))
		}
	}
}

// isWSGI reports the use of both parameters that makes a function a WSGI callable.
// When code that is not read gets the environment, the module must name the standard.
func (c *wsgiCallback) isWSGI() bool {
	used := c.path || c.answers || c.handed
	return c.callback && (c.environment && used || c.given && (used || c.pair) && c.module.namesWSGI())
}

func functionKey(m *pythonModule, fn *sitter.Node) string {
	return m.file + ":" + strconv.Itoa(int(fn.StartByte()))
}

func (c *wsgiCallback) key() string { return functionKey(c.module, c.fn) }

// partOf reports a callable that another one calls, or names for example in its
// table, and whose tables the other one reads too. The other one stands for both.
func (c *wsgiCallback) partOf(callbacks []*wsgiCallback) bool {
	for _, d := range callbacks {
		if !d.named[c.key()] && (!d.followed[c.key()] || c.followed[d.key()]) || d == c || c.named[d.key()] {
			continue
		}
		missing := func(t *wsgiTable) bool {
			return !slices.ContainsFunc(d.tables, func(u *wsgiTable) bool { return u.id() == t.id() })
		}
		if !slices.ContainsFunc(c.tables, missing) {
			return true
		}
	}
	return false
}

// wsgiCallables returns, in source order, the functions that can be called with
// two arguments and that call the second one, hand it on or give it another name.
// Many functions do: what they read and how they call it, found later, makes one a
// WSGI callable.
func (m *pythonModule) wsgiCallables() []*sitter.Node {
	var out []*sitter.Node
	for _, fn := range m.funcs {
		second := secondOfTwo(m, fn.ChildByFieldName("parameters"))
		used := false
		pyWalk(fn.ChildByFieldName("body"), func(n *sitter.Node) {
			if second == "" || n.Kind() != "identifier" || pyText(m, n) != second || n.Parent() == nil {
				return
			}
			switch n.Parent().Kind() {
			case "call", "argument_list", "keyword_argument", "assignment", "expression_list":
				used = true
			}
		})
		if used {
			out = append(out, fn)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartByte() < out[j].StartByte() })
	return out
}

// secondOfTwo returns the name of the second parameter of a function that can be
// called with two arguments: further ones have a default.
func secondOfTwo(m *pythonModule, params *sitter.Node) string {
	names := pyParameterNames(m, params)
	for i, p := range named(params) {
		plain := p.Kind() == "identifier" || p.Kind() == "typed_parameter" && p.NamedChild(0).Kind() == "identifier"
		if i < 2 && !plain && !strings.Contains(p.Kind(), "default") || i >= 2 && plain {
			return ""
		}
	}
	if len(names) < 2 {
		return ""
	}
	return names[1]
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
	f := &pythonStatic{noComments: true, set: c.set, module: c.module, env: map[string]*pythonStaticValue{}, stack: map[string]bool{}, work: &count, routes: &[]pythonRoute{}}
	for _, table := range c.tables {
		values, listed := f.pathTable(table)
		keys, ok := staticItems(values)
		changed := c.set.staticInvalid[table.id()]
		complete = complete && (listed || changed) && ok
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
		complete = complete && (!changed || len(*out) > before)
		if changed && len(*out) > before {
			gap := c.gap("The path table of this WSGI function can change after its definition: a listed path can have another function, and other paths have no entry")
			c.set.gaps = append(c.set.gaps, gap)
			for i := before; i < len(*out); i++ {
				(*out)[i].gaps = append((*out)[i].gaps, gap)
			}
		}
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
	if table.prefix != "" {
		path = table.prefix + "/" + strings.TrimPrefix(path, "/")
	}
	if item != nil {
		path, id = path+"/"+item.text, id+":"+item.text
	}
	if path != key.text || !strings.HasPrefix(path, "/") {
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
	// The same path can stand in two tables, whose functions stay apart, or twice in
	// one, where an equal item is the same entry.
	same := table.id() + ":" + functionKey(target.module, target.fn)
	for id, n := route.route.ID, 1; c.ids[route.route.ID] != ""; n++ {
		if c.ids[route.route.ID] == same {
			return true
		}
		route.route.ID = id + ":" + table.id() + strings.Repeat(":", n-1)
	}
	c.ids[route.route.ID] = same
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
