package langpy

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// destinationStartFacts records what the call of a redirect itself shows about the start of
// its destination: the fixed text before a value, or that the destination is the full address
// of the request. The judge reads both the same way for every language.
func (f *pythonFlow) destinationStartFacts(call *sitter.Node, q string) []analysis.Evidence {
	m := f.module
	var arg *sitter.Node
	if args := call.ChildByFieldName("arguments"); args != nil {
		for i := uint(0); i < args.NamedChildCount() && arg == nil; i++ {
			switch c := args.NamedChild(i); c.Kind() {
			case "keyword_argument", "comment":
			case "list_splat", "dictionary_splat":
				return nil
			default:
				arg = c
			}
		}
	}
	if arg == nil {
		row, _ := analysispacks.PythonRedirects.Get(q)
		arg = pyKeywordIn(m, call, row.Keyword)
	}
	if arg == nil {
		return nil
	}
	if prefix := pyTextBeforeValue(m, arg); prefix != "" {
		if e, ok := analysispacks.LiteralStartEvidence(m.evidence("redirect_operand", arg), 0, prefix); ok {
			return []analysis.Evidence{e}
		}
	}
	if own := f.ownAddress(arg, 0); own != nil {
		return []analysis.Evidence{m.evidence(analysispacks.DestinationOwnAddress, own)}
	}
	return nil
}

// pyTextBeforeValue is the fixed text that an expression writes before its first value: the
// start of a formatted string, of a concatenation or of a text with a placeholder.
func pyTextBeforeValue(m *pythonModule, n *sitter.Node) string {
	for n != nil && n.Kind() == "parenthesized_expression" && n.NamedChildCount() == 1 {
		n = n.NamedChild(0)
	}
	if n == nil {
		return ""
	}
	switch n.Kind() {
	case "string":
		// Only a formatted string has a value after its first text.
		if n.ChildCount() < 4 || n.Child(1).Kind() != "string_content" || n.Child(2).Kind() != "interpolation" {
			return ""
		}
		if text := pyText(m, n.Child(1)); !strings.ContainsAny(text, "{}") {
			return text
		}
	case "binary_operator":
		left, op := n.ChildByFieldName("left"), pyText(m, n.ChildByFieldName("operator"))
		for left != nil && left.Kind() == "parenthesized_expression" && left.NamedChildCount() == 1 {
			left = left.NamedChild(0)
		}
		if left == nil {
			return ""
		}
		if op == "+" && left.Kind() != "string" {
			return pyTextBeforeValue(m, left)
		}
		if left.Kind() != "string" || left.ChildCount() != 3 || left.Child(1).Kind() != "string_content" {
			return ""
		}
		text := pyText(m, left.Child(1))
		switch op {
		case "+":
			return text
		case "%":
			if before, _, found := strings.Cut(text, "%"); found {
				return before
			}
		}
	}
	return ""
}

// ownAddress returns the place where a destination reads the full address of the request,
// with its scheme and host: an attribute of the request object, also as text, and also through
// method calls that cannot replace the scheme or the host. Anything else gives nil.
func (f *pythonFlow) ownAddress(n *sitter.Node, depth int) *sitter.Node {
	m := f.module
	if n == nil || depth > 4 {
		return nil
	}
	switch n.Kind() {
	case "parenthesized_expression":
		if n.NamedChildCount() == 1 {
			return f.ownAddress(n.NamedChild(0), depth+1)
		}
	case "attribute":
		switch pyText(m, n.ChildByFieldName("attribute")) {
		case "url", "base_url", "url_root", "host_url":
			if f.requestObject(n.ChildByFieldName("object")) {
				return n
			}
		}
	case "call":
		fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
		if fn == nil || args == nil {
			return nil
		}
		if fn.Kind() == "identifier" && pyText(m, fn) == "str" && args.NamedChildCount() == 1 && m.funcs["str"] == nil && m.vars["str"] == nil {
			return f.ownAddress(args.NamedChild(0), depth+1)
		}
		if fn.Kind() != "attribute" {
			return nil
		}
		if pyText(m, fn.ChildByFieldName("attribute")) == "build_absolute_uri" && args.NamedChildCount() == 0 && f.requestObject(fn.ChildByFieldName("object")) {
			return n
		}
		for i := uint(0); i < args.NamedChildCount(); i++ {
			if !pyKeepsOrigin(m, args.NamedChild(i)) {
				return nil
			}
		}
		return f.ownAddress(fn.ChildByFieldName("object"), depth+1)
	}
	return nil
}

// pyKeepsOrigin reports an argument with which a method of an address cannot replace its
// scheme or host: a part after the host by name, a number, or a fixed text that is not, and
// does not hold, a separator of the parts before the path.
func pyKeepsOrigin(m *pythonModule, arg *sitter.Node) bool {
	switch arg.Kind() {
	case "keyword_argument":
		switch pyText(m, arg.ChildByFieldName("name")) {
		case "path", "query", "fragment":
			return true
		}
	case "integer":
		return true
	case "string":
		if arg.ChildCount() != 3 || arg.Child(1).Kind() != "string_content" {
			return false
		}
		text := pyText(m, arg.Child(1))
		return text != "/" && text != "." && !strings.ContainsAny(text, ":\\@{") && !strings.Contains(text, "//")
	}
	return false
}

// requestObject reports a name that holds the request object of the framework.
func (f *pythonFlow) requestObject(obj *sitter.Node) bool {
	m := f.module
	if obj == nil || obj.Kind() != "identifier" {
		return false
	}
	name := pyText(m, obj)
	if f.qualified(name) == "flask.request" || f.env[name].binding == "flask_request" {
		return true
	}
	// A parameter of the running function whose type is the request class of a framework.
	if f.route.fn == nil {
		return false
	}
	params := f.route.fn.ChildByFieldName("parameters")
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		if p.Kind() != "typed_parameter" || p.NamedChildCount() == 0 || pyText(m, p.NamedChild(0)) != name {
			continue
		}
		switch f.qualified(pyText(m, p.ChildByFieldName("type"))) {
		case "fastapi.Request", "starlette.requests.Request", "fastapi.requests.Request", "flask.Request", "quart.Request":
			return true
		}
	}
	return false
}
