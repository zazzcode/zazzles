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

// logObject are the values of an object that the code writes to: also the request itself.
func (f *pythonFlow) logObject(v pythonValue) []parse.LogValue {
	out := f.logValues(v.deps)
	if v.binding == "flask_request" {
		out = append(out, parse.LogValue{})
	}
	return out
}

// noteLogWrite notes a write. It reports whether its target held a value.
func (f *pythonFlow) noteLogWrite(w parse.LogWrite, inside bool) bool {
	n := pyUnwrap(w.Target)
	if n == nil || f.logWrites == nil {
		return false
	}
	switch {
	case w.Called:
		return pyPlainPath(n) && f.noteLogField(n, nil, w.Name)
	case n.Kind() == "attribute" || n.Kind() == "subscript":
		obj, name := f.logField(n)
		if !pyPlainPath(obj) {
			f.noteLogWriteInto(obj)
			return false
		}
		return f.noteLogField(obj, n, name)
	}
	name := pyText(f.module, n)
	if inside {
		f.logWrites.WriteInside(name)
	}
	return pyOverwrite(f.env[name], nil)
}

// logField returns the object that a target is a field of, and the field. A key that is no fixed
// text can name any field, so nothing after it says more, and the field is "".
func (f *pythonFlow) logField(n *sitter.Node) (obj *sitter.Node, name string) {
	for at := n; at != nil && (at.Kind() == "attribute" || at.Kind() == "subscript"); at = pyPathObject(at) {
		if key := pyLogKey(f.module, at); at.Id() == n.Id() || key == "" {
			obj, name = pyPathObject(at), key
		}
	}
	return obj, name
}

// pyLogKey is the fixed text that names a field, or "".
func pyLogKey(m *pythonModule, n *sitter.Node) string {
	if attribute := n.ChildByFieldName("attribute"); attribute != nil {
		return pyText(m, attribute)
	}
	index := n.ChildByFieldName("subscript")
	if index != nil && index.Kind() == "integer" {
		return pyText(m, index)
	}
	key, _ := pyLiteral(m, index)
	return key
}

// noteLogField notes a write to a field of the object that a plain path names. at is the
// target, or nil for a call on the object.
func (f *pythonFlow) noteLogField(obj, at *sitter.Node, name string) bool {
	object := f.readQuietly(obj)
	target, known := object.fields[name]
	if at != nil && name != "" && (known || len(object.fields) == 0) {
		target = f.readQuietly(at) // the reader knows which part of the request an attribute is
	}
	if name == "" {
		known = len(object.fields) > 0
	}
	held := f.logWrites.Note(at == nil, f.logObject(object), f.logValues(target.deps), name, known)
	if len(held) == 0 {
		return false
	}
	name, _ = pyLogSyntax{f}.Path(obj)
	// What is behind a longer path, such as request.json["items"], is not all that the name holds.
	if obj.Kind() != "identifier" && len(f.env[name].fields) == 0 && f.logWrites.Places(held) {
		return false
	}
	return pyOverwrite(f.env[name], held)
}

// noteLogWriteInto takes a write to a field of an expression, such as (request.headers or {})[k],
// as one to any field of each object that stands in it. The request itself does not count there:
// what get_user(request) returns is rarely a part of it.
func (f *pythonFlow) noteLogWriteInto(n *sitter.Node) {
	switch n = pyUnwrap(n); {
	case n == nil || n.Kind() == "lambda":
	case pyPlainPath(n):
		f.noteLogField(n, nil, "")
	case n.Kind() == "attribute" || n.Kind() == "subscript":
		obj, _ := f.logField(n)
		f.noteLogWriteInto(obj)
	default:
		for i := uint(0); i < n.NamedChildCount(); i++ {
			f.noteLogWriteInto(n.NamedChild(i))
		}
	}
}

// noteLogWritesUntil notes the writes up to this place that the walk did not meet.
func (f *pythonFlow) noteLogWritesUntil(at uint) {
	if f.logWrites == nil {
		return
	}
	for _, w := range f.logWriteList.Passed(f.module.file, at, f.logWrites) {
		f.noteLogWrite(w.LogWrite, w.Inside)
	}
}

// openLogWrites lists the writes in the body of a function before it is read.
func (f *pythonFlow) openLogWrites(body *sitter.Node) {
	if f.logWriteList = nil; f.logWrites != nil {
		f.logWriteList = parse.CollectLogWrites(f.module.file, body, pyLogSyntax{f})
	}
}

