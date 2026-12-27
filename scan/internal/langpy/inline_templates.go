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

// unpackedField is what the reader knows of one entry of a mapping, next to its value.
type unpackedField struct {
	open    bool        // the mapping is not fully read
	replace bool        // the entry can be another object, not only a changed one
	more    pythonValue // what the mapping holds beyond its fields: the entry can be that too
}

// unpackedData is what the mappings of a render call give to the template.
type unpackedData struct {
	fields map[string]unpackedField
	rest   pythonValue // what the open mappings hold under any other name
}

// inlineArguments are the arguments of a render call at their parameters.
type inlineArguments struct {
	first, source *sitter.Node // the first argument, and the one with the template text
	whole, text   pythonValue  // their values
	inMapping     bool         // the text is an entry of a mapping that is read
	known         bool         // the text is written in the code (writtenText)
	locals        map[string]pythonValue
	data          *unpackedData // nil without a mapping
}

func (f *pythonFlow) inlineArguments(n *sitter.Node, nodes []*sitter.Node, values []pythonValue, keywords []*sitter.Node, named []pythonValue) inlineArguments {
	a := inlineArguments{locals: map[string]pythonValue{}}
	var openAt, entry *sitter.Node // the first mapping that is not read, and the text in one that is
	var unread, holder pythonValue // what the two mappings hold
	for i, node := range nodes {
		if node.IsExtra() {
			continue
		}
		if a.first == nil {
			a.first, a.whole = node, values[i]
		}
		if node.Kind() != "dictionary_splat" {
			a.source, a.text = node, values[i]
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
		if a.data == nil {
			a.data = &unpackedData{fields: map[string]unpackedField{}}
		}
		dict, changed := f.readMapping(node, n, values[i])
		read := dict != nil && !changed
		field := unpackedField{open: !read, replace: !read && !changed}
		if !read {
			f.openMapping(n)
			field.more = beyondFields(values[i])
			if openAt == nil {
				openAt, unread = node, values[i]
				unread.unknown = true
			}
			rest := values[i]
			rest.fields = nil
			a.data.rest = pyCombine(a.data.rest, rest)
		}
		for name, value := range values[i].fields {
			a.locals[name], a.data.fields[name] = value, field
		}
		if text, ok := a.locals["source"]; ok && read && a.source == nil {
			a.source, a.text, a.inMapping = node, text, true
			entry, holder = f.entryOf(dict, "source"), values[i]
			delete(a.locals, "source")
		}
	}
	for i, node := range keywords {
		if name := pyText(f.module, node.Parent().ChildByFieldName("name")); name == "source" {
			a.source, a.text, a.inMapping = node, named[i], false
		} else {
			a.locals[name] = named[i]
			if a.data != nil {
				delete(a.data.fields, name)
			}
		}
	}
	if a.source == nil && openAt != nil {
		a.source, a.text = openAt, unread
	} else if a.source == nil {
		a.source, a.text = a.first, a.whole
		f.openMapping(n)
	}
	if !a.inMapping {
		entry = a.source
	}
	text, known := f.writtenText(entry)
	switch {
	case known:
		a.text, a.known = pythonValue{literal: text, constant: true}, true
	case a.inMapping && (!a.text.constant || len(a.text.deps) > 0): // any part of the mapping can be in it
		if len(a.text.deps) == 0 {
			f.unknownText(n)
		}
		a.text, a.inMapping = holder, false
		a.text.unknown = true
	}
	return a
}

// writtenText returns a template text that is written in the code: a literal or a join of
// literals, in the call or as the only binding of a name. A text cannot change, so only what
// binds the name counts, and any form that is not known to only read it is a binding. The value
// is not asked: it can be one of several texts, or what a call got and not what it returned.
func (f *pythonFlow) writtenText(n *sitter.Node) (string, bool) {
	if n = unwrapped(n); n == nil || n.Kind() != "identifier" {
		return joinedLiterals(f.module, n)
	}
	m, name := f.module, pyText(f.module, n)
	names := pyLine{f: &pythonFlow{module: m}}.bindings()
	all, fn := names.All(name), scopeAround(n)
	if fn != nil {
		inside := slices.DeleteFunc(slices.Clone(all), func(b parse.Binding) bool { return b.At < fn.StartByte() || b.At >= fn.EndByte() })
		if len(inside) > 0 {
			all = inside
		} else {
			fn = nil // a name of the file, or of a function around, which is not accepted
		}
	}
	// card: str without a value makes the name one of its function, and binds nothing.
	if len(all) != 1 || len(names.Declared(name)) > 0 || m.bindingIndex().dynamic {
		return "", false
	}
	at := all[0].Parent
	if at.Kind() != "assignment" {
		return "", false
	}
	if around := scopeAround(at); around != fn && !sameNode(around, fn) {
		return "", false
	}
	// An import * can bind any name, and it can be what runs instead of the assignment.
	if fn == nil && (names.Opened(0) || f.set.attributeSet(name)) {
		return "", false
	}
	return joinedLiterals(m, pyField(at, "right"))
}

// attributeSet reports that code of the project assigns to an attribute of that name, which can
// be a name of a file: pages.CARD = load().
func (s *pythonSet) attributeSet(name string) bool {
	return slices.ContainsFunc(s.files, func(file string) bool {
		m := s.modules[file]
		return m != nil && m.bindingIndex().attributes[name]
	})
}

// joinedLiterals returns the text of a literal, of literals next to each other or joined with
// +, as the code spells it, when the page of that text is the page that Python renders.
func joinedLiterals(m *pythonModule, n *sitter.Node) (string, bool) {
	text, ok := spelledLiterals(m, unwrapped(n))
	var read strings.Builder
	pyWalk(n, func(part *sitter.Node) {
		if part.Kind() == "string" && ok {
			var value string
			value, ok = literalValue(m, part)
			read.WriteString(value)
		}
	})
	return text, ok && samePage(text, read.String())
}

// samePage reports that two spellings of a template have the same tags, and that no output
// stands in plain HTML, where escaping is enough, in the first one only.
func samePage(spelled, read string) bool {
	if !slices.Equal(pythonJinjaTag.FindAllString(spelled, -1), pythonJinjaTag.FindAllString(read, -1)) ||
		!slices.Equal(pythonJinjaOutput.FindAllString(spelled, -1), pythonJinjaOutput.FindAllString(read, -1)) {
		return false
	}
	plain := func(text string, at []int) bool {
		context := parse.HTMLOutputContext(text[:at[0]])
		return context == "html_text" || context == "html_attribute"
	}
	outputs := pythonJinjaOutput.FindAllStringIndex(read, -1)
	for i, at := range pythonJinjaOutput.FindAllStringIndex(spelled, -1) {
		if plain(spelled, at) && !plain(read, outputs[i]) {
			return false
		}
	}
	return true
}

// literalValue returns the text that Python has for a literal. An escape that Go does not read
// in the same way is not known: a character by its name, an octal number of one or two digits.
func literalValue(m *pythonModule, n *sitter.Node) (string, bool) {
	text, ok := pyLiteral(m, n)
	if source := pyText(m, n); !ok || strings.ContainsAny(source[:strings.IndexAny(source, `"'`)], "rR") {
		return text, ok
	}
	var out strings.Builder
	for text != "" {
		r, _, rest, err := strconv.UnquoteChar(text, 0)
		switch {
		case err == nil:
			out.WriteRune(r)
			text = rest
			continue
		case len(text) < 2 || strings.ContainsRune("NxuU01234567\r", rune(text[1])):
			return "", false
		case text[1] == '\'' || text[1] == '"':
			out.WriteByte(text[1])
		case text[1] != '\n': // no escape: Python keeps both characters
			out.WriteString(text[:2])
		}
		text = text[2:]
	}
	return out.String(), true
}

// spelledLiterals returns the source text between the quotes of the literals.
func spelledLiterals(m *pythonModule, n *sitter.Node) (string, bool) {
	if n == nil || n.Kind() != "concatenated_string" {
		return pyStaticString(m, n)
	}
	var out strings.Builder
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if part := n.NamedChild(i); !part.IsExtra() {
			text, ok := pyLiteral(m, part)
			if !ok {
				return "", false
			}
			out.WriteString(text)
		}
	}
	return out.String(), true
}

