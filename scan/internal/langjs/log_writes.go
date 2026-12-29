package langjs

import (
	"maps"
	"slices"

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

// noteLogWrite notes a write. It reports whether its target held a value.
func (f *flow) noteLogWrite(w parse.LogWrite, inside bool) bool {
	n := unwrapTS(w.Target)
	if n == nil || f.client != nil || f.facts == nil {
		return false
	}
	switch {
	case w.Called:
		return f.plainPath(n) && f.noteLogField(n, nil, w.Name)
	case n.Kind() == "member_expression" || n.Kind() == "subscript_expression":
		return f.noteLogFieldWrite(n)
	}
	name := n.Utf8Text(f.module.src)
	if inside {
		f.facts.logWrites.WriteInside(name)
	}
	return f.overwriteName(name)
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
	obj, name := f.logField(n)
	if !f.plainPath(obj) {
		if at, ok := f.logPlace(obj); ok {
			f.facts.logWrites.Field([]parse.LogValue{{At: at}}, nil, name, false)
		}
		f.noteLogWriteInto(obj)
		return false
	}
	return f.noteLogField(obj, n, name)
}

// logField returns the object that a target is a field of, and the field. A key that is no
// fixed text can name any field, so nothing after it says more, and the field is "".
func (f *flow) logField(n *sitter.Node) (obj *sitter.Node, name string) {
	for at := n; at != nil && (at.Kind() == "member_expression" || at.Kind() == "subscript_expression"); at = unwrapTS(at.ChildByFieldName("object")) {
		key := f.logKey(at)
		if at.Id() == n.Id() || key == "" {
			obj, name = unwrapTS(at.ChildByFieldName("object")), key
		}
	}
	return obj, name
}

// logKey is the fixed text that names a field, or "".
func (f *flow) logKey(n *sitter.Node) string {
	index := n.ChildByFieldName("index")
	if prop := n.ChildByFieldName("property"); prop != nil {
		return prop.Utf8Text(f.module.src)
	} else if index != nil && index.Kind() == "number" {
		return index.Utf8Text(f.module.src)
	}
	key, _ := pathLiteral(index, f.module.src)
	return key
}

// noteLogField notes a write to a field of the object that a plain path names. at is
// the target, or nil for a call on the object.
func (f *flow) noteLogField(obj, at *sitter.Node, name string) bool {
	src := f.module.src
	object := f.readQuietly(obj)
	target, known := object.fields[name]
	if at != nil && name != "" && (known || len(object.fields) == 0) {
		target = f.readQuietly(at)
	}
	values := logValues(object.deps)
	if at, ok := f.logPlace(obj); ok && !slices.ContainsFunc(values, func(v parse.LogValue) bool { return v.At == at }) {
		values = append(values, parse.LogValue{At: at})
	}
	if name == "" {
		known = len(object.fields) > 0
	}
	held := f.facts.logWrites.Note(at == nil, values, logValues(target.deps), name, known)
	if len(held) == 0 {
		return false
	}
	// What is behind a longer path, such as req.body.items, is not all that the name req holds.
	root := f.env[logRoot(obj).Utf8Text(src)]
	if obj.Kind() != "identifier" && len(root.fields) == 0 && f.facts.logWrites.Places(held) {
		return false
	}
	return overwriteValues(root, held)
}

// noteLogWriteInto takes a write to a field of an expression, such as (req.headers || {}).x = 1,
// as one to any field of each object that stands in it. The request itself does not count there:
// what getUser(req) returns is rarely a part of it.
func (f *flow) noteLogWriteInto(n *sitter.Node) {
	switch n = unwrapTS(n); {
	case n == nil || aFunction(n):
	case f.plainPath(n):
		f.noteLogField(n, nil, "")
	case n.Kind() == "member_expression" || n.Kind() == "subscript_expression":
		obj, _ := f.logField(n)
		f.noteLogWriteInto(obj)
	default:
		for i := uint(0); i < n.NamedChildCount(); i++ {
			f.noteLogWriteInto(n.NamedChild(i))
		}
	}
}

// logPlace is the part of the request that a path names, also through another name of the
// request or of a part.
func (f *flow) logPlace(n *sitter.Node) (parse.LogPlace, bool) {
	n = unwrapTS(n)
	if n == nil {
		return parse.LogPlace{}, false
	}
	switch n.Kind() {
	case "identifier", "member_expression", "subscript_expression":
		root, keys := (logSyntax{f}).Path(n)
		at, ok := f.namedLogPlace(root)
		for _, key := range keys {
			ok = ok && key != ""
			at = at.Part(key)
		}
		return at, ok
	case "binary_expression", "ternary_expression":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if at, ok := f.logPlace(n.NamedChild(i)); ok && at.Key == "" {
				return at, true
			}
		}
	}
	return parse.LogPlace{}, false
}

