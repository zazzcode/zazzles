package langpy

import (
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// literalLookup identifies a single use of a selector bound by this invocation.
// A first assignment leaves no preceding statement that could change the key.
// The arguments of the inner call must themselves be plain names.
func (f *pythonFlow) literalLookup(h *pythonFlow, call *sitter.Node, target *pythonBoundCallable, values []pythonValue) (*sitter.Node, string) {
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
	if !f.finalEntryCall(call) || !h.singleMemberUse(body, assign) || f.late || len(f.gaps) != 0 || len(f.holds) != 0 || len(f.guards) != 0 {
		return nil, ""
	}
	params := f.directParameters(call, target, len(values))
	selector := pyText(target.module, key)
	var literal string
	for i, p := range params {
		arg := pyField(call, "arguments").NamedChild(uint(i))
		if pyText(target.module, p) == selector {
			literal = memberString(f.module, arg)
			if literal == "" || !plainConstant(values[i]) || values[i].literal != literal {
				return nil, ""
			}
		} else if !f.directMemberInput(arg, values[i]) {
			return nil, ""
		}
	}
	if literal == "" {
		return nil, ""
	}
	return inner, literal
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
	id := pyText(f.module, name)
	// Both binding readers share an import resolver. Agreement alone
	// cannot establish which file supplies a re-export.
	if f.module != target.module {
		imp, ok := f.module.imports[id]
		if !ok || imp.name != id || imp.module+".py" != target.module.file || imp.node.Parent().Kind() != "module" {
			return nil
		}
	}
	if id != pyText(target.module, pyField(fn, "name")) || !f.set.directMemberCalls(target.module, id) {
		return nil
	}
	return pyNamed(params)
}

// selectedSource identifies an existing source without changing the return. A map carried by a
// merged or assigned value is insufficient evidence of a fresh dictionary.
func (f *pythonFlow) selectedSource(call *sitter.Node, target *pythonBoundCallable, values []pythonValue, result pythonValue) *analysis.Span {
	if target.module != f.module || result.unknown || len(result.gaps) != 0 || len(result.configuration) != 0 {
		return nil
	}
	if len(result.deps) != len(result.fields) || len(result.fields) < 2 {
		return nil
	}
	body := pyField(target.fn, "body")
	if body == nil || body.NamedChildCount() != 1 {
		return nil
	}
	ret := body.NamedChild(0)
	if ret.Kind() != "return_statement" || ret.NamedChildCount() != 1 {
		return nil
	}
	dict := ret.NamedChild(0)
	if dict.Kind() != "dictionary" || int(dict.NamedChildCount()) != len(result.fields) {
		return nil
	}
	params := f.directParameters(call, target, len(values))
	if len(params) == 0 {
		return nil
	}
	names := map[string]bool{}
	for i, p := range params {
		if pyField(call, "arguments").NamedChild(uint(i)).Kind() != "identifier" {
			return nil
		}
		names[pyText(f.module, p)] = true
	}
	for i := uint(0); i < dict.NamedChildCount(); i++ {
		pair := dict.NamedChild(i)
		key := memberString(f.module, pyField(pair, "key"))
		v := pyField(pair, "value")
		if key == "" || v == nil || v.Kind() != "identifier" || !names[pyText(f.module, v)] || !f.rawMember(result.fields[key], 2) {
			return nil
		}
	}
	if member, ok := result.fields[f.memberKey]; ok {
		return &member.deps[0].dep.Source.Span
	}
	return nil
}

func (f *pythonFlow) rawMember(v pythonValue, bindings int) bool {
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
		case "argument_to_parameter":
			bindings--
		case "field_projection", "value_reference":
		default:
			return false
		}
	}
	return bindings == 0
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

// finalEntryCall avoids changing a source still needed by a later statement.
// A further read of the same input could replace the earlier location in
// the validation inventory. A simple literal return cannot read an input.
func (f *pythonFlow) finalEntryCall(call *sitter.Node) bool {
	if f.depth != 0 || f.route.fn == nil || f.route.function != nil {
		return false
	}
	// Match the entire final executable statement from the entry body.
	// A call inside an expression list does not own that statement.
	body := pyField(f.route.fn, "body")
	if body == nil || body.NamedChildCount() == 0 {
		return false
	}
	end := body.NamedChildCount() - 1
	stmt := body.NamedChild(end)
	if stmt.Kind() == "return_statement" {
		if end == 0 || (stmt.NamedChildCount() != 0 && (stmt.NamedChildCount() != 1 || memberString(f.module, stmt.NamedChild(0)) == "")) {
			return false
		}
		stmt = body.NamedChild(end - 1)
	}
	return stmt.Kind() == "expression_statement" && stmt.ChildCount() == 1 && pySameNode(stmt.Child(0), call)
}

// The whole argument must be the source projection. A container, default
// argument or another helper could have the same sole reported dependency.
func (f *pythonFlow) directMemberInput(arg *sitter.Node, value pythonValue) bool {
	if !f.rawMember(value, 0) {
		return false
	}
	steps := value.deps[0].dep.Transfers
	if len(steps) == 0 || steps[0].Kind != "field_projection" || steps[0].Span != parse.Span(f.module.file, arg) {
		return false
	}
	switch arg.Kind() {
	case "call":
		args := pyField(arg, "arguments")
		return args != nil && args.NamedChildCount() == 1 && memberString(f.module, args.NamedChild(0)) != ""
	case "subscript":
		return arg.ChildCount() == 4 && memberString(f.module, pyField(arg, "subscript")) != ""
	}
	return false
}

