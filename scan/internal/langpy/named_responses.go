package langpy

import (
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Redirects and HTML of a framework that no reader knows. A redirect is known by its name.
// HTML is a text with markup that the handler returns or gives to a response.

var (
	// redirectWord is the name rule of a redirect. A name that only says something about a
	// redirect, such as is_redirect(url), is left to the question about the operation.
	redirectWord = regexp.MustCompile(`(?i)redirect`)
	responseName = regexp.MustCompile(`(?i)^(html|html_?response|\w*html\w*response|response|make_response)$`)
	// otherMedia is a string literal that is, as a whole, a media type of a response that is
	// not HTML: 'application/json', 'application/problem+json; charset=utf-8', 'text/plain'.
	// A literal that holds markup or other words, such as '<script type="application/ld+json">'
	// or 'JSON: <b>', says nothing about the response.
	otherMedia = regexp.MustCompile(`(?i)^\s*[\w.-]+/[\w.+-]*(json|plain|octet-stream)\s*(;[^<>]*)?$`)
	// bodyKeyword is the name of a keyword that holds the text of a response.
	bodyKeyword = regexp.MustCompile(`^(body|content|text|data|html)$`)
	// serializer is the name of a call that returns JSON: json.dumps, jsonify.
	serializer = regexp.MustCompile(`(?i)json`)
	markup     = regexp.MustCompile(`<[a-zA-Z!][^<]*`)
	// stringLiteral is a string literal of Python, with or without a prefix.
	stringLiteral = regexp.MustCompile(`(?s)'''.*?'''|""".*?"""|'(?:[^'\\\n]|\\.)*'|"(?:[^"\\\n]|\\.)*"`)
)

// packageCall reports a call whose code is not in the project. A function or a method of
// the project is read instead.
func (f *pythonFlow) packageCall(n, fn, object *sitter.Node, method string, receiver pythonValue) bool {
	if d, ok := f.set.definition(f.module, fn); ok && d.node != nil {
		return false
	}
	if object == nil {
		_, local := f.env[pyText(f.module, fn)]
		return !local && f.qualified(pyText(f.module, fn)) != ""
	}
	if receiver.methods[method] != nil {
		return false
	}
	return receiver.binding != ownerBinding || f.route.owner != nil && f.route.owner.outside && !f.route.owner.names[method]
}

// namedRedirect records redirect(url) of any package.
func (f *pythonFlow) namedRedirect(n, fn, object *sitter.Node, method string, receiver pythonValue, nodes []*sitter.Node, values []pythonValue, kwNodes []*sitter.Node, kwValues []pythonValue) {
	name := pyText(f.module, fn)
	last := name[strings.LastIndexByte(name, '.')+1:]
	if !redirectWord.MatchString(last) || f.knownRedirect(f.qualified(name)) || standardName(f.qualified(name)) || !f.packageCall(n, fn, object, method, receiver) {
		return
	}
	var destination pythonValue
	if len(values) > 0 {
		destination = values[0]
	}
	for _, key := range []string{"url", "location", "to"} {
		if keyword, value := pythonKeywordValue(f.module, n, kwNodes, kwValues, key); keyword != nil {
			destination = value
		}
	}
	if !fromOutside(destination) {
		return
	}
	destination.gaps = append(slices.Clone(destination.gaps), analysis.OperationFromNameGap(name, parse.Span(f.module.file, fn)))
	f.pythonInterpreter(n, name, fn, destination, "redirect", analysispacks.NamedRedirectContract)
}

func fromOutside(v pythonValue) bool {
	return slices.ContainsFunc(v.deps, func(d pythonDep) bool { return d.dep.Source.Kind == "input_source" })
}

// namedHTML records html(text) and Response(text) of a package, in a route whose
// framework is not known. It returns the response.
func (f *pythonFlow) namedHTML(n, fn, object *sitter.Node, method string, receiver pythonValue, values []pythonValue, all pythonValue) (pythonValue, bool) {
	if !f.general() || f.route.function != nil {
		return pythonValue{}, false
	}
	name := pyText(f.module, fn)
	if !responseName.MatchString(name[strings.LastIndexByte(name, '.')+1:]) || standardName(f.qualified(name)) || !f.packageCall(n, fn, object, method, receiver) {
		return pythonValue{}, false
	}
	if f.otherContent(n, bodyArguments(f.module, n)...) {
		return pythonValue{rendered: true, binding: "non_html"}, true
	}
	if fromOutside(all) && (strings.Contains(strings.ToLower(name), "html") || hasMarkup(all)) {
		f.recordXSS(f.module.evidence(namedHTMLKind, n), all, "html_text", nil)
	}
	all.rendered = true
	return all, true
}

// otherContent reports a response that says it is not HTML: a string literal of n names a
// media type such as application/json or text/plain, or one of the whole texts is what a
// call such as json.dumps or jsonify returned. A name of a variable says nothing: user_json
// can hold markup, and markup around json.dumps(value) is still HTML.
func (f *pythonFlow) otherContent(n *sitter.Node, whole ...*sitter.Node) bool {
	found := false
	pyWalk(n, func(c *sitter.Node) {
		found = found || c.Kind() == "string_content" && otherMedia.MatchString(pyText(f.module, c))
	})
	for _, w := range whole {
		for w != nil && (w.Kind() == "parenthesized_expression" || w.Kind() == "await") {
			w = w.NamedChild(0)
		}
		if found || w == nil || w.Kind() != "call" {
			continue
		}
		name := pyText(f.module, w.ChildByFieldName("function"))
		found = serializer.MatchString(name[strings.LastIndexByte(name, '.')+1:]) || serializer.MatchString(f.qualified(name))
	}
	return found
}

// bodyArguments returns the arguments of a response call that can be its text: the
// positional ones, and a keyword that names a body. A header or a status made by a call
// with json in its name says nothing about the text.
func bodyArguments(m *pythonModule, n *sitter.Node) []*sitter.Node {
	var out []*sitter.Node
	if a := pyField(n, "arguments"); a != nil {
		for i := uint(0); i < a.NamedChildCount(); i++ {
			c := a.NamedChild(i)
			if c.Kind() == "keyword_argument" {
				if !bodyKeyword.MatchString(pyText(m, c.ChildByFieldName("name"))) {
					continue
				}
				c = c.ChildByFieldName("value")
			}
			out = append(out, c)
		}
	}
	return out
}

// namedHTMLKind is the sink of HTML in a route whose framework is not known.
const namedHTMLKind = "html_markup"

// hasMarkup reports a text that was built with HTML markup: a string literal of a step
// on its way holds a tag. A comparison such as len(n)<limit is no markup.
func hasMarkup(v pythonValue) bool {
	for _, d := range v.deps {
		for _, t := range d.dep.Transfers {
			for _, literal := range stringLiteral.FindAllString(t.Text, -1) {
				if markup.MatchString(literal) {
					return true
				}
			}
		}
	}
	return false
}

// returnsData reports a returned dictionary: frameworks send it as JSON, not as HTML.
func returnsData(expr *sitter.Node) bool {
	for expr != nil && expr.Kind() == "parenthesized_expression" {
		expr = expr.NamedChild(0)
	}
	return expr != nil && (expr.Kind() == "dictionary" || expr.Kind() == "dictionary_comprehension")
}
