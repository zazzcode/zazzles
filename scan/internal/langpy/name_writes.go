package langpy

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// pyNames holds the writes of each outermost function of a module, and the
// names of the module that hold only known text or numbers.
type pyNames struct {
	functions []*sitter.Node
	writes    map[uint]*parse.NameWrites
	known     map[string]bool
	// other are the names that an import, a class or a pattern of the module binds.
	// star is the place of its last import with *.
	other map[string]bool
	star  uint
}

// nameWrites returns the writes of the function around n. It is nil outside of functions.
func (m *pythonModule) nameWrites(n *sitter.Node) *parse.NameWrites {
	names := m.nameIndex()
	for _, fn := range names.functions {
		if fn.StartByte() > n.StartByte() || fn.EndByte() < n.EndByte() {
			continue
		}
		w := names.writes[fn.StartByte()]
		if w == nil {
			var scope parse.NameScope
			w, scope = parse.NewNameWrites(fn)
			(&pyWriteWalk{m: m}).function(fn, scope)
			w.Resolve(func(n *sitter.Node, name func(string) bool) bool {
				return pyPlain(m, n, func(used string) bool { return name(used) || m.knownName(used) && !w.Binds(used) })
			})
			names.writes[fn.StartByte()] = w
		}
		return w
	}
	return nil
}

func (m *pythonModule) nameIndex() *pyNames {
	if m.names != nil {
		return m.names
	}
	m.names = &pyNames{writes: map[uint]*parse.NameWrites{}, known: map[string]bool{}, other: map[string]bool{}}
	var find func(*sitter.Node)
	find = func(n *sitter.Node) {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			c := n.NamedChild(i)
			switch c.Kind() {
			case "function_definition":
				m.names.functions = append(m.names.functions, c)
				continue
			case "class_definition":
				m.names.other[pyText(m, c.ChildByFieldName("name"))] = true
			case "wildcard_import":
				m.names.star = c.StartByte()
			case "import_from_statement", "import_statement":
				for j := uint(0); j < c.NamedChildCount(); j++ {
					m.names.other[pyImported(m, c.NamedChild(j))] = true
				}
			case "case_pattern", "list_pattern", "list_splat_pattern", "tuple_pattern":
				pyWalk(c, func(name *sitter.Node) { m.names.other[pyText(m, name)] = true })
			}
			find(c)
		}
	}
	find(m.tree.RootNode())
	return m.names
}

// knownName reports a name of the module that is set once, to text or a number
// that is built of literals.
func (m *pythonModule) knownName(name string) bool {
	if name == "__name__" || name == "__file__" {
		return true
	}
	names := m.nameIndex()
	known, done := names.known[name]
	if !done {
		names.known[name] = false
		value := m.vars[name]
		known = value != nil && !pyObject(m, value) && !m.bindingIndex().dynamic && m.bindingIndex().writes[name] == 1 && m.funcs[name] == nil &&
			!names.other[name] && names.star < value.StartByte() && pyPlain(m, value, m.knownName)
		names.known[name] = known
	}
	return known
}

func pyImported(m *pythonModule, n *sitter.Node) string {
	if alias := pyField(n, "alias"); alias != nil {
		return pyText(m, alias)
	}
	return strings.Split(pyText(m, n), ".")[0]
}

// pyWriteWalk lists the writes of a function for parse.NameWrites.
type pyWriteWalk struct{ m *pythonModule }

func (w *pyWriteWalk) function(fn *sitter.Node, s parse.NameScope) {
	params := fn.ChildByFieldName("parameters")
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		name := p.ChildByFieldName("name")
		if name == nil {
			name = p
			for name.Kind() != "identifier" && name.NamedChildCount() > 0 {
				name = name.NamedChild(0)
			}
		}
		// The flow binds the parameters of a function, not those of a lambda.
		s.Declare(pyText(w.m, name))
		s.Add(parse.NameWrite{Name: pyText(w.m, name), At: fn.StartByte(), Mutable: true, Read: fn.Kind() != "lambda", Shadow: fn.Kind() == "lambda"})
	}
	w.walk(fn.ChildByFieldName("body"), s)
}