// noteLogWritesOf notes the writes of a function of the project that the flow does not enter. It
// gets the request or a part of it under these names.
func (f *pythonFlow) noteLogWritesOf(callable *pythonBoundCallable, values []pythonValue, call *sitter.Node) {
	if f.logWrites == nil {
		return
	}
	h := f.clone()
	h.module, h.env = callable.module, map[string]pythonValue{}
	leads, params := false, pyParameterNames(callable.module, callable.fn.ChildByFieldName("parameters"))
	for i, name := range params {
		v := pythonValue{}
		if i < len(values) {
			v = values[i]
		} else if keyword := pyKeywordIn(f.module, call, name); keyword != nil && pyPlainPath(keyword) {
			v = f.readQuietly(keyword)
		}
		h.env[name] = pyTransfer(v, f.module.evidence("call_argument_dependency", call))
		leads = leads || len(v.fields) > 0 || slices.ContainsFunc(f.logObject(v), func(v parse.LogValue) bool { return v.At.Key == "" })
	}
	if !leads {
		return
	}
	for _, w := range f.logWrites.Unread(parse.Span(callable.module.file, callable.fn), func() *parse.LogWriteList {
		return parse.CollectLogWrites(callable.module.file, callable.fn.ChildByFieldName("body"), pyLogSyntax{h})
	}) {
		h.noteLogWrite(w.LogWrite, w.Inside)
	}
}

// afterLogWrite gives the written value its mark, when a target held a value before.
func (f *pythonFlow) afterLogWrite(n *sitter.Node, v pythonValue) {
	if f.logWrites == nil {
		return
	}
	f.logWriteList.Met(n)
	for _, w := range (pyLogSyntax{f}).Writes(n) {
		if f.noteLogWrite(w, false) {
			pyWrittenWith(v)
		}
		if w.Target.Kind() == "identifier" && f.logWrites.WrittenInside(pyText(f.module, w.Target)) {
			pyOverwrite(v, nil)
		}
	}
}

// pyLogSyntax reads Python for parse.CollectLogWrites.
type pyLogSyntax struct{ f *pythonFlow }

func (s pyLogSyntax) Part(field string) string { return pyLogContainer(pythonDep{container: field}) }

func (s pyLogSyntax) Outer(name string) (parse.LogPlace, bool) {
	v, ok := s.f.env[name]
	if !ok && s.f.qualified(name) == "flask.request" {
		return parse.LogPlace{}, true
	}
	for _, v := range s.f.logObject(v) {
		if v.At.Key == "" {
			return v.At, true
		}
	}
	return parse.LogPlace{}, false
}

func (s pyLogSyntax) Path(n *sitter.Node) (root string, keys []string) {
	for n = pyUnwrap(n); n != nil && (n.Kind() == "attribute" || n.Kind() == "subscript"); n = pyPathObject(n) {
		keys = append(keys, pyLogKey(s.f.module, n))
	}
	slices.Reverse(keys)
	if n == nil || n.Kind() != "identifier" {
		return "", nil
	}
	return pyText(s.f.module, n), keys
}

func (s pyLogSyntax) Runs(n *sitter.Node) (before, last *sitter.Node) {
	if n.Kind() == "for_statement" {
		return n.ChildByFieldName("body"), nil
	}
	return nil, nil
}

// Writes leaves out an addition: what was there stays in the value.
func (s pyLogSyntax) Writes(n *sitter.Node) []parse.LogWrite {
	m := s.f.module
	switch n.Kind() {
	case "assignment":
		if !declaresOnly(n) {
			return pyLogTargets(n.ChildByFieldName("left"))
		}
	case "augmented_assignment":
		if pyText(m, n.ChildByFieldName("operator")) != "+=" {
			return pyLogTargets(n.ChildByFieldName("left"))
		}
	case "named_expression":
		return pyLogTargets(n.ChildByFieldName("name"))
	case "delete_statement":
		return pyLogTargets(n.NamedChild(0))
	case "for_statement":
		return pyLogTargets(n.ChildByFieldName("left"))
	case "as_pattern_target": // with and except
		return pyLogTargets(n)
	case "case_pattern": // case name:
		if name := n.NamedChild(0); name != nil && name.Kind() == "dotted_name" && name.NamedChildCount() == 1 {
			return pyLogTargets(name.NamedChild(0))
		}
	case "class_definition":
		return pyLogTargets(n.ChildByFieldName("name"))
	case "aliased_import":
		return pyLogTargets(n.ChildByFieldName("alias"))
	case "expression_statement":
		call := pyUnwrap(n.NamedChild(0))
		if call == nil || call.Kind() != "call" {
			return nil
		}
		fn := call.ChildByFieldName("function")
		if fn == nil || fn.Kind() != "attribute" {
			return nil
		}
		w := parse.LogWrite{Target: pyPathObject(fn), Called: true}
		if args := pyArgs(call); len(args) > 0 {
			w.Name, _ = pyLiteral(m, args[0])
		}
		return []parse.LogWrite{w}
	}
	return nil
}

