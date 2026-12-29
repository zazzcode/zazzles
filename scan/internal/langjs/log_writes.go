package langjs

import (
	"slices"
	"strconv"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// logWrites are the writes of the entry (parse.LogWrites), or nil for a flow that records no log.
func (f *flow) logWrites() *parse.LogWrites {
	if f.client != nil || f.facts == nil || f.set == nil {
		return nil
	}
	return &f.facts.logWrites
}

// writtenBeforeLog reports a write to the name or field of a logged value.
func (f *flow) writtenBeforeLog(d analysis.Dependency, container, key string) bool {
	return f.logWrites().Between(d, parse.LogPlace{Container: container, Key: key})
}

// logObject is a value as parse.LogWrites gets it.
type logObject struct {
	set *moduleSet
	value
}

func (o logObject) LogValues() []parse.LogValue {
	var out []parse.LogValue
	for _, d := range o.deps {
		if d.Source.Kind == "input_source" {
			container, key := requestKey(d)
			state, _ := o.set.logContent(d)
			within := container == "" && slices.ContainsFunc(d.Transfers, func(e analysis.Evidence) bool { return e.Kind == "property_read" })
			out = append(out, parse.LogValue{At: parse.LogPlace{Container: container, Key: key}, Source: d.Source.Span, Held: d.Held, Within: within, Made: state != "content"})
		}
	}
	return out
}

func (o logObject) LogField(name string) parse.LogObject {
	if v, ok := o.fields[name]; ok {
		return logObject{o.set, v}
	}
	return nil
}

func (o logObject) EachLogField(seen parse.SeenParts, do func(parse.LogObject)) {
	if len(o.fields) > 0 && seen.First(o.fields) {
		for _, v := range o.fields {
			do(logObject{o.set, v})
		}
	}
}

// logRequest is the request, or a part of it, that a name stands for by itself.
type logRequest struct {
	logObject
	at parse.LogPlace
}

func (r logRequest) LogValues() []parse.LogValue {
	return append(r.logObject.LogValues(), parse.LogValue{At: r.at})
}

// logName is what a name holds: one of this function, or of the function around it.
func (f *flow) logName(name string) parse.LogObject {
	for g := f; g != nil; g = g.around {
		v, ok := g.env[name]
		switch {
		case name == g.request && name != "" || g.parts[name] != "":
			return logRequest{logObject{f.set, v}, parse.LogPlace{Container: g.parts[name]}}
		case ok:
			return logObject{f.set, v}
		}
	}
	return nil
}

// takeLogField is v as this field of an object.
func takeLogField(v, of value, field string) value {
	v.deps = slices.Clone(v.deps)
	for i := range v.deps {
		parse.TakeValue(&v.deps[i], field, of.deps...)
	}
	return v
}

// putLogField is the value for a field of an object.
func putLogField(v value, field string) value {
	v.deps = slices.Clone(v.deps)
	for i := range v.deps {
		parse.PutValue(&v.deps[i], field)
	}
	return v
}

// noteLogWritesUntil notes the writes up to this place that the walk did not meet.
func (f *flow) noteLogWritesUntil(at uint) {
	f.logWrites().Passed(f.logWriteList, f.module.file, at, f.logName)
}

// openLogWrites lists the writes in the body of a function before it is read.
func (f *flow) openLogWrites(body *sitter.Node) {
	if f.logWriteList = nil; f.logWrites() != nil {
		f.logWriteList = f.set.logLists.Of(f.module.file, body, logSyntax{f.set, f.module})
	}
}

// aheadOfLogs notes the writes after a function that stands here, for the time in which it is read.
func (f *flow) aheadOfLogs(end uint) (back func()) {
	return f.logWrites().Ahead(f.logWriteList, end, f.logName)
}

// afterLogWrite notes the writes of a node, and gives the written value its mark.
func (f *flow) afterLogWrite(n *sitter.Node, v value) {
	for _, w := range f.logWriteList.Met(n) {
		held := f.logWrites().Note(w, f.logName)
		for i := range v.deps {
			f.logWrites().Replaced(w, held, &v.deps[i])
		}
	}
}

// logSyntax reads JavaScript and TypeScript for parse.LogLists.
type logSyntax struct {
	set *moduleSet
	m   *sourceModule
}

func (s logSyntax) Global(string) bool { return false }

func (s logSyntax) Function(n *sitter.Node) (parse.LogFunction, bool) {
	var m *sourceModule
	var fn *sitter.Node
	if n.Kind() == "call_expression" {
		if root, _ := s.Path(n.ChildByFieldName("function")); root != "" {
			m, fn = s.set.resolveCall(s.m, n)
		}
	} else if n.Kind() == "identifier" && !s.m.cachedShadowed(n, s.text(n)) {
		m, fn = s.set.resolve(s.m, s.text(n))
	}
	if fn == nil || !aFunction(fn) {
		return parse.LogFunction{}, false
	}
	return parse.LogFunction{File: m.file, Node: fn, Syntax: logSyntax{s.set, m}}, true
}

func (s logSyntax) text(n *sitter.Node) string { return n.Utf8Text(s.m.src) }

func (s logSyntax) Path(n *sitter.Node) (root string, keys []string) {
	for n = unwrapTS(n); n != nil && (n.Kind() == "member_expression" || n.Kind() == "subscript_expression"); n = unwrapTS(n.ChildByFieldName("object")) {
		keys = append(keys, s.key(n))
	}
	slices.Reverse(keys)
	if n != nil {
		switch n.Kind() {
		case "identifier", "shorthand_property_identifier", "shorthand_property_identifier_pattern", "this":
			return s.text(n), keys
		}
	}
	return "", nil
}

// key is the fixed text that names a field, or "".
func (s logSyntax) key(n *sitter.Node) string {
	index := n.ChildByFieldName("index")
	if prop := n.ChildByFieldName("property"); prop != nil {
		return s.text(prop)
	} else if index != nil && index.Kind() == "number" {
		return s.text(index)
	}
	key, _ := pathLiteral(index, s.m.src)
	return key
}

func (s logSyntax) Runs(n *sitter.Node) (before, last *sitter.Node) {
	if n.Kind() == "for_in_statement" {
		return n.ChildByFieldName("body"), nil
	}
	return nil, n.ChildByFieldName("increment")
}

// Writes leaves out an addition: what was there stays in the value.
func (s logSyntax) Writes(n *sitter.Node) []parse.LogWrite {
	operator := n.ChildByFieldName("operator")
	switch n.Kind() {
	case "assignment_expression":
		return logTargets(n.ChildByFieldName("left"))
	case "augmented_assignment_expression":
		if operator == nil || s.text(operator) != "+=" {
			return logTargets(n.ChildByFieldName("left"))
		}
	case "update_expression":
		return logTargets(n.ChildByFieldName("argument"))
	case "unary_expression":
		if operator != nil && s.text(operator) == "delete" {
			return logTargets(n.ChildByFieldName("argument"))
		}
	case "for_in_statement":
		if kind := n.ChildByFieldName("kind"); kind == nil || s.text(kind) == "var" { // the loop sets a name that was there
			return logTargets(n.ChildByFieldName("left"))
		}
	case "variable_declarator":
		if n.Parent().Kind() == "variable_declaration" && n.ChildByFieldName("value") != nil { // var sets a name of the function again
			return logTargets(n.ChildByFieldName("name"))
		}
	case "call_expression":
		w := parse.LogWrite{Called: true}
		if fn := n.ChildByFieldName("function"); fn != nil {
			w.Target = fn.ChildByFieldName("object")
		}
		if args := n.ChildByFieldName("arguments"); args != nil && args.NamedChildCount() > 0 {
			w.Name, _ = pathLiteral(args.NamedChild(0), s.m.src)
		}
		if w.Target != nil && parse.LogResultUnused(n) {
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
	target, from := n.ChildByFieldName("name"), n.ChildByFieldName("value")
	switch n.Kind() {
	case "variable_declarator":
	case "assignment_expression", "for_in_statement":
		target, from = unwrapTS(n.ChildByFieldName("left")), n.ChildByFieldName("right")
	default:
		return nil
	}
	if from != nil {
		s.bound(target, nil, func(name string, keys []string) {
			out = append(out, parse.LogLead{Name: name, From: from, Keys: keys, Item: n.Kind() == "for_in_statement"})
		})
	}
	return out
}

// bound gives each name that a pattern binds, and the keys that lead to it.
func (s logSyntax) bound(pattern *sitter.Node, keys []string, do func(name string, keys []string)) {
	if pattern == nil {
		return
	}
	switch pattern.Kind() {
	case "identifier":
		do(s.text(pattern), keys)
	case "shorthand_property_identifier_pattern":
		do(s.text(pattern), append(slices.Clip(keys), s.text(pattern)))
	case "assignment_pattern", "object_assignment_pattern":
		s.bound(pattern.ChildByFieldName("left"), keys, do)
	case "pair_pattern":
		s.bound(pattern.ChildByFieldName("value"), append(slices.Clip(keys), s.property(pattern)), do)
	case "array_pattern":
		for i := uint(0); i < pattern.NamedChildCount(); i++ {
			s.bound(pattern.NamedChild(i), append(slices.Clip(keys), strconv.Itoa(int(i))), do)
		}
	case "object_pattern", "rest_pattern":
		for i := uint(0); i < pattern.NamedChildCount(); i++ {
			s.bound(pattern.NamedChild(i), keys, do)
		}
	}
}

// property is the fixed key of a pair, or "".
func (s logSyntax) property(pair *sitter.Node) string {
	key := pair.ChildByFieldName("key")
	switch key.Kind() {
	case "property_identifier", "number":
		return s.text(key)
	}
	name, _ := stringLiteral(key, s.m.src)
	return name
}

func (s logSyntax) Entry(n *sitter.Node) (key string, value *sitter.Node) {
	switch {
	case n.Kind() == "pair":
		return s.property(n), n.ChildByFieldName("value")
	case n.Kind() == "shorthand_property_identifier":
		return s.text(n), n
	case n.Parent().Kind() == "array":
		return parse.LogIndex(n), n
	}
	return "", nil
}

func (s logSyntax) Scope(n *sitter.Node) parse.LogScope {
	names := map[string]parse.LogName{}
	own := func(pattern *sitter.Node, argument int) {
		s.bound(pattern, nil, func(name string, keys []string) { names[name] = parse.LogName{Argument: argument, Keys: keys} })
	}
	if !aFunction(n) {
		init := n.ChildByFieldName("initializer")
		switch kind := n.ChildByFieldName("kind"); {
		case n.Kind() == "for_statement" && init != nil && init.Kind() == "lexical_declaration":
			for i := uint(0); i < init.NamedChildCount(); i++ {
				own(init.NamedChild(i).ChildByFieldName("name"), 0)
			}
		case n.Kind() == "for_in_statement" && kind != nil && s.text(kind) != "var":
			own(n.ChildByFieldName("left"), 0)
		case n.Kind() == "catch_clause":
			own(n.ChildByFieldName("parameter"), 0)
		}
		return parse.LogScope{Names: names}
	}
	var declared func(*sitter.Node)
	declared = func(n *sitter.Node) {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			child := n.NamedChild(i)
			if child.Kind() == "variable_declarator" {
				own(child.ChildByFieldName("name"), 0)
			}
			if !aFunction(child) {
				declared(child)
			}
		}
	}
	declared(n)
	for i, p := range parameterPatterns(n) {
		own(p, i+1)
	}
	return parse.LogScope{Function: true, Early: n.Kind() == "function_declaration" || n.Kind() == "generator_function_declaration", Names: names}
}
