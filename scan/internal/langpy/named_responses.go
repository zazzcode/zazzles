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
	redirectWord = regexp.MustCompile(`(?i)redirect`)
	// asksAboutRedirect are names that only say something about a redirect: is_redirect, allow_redirects.
	asksAboutRedirect = regexp.MustCompile(`(?i)^(is|has|allow|follow|get|max|validate|check|safe|no|on|handle)_?redirect|redirect_?(uri|url|to|slashes)?s$|redirect_?ur[il]$|middleware|error|exception`)
	responseName      = regexp.MustCompile(`(?i)^(html|html_?response|\w*html\w*response|response|make_response)$`)
	otherContent      = regexp.MustCompile(`(?i)json|text/plain|octet-stream`)
	markup            = regexp.MustCompile(`<[a-zA-Z!][^<]*`)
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
	if !redirectWord.MatchString(last) || asksAboutRedirect.MatchString(last) || f.knownRedirect(f.qualified(name)) || !f.packageCall(n, fn, object, method, receiver) {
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
	if !responseName.MatchString(name[strings.LastIndexByte(name, '.')+1:]) || !f.packageCall(n, fn, object, method, receiver) {
		return pythonValue{}, false
	}
	if otherContent.MatchString(pyText(f.module, n)) {
		return pythonValue{rendered: true, binding: "non_html"}, true
	}
	if fromOutside(all) && (strings.Contains(strings.ToLower(name), "html") || hasMarkup(all)) {
		f.recordXSS(f.module.evidence(namedHTMLKind, n), all, "html_text", nil)
	}
	all.rendered = true
	return all, true
}

// namedHTMLKind is the sink of HTML in a route whose framework is not known.
const namedHTMLKind = "html_markup"

// hasMarkup reports a text that was built with HTML markup.
func hasMarkup(v pythonValue) bool {
	for _, d := range v.deps {
		for _, t := range d.dep.Transfers {
			if markup.MatchString(t.Text) {
				return true
			}
		}
	}
	return false
}