func (f *flow) namedLogPlace(name string) (parse.LogPlace, bool) {
	if name == f.request && name != "" {
		return parse.LogPlace{}, true
	}
	if at, ok := f.logNames[name]; ok {
		return at, true
	}
	for _, v := range logValues(f.env[name].deps) {
		if v.At.Key == "" {
			return v.At, true
		}
	}
	return parse.LogPlace{Container: f.parts[name]}, f.parts[name] != ""
}

// leads gives each name that a pattern binds, and the keys that lead to it.
func (f *flow) leads(pattern *sitter.Node, keys []string, do func(name string, keys []string)) {
	if pattern == nil {
		return
	}
	src := f.module.src
	switch pattern.Kind() {
	case "identifier":
		do(pattern.Utf8Text(src), keys)
	case "shorthand_property_identifier_pattern":
		name := pattern.Utf8Text(src)
		do(name, append(slices.Clip(keys), name))
	case "assignment_pattern", "object_assignment_pattern":
		f.leads(pattern.ChildByFieldName("left"), keys, do)
	case "pair_pattern":
		key := pattern.ChildByFieldName("key")
		name, ok := stringLiteral(key, src)
		if !ok {
			name = key.Utf8Text(src)
		}
		f.leads(pattern.ChildByFieldName("value"), append(slices.Clip(keys), name), do)
	case "object_pattern", "rest_pattern":
		for i := uint(0); i < pattern.NamedChildCount(); i++ {
			f.leads(pattern.NamedChild(i), keys, do)
		}
	}
}

// nameLogPlace notes the names in a pattern that lead to a part of the request: const q = req,
// const { headers } = req, and the same for a parameter.
func (f *flow) nameLogPlace(pattern *sitter.Node, from parse.LogPlace) {
	f.leads(pattern, nil, func(name string, keys []string) {
		at := from
		for _, key := range keys {
			at = at.Part(key)
		}
		if at.Key != "" {
			return // a value of its own from here on
		}
		if f.logNames == nil {
			f.logNames = map[string]parse.LogPlace{}
		}
		f.logNames[name] = at
	})
}

// leadLogPlace is nameLogPlace for what an expression gives.
func (f *flow) leadLogPlace(pattern, from *sitter.Node) {
	if f.client != nil || f.facts == nil {
		return
	}
	if at, ok := f.logPlace(from); ok {
		f.nameLogPlace(pattern, at)
	}
}

// noteLogWritesUntil notes the writes up to this place that the walk did not meet.
func (f *flow) noteLogWritesUntil(at uint) {
	if f.client != nil || f.facts == nil {
		return
	}
	for _, w := range f.logWriteList.Passed(f.module.file, at, &f.facts.logWrites) {
		f.noteLogWrite(w.LogWrite, w.Inside)
	}
}

// noteLogWritesOf notes the writes of a function of the project that gets these arguments and
// that the flow does not enter.
func (f *flow) noteLogWritesOf(m *sourceModule, fn, call *sitter.Node, args []value) {
	if f.client != nil || f.facts == nil {
		return
	}
	child := flow{module: m, set: f.set, facts: f.facts, env: map[string]value{}}
	nodes, leads := call.ChildByFieldName("arguments"), false
	for i, p := range parameterPatterns(fn) {
		if i >= len(args) || p == nil {
			break
		}
		if p.Kind() == "identifier" {
			child.env[p.Utf8Text(m.src)] = child.transfer(args[i], "parameter_binding", p)
		}
		at, ok := f.logPlace(nodes.NamedChild(uint(i)))
		if ok {
			child.nameLogPlace(p, at)
		}
		leads = leads || ok || len(args[i].fields) > 0
	}
	if !leads {
		return
	}
	for _, w := range f.facts.logWrites.Unread(parse.Span(m.file, fn), func() *parse.LogWriteList {
		return parse.CollectLogWrites(m.file, fn.ChildByFieldName("body"), logSyntax{&child})
	}) {
		child.noteLogWrite(w.LogWrite, w.Inside)
	}
}

// noteLocalCall does the same for a function that stands in the body that is read, when the call
// was not followed.
func (f *flow) noteLocalCall(call *sitter.Node, args []value) {
	if fn := call.ChildByFieldName("function"); fn != nil && fn.Kind() == "identifier" {
		if local := f.logFunctions[fn.Utf8Text(f.module.src)]; local != nil {
			f.noteLogWritesOf(f.module, local, call, args)
		}
	}
}

