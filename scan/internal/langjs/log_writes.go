package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// writtenBeforeLog reports a write to the name or field of a logged value (parse.LogWrites).
func (f *flow) writtenBeforeLog(d analysis.Dependency, container, key string) bool {
	var w *parse.LogWrites
	if f.facts != nil {
		w = &f.facts.logWrites
	}
	return w.Between(d, parse.LogPlace{Container: container, Key: key})
}

// noteLogWrite notes a write to a name, a field or each target of a pattern. It reports
// whether one of them held a value.
func (f *flow) noteLogWrite(target *sitter.Node) bool {
	target = unwrapTS(target)
	if target == nil || f.client != nil || f.facts == nil {
		return false
	}
	switch target.Kind() {
	case "identifier", "shorthand_property_identifier_pattern":
		return f.overwriteName(target.Utf8Text(f.module.src))
	case "member_expression", "subscript_expression":
		return f.noteLogFieldWrite(target)
	case "pair_pattern":
		return f.noteLogWrite(target.ChildByFieldName("value"))
	case "assignment_pattern", "object_assignment_pattern":
		return f.noteLogWrite(target.ChildByFieldName("left"))
	case "array_pattern", "object_pattern", "rest_pattern":
		held := false
		for i := uint(0); i < target.NamedChildCount(); i++ {
			held = f.noteLogWrite(target.NamedChild(i)) || held
		}
		return held
	}
	return false
}

// overwriteName marks the values of a name. A name that this function does not know is one of
// the function around it.
func (f *flow) overwriteName(name string) bool {
	for g := f; g != nil; g = g.around {
		if v, ok := g.env[name]; ok {
			return overwriteValues(v, nil)
		}
		if part := g.parts[name]; part != "" {
			g.facts.logWrites.Part(part, "")
			return false
		}
	}
	return false
}

func (f *flow) noteLogFieldWrite(n *sitter.Node) bool {
	src, obj := f.module.src, n.ChildByFieldName("object")
	if !f.plainPath(n) {
		return false
	}
	name := ""
	if prop := n.ChildByFieldName("property"); prop != nil {
		name = prop.Utf8Text(src)
	} else if index := n.ChildByFieldName("index"); index.Kind() == "number" {
		name = index.Utf8Text(src)
	} else {
		name, _ = stringLiteral(index, src)
	}
	w := &f.facts.logWrites
	if obj.Kind() == "identifier" && obj.Utf8Text(src) == f.request {
		if requestContainers[name] {
			w.Part(name, "")
		}
		return false
	}
	object, target := f.readQuietly(obj), value{}
	_, known := object.fields[name]
	if name != "" && (known || len(object.fields) == 0) {
		target = f.readQuietly(n)
	}
	values := logValues(target.deps)
	for obj.Kind() != "identifier" {
		obj = obj.ChildByFieldName("object")
	}
	if slices.ContainsFunc(logValues(object.deps), func(v parse.LogValue) bool { return v.At == parse.LogPlace{} }) {
		f.noteLogPath(n, obj) // the object is the whole request under another name
	}
	held := w.Field(logValues(object.deps), values, name, known)
	if len(held) == 0 {
		return false
	}
	return overwriteValues(f.env[obj.Utf8Text(src)], held)
}

// noteLogPath notes a write to a field of a request that has the name root: the path after the
// name says which one.
func (f *flow) noteLogPath(n, root *sitter.Node) {
	path := strings.TrimPrefix(n.Utf8Text(f.module.src), root.Utf8Text(f.module.src)+".")
	container, key := requestKey(analysis.Dependency{Source: analysis.Evidence{Text: path}})
	f.facts.logWrites.Part(container, key)
}

// noteLogCall takes a call whose result nothing uses as a write to the part of the request that
// it works on: such a call is there for its effect. A fixed text as the first argument names
// the field.
func (f *flow) noteLogCall(call *sitter.Node) {
	call = unwrapTS(call)
	if call == nil || call.Kind() != "call_expression" || f.client != nil || f.facts == nil {
		return
	}
	obj := call.ChildByFieldName("function").ChildByFieldName("object")
	if obj == nil || !f.plainPath(obj) {
		return
	}
	name := ""
	if args := call.ChildByFieldName("arguments"); args != nil && args.NamedChildCount() > 0 {
		name, _ = stringLiteral(args.NamedChild(0), f.module.src)
	}
	for _, v := range logValues(f.readQuietly(obj).deps) {
		if v.At.Key == "" {
			f.facts.logWrites.Part(v.At.Container, name)
		}
	}
}

// noteLogWritesIn notes the writes of a function in the body that the flow does not enter. It
// can run at any time, so a name that it writes to counts as written from then on.
func (f *flow) noteLogWritesIn(fn *sitter.Node) {
	if f.client != nil || f.facts == nil {
		return
	}
	f.noteLogWritesOf(fn, nil)
}