func (f *pythonFlow) unknownText(call *sitter.Node) {
	f.keepGaps([]analysis.Gap{f.gap("template_parse_unresolved", "The text of the inline template is not known", call)})
}

// beyondFields is what a mapping holds that none of its fields has.
func beyondFields(v pythonValue) pythonValue {
	held := map[analysis.Span]bool{}
	for _, field := range v.fields {
		for _, d := range field.deps {
			held[d.dep.Source.Span] = true
		}
	}
	v.deps = slices.DeleteFunc(slices.Clone(v.deps), func(d pythonDep) bool { return held[d.dep.Source.Span] })
	v.fields = nil
	return v
}

// inlineTemplate reads the arguments once, so that the template compiler and the HTML
// output have the same text, whether it is given by position, by name or in a mapping.
func (f *pythonFlow) inlineTemplate(n, fn *sitter.Node, nodes []*sitter.Node, values []pythonValue, all pythonValue, keywords []*sitter.Node, named []pythonValue) {
	m, a := f.module, f.inlineArguments(n, nodes, values, keywords, named)
	if a.source == nil {
		return
	}
	v, whole := a.text, a.whole
	f.unpacked = a.data
	defer func() { f.unpacked = nil }()
	// The first argument can be the template text. It stays one next to a text given in
	// another way, until outputs of a known text are recorded with all of its sources.
	kept := (a.inMapping || !sameNode(a.first, a.source)) && len(whole.deps) > 0
	text := v
	if kept && len(v.deps) > 0 {
		text = pyCombine(v, whole)
	}
	recorded := len(f.report.Uses)
	if !a.known && len(all.deps) > 0 && len(v.deps) == 0 {
		f.unknownText(n)
	}
	f.interpreterOperation(n, fn, []*sitter.Node{a.source}, []pythonValue{text})
	if len(v.deps) > 0 {
		f.recordXSS(m.evidence("template_source", a.source), v, "html_text", []analysis.Evidence{m.evidence("render_binding", n)})
	} else if v.unnamed != nil {
		// The template comes from a name whose value is not known, and it decides whether
		// the page escapes its data. A number or no content holds no markup in any template.
		all.deps = slices.DeleteFunc(slices.Clone(all.deps), func(d pythonDep) bool {
			return d.protection == "numeric" || d.protection == "non_content"
		})
		page := pyProtect(all, "unknown")
		page.gaps = append(slices.Clone(page.gaps), *v.unnamed)
		f.recordXSS(m.evidence("template_source", a.source), page, "unknown", []analysis.Evidence{m.evidence("render_binding", n)})
	} else if v.constant {
		at := a.source
		if a.inMapping {
			at = n
		}
		file := m.evidence("inline_template", at)
		file.Text = v.literal
		f.templateOutputs(n, file, a.locals, true)
		kept = kept && !(a.known && f.recordedFrom(recorded, whole))
	}
	if !kept {
		return
	}
	whole.unknown = true // raw stays raw, and nothing here escapes a template text
	if len(v.deps) == 0 {
		f.interpreterOperation(n, fn, []*sitter.Node{a.first}, []pythonValue{whole})
	}
	f.recordXSS(m.evidence("template_source", a.first), whole, "html_text", []analysis.Evidence{m.evidence("render_binding", n)})
}

