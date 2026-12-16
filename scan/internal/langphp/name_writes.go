package langphp

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// nameWrites returns the writes of the function around n, or those of the
// script when n is outside of functions.
func (s *phpSet) nameWrites(m *phpModule, n *sitter.Node) *parse.NameWrites {
	if m.names == nil {
		m.names = map[uint]*parse.NameWrites{}
		phpWalk(m.tree.RootNode(), func(fn *sitter.Node) {
			if fn.Kind() == "function_definition" || fn.Kind() == "method_declaration" {
				m.functions = append(m.functions, [2]uint{fn.StartByte(), fn.EndByte()})
			}
		})
	}
	root, start := m.tree.RootNode(), uint(0)
	for _, fn := range m.functions {
		if fn[0] <= n.StartByte() && n.EndByte() <= fn[1] && fn[0] >= start {
			start = fn[0] + 1 // 0 is the script
		}
	}
	if w := m.names[start]; w != nil {
		return w
	}
	scope := root
	if start > 0 {
		phpWalk(root, func(fn *sitter.Node) {
			if fn.StartByte() == start-1 && (fn.Kind() == "function_definition" || fn.Kind() == "method_declaration") {
				scope = fn
			}
		})
	}
	w, names := parse.NewNameWrites(scope)
	walk := &phpWriteWalk{s: s, m: m}
	walk.parameters(scope, names)
	if start == 0 {
		// The flow reads what a function does to these, when it follows the function.
		for name, read := range s.functionGlobals() {
			names.Add(parse.NameWrite{Name: name, Read: read, Mutable: true, Shadow: true})
		}
	}
	for i := uint(0); i < scope.NamedChildCount(); i++ {
		walk.walk(scope.NamedChild(i), names)
	}
	w.Resolve(func(n *sitter.Node, name func(string) bool) bool { return s.plain(m, n, name) })
	m.names[start] = w
	return w
}

// functionGlobals returns the variables of scripts that a function can set, and
// whether it does so with a global declaration.
func (s *phpSet) functionGlobals() map[string]bool {
	if s.globalNames != nil {
		return s.globalNames
	}
	s.globalNames = map[string]bool{}
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || !strings.Contains(string(m.src), "global $") && !strings.Contains(string(m.src), "$GLOBALS") {
			continue
		}
		phpWalk(m.tree.RootNode(), func(n *sitter.Node) {
			switch n.Kind() {
			case "method_declaration":
				// What a method does to a variable of the script is not read.
				phpWalk(n, func(c *sitter.Node) {
					for i := uint(0); c.Kind() == "global_declaration" && i < c.NamedChildCount(); i++ {
						s.globalNames[phpVarName(m, c.NamedChild(i))] = false
					}
				})
			case "global_declaration":
				for i := uint(0); i < n.NamedChildCount(); i++ {
					if name := phpVarName(m, n.NamedChild(i)); name != "" {
						if _, ok := s.globalNames[name]; !ok {
							s.globalNames[name] = true
						}
					}
				}
			case "assignment_expression", "augmented_assignment_expression":
				for left := phpField(n, "left"); left != nil && left.Kind() == "subscript_expression"; {
					object, index := phpSubscriptParts(left)
					if name, ok := phpStringLiteral(m, index); ok && phpVarName(m, object) == "GLOBALS" {
						s.globalNames[name] = false
					}
					left = object
				}
			}
		})
	}
	return s.globalNames
}

// openConstant reports a constant that a define call can set to a value which
// is not built of literals.
func (s *phpSet) openConstant(name string) bool {
	if s.openConstants == nil {
		s.openConstants = map[string]bool{}
		for _, file := range s.files {
			m := s.modules[file]
			if m == nil || !strings.Contains(string(m.src), "define") {
				continue
			}
			phpWalk(m.tree.RootNode(), func(n *sitter.Node) {
				if n.Kind() != "function_call_expression" || !strings.EqualFold(phpText(m, phpCallee(n)), "define") {
					return
				}
				args := phpArgs(n)
				if len(args) < 2 {
					return
				}
				if text, ok := phpStringLiteral(m, args[0]); ok && !s.plain(m, args[1], func(string) bool { return false }) {
					s.openConstants[text] = true
				}
			})
		}
	}
	return s.openConstants[name]
}

// phpWriteWalk lists the writes of a function for parse.NameWrites.
type phpWriteWalk struct {
	s *phpSet
	m *phpModule
}

func (w *phpWriteWalk) parameters(fn *sitter.Node, s parse.NameScope) {
	params := phpField(fn, "parameters")
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		name := phpVarName(w.m, phpField(params.NamedChild(i), "name"))
		s.Declare(name)
		s.Add(parse.NameWrite{Name: name, At: fn.StartByte(), Mutable: true, Read: true})
	}
}

