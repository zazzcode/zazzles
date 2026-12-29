package langpy

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// logPlace is the part of the request and the field that a logged value comes from. A whole
// part has no key: it holds every field of it.
func (f *pythonFlow) logPlace(d pythonDep) parse.LogPlace {
	at := parse.LogPlace{Container: pyLogContainer(d), Key: d.key}
	if pyWholePart(d) != "" {
		at.Key = ""
	}
	return at
}

func (f *pythonFlow) logValues(deps []pythonDep) []parse.LogValue {
	var out []parse.LogValue
	for _, d := range deps {
		v := parse.LogValue{At: f.logPlace(d), Source: d.dep.Source.Span}
		if d.container == generalContainer && !slices.ContainsFunc(d.dep.Transfers, func(e analysis.Evidence) bool { return e.Kind == "field_projection" }) {
			v.At = parse.LogPlace{} // a parameter as a whole; its key is only its name
		}
		if d.dep.Source.Kind == "input_source" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// noteLogWrite notes a write to a name, a field or each target of an unpacking (parse.LogWrites).
// It reports whether one of them held a value.
func (f *pythonFlow) noteLogWrite(target *sitter.Node) bool {
	if target == nil || f.logWrites == nil {
		return false
	}
	switch target.Kind() {
	case "identifier":
		return pyOverwrite(f.env[pyText(f.module, target)], nil)
	case "attribute", "subscript":
		return f.noteLogFieldWrite(target)
	case "pattern_list", "tuple_pattern", "list_pattern", "list_splat_pattern", "tuple", "list", "expression_list", "parenthesized_expression", "as_pattern_target":
		held := false
		for i := uint(0); i < target.NamedChildCount(); i++ {
			held = f.noteLogWrite(target.NamedChild(i)) || held
		}
		return held
	}
	return false
}

func (f *pythonFlow) noteLogFieldWrite(n *sitter.Node) bool {
	if !pyPlainPath(n) {
		return false
	}
	m, obj, name := f.module, pyPathObject(n), ""
	if attribute := n.ChildByFieldName("attribute"); attribute != nil {
		name = pyText(m, attribute)
	} else if index := n.ChildByFieldName("subscript"); index.Kind() == "integer" {
		name = pyText(m, index)
	} else {
		name, _ = pyLiteral(m, index)
	}
	object, target := f.readQuietly(obj), pythonValue{}
	_, known := object.fields[name]
	if name != "" && (known || len(object.fields) == 0) {
		target = f.readQuietly(n)
	}
	held := f.logWrites.Field(f.logValues(object.deps), f.logValues(target.deps), name, known)
	if len(held) == 0 {
		return false
	}
	for obj.Kind() != "identifier" {
		obj = pyPathObject(obj)
	}
	return pyOverwrite(f.env[pyText(m, obj)], held)
}

// noteLogCall takes a call whose result nothing uses as a write to the part of the request that
// it works on: such a call is there for its effect. A fixed text as the first argument names
// the field.
func (f *pythonFlow) noteLogCall(call *sitter.Node) {
	if call == nil || call.Kind() != "call" || f.logWrites == nil {
		return
	}
	fn := call.ChildByFieldName("function")
	if fn.Kind() != "attribute" || !pyPlainPath(fn) {
		return
	}
	name := ""
	if args := pyArgs(call); len(args) > 0 {
		name, _ = pyLiteral(f.module, args[0])
	}
	for _, v := range f.logValues(f.readQuietly(pyPathObject(fn)).deps) {
		if v.At.Key == "" {
			f.logWrites.Part(v.At.Container, name)
		}
	}
}

// noteLogWritesIn notes the writes of a function in the body: it can run at any time. A name of
// the function around it is written only where the inner one declares it nonlocal.
func (f *pythonFlow) noteLogWritesIn(fn *sitter.Node) {
	if f.logWrites == nil {
		return
	}
	var visit func(*sitter.Node)
	visit = func(n *sitter.Node) {
		if n.Kind() == "nonlocal_statement" {
			for i := uint(0); i < n.NamedChildCount(); i++ {
				f.noteLogWrite(n.NamedChild(i))
				f.logWrites.WriteInside(pyText(f.module, n.NamedChild(i)))
			}
		}
		if t := pyLogWriteTarget(f.module, n); t != nil && (t.Kind() == "attribute" || t.Kind() == "subscript") {
			f.noteLogWrite(t)
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			visit(n.NamedChild(i))
		}
	}
	visit(fn)
}

// pyLogWriteTarget returns what a statement or expression writes to, or nil. An addition is no
// such write: what was there stays in the value.
func pyLogWriteTarget(m *pythonModule, n *sitter.Node) *sitter.Node {
	switch n.Kind() {
	case "assignment":
		if !declaresOnly(n) {
			return n.ChildByFieldName("left")
		}
	case "augmented_assignment":
		if pyText(m, n.ChildByFieldName("operator")) != "+=" {
			return n.ChildByFieldName("left")
		}
	case "named_expression":
		return n.ChildByFieldName("name")
	case "delete_statement":
		return n.NamedChild(0)
	case "for_statement":
		return n.ChildByFieldName("left")
	}
	return nil
}

// afterLogWrite gives the written value its mark, when the target held a value before.
func (f *pythonFlow) afterLogWrite(n *sitter.Node, v pythonValue) {
	target := pyLogWriteTarget(f.module, n)
	if f.noteLogWrite(target) {
		pyWrittenWith(v)
	}
	if target != nil && target.Kind() == "identifier" && f.logWrites.WrittenInside(pyText(f.module, target)) {
		pyOverwrite(v, nil)
	}
}

// pyPathObject is the object of an attribute or a subscript.
func pyPathObject(n *sitter.Node) *sitter.Node {
	if n.Kind() == "attribute" {
		return n.ChildByFieldName("object")
	}
	return n.ChildByFieldName("value")
}

// pyPlainPath reports a name or a chain of attributes and keys. Reading it again enters no call.
func pyPlainPath(n *sitter.Node) bool {
	for n != nil && (n.Kind() == "attribute" || n.Kind() == "subscript") {
		if n.Kind() == "subscript" {
			switch index := n.ChildByFieldName("subscript"); {
			case index == nil || n.NamedChildCount() != 2:
				return false
			case index.Kind() != "identifier" && index.Kind() != "string" && index.Kind() != "integer":
				return false
			}
		}
		n = pyPathObject(n)
	}
	return n != nil && n.Kind() == "identifier"
}

// readQuietly reads a plain path once more and records nothing.
func (f *pythonFlow) readQuietly(n *sitter.Node) pythonValue {
	quiet := *f
	quiet.report, quiet.inputs, quiet.read, quiet.entryGaps = &analysis.AnalysisReport{}, nil, nil, nil
	quiet.gaps, quiet.context, quiet.holds = nil, nil, nil
	quiet.invocation = analysis.InvocationContext{}
	return quiet.evalNative(n)
}

// pyOverwrite marks the values of v and of its fields, or only those of the given sources.
func pyOverwrite(v pythonValue, only []analysis.Span) bool {
	held := false
	pyEachLogValue(v, parse.SeenParts{}, func(d *analysis.Dependency) {
		if only == nil || slices.Contains(only, d.Source.Span) {
			parse.OverwriteValue(d)
			held = true
		}
	})
	return held
}

func pyWrittenWith(v pythonValue) { pyEachLogValue(v, parse.SeenParts{}, parse.OverwriteWith) }

func pyEachLogValue(v pythonValue, seen parse.SeenParts, do func(*analysis.Dependency)) {
	for i := range v.deps {
		do(&v.deps[i].dep)
	}
	if len(v.fields) > 0 && seen.First(v.fields) {
		for _, field := range v.fields {
			pyEachLogValue(field, seen, do)
		}
	}
}
