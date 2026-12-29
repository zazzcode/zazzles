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

// phpLogObject is a value as parse.LogWrites gets it.
type phpLogObject struct{ phpValue }

// LogValues also gives a bag of a Symfony request, which is a part without a value of its own, and
// the headers for $_SERVER, which holds them.
func (o phpLogObject) LogValues() (out []parse.LogValue) {
	switch o.binding {
	case "symfony_request":
		return []parse.LogValue{{}}
	case "symfony_bag":
		return phpNamedPart(o.driver).LogValues()
	}
	for _, d := range o.deps {
		if d.dep.Source.Kind != "input_source" {
			continue
		}
		v := parse.LogValue{At: phpLogPlace(d), Source: d.dep.Source.Span, Held: d.dep.Held, Made: d.protection == "unknown"}
		if out = append(out, v); v.At == (parse.LogPlace{Container: "server"}) {
			v.At.Container = "headers"
			out = append(out, v)
		}
	}
	return out
}

// phpNamedPart is a value that stands for a whole part of the request.
func phpNamedPart(container string) phpLogObject {
	return phpLogObject{phpValue{deps: []phpDep{{dep: analysis.Dependency{Source: analysis.Evidence{Kind: "input_source"}}, container: container}}}}
}

func (o phpLogObject) LogField(name string) parse.LogObject {
	if v, ok := o.fields[name]; ok {
		return phpLogObject{v}
	}
	if v, ok := o.props[name]; ok {
		return phpLogObject{v}
	}
	return nil
}

func (o phpLogObject) EachLogField(seen parse.SeenParts, do func(parse.LogObject)) {
	for _, parts := range []map[string]phpValue{o.fields, o.props} {
		if len(parts) > 0 && seen.First(parts) {
			for _, v := range parts {
				do(phpLogObject{v})
			}
		}
	}
}

// logName is what a name holds.
func (f *phpFlow) logName(name string) parse.LogObject {
	if v, ok := f.env[name]; ok {
		return phpLogObject{v}
	}
	if container, _, ok := superscriptOrigin(name); ok {
		return phpNamedPart(container)
	}
	return nil
}

// phpTakeField notes that v is a field of an object or an array.
func phpTakeField(v, of phpValue, field string) phpValue {
	var values []analysis.Dependency
	for _, d := range of.deps {
		values = append(values, d.dep)
	}
	for i := range v.deps {
		parse.TakeValue(&v.deps[i].dep, field, values...)
	}
	return v
}

// phpPutField is the value for a field of an object or an array.
func phpPutField(v phpValue, field string) phpValue {
	v.deps = slices.Clone(v.deps)
	for i := range v.deps {
		parse.PutValue(&v.deps[i].dep, field)
	}
	return v
}

// noteLogWritesUntil notes the writes up to this place that the walk did not meet.
func (f *phpFlow) noteLogWritesUntil(at uint) {
	f.logWrites.Passed(f.logWriteList, f.module.file, at, f.logName)
}

// openLogWrites lists the writes in the body of a function or a page before it is read.
func (f *phpFlow) openLogWrites(body *sitter.Node) {
	if f.logWriteList = nil; f.logWrites != nil {
		f.logWriteList = f.set.logLists.Of(f.module.file, body, phpLogSyntax{f.set, f.module})
	}
}

// logNameIn is logName for a closure. A text or an array that it takes by value is one of its own.
func (f *phpFlow) logNameIn(closure *sitter.Node) parse.LogNames {
	own := phpLogSyntax{f.set, f.module}.Scope(closure).Names
	return func(name string) parse.LogObject {
		if v := f.env[name]; own[name].Copy && v.binding == "" && v.props == nil {
			return nil
		}
		return f.logName(name)
	}
}

// aroundLogs notes the writes of the code around a closure that is read on its own.
func (f *phpFlow) aroundLogs(fn *sitter.Node) {
	around := fn.Parent()
	for around.Parent() != nil && !phpIsFunction(around) {
		around = around.Parent()
	}
	if body := phpField(around, "body"); body != nil {
		around = body
	}
	f.logWrites.Around(f.set.logLists.Of(f.module.file, around, phpLogSyntax{f.set, f.module}), parse.Span(f.module.file, fn), f.logNameIn(fn))
}

// afterLogWrite notes the writes of a node, and gives the written value its mark.
func (f *phpFlow) afterLogWrite(n *sitter.Node, v phpValue) {
	for _, w := range f.logWriteList.Met(n) {
		f.logWritten(w, v)
	}
}

func (f *phpFlow) logWritten(w parse.LogWriteNode, v phpValue) {
	held := f.logWrites.Note(w, f.logName)
	for i := range v.deps {
		f.logWrites.Replaced(w, held, &v.deps[i].dep)
	}
}

// phpLogSyntax reads PHP for parse.LogLists.
type phpLogSyntax struct {
	set *phpSet
	m   *phpModule
}

func (s phpLogSyntax) Global(name string) bool {
	_, _, request := superscriptOrigin(name)
	return request || name == "this"
}

