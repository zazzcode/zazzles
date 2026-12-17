package langpy

import (
	"regexp"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A request through a client object, such as requests.Session().get(url) or
// client.get(url), is known by two names: that of the method and that of what made the
// client. No package is named here. The record says that the operation is taken from its
// name (analysis.OperationFromNameGap), and the model sees the line that makes the client.

// clientMethods send a request. The value is the position of the URL.
var clientMethods = map[string]int{"get": 0, "post": 0, "put": 0, "patch": 0, "delete": 0, "head": 0, "options": 0, "fetch": 0, "urlopen": 0, "open": 0, "urlretrieve": 0, "ws_connect": 0,
	"request": 1, "stream": 1}

var (
	clientWord = regexp.MustCompile(`(?i)http|requests|urllib|fetch`)
	// notAClient are classes and modules of a server that have such a word in their name.
	notAClient = regexp.MustCompile(`(?i)response|request$|cookie|header|error|exception|status|querydict|\.parse\.|^(flask|django|starlette|fastapi|werkzeug)\.`)
	// connectionClass takes the host itself: http.client.HTTPConnection(host).
	connectionClass = regexp.MustCompile(`(?i)http\w*connection$`)
)

func clientName(q string) bool { return clientWord.MatchString(q) && !notAClient.MatchString(q) }

// clientCall records a request of a client when a value from outside selects its URL.
func (f *pythonFlow) clientCall(n, fn *sitter.Node, q, method string, object *sitter.Node, nodes []*sitter.Node, values []pythonValue, kwNodes []*sitter.Node, kwValues []pythonValue) {
	m := f.module
	position, sends := clientMethods[method]
	var made []analysis.Evidence
	keys := []string{"url"}
	switch {
	case f.outbound(q):
		return
	case q != "" && connectionClass.MatchString(q) && clientName(q):
		position, keys = 0, []string{"host"}
	case q != "" && clientName(q) && pyKeywordIn(m, n, "base_url") != nil:
		position, keys = len(nodes), []string{"base_url"}
	case !sends || object == nil:
		return
	case q != "" && !strings.Contains(q, "("):
		if !clientName(q) {
			return
		}
	default:
		var ok bool
		if made, ok = f.clientMaker(object, 0); !ok {
			return
		}
	}
	if position == 1 && len(nodes) == 1 {
		position = 0 // stream(url)
	}
	var destination pythonValue
	if position < len(values) {
		destination = values[position]
	}
	for _, key := range keys {
		if keyword, value := pythonKeywordValue(m, n, kwNodes, kwValues, key); keyword != nil {
			destination = value
		}
	}
	if !fromOutside(destination) {
		return
	}
	f.namedSSRF(n, pyText(m, fn), fn, destination, made)
}

// clientMaker finds the line that makes a client and reports whether its name says that it
// sends requests: a call, a local name, a name of a with block, a typed parameter, a
// module value, also of another file, or a field that the class sets.
func (f *pythonFlow) clientMaker(object *sitter.Node, depth int) ([]analysis.Evidence, bool) {
	m := f.module
	if object == nil || depth > 3 {
		return nil, false
	}
	evidence := func(in *pythonModule, at, name *sitter.Node) ([]analysis.Evidence, bool) {
		if name == nil {
			return nil, false
		}
		q := f.set.qualified(in, pyText(in, name))
		if q == "" && in == m {
			q = f.qualified(pyText(in, name)) // an import inside of the function
		}
		if !clientName(q) {
			return nil, false
		}
		return []analysis.Evidence{in.evidence("sink_binding", at)}, true
	}
	maker := func(in *pythonModule, value *sitter.Node) ([]analysis.Evidence, bool) {
		if value != nil && value.Kind() == "call" {
			return evidence(in, value, value.ChildByFieldName("function"))
		}
		return nil, false
	}
	switch object.Kind() {
	case "parenthesized_expression", "await":
		return f.clientMaker(object.NamedChild(0), depth+1)
	case "call":
		return maker(m, object)
	case "identifier":
		name := pyText(m, object)
		for p := object.Parent(); p != nil; p = p.Parent() {
			if p.Kind() != "function_definition" {
				continue
			}
			var at *sitter.Node
			typed := false
			pyWalk(p, func(n *sitter.Node) {
				switch n.Kind() {
				case "assignment":
					if left := n.ChildByFieldName("left"); left != nil && pyText(m, left) == name {
						at, typed = n.ChildByFieldName("right"), false
					}
				case "as_pattern":
					if alias := n.ChildByFieldName("alias"); alias != nil && pyText(m, alias) == name {
						at, typed = n.NamedChild(0), false
					}
				case "typed_parameter", "typed_default_parameter":
					if pyText(m, n.NamedChild(0)) == name && at == nil {
						at, typed = n, true
					}
				}
			})
			switch {
			case typed:
				return evidence(m, at, at.ChildByFieldName("type"))
			case at != nil:
				return maker(m, at)
			}
		}
		if target, key := f.set.resolve(m, name, 0); target != nil {
			return maker(target, target.vars[key])
		}
	case "attribute":
		field := pyText(m, object.ChildByFieldName("attribute"))
		if pyText(m, object.ChildByFieldName("object")) != "self" {
			if target, key := f.set.resolve(m, pyText(m, object), 0); target != nil {
				return maker(target, target.vars[key])
			}
			return nil, false
		}
		for p := object.Parent(); p != nil; p = p.Parent() {
			if p.Kind() != "class_definition" {
				continue
			}
			var value *sitter.Node
			pyWalk(p, func(n *sitter.Node) {
				if n.Kind() == "assignment" && pyText(m, n.ChildByFieldName("left")) == "self."+field {
					value = n.ChildByFieldName("right")
				}
			})
			return maker(m, value)
		}
	}
	return nil, false
}
