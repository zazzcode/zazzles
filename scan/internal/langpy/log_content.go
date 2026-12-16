package langpy

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// contentOf returns what is known about the content of an expression with the
// value v. A name, an entry, an attribute or a call result without any known
// origin has unknown content: it can be a credential that the scan does not see.
func (f *pythonFlow) contentOf(n *sitter.Node, v pythonValue) parse.Content {
	if n == nil {
		return v.content
	}
	m := f.module
	switch n.Kind() {
	case "integer", "float", "true", "false", "none", "string", "list", "tuple", "dictionary":
		return max(v.content, parse.ContentKnown)
	case "yield":
		return parse.ContentUnknown
	case "identifier", "attribute", "subscript", "call":
	default:
		return v.content
	}
	if name := pyText(m, n); n.Kind() == "identifier" && !f.localName(name) {
		if name == "__name__" || pyPlainConstant(m, m.vars[name]) && m.bindingIndex().writes[name] == 1 {
			return parse.ContentKnown
		}
	}
	switch v.binding {
	case "flask_request", "logger":
		return v.content
	case pyPackageLogger:
		// The logger itself is not written, only what it was given.
		if n.Kind() == "identifier" && f.givenAtTop(n, 0) {
			return parse.ContentUnknown
		}
		return v.content
	}
	request := slices.ContainsFunc(v.deps, func(d pythonDep) bool { return d.dep.Source.Kind == "input_source" })
	if v.content == parse.ContentUnstated && len(v.configuration) == 0 && !request {
		return parse.ContentUnknown
	}
	return v.content
}

// pyPlainConstant reports an expression that is a text, a number, a boolean or None.
func pyPlainConstant(m *pythonModule, n *sitter.Node) bool {
	if n == nil {
		return false
	}
	switch n.Kind() {
	case "integer", "float", "true", "false", "none":
		return true
	case "unary_operator":
		return pyPlainConstant(m, n.ChildByFieldName("argument"))
	}
	_, ok := pyStaticString(m, n)
	return ok
}

// givenAtTop reports whether a logger of the module is made with a method, for
// example bind, that got a value which is not a constant.
func (f *pythonFlow) givenAtTop(n *sitter.Node, depth int) bool {
	m := f.module
	if n == nil || depth > 4 {
		return false
	}
	switch n.Kind() {
	case "identifier":
		return !f.localName(pyText(m, n)) && f.givenAtTop(m.vars[pyText(m, n)], depth+1)
	case "call":
		fn := n.ChildByFieldName("function")
		if pyField(fn, "object") == nil || makesPackageLogger(f.installed(fn)) {
			return false
		}
		args := n.ChildByFieldName("arguments")
		for i := uint(0); args != nil && i < args.NamedChildCount(); i++ {
			a := args.NamedChild(i)
			if a.Kind() == "keyword_argument" {
				a = a.ChildByFieldName("value")
			}
			if !pyPlainConstant(m, a) {
				return true
			}
		}
		return f.givenAtTop(pyField(fn, "object"), depth+1)
	}
	return false
}

// stored raises the content state of the local name at the root of a target: the
// object that it names now also holds a value with this state.
func (f *pythonFlow) stored(target *sitter.Node, content parse.Content) {
	for target != nil && target.Kind() != "identifier" {
		next := pyField(target, "object")
		if next == nil {
			next = pyField(target, "value")
		}
		target = next
	}
	if target == nil {
		return
	}
	name := pyText(f.module, target)
	if v, ok := f.env[name]; ok && v.content < content {
		v.content = content
		f.env[name] = v
	}
}

// rebound gives the names that a loop or an except clause sets unknown content.
// The flow does not bind them, so an earlier value of the name would stay.
func (f *pythonFlow) rebound(n *sitter.Node) {
	if n == nil || n.Kind() == "block" {
		return
	}
	if n.Kind() == "except_clause" {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Kind() == "as_pattern" {
				f.rebound(c.ChildByFieldName("alias"))
			}
		}
		return
	}
	f.stored(n, parse.ContentUnknown)
	for i := uint(0); i < n.NamedChildCount(); i++ {
		f.rebound(n.NamedChild(i))
	}
}

// pyWritesTraceback reports a log call that also writes the exception that is
// handled. Its text can hold a credential, for example the address of a request.
func pyWritesTraceback(m *pythonModule, call *sitter.Node) bool {
	if pyText(m, pyField(call.ChildByFieldName("function"), "attribute")) == "exception" {
		return true
	}
	option := pyKeywordIn(m, call, "exc_info")
	return option != nil && pyText(m, option) != "False" && pyText(m, option) != "None"
}
