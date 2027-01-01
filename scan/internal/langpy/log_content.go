package langpy

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"slices"
)

// pyLine checks a log call that writes a fact of a configured value, such as its
// length: is everything in the call visibly harmless? It reads the source of the
// call and, for a name, its one assignment. It follows no value. See
// .zazz/specifications/scan/python-log-calls.md, rule 1.
type pyLine struct {
	f     *pythonFlow
	paths parse.ConfigurationPaths
}

func (l pyLine) visiblyHarmless(call *sitter.Node, levelArgument bool) bool {
	m := l.f.module
	fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
	if args == nil || args.Kind() != "argument_list" || l.writesTraceback(call) {
		return false
	}
	// Bare names, including imported functions, use the print options.
	identifier := fn.Kind() == "identifier"
	position := 0
	for i := uint(0); i < args.NamedChildCount(); i++ {
		a := args.NamedChild(i)
		switch a.Kind() {
		case "comment":
			continue
		case "keyword_argument":
			name := pyText(m, a.ChildByFieldName("name"))
			if identifier {
				if name == "file" || name == "flush" {
					continue
				}
			} else if _, ok := analysispacks.PythonLogOptions.Get(name); ok {
				continue
			}
			if name == "level" && levelArgument {
				continue
			}
			a = a.ChildByFieldName("value")
		default:
			if position++; position == 1 && levelArgument {
				continue
			}
		}
		if !l.harmless(a, 0) {
			return false
		}
	}
	if fn.Kind() == "identifier" { // print, or a function of the module logging
		if name := pyText(m, fn); name == analysispacks.PythonPrint {
			return l.builtin(name, fn)
		}
		return l.imported(fn)
	}
	return l.harmlessLogger(pyField(fn, "object"), 0)
}

// harmless reports a literal, a length, a comparison, a recorded part of an address
// such as its host, what is built of these alone, and a name that is set once to
// one of them. names counts the names on the way. A list or dictionary in a
// name can change, so it is not harmless there.
func (l pyLine) harmless(n *sitter.Node, names int) bool {
	if n == nil || names > 4 {
		return false
	}
	m := l.f.module
	children := func(n *sitter.Node) bool {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Kind() != "comment" && !l.harmless(c, names) {
				return false
			}
		}
		return true
	}
	switch n.Kind() {
	case "integer", "float", "true", "false", "none", "comparison_operator", "not_operator",
		"string_start", "string_content", "string_end", "escape_interpolation", "type_conversion":
		return true
	case "string", "concatenated_string", "interpolation", "format_specifier", "unary_operator", "binary_operator", "boolean_operator", "parenthesized_expression":
		return children(n)
	case "list", "tuple", "set", "dictionary", "pair":
		return names == 0 && children(n)
	case "conditional_expression":
		return n.NamedChildCount() == 3 && l.harmless(n.NamedChild(0), names) && l.harmless(n.NamedChild(2), names)
	case "attribute":
		return l.paths.FactAt(parse.Span(m.file, n))
	case "identifier":
		name := pyText(m, n)
		if (name == "__name__" || name == "__file__") && l.builtin(name, n) {
			return true
		}
		b := l.once(n)
		if b == nil || b.Field != "left" {
			return false
		}
		switch b.Parent.Kind() {
		case "assignment":
			return l.harmless(b.Parent.ChildByFieldName("right"), names+1)
		case "for_statement":
			right := b.Parent.ChildByFieldName("right")
			return right != nil && right.Kind() == "call" && pyText(m, right.ChildByFieldName("function")) == "range" && l.builtin("range", right)
		}
	case "call":
		fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
		if args.Kind() != "argument_list" {
			return false
		}
		arguments := func() bool {
			for i := uint(0); i < args.NamedChildCount(); i++ {
				a := args.NamedChild(i)
				if a.Kind() == "keyword_argument" {
					a = a.ChildByFieldName("value")
				}
				if a.Kind() != "comment" && !l.harmless(a, names) {
					return false
				}
			}
			return true
		}
		switch name := pyText(m, fn); {
		case name == "len" || name == "bool" || name == analysispacks.PythonIsInstance:
			return l.builtin(name, fn)
		case name == "str":
			return l.builtin(name, fn) && arguments()
		case fn.Kind() == "attribute" && pyText(m, fn.ChildByFieldName("attribute")) == "format":
			object := fn.ChildByFieldName("object")
			return object.Kind() == "string" && l.harmless(object, names) && arguments()
		case l.f.installed(fn) == "json.dumps":
			return l.imported(fn) && arguments()
		}
	}
	return false
}

// harmlessLogger checks that a logger is the module logging, or that one call in
// this file makes it from that module with harmless values: each of its lines can
// write them, and the default format writes its name. How any other logger was
// made is not read, such as app.logger, an import or one of another package.
func (l pyLine) harmlessLogger(n *sitter.Node, names int) bool {
	if n == nil || names > 4 {
		return false
	}
	m := l.f.module
	switch n.Kind() {
	case "identifier":
		if l.f.qualified(pyText(m, n)) == analysispacks.PythonLogging {
			return l.imported(n)
		}
		b := l.once(n)
		return b != nil && b.Field == "left" && b.Parent.Kind() == "assignment" && l.harmlessLogger(b.Parent.ChildByFieldName("right"), names+1)
	case "call":
		fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
		if args.Kind() != "argument_list" {
			return false
		}
		for i := uint(0); i < args.NamedChildCount(); i++ {
			a := args.NamedChild(i)
			if a.Kind() == "keyword_argument" {
				a = a.ChildByFieldName("value")
			}
			if a.Kind() != "comment" && !l.harmless(a, 0) {
				return false
			}
		}
		return l.f.installed(fn) == analysispacks.PythonLogging+".getLogger" && l.imported(fn) || l.harmlessLogger(pyField(fn, "object"), names+1)
	}
	return false
}