// The selector belongs to a single assignment followed by a single use.
// Intervening calls or guards could attach limits to the other argument.
func (f *pythonFlow) singleMemberUse(body, assign *sitter.Node) bool {
	left := pyField(assign, "left")
	if body.NamedChildCount() != 2 || assign.NamedChildCount() != 2 || left == nil || left.Kind() != "identifier" {
		return false
	}
	stmt := body.NamedChild(1)
	if stmt.Kind() != "expression_statement" || stmt.NamedChildCount() != 1 {
		return false
	}
	call := stmt.NamedChild(0)
	if call.Kind() != "call" {
		return false
	}
	args := pyField(call, "arguments")
	if args == nil || args.NamedChildCount() != 1 {
		return false
	}
	fn := pyField(call, "function")
	object := pyField(fn, "object")
	if fn == nil || (fn.Kind() != "identifier" && (fn.Kind() != "attribute" || object == nil || object.Kind() != "identifier")) {
		return false
	}
	// Do not enter another project function with the selected value.
	if m, name := f.set.resolve(f.module, pyText(f.module, fn), 0); m != nil && m.funcs[name] != nil {
		return false
	}
	return f.memberOperand(args.NamedChild(0), pyText(f.module, left))
}

// Accept the local value, optionally converted to text and surrounded by
// plain literals. This rule is independent of the receiving operation.
func (f *pythonFlow) memberOperand(n *sitter.Node, name string) bool {
	for n != nil && n.Kind() == "binary_operator" && pyText(f.module, pyField(n, "operator")) == "+" {
		left, right := pyField(n, "left"), pyField(n, "right")
		if memberString(f.module, left) != "" {
			n = right
		} else if memberString(f.module, right) != "" {
			n = left
		} else {
			return false
		}
	}
	if n != nil && n.Kind() == "call" && pyText(f.module, pyField(n, "function")) == "str" && f.builtin("str") {
		args := pyField(n, "arguments")
		if args == nil || args.NamedChildCount() != 1 {
			return false
		}
		n = args.NamedChild(0)
	}
	return n != nil && n.Kind() == "identifier" && pyText(f.module, n) == name
}

// directMemberCalls requires direct references in the entire parsed project.
// A separate module can take the function as a value or import its namespace.
// A raw identifier comparison cannot establish identity after normalization.
func (s *pythonSet) directMemberCalls(m *pythonModule, name string) bool {
	module := strings.TrimSuffix(filepath.Base(m.file), ".py")
	if s.directNames == nil {
		s.directNames = s.directMemberNames()
	}
	return module != "__init__" && s.directNames[module] && s.directNames[name]
}

// Build the index once, and only for a possible selection. A collision
// with an unrelated use of the same name leaves the broader result.
func (s *pythonSet) directMemberNames() map[string]bool {
	names := map[string]bool{}
	if len(s.gaps) != 0 || len(s.files) != len(s.modules) {
		return names
	}
	for _, m := range s.modules {
		names[strings.TrimSuffix(filepath.Base(m.file), ".py")] = true
		for name := range m.funcs {
			names[name] = true
		}
	}
	for _, m := range s.modules {
		// A root file must be the only possible provider of its name.
		// A nested path may supply a package or use another import root.
		if strings.Contains(m.file, "/") {
			for _, part := range strings.Split(strings.TrimSuffix(m.file, ".py"), "/") {
				delete(names, part)
			}
		}
		complete := true
		pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
			switch n.Kind() {
			case "wildcard_import":
				complete = false
			case "identifier":
				id := pyText(m, n)
				if len(id) != utf8.RuneCountInString(id) {
					complete = false
				}
				if !names[id] {
					return
				}
				p := n.Parent()
				switch p.Kind() {
				case "call":
					if pySameNode(n, pyField(p, "function")) {
						return
					}
				case "function_definition":
					if pySameNode(n, pyField(p, "name")) {
						return
					}
				case "dotted_name":
					if p.NamedChildCount() == 1 && p.Parent().Kind() == "import_from_statement" {
						return
					}
				}
				delete(names, id)
			}
		})
		if !complete {
			return map[string]bool{}
		}
	}
	return names
}

// sqlMember runs only after this call qualified for a SQL text record.
// Keep every input for validation, including the original read of a field
// whose projection no longer appears on SQL. Never rewrite a shared value.
func (f *pythonFlow) sqlMember(call *sitter.Node, all pythonValue) pythonValue {
	if len(all.gaps) != 0 || len(f.gaps) != 0 || len(f.guardGaps(all)) != 0 || len(all.deps) < 2 || len(all.deps)+1 != len(f.memberInputs) {
		return all
	}
	// The call must be the statement immediately after the assignment.
	lookup := f.memberCall.Parent()
	stmt := lookup.Parent().Parent()
	if !pySameNode(stmt.NextNamedSibling(), call.Parent()) {
		return all
	}
	// A single field can stand for the full list only when every source
	// contributes the same request value. Keep distinct containers intact.
	first := all.deps[0]
	selected := -1
	for i, d := range all.deps {
		source := d.dep.Source
		if d.container != first.container || source.Text != first.dep.Source.Text || source.ModelText != first.dep.Source.ModelText {
			return all
		}
		original := f.inputs[d.container+"."+d.key]
		if len(original.deps) != 1 || original.deps[0].dep.Source.Span != d.dep.Source.Span {
			return all
		}
		if d.dep.Source.Span == *f.memberSource {
			if selected >= 0 {
				return all
			}
			selected = i
		}
	}
	if selected < 0 {
		return all
	}
	for _, v := range f.memberInputs {
		if len(v.deps) == 0 { // selector
			continue
		}
		d := v.deps[0]
		if d.dep.Source.Span != *f.memberSource {
			f.inputs[d.container+"."+d.key] = v
		}
	}
	all.deps = all.deps[selected : selected+1 : selected+1]
	return all
}
