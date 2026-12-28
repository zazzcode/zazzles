package langpy

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// nameReads are the names in the body of a function whose value its own statements do not settle.
type nameReads struct {
	// outer are the reads of a name that neither the function nor code inside it binds there.
	outer []*sitter.Node
	// moved are the reads in a function inside of a name that has a value when that function is
	// made and can get another one later. The flow reads the function with the first.
	moved []*sitter.Node
}

// noteReads keeps a gap of the entry for each name in the body of fn whose value is not known:
// a name of a function around (noteOpen), and one that is set again below a function inside that
// reads it. The kind of statement does not matter, nor whether the flow reads it. It runs when
// the names around are open and before the body changes them.
func (f *pythonFlow) noteReads(fn *sitter.Node) {
	reads := f.module.readsIn(fn)
	for _, n := range reads.outer {
		f.noteOpen(n)
	}
	for _, n := range reads.moved {
		f.keepGaps([]analysis.Gap{f.gap("python_value_unresolved", "Value definition is not resolved: "+pyText(f.module, n), n)})
	}
}

// readsIn walks the body of a function once per module.
func (m *pythonModule) readsIn(fn *sitter.Node) *nameReads {
	if reads := m.reads[fn.Id()]; reads != nil {
		return reads
	}
	out := &nameReads{}
	m.walkNames(fn.ChildByFieldName("body"), m.nameScope(fn, nil), out)
	if m.reads == nil {
		m.reads = map[uintptr]*nameReads{}
	}
	m.reads[fn.Id()] = out
	return out
}

// nameScope is a function, a class or a comprehension with the names that it binds for sure. A
// binding that is missed makes a read an outer one, which can add a gap and never hides one.
type nameScope struct {
	node   *sitter.Node
	around *nameScope
	own    map[string]settings
	global map[string]bool
	outer  map[string]bool // that it takes from a function around: nonlocal
	shared map[string]bool // that a function inside can set: nonlocal there
}

// settings are the first and the last place that set a name.
type settings struct{ first, last uint }