// bind adds a write of each variable in a target. read marks a target that the
// flow binds itself: a variable, or an entry of one.
func (w *phpWriteWalk) bind(target *sitter.Node, read bool, x parse.NameWrite, s parse.NameScope) {
	if target == nil {
		return
	}
	x.Read = read
	switch target.Kind() {
	case "variable_name":
		x.Name = phpVarName(w.m, target)
		s.Declare(x.Name)
		s.Add(x)
	case "dynamic_variable_name":
		x.Name, x.Values, x.Read = parse.EveryName, nil, false
		s.Add(x)
	case "subscript_expression", "member_access_expression", "nullsafe_member_access_expression":
		object, index := phpSubscriptParts(target)
		x.Name, x.Object = phpRoot(w.m, target), true
		x.Read = read && target.Kind() == "subscript_expression" && object.Kind() == "variable_name"
		if x.Name == "GLOBALS" {
			x.Name, _ = phpStringLiteral(w.m, index)
			x.Object, x.Read, x.Values = false, false, nil
		}
		s.Add(x)
	default:
		for i := uint(0); i < target.NamedChildCount(); i++ {
			w.bind(target.NamedChild(i), false, x, s)
		}
	}
}

func (w *phpWriteWalk) walk(n *sitter.Node, s parse.NameScope) {
	if n == nil {
		return
	}
	// The value of an entry can be an object; the flow reads the entry itself.
	x := parse.NameWrite{At: n.StartByte(), Mutable: true}
	switch n.Kind() {
	case "function_definition", "method_declaration":
		return
	case "anonymous_function", "anonymous_function_creation_expression", "arrow_function":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Kind() == "anonymous_function_use_clause" {
				phpWalk(c, func(v *sitter.Node) {
					if v.Kind() == "by_ref" {
						w.bind(v, false, x, s)
					}
				})
			}
		}
		s = s.Function(n)
		w.parameters(n, s)
		w.walk(phpField(n, "body"), s)
		return
	case "assignment_expression", "augmented_assignment_expression":
		x.Values = []*sitter.Node{phpField(n, "right")}
		left := phpField(n, "left")
		w.bind(left, n.Kind() == "assignment_expression" || left.Kind() == "variable_name", x, s)
	case "reference_assignment_expression":
		w.bind(phpField(n, "left"), false, x, s)
		w.bind(phpField(n, "right"), false, x, s)
	case "update_expression":
		x.Number = true
		if c := n.NamedChild(0); c != nil && c.Kind() == "variable_name" {
			x.Values = []*sitter.Node{c}
			w.bind(c, true, x, s)
		}
	case "function_static_declaration", "static_variable_declaration":
		phpWalk(n, func(c *sitter.Node) {
			if c.Kind() == "static_variable_declaration" {
				w.bind(phpField(c, "name"), false, x, s)
			}
		})
		return
	case "global_declaration":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			w.bind(n.NamedChild(i), true, x, s)
		}
		return
	case "for_statement", "while_statement", "do_statement":
		s = s.Loop(n)
	case "foreach_statement":
		s = s.Loop(n)
		w.iterate(n, x, s)
	case "try_statement":
		body := phpField(n, "body")
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); body != nil && c.Id() == body.Id() {
				w.walk(c, s.Try(n, c))
			} else {
				w.walk(c, s)
			}
		}
		return
	case "catch_clause":
		w.bind(phpField(n, "name"), false, x, s)
	case "function_call_expression":
		w.call(n, s)
	case "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression":
		switch phpText(w.m, phpField(n, "name")) {
		case "get", "log", "debug", "info", "notice", "warning", "error", "critical", "alert", "emergency":
		default:
			w.arguments(n, nil, s)
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		w.walk(n.NamedChild(i), s)
	}
}

// iterate adds the variables that a foreach sets. The flow binds plain variables.
func (w *phpWriteWalk) iterate(n *sitter.Node, x parse.NameWrite, s parse.NameScope) {
	body := phpField(n, "body")
	var collection *sitter.Node
	for i := uint(0); i < n.NamedChildCount(); i++ {
		c := n.NamedChild(i)
		switch {
		case body != nil && c.Id() == body.Id() || c.Kind() == "comment":
		case collection == nil:
			collection = c
			x.Values = []*sitter.Node{c}
		case c.Kind() == "pair":
			for j := uint(0); j < c.NamedChildCount(); j++ {
				w.bind(c.NamedChild(j), c.NamedChild(j).Kind() == "variable_name", x, s)
			}
		default:
			w.bind(c, c.Kind() == "variable_name", x, s)
		}
		if c.Kind() == "by_ref" {
			w.bind(collection, false, parse.NameWrite{At: x.At, Mutable: true}, s)
		}
	}
}

