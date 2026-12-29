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
	switch v.binding {
	case "symfony_request":
		return []parse.LogValue{{}}
	case "symfony_bag":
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

// noteLogWrite notes a write. It reports whether its target held a value.
func (f *phpFlow) noteLogWrite(w parse.LogWrite, inside bool) bool {
	n := phpUnwrap(w.Target)
	if n == nil || f.logWrites == nil {
		return false
	}
	switch {
	case w.Called:
		return phpPathOfNames(n) && f.noteLogField(n, nil, w.Name)
	case phpIsPath(n):
		obj, name := f.logField(n)
		if !phpPathOfNames(obj) {
			f.noteLogWriteInto(obj)
			return false
		}
		return f.noteLogField(obj, n, name)
	}
	name := phpVarName(f.module, n)
	if inside {
		f.logWrites.WriteInside(name)
	}
	if v, ok := f.env[name]; ok {
		return phpOverwrite(v, nil)
	}
	if container, _, ok := superscriptOrigin(name); ok { // $_SERVER = []
		f.logWrites.Field(phpLogValues(phpWholePart(container)), nil, "", false)
	}
	return false
}

// logField returns the object that a target is a field of, and the field. A key that is no fixed
// text can name any field, so nothing after it says more, and the field is "".
func (f *phpFlow) logField(n *sitter.Node) (obj *sitter.Node, name string) {
	for at := n; at != nil && phpIsPath(at); at = phpPathObject(at) {
		if key := phpLogKey(f.module, at); at.Id() == n.Id() || key == "" {
			obj, name = phpPathObject(at), key
		}
	}
	return obj, name
}

// phpLogKey is the fixed text that names a field or an element, or "".
func phpLogKey(m *phpModule, n *sitter.Node) string {
	name := phpField(n, "name")
	if n.Kind() == "subscript_expression" {
		_, name = phpSubscriptParts(n)
	}
	switch {
	case name == nil:
		return ""
	case name.Kind() == "integer" || name.Kind() == "name" && n.Kind() != "subscript_expression":
		return phpText(m, name)
	}
	key, _ := phpStringLiteral(m, name)
	return key
}

// noteLogField notes a write to a field of the object that a plain path names. at is the
// target, or nil for a call on the object.
func (f *phpFlow) noteLogField(obj, at *sitter.Node, name string) bool {
	object := f.readQuietly(obj)
	target, known := object.fields[name]
	if !known {
		target, known = object.props[name]
	}
	parts := len(object.fields) + len(object.props)
	if at != nil && name != "" && (known || parts == 0) {
		target = f.readQuietly(at) // the reader knows which part of the request an element is
	}
	if name == "" {
		known = parts > 0 && at != nil // a method of an object is not one of the values in it
	}
	held := f.logWrites.Note(at == nil, phpLogValues(object), phpLogValues(target), name, known)
	if len(held) == 0 {
		return false
	}
	name, _ = phpLogSyntax{f}.Path(obj)
	root := f.env[name]
	// What is behind a longer path, such as $data['items'], is not all that the name holds.
	if obj.Kind() != "variable_name" && len(root.fields)+len(root.props) == 0 && f.logWrites.Places(held) {
		return false
	}
	return phpOverwrite(root, held)
}

// noteLogWriteInto takes a write to a field of an expression, such as ($a ?? $b)['x'], as one to
// any field of each object that stands in it. The request itself does not count there: what
// user($request) returns is rarely a part of it.
func (f *phpFlow) noteLogWriteInto(n *sitter.Node) {
	switch n = phpUnwrap(n); {
	case n == nil || phpIsClosure(n):
	case phpPathOfNames(n):
		f.noteLogField(n, nil, "")
	case phpIsPath(n):
		obj, _ := f.logField(n)
		f.noteLogWriteInto(obj)
	default:
		for i := uint(0); i < n.NamedChildCount(); i++ {
			f.noteLogWriteInto(n.NamedChild(i))
		}
	}
}

// noteLogWritesUntil notes the writes up to this place that the walk did not meet.
func (f *phpFlow) noteLogWritesUntil(at uint) {
	if f.logWrites == nil {
		return
	}
	for _, w := range f.logWriteList.Passed(f.module.file, at, f.logWrites) {
		f.noteLogWrite(w.LogWrite, w.Inside)
	}
}

// openLogWrites lists the writes in the body of a function or a page before it is read.
func (f *phpFlow) openLogWrites(body *sitter.Node) {
	if f.logWriteList = nil; f.logWrites != nil {
		f.logWriteList = parse.CollectLogWrites(f.module.file, body, phpLogSyntax{f})
	}
}

// noteLogWritesOf notes the writes of a function of the project that the flow does not enter.
func (f *phpFlow) noteLogWritesOf(callable *phpBoundCallable, values []phpValue) {
	if f.logWrites == nil {
		return
	}
	h := f.clone()
	h.module, h.env, h.globals = callable.module, map[string]phpValue{}, map[string]phpValue{}
	for i, p := range phpParameters(callable.fn) {
		if i < len(values) {
			h.env[phpVarName(h.module, phpField(p, "name"))] = phpHeldApart(values[i])
		}
	}
	if callable.object != nil {
		h.env["this"] = *callable.object
	}
	// Without an argument too, the function can write to $_SERVER.
	for _, w := range f.logWrites.Unread(parse.Span(h.module.file, callable.fn), func() *parse.LogWriteList {
		return parse.CollectLogWrites(h.module.file, phpField(callable.fn, "body"), phpLogSyntax{h})
	}) {
		h.noteLogWrite(w.LogWrite, w.Inside)
	}
}

// afterLogWrite notes the write of an assignment and gives the new value its mark.
func (f *phpFlow) afterLogWrite(n *sitter.Node, v phpValue) {
	if f.logWrites == nil {
		return
	}
	f.logWriteList.Met(n)
	for _, w := range (phpLogSyntax{f}).Writes(n) {
		if f.noteLogWrite(w, false) {
			phpWrittenWith(v)
		}
		if f.logWrites.WrittenInside(phpVarName(f.module, w.Target)) {
			phpOverwrite(v, nil)
		}
	}
}

// noteLogReferences notes a call that gives a name to a function of the project by reference.
func (f *phpFlow) noteLogReferences(call, fn *sitter.Node) {
	args := phpArgs(call)
	for i, p := range phpParameters(fn) {
		if i < len(args) && firstChildOfKind(p, "reference_modifier") != nil {
			for _, w := range phpLogTargets(args[i]) {
				f.noteLogWrite(w, false)
			}
		}
	}
}

// phpLogSyntax reads PHP for parse.CollectLogWrites.
type phpLogSyntax struct{ f *phpFlow }

func (s phpLogSyntax) Part(field string) string {
	return phpLogPlace(phpDep{container: field}).Container
}

func (s phpLogSyntax) Outer(name string) (parse.LogPlace, bool) {
	for _, v := range phpLogValues(s.f.env[name]) {
		if v.At.Key == "" {
			return v.At, true
		}
	}
	return parse.LogPlace{}, false
}

func (s phpLogSyntax) Path(n *sitter.Node) (root string, keys []string) {
	for n = phpUnwrap(n); n != nil && phpIsPath(n); n = phpPathObject(n) {
		keys = append(keys, phpLogKey(s.f.module, n))
	}
	slices.Reverse(keys)
	return phpVarName(s.f.module, n), keys
}

func (s phpLogSyntax) Runs(n *sitter.Node) (before, last *sitter.Node) {
	switch n.Kind() {
	case "foreach_statement", "catch_clause":
		return phpField(n, "body"), nil
	case "for_statement":
		return nil, phpField(n, "update")
	}
	return nil, nil
}

// Writes leaves out an addition: what was there stays in the value.
func (s phpLogSyntax) Writes(n *sitter.Node) (out []parse.LogWrite) {
	switch n.Kind() {
	case "assignment_expression":
		return phpLogTargets(phpField(n, "left"))
	case "reference_assignment_expression": // from here on the code can write to the value through another name
		return append(phpLogTargets(phpField(n, "right")), phpLogTargets(phpField(n, "left"))...)
	case "augmented_assignment_expression":
		if op := phpOperator(s.f.module, n); op != ".=" && op != "+=" {
			return phpLogTargets(phpField(n, "left"))
		}
	case "update_expression":
		return phpLogTargets(phpField(n, "argument"))
	case "unset_statement":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			out = append(out, phpLogTargets(n.NamedChild(i))...)
		}
	case "catch_clause", "static_variable_declaration":
		return phpLogTargets(phpField(n, "name"))
	case "foreach_statement":
		for i := uint(1); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); n.FieldNameForNamedChild(uint32(i)) != "body" {
				out = append(out, phpLogTargets(c)...)
				if c.Kind() == "pair" {
					c = c.NamedChild(1)
				}
				if c != nil && c.Kind() == "by_ref" { // the loop can write to the items
					out = append(out, phpLogTargets(n.NamedChild(0))...)
				}
			}
		}
	case "expression_statement":
		call := phpUnwrap(n.NamedChild(0))
		if call == nil || call.Kind() != "member_call_expression" && call.Kind() != "nullsafe_member_call_expression" {
			return nil
		}
		w := parse.LogWrite{Target: phpField(call, "object"), Called: true}
		if args := phpArgs(call); len(args) > 0 {
			w.Name, _ = phpStringLiteral(s.f.module, args[0])
		}
		return []parse.LogWrite{w}
	}
	return out
}

