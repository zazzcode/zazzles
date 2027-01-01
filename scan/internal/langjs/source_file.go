package langjs

import (
	"slices"
	"strings"
	"sync"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file holds the JavaScript and TypeScript answers for the source of a SQL text record:
// what parse.SourceFile asks about a file, and which statements are an entry and its route.

// sourceFile gives parse.AttachSQLTextSource the JavaScript and TypeScript answers:
// which node is the name of a value, which places only read a name, and which
// binding in a function writes a name that the function does not declare.
func (m *sourceModule) sourceFile() parse.SourceFile {
	cache := m.source
	if cache == nil {
		cache = &sourceCache{} // a module made without one, as in a test
	}
	cache.once.Do(func() {
		var mu sync.Mutex
		outer := map[uint]bool{} // by the place of a binding
		cache.file = parse.SourceFile{Root: m.tree.RootNode(), Src: m.src, Hash: m.hash, Bindings: m.nameBindings(),
			Comments: parse.SourceComments(m.tree.RootNode(), m.src, false),
			// { db } reads db, and the type in db: Pool names an imported class.
			Name: func(n *sitter.Node, _, _ string) bool {
				kind := n.Kind()
				return kind == "identifier" || kind == "shorthand_property_identifier" || kind == "shorthand_property_identifier_pattern" || kind == "type_identifier"
			},
			Reads: func(x parse.Binding) bool {
				parent := x.Parent.Kind()
				return parent == "class_heritage" || parent == "extends_clause" || parent == "decorator"
			},
			// db = connect(), or ({ db } = await connect()), in a function that does
			// not declare db writes the db of the file.
			WritesOuter: func(name string, x parse.Binding) bool {
				mu.Lock()
				defer mu.Unlock()
				if known, ok := outer[x.At]; ok {
					return known
				}
				outer[x.At] = m.writesOuter(name, x)
				return outer[x.At]
			},
			Defines:   m.onlyDefines,
			Functions: jsBindingForms.Functions,
			Block:     "statement_block",
		}.Indexed()
	})
	return cache.file
}

// sourceCache holds the parse.SourceFile of a module. The module points to it,
// so a copy of the module shares it.
type sourceCache struct {
	once sync.Once
	file parse.SourceFile
}

func (m *sourceModule) writesOuter(name string, x parse.Binding) bool {
	at := x.Parent
	for at != nil && jsPatterns[at.Kind()] {
		at = at.Parent()
	}
	if at == nil || !jsAssigns[at.Kind()] {
		return false
	}
	fn := at
	for fn != nil && !jsBindingForms.Functions[fn.Kind()] {
		fn = fn.Parent()
	}
	if fn == nil {
		return false
	}
	return !slices.ContainsFunc(m.nameBindings().All(name), func(o parse.Binding) bool {
		decl := o.Parent
		for decl != nil && jsPatterns[decl.Kind()] {
			decl = decl.Parent()
		}
		return uint(fn.StartByte()) <= o.At && o.At < uint(fn.EndByte()) && decl != nil && !jsAssigns[decl.Kind()]
	})
}

// onlyDefines reports a top-level statement that only gives something a name, in
// the file or, with an export, for other files.
func (m *sourceModule) onlyDefines(n *sitter.Node) bool {
	switch n.Kind() {
	case "import_statement", "function_declaration", "generator_function_declaration", "class_declaration", "abstract_class_declaration", "lexical_declaration",
		"variable_declaration", "interface_declaration", "type_alias_declaration", "enum_declaration", "export_statement":
		return !m.runs(n)
	case "expression_statement":
		// Without a semicolon a comment behind the expression is a child too.
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if kind := n.NamedChild(i).Kind(); kind != "comment" && kind != "assignment_expression" {
				return false
			}
		}
		return !m.runs(n)
	}
	return false
}

// runs reports code that does more than make a value when the file is loaded: a call
// other than require('x'), a decorator of a class, a static block, a write to a member
// that is no export. The body of a function does not run, and a member of a class is
// taken for a definition.
func (m *sourceModule) runs(n *sitter.Node) bool {
	kind := n.Kind()
	switch {
	case jsBindingForms.Functions[kind]:
		return false
	case kind == "decorator" || kind == "class_static_block" || kind == "new_expression":
		return true
	case kind == "call_expression":
		return n.ChildByFieldName("function").Utf8Text(m.src) != analysispacks.JSRequire
	case kind == "assignment_expression":
		left := n.ChildByFieldName("left")
		if left.Kind() != "identifier" && !strings.HasPrefix(strings.TrimPrefix(left.Utf8Text(m.src), "module.")+".", "exports.") {
			return true
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if c := n.NamedChild(i); (kind != "class_body" || c.Kind() == "class_static_block") && m.runs(c) {
			return true
		}
	}
	return false
}

// entryCall returns the call that registers an entry whose place is at [from, to):
// the function of the handler, the body of it, or the call itself. nil: none.
func (m *sourceModule) entryCall(from, to int) *sitter.Node {
	n := m.tree.RootNode().NamedDescendantForByteRange(uint(from), uint(to))
	if n == nil {
		return nil
	}
	call := n
	if call.Kind() == "expression_statement" && call.NamedChildCount() == 1 {
		call = call.NamedChild(0)
	}
	if call.Kind() == "call_expression" {
		return call
	}
	fn := n
	for fn != nil && !jsBindingForms.Functions[fn.Kind()] {
		fn = fn.Parent()
	}
	if fn == nil || fn.Parent() == nil || fn.Parent().Kind() != "arguments" {
		return nil
	}
	if call = fn.Parent().Parent(); call == nil || call.Kind() != "call_expression" {
		return nil
	}
	return call
}

// onlyCallOf returns the statement that is one call and nothing more:
// app.get('/x', (req, res) => { … }). A chain of calls holds more than the entry. A
// statement in a function counts only when the function is opened (parse.SourceFile.slice).
func onlyCallOf(call *sitter.Node) *sitter.Node {
	if call == nil {
		return nil
	}
	statement := call.Parent()
	if statement == nil || statement.Kind() != "expression_statement" {
		return nil
	}
	return statement
}

// literalRoute returns the route of an entry. Its path is stated only when the call
// names it as literal text, alone and not as the prefix of use().
func (m *sourceModule) literalRoute(e analysis.EntryPoint, call *sitter.Node) parse.EntryRoute {
	if e.HTTP == nil || call == nil {
		return parse.EntryRoute{}
	}
	reg, ok := readRegistration(m.src, call)
	if !ok || reg.chained || e.HTTP.Method == "USE" {
		return parse.EntryRoute{} // the statement can hold more than this route
	}
	route := parse.EntryRoute{Method: e.HTTP.Method}
	paths, dynamic, _ := pathArgs(reg.path, m.src)
	if len(paths) > 0 && !dynamic {
		route.Path = e.HTTP.Path
	}
	if e.HTTP.PrefixUnread != nil || slices.ContainsFunc(e.Gaps, func(g analysis.Gap) bool { return g.Kind == "dynamic_path" }) {
		route.Router = m.file + ":" + reg.receiver.Utf8Text(m.src)
	}
	return route
}

var jsAssigns = map[string]bool{"assignment_expression": true, "augmented_assignment_expression": true, "update_expression": true}

// jsPatterns are the nodes between a name and the assignment or declaration
// that binds it through a pattern.
var jsPatterns = map[string]bool{"object_pattern": true, "array_pattern": true, "pair_pattern": true, "object_assignment_pattern": true,
	"assignment_pattern": true, "rest_pattern": true, "parenthesized_expression": true, "shorthand_property_identifier_pattern": true}
