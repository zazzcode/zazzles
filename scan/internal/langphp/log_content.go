package langphp

import (
	"slices"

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
		if v.constant {
			return parse.ContentKnown
		}
	case "variable_name", "subscript_expression", "member_access_expression", "nullsafe_member_access_expression",
		"scoped_property_access_expression", "class_constant_access_expression", "function_call_expression",
		"member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression",
		"object_creation_expression", "conditional_expression", "shell_command_expression", "include_expression", "include_once_expression",
		"require_expression", "require_once_expression":
	default:
		return v.content
	}
	request := v.binding == "symfony_request" || v.binding == "symfony_bag" || v.binding == "symfony_body_array" ||
		slices.ContainsFunc(v.deps, func(d phpDep) bool { return d.dep.Source.Kind == "input_source" })
	if v.content == parse.ContentUnstated && len(v.configured) == 0 && !request {
		return parse.ContentUnknown
	}
	return v.content
}

// callContent returns the content state of the result of a function that is not
// followed. joined is the state of its arguments.
func (f *phpFlow) callContent(name string, nodes []*sitter.Node, joined parse.Content) parse.Content {
	if f.phpBuiltinEffectName(name) {
		_, transform := analysispacks.PHPBuiltinContentEffect(name)
		if transform || name == "json_encode" || name == "print_r" || name == "var_export" {
			return joined // the text of the arguments in another form
		}
	}
	for _, n := range nodes {
		f.stored(n, parse.ContentUnknown) // it can be passed by reference
	}
	return parse.ContentUnknown
}

// mergeContent gives each variable the highest content state that it has after the
// branches. A variable that no branch writes does not join again.
func (f *phpFlow) mergeContent(branches []*phpFlow) {
	for _, b := range branches {
		for name, v := range b.env {
			if here, ok := f.env[name]; ok && here.content < v.content {
				here.content = v.content
				f.env[name] = here
			}
		}
	}
}

// stored raises the content state of a local variable that now also holds a value
// with this state.
func (f *phpFlow) stored(target *sitter.Node, content parse.Content) {
	if target == nil || target.Kind() != "variable_name" {
		return
	}
	name := phpVarName(f.module, target)
	if v, ok := f.env[name]; ok && v.content < content {
		v.content = content
		f.env[name] = v // no write for other analyses: mergeContent joins the state
	}
}
