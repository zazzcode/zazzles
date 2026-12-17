package langphp

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// functionRoots finds the dangerous calls that no entry has reached: in a GraphQL resolver,
// a job, a message handler, a controller whose route is not read. It reads each function
// that the project does not call as an entry of its own (analysis.FunctionEntryKind), and
// keeps a record only for a call that has none yet. A call gets one record, under the
// function nearest to it.
//
// A function is left out when the project calls it and does nothing else with it (its
// callers are read), when the language calls it back, when nothing can reach it (an unused
// private method), and in a file of tests. A function that the project calls, but that the
// flow has not read, comes last: its calls were not followed, or only functions that call
// each other call it.
func (s *phpSet) functionRoots(out *analysis.AnalysisReport, entry string) {
	have := map[string]bool{}
	for _, u := range out.Uses {
		have[phpSinkKey(u)] = true
	}
	first, called := s.rootCandidates(entry)
	r := s.forRoots()
	scratch := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{}, Uses: []analysis.CandidateUse{}, Gaps: []analysis.Gap{}}
	left := 0
	for i, list := range [][]phpFunction{first, called} {
		for _, h := range list {
			if i > 0 && r.run[h.key()] {
				continue
			}
			if len(scratch.Entries) >= analysis.MaxFunctionEntries {
				left++
				continue
			}
			r.rootEntry(scratch, h)
		}
	}
	if left > 0 {
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", Detail: fmt.Sprintf("%d more functions that the project does not call were not read", left), At: analysis.Span{File: s.files[0], StartLine: 1}})
	}
	r.finalizeSymfonyResponses(scratch)
	r.linkStorage(scratch)
	parse.AssembleXSSClaims(scratch)
	s.keepNearest(out, scratch, have)
	s.inputs = r.inputs
}

// forRoots returns the set with a state of its own. What a root stores must not change
// the records of the entries that are read already.
func (s *phpSet) forRoots() *phpSet {
	r := *s
	r.inputs = maps.Clone(s.inputs)
	r.writes, r.sessionWrites, r.storedOnly = maps.Clone(s.writes), maps.Clone(s.sessionWrites), map[string][]string{}
	r.responses, r.doctrine, r.account, r.authzChanges, r.sqlText = map[int]symfonyResponseState{}, newDoctrineStorage(), nil, nil, nil
	r.gaps = nil
	if s.account != nil {
		r.accountState().plain = s.account.plain // read from the files, the same for every entry
	}
	r.run = maps.Clone(s.run)
	if r.run == nil {
		r.run = map[string]bool{}
	}
	return &r
}

func phpSinkKey(u analysis.CandidateUse) string {
	return fmt.Sprintf("%s@%s:%d", u.Kind, u.Sink.Span.File, u.Sink.Span.StartByte)
}

// rootCandidates returns the functions that the project does not call, and those that it
// calls. The second list counts only for a function that the flow has not read.
func (s *phpSet) rootCandidates(entry string) (first, called []phpFunction) {
	uses := s.functionUses()
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || phpTestFile(file) || m.tree.RootNode().HasError() || entry != "" && entry != file {
			continue
		}
		for _, n := range uses.functions[file] {
			if s.handlers[phpFunctionPlace(m, n)] || phpOnlyFields(phpField(n, "body")) {
				continue
			}
			use, h := uses.of(phpFunctionPlace(m, n)), phpFunction{module: m, fn: n}
			if n.Kind() != "function_definition" {
				h.class = s.classAt(m, n)
			}
			name := strings.ToLower(phpText(m, phpField(n, "name")))
			private := firstChildOfKind(n, "visibility_modifier")
			switch {
			case len(use.handed) > 0:
				first = append(first, h)
			case use.callback:
			case name == "__construct": // it is read with the methods of its object
			case private != nil && phpText(m, private) == "private" && !uses.texts[name] && (len(use.calls) == 0 || uses.ring(h.key())):
				// nothing that runs refers to it
			case len(use.calls) > 0:
				called = append(called, h)
			default:
				first = append(first, h)
			}
		}
	}
	return first, called
}

