package langphp

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// contentOf returns what is known about the content of an expression with the
// value v. A variable, an entry, a property or a call result without any known
// origin has unknown content: it can be a credential that the scan does not see.
func (f *phpFlow) contentOf(n *sitter.Node, v phpValue) parse.Content {
	switch n.Kind() {
	case "integer", "float", "true", "false", "null", "boolean", "string", "encapsed_string", "array_creation_expression":
		return max(v.content, parse.ContentKnown)
	case "unary_op_expression":
		if n.ChildCount() > 0 && n.Child(0).Kind() == "!" {
			return parse.ContentKnown
		}
		return v.content
	case "yield_expression":
		return parse.ContentUnknown
	case "name":
		if text := phpText(f.module, n); !f.set.openConstant(text) && (v.constant || strings.HasPrefix(text, "PHP_") || strings.HasPrefix(text, "__")) {
			return parse.ContentKnown
		}
	case "variable_name":
		if state := f.set.nameWrites(f.module, n).State(phpVarName(f.module, n), n.StartByte()); state != parse.ContentUnstated {
			return state
		}
	case "subscript_expression", "member_access_expression", "nullsafe_member_access_expression",
		"scoped_property_access_expression", "class_constant_access_expression", "function_call_expression",
		"member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression",
		"object_creation_expression", "conditional_expression", "shell_command_expression", "include_expression", "include_once_expression",
		"require_expression", "require_once_expression":
	default:
		return v.content
	}
	recorded := slices.ContainsFunc(v.deps, func(d phpDep) bool {
		container, key := phpLogOrigin(d)
		class, _ := parse.LogDataClass(container, key)
		return container == "session" || class != "" && d.dep.Source.Kind == "input_source"
	})
	if v.content == parse.ContentUnstated && len(v.configured) == 0 && !recorded {
		return parse.ContentUnknown
	}
	return v.content
}

// callContent returns the content state of the result of a function that is not
// followed. joined is the state of its arguments.
func (f *phpFlow) callContent(name string, joined parse.Content) parse.Content {
	if _, transform := analysispacks.PHPBuiltinContentEffect(name); (transform || phpTextCalls[name]) && f.phpBuiltinEffectName(name) {
		return max(joined, parse.ContentKnown) // the text of the arguments in another form
	}
	return parse.ContentUnknown
}

// phpTextCalls return the text or the numbers of their arguments in another
// form, or a fact of the time or the process.
var phpTextCalls = map[string]bool{"json_encode": true, "print_r": true, "var_export": true, "implode": true, "join": true, "sprintf": true, "number_format": true,
	"str_repeat": true, "str_pad": true, "strtoupper": true, "strtolower": true, "ucfirst": true, "trim": true, "substr": true, "round": true, "floor": true, "ceil": true,
	"min": true, "max": true, "abs": true, "intval": true, "strval": true, "array_merge": true, "array_keys": true, "array_values": true, "range": true,
	"date": true, "gmdate": true, "time": true, "microtime": true, "getmypid": true, "memory_get_usage": true}