func (s phpLogSyntax) Function(n *sitter.Node) (parse.LogFunction, bool) {
	m, fn := s.m, (*sitter.Node)(nil)
	switch n.Kind() {
	case "function_call_expression":
		name := phpText(m, phpCallee(n))
		if fn = m.funcs[name]; fn == nil {
			if found := (&phpFlow{module: m, set: s.set}).uniqueFunction(name); found != nil {
				m, fn = found.module, found.fn
			}
		}
	case "member_call_expression":
		if phpVarName(m, phpField(n, "object")) != "this" {
			break
		}
		for p := n.Parent(); p != nil; p = p.Parent() { // a method of the class around
			if p.Kind() == "class_declaration" {
				fn = phpOwnMethod(&phpClassDecl{module: m, node: p}, phpText(m, phpField(n, "name")))
				break
			}
		}
	}
	return parse.LogFunction{File: m.file, Node: fn, Syntax: phpLogSyntax{s.set, m}}, fn != nil
}

func (s phpLogSyntax) Path(n *sitter.Node) (root string, keys []string) {
	for n = phpUnwrap(n); n != nil && phpIsPath(n); n = phpPathObject(n) {
		keys = append(keys, phpLogKey(s.m, n))
	}
	slices.Reverse(keys)
	return phpVarName(s.m, n), keys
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
		if op := phpOperator(s.m, n); op != ".=" && op != "+=" {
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
	case "member_call_expression", "nullsafe_member_call_expression":
		if !parse.LogResultUnused(n) {
			return nil
		}
		w := parse.LogWrite{Target: phpField(n, "object"), Called: true}
		if args := phpArgs(n); len(args) > 0 {
			w.Name, _ = phpStringLiteral(s.m, args[0])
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

func (s phpLogSyntax) Leads(n *sitter.Node) (out []parse.LogLead) {
	switch n.Kind() {
	case "assignment_expression", "reference_assignment_expression":
		if name := phpVarName(s.m, phpField(n, "left")); name != "" {
			return []parse.LogLead{{Name: name, From: phpField(n, "right")}}
		}
	case "foreach_statement":
		for i := uint(1); i < n.NamedChildCount(); i++ {
			if n.FieldNameForNamedChild(uint32(i)) != "body" {
				phpWalk(n.NamedChild(i), func(v *sitter.Node) {
					if name := phpVarName(s.m, v); name != "" {
						out = append(out, parse.LogLead{Name: name, From: n.NamedChild(0), Item: true})
					}
				})
			}
		}
	}
	return out
}

func (s phpLogSyntax) Entry(n *sitter.Node) (key string, value *sitter.Node) {
	if n.Kind() != "array_element_initializer" || n.NamedChildCount() == 0 {
		return "", nil
	}
	if key = parse.LogIndex(n); n.NamedChildCount() > 1 {
		key, _ = phpStringLiteral(s.m, n.NamedChild(0))
	}
	return key, n.NamedChild(n.NamedChildCount() - 1)
}

func phpLogParameters(m *phpModule, fn *sitter.Node) map[string]parse.LogName {
	own := map[string]parse.LogName{}
	for i, p := range phpParameters(fn) {
		own[phpVarName(m, phpField(p, "name"))] = parse.LogName{Argument: i + 1, Reference: firstChildOfKind(p, "reference_modifier") != nil}
	}
	return own
}

// Scope gives a closure its own names: each one that it does not take by reference.
func (s phpLogSyntax) Scope(n *sitter.Node) parse.LogScope {
	m := s.m
	switch n.Kind() {
	case "class_declaration", "interface_declaration", "trait_declaration", "enum_declaration":
		return parse.LogScope{Function: true, Skip: true}
	case "function_definition", "method_declaration":
		return parse.LogScope{Function: true, Skip: true, Names: phpLogParameters(m, n)}
	}
	if !phpIsClosure(n) {
		return parse.LogScope{}
	}
	own := phpLogParameters(m, n)
	taken := map[string]bool{"this": true}
	if use := firstChildOfKind(n, "anonymous_function_use_clause"); use != nil {
		for i := uint(0); i < use.NamedChildCount(); i++ {
			switch c := use.NamedChild(i); c.Kind() {
			case "by_ref":
				taken[phpVarName(m, c.NamedChild(0))] = true
			case "variable_name":
				own[phpVarName(m, c)] = parse.LogName{Copy: true}
			}
		}
	}
	phpWalk(phpField(n, "body"), func(v *sitter.Node) {
		name := phpVarName(m, v)
		if _, _, request := superscriptOrigin(name); name == "" || taken[name] || request {
			return
		}
		if _, known := own[name]; known {
			return
		}
		own[name] = parse.LogName{Copy: n.Kind() == "arrow_function"}
	})
	return parse.LogScope{Function: true, Names: own}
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

// phpHeldApart is the value for another name, without a step of its own.
func phpHeldApart(v phpValue) phpValue {
	v.deps = slices.Clone(v.deps)
	for i := range v.deps {
		parse.HoldValue(&v.deps[i].dep)
	}
	return v
}