// bind adds a write of each name in a target. read marks a target that the flow
// binds itself; it does so only for a name and for the names of a plain tuple.
func (w *pyWriteWalk) bind(target *sitter.Node, values []*sitter.Node, read bool, x parse.NameWrite, s parse.NameScope) {
	if target == nil {
		return
	}
	x.Values, x.Read = values, read
	x.Mutable = len(values) == 0 && !x.Number || len(values) > 0 && pyObject(w.m, values[0])
	switch target.Kind() {
	case "identifier":
		x.Name = pyText(w.m, target)
		s.Add(x)
	case "attribute", "subscript":
		x.Name, x.Object, x.Read = pyRoot(w.m, target), true, false
		s.Add(x)
	case "pattern_list", "tuple_pattern":
		for i := uint(0); i < target.NamedChildCount(); i++ {
			c := target.NamedChild(i)
			w.bind(c, values, read && c.Kind() == "identifier", x, s)
		}
	default:
		for i := uint(0); i < target.NamedChildCount(); i++ {
			w.bind(target.NamedChild(i), values, false, x, s)
		}
	}
}

// declare says which names of a target belong to the function.
func (w *pyWriteWalk) declare(target *sitter.Node, outer map[string]bool, s parse.NameScope) {
	if target == nil || target.Kind() == "attribute" || target.Kind() == "subscript" {
		return
	}
	if target.Kind() == "identifier" && !outer[pyText(w.m, target)] {
		s.Declare(pyText(w.m, target))
	}
	for i := uint(0); i < target.NamedChildCount(); i++ {
		w.declare(target.NamedChild(i), outer, s)
	}
}

func (w *pyWriteWalk) walk(body *sitter.Node, s parse.NameScope) {
	outer := map[string]bool{} // the names of global and nonlocal statements
	var walk func(*sitter.Node, parse.NameScope)
	children := func(n *sitter.Node, s parse.NameScope) {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i), s)
		}
	}
	walk = func(n *sitter.Node, s parse.NameScope) {
		if n == nil {
			return
		}
		at := parse.NameWrite{At: n.StartByte()}
		switch n.Kind() {
		case "function_definition", "lambda":
			if n.Kind() == "function_definition" {
				name := n.ChildByFieldName("name")
				w.declare(name, outer, s)
				w.bind(name, nil, true, at, s)
			}
			w.function(n, s.Function(n))
			return
		case "class_definition":
			w.declare(n.ChildByFieldName("name"), outer, s)
			w.bind(n.ChildByFieldName("name"), nil, false, at, s)
		case "global_statement", "nonlocal_statement":
			for i := uint(0); i < n.NamedChildCount(); i++ {
				outer[pyText(w.m, n.NamedChild(i))] = true
			}
			return
		case "assignment", "augmented_assignment":
			if right := n.ChildByFieldName("right"); right != nil {
				left := n.ChildByFieldName("left")
				w.declare(left, outer, s)
				w.bind(left, []*sitter.Node{right}, true, at, s)
				w.alias(right, at, s)
			}
		case "named_expression":
			w.declare(n.ChildByFieldName("name"), outer, s)
			w.bind(n.ChildByFieldName("name"), []*sitter.Node{n.ChildByFieldName("value")}, false, at, s)
		case "for_statement":
			s = s.Loop(n)
			w.declare(n.ChildByFieldName("left"), outer, s)
			w.iterate(n, at, s)
		case "while_statement":
			s = s.Loop(n)
		case "list_comprehension", "set_comprehension", "dictionary_comprehension", "generator_expression":
			at.From, at.To = n.StartByte(), n.EndByte()
			for i := uint(0); i < n.NamedChildCount(); i++ {
				if c := n.NamedChild(i); c.Kind() == "for_in_clause" {
					w.iterate(c, at, s)
				}
			}
		case "as_pattern":
			w.declare(n.ChildByFieldName("alias"), outer, s)
			w.bind(n.ChildByFieldName("alias"), nil, false, at, s)
		case "import_statement", "import_from_statement":
			for i := uint(0); i < n.NamedChildCount(); i++ {
				at.Name = pyImported(w.m, n.NamedChild(i))
				s.Declare(at.Name)
				s.Add(at)
			}
			return
		case "match_statement":
			s = s.Anytime()
		case "case_pattern":
			w.declare(n, outer, s)
			w.bind(n, nil, false, at, s)
			return
		case "call":
			w.call(n, s)
		}
		children(n, s)
	}
	walk(body, s)
}