// imported reports a name, or a member of one, that only its import binds. Two
// statements such as import logging and import logging.handlers bind one module.
func (l pyLine) imported(n *sitter.Node) bool {
	m := l.f.module
	for n != nil && n.Kind() == "attribute" {
		n = n.ChildByFieldName("object")
	}
	if n == nil || m.bindingIndex().dynamic {
		return false
	}
	all := l.bindings().Visible(pyText(m, n), n.StartByte())
	if len(all) == 1 && all[0].Parent.Kind() == "aliased_import" {
		return true
	}
	return len(all) > 0 && !slices.ContainsFunc(all, func(b parse.Binding) bool {
		statement := b.Parent.Parent().Kind()
		return b.Parent.Kind() != "dotted_name" || statement != "import_statement" && (len(all) > 1 || statement != "import_from_statement")
	})
}

// bindings returns the bindings of the names of the file, read once.
func (l pyLine) bindings() *parse.Bindings {
	m := l.f.module
	if m.names == nil {
		m.names = parse.NewBindings(m.tree.RootNode(), m.src, pyBindingForms)
	}
	return m.names
}

// builtin reports a builtin with no competing binding at the read.
func (l pyLine) builtin(name string, at *sitter.Node) bool {
	return l.f.builtin(name) && len(l.bindings().Visible(name, at.StartByte())) == 0 && !l.f.module.bindingIndex().dynamic
}

// once returns the one binding of a name that is read at n.
func (l pyLine) once(n *sitter.Node) *parse.Binding {
	m := l.f.module
	b := l.bindings().Once(pyText(m, n), n.StartByte())
	if b == nil || b.Scope == "class_definition" || b.Scope == "module" && m.bindingIndex().dynamic {
		return nil // a name in a class body is no name of its methods; globals() can set one of the module
	}
	return b
}

// typeBinding follows only the declared name through type wrappers. The
// right side of an alias, bounds and generic arguments are uses. The type
// parameters of an alias are scoped to that alias, not to its function.
func typeBinding(name, parent *sitter.Node) bool {
	for parent != nil {
		switch parent.Kind() {
		case "type", "generic_type", "constrained_type", "splat_type":
			for prev := name.PrevNamedSibling(); prev != nil; prev = prev.PrevNamedSibling() {
				if !prev.IsExtra() {
					return false
				}
			}
		case "type_alias_statement":
			return sameNode(parent.ChildByFieldName("left"), name)
		case "type_parameter":
			fn := parent.Parent()
			return fn != nil && fn.Kind() == "function_definition" && sameNode(fn.ChildByFieldName("type_parameters"), parent)
		default:
			return false
		}
		name, parent = parent, parent.Parent()
	}
	return false
}

var pyBindingForms = parse.BindingForms{
	Names:     func(kind, _ string) bool { return kind == "identifier" },
	Functions: map[string]bool{"function_definition": true, "lambda": true},
	Scopes:    map[string]bool{"class_definition": true},
	Open:      map[string]bool{"wildcard_import": true},
	Through:   map[string]bool{"parenthesized_expression": true, "tuple": true, "list": true, "expression_list": true, "dotted_name": true},
	Reads: func(parent, field string) bool {
		switch parent {
		case "argument_list", "binary_operator", "boolean_operator", "comparison_operator", "not_operator", "unary_operator", "interpolation",
			"conditional_expression", "return_statement", "set", "pair", "subscript", "slice", "if_statement",
			"elif_clause", "while_statement", "assert_statement", "attribute", "call", "keyword_argument", "yield", "list_splat", "relative_import", "expression_statement", "type", "generic_type", "splat_type", "union_type":
			return true
		case "assignment", "augmented_assignment", "for_statement", "for_in_clause":
			return field == "right"
		case "named_expression", "default_parameter", "typed_default_parameter":
			return field == "value"
		case "lambda":
			return field == "body"
		case "import_from_statement":
			return field == "module_name"
		case "aliased_import":
			return field == "name"
		}
		return false
	},
	Inner: func(parent, field string) bool {
		switch parent {
		case "parameters", "lambda_parameters", "typed_parameter":
			return true
		case "default_parameter", "typed_default_parameter":
			return field == "name"
		case "assignment": // a name that is global there has one more occurrence
			return field == "left"
		}
		return false
	},
	Scoped:   typeBinding,
	Declares: declaresOnly,
}

// pyFirstLogger returns the call that makes the logger of x.getChild(...), or n.
func pyFirstLogger(m *pythonModule, n *sitter.Node) *sitter.Node {
	for n != nil && n.Kind() == "call" {
		fn := n.ChildByFieldName("function")
		if pyText(m, pyField(fn, "attribute")) != "getChild" {
			break
		}
		n = fn.ChildByFieldName("object")
	}
	return n
}

// writesTraceback reports a log call that also writes the exception that is
// handled. Its text can hold a credential, for example the address of a request.
func (l pyLine) writesTraceback(call *sitter.Node) bool {
	m := l.f.module
	fn := call.ChildByFieldName("function")
	if pyText(m, pyField(fn, "attribute")) == analysispacks.PythonLogException || l.f.qualified(pyText(m, fn)) == analysispacks.PythonLoggingException {
		return true
	}
	option := pyKeywordIn(m, call, analysispacks.PythonLogExcInfo)
	return option != nil && pyText(m, option) != "False" && pyText(m, option) != "None"
}