// phpOnlyFields reports the body of a getter or a setter: it reads and sets fields and has
// nothing that can be a dangerous call. A model has many of them.
func phpOnlyFields(n *sitter.Node) bool {
	switch n.Kind() {
	case "compound_statement", "expression_statement", "return_statement", "assignment_expression", "member_access_expression":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if !phpOnlyFields(n.NamedChild(i)) {
				return false
			}
		}
		return true
	case "variable_name", "name", "integer", "boolean", "null", "comment":
		return true
	}
	return false
}

func (s *phpSet) rootEntry(out *analysis.AnalysisReport, h phpFunction) {
	use := s.functionUses().of(h.key())
	location := h.module.lineEvidence("entry_registration", h.fn)
	instance := "php:" + h.module.file + ":" + h.module.hash + ":" + h.name()
	handed := append(slices.Clone(use.handed), s.classMarks(h.class)...)
	id := parse.SnapshotID("entry", location, instance, "function")
	s.outsideEntry(out, analysis.NewFunctionEntry(id, instance, h.name(), location, handed, use.calls), h, "function_called_from_outside")
}

// keepNearest moves the records of new dangerous calls, and their entries, into the report.
func (s *phpSet) keepNearest(out, scratch *analysis.AnalysisReport, have map[string]bool) {
	definition, function := map[string]analysis.Span{}, map[string]analysis.Span{}
	for _, c := range scratch.Callables {
		definition[c.ID] = c.Definition.Span
	}
	for _, b := range scratch.DispatchBindings {
		function[b.EntryID] = definition[b.CallableID]
	}
	// distance is the size of the function when the call stands in it.
	distance := func(u analysis.CandidateUse) int {
		f, at := function[u.EntryID], u.Sink.Span
		if f.File == at.File && f.StartByte <= at.StartByte && at.EndByte <= f.EndByte {
			return f.EndByte - f.StartByte
		}
		return 1 << 30
	}
	nearest := map[string]int{}
	for i, u := range scratch.Uses {
		key := phpSinkKey(u)
		if have[key] || !slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return d.Source.Kind == "input_source" }) {
			continue
		}
		if best, ok := nearest[key]; !ok || distance(u) < distance(scratch.Uses[best]) {
			nearest[key] = i
		}
	}
	kept := map[string]bool{}
	for _, i := range slices.Sorted(maps.Values(nearest)) {
		out.Uses = append(out.Uses, scratch.Uses[i])
		kept[scratch.Uses[i].EntryID] = true
	}
	for _, e := range scratch.Entries {
		if kept[e.ID] {
			e.Function.HandedOver = s.withImports(e.Function.HandedOver)
			out.Entries = append(out.Entries, e)
		}
	}
	for _, r := range scratch.Registrations {
		if kept[r.EntryID] {
			out.Registrations = append(out.Registrations, r)
		}
	}
	callables := map[string]bool{}
	for _, b := range scratch.DispatchBindings {
		if kept[b.EntryID] {
			out.DispatchBindings = append(out.DispatchBindings, b)
			callables[b.CallableID] = true
		}
	}
	for _, c := range scratch.Callables {
		if callables[c.ID] {
			out.Callables = append(out.Callables, c)
		}
	}
	for _, c := range scratch.InvocationContexts {
		if kept[c.EntryID] {
			out.InvocationContexts = append(out.InvocationContexts, c)
		}
	}
}

// keepUnreadAround gives each record the limits around the handler of its entry. The
// families assemble their claims in different ways, and the policy reads the limit here.
func keepUnreadAround(out *analysis.AnalysisReport) {
	limits := map[string][]analysis.Gap{}
	for _, e := range out.Entries {
		for _, g := range e.Gaps {
			if analysis.AroundHandler(g) {
				limits[e.ID] = append(limits[e.ID], g)
			}
		}
	}
	for i := range out.Uses {
		u := &out.Uses[i]
		have := analysis.UnreadAround(*u)
		for _, g := range limits[u.EntryID] {
			if !slices.Contains(have, g) {
				u.Gaps = append(slices.Clip(u.Gaps), g)
			}
		}
	}
}