// iterate adds the names that a loop or a comprehension sets. The counter of
// range and enumerate is a number.
func (w *pyWriteWalk) iterate(n *sitter.Node, x parse.NameWrite, s parse.NameScope) {
	left, right := n.ChildByFieldName("left"), n.ChildByFieldName("right")
	if right != nil && right.Kind() == "call" && pyText(w.m, right.ChildByFieldName("function")) == "enumerate" &&
		left != nil && left.Kind() == "pattern_list" && left.NamedChildCount() == 2 {
		if args := right.ChildByFieldName("arguments"); args.NamedChildCount() > 0 {
			number := x
			number.Number = true
			w.bind(left.NamedChild(0), nil, false, number, s)
			w.bind(left.NamedChild(1), []*sitter.Node{args.NamedChild(0)}, false, x, s)
			return
		}
	}
	w.bind(left, []*sitter.Node{right}, false, x, s)
}

// pyReadMethods do not change the object that they belong to.
var pyReadMethods = map[string]bool{"get": true, "keys": true, "values": true, "items": true, "copy": true, "count": true, "index": true, "startswith": true, "endswith": true,
	"split": true, "join": true, "format": true, "replace": true, "strip": true}

// pyReaders do not change or keep their arguments.
var pyReaders = map[string]bool{"len": true, "bool": true, "str": true, "int": true, "float": true, "repr": true, "print": true, "type": true, "isinstance": true, "sorted": true,
	"min": true, "max": true, "sum": true, "any": true, "all": true, "range": true, "enumerate": true, "dict": true, "list": true, "tuple": true, "set": true}

// call adds what a call can do to its object and its arguments.
func (w *pyWriteWalk) call(n *sitter.Node, s parse.NameScope) {
	fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
	if fn == nil || args == nil {
		return
	}
	x := parse.NameWrite{At: n.EndByte(), Object: true}
	name, method := pyText(w.m, fn), pyText(w.m, pyField(fn, "attribute"))
	if method != "" && !pyReadMethods[method] && !pyPackageLogMethods[method] {
		var values []*sitter.Node
		for i := uint(0); i < args.NamedChildCount(); i++ {
			value := args.NamedChild(i)
			if value.Kind() == "keyword_argument" {
				value = value.ChildByFieldName("value")
			}
			values = append(values, value)
		}
		if args.Kind() != "argument_list" {
			values = []*sitter.Node{args}
		}
		if len(values) > 0 {
			x.Name, x.Values = pyRoot(w.m, fn), values
			s.Add(x)
		}
	}
	module, _, _ := strings.Cut(name, ".")
	switch module {
	case "json", "logging", "requests", "httpx", "urllib":
		return
	}
	if !pyReaders[name] && !pyReadMethods[method] && !pyPackageLogMethods[method] {
		w.alias(args, parse.NameWrite{At: n.EndByte()}, s)
	}
}

// alias adds a write without a value for each name whose object gets a second
// name here, or goes into a call: what happens to it there is not seen.
func (w *pyWriteWalk) alias(n *sitter.Node, x parse.NameWrite, s parse.NameScope) {
	if n == nil {
		return
	}
	x.Object = true
	switch n.Kind() {
	case "identifier":
		x.Name = pyText(w.m, n)
		s.Add(x)
	case "keyword_argument":
		w.alias(n.ChildByFieldName("value"), x, s)
	case "pair":
		w.alias(n.ChildByFieldName("value"), x, s)
	case "attribute", "subscript":
		x.Name = pyRoot(w.m, n) // the part can be an object too
		s.Add(x)
	case "argument_list", "list", "tuple", "set", "dictionary", "expression_list", "parenthesized_expression", "conditional_expression", "boolean_operator",
		"list_splat", "dictionary_splat":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			w.alias(n.NamedChild(i), x, s)
		}
	}
}

