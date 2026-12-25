package langpy

import (
	"bytes"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A lookup in a table of the module whose values are all constants gives one of those
// constants, whatever the key is: RANK_COLUMNS.get(request.GET['sort'], 'votes') is one
// of the column names of the table or the default. That is a fact of the code, not a
// judgment of safety, so the value has no request data.
//
// The table must be one that nothing changes. That is not shown by a list of the ways to
// change it; there are always more (an alias, a function that gets it, another module,
// globals()). It is shown by the uses of its name: every use in every module of the scan
// is the definition, an import, or a plain read (TABLE[key] that is no target,
// TABLE.get(...), key in TABLE), and no module that sees the name reaches it by a text
// (globals(), vars(), __dict__, setattr, getattr, 'TABLE'). Anything else keeps the
// request data.

// constantTable reports the distinct values of the table that n names, when it is one.
func (f *pythonFlow) constantTable(n *sitter.Node) ([]string, bool) {
	m := f.module
	if n == nil || n.Kind() != "identifier" {
		return nil, false
	}
	name := pyText(m, n)
	if _, local := f.env[name]; local {
		return nil, false
	}
	table := m.vars[name]
	if table == nil || table.Kind() != "dictionary" || table.NamedChildCount() == 0 {
		return nil, false
	}
	texts := []string{}
	for i := uint(0); i < table.NamedChildCount(); i++ {
		pair := table.NamedChild(i)
		if pair.Kind() != "pair" {
			return nil, false // **other, or a comment
		}
		text, isConst := pyConstantText(m, pair.ChildByFieldName("value"))
		if !isConst {
			return nil, false
		}
		if !slices.Contains(texts, text) {
			texts = append(texts, text)
		}
	}
	if !f.set.tableOnlyRead(m, name) {
		return nil, false
	}
	return texts, true
}

// pyTableChoices is how many distinct values of a table a constant keeps as its choices.
const pyTableChoices = 8

func pyConstantText(m *pythonModule, n *sitter.Node) (string, bool) {
	if text, ok := pyStaticString(m, n); ok {
		return text, true
	}
	if n != nil {
		switch n.Kind() {
		case "integer", "float", "true", "false", "none":
			return pyText(m, n), true
		}
	}
	return "", false
}

// pyFormFacts caches facts of the whole scan that the forms of this file read once.
type pyFormFacts struct {
	tables       map[string]bool // file:name of a table: only read
	rendererRead bool
	rendererOff  bool // see rendererUnknown
}

// pyNameByText is code that reaches a name of a module by a text.
var pyNameByText = regexp.MustCompile(`\b(globals|vars|setattr|getattr|delattr)\s*\(|__dict__`)

// tableOnlyRead reports that every use of the table name in the scan only reads it.
func (s *pythonSet) tableOnlyRead(def *pythonModule, name string) bool {
	key := def.file + ":" + name
	if read, ok := s.forms.tables[key]; ok {
		return read
	}
	if s.forms.tables == nil {
		s.forms.tables = map[string]bool{}
	}
	read := s.tableUsesRead(def, name)
	s.forms.tables[key] = read
	return read
}

func (s *pythonSet) tableUsesRead(def *pythonModule, name string) bool {
	value := def.vars[name]
	definition := value.Parent()
	if definition == nil || definition.Kind() != "assignment" || pyText(def, definition.ChildByFieldName("left")) != name {
		return false
	}
	word := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`)
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil {
			continue
		}
		names := map[string]bool{name: true}
		sees := m == def
		for local := range m.imports {
			for _, p := range s.places(m, local, 0) {
				if p.module == def {
					sees = true
					names[local] = names[local] || p.name == name
				}
			}
		}
		named := bytes.Contains(m.src, []byte(name))
		if (sees || named) && pyNameByText.Match(m.src) {
			return false
		}
		if !named {
			continue
		}
		read := true
		pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
			if !read {
				return
			}
			switch n.Kind() {
			case "identifier":
				if names[pyText(m, n)] && !pyTableRead(m, n, m == def && n.Id() == definition.ChildByFieldName("left").Id()) {
					read = false
				}
			case "string_content":
				read = !word.Match(m.src[n.StartByte():n.EndByte()])
			}
		})
		if !read {
			return false
		}
	}
	return true
}

// pyTableRead reports that the name at id is an import of the table, its definition or a
// plain read of it.
func pyTableRead(m *pythonModule, id *sitter.Node, definition bool) bool {
	if definition {
		return true
	}
	for a := id.Parent(); a != nil; a = a.Parent() {
		switch a.Kind() {
		case "import_statement", "import_from_statement":
			return true
		case "dotted_name", "aliased_import":
			continue
		}
		break
	}
	e := id
	if p := id.Parent(); p != nil && p.Kind() == "attribute" && pySameNode(p.ChildByFieldName("attribute"), id) {
		e = p // module.TABLE
	}
	p := e.Parent()
	if p == nil {
		return false
	}
	switch p.Kind() {
	case "assignment":
		return declaresOnly(p) // TABLE: dict[str, str]
	case "subscript":
		return pySameNode(p.ChildByFieldName("value"), e) && !pyStoreTarget(p)
	case "attribute":
		call := p.Parent()
		return pySameNode(p.ChildByFieldName("object"), e) && pyText(m, p.ChildByFieldName("attribute")) == "get" &&
			call != nil && call.Kind() == "call" && pySameNode(call.ChildByFieldName("function"), p)
	case "comparison_operator":
		prev := e.PrevNamedSibling()
		if prev == nil {
			return false
		}
		op := strings.Join(strings.Fields(string(m.src[prev.EndByte():e.StartByte()])), " ")
		return op == "in" || op == "not in"
	}
	return false
}

// pyStoreTarget reports that Python stores into or deletes the expression n: a target of
// an assignment, of an augmented assignment, of for, of with ... as, or of del, also
// inside a tuple or list of targets.
func pyStoreTarget(n *sitter.Node) bool {
	c := n
	for p := n.Parent(); p != nil; c, p = p, p.Parent() {
		switch p.Kind() {
		case "pattern_list", "tuple_pattern", "list_pattern", "tuple", "list", "parenthesized_expression", "list_splat_pattern", "list_splat", "expression_list":
			continue
		case "assignment", "augmented_assignment", "for_statement", "for_in_clause":
			return pySameNode(p.ChildByFieldName("left"), c) && !declaresOnly(p)
		case "delete_statement", "as_pattern_target":
			return true
		}
		return false
	}
	return false
}

func pySameNode(a, b *sitter.Node) bool {
	return a != nil && b != nil && a.Id() == b.Id()
}

// pyLookupParts are the table, the key and the default of TABLE.get(key[, default]) or
// TABLE[key]; the table is nil for another node.
func pyLookupParts(m *pythonModule, n *sitter.Node) (table, key, fallback *sitter.Node) {
	switch n.Kind() {
	case "subscript":
		return n.ChildByFieldName("value"), n.ChildByFieldName("subscript"), nil
	case "call":
		fn := n.ChildByFieldName("function")
		args := pyArgs(n)
		if fn == nil || fn.Kind() != "attribute" || pyText(m, fn.ChildByFieldName("attribute")) != "get" || len(args) == 0 || len(args) > 2 {
			return nil, nil, nil
		}
		if len(args) == 2 {
			fallback = args[1]
		}
		return fn.ChildByFieldName("object"), args[0], fallback
	}
	return nil, nil, nil
}

// lookupTexts are the texts that a lookup in a table of constants written at n can give,
// read without running the key.
func (f *pythonFlow) lookupTexts(n *sitter.Node) ([]string, bool) {
	table, _, fallback := pyLookupParts(f.module, n)
	texts, ok := f.constantTable(table)
	if !ok {
		return nil, false
	}
	if fallback != nil {
		text, literal := pyLiteral(f.module, fallback)
		if !literal {
			return nil, false
		}
		if !slices.Contains(texts, text) {
			texts = append(texts, text)
		}
	}
	return texts, len(texts) <= pyTableChoices
}

// constantLookup is the value of TABLE.get(key[, default]) or TABLE[key] for a constant
// table; ok is false for any other expression.
func (f *pythonFlow) constantLookup(n *sitter.Node) (pythonValue, bool) {
	m := f.module
	table, key, fallback := pyLookupParts(m, n)
	texts, ok := f.constantTable(table)
	if !ok {
		return pythonValue{}, false
	}
	// The key is still read for what it does (a call in it keeps its own records); its
	// value does not reach the result.
	if key != nil {
		f.eval(key)
	}
	v := pythonValue{constant: true, evidence: []analysis.Evidence{m.evidence("constant_binding", table)}}
	if fallback != nil {
		d := f.eval(fallback)
		if !d.constant || len(d.choices) > 0 {
			return pyCombine(v, d), true
		}
		if !slices.Contains(texts, d.literal) {
			texts = append(texts, d.literal)
		}
	}
	// The value is one of the texts, and no single one of them: one text is its literal,
	// several are its choices, and too many leave it without either.
	switch {
	case len(texts) == 1:
		v.literal = texts[0]
	case len(texts) <= pyTableChoices:
		v.choices = texts
	}
	return v, true
}
