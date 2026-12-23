package langjs

import (
	"maps"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// claimBody is the body of the function of a function entry, for the claim of one record.
type claimBody struct {
	m     *sourceModule
	fn    *sitter.Node
	body  *sitter.Node
	shown analysis.Evidence // the body in the context of the record
}

// functionBody returns the body of the function that the project does not call, as the
// handler of a route is the body that a claim reads. It returns nil for every other entry,
// and when a statement of the body is not understood (controlContextAnchored): such a
// record keeps its missing control flow, so no answer makes it a finding.
func (s *moduleSet) functionBody(u *analysis.CandidateUse, entry analysis.EntryPoint, covered func(*analysis.CandidateUse, analysis.Gap) bool) *claimBody {
	m := s.modules[entry.Location.Span.File]
	if entry.Kind != analysis.FunctionEntryKind || m == nil {
		return nil
	}
	fn := parse.NodeAt(m.tree.RootNode(), entry.Location.Span.StartByte, entry.Location.Span.EndByte)
	if fn == nil || fn.ChildByFieldName("body") == nil {
		return nil
	}
	b := &claimBody{m: m, fn: fn, body: fn.ChildByFieldName("body")}
	at := parse.Span(m.file, b.body)
	for _, e := range u.Context {
		if e.Kind != "invoked_callable" || e.Span != at {
			continue
		}
		b.shown = e
		_, missing := controlContextAnchored(m, b.body, claimAnchors(u))
		for _, g := range missing {
			if covered == nil || !covered(u, g) {
				return nil
			}
		}
		return b
	}
	return nil
}

// helpers follows the value of the operation into the calls of the function, as the chain of
// a route does for its handler: the code of each function of the project that gets it, and a
// gap for each call whose code is not known.
func (b *claimBody) helpers(s *moduleSet, u *analysis.CandidateUse) ([]analysis.Evidence, []analysis.Gap) {
	names := map[string]bool{}
	var fields []string
	for _, d := range u.Dependencies {
		for _, name := range parse.CommandDepNames(d) {
			names[name] = true
		}
		for _, e := range d.Transfers {
			if e.Kind == "property_read" { // m.data.dir of the parameter m
				fields = append(fields, e.Text)
			}
		}
	}
	var gaps []analysis.Gap
	for _, name := range slices.Sorted(maps.Keys(names)) {
		gaps = append(gaps, s.inputHelperGaps(b.m, b.body, name, fields)...)
	}
	var code []analysis.Evidence
	s.inputHelpers(b.m, b.body, &code, map[string]bool{}, 0, names)
	// The identifier of a record covers its context: code that it shows is not added again.
	code = slices.DeleteFunc(code, func(e analysis.Evidence) bool {
		return slices.ContainsFunc(u.Context, func(shown analysis.Evidence) bool { return within(e.Span, shown.Span) })
	})
	return code, parse.DedupeGaps(gaps)
}

// holds reports a gap inside the body. The control flow of the body says nothing about a
// statement of another function.
func (b *claimBody) holds(g analysis.Gap) bool {
	return within(g.At, b.shown.Span)
}
