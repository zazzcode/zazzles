package langpy

import (
	"slices"
	"strconv"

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

// pyLogObject is a value as parse.LogWrites gets it.
type pyLogObject struct {
	f *pythonFlow
	pythonValue
}

func (o pyLogObject) LogValues() []parse.LogValue {
	var out []parse.LogValue
	if o.binding == "flask_request" {
		out = append(out, parse.LogValue{})
	}
	for _, d := range o.deps {
		v := parse.LogValue{At: o.f.logPlace(d), Source: d.dep.Source.Span, Held: d.dep.Held, Made: d.protection == "unknown"}
		if d.container == generalContainer && !slices.ContainsFunc(d.dep.Transfers, func(e analysis.Evidence) bool { return e.Kind == "field_projection" }) {
			v.At = parse.LogPlace{} // a parameter as a whole; its key is only its name
		}
		if d.dep.Source.Kind == "input_source" {
			out = append(out, v)
		}
	}
	return out
}

func (o pyLogObject) LogField(name string) parse.LogObject {
	if v, ok := o.fields[name]; ok {
		return pyLogObject{o.f, v}
	}
	return nil
}

func (o pyLogObject) EachLogField(seen parse.SeenParts, do func(parse.LogObject)) {
	if len(o.fields) > 0 && seen.First(o.fields) {
		for _, v := range o.fields {
			do(pyLogObject{o.f, v})
		}
	}
}

// logName is what a name holds.
func (f *pythonFlow) logName(name string) parse.LogObject {
	if v, ok := f.env[name]; ok {
		return pyLogObject{f, v}
	}
	if f.qualified(name) == "flask.request" {
		return pyLogObject{f, pythonValue{binding: "flask_request"}}
	}
	return nil
}

// pyTakeField notes that v is a field of an object.
func pyTakeField(v pythonValue, of pythonValue, field string) pythonValue {
	var values []analysis.Dependency
	for _, d := range of.deps {
		values = append(values, d.dep)
	}
	for i := range v.deps {
		parse.TakeValue(&v.deps[i].dep, field, values...)
	}
	return v
}

// pyPutField is the value for a field of an object.
func pyPutField(v pythonValue, field string) pythonValue {
	v.deps = slices.Clone(v.deps)
	for i := range v.deps {
		parse.PutValue(&v.deps[i].dep, field)
	}
	return v
}

// pyCaptured is the value of a name for a function inside, which reads the name when it runs: a
// later write to the name is one to this value. own says that the function has a name of its own.
func pyCaptured(v pythonValue, own bool, e analysis.Evidence) pythonValue {
	out := pyTransfer(v, e)
	for i := 0; !own && i < len(out.deps); i++ {
		out.deps[i].dep.Held = v.deps[i].dep.Held
	}
	return out
}

// noteLogWritesUntil notes the writes up to this place that the walk did not meet.
func (f *pythonFlow) noteLogWritesUntil(at uint) {
	f.logWrites.Passed(f.logWriteList, f.module.file, at, f.logName)
}

// openLogWrites lists the writes in the body of a function before it is read.
func (f *pythonFlow) openLogWrites(body *sitter.Node) {
	if f.logWriteList = nil; f.logWrites != nil {
		f.logWriteList = f.set.logLists.Of(f.module.file, body, pyLogSyntax{f.set, f.module})
	}
}

// aroundLogs notes the writes of the function around one that is read on its own.
func (f *pythonFlow) aroundLogs(fn *sitter.Node) {
	for p := fn.Parent(); p != nil; p = p.Parent() {
		if p.Kind() == "function_definition" {
			f.logWrites.Around(f.set.logLists.Of(f.module.file, p.ChildByFieldName("body"), pyLogSyntax{f.set, f.module}), parse.Span(f.module.file, fn), f.logName)
			return
		}
	}
}

// afterLogWrite notes the writes of a node, and gives the written value its mark.
func (f *pythonFlow) afterLogWrite(n *sitter.Node, v pythonValue) {
	for _, w := range f.logWriteList.Met(n) {
		held := f.logWrites.Note(w, f.logName)
		for i := range v.deps {
			f.logWrites.Replaced(w, held, &v.deps[i].dep)
		}
	}
}

// pyLogSyntax reads Python for parse.LogLists.
type pyLogSyntax struct {
	set *pythonSet
	m   *pythonModule
}

func (s pyLogSyntax) Global(name string) bool { return s.set.qualified(s.m, name) == "flask.request" }

func (s pyLogSyntax) Function(n *sitter.Node) (parse.LogFunction, bool) {
	if n.Kind() == "call" {
		n = n.ChildByFieldName("function")
	}
	d, ok := s.set.definition(s.m, n)
	object := !ok && n != nil && n.Kind() == "attribute" && pyText(s.m, n.ChildByFieldName("object")) == "self"
	for p := n; object && p != nil; p = p.Parent() { // a method of the class around
		if p.Kind() == "class_definition" {
			fn := pyMethodIn(s.m, p, pyText(s.m, n.ChildByFieldName("attribute")))
			d, ok = pythonDefinition{s.m, fn}, fn != nil
			break
		}
	}
	if !ok || d.node.Kind() != "function_definition" {
		return parse.LogFunction{}, false
	}
	return parse.LogFunction{File: d.module.file, Node: d.node, Syntax: pyLogSyntax{s.set, d.module}, Object: object}, true
}

// pyMethodIn is the method of this name that stands in a class, or nil.
func pyMethodIn(m *pythonModule, class *sitter.Node, name string) *sitter.Node {
	body := class.ChildByFieldName("body")
	for i := uint(0); body != nil && i < body.NamedChildCount(); i++ {
		if fn := body.NamedChild(i); fn.Kind() == "function_definition" && pyText(m, fn.ChildByFieldName("name")) == name {
			return fn
		}
	}
	return nil
}

func (s pyLogSyntax) Path(n *sitter.Node) (root string, keys []string) {
	for n = pyUnwrap(n); n != nil && (n.Kind() == "attribute" || n.Kind() == "subscript"); n = pyPathObject(n) {
		keys = append(keys, pyLogKey(s.m, n))
	}
	slices.Reverse(keys)
	if n == nil || n.Kind() != "identifier" {
		return "", nil
	}
	return pyText(s.m, n), keys
}

func (s pyLogSyntax) Runs(n *sitter.Node) (before, last *sitter.Node) {
	if n.Kind() == "for_statement" {
		return n.ChildByFieldName("body"), nil
	}
	return nil, nil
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

// Writes leaves out an addition: what was there stays in the value.
func (s pyLogSyntax) Writes(n *sitter.Node) []parse.LogWrite {
	switch n.Kind() {
	case "assignment":
		if !declaresOnly(n) {
			return pyLogTargets(n.ChildByFieldName("left"))
		}
	case "augmented_assignment":
		if pyText(s.m, n.ChildByFieldName("operator")) != "+=" {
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
	case "case_pattern", "import_statement": // each name in it, those that it only reads too
		var out []parse.LogWrite
		var names func(*sitter.Node)
		names = func(n *sitter.Node) {
			if out = append(out, pyLogTargets(n)...); n.Kind() != "identifier" {
				for i := uint(0); i < n.NamedChildCount(); i++ {
					names(n.NamedChild(i))
				}
			}
		}
		names(n)
		return out
	case "class_definition":
		return pyLogTargets(n.ChildByFieldName("name"))
	case "aliased_import":
		return pyLogTargets(n.ChildByFieldName("alias"))
	case "call":
		fn := n.ChildByFieldName("function")
		if fn == nil || fn.Kind() != "attribute" || !parse.LogResultUnused(n) {
			return nil
		}
		w := parse.LogWrite{Target: pyPathObject(fn), Called: true}
		if args := pyArgs(n); len(args) > 0 {
			if w.Name, _ = pyLiteral(s.m, args[0]); args[0].Kind() == "integer" {
				w.Name = pyText(s.m, args[0])
			}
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

func (s pyLogSyntax) Leads(n *sitter.Node) (out []parse.LogLead) {
	target, from, item := n.ChildByFieldName("left"), n.ChildByFieldName("right"), false
	switch n.Kind() {
	case "assignment":
	case "named_expression":
		target, from = n.ChildByFieldName("name"), n.ChildByFieldName("value")
	case "for_statement", "for_in_clause":
		item = true
	default:
		return nil
	}
	if target == nil || from == nil {
		return nil
	}
	if target.Kind() == "identifier" {
		return []parse.LogLead{{Name: pyText(s.m, target), From: from, Item: item}}
	}
	for i := uint(0); i < target.NamedChildCount(); i++ {
		if name := target.NamedChild(i); name.Kind() == "identifier" && target.Kind() != "attribute" && target.Kind() != "subscript" {
			lead := parse.LogLead{Name: pyText(s.m, name), From: from, Item: item}
			if !item {
				lead.Keys = []string{strconv.Itoa(int(i))}
			}
			out = append(out, lead)
		}
	}
	return out
}

func (s pyLogSyntax) Entry(n *sitter.Node) (key string, value *sitter.Node) {
	switch n.Kind() {
	case "pair":
		key, _ = pyLiteral(s.m, n.ChildByFieldName("key"))
		return key, n.ChildByFieldName("value")
	case "keyword_argument":
		return pyText(s.m, n.ChildByFieldName("name")), n.ChildByFieldName("value")
	}
	if kind := n.Parent().Kind(); kind == "list" || kind == "tuple" || kind == "expression_list" {
		return parse.LogIndex(n), n
	}
	return "", nil
}

// Scope gives a function, a class and a comprehension their own names. A name that a function
// declares nonlocal is one of the function around it.
func (s pyLogSyntax) Scope(n *sitter.Node) parse.LogScope {
	m := s.m
	function := n.Kind() == "function_definition" || n.Kind() == "lambda"
	if !function && n.Kind() != "class_definition" && !comprehensions[n.Kind()] {
		return parse.LogScope{}
	}
	own := map[string]parse.LogName{}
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
				own[pyText(m, child.ChildByFieldName("name"))] = parse.LogName{}
				continue
			}
			for _, w := range s.Writes(child) {
				if w.Target.Kind() == "identifier" && !w.Called {
					own[pyText(m, w.Target)] = parse.LogName{}
				}
			}
			bound(child)
		}
	}
	if comprehensions[n.Kind()] { // k := v in it sets a name of the function
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Kind() == "for_in_clause" {
				for _, w := range pyLogTargets(c.ChildByFieldName("left")) {
					own[pyText(m, w.Target)] = parse.LogName{}
				}
			}
		}
		return parse.LogScope{Names: own}
	}
	bound(n)
	if function {
		for i, name := range pyParameterNames(m, n.ChildByFieldName("parameters")) {
			own[name] = parse.LogName{Argument: i + 1}
		}
	}
	for name := range outer {
		delete(own, name)
	}
	return parse.LogScope{Function: function, Names: own}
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
