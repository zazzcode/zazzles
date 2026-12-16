package langpy

import (
	"slices"
	"strings"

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
	switch v.binding {
	case "logger":
		return v.content
	case pyPackageLogger:
		// The logger itself is not written, only what it was given.
		if n.Kind() == "identifier" && f.givenAtTop(n, 0) {
			return parse.ContentUnknown
		}
		return v.content
	}
	switch n.Kind() {
	case "identifier":
		name := pyText(m, n)
		if state := m.nameWrites(n).State(name, n.StartByte()); state != parse.ContentUnstated {
			return state
		}
		if !f.localName(name) && m.knownName(name) {
			return parse.ContentKnown
		}
	case "attribute":
		if fact, ok := strings.CutPrefix(f.qualified(pyText(m, n)), "flask.request."); ok && pyRequestFacts[fact] {
			return parse.ContentKnown
		}
	}
	recorded := slices.ContainsFunc(v.deps, func(d pythonDep) bool {
		class, _ := parse.LogDataClass(pyLogContainer(d), d.key)
		return d.container == "session" || class != "" && d.dep.Source.Kind == "input_source"
	})
	if v.content == parse.ContentUnstated && len(v.configuration) == 0 && !recorded {
		return parse.ContentUnknown
	}
	return v.content
}

// pyRequestFacts are attributes of a request that hold no text which a client
// keeps secret. The address is not one of them: its query can hold a token.
var pyRequestFacts = map[string]bool{"method": true, "path": true, "path_info": true, "endpoint": true, "blueprint": true, "scheme": true, "host": true, "remote_addr": true,
	"content_type": true, "content_length": true, "mimetype": true, "is_json": true, "is_secure": true}

// givenAtTop reports whether a logger of the module is made with a call, for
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
		args := n.ChildByFieldName("arguments")
		for i := uint(0); args != nil && i < args.NamedChildCount(); i++ {
			a := args.NamedChild(i)
			if a.Kind() == "keyword_argument" {
				a = a.ChildByFieldName("value")
			}
			if !pyPlain(m, a, m.knownName) {
				return true
			}
		}
		return !makesPackageLogger(f.installed(fn)) && f.givenAtTop(pyField(fn, "object"), depth+1)
	}
	return false
}

// pyFirstLogger returns the call that makes the logger of x.getChild(...), or n.
func pyFirstLogger(m *pythonModule, n *sitter.Node) *sitter.Node {
	for n != nil && n.Kind() == "call" {
		fn := n.ChildByFieldName("function")
		if pyText(m, pyField(fn, "attribute")) != "getChild" {
			break
		}
		n = fn.ChildByFieldName("object")
	}
	return n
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