// phpLogTargets are the names and fields that a target or a list sets.
func phpLogTargets(n *sitter.Node) (out []parse.LogWrite) {
	switch {
	case n == nil:
	case n.Kind() == "subscript_expression" && n.NamedChildCount() == 1: // $list[] = 1 only adds
	case n.Kind() == "variable_name" || phpIsPath(n):
		return []parse.LogWrite{{Target: n}}
	case n.Kind() == "list_literal" || n.Kind() == "array_creation_expression" || n.Kind() == "array_element_initializer" || n.Kind() == "by_ref" || n.Kind() == "pair":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			out = append(out, phpLogTargets(n.NamedChild(i))...)
		}
	}
	return out
}

func (s phpLogSyntax) Leads(n *sitter.Node) []parse.LogLead {
	if left := phpField(n, "left"); n.Kind() == "assignment_expression" && left != nil && left.Kind() == "variable_name" {
		return []parse.LogLead{{Name: phpVarName(s.f.module, left), From: phpField(n, "right")}}
	}
	return nil
}

// Scope gives a closure its own names: each one that it does not take by reference.
func (s phpLogSyntax) Scope(n *sitter.Node) (own map[string]*parse.LogName, function, skip bool) {
	m := s.f.module
	switch n.Kind() {
	case "function_definition", "class_declaration", "interface_declaration", "trait_declaration", "enum_declaration":
		return nil, true, true
	}
	if !phpIsClosure(n) {
		return nil, false, false
	}
	own = map[string]*parse.LogName{}
	taken := map[string]bool{"this": true}
	for _, p := range phpParameters(n) {
		own[phpVarName(m, phpField(p, "name"))] = &parse.LogName{At: &parse.LogPlace{}, Parameter: true}
	}
	if use := firstChildOfKind(n, "anonymous_function_use_clause"); use != nil {
		for i := uint(0); i < use.NamedChildCount(); i++ {
			switch c := use.NamedChild(i); c.Kind() {
			case "by_ref":
				taken[phpVarName(m, c.NamedChild(0))] = true
			case "variable_name":
				own[phpVarName(m, c)] = &parse.LogName{Copy: true}
			}
		}
	}
	phpWalk(phpField(n, "body"), func(v *sitter.Node) {
		name := phpVarName(m, v)
		if _, _, request := superscriptOrigin(name); name == "" || own[name] != nil || taken[name] || request {
			return
		}
		own[name] = &parse.LogName{Copy: n.Kind() == "arrow_function"}
	})
	return own, true, false
}

