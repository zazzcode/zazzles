package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// contentOf returns what is known about the content of an expression with the
// value v. A name, a property or a call result without any known origin has
// unknown content: it can be a credential that the scan does not see.
func (f *flow) contentOf(n *sitter.Node, v value) parse.Content {
	src := f.module.src
	if nonContentNode(n, src) {
		return parse.ContentKnown
	}
	switch n.Kind() {
	case "string", "template_string", "number", "true", "false", "null", "undefined", "array", "object":
		return max(v.content, parse.ContentKnown)
	case "yield_expression":
		return parse.ContentUnknown
	case "new_expression":
		if v.configuredURL {
			return parse.ContentUnstated // the name URL is resolved, and its argument is a configured value
		}
		if ctor := n.ChildByFieldName("constructor"); ctor != nil && ctor.Utf8Text(src) == "Date" && !shadowed(n, "Date", src) && !moduleBinds(f.module, "Date") {
			return parse.ContentKnown
		}
		return v.content
	case "identifier", "shorthand_property_identifier":
		name := n.Utf8Text(src)
		if state := f.module.nameWrites(n).State(name, n.StartByte()); state != parse.ContentUnstated {
			return state
		}
		if _, local := f.env[name]; !local && f.module.knownName(name) && !shadowed(n, name, src) {
			return parse.ContentKnown
		}
	case "member_expression":
		if object := n.ChildByFieldName("object"); f.request != "" && object.Kind() == "identifier" && object.Utf8Text(src) == f.request && requestFacts[memberName(f.module, n)] {
			return parse.ContentKnown
		}
	case "this", "subscript_expression", "call_expression":
	default:
		return v.content
	}
	recorded := slices.ContainsFunc(v.deps, func(d analysis.Dependency) bool {
		class, _ := parse.LogDataClass(requestKey(d))
		return class != "" && d.Source.Kind == "input_source"
	})
	if v.content != parse.ContentUnstated || len(v.configuration) > 0 || recorded {
		return v.content
	}
	return parse.ContentUnknown
}

// requestFacts are properties of a request that hold no text which a client
// keeps secret. The address is not one of them: its query can hold a token.
var requestFacts = map[string]bool{"method": true, "path": true, "ip": true, "ips": true, "protocol": true, "secure": true, "xhr": true, "hostname": true, "httpVersion": true}

// callContent returns the content state of the result of a call that is not
// followed. joined is the state of the arguments and the receiver together.
func (f *flow) callContent(call, fn *sitter.Node, values []value, joined parse.Content) parse.Content {
	arguments := parse.ContentKnown
	for _, v := range values {
		arguments = max(arguments, v.content)
	}
	if f.configuredContentCall(call, fn) {
		switch fn.Utf8Text(f.module.src) {
		case "String", "JSON.stringify":
			return arguments
		}
		return max(joined, parse.ContentKnown)
	}
	if f.set != nil && f.independentCall(call) {
		switch f.set.callResolution(f.module, call).Receiver {
		case "builtin:Date", "builtin:Date#instance":
			return parse.ContentKnown
		case "builtin:Math":
			return arguments
		}
	}
	if fn.Kind() == "member_expression" && joined == parse.ContentKnown && !slices.ContainsFunc(argumentNodes(call), isFunctionNode) {
		return parse.ContentKnown // a method of known text
	}
	return parse.ContentUnknown
}

// loggerGiven reports whether a logger of a module is made with values that are
// not known and that each of its lines writes: child({...}) of pino and winston,
// base and mixin of pino, and defaultMeta of winston.
func (s *moduleSet) loggerGiven(m *sourceModule, n *sitter.Node, depth int) bool {
	n = unwrapTS(n)
	if n == nil || depth > 4 {
		return n != nil
	}
	if n.Kind() == "identifier" {
		name := n.Utf8Text(m.src)
		if imp, ok := m.imports[name]; ok && topVariable(m, name) == nil {
			target := s.importModule(m, imp.module)
			switch {
			case target == nil || imp.name == "*":
				return false
			case imp.name == "default":
				return s.loggerGiven(target, defaultExport(target), depth+1)
			}
			m, name = target, imp.name
		}
		return s.loggerGiven(m, topVariable(m, name), depth+1)
	}
	if n.Kind() != "call_expression" {
		return false
	}
	args := argumentNodes(n)
	if fn := n.ChildByFieldName("function"); fn.Kind() == "member_expression" && memberName(m, fn) == "child" {
		return len(args) > 0 && !m.plain(args[0], m.knownName) || s.loggerGiven(m, fn.ChildByFieldName("object"), depth+1)
	}
	if len(args) == 0 {
		return false
	}
	options := unwrapTS(args[0])
	if options.Kind() == "identifier" {
		options = unwrapTS(topConstInitializer(m, options.Utf8Text(m.src)))
	}
	if options == nil || options.Kind() != "object" {
		return options == nil || options.Kind() != "call_expression" // pino(pino.destination(1)) has no options
	}
	for i := uint(0); i < options.NamedChildCount(); i++ {
		c := options.NamedChild(i)
		name := c.Utf8Text(m.src)
		if c.Kind() == "pair" {
			name = strings.Trim(c.ChildByFieldName("key").Utf8Text(m.src), "'\"")
		}
		switch {
		case c.Kind() == "comment":
		case c.Kind() == "spread_element", strings.HasPrefix(name, "mixin"):
			return true
		case name == "base" || name == "defaultMeta":
			if c.Kind() != "pair" || !m.plain(c.ChildByFieldName("value"), m.knownName) {
				return true
			}
		}
	}
	return false
}