func (m *pythonModule) nameScope(n *sitter.Node, around *nameScope) *nameScope {
	s := &nameScope{node: n, around: around, own: map[string]settings{}, global: map[string]bool{}, outer: map[string]bool{}, shared: map[string]bool{}}
	const here, comprehension, inside = 0, 1, 2 // where the walk is: a comprehension gives only a := away
	var collect func(n *sitter.Node, at int)
	collect = func(n *sitter.Node, at int) {
		switch kind := n.Kind(); kind {
		case "identifier":
			if at == here && bindsName(n) || at == comprehension && n.Parent().Kind() == "named_expression" && bindsName(n) {
				set, known := s.own[pyText(m, n)]
				if !known {
					set.first = n.StartByte()
				}
				set.last = max(set.last, n.StartByte())
				s.own[pyText(m, n)] = set
			}
			return
		case "global_statement", "nonlocal_statement":
			for i := uint(0); i < n.NamedChildCount(); i++ {
				switch name := pyText(m, n.NamedChild(i)); {
				case kind == "global_statement" && at != inside:
					s.global[name] = true
				case kind == "nonlocal_statement" && at != inside:
					s.outer[name] = true
				case kind == "nonlocal_statement":
					s.shared[name] = true
				}
			}
			return
		case "function_definition", "class_definition":
			collect(n.ChildByFieldName("name"), at)
			at = inside
		case "lambda":
			at = inside
		default:
			if at == here && comprehensionKind(n) {
				at = comprehension
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			collect(n.NamedChild(i), at)
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if c := n.NamedChild(i); !sameNode(c, n.ChildByFieldName("name")) {
			collect(c, here)
		}
	}
	return s
}

// walkNames sorts each name below n that is read. Defaults, decorators, base classes and the
// first loop of a comprehension belong to the scope around: only the rest has names of its own.
func (m *pythonModule) walkNames(n *sitter.Node, s *nameScope, out *nameReads) {
	if n == nil {
		return
	}
	kind := n.Kind()
	switch kind {
	case "identifier":
		if !bindsName(n) && !namesPart(n) {
			m.sortRead(n, s, out)
		}
		return
	case "import_statement", "import_from_statement", "future_import_statement", "global_statement", "nonlocal_statement":
		return
	}
	inner, first := s, (*sitter.Node)(nil)
	switch {
	case kind == "function_definition" || kind == "lambda" || kind == "class_definition":
		inner = m.nameScope(n, s)
	case comprehensionKind(n):
		inner = m.nameScope(n, s)
		for i := uint(0); i < n.NamedChildCount() && first == nil; i++ {
			if c := n.NamedChild(i); c.Kind() == "for_in_clause" {
				first = c
			}
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		c := n.NamedChild(i)
		switch {
		case first != nil && c.Id() == first.Id():
			for j := uint(0); j < c.NamedChildCount(); j++ {
				if part := c.NamedChild(j); sameNode(part, c.ChildByFieldName("right")) {
					m.walkNames(part, s, out)
				} else {
					m.walkNames(part, inner, out)
				}
			}
		case first != nil || sameNode(c, n.ChildByFieldName("body")):
			m.walkNames(c, inner, out)
		default:
			m.walkNames(c, s, out)
		}
	}
}

// sortRead resolves one name where it stands, by the scope rule of the language: the scopes from
// there outward, without the classes around a function.
func (m *pythonModule) sortRead(n *sitter.Node, s *nameScope, out *nameReads) {
	name := pyText(m, n)
	var made *sitter.Node // the outermost function so far, made where it stands and run later
	for p := s; p != nil; p = p.around {
		if p.node.Kind() == "class_definition" && p != s {
			continue
		}
		if p.global[name] {
			return
		}
		if set, ok := p.own[name]; ok && !p.outer[name] {
			if made != nil && set.first < made.StartByte() && (set.last > made.StartByte() || p.shared[name]) {
				out.moved = append(out.moved, n)
			}
			return
		}
		if k := p.node.Kind(); k == "function_definition" || k == "lambda" {
			made = p.node
		}
	}
	out.outer = append(out.outer, n)
}

func comprehensionKind(n *sitter.Node) bool {
	switch n.Kind() {
	case "list_comprehension", "set_comprehension", "dictionary_comprehension", "generator_expression":
		return true
	}
	return false
}

// namesPart reports an identifier that is the label of a part or of an argument and no name.
func namesPart(n *sitter.Node) bool {
	p := n.Parent()
	switch p.Kind() {
	case "attribute":
		return sameNode(p.ChildByFieldName("attribute"), n)
	case "keyword_argument":
		return sameNode(p.ChildByFieldName("name"), n)
	case "keyword_pattern":
		return true
	case "dotted_name", "member_type":
		return n.PrevNamedSibling() != nil
	}
	return false
}

// bindsName reports an identifier that gives a name its value, and only that. What it does not
// know is a read.
func bindsName(n *sitter.Node) bool {
	at, p := n, n.Parent()
	if typeBinding(n, p) {
		return true
	}
	for slices.Contains([]string{"pattern_list", "tuple_pattern", "list_pattern", "list_splat_pattern", "dictionary_splat_pattern", "as_pattern_target", "tuple", "list", "parenthesized_expression"}, p.Kind()) {
		at, p = p, p.Parent()
	}
	switch p.Kind() {
	case "assignment", "augmented_assignment", "for_statement", "for_in_clause":
		return sameNode(p.ChildByFieldName("left"), at)
	case "named_expression", "function_definition", "class_definition", "default_parameter", "typed_default_parameter":
		return sameNode(p.ChildByFieldName("name"), at)
	case "as_pattern":
		// The alias in a case has no field.
		return p.ChildByFieldName("alias") == nil || sameNode(p.ChildByFieldName("alias"), at)
	case "except_clause", "aliased_import":
		return sameNode(p.ChildByFieldName("alias"), at)
	case "parameters", "lambda_parameters", "typed_parameter", "splat_pattern":
		return true
	case "dotted_name":
		if n.NextNamedSibling() != nil && p.Parent().Kind() != "import_statement" || n.PrevNamedSibling() != nil {
			return false
		}
		switch holder := p.Parent(); holder.Kind() {
		case "import_statement":
			return true
		case "import_from_statement":
			return !sameNode(holder.ChildByFieldName("module_name"), p)
		case "case_pattern", "union_pattern", "keyword_pattern", "dict_pattern", "tuple_pattern", "list_pattern":
			return true
		}
	}
	return false
}
