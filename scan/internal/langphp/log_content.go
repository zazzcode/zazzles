package langphp

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// visiblyHarmless reports whether a logged expression is built only of literals,
// lengths, comparisons and facts that the flow recorded, such as the host of an
// address. It reads the source of the expression and follows no value. No variable
// counts: a call can change its argument, and extract, $$x and an included file can
// set any variable. See .zazz/specifications/scan/python-log-calls.md, rule 1.
func (f *phpFlow) visiblyHarmless(n *sitter.Node, paths parse.ConfigurationPaths) bool {
	if n == nil {
		return false
	}
	m := f.module
	children := func(n *sitter.Node) bool {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Kind() != "comment" && !f.visiblyHarmless(c, paths) {
				return false
			}
		}
		return true
	}
	switch n.Kind() {
	case "integer", "float", "boolean", "null", "string", "string_content", "escape_sequence":
		return true
	case "encapsed_string", "parenthesized_expression", "array_creation_expression", "array_element_initializer":
		return children(n)
	case "name":
		switch phpText(m, n) {
		case "PHP_EOL", "PHP_VERSION", "__LINE__", "__FILE__", "__DIR__", "__FUNCTION__", "__CLASS__", "__METHOD__", "__NAMESPACE__":
			return true
		}
	case "unary_op_expression":
		return n.ChildCount() > 0 && n.Child(0).Kind() == "!" || children(n)
	case "cast_expression":
		kind := strings.ToLower(phpText(m, phpField(n, "type")))
		return kind == "bool" || kind == "boolean" || f.visiblyHarmless(phpField(n, "value"), paths)
	case "conditional_expression":
		return f.visiblyHarmless(phpField(n, "body"), paths) && f.visiblyHarmless(phpField(n, "alternative"), paths)
	case "binary_expression":
		switch strings.ToLower(phpText(m, phpField(n, "operator"))) {
		case "==", "===", "!=", "!==", "<>", "<", ">", "<=", ">=", "<=>", "&&", "||", "and", "or", "xor", "instanceof":
			return true
		}
		return f.visiblyHarmless(phpField(n, "left"), paths) && f.visiblyHarmless(phpField(n, "right"), paths)
	case "function_call_expression":
		if !f.set.phpDeserializationBuiltin(m, phpCallee(n)) {
			return false
		}
		if paths.FactAt(parse.Span(m.file, n)) {
			return true
		}
		name := strings.ToLower(strings.TrimPrefix(phpText(m, phpCallee(n)), `\`))
		if row, ok := analysispacks.PHPValidators.Get(name); ok && row.LogNonContent {
			return true
		}
		switch name {
		case "strlen", "count", "sizeof", "isset", "empty", "in_array", "array_key_exists":
			return true
		case "sprintf", "json_encode":
			args := phpField(n, "arguments")
			for i := uint(0); i < args.NamedChildCount(); i++ {
				a := args.NamedChild(i)
				if a.Kind() == "comment" {
					continue
				}
				if a.Kind() != "argument" || a.NamedChildCount() == 0 || !f.visiblyHarmless(a.NamedChild(a.NamedChildCount()-1), paths) {
					return false
				}
			}
			return true
		}
	}
	return false
}