// unpackedOutput is the value of a template name, with what an open mapping can hold there.
// open reports that it can be another value too, whole that it is a whole entry that no
// code replaces: what changes the object changes the text that the page then escapes.
func (f *pythonFlow) unpackedOutput(call *sitter.Node, locals map[string]pythonValue, keys []string) (v pythonValue, ok, open, whole bool) {
	project := func(v pythonValue, keys []string) pythonValue {
		for _, key := range keys {
			v = f.projectValue(v, key, call)
		}
		return v
	}
	v, ok = locals[keys[0]]
	if f.unpacked == nil {
		return project(v, keys[1:]), ok, false, false
	}
	field, mapped := f.unpacked.fields[keys[0]]
	switch {
	case mapped:
		// An object of a call that is not read can say itself that it is markup, so a change
		// of it can end the escape.
		whole = !field.replace && len(keys) == 1 && len(v.gaps) == 0 && !v.unknown && v.binding == ""
		v = project(v, keys[1:])
		if len(field.more.deps) > 0 {
			v = pyCombine(v, project(field.more, keys))
		}
		if ok = v.constant || len(v.deps) > 0; !ok { // nothing is known of the entry
			f.openMapping(call)
		}
		return v, ok, field.open, whole
	case !ok && len(f.unpacked.rest.deps) > 0:
		return project(f.unpacked.rest, keys), true, true, false
	}
	return project(v, keys[1:]), ok, false, false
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

// readMapping returns the dictionary whose fields v has, all that **mapping gives: it is
// written with literal keys, in the call or as the only value of a name (onlyDictionary).
// changed reports that only the objects in it can be others inside (usedSince).
func (f *pythonFlow) readMapping(splat, call *sitter.Node, v pythonValue) (dict *sitter.Node, changed bool) {
	dict = splat.NamedChild(0)
	if dict != nil && dict.Kind() == "identifier" {
		name := dict
		dict = f.onlyDictionary(name)
		changed = dict != nil && f.usedSince(scopeAround(name), dict, call)
	}
	if dict == nil || dict.Kind() != "dictionary" {
		return nil, false
	}
	for i := uint(0); i < dict.NamedChildCount(); i++ {
		item := dict.NamedChild(i)
		if item.IsExtra() {
			continue
		}
		key, ok := pyLiteral(f.module, pyField(item, "key"))
		if _, held := v.fields[key]; !ok || !held || strings.Contains(key, "\\") {
			return nil, false
		}
	}
	return dict, changed
}

// entryOf returns the expression that a dictionary has for a key: the last one.
func (f *pythonFlow) entryOf(dict *sitter.Node, key string) *sitter.Node {
	var value *sitter.Node
	for i := uint(0); i < dict.NamedChildCount(); i++ {
		if name, ok := pyLiteral(f.module, pyField(dict.NamedChild(i), "key")); ok && name == key {
			value = pyField(dict.NamedChild(i), "value")
		}
	}
	return value
}

// onlyDictionary returns the dictionary that a name stands for when the function around has
// the name in two forms only: one statement name = {...} of its own, and **name, which copies
// it. The value does not say who else holds the dictionary, and code that is not run here (a
// class body, a function inside) can. So any other occurrence of the name, in whatever scope,
// leaves it open: that can cost precision and never hides a change.
func (f *pythonFlow) onlyDictionary(id *sitter.Node) *sitter.Node {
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
	return dict
}

// usedSince reports that a variable written in the dictionary occurs again where it can run
// before the call: the dictionary holds the object, and any use can change it. That is up to
// the end of the statement of the call, or of the loop around it. What stands in a function
// inside can run at any time.
func (f *pythonFlow) usedSince(fn, dict, call *sitter.Node) bool {
	m, last, stated := f.module, call, false
	for p := call; p != nil && !sameNode(p, fn); p = p.Parent() {
		if loop := p.Kind() == "for_statement" || p.Kind() == "while_statement"; loop || !stated {
			last = p
		}
		stated = stated || p.Parent() != nil && p.Parent().Kind() == "block"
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