// noteLogWritesOf reads one function. own are the names of the functions around it up to the
// one that noteLogWritesIn got, true for a parameter.
func (f *flow) noteLogWritesOf(fn *sitter.Node, own []map[string]bool) {
	src, names := f.module.src, map[string]bool{}
	for _, name := range patternNames(fn.ChildByFieldName("parameters"), src) {
		names[name] = true
	}
	for _, name := range patternNames(fn.ChildByFieldName("parameter"), src) {
		names[name] = true
	}
	var nodes []*sitter.Node // what stands in this function and in none inside it
	var collect func(*sitter.Node)
	collect = func(n *sitter.Node) {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			c := n.NamedChild(i)
			nodes = append(nodes, c)
			if c.Kind() == "variable_declarator" {
				for _, name := range patternNames(c.ChildByFieldName("name"), src) {
					names[name] = false
				}
			}
			if !aFunction(c) {
				collect(c)
			}
		}
	}
	collect(fn)
	own = append(slices.Clip(own), names)
	for _, n := range nodes {
		if aFunction(n) {
			f.noteLogWritesOf(n, own)
		} else if target := logWriteTarget(n, src); target != nil {
			f.noteInnerLogWrite(unwrapTS(target), own)
		}
	}
}

func (f *flow) noteInnerLogWrite(target *sitter.Node, own []map[string]bool) {
	root := target
	for root != nil && root.Kind() != "identifier" {
		root = root.ChildByFieldName("object")
	}
	if root == nil {
		f.noteLogWrite(target)
		return
	}
	name := root.Utf8Text(f.module.src)
	for _, names := range slices.Backward(own) {
		if parameter, ok := names[name]; ok {
			if parameter && root != target {
				f.noteLogPath(target, root) // a call can give it the request
			}
			return
		}
	}
	f.noteLogWrite(target)
	if root == target {
		f.facts.logWrites.WriteInside(name)
	}
}

// logWriteTarget returns what an expression or a loop writes to, or nil. An addition is no such
// write: what was there stays in the value.
func logWriteTarget(n *sitter.Node, src []byte) *sitter.Node {
	switch n.Kind() {
	case "assignment_expression":
		return n.ChildByFieldName("left")
	case "augmented_assignment_expression":
		if op := n.ChildByFieldName("operator"); op == nil || op.Utf8Text(src) != "+=" {
			return n.ChildByFieldName("left")
		}
	case "update_expression":
		return n.ChildByFieldName("argument")
	case "unary_expression":
		if op := n.ChildByFieldName("operator"); op != nil && op.Utf8Text(src) == "delete" {
			return n.ChildByFieldName("argument")
		}
	case "for_in_statement":
		if n.ChildByFieldName("kind") == nil { // the loop sets a name that was there
			return n.ChildByFieldName("left")
		}
	}
	return nil
}

// afterLogWrite gives the written value its mark, when the target held a value before.
func (f *flow) afterLogWrite(n *sitter.Node, v value) {
	target := logWriteTarget(n, f.module.src)
	if target == nil {
		return
	}
	if f.noteLogWrite(target) {
		writtenWith(v)
	}
	if target.Kind() == "identifier" {
		f.writtenInside(target, v)
	}
}

// writtenInside marks a value whose name an inner function writes to.
func (f *flow) writtenInside(name *sitter.Node, v value) {
	if f.facts != nil && f.facts.logWrites.WrittenInside(name.Utf8Text(f.module.src)) {
		overwriteValues(v, nil)
	}
}

// plainPath reports a name that can hold a value of the request, or a chain of its fields.
// Reading it again enters no call.
func (f *flow) plainPath(n *sitter.Node) bool {
	for n != nil && (n.Kind() == "member_expression" || n.Kind() == "subscript_expression") {
		if n.Kind() == "subscript_expression" {
			switch index := n.ChildByFieldName("index"); {
			case index == nil:
				return false
			case index.Kind() != "identifier" && index.Kind() != "string" && index.Kind() != "number":
				return false
			}
		}
		n = n.ChildByFieldName("object")
	}
	if n == nil || n.Kind() != "identifier" {
		return false
	}
	name := n.Utf8Text(f.module.src)
	_, local := f.env[name]
	return local || name == f.request || f.parts[name] != ""
}

// readQuietly reads a plain path once more and records nothing.
func (f *flow) readQuietly(n *sitter.Node) value {
	probe := *f
	probe.pollutionRead, probe.work = true, 0
	probe.facts, probe.helpers, probe.conditions, probe.outside = nil, nil, nil, nil
	probe.context, probe.gaps, probe.uses, probe.returns, probe.heapWrites = nil, nil, nil, nil, nil
	return probe.eval(n)
}

func logValues(deps []analysis.Dependency) []parse.LogValue {
	var out []parse.LogValue
	for _, d := range deps {
		if d.Source.Kind != "input_source" {
			continue
		}
		container, key := requestKey(d)
		if v := (parse.LogValue{At: parse.LogPlace{Container: container, Key: key}, Source: d.Source.Span}); !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// overwriteValues marks the values of v and of its fields, or only those of the given sources.
func overwriteValues(v value, only []analysis.Span) bool {
	held := false
	eachLogValue(v, parse.SeenParts{}, func(d *analysis.Dependency) {
		if only == nil || slices.Contains(only, d.Source.Span) {
			parse.OverwriteValue(d)
			held = true
		}
	})
	return held
}

func writtenWith(v value) { eachLogValue(v, parse.SeenParts{}, parse.OverwriteWith) }

func eachLogValue(v value, seen parse.SeenParts, do func(*analysis.Dependency)) {
	for i := range v.deps {
		do(&v.deps[i])
	}
	if len(v.fields) > 0 && seen.First(v.fields) {
		for _, field := range v.fields {
			eachLogValue(field, seen, do)
		}
	}
}
