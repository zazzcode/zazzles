package langpy

import (
	"slices"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// unpackedData is what the mappings of a render call give to the template.
type unpackedData struct {
	open map[string]bool // by name: the mapping that holds it is not fully read
	rest pythonValue     // what the open mappings hold under any other name
}

// inlineTemplate reads the arguments once, so that the template compiler and the HTML
// output have the same text, whether it is given by position, by name or in a mapping.
func (f *pythonFlow) inlineTemplate(n, fn *sitter.Node, nodes []*sitter.Node, values []pythonValue, all pythonValue, keywords []*sitter.Node, named []pythonValue) {
	m := f.module
	var first, source, openAt *sitter.Node // openAt is the first mapping that is not read
	var whole, v, unread pythonValue
	locals, data, inMapping := map[string]pythonValue{}, &unpackedData{open: map[string]bool{}}, false
	for i, node := range nodes {
		if node.IsExtra() {
			continue
		}
		if first == nil {
			first, whole = node, values[i]
		}
		if node.Kind() != "dictionary_splat" {
			source, v = node, values[i]
			if node.Kind() == "list_splat" {
				f.openMapping(n)
			}
			break // mappings with a text by position have no other
		}
	}
	for i, node := range nodes {
		if node.Kind() != "dictionary_splat" {
			continue
		}
		f.unpacked = data
		read := f.readMapping(node, n, values[i])
		for name, value := range values[i].fields {
			locals[name], data.open[name] = value, !read
		}
		if !read {
			f.openMapping(n)
			if openAt == nil {
				openAt, unread = node, values[i]
				unread.unknown = true
			}
			rest := values[i]
			rest.fields = nil
			data.rest = pyCombine(data.rest, rest)
		} else if text, ok := locals["source"]; ok && source == nil {
			source, v, inMapping = node, text, true
			delete(locals, "source")
			if !text.constant || len(text.deps) > 0 {
				v, inMapping = values[i], false // the text is not known: any part can be in it
				v.unknown = true
			}
		}
	}
	defer func() { f.unpacked = nil }()
	for i, node := range keywords {
		if name := pyText(m, node.Parent().ChildByFieldName("name")); name == "source" {
			source, v, inMapping = node, named[i], false
		} else {
			locals[name] = named[i]
			delete(data.open, name)
		}
	}
	if source == nil {
		source, v = first, whole
		if openAt != nil {
			source, v = openAt, unread
		} else {
			f.openMapping(n)
		}
	}
	if source == nil {
		return
	}
	// The first argument can be the template text. It stays one next to a text given in
	// another way, until outputs of that text are recorded with all of its sources.
	kept := (inMapping || !sameNode(first, source)) && len(whole.deps) > 0
	text := v
	if kept && len(v.deps) > 0 {
		text = pyCombine(v, whole)
	}
	recorded := len(f.report.Uses)
	f.interpreterOperation(n, fn, []*sitter.Node{source}, []pythonValue{text})
	if len(v.deps) > 0 {
		f.recordXSS(m.evidence("template_source", source), v, "html_text", []analysis.Evidence{m.evidence("render_binding", n)})
	} else if v.unnamed != nil {
		// The template comes from a name whose value is not known, and it decides whether
		// the page escapes its data. A number or no content holds no markup in any template.
		all.deps = slices.DeleteFunc(slices.Clone(all.deps), func(d pythonDep) bool {
			return d.protection == "numeric" || d.protection == "non_content"
		})
		page := pyProtect(all, "unknown")
		page.gaps = append(slices.Clone(page.gaps), *v.unnamed)
		f.recordXSS(m.evidence("template_source", source), page, "unknown", []analysis.Evidence{m.evidence("render_binding", n)})
	} else if v.constant {
		at := source
		if inMapping {
			at = n
		}
		file := m.evidence("inline_template", at)
		file.Text = v.literal
		f.templateOutputs(n, file, locals, true)
		kept = kept && !f.recordedFrom(recorded, whole)
	} else if len(all.deps) > 0 {
		f.keepGaps([]analysis.Gap{f.gap("template_parse_unresolved", "The text of the inline template is not known", n)})
	}
	if !kept {
		return
	}
	whole.unknown = true // raw stays raw, and nothing here escapes a template text
	if len(v.deps) == 0 {
		f.interpreterOperation(n, fn, []*sitter.Node{first}, []pythonValue{whole})
	}
	f.recordXSS(m.evidence("template_source", first), whole, "html_text", []analysis.Evidence{m.evidence("render_binding", n)})
}

// recordedFrom reports that the HTML outputs recorded since a place have each source of v.
func (f *pythonFlow) recordedFrom(from int, v pythonValue) bool {
	written := map[analysis.Span]bool{}
	for _, u := range f.report.Uses[from:] {
		for _, d := range u.Dependencies {
			written[d.Source.Span] = written[d.Source.Span] || u.XSS != nil
		}
	}
	return !slices.ContainsFunc(v.deps, func(d pythonDep) bool { return !written[d.dep.Source.Span] })
}

func (f *pythonFlow) openMapping(call *sitter.Node) {
	f.keepGaps([]analysis.Gap{f.gap("template_binding_unresolved", "Inline template argument mapping is not resolved", call)})
}

// readMapping reports that the fields of v are all that **mapping gives: it is a dictionary
// written with literal keys, in the call or as the only value of a name (onlyDictionary).
func (f *pythonFlow) readMapping(splat, call *sitter.Node, v pythonValue) bool {
	dict := splat.NamedChild(0)
	if dict != nil && dict.Kind() == "identifier" {
		dict = f.onlyDictionary(dict, call)
	}
	if dict == nil || dict.Kind() != "dictionary" {
		return false
	}
	for i := uint(0); i < dict.NamedChildCount(); i++ {
		item := dict.NamedChild(i)
		if item.IsExtra() {
			continue
		}
		key, ok := pyLiteral(f.module, pyField(item, "key"))
		if _, held := v.fields[key]; !ok || !held || strings.Contains(key, "\\") {
			return false
		}
	}
	return true
}

// onlyDictionary returns the dictionary that a name stands for when the function around has
// the name in two forms only: one statement name = {...} of its own, and **name, which copies
// it. The value does not say who else holds the dictionary, and code that is not run here (a
// class body, a function inside) can. So any other occurrence of the name, in whatever scope,
// leaves it open: that can cost precision and never hides a change. The same holds for what
// the dictionary is made of (usedSince).
func (f *pythonFlow) onlyDictionary(id, call *sitter.Node) *sitter.Node {
	m, fn := f.module, scopeAround(id)
	if fn == nil || m.bindingIndex().dynamic {
		return nil
	}
	var dict *sitter.Node
	for _, use := range m.usesIn(fn, pyText(m, id)) {
		p := use.Parent()
		if p.Kind() == "dictionary_splat" {
			continue
		}
		if dict != nil || p.Kind() != "assignment" || !sameNode(pyField(p, "left"), use) || p.Parent().Kind() != "expression_statement" || !sameNode(scopeAround(p), fn) {
			return nil
		}
		if dict = pyField(p, "right"); dict == nil || dict.Kind() != "dictionary" {
			return nil
		}
	}
	if dict == nil || f.usedSince(fn, dict, call) {
		return nil
	}
	return dict
}

// usedSince reports that a variable written in the dictionary occurs again before the call
// ends: the dictionary holds the object, and any use can change it. What stands in a function
// inside can run at any time, and what stands in the same statement of fn as the call can run
// before it, in a loop.
func (f *pythonFlow) usedSince(fn, dict, call *sitter.Node) bool {
	m, last := f.module, call
	for p := last.Parent(); p != nil && !sameNode(p.Parent(), fn); p = p.Parent() {
		last = p
	}
	used := false
	pyWalk(dict, func(n *sitter.Node) {
		if used || n.Kind() != "identifier" {
			return
		}
		name := pyText(m, n)
		if _, local := f.env[name]; !local && m.vars[name] == nil {
			return // an import, a function or a builtin, or a value that is not known
		}
		used = slices.ContainsFunc(m.usesIn(fn, name), func(u *sitter.Node) bool {
			return u.StartByte() >= dict.EndByte() && u.StartByte() < last.EndByte() || !sameNode(scopeAround(u), fn)
		})
	})
	return used
}

// usesIn returns the identifiers with a text inside a node, in the order of the file.
func (m *pythonModule) usesIn(around *sitter.Node, name string) []*sitter.Node {
	if m.identifiers == nil {
		m.identifiers = map[string][]*sitter.Node{}
		pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
			if n.Kind() == "identifier" {
				m.identifiers[pyText(m, n)] = append(m.identifiers[pyText(m, n)], n)
			}
		})
	}
	all := m.identifiers[name]
	from := sort.Search(len(all), func(i int) bool { return all[i].StartByte() >= around.StartByte() })
	to := sort.Search(len(all), func(i int) bool { return all[i].StartByte() >= around.EndByte() })
	return all[from:to]
}