func phpUnwrap(n *sitter.Node) *sitter.Node {
	for n != nil && n.Kind() == "parenthesized_expression" && n.NamedChildCount() == 1 {
		n = n.NamedChild(0)
	}
	return n
}

// phpIsPath reports a field of an object or an element of an array.
func phpIsPath(n *sitter.Node) bool {
	switch n.Kind() {
	case "subscript_expression", "member_access_expression", "nullsafe_member_access_expression":
		return true
	}
	return false
}

func phpPathObject(n *sitter.Node) *sitter.Node {
	if n.Kind() == "subscript_expression" {
		obj, _ := phpSubscriptParts(n)
		return phpUnwrap(obj)
	}
	return phpUnwrap(phpField(n, "object"))
}

// phpPathOfNames reports a variable or a chain of fields and elements. Reading it again enters no
// call: logField left out each key that the code computes.
func phpPathOfNames(n *sitter.Node) bool {
	for n != nil && phpIsPath(n) {
		n = phpPathObject(n)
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
	quiet.gaps, quiet.context, quiet.dirty, quiet.logWriteList = nil, nil, nil, nil
	return quiet.eval(n)
}

// phpOverwrite marks the values of v and of its parts, or only those of the given sources.
func phpOverwrite(v phpValue, only []parse.LogValue) bool {
	held := false
	phpEachLogValue(v, parse.SeenParts{}, func(d *analysis.Dependency) {
		if only == nil || slices.ContainsFunc(only, func(v parse.LogValue) bool { return v.Source == d.Source.Span }) {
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
