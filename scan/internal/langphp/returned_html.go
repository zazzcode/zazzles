package langphp

import (
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// HTML that a function returns which the project does not call: a middleware, a hook, an
// error handler, in any framework. Most functions that return markup are helpers, such as
// badge($name), so the markup has to hold a value that is read from a request. What the
// caller does with the text was not read, and the record says so (analysis.ReturnedTextGap).

var (
	// phpRequestStep is the part of a chain that ends with the name of a request:
	// $ctx->request, $event->getRequest(). The step after it is another projection.
	phpRequestStep = regexp.MustCompile(`(?i)->(?:get)?(?:current)?req(?:uest)?(?:\(\))?$`)
	// phpRequestType is the type of a parameter that holds a request: Request,
	// ServerRequestInterface.
	phpRequestType = regexp.MustCompile(`(?i)request(?:interface)?$`)
	// phpFileStep is a method or a field that gives an uploaded file: $request->file('f').
	phpFileStep = regexp.MustCompile(`(?i)->(?:get)?(?:uploaded)?files?\b`)
	// phpRequestText and phpMarkupStart find the functions that can return such a text.
	phpRequestText = regexp.MustCompile(`(?i)\$_(?:GET|POST|REQUEST|COOKIE|FILES|SERVER)\b|req(?:uest)?(?:interface)?\b|\b(?:input|params?)\b`)
	phpMarkupStart = regexp.MustCompile(`<[A-Za-z!/]`)
)

// phpFromRequest reports a value that is read from a request: a superglobal, or a step below
// a name or a type that says request. A parameter by itself is none.
func phpFromRequest(d phpDep) bool {
	if d.dep.Source.Kind != "input_source" {
		return false
	}
	switch d.container {
	case "SERVER":
		return serverKeyOrigin(d.key) != "unknown" // $_SERVER['argv'] is set by who starts the program
	case "http.value":
		// $this->request, request('q') and Input::get('q'), but no public field of a component
		head, _, _ := strings.Cut(d.dep.Source.Text, "(")
		return phpHas(phpWords(head), "request", "req", "input", "param", "params")
	case "parameter", "constructor":
	default:
		return true
	}
	fields := strings.Fields(strings.SplitN(d.dep.Source.Text, "=", 2)[0])
	request := false
	for _, word := range fields {
		if name, ok := strings.CutPrefix(word, "$"); ok {
			words := phpWords(name)
			request = request || len(words) > 0 && phpHas(words[len(words)-1:], "request", "req")
		} else {
			request = request || phpRequestType.MatchString(word)
		}
	}
	for _, t := range d.dep.Transfers {
		if t.Kind != "field_projection" {
			continue
		}
		if request {
			return true
		}
		request = phpRequestStep.MatchString(t.Text)
	}
	return false
}

// phpUploadedFile reports a part of a file that a request brought. The server chooses the
// path of the file, so it is no address: $_FILES['f']['tmp_name'], $request->file('f')->path().
func phpUploadedFile(d phpDep) bool {
	return d.container == "FILES" || d.container == "files" || slices.ContainsFunc(d.dep.Transfers, func(t analysis.Evidence) bool {
		return t.Kind == "field_projection" && phpFileStep.MatchString(t.Text)
	})
}

// holdsRequest reports a value read from a request that no escape or conversion made safe.
func holdsRequest(v phpValue) bool {
	return slices.ContainsFunc(v.deps, func(d phpDep) bool {
		return phpFromRequest(d) && d.protection != "encoded" && d.protection != "numeric" && d.protection != "non_content"
	})
}

// returnsMarkup finds the functions that lead to markup and to a request, both in their own
// text or in that of a function that they call. Only these can return a text that
// holdsRequest, so a project with thousands of helpers for markup costs nothing.
func (s *phpSet) returnsMarkup() map[string]bool {
	markup, request := map[string]bool{}, map[string]bool{}
	uses := s.functionUses()
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || phpTestFile(file) {
			continue
		}
		for _, n := range uses.functions[file] {
			text := m.src[n.StartByte():n.EndByte()]
			if phpMarkupStart.Match(text) {
				markup[phpFunctionPlace(m, n)] = true
			}
			if phpRequestText.Match(text) {
				request[phpFunctionPlace(m, n)] = true
			}
		}
	}
	if len(markup) == 0 || len(request) == 0 {
		return nil
	}
	markup, request = uses.leadTo(markup), uses.leadTo(request)
	for key := range markup {
		if !request[key] {
			delete(markup, key)
		}
	}
	return markup
}
