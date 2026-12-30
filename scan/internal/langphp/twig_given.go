package langphp

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// phpTextReader says which values of a function are text for sure: a string, a
// number, a boolean, null, or an array of them, and never a Twig\Markup object.
// It accepts only the forms that it reads. A form that is not named here does
// not count, and neither does a name with a mention that is not named here.
type phpTextReader struct {
	flow  *phpFlow
	call  *sitter.Node              // the render call, which gets its arguments by value
	names map[string][]*sitter.Node // the mentions of each name
	known map[string]bool           // the names that were read
}

func (f *phpFlow) textReader(at *sitter.Node) *phpTextReader {
	r := &phpTextReader{flow: f, call: at, names: map[string][]*sitter.Node{}, known: map[string]bool{}}
	fn := at
	for fn != nil && !phpIsFunction(fn) {
		fn = fn.Parent()
	}
	if fn == nil {
		return r
	}
	hidden := !f.phpBuiltinEffectName("extract") // use function extract as pull
	phpWalk(fn, func(n *sitter.Node) {
		switch n.Kind() {
		case "variable_name":
			name := phpVarName(f.module, n)
			r.names[name] = append(r.names[name], n)
		case "function_call_expression":
			switch strings.ToLower(strings.TrimPrefix(f.callName(n), `\`)) {
			case "extract", "compact", "eval":
				hidden = true
			}
		case "dynamic_variable_name", "include_expression", "include_once_expression", "require_expression", "require_once_expression":
			hidden = true
		}
	})
	if hidden { // this code can give any name a value without a mention of it
		clear(r.names)
	}
	return r
}

// value returns what the one plain assignment of a name gives it. It is nil when
// there is another mention than one that only reads.
func (r *phpTextReader) value(name string) *sitter.Node {
	var value *sitter.Node
	for _, n := range r.names[name] {
		p := n.Parent()
		if value == nil && p.Kind() == "assignment_expression" && phpField(p, "left").Id() == n.Id() && p.Parent().Kind() == "expression_statement" {
			value = phpField(p, "right")
		} else if !r.reads(n) {
			return nil
		}
	}
	return value
}

// reads reports a mention that only reads the name.
func (r *phpTextReader) reads(n *sitter.Node) bool {
	for {
		p := n.Parent()
		switch p.Kind() {
		case "parenthesized_expression":
		case "subscript_expression":
			if array, _ := phpSubscriptParts(p); array.Id() != n.Id() {
				return true
			}
		case "argument":
			call := p.Parent().Parent()
			return call.Id() == r.call.Id() || r.textFunction(call)
		case "assignment_expression":
			// Destructuring can take a reference to a part: ['x' => &$z] = $v.
			return phpField(p, "right").Id() == n.Id() && slices.Contains([]string{"variable_name", "subscript_expression", "member_access_expression"}, phpField(p, "left").Kind())
		case "array_element_initializer", "binary_expression", "conditional_expression", "unary_op_expression", "cast_expression",
			"encapsed_string", "heredoc_body", "if_statement", "else_if_clause", "return_statement", "echo_statement", "anonymous_function_use_clause":
			return true
		default:
			return false
		}
		n = p
	}
}

// phpTextFunctions are functions of PHP that give a string, a number, a boolean
// or an array of strings, whatever they get. None puts a value of another
// argument into a variable.
var phpTextFunctions = func() map[string]bool {
	names := map[string]bool{analysispacks.PHPAddSlashes: true}
	for _, name := range strings.Fields(`date empty explode implode
		is_null isset json_encode lcfirst mb_strlen mb_strtolower mb_strtoupper mb_substr
		sprintf str_contains str_pad str_repeat str_starts_with`) {
		names[name] = true
	}
	for _, name := range analysispacks.PHPOutputTransforms.Names() {
		names[name] = true
	}
	for _, name := range analysispacks.PHPDigestCalls.Names() {
		row, _ := analysispacks.PHPDigestCalls.Get(name)
		if row.TwigText {
			names[name] = true
		}
	}
	for _, name := range analysispacks.PHPValidators.Names() {
		row, _ := analysispacks.PHPValidators.Get(name)
		if row.TwigText {
			names[name] = true
		}
	}
	for _, name := range analysispacks.PHPNumberResults.Names() {
		row, _ := analysispacks.PHPNumberResults.Get(name)
		if row.TwigText {
			names[name] = true
		}
	}
	for _, name := range analysispacks.PHPStringTransforms.Names() {
		row, _ := analysispacks.PHPStringTransforms.Get(name)
		if row.TwigText {
			names[name] = true
		}
	}
	for _, name := range analysispacks.PHPUnknownStringEffects.Names() {
		row, _ := analysispacks.PHPUnknownStringEffects.Get(name)
		if row.TwigText {
			names[name] = true
		}
	}
	return names
}()

func (r *phpTextReader) textFunction(call *sitter.Node) bool {
	if call.Kind() != "function_call_expression" {
		return false
	}
	name := strings.TrimPrefix(strings.ToLower(r.flow.callName(call)), `\`)
	return phpTextFunctions[name] && r.flow.phpBuiltinEffectName(name)
}

// twigGiven says what is known about each name that a render call gives its
// template in one array, written in the call or in one assignment. whole is
// true when the array can give no other name.
func (f *phpFlow) twigGiven(call *sitter.Node, index int) (given map[string]twigWrite, whole bool) {
	given = map[string]twigWrite{}
	args := phpArgs(call)
	if index >= len(args) {
		return given, true
	}
	r := f.textReader(call)
	array := phpInner(args[index])
	if array.Kind() == "variable_name" {
		array = phpInner(r.value(phpVarName(f.module, array)))
	}
	if array == nil || array.Kind() != "array_creation_expression" {
		return given, false
	}
	whole = true
	parts, _ := f.arrayParts(array)
	for _, part := range parts {
		if part.Name == "" {
			clear(given) // it can replace any name before it
			whole = false
			continue
		}
		text, known := phpStringLiteral(f.module, part.Value)
		if known = known && !strings.Contains(text, `\`); !known {
			text = ""
		}
		given[part.Name] = twigWrite{text: text, known: known, plain: r.text(part.Value)}
	}
	return given, whole
}

// text reports an expression that is text for sure.
func (r *phpTextReader) text(n *sitter.Node) bool {
	if n = phpInner(n); n == nil {
		return false
	}
	all := func(nodes []*sitter.Node) bool {
		return !slices.ContainsFunc(nodes, func(n *sitter.Node) bool { return !r.text(n) })
	}
	m := r.flow.module
	switch n.Kind() {
	case "string", "encapsed_string", "heredoc", "nowdoc", "integer", "float", "boolean", "null", "unary_op_expression":
		return true
	case "cast_expression":
		return slices.Contains([]string{"string", "int", "integer", "float", "double", "bool", "boolean"}, castKind(m, n))
	case "binary_expression":
		return phpText(m, phpField(n, "operator")) == "." || all([]*sitter.Node{phpField(n, "left"), phpField(n, "right")})
	case "conditional_expression":
		value := phpField(n, "body")
		if value == nil {
			value = phpField(n, "condition")
		}
		return all([]*sitter.Node{value, phpField(n, "alternative")})
	case "subscript_expression":
		array, _ := phpSubscriptParts(n)
		return r.text(array)
	case "array_creation_expression":
		var values []*sitter.Node
		for _, element := range parse.Children(n) {
			if element.Kind() == "comment" {
				continue
			}
			values = append(values, element.NamedChild(element.NamedChildCount()-1))
		}
		return all(values)
	case "variable_name":
		name := phpVarName(m, n)
		if known, ok := r.known[name]; ok {
			return known
		}
		r.known[name] = false // while it is read: a name can depend on itself
		r.known[name] = r.text(r.value(name))
		return r.known[name]
	case "function_call_expression":
		return r.textFunction(n)
	case "member_call_expression":
		// A read of the request of Symfony. Its default value is an argument. A read
		// that the reader knows only by the name of the method can give an object.
		input, ok := r.flow.set.inputs[r.flow.invocation.ID][m.evidence("input_source", n)]
		return ok && input.origin != "http.value" && all(phpArgs(n))
	}
	return false
}