// openLogWrites lists the writes in the body of a function before it is read.
func (f *flow) openLogWrites(body *sitter.Node) {
	f.logWriteList, f.logNames = nil, maps.Clone(f.logNames)
	if f.client != nil || f.facts == nil || body == nil {
		return
	}
	if f.logFunctions == nil {
		f.logFunctions = map[string]*sitter.Node{}
	}
	f.logWriteList = parse.CollectLogWrites(f.module.file, body, logSyntax{f})
}

// logSyntax reads JavaScript and TypeScript for parse.CollectLogWrites.
type logSyntax struct{ f *flow }

func (s logSyntax) Part(field string) string { return field }

func (s logSyntax) Outer(name string) (parse.LogPlace, bool) { return s.f.namedLogPlace(name) }

func (s logSyntax) Path(n *sitter.Node) (root string, keys []string) {
	for n = unwrapTS(n); n != nil && (n.Kind() == "member_expression" || n.Kind() == "subscript_expression"); n = unwrapTS(n.ChildByFieldName("object")) {
		keys = append(keys, s.f.logKey(n))
	}
	slices.Reverse(keys)
	if n == nil || n.Kind() != "identifier" && n.Kind() != "shorthand_property_identifier_pattern" {
		return "", nil
	}
	return n.Utf8Text(s.f.module.src), keys
}

func (s logSyntax) Runs(n *sitter.Node) (before, last *sitter.Node) {
	if n.Kind() == "for_in_statement" {
		return n.ChildByFieldName("body"), nil
	}
	return nil, n.ChildByFieldName("increment")
}

// Writes leaves out an addition: what was there stays in the value.
func (s logSyntax) Writes(n *sitter.Node) []parse.LogWrite {
	src, operator := s.f.module.src, n.ChildByFieldName("operator")
	switch n.Kind() {
	case "assignment_expression":
		return logTargets(n.ChildByFieldName("left"))
	case "augmented_assignment_expression":
		if operator == nil || operator.Utf8Text(src) != "+=" {
			return logTargets(n.ChildByFieldName("left"))
		}
	case "update_expression":
		return logTargets(n.ChildByFieldName("argument"))
	case "unary_expression":
		if operator != nil && operator.Utf8Text(src) == "delete" {
			return logTargets(n.ChildByFieldName("argument"))
		}
	case "for_in_statement":
		if kind := n.ChildByFieldName("kind"); kind == nil || kind.Utf8Text(src) == "var" { // the loop sets a name that was there
			return logTargets(n.ChildByFieldName("left"))
		}
	case "variable_declarator":
		if n.Parent().Kind() == "variable_declaration" && n.ChildByFieldName("value") != nil { // var sets a name of the function again
			return logTargets(n.ChildByFieldName("name"))
		}
	case "expression_statement":
		call := unwrapTS(n.NamedChild(0))
		if call == nil || call.Kind() != "call_expression" {
			return nil
		}
		w := parse.LogWrite{Called: true}
		if fn := call.ChildByFieldName("function"); fn != nil {
			w.Target = fn.ChildByFieldName("object")
		}
		if args := call.ChildByFieldName("arguments"); args != nil && args.NamedChildCount() > 0 {
			w.Name, _ = pathLiteral(args.NamedChild(0), src)
		}
		if w.Target != nil {
			return []parse.LogWrite{w}
		}
	}
	return nil
}

// logTargets are the names and fields that a target or a pattern sets.
func logTargets(n *sitter.Node) (out []parse.LogWrite) {
	if n = unwrapTS(n); n == nil {
		return nil
	}
	switch n.Kind() {
	case "identifier", "shorthand_property_identifier_pattern", "member_expression", "subscript_expression":
		return []parse.LogWrite{{Target: n}}
	case "pair_pattern":
		return logTargets(n.ChildByFieldName("value"))
	case "assignment_pattern", "object_assignment_pattern":
		return logTargets(n.ChildByFieldName("left"))
	case "array_pattern", "object_pattern", "rest_pattern":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			out = append(out, logTargets(n.NamedChild(i))...)
		}
	}
	return out
}

func (s logSyntax) Leads(n *sitter.Node) (out []parse.LogLead) {
	if n.Kind() == "variable_declarator" {
		s.f.leads(n.ChildByFieldName("name"), nil, func(name string, keys []string) {
			out = append(out, parse.LogLead{Name: name, From: n.ChildByFieldName("value"), Keys: keys})
		})
	}
	return out
}

