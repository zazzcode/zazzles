package langpy

import (
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// HTML that a function returns which the project does not call: a middleware, a hook, an
// error handler, in any framework. In a route every value from outside counts. Here most
// functions that return markup are helpers, such as def badge(name), so the markup has to
// hold a value that is read from a request. What the caller does with the text was not
// read, and the record says so (analysis.ReturnedTextGap).

var (
	// requestStep is a name of a request with a step after it: request.args, self.request.GET,
	// http_request.get('x'). It must not stand in a text.
	requestStep = regexp.MustCompile(`(?i)(?:^|[^\w'"])(?:\w*_)?req(?:uest)?(?:\(\))?\s*[.\[]`)
	// requestEnd is an expression that ends with the name of a request: req, event.request,
	// ctx.get_request(). The step after it is another projection.
	requestEnd = regexp.MustCompile(`(?i)(?:^|\.|_)req(?:uest)?(?:\(\))?$`)
	// requestType is the type of a parameter that holds a request: Request, web.Request,
	// Optional[HttpRequest].
	requestType = regexp.MustCompile(`Request\W*$`)
	// requestWord and markupStart find the functions that can return such a text.
	requestWord = regexp.MustCompile(`(?i)(?:\b|_)req(?:uest)?\b|Request\b`)
	markupStart = regexp.MustCompile(`<[a-zA-Z!]`)
)

// fromRequest reports a value that is read from a request: one of the request of a known
// form, or a step below a name that says request. A parameter by itself is none.
func fromRequest(d pythonDep) bool {
	if d.dep.Source.Kind != "input_source" || d.container == "session" {
		return false
	}
	if d.container != generalContainer {
		return true
	}
	text := d.dep.Source.Text
	if requestStep.MatchString(text) {
		return true // request.path, self.request.GET
	}
	name, typ, _ := strings.Cut(text, ":")
	name, _, _ = strings.Cut(name, "=")
	typ, _, _ = strings.Cut(typ, "=")
	request := requestEnd.MatchString(strings.TrimSpace(name)) || requestType.MatchString(typ)
	for _, t := range d.dep.Transfers {
		if t.Kind != "field_projection" {
			continue
		}
		if request || requestStep.MatchString(t.Text) {
			return true
		}
		request = requestEnd.MatchString(t.Text)
	}
	return false
}

// holdsRequest reports a text with markup that holds a value read from a request, which no
// escape or conversion made safe on the way.
func holdsRequest(v pythonValue) bool {
	var read []pythonDep
	for _, d := range v.deps {
		switch d.protection {
		case "encoded", "text_encoded", "sanitized", "numeric", "non_content":
			continue
		}
		if fromRequest(d) {
			read = append(read, d)
		}
	}
	return hasMarkup(pythonValue{deps: read})
}

// answers reports a text with markup that a route or a function returns and that can be
// its response.
func (f *pythonFlow) answers(v pythonValue) bool {
	if f.route.function == nil {
		return fromOutside(v) && hasMarkup(v)
	}
	return holdsRequest(v)
}

// returnedText adds to a text that such a function returns that its use was not read.
func (f *pythonFlow) returnedText(v pythonValue, expr *sitter.Node) pythonValue {
	if f.route.function != nil {
		v.gaps = append(v.gaps[:len(v.gaps):len(v.gaps)], analysis.ReturnedTextGap(parse.Span(f.module.file, expr)))
	}
	return v
}

// returnsMarkup finds the functions that lead to markup and to the name of a request, both
// in their own text or in that of a function that they call. Only these can return a text
// that holdsRequest, so a project with thousands of helpers for markup costs nothing.
func (s *pythonSet) returnsMarkup() (markup, request map[string]bool) {
	markup, request = map[string]bool{}, map[string]bool{}
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || testCode(file) || m.tree.RootNode().HasError() {
			continue
		}
		var alias *regexp.Regexp // from flask import request as rq
		for name, imp := range m.imports {
			if imp.name == "request" && name != imp.name {
				alias = regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`)
			}
		}
		reads := func(text []byte) bool { return requestWord.Match(text) || alias != nil && alias.Match(text) }
		tags, names := markupStart.Match(m.src), reads(m.src)
		if !tags && !names {
			continue
		}
		s.walkModule("finding functions that return markup", m, func(n *sitter.Node) {
			if n.Kind() != "function_definition" {
				return
			}
			text, key := m.src[n.StartByte():n.EndByte()], pythonDefinition{m, n}.key()
			if tags && markupStart.Match(text) {
				markup[key] = true
			}
			if names && reads(text) {
				request[key] = true
			}
		})
	}
	return markup, request
}

// inRoute reports a returned text whose values an HTML record of a route holds: the route
// returns what this function gives it, so the place of its record is another one.
func (p *recordPicker) inRoute(f foundRecord) bool {
	for _, uses := range p.existing {
		if slices.ContainsFunc(uses, func(e analysis.CandidateUse) bool { return e.Kind == f.use.Kind && carries(e, f) }) {
			return true
		}
	}
	return false
}
