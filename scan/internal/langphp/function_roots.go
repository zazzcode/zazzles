package langphp

import (
	"fmt"
	"maps"
	"runtime"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// recordsPerCall is the number of functions that can each give a record at one dangerous
// call. Each has its own callers, so one record says nothing about the values of another.
// Above it, a gap counts the functions that were left out.
const recordsPerCall = 4

// phpRootWork bounds the reading of all roots of a scan together: each root counts one, and
// each function that its flow follows one more. It keeps a library, where almost every
// function is a root, within a few seconds. A gap counts the roots that were left out.
const phpRootWork = 2000

// phpRootHelperWork is the number of functions that the flow of one root follows.
const phpRootHelperWork = 24

// functionRoots finds the dangerous calls that no entry has reached: in a GraphQL resolver,
// a job, a message handler, a controller whose route is not read. It starts at the
// functions that hold a dangerous call (dangerousFunctions) and goes up to those that the
// project does not call. It reads each of these as an entry of its own
// (analysis.FunctionEntryKind), as if its parameters held data from outside.
//
// A function is left out when the project calls it and does nothing else with it (its
// callers are read), when the language calls this closure back, when nothing can reach it
// (an unused private method), and in a file of tests. Some come last and only when no flow
// has read them: a function that the project calls, one that a function of the language
// gets by its name, and a constructor whose class has no object in the project.
func (s *phpSet) functionRoots(out *analysis.AnalysisReport, entry string) {
	holds := s.dangerousFunctions()
	if len(holds) == 0 {
		return
	}
	reach := s.functionUses().leadTo(holds)
	lists := s.rootCandidates(entry, reach)
	r := s.forRoots()
	pick := newRecordPicker(out)
	scratch := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{}, Uses: []analysis.CandidateUse{}, Gaps: []analysis.Gap{}}
	read, left := 0, 0
	var limit analysis.Span
	for phase, list := range lists {
		for _, h := range list {
			if phase > 0 && r.run[h.key()] {
				continue
			}
			if read >= analysis.MaxFunctionEntries || r.rootWork >= phpRootWork {
				if left++; left == 1 {
					limit = parse.Span(h.module.file, h.fn)
				}
				continue
			}
			read++
			r.readSafely(scratch, h, phase, pick)
		}
	}
	r.finalizeSymfonyResponses(scratch)
	r.linkStorage(scratch)
	parse.AssembleXSSClaims(scratch)
	pick.commit(out, scratch, s.withImports)
	if left > 0 {
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", Detail: fmt.Sprintf("%d more functions that the project does not call were not read: the limit is %d functions or %d steps", left, analysis.MaxFunctionEntries, phpRootWork), At: limit})
	}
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

// readSafely reads one root. A failure leaves a gap instead of ending the scan, and what
// the root had added is taken back.
func (s *phpSet) readSafely(scratch *analysis.AnalysisReport, h phpFunction, phase int, pick *recordPicker) {
	at := phpReportSizeOf(scratch)
	gaps := len(s.gaps)
	defer func() {
		if cause := recover(); cause != nil {
			at.restore(scratch)
			s.gaps = s.gaps[:gaps]
			kind := fmt.Sprintf("%T", cause)
			if err, ok := cause.(runtime.Error); ok {
				kind = err.Error()
			}
			pick.failed = append(pick.failed, analysis.Gap{Kind: "php_analysis_failed", Detail: "Analysis stopped in reading a function that the project does not call: " + kind, At: parse.Span(h.module.file, h.fn)})
		}
	}()
	id := s.rootEntry(scratch, h)
	pick.roots[id] = &pickedRoot{span: parse.Span(h.module.file, h.fn), phase: phase, gaps: slices.Clone(s.gaps[gaps:])}
}

// phpReportSize is the length of each list of a report, to take back what was added.
type phpReportSize struct{ entries, registrations, bindings, callables, invocations, uses, gaps int }

func phpReportSizeOf(r *analysis.AnalysisReport) phpReportSize {
	return phpReportSize{len(r.Entries), len(r.Registrations), len(r.DispatchBindings), len(r.Callables), len(r.InvocationContexts), len(r.Uses), len(r.Gaps)}
}

func (n phpReportSize) restore(r *analysis.AnalysisReport) {
	r.Entries, r.Registrations, r.DispatchBindings = r.Entries[:n.entries], r.Registrations[:n.registrations], r.DispatchBindings[:n.bindings]
	r.Callables, r.InvocationContexts, r.Uses, r.Gaps = r.Callables[:n.callables], r.InvocationContexts[:n.invocations], r.Uses[:n.uses], r.Gaps[:n.gaps]
}

func phpSinkKey(u analysis.CandidateUse) string {
	return fmt.Sprintf("%s@%s:%d", u.Kind, u.Sink.Span.File, u.Sink.Span.StartByte)
}

// rootCandidates returns, among the functions that lead to a dangerous call, those that the
// project does not call; then those that it calls; then the constructors and the functions
// that a function of the language gets by name. The last two lists count only for a
// function that no flow has read.
func (s *phpSet) rootCandidates(entry string, reach map[string]bool) [3][]phpFunction {
	var lists [3][]phpFunction
	uses := s.functionUses()
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || phpTestFile(file) || m.tree.RootNode().HasError() || entry != "" && entry != file {
			continue
		}
		for _, n := range uses.functions[file] {
			key := phpFunctionPlace(m, n)
			if !reach[key] || s.handlers[key] {
				continue
			}
			use, h := uses.of(key), phpFunction{module: m, fn: n}
			if n.Kind() != "function_definition" {
				h.class = s.classAt(m, n)
			}
			name := strings.ToLower(phpText(m, phpField(n, "name")))
			private := firstChildOfKind(n, "visibility_modifier")
			switch {
			case len(use.handed) > 0:
				lists[0] = append(lists[0], h)
			case use.callback:
			case name == "__construct" && h.class != nil && len(use.calls) > 0:
				// the project makes its objects: what makes them is read
			case len(use.byName) > 0, name == "__construct" && h.class != nil:
				// read with the call of the language, or with a method of its object
				lists[2] = append(lists[2], h)
			case private != nil && phpText(m, private) == "private" && !uses.texts[name] && (len(use.calls) == 0 || uses.ring(h.key())):
				// nothing that runs refers to it
			case len(use.calls) > 0:
				lists[1] = append(lists[1], h)
			default:
				lists[0] = append(lists[0], h)
			}
		}
	}
	return lists
}

// rootEntry reads one root and returns the id of its entry.
func (s *phpSet) rootEntry(out *analysis.AnalysisReport, h phpFunction) string {
	use := s.functionUses().of(h.key())
	location := h.module.lineEvidence("entry_registration", h.fn)
	instance := "php:" + h.module.file + ":" + h.module.hash + ":" + h.name()
	handed := append(append(slices.Clone(use.handed), use.byName...), s.classMarks(h.class)...)
	id := parse.SnapshotID("entry", location, instance, "function")
	s.outsideEntry(out, analysis.NewFunctionEntry(id, instance, h.name(), location, handed, use.calls), h, "function_called_from_outside")
	return id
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
