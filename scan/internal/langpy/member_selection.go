package langpy

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// literalLookup identifies a single use of a selector bound by this invocation.
// A first assignment leaves no preceding statement that could change the key.
// The arguments of the inner call must themselves be plain names.
func (f *pythonFlow) literalLookup(call *sitter.Node, target *pythonBoundCallable, values []pythonValue) (*sitter.Node, string) {
	// Avoid reading the body or resolving bindings for a dynamic key.
	if !slices.ContainsFunc(values, func(v pythonValue) bool { return v.literal != "" && plainConstant(v) }) {
		return nil, ""
	}
	body := pyField(target.fn, "body")
	if body == nil || body.NamedChildCount() == 0 {
		return nil, ""
	}
	stmt := body.NamedChild(0)
	if stmt.Kind() != "expression_statement" || stmt.NamedChildCount() != 1 {
		return nil, ""
	}
	assign := stmt.NamedChild(0)
	lookup := pyField(assign, "right")
	if assign.Kind() != "assignment" || lookup == nil || lookup.Kind() != "subscript" || lookup.ChildCount() != 4 {
		return nil, ""
	}
	inner, key, _ := pyLookupParts(target.module, lookup)
	if inner == nil || inner.Kind() != "call" || key == nil || key.Kind() != "identifier" {
		return nil, ""
	}
	if f.late || len(f.gaps) != 0 || len(f.holds) != 0 || len(f.guards) != 0 {
		return nil, ""
	}
	params := f.directParameters(call, target, len(values))
	selector := pyText(target.module, key)
	for i, p := range params {
		if pyText(target.module, p) != selector {
			continue
		}
		arg := pyField(call, "arguments").NamedChild(uint(i))
		literal := memberString(f.module, arg)
		if literal != "" && plainConstant(values[i]) && values[i].literal == literal {
			return inner, literal
		}
	}
	return nil, ""
}

// directParameters checks the same definition used by the flow against the
// single-binding reader. Only ordinary positional calls have a direct mapping.
func (f *pythonFlow) directParameters(call *sitter.Node, target *pythonBoundCallable, count int) []*sitter.Node {
	fn := target.fn
	name, args := pyField(call, "function"), pyField(call, "arguments")
	params := pyField(fn, "parameters")
	if name == nil || name.Kind() != "identifier" || args == nil || params == nil || call.HasError() {
		return nil
	}
	if fn.Kind() != "function_definition" || fn.HasError() || fn.Parent().Kind() != "module" ||
		fn.Child(0).Kind() != "def" || len(target.closure) != 0 {
		return nil
	}
	if params.NamedChildCount() != uint(count) || args.NamedChildCount() != uint(count) {
		return nil
	}
	seen := map[string]bool{}
	for i := uint(0); i < uint(count); i++ {
		p := params.NamedChild(i)
		id := pyText(target.module, p)
		if p.Kind() != "identifier" || seen[id] {
			return nil
		}
		seen[id] = true
		switch args.NamedChild(i).Kind() {
		case "keyword_argument", "list_splat", "dictionary_splat", "comment":
			return nil
		}
	}
	d, ok := f.set.boundTo(f.module, name)
	if !ok || d.module != target.module || !pySameNode(d.node, fn) || !f.set.stableWitnessReference(f.module, pyText(f.module, name)) {
		return nil
	}
	return pyNamed(params)
}

// selectedReturn keeps the selected input's existing path. The normal return
// and subscript readers add their transfers afterwards. A map carried by a
// merged or assigned value is insufficient evidence of a fresh dictionary.
func (f *pythonFlow) selectedReturn(call *sitter.Node, target *pythonBoundCallable, values []pythonValue, result pythonValue) pythonValue {
	if target.module != f.module || result.unknown || len(result.gaps) != 0 || len(result.configuration) != 0 {
		return result
	}
	if len(result.deps) != len(result.fields) || len(result.fields) < 2 {
		return result
	}
	body := pyField(target.fn, "body")
	if body == nil || body.NamedChildCount() != 1 {
		return result
	}
	ret := body.NamedChild(0)
	if ret.Kind() != "return_statement" || ret.NamedChildCount() != 1 {
		return result
	}
	dict := ret.NamedChild(0)
	if dict.Kind() != "dictionary" || int(dict.NamedChildCount()) != len(result.fields) {
		return result
	}
	params := f.directParameters(call, target, len(values))
	if len(params) == 0 {
		return result
	}
	names := map[string]bool{}
	for i, p := range params {
		if pyField(call, "arguments").NamedChild(uint(i)).Kind() != "identifier" {
			return result
		}
		names[pyText(f.module, p)] = true
	}
	for i := uint(0); i < dict.NamedChildCount(); i++ {
		pair := dict.NamedChild(i)
		key := memberString(f.module, pyField(pair, "key"))
		v := pyField(pair, "value")
		if key == "" || v == nil || v.Kind() != "identifier" || !names[pyText(f.module, v)] || !f.rawMember(result.fields[key]) {
			return result
		}
	}
	if member, ok := result.fields[f.memberKey]; ok {
		return member
	}
	return result
}

func (f *pythonFlow) rawMember(v pythonValue) bool {
	if len(v.deps) != 1 || v.fields != nil || v.built || v.unknown || len(v.gaps) != 0 {
		return false
	}
	dep := v.deps[0]
	if dep.late || dep.protection != "raw" || dep.dep.Source.Kind != "input_source" || dep.key == "" {
		return false
	}
	// The input inventory must still account for each member. Repeated
	// reads of the same field can replace the earlier source location.
	input := f.inputs[dep.container+"."+dep.key]
	if len(input.deps) != 1 || input.deps[0].dep.Source.Span != dep.dep.Source.Span {
		return false
	}
	for _, step := range dep.dep.Transfers {
		switch step.Kind {
		case "field_projection", "argument_to_parameter", "value_reference":
		default:
			return false
		}
	}
	return true
}

func memberString(m *pythonModule, n *sitter.Node) string {
	if n == nil || n.Kind() != "string" {
		return ""
	}
	text := pyText(m, n)
	if len(text) < 3 || (text[0] != '\'' && text[0] != '"') || text[0] != text[len(text)-1] {
		return ""
	}
	if strings.ContainsAny(text[1:len(text)-1], "\\'\"\n\r") {
		return ""
	}
	return text[1 : len(text)-1]
}