// pyRoot returns the name at the start of a chain of attributes and entries.
func pyRoot(m *pythonModule, n *sitter.Node) string {
	for n != nil && n.Kind() != "identifier" {
		next := pyField(n, "object")
		if next == nil && n.Kind() == "subscript" {
			next = pyField(n, "value")
		}
		n = next
	}
	return pyText(m, n)
}

// pyTextCalls return the text or the number of their arguments in another form.
var pyTextCalls = map[string]bool{"str": true, "int": true, "float": true, "round": true, "repr": true, "min": true, "max": true, "sum": true, "abs": true}

// pyObject reports whether a value can be changed in place.
func pyObject(m *pythonModule, n *sitter.Node) bool {
	if n == nil {
		return true
	}
	any := func(nodes ...*sitter.Node) bool {
		for _, c := range nodes {
			if pyObject(m, c) {
				return true
			}
		}
		return false
	}
	switch n.Kind() {
	case "string", "concatenated_string", "integer", "float", "true", "false", "none", "comparison_operator", "not_operator", "unary_operator", "subscript":
		return false
	case "binary_operator":
		return any(n.ChildByFieldName("left"), n.ChildByFieldName("right"))
	case "boolean_operator":
		return any(n.ChildByFieldName("left"), n.ChildByFieldName("right"))
	case "conditional_expression":
		return n.NamedChildCount() != 3 || any(n.NamedChild(0), n.NamedChild(2))
	case "parenthesized_expression", "await":
		return any(n.NamedChild(0))
	case "call":
		fn := n.ChildByFieldName("function")
		name, method := pyText(m, fn), pyText(m, pyField(fn, "attribute"))
		switch method {
		case "get", "getenv", "strip", "lower", "upper", "replace", "format", "join", "dumps":
			return false
		}
		return !pyTextCalls[name] && name != "len" && name != "bool"
	}
	return true
}

// pyPlain reports whether an expression is built only of literals and facts such
// as a length. known answers for the names in it.
func pyPlain(m *pythonModule, n *sitter.Node, known func(string) bool) bool {
	if n == nil {
		return false
	}
	all := func(n *sitter.Node) bool {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Kind() != "comment" && !pyPlain(m, c, known) {
				return false
			}
		}
		return true
	}
	switch n.Kind() {
	case "integer", "float", "true", "false", "none", "comparison_operator", "not_operator", "string_content", "string_start", "string_end", "escape_interpolation", "type_conversion":
		return true
	case "identifier":
		return known(pyText(m, n))
	case "assignment":
		return pyPlain(m, n.ChildByFieldName("right"), known)
	case "conditional_expression":
		return n.NamedChildCount() == 3 && pyPlain(m, n.NamedChild(0), known) && pyPlain(m, n.NamedChild(2), known)
	case "keyword_argument":
		return pyPlain(m, n.ChildByFieldName("value"), known)
	case "subscript":
		return pyPlain(m, n.ChildByFieldName("value"), known)
	case "string", "concatenated_string", "interpolation", "format_specifier", "unary_operator", "binary_operator", "boolean_operator", "parenthesized_expression",
		"list", "tuple", "set", "dictionary", "pair", "expression_list", "argument_list":
		return all(n)
	case "call":
		fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
		name := pyText(m, fn)
		if fn.Kind() == "identifier" && (m.vars[name] != nil || m.funcs[name] != nil || m.imports[name].node != nil) {
			return false
		}
		switch {
		case name == "len" || name == "bool" || name == "range" || name == "isinstance":
			return true
		case pyTextCalls[name]:
			return all(args)
		case fn.Kind() == "attribute":
			return pyPlain(m, fn.ChildByFieldName("object"), known) && all(args)
		}
	}
	return false
}