// phpReaders are builtin functions that take no argument by reference.
var phpReaders = map[string]bool{"strlen": true, "count": true, "isset": true, "empty": true, "error_log": true, "trigger_error": true, "var_dump": true, "printf": true, "hash": true,
	"hash_hmac": true, "md5": true, "sha1": true, "curl_init": true, "curl_setopt": true, "mysqli_connect": true, "in_array": true, "array_key_exists": true, "is_array": true, "is_string": true,
	"is_null": true, "is_numeric": true, "header": true, "http_build_query": true, "file_get_contents": true, "file_put_contents": true, "json_decode": true, "base64_encode": true, "base64_decode": true,
	"explode": true, "htmlspecialchars": true, "str_replace": true, "strpos": true, "str_contains": true, "define": true, "defined": true, "compact": true}

// call adds what a function can do to its arguments and to other variables.
func (w *phpWriteWalk) call(n *sitter.Node, s parse.NameScope) {
	name := strings.ToLower(strings.TrimPrefix(phpText(w.m, phpCallee(n)), `\`))
	builtin := (&phpFlow{set: w.s, module: w.m}).phpBuiltinEffectName(name)
	switch {
	case builtin && (phpReaders[name] || phpTextCalls[name]):
		return
	case name == "extract", name == "parse_str" && len(phpArgs(n)) == 1:
		s.Add(parse.NameWrite{Name: parse.EveryName, At: n.StartByte(), Mutable: true})
		return
	}
	var fn *sitter.Node
	f := &phpFlow{set: w.s, module: w.m}
	if fn = f.helperFunction(phpText(w.m, phpCallee(n))); fn == nil {
		if target := f.uniqueFunction(phpText(w.m, phpCallee(n))); target != nil {
			fn = target.fn
		}
	}
	w.arguments(n, fn, s)
}

// arguments adds a write for each variable that a call can get by reference. fn
// is the function, or nil when it is not known.
func (w *phpWriteWalk) arguments(n, fn *sitter.Node, s parse.NameScope) {
	params := phpField(fn, "parameters")
	for i, a := range phpArgs(n) {
		if params != nil && uint(i) < params.NamedChildCount() {
			byValue := true
			for j := uint(0); j < params.NamedChild(uint(i)).NamedChildCount(); j++ {
				byValue = byValue && params.NamedChild(uint(i)).NamedChild(j).Kind() != "reference_modifier"
			}
			if byValue {
				continue
			}
		}
		switch a.Kind() {
		case "variable_name", "subscript_expression", "member_access_expression":
			if name := phpRoot(w.m, a); name != "this" {
				s.Add(parse.NameWrite{Name: name, At: n.EndByte(), Mutable: true})
			}
		}
	}
}

// phpRoot returns the variable at the start of a chain of entries and properties.
func phpRoot(m *phpModule, n *sitter.Node) string {
	for n != nil {
		switch n.Kind() {
		case "variable_name":
			return phpVarName(m, n)
		case "subscript_expression":
			n, _ = phpSubscriptParts(n)
		case "member_access_expression", "nullsafe_member_access_expression":
			n = phpField(n, "object")
		default:
			return ""
		}
	}
	return ""
}

// plain reports whether an expression is built only of literals and facts such as
// a length. known answers for the variables in it.
func (s *phpSet) plain(m *phpModule, n *sitter.Node, known func(string) bool) bool {
	if n == nil {
		return false
	}
	children := func(n *sitter.Node) bool {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Kind() != "comment" && !s.plain(m, c, known) {
				return false
			}
		}
		return true
	}
	switch n.Kind() {
	case "integer", "float", "true", "false", "null", "boolean", "string", "string_content", "escape_sequence", "cast_type":
		return true
	case "variable_name":
		return known(phpVarName(m, n))
	case "name":
		text := phpText(m, n)
		if strings.HasPrefix(text, "PHP_") || strings.HasPrefix(text, "__") {
			return true
		}
		_, ok := s.constant(m, text)
		return ok
	case "encapsed_string", "unary_op_expression", "parenthesized_expression", "array_creation_expression", "array_element_initializer", "update_expression":
		return children(n)
	case "cast_expression":
		return s.plain(m, phpField(n, "value"), known)
	case "binary_expression":
		switch phpOperator(m, n) {
		case "==", "===", "!=", "!==", "<", ">", "<=", ">=", "&&", "||", "and", "or", "instanceof":
			return true
		}
		return s.plain(m, phpField(n, "left"), known) && s.plain(m, phpField(n, "right"), known)
	case "conditional_expression":
		body := phpField(n, "body")
		if body == nil {
			body = phpField(n, "condition")
		}
		return s.plain(m, body, known) && s.plain(m, phpField(n, "alternative"), known)
	case "subscript_expression":
		object, _ := phpSubscriptParts(n)
		return s.plain(m, object, known)
	case "function_call_expression":
		name := strings.ToLower(phpText(m, phpCallee(n)))
		if !(&phpFlow{set: s, module: m}).phpBuiltinEffectName(name) {
			return false
		}
		if name == "strlen" || name == "count" {
			return true
		}
		for _, a := range phpArgs(n) {
			if !s.plain(m, a, known) {
				return false
			}
		}
		return phpTextCalls[name]
	}
	return false
}
