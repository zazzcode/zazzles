package langphp

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func phpLogPlace(d phpDep) parse.LogPlace {
	container, key := phpLogOrigin(d)
	return parse.LogPlace{Container: container, Key: key}
}

// phpLogValues are the parts of the request and the fields that a value comes from. A bag of a
// Symfony request is a part without a value of its own, and $_SERVER also holds the headers.
func phpLogValues(v phpValue) []parse.LogValue {
	deps := v.deps
	if v.binding == "symfony_bag" {
		deps = phpWholePart(v.driver).deps
	}
	var out []parse.LogValue
	for _, d := range deps {
		v := parse.LogValue{At: phpLogPlace(d), Source: d.dep.Source.Span}
		if d.dep.Source.Kind != "input_source" || slices.Contains(out, v) {
			continue
		}
		if out = append(out, v); v.At == (parse.LogPlace{Container: "server"}) {
			v.At.Container = "headers"
			out = append(out, v)
		}
	}
	return out
}

// phpWholePart is a value that stands for a whole part of the request.
func phpWholePart(container string) phpValue {
	return phpValue{deps: []phpDep{{dep: analysis.Dependency{Source: analysis.Evidence{Kind: "input_source"}}, container: container}}}
}

// noteLogWrite notes a write to a name, a field or each target of a list (parse.LogWrites). It
// reports whether one of them held a value.
func (f *phpFlow) noteLogWrite(target *sitter.Node) bool {
	if target == nil || f.logWrites == nil {
		return false
	}
	switch target.Kind() {
	case "variable_name":
		name := phpVarName(f.module, target)
		if v, ok := f.env[name]; ok {
			return phpOverwrite(v, nil)
		}
		if container, _, ok := superscriptOrigin(name); ok { // $_SERVER = []
			for _, v := range phpLogValues(phpWholePart(container)) {
				f.logWrites.Part(v.At.Container, "")
			}
		}
	case "subscript_expression", "member_access_expression":
		return f.noteLogFieldWrite(target)
	case "list_literal", "array_creation_expression", "array_element_initializer", "by_ref", "pair":
		held := false
		for i := uint(0); i < target.NamedChildCount(); i++ {
			held = f.noteLogWrite(target.NamedChild(i)) || held
		}
		return held
	}
	return false
}

func (f *phpFlow) noteLogFieldWrite(n *sitter.Node) bool {
	if !phpFieldPath(n) {
		return false
	}
	m := f.module
	obj, index := phpPathParts(n)
	name := ""
	if index != nil {
		switch index.Kind() {
		case "name", "integer":
			name = phpText(m, index)
		default:
			name, _ = phpStringLiteral(m, index)
		}
	}
	object, target := f.readQuietly(obj), phpValue{}
	_, known := object.fields[name]
	if !known {
		_, known = object.props[name]
	}
	if name != "" && (known || len(object.fields)+len(object.props) == 0) {
		target = f.readQuietly(n)
	}
	held := f.logWrites.Field(phpLogValues(object), phpLogValues(target), name, known)
	if len(held) == 0 {
		return false
	}
	for obj.Kind() != "variable_name" {
		obj, _ = phpPathParts(obj)
	}
	return phpOverwrite(f.env[phpVarName(m, obj)], held)
}

// noteLogCall takes a call whose result nothing uses as a write to the part of the request that
// it works on: such a call is there for its effect. A fixed text as the first argument names
// the field.
func (f *phpFlow) noteLogCall(call *sitter.Node) {
	if call == nil || call.Kind() != "member_call_expression" || f.logWrites == nil {
		return
	}
	obj := phpField(call, "object")
	if obj == nil || !phpFieldPath(obj) {
		return
	}
	name := ""
	if args := phpArgs(call); len(args) > 0 {
		name, _ = phpStringLiteral(f.module, args[0])
	}
	for _, v := range phpLogValues(f.readQuietly(obj)) {
		if v.At.Key == "" {
			f.logWrites.Part(v.At.Container, name)
		}
	}
}

// afterLogWrite notes the write of an assignment and gives the new value its mark. An addition
// is no such write: what was there stays in the value.
func (f *phpFlow) afterLogWrite(n, left *sitter.Node, v phpValue) {
	switch n.Kind() {
	case "augmented_assignment_expression":
		if op := phpOperator(f.module, n); op == ".=" || op == "+=" {
			return
		}
	case "reference_assignment_expression":
		// From here on the code can write to the value through another name.
		if f.noteLogWrite(phpField(n, "right")) {
			phpWrittenWith(v)
		}
	}
	if f.noteLogWrite(left) {
		phpWrittenWith(v)
	}
}

// noteLogReferences notes a call that gives a name to a function of the project by reference.
func (f *phpFlow) noteLogReferences(call, fn *sitter.Node) {
	args := phpArgs(call)
	for i, p := range phpParameters(fn) {
		if i < len(args) && firstChildOfKind(p, "reference_modifier") != nil {
			f.noteLogWrite(args[i])
		}
	}
}

// phpPathParts are the object of a field or an element, and what names it.
func phpPathParts(n *sitter.Node) (obj, name *sitter.Node) {
	if n.Kind() == "subscript_expression" {
		return phpSubscriptParts(n)
	}
	return phpField(n, "object"), phpField(n, "name")
}

// phpFieldPath reports a variable or a chain of fields and elements. Reading it again enters no
// call.
func phpFieldPath(n *sitter.Node) bool {
	for n != nil && (n.Kind() == "subscript_expression" || n.Kind() == "member_access_expression") {
		obj, name := phpPathParts(n)
		if name != nil && name.NamedChildCount() > 0 && name.Kind() != "variable_name" && name.Kind() != "string" && name.Kind() != "encapsed_string" {
			return false
		}
		n = obj
	}
	return n != nil && n.Kind() == "variable_name"
}

// readQuietly reads a plain path once more and records nothing.
func (f *phpFlow) readQuietly(n *sitter.Node) phpValue {
	if name := phpVarName(f.module, n); name != "" {
		if _, set := f.env[name]; !set {
			if container, _, ok := superscriptOrigin(name); ok {
				return phpWholePart(container)
			}
		}
	}
	quiet := *f
	quiet.report, quiet.invocation = &analysis.AnalysisReport{}, analysis.InvocationContext{}
	quiet.gaps, quiet.context, quiet.dirty = nil, nil, nil
	return quiet.eval(n)
}

// phpOverwrite marks the values of v and of its parts, or only those of the given sources.
func phpOverwrite(v phpValue, only []analysis.Span) bool {
	held := false
	phpEachLogValue(v, parse.SeenParts{}, func(d *analysis.Dependency) {
		if only == nil || slices.Contains(only, d.Source.Span) {
			parse.OverwriteValue(d)
			held = true
		}
	})
	return held
}

func phpWrittenWith(v phpValue) { phpEachLogValue(v, parse.SeenParts{}, parse.OverwriteWith) }

func phpEachLogValue(v phpValue, seen parse.SeenParts, do func(*analysis.Dependency)) {
	for i := range v.deps {
		do(&v.deps[i].dep)
	}
	for _, parts := range []map[string]phpValue{v.fields, v.props} {
		if len(parts) > 0 && seen.First(parts) {
			for _, part := range parts {
				phpEachLogValue(part, seen, do)
			}
		}
	}
}

// phpHeldApart is the value for another name, without a step of its own.
func phpHeldApart(v phpValue) phpValue {
	v.deps = slices.Clone(v.deps)
	for i := range v.deps {
		parse.HoldValue(&v.deps[i].dep)
	}
	return v
}
