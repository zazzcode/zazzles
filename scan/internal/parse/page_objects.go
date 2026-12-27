package parse

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// ScopeValues lists what the code of a function or a file assigns to each of its variables. A page
// call asks for the call that made its object, so a scope is walked once and not for every call.
type ScopeValues struct {
	scopes map[scopePlace]map[string][]*sitter.Node
}

type scopePlace struct {
	file       string
	start, end uint
}

// Given returns the values that the scope assigns to a variable, in the order of the code. assigned
// reads one node of the language: the variable and its value, or "" for any other node.
func (s *ScopeValues) Given(file string, scope *sitter.Node, name string, assigned func(*sitter.Node) (string, *sitter.Node)) []*sitter.Node {
	key := scopePlace{file, scope.StartByte(), scope.EndByte()}
	names, known := s.scopes[key]
	if !known {
		names = map[string][]*sitter.Node{}
		var walk func(*sitter.Node)
		walk = func(n *sitter.Node) {
			if variable, v := assigned(n); variable != "" && v != nil {
				names[variable] = append(names[variable], v)
			}
			for i := uint(0); i < n.NamedChildCount(); i++ {
				walk(n.NamedChild(i))
			}
		}
		walk(scope)
		if s.scopes == nil {
			s.scopes = map[scopePlace]map[string][]*sitter.Node{}
		}
		s.scopes[key] = names
	}
	return names[name]
}

// LastBefore is the start of the last of these values before a place, or 0. What was set on the
// object that the variable had before is not set on the new one.
func LastBefore(given []*sitter.Node, at uint) (last uint) {
	for _, v := range given {
		if v.StartByte() < at {
			last = max(last, v.StartByte())
		}
	}
	return last
}

// pageOf are the kinds of evidence that say which page a call names and what sets the page up.
var pageOf = []string{analysis.TemplateSource, analysis.TemplateSetting, "helper_definition", "package_import", PageCallKind, PageNameCallKind}

// settlePageCalls gives one value one record when the result of a page call reaches an output that
// has its own record, as in res.send(show('list', { q })) or body = show(...); return body. The
// output stands for the finding, because the response is certain there, and it gets the page: the
// questions of the page call are then asked for the output. An output of several page calls gets
// the page of each. The page call keeps only the values that no such output has. Where a value is set
// on the object of a page and a later call shows that page, the later call has the value. The rule
// reads the records alone, so it is the same for every language.
func settlePageCalls(report *analysis.AnalysisReport) {
	gone := map[int]bool{}
	pages := make([]string, len(report.Uses)) // the page that the reader gave a record
	for i, u := range report.Uses {
		if at := slices.IndexFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == analysis.TemplateSource }); at >= 0 {
			pages[i] = u.Context[at].Span.File
		}
	}
	back := slices.DeleteFunc(slices.Clone(report.Uses), func(u analysis.CandidateUse) bool { return !held(&u) })
	for i := range report.Uses {
		call := &report.Uses[i]
		if call.Sink.Kind != analysis.TemplateRender || call.XSS == nil || earlier(call) {
			continue // the record of one earlier value stands beside the output, which can have more of them
		}
		written := ValueOrigins{}
		for j := range report.Uses {
			out := &report.Uses[j]
			if i == j || gone[j] || out.Kind != "xss_candidate" || out.XSS == nil || out.EntryID != call.EntryID || out.InvocationContextID != call.InvocationContextID {
				continue
			}
			// A second record of this call, for the values that are held back, is no later call.
			later := out.Sink.Kind == analysis.TemplateRender && pages[j] == pages[i] && out.Sink.Span != call.Sink.Span
			if !later && (pages[j] != "" || out.XSS.ContentType == "unknown") {
				continue
			}
			through := throughCall(out, call)
			if !slices.ContainsFunc(call.Dependencies, through.Has) {
				continue
			}
			// The output has the values of all its calls. With the page, the model would be asked also about a
			// value that this call or another one holds back, so the two are not joined.
			if !held(call) && slices.ContainsFunc(back, func(u analysis.CandidateUse) bool {
				return u.EntryID == call.EntryID && u.InvocationContextID == call.InvocationContextID && slices.ContainsFunc(u.Dependencies, throughCall(out, &u).Has)
			}) {
				continue
			}
			for origin := range through {
				written[origin] = true
			}
			// An output that escapes what the call gives needs no page, and a page about which nothing
			// is asked would only take away what the output can answer without it.
			if !later && out.XSS.Protection == "unknown" && !held(call) {
				showPage(out, call)
			}
		}
		if len(written) == 0 {
			continue
		}
		call.Dependencies = slices.DeleteFunc(slices.Clone(call.Dependencies), written.Has)
		gone[i] = len(call.Dependencies) == 0
	}
	if len(gone) == 0 {
		return
	}
	kept := report.Uses[:0:0]
	for i, u := range report.Uses {
		if !gone[i] {
			kept = append(kept, u)
		}
	}
	report.Uses = kept
}

// throughCall returns the values that an output gets through a page call. The call can be the whole output. Where
// the reader took the result for the arguments, as for a static call of PHP, the output says nothing of the page,
// and both records stay.
func throughCall(out, call *analysis.CandidateUse) ValueOrigins {
	whole := out.Sink.Span == call.Sink.Span && out.XSS.Protection == "unknown"
	through := ValueOrigins{}
	for _, d := range out.Dependencies {
		if whole || slices.ContainsFunc(d.Transfers, func(t analysis.Evidence) bool { return t.Span == call.Sink.Span }) {
			through.Add(d)
		}
	}
	return through
}

// held reports a record whose values are not certain to reach the page: nothing is asked about them, or only in
// their own record.
func held(u *analysis.CandidateUse) bool {
	return slices.ContainsFunc(u.Gaps, analysis.NothingToAsk) || earlier(u)
}

func earlier(u *analysis.CandidateUse) bool {
	_, _, ok := analysis.EarlierValue(*u)
	return ok
}

// showPage adds the page of a call to the record of an output, and the code that names the page: a
// decorator or the like, or else the call. Of a render that the reader knows, nobody has to ask
// whether it is one.
func showPage(out, call *analysis.CandidateUse) {
	context, shown := slices.Clone(out.Context), slices.Clone(call.Context)
	if call.XSS.ContentType == "unknown" && !slices.ContainsFunc(shown, func(e analysis.Evidence) bool { return e.Kind == PageCallKind }) {
		named := call.Sink
		named.Kind = PageCallKind
		shown = append(shown, named)
	}
	for _, e := range shown {
		if slices.Contains(pageOf, e.Kind) && !InContext(context, e) {
			context = append(context, e)
		}
	}
	out.Context = context
}