// pyLogTargets are the names and fields that a target or an unpacking sets.
func pyLogTargets(n *sitter.Node) (out []parse.LogWrite) {
	if n == nil {
		return nil
	}
	switch n.Kind() {
	case "identifier", "attribute", "subscript":
		return []parse.LogWrite{{Target: n}}
	case "pattern_list", "tuple_pattern", "list_pattern", "list_splat_pattern", "tuple", "list", "list_splat", "expression_list", "parenthesized_expression", "as_pattern_target":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			out = append(out, pyLogTargets(n.NamedChild(i))...)
		}
	}
	return out
}

func (s pyLogSyntax) Leads(n *sitter.Node) []parse.LogLead {
	if left := n.ChildByFieldName("left"); n.Kind() == "assignment" && left != nil && left.Kind() == "identifier" && !declaresOnly(n) {
		return []parse.LogLead{{Name: pyText(s.f.module, left), From: n.ChildByFieldName("right")}}
	}
	return nil
}

// Scope gives a function, a class and a comprehension their own names. A name that a function
// declares nonlocal is one of the function around it.
func (s pyLogSyntax) Scope(n *sitter.Node) (own map[string]*parse.LogName, function, skip bool) {
	m := s.f.module
	function = n.Kind() == "function_definition" || n.Kind() == "lambda"
	if !function && n.Kind() != "class_definition" && !comprehensions[n.Kind()] {
		return nil, false, false
	}
	own = map[string]*parse.LogName{}
	outer := map[string]bool{}
	var bound func(*sitter.Node)
	bound = func(n *sitter.Node) {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			child := n.NamedChild(i)
			switch child.Kind() {
			case "nonlocal_statement":
				for j := uint(0); j < child.NamedChildCount(); j++ {
					outer[pyText(m, child.NamedChild(j))] = true
				}
			case "function_definition", "lambda":
				continue
			case "class_definition":
				own[pyText(m, child.ChildByFieldName("name"))] = &parse.LogName{}
				continue
			}
			for _, w := range s.Writes(child) {
				if w.Target.Kind() == "identifier" && !w.Called {
					own[pyText(m, w.Target)] = &parse.LogName{}
				}
			}
			bound(child)
		}
	}
	if comprehensions[n.Kind()] { // k := v in it sets a name of the function
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Kind() == "for_in_clause" {
				for _, w := range pyLogTargets(c.ChildByFieldName("left")) {
					own[pyText(m, w.Target)] = &parse.LogName{}
				}
			}
		}
		return own, false, false
	}
	if function {
		for _, name := range pyParameterNames(m, n.ChildByFieldName("parameters")) {
			own[name] = &parse.LogName{At: &parse.LogPlace{}, Parameter: true}
		}
	}
	bound(n)
	for name := range outer {
		delete(own, name)
	}
	return own, function, false
}

// pyPathObject is the object of an attribute or a subscript.
func pyPathObject(n *sitter.Node) *sitter.Node {
	if n.Kind() == "attribute" {
		return pyUnwrap(n.ChildByFieldName("object"))
	}
	return pyUnwrap(n.ChildByFieldName("value"))
}

func pyUnwrap(n *sitter.Node) *sitter.Node {
	for n != nil && n.Kind() == "parenthesized_expression" && n.NamedChildCount() == 1 {
		n = n.NamedChild(0)
	}
	return n
}

// pyPlainPath reports a name or a chain of attributes and keys. Reading it again enters no call:
// logField left out each key that the code computes.
func pyPlainPath(n *sitter.Node) bool {
	for n != nil && (n.Kind() == "attribute" || n.Kind() == "subscript") {
		n = pyPathObject(n)
	}
	return n != nil && n.Kind() == "identifier"
}

// readQuietly reads a plain path once more and records nothing.
func (f *pythonFlow) readQuietly(n *sitter.Node) pythonValue {
	quiet := *f
	quiet.report, quiet.inputs, quiet.read, quiet.entryGaps = &analysis.AnalysisReport{}, nil, nil, nil
	quiet.gaps, quiet.context, quiet.holds, quiet.logWriteList = nil, nil, nil, nil
	quiet.invocation = analysis.InvocationContext{}
	return quiet.evalNative(n)
}

// pyOverwrite marks the values of v and of its fields, or only those of the given sources.
func pyOverwrite(v pythonValue, only []parse.LogValue) bool {
	held := false
	pyEachLogValue(v, parse.SeenParts{}, func(d *analysis.Dependency) {
		if only == nil || slices.ContainsFunc(only, func(v parse.LogValue) bool { return v.Source == d.Source.Span }) {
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