func (s logSyntax) Scope(n *sitter.Node) (own map[string]*parse.LogName, function, skip bool) {
	src := s.f.module.src
	if !aFunction(n) {
		if init := n.ChildByFieldName("initializer"); n.Kind() == "for_statement" && init != nil && init.Kind() == "lexical_declaration" {
			own = map[string]*parse.LogName{}
			for _, name := range patternNamesOfDecl(init, src) {
				own[name] = &parse.LogName{}
			}
		}
		return own, false, false
	}
	name := n.ChildByFieldName("name")
	if around := n.Parent(); name == nil && around.Kind() == "variable_declarator" {
		name = around.ChildByFieldName("name")
	}
	if name != nil && s.f.logFunctions != nil {
		s.f.logFunctions[name.Utf8Text(src)] = n
	}
	own = map[string]*parse.LogName{}
	for _, p := range parameterPatterns(n) {
		for _, name := range patternNames(p, src) {
			own[name] = &parse.LogName{Parameter: true}
		}
		s.f.leads(p, nil, func(name string, keys []string) {
			at := parse.LogPlace{}
			for _, key := range keys {
				at = at.Part(key)
			}
			own[name].At = &at
		})
	}
	var declared func(*sitter.Node)
	declared = func(n *sitter.Node) {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			child := n.NamedChild(i)
			if child.Kind() == "variable_declarator" {
				for _, name := range patternNames(child.ChildByFieldName("name"), src) {
					own[name] = &parse.LogName{}
				}
			}
			if !aFunction(child) {
				declared(child)
			}
		}
	}
	declared(n)
	return own, true, false
}

// logRoot is the name in front of a path, or nil.
func logRoot(n *sitter.Node) *sitter.Node {
	for n = unwrapTS(n); n != nil && (n.Kind() == "member_expression" || n.Kind() == "subscript_expression"); {
		n = unwrapTS(n.ChildByFieldName("object"))
	}
	if n == nil || n.Kind() != "identifier" {
		return nil
	}
	return n
}

// afterLogWrite gives the written value its mark, when a target held a value before.
func (f *flow) afterLogWrite(n *sitter.Node, v value) {
	if f.client != nil || f.facts == nil {
		return
	}
	f.logWriteList.Met(n)
	for _, w := range (logSyntax{f}).Writes(n) {
		if f.noteLogWrite(w, false) {
			writtenWith(v)
		}
		if w.Target.Kind() == "identifier" {
			f.writtenInside(w.Target, v)
		}
	}
}

// writtenInside marks a value whose name an inner function writes to.
func (f *flow) writtenInside(name *sitter.Node, v value) {
	if f.facts != nil && f.facts.logWrites.WrittenInside(name.Utf8Text(f.module.src)) {
		overwriteValues(v, nil)
	}
}

// plainPath reports a name that can hold a value of the request, or a chain of its fields.
// Reading it again enters no call: logField left out each key that the code computes.
func (f *flow) plainPath(n *sitter.Node) bool {
	root := logRoot(n)
	if root == nil {
		return false
	}
	name := root.Utf8Text(f.module.src)
	_, local := f.env[name]
	_, leads := f.logNames[name]
	return local || leads || name == f.request || f.parts[name] != ""
}

// readQuietly reads a plain path once more and records nothing.
func (f *flow) readQuietly(n *sitter.Node) value {
	probe := *f
	probe.pollutionRead, probe.work = true, 0
	probe.facts, probe.helpers, probe.conditions, probe.outside = nil, nil, nil, nil
	probe.logWriteList = nil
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
		within := container == "" && slices.ContainsFunc(d.Transfers, func(e analysis.Evidence) bool { return e.Kind == "property_read" })
		if v := (parse.LogValue{At: parse.LogPlace{Container: container, Key: key}, Source: d.Source.Span, Within: within}); !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// overwriteValues marks the values of v and of its fields, or only those of the given sources.
func overwriteValues(v value, only []parse.LogValue) bool {
	held := false
	eachLogValue(v, parse.SeenParts{}, func(d *analysis.Dependency) {
		if only == nil || slices.ContainsFunc(only, func(v parse.LogValue) bool { return v.Source == d.Source.Span }) {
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

// heldApart is the value for a field of an object, without a step of its own.
func heldApart(v value) value {
	v.deps = slices.Clone(v.deps)
	for i := range v.deps {
		parse.HoldValue(&v.deps[i])
	}
	return v
}
