package langpy

import (
	"cmp"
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
	var callbacks []*wsgiCallback
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || m.tree.RootNode().HasError() || testHarnessFile(file) {
			continue
		}
		s.contain("WSGI entry discovery", m, func() {
			for _, fn := range m.wsgiCallables() {
				c := &wsgiCallback{set: s, module: m, fn: fn, followed: map[string]bool{}, named: map[string]bool{}, wrapped: map[string]bool{}, results: map[string]wsgiResult{}, variables: map[string]*wsgiTable{}, ids: map[string]string{}}
				c.follow(m, fn, []wsgiMark{{environ: true}, {start: true}}, 0)
				if c.isWSGI() {
					callbacks = append(callbacks, c)
				}
			}
		})
	}
	// covered holds the functions that an entry runs: they are no application of
	// their own, so they leave no gap of their own.
	covered := map[string]bool{}
	var unresolved []*wsgiCallback
	for _, c := range applications(callbacks) {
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

// isWSGI reports a WSGI callable: it reads its first parameter or gives it away,
// it calls the second one or gives it away, and something names the standard. A
// walk that stopped at its limit can have missed the first two.
func (c *wsgiCallback) isWSGI() bool {
	return c.environment && c.callback && (c.official || c.standard) || c.work > staticWorkLimit && namesStandard(pyText(c.module, c.fn))
}

func functionKey(m *pythonModule, fn *sitter.Node) string {
	return m.file + ":" + strconv.Itoa(int(fn.StartByte()))
}

func (c *wsgiCallback) key() string { return functionKey(c.module, c.fn) }

// covers reports another callable that this one calls, or names for example in its
// table, and whose tables this one reads too. This one stands for both, unless the
// other one does the same: then a name counts more than a call. What code that is
// not read does with a function it gets is not known, so that function stays.
func (c *wsgiCallback) covers(d *wsgiCallback) bool {
	covers := c.named[d.key()] && !c.wrapped[d.key()] || c.followed[d.key()] && !d.followed[c.key()]
	return c != d && covers && !d.named[c.key()] && !slices.ContainsFunc(d.tables, func(t *wsgiTable) bool {
		return !slices.ContainsFunc(c.tables, func(u *wsgiTable) bool { return u.id() == t.id() })
	})
}

// applications leaves out each callable that a remaining one stands for, directly
// or through others. Callables that only stand for each other all remain.
func applications(callbacks []*wsgiCallback) []*wsgiCallback {
	covered := map[*wsgiCallback]bool{}
	var cover func(*wsgiCallback)
	cover = func(c *wsgiCallback) {
		for _, d := range callbacks {
			if !covered[d] && c.covers(d) {
				covered[d] = true
				cover(d)
			}
		}
	}
	for _, c := range callbacks {
		if !slices.ContainsFunc(callbacks, func(d *wsgiCallback) bool { return d.covers(c) }) {
			cover(c)
		}
	}
	return slices.DeleteFunc(slices.Clone(callbacks), func(c *wsgiCallback) bool { return covered[c] })
}

// wsgiCallables returns, in source order, the functions that can be called with
// two arguments and that read both of them or give them away. Many functions do:
// how they use them, found later, makes one a WSGI callable.
func (m *pythonModule) wsgiCallables() []*sitter.Node {
	var out []*sitter.Node
	tests := []string{"comparison_operator", "if_statement", "not_operator", "return_statement"}
	for _, fn := range m.funcs {
		first, second := firstTwo(m, fn.ChildByFieldName("parameters"))
		read, given := false, false
		pyWalk(fn.ChildByFieldName("body"), func(n *sitter.Node) {
			if second == "" || n.Kind() != "identifier" {
				return
			}
			name, parent := pyText(m, n), n.Parent()
			if kind := parent.Kind(); !slices.Contains(tests, kind) && (kind != "attribute" || parent.Parent().Kind() == "call") {
				read, given = read || name == first, given || name == second
			}
		})
		if read && given {
			out = append(out, fn)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartByte() < out[j].StartByte() })
	return out
}

// firstTwo returns the names of the first two parameters of a function that can be
// called with two arguments: further ones have a default.
func firstTwo(m *pythonModule, params *sitter.Node) (string, string) {
	names := append(pyParameterNames(m, params), "", "")
	for i, p := range named(params) {
		plain := p.Kind() == "identifier" || p.Kind() == "typed_parameter" && p.NamedChild(0).Kind() == "identifier"
		if i < 2 && !plain && !strings.Contains(p.Kind(), "default") || i >= 2 && plain {
			return "", ""
		}
	}
	return names[0], names[1]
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
	f := &pythonStatic{noComments: true, guessed: &c.guessed, set: c.set, module: c.module, env: map[string]*pythonStaticValue{}, stack: map[string]bool{}, work: &count, routes: &[]pythonRoute{}}
	for _, table := range c.tables {
		c.guessed = table.open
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
			if !group {
				items = []*pythonStaticValue{nil}
			}
			for i, item := range items {
				target := value
				var selector, selected *pythonStaticValue
				if group {
					if target = item; value.fields != nil {
						target = value.fields[item.text]
					} else if item.fn != nil {
						item = staticText(strconv.Itoa(i))
					}
					if !target.function() || !table.read {
						selector, selected = c.selection(f, key, item)
					}
				}
				switch {
				case !pathKey(key):
					complete = false
				case selector != nil:
					complete = c.entry(out, covered, table, key, item, selected, selector) && complete
				case target.function() && (!group || table.nested):
					complete = c.entry(out, covered, table, key, item, target, nil) && complete
				case target.function() || !staticScalar(target):
					complete = false
				default:
					unselected = unselected || group
				}
			}
		}
		// Names that nothing selects matter only in a table that selects functions.
		complete = complete && (!unselected || len(*out) == before) && (!changed || len(*out) > before)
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

func (v *pythonStaticValue) function() bool { return v.fn != nil && v.module != nil }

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
		if v := f.invoke(c.fn, sel, []*pythonStaticValue{staticText(key.text), staticText(item.text)}); v.function() {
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
	if open := cmp.Or(target.open, c.guessed); open != "" {
		gap := analysis.Gap{Kind: "python_call_unresolved", Detail: openDetail + open, At: parse.Span(m.file, fn)}
		route.dispatch.open, route.gaps = &gap, append(route.gaps, gap)
	}
	if selector == nil {
		route.table = table
	} else {
		route.selecting = &pythonBoundCallable{module: selector.module, fn: selector.fn}
		route.dispatch.evidence = append([]analysis.Evidence{selector.module.evidence("registry_selector", selector.fn)}, route.dispatch.evidence...)
		if c.frozen != nil && key.proofString && item.proofString {
			route.selector = &pythonSelectorBinding{selector: route.selecting, arguments: []string{key.text, item.text}, target: route.dispatch, registry: c.frozen, registryModule: table.module, registryName: table.name}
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
