package langpy

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// recordsPerCall is the number of functions that can each give a record at one dangerous
// call. Each has its own callers, so one record says nothing about the values of another.
// Above it, a gap counts the functions that were left out.
const recordsPerCall = 4

// functionRoots finds the dangerous calls that no entry reaches: in a GraphQL resolver, a
// gRPC method, a job, a hook, in any framework. It starts at the dangerous calls without a
// record and goes up to the functions that the project does not call itself. It reads these
// as if their parameters held data from outside, with the limit function_origin_unread.
// Who can set the values is asked later. A method of a class that has a route belongs
// to that route, except the values that its parameters bring when the project calls it. Then each dangerous call that an entry leads to but that its value flow
// did not reach (a callback, a thread, a helper beyond the limit) is read in its own
// function, so that no such call stays silent. It returns the routes that got a record.
func (s *pythonSet) functionRoots(out *analysis.AnalysisReport, classes map[string]pythonRoute, known []pythonRoute, entry string) map[string]bool {
	holds, sites := s.dangerousFunctions()
	if len(holds) == 0 {
		return nil
	}
	graph := s.functionUses()
	uses, reach := graph.uses, graph.leadTo(holds)
	functions := s.functionsIn(reach)
	done, beyond, registrations := map[string]bool{}, map[analysis.Span]bool{}, map[string][]analysis.Span{}
	for _, r := range known {
		if r.function == nil && r.route.Framework == generalFramework {
			key := pythonDefinition{r.module, r.fn}.key()
			registrations[key] = append(registrations[key], r.route.Registration)
		}
	}
	for _, r := range known {
		d := pythonDefinition{r.module, r.fn}
		if r.function == nil && r.route.Framework == generalFramework && usedBeyond(uses[d.key()], registrations[d.key()]) {
			// The record of the route shows its registration only. The function gets its
			// own record, which shows each line that hands it over (recordPicker.covered).
			beyond[parse.Span(d.module.file, d.node)] = true
		} else {
			done[d.key()] = true
		}
		if r.dispatch != nil { // the function that a table of paths selects
			done[pythonDefinition{r.dispatch.module, r.dispatch.fn}.key()] = true
		}
	}
	pick := newRecordPicker(out)
	pick.beyond = beyond
	read := map[string]bool{}
	left := 0
	var limit analysis.Span
	readOne := func(d pythonDefinition, phase int, extra []analysis.Gap) {
		if len(read) >= analysis.MaxFunctionEntries {
			if left++; left == 1 {
				limit = parse.Span(d.module.file, d.node)
			}
			return
		}
		read[d.key()] = true
		at := parse.Span(d.module.file, d.node)
		tmp, route := s.readSafely(d, graph, classes, extra, false)
		if use := uses[d.key()]; route != "" && use != nil && len(use.calls) > 0 {
			// A method of a class with a route that the project calls itself, as a view calls
			// self._export('csv'): what the request brings in it belongs to the route, but its
			// parameters are set by its callers. Their records go to the method as a function
			// entry, with the route shown to the model; see readFunction.
			if own := slices.ContainsFunc(tmp.Uses, func(u analysis.CandidateUse) bool { return fromParameters(u, d) }); own {
				fn, _ := s.readSafely(d, graph, classes, extra, true)
				fn.Uses = slices.DeleteFunc(fn.Uses, func(u analysis.CandidateUse) bool { return !fromParameters(u, d) })
				tmp.Uses = slices.DeleteFunc(tmp.Uses, func(u analysis.CandidateUse) bool { return fromParameters(u, d) })
				pick.add(at, fn, "", phase)
			}
		}
		pick.add(at, tmp, route, phase)
	}
	rings := s.rings(functions, graph, done)
	for _, d := range functions {
		if entry != "" && entry != d.module.file || done[d.key()] || !rings[d.key()] && !s.isRoot(d, uses[d.key()]) {
			continue
		}
		readOne(d, 0, nil)
	}
	unread, calls := s.unfollowedCalls(out, sites, graph, done, read, entry)
	pick.unfollowed = calls
	for _, d := range unread {
		readOne(d, 1, []analysis.Gap{{Kind: "work_limit", Detail: "An entry leads to this function, but its value flow did not reach the dangerous call: a callback, a thread, a call that is not resolved, or a helper beyond the limit", At: parse.Span(d.module.file, d.node)}})
	}
	used := pick.commit(out)
	if left > 0 {
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", Detail: fmt.Sprintf("%d functions that the project does not call are not read: the limit is %d", left, analysis.MaxFunctionEntries), At: limit})
	}
	return used
}

// unfollowedCalls returns the functions whose dangerous calls an entry or a root leads to in
// the graph of calls, but which no value flow has read, with the spans of these calls.
// A function that the language calls, as map(run, items) and Thread(target=run) do, and
// what it calls, is read whatever the flow did and whatever records the call has: a flow
// that gave run('ls') or run(shlex.quote(c)) elsewhere says nothing about the items of map.
// Only when each function that hands it to the language already has a record there whose
// values start in it, as a route that follows Thread(target=run, args=(c,)) has, is the
// call left to that record. Dead code leads to nothing here. A function that code outside
// of any function calls or hands to the language is a root (isRoot).
func (s *pythonSet) unfollowedCalls(out *analysis.AnalysisReport, sites map[string][]analysis.Span, graph *functionGraph, done, read map[string]bool, entry string) ([]pythonDefinition, map[string][]analysis.Span) {
	recorded := map[callSite][]analysis.CandidateUse{}
	for _, u := range out.Uses {
		site := callSite{u.Sink.Span.File, uint(u.Sink.Span.StartByte), 0}
		recorded[site] = append(recorded[site], u)
	}
	callees := map[string][]string{}
	for called, callers := range graph.callers {
		for _, caller := range callers {
			callees[caller] = append(callees[caller], called)
		}
	}
	reach := func(starts ...map[string]bool) map[string]bool {
		reached, queue := map[string]bool{}, []string{}
		for _, start := range starts {
			for key := range start {
				if !reached[key] {
					reached[key] = true
					queue = append(queue, key)
				}
			}
		}
		for len(queue) > 0 {
			for _, key := range callees[queue[0]] {
				if !reached[key] {
					reached[key] = true
					queue = append(queue, key)
				}
			}
			queue = queue[1:]
		}
		return reached
	}
	reached := reach(done, read)
	language := map[string]bool{}
	for key, use := range graph.uses {
		if use.language && reached[key] {
			language[key] = true
		}
	}
	handers := handedToLanguage(graph, callees, language)
	language = reach(language)
	keys, calls := map[string]bool{}, map[string][]analysis.Span{}
	for key, spans := range sites {
		if !reached[key] || read[key] || done[key] {
			continue
		}
		for _, at := range spans {
			site := callSite{at.File, uint(at.StartByte), 0}
			var unread bool
			if language[key] {
				unread = len(handers[key]) == 0 || !recordsStartIn(recorded[site], handers[key])
			} else {
				unread = !s.followed[callSite{at.File, uint(at.StartByte), uint(at.EndByte)}] && len(recorded[site]) == 0
			}
			if unread && (entry == "" || entry == at.File) {
				keys[key] = true
				calls[at.File] = append(calls[at.File], at)
			}
		}
	}
	return s.functionsIn(keys), calls
}

// handedToLanguage returns, for each of these functions that the language calls and for
// what it calls in turn, the functions that hand it to the language on the way.
func handedToLanguage(graph *functionGraph, callees map[string][]string, starts map[string]bool) map[string][]analysis.Span {
	out, queue := map[string][]analysis.Span{}, []string{}
	for key := range starts {
		if len(graph.callbacks[key]) > 0 {
			out[key] = slices.Clone(graph.callbacks[key])
			queue = append(queue, key)
		}
	}
	for len(queue) > 0 {
		key := queue[0]
		queue = queue[1:]
		for _, called := range callees[key] {
			grew := false
			for _, at := range out[key] {
				if !slices.Contains(out[called], at) {
					out[called] = append(out[called], at)
					grew = true
				}
			}
			if grew {
				queue = append(queue, called)
			}
		}
	}
	return out
}

// recordsStartIn reports that each of these functions has a record at the call whose
// values start in it.
func recordsStartIn(uses []analysis.CandidateUse, functions []analysis.Span) bool {
	for _, at := range functions {
		if !slices.ContainsFunc(uses, func(u analysis.CandidateUse) bool { return startsIn(u, at) }) {
			return false
		}
	}
	return true
}

// fromParameters reports a record with a value that comes in through a parameter of the
// function.
func fromParameters(u analysis.CandidateUse, d pythonDefinition) bool {
	params := d.node.ChildByFieldName("parameters")
	if params == nil {
		return false
	}
	at := parse.Span(d.module.file, params)
	return slices.ContainsFunc(u.Dependencies, func(dep analysis.Dependency) bool { return inSpan(dep.Source.Span, at) })
}

// readSafely is readFunction; a failure leaves a gap instead of ending the scan.
func (s *pythonSet) readSafely(d pythonDefinition, graph *functionGraph, classes map[string]pythonRoute, extra []analysis.Gap, alone bool) (tmp *analysis.AnalysisReport, route string) {
	defer func() {
		if cause := recover(); cause != nil {
			tmp = &analysis.AnalysisReport{Gaps: []analysis.Gap{s.failed("reading a function that the project does not call", cause, parse.Span(d.module.file, d.node))}}
			route = ""
		}
	}()
	return s.readFunction(d, graph, classes, extra, alone)
}

// recordPicker chooses the records of the functions that were read. A record of one entry
// at a call does not stand for another function's path to it: a protection holds for its
// own claim only. So a function gets its own record at a call unless a record there already
// starts in it, also when its path goes through another root, as resolve_exec(cmd) does
// with return run(cmd) when run is a command: each root has its own callers.
type recordPicker struct {
	existing   map[string][]analysis.CandidateUse
	found      []foundRecord
	unfollowed map[string][]analysis.Span
	// formRoutes are the entries of routes that are known only by their form, and beyond
	// the handlers of such routes that the project also hands over elsewhere (usedBeyond).
	formRoutes map[string]bool
	beyond     map[analysis.Span]bool
}

type foundRecord struct {
	root  analysis.Span
	tmp   *analysis.AnalysisReport
	route string
	use   analysis.CandidateUse
	order int // 0 and 1 for a root that holds the call or calls it; 2 and 3 for an unfollowed call
}

func newRecordPicker(out *analysis.AnalysisReport) *recordPicker {
	p := &recordPicker{existing: map[string][]analysis.CandidateUse{}, formRoutes: map[string]bool{}}
	for _, e := range out.Entries {
		if analysis.FormRoute(&e) {
			p.formRoutes[e.ID] = true
		}
	}
	for _, u := range out.Uses {
		p.existing[dangerousCall(u)] = append(p.existing[dangerousCall(u)], u)
	}
	return p
}

func (p *recordPicker) add(root analysis.Span, tmp *analysis.AnalysisReport, route string, phase int) {
	p.found = append(p.found, foundRecord{root: root, tmp: tmp, route: route, order: -1})
	for _, u := range tmp.Uses {
		if u.Kind == "input_validation_candidate" || u.Kind == "log_sink_candidate" && !sensitiveLog(u) {
			continue // a parameter without a check, and a log of no sensitive value, are no dangerous calls
		}
		order := 2 * phase
		if !inSpan(u.Sink.Span, root) {
			order++
		}
		p.found = append(p.found, foundRecord{root, tmp, route, u, order})
	}
}

// commit adds the chosen records with their entries, and the gaps of each function that
// was read: a failure always, the rest with the records.
func (p *recordPicker) commit(out *analysis.AnalysisReport) map[string]bool {
	slices.SortStableFunc(p.found, func(a, b foundRecord) int { return a.order - b.order })
	taken, over := map[string][]foundRecord{}, map[string]int{}
	used, keep := map[string]bool{}, map[*analysis.AnalysisReport][]analysis.CandidateUse{}
	var order []*analysis.AnalysisReport
	for _, f := range p.found {
		if f.order < 0 {
			order = append(order, f.tmp)
			continue
		}
		key := dangerousCall(f.use)
		if f.order >= 2 && !slices.ContainsFunc(p.unfollowed[f.use.Sink.Span.File], func(at analysis.Span) bool { return inSpan(f.use.Sink.Span, at) }) {
			continue // read for another call, which a value flow did not reach
		}
		if p.covered(f, taken[key]) {
			continue
		}
		if len(taken[key]) >= recordsPerCall {
			over[key]++
			continue
		}
		taken[key] = append(taken[key], f)
		used[f.route] = true
		keep[f.tmp] = append(keep[f.tmp], f.use)
	}
	for _, tmp := range order {
		if keep[tmp] == nil {
			for _, g := range tmp.Gaps {
				if g.Kind == "python_analysis_failed" {
					out.Gaps = append(out.Gaps, g)
				}
			}
			continue
		}
		out.Entries = append(out.Entries, tmp.Entries...)
		out.Registrations = append(out.Registrations, tmp.Registrations...)
		out.DispatchBindings = append(out.DispatchBindings, tmp.DispatchBindings...)
		out.Callables = append(out.Callables, tmp.Callables...)
		out.InvocationContexts = append(out.InvocationContexts, tmp.InvocationContexts...)
		out.Uses = append(out.Uses, keep[tmp]...)
		out.Gaps = append(out.Gaps, tmp.Gaps...)
	}
	for _, key := range slices.Sorted(maps.Keys(over)) { // in one order, scan after scan
		n, at := over[key], taken[key][0].use.Sink.Span
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", Detail: fmt.Sprintf("%d more functions that the project does not call reach this dangerous call; each of %d others has a record", n, recordsPerCall), At: at})
	}
	return used
}

// sensitiveLog reports a log that writes a credential, a field whose name is sensitive or
// a whole part of a request, as middleware that a framework calls does.
func sensitiveLog(u analysis.CandidateUse) bool {
	return slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool {
		return g.Kind == "log_protocol_credential" || g.Kind == "log_request_container" || g.Kind == "log_sensitive_field_hint" || g.Kind == "log_transform_unresolved"
	})
}

// covered reports a record that adds no path: an earlier record of the same entry, or one
// whose values start in this function and that carries each value of this record. run(x)
// that reads the request itself has a record of the route that calls run('ls '), but the
// record of run as a root also carries x, which its other callers set: it stays. So does
// the record of a handler of a route known only by its form that is also handed over
// elsewhere: the record of the route shows its registration only.
func (p *recordPicker) covered(f foundRecord, taken []foundRecord) bool {
	for _, e := range p.existing[dangerousCall(f.use)] {
		if p.beyond[f.root] && p.formRoutes[e.EntryID] {
			continue
		}
		if e.EntryID == f.use.EntryID || carries(e, f) {
			return true
		}
	}
	for _, t := range taken {
		if t.use.EntryID == f.use.EntryID || carries(t.use, f) {
			return true
		}
	}
	return false
}

// usedBeyond reports a handler of routes that are known only by their form, as
// pool.submit(process, '/data/in.csv') is one, that the project also uses in a way that
// makes it a root: it hands it over beyond these registrations, as
// channel.basic_consume('jobs', process) does, or code outside of any function calls it
// there. A decorator beside a registration, as a login check, and the import of a package
// do not count: they hand the function to the same caller, or explain a line.
func usedBeyond(use *functionUse, registrations []analysis.Span) bool {
	if use == nil {
		return false
	}
	beyond := func(at analysis.Span) bool {
		return !slices.ContainsFunc(registrations, func(r analysis.Span) bool { return inSpan(at, r) || inSpan(r, at) })
	}
	return slices.ContainsFunc(use.openLines, beyond) || slices.ContainsFunc(use.handed, func(e analysis.Evidence) bool {
		return e.Kind == "function_reference" && beyond(e.Span)
	})
}

// carries reports a record whose values start in the function of the found one and that
// has each source of it.
func carries(by analysis.CandidateUse, f foundRecord) bool {
	if !startsIn(by, f.root) {
		return false
	}
	for _, d := range f.use.Dependencies {
		if !slices.ContainsFunc(by.Dependencies, func(b analysis.Dependency) bool { return b.Source.Span == d.Source.Span }) {
			return false
		}
	}
	return true
}

// startsIn reports a record whose values come from this place.
func startsIn(u analysis.CandidateUse, at analysis.Span) bool {
	return slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return inSpan(d.Source.Span, at) })
}

func inSpan(in, at analysis.Span) bool {
	return in.File == at.File && in.StartByte >= at.StartByte && in.EndByte <= at.EndByte
}

// dangerousCall identifies a call by its place, whatever entry reaches it.
func dangerousCall(u analysis.CandidateUse) string {
	return fmt.Sprintf("%s@%s:%d", u.Kind, u.Sink.Span.File, u.Sink.Span.StartByte)
}

// functionsIn returns these functions in the order of the files.
func (s *pythonSet) functionsIn(keys map[string]bool) []pythonDefinition {
	var out []pythonDefinition
	files := map[string]bool{}
	for key := range keys {
		files[key[:strings.LastIndexByte(key, ':')]] = true
	}
	for _, file := range s.files {
		if !files[file] {
			continue
		}
		m := s.modules[file]
		s.walkModule("finding functions that the project does not call", m, func(n *sitter.Node) {
			if n.Kind() == "function_definition" || n.Kind() == "lambda" && n.ChildByFieldName("body") != nil {
				if d := (pythonDefinition{m, n}); keys[d.key()] {
					out = append(out, d)
				}
			}
		})
	}
	return out
}

// isRoot reports a function that something outside the project can call. When that is not
// clear, it is one: the cases here are those that can be left out.
func (s *pythonSet) isRoot(d pythonDefinition, use *functionUse) bool {
	if use != nil && (len(use.handed) > 0 || use.unclear || use.moduleOpen || s.namedInText(d)) {
		// Handed over, also by its path in a text: send_task('tasks.job'). Or called by code
		// outside of any function, which nothing reads; see openModuleCall.
		return true
	}
	if d.node.Kind() == "lambda" {
		return false // its callers lead to it, or nothing uses it
	}
	owner := s.methodOwner(d)
	if owner != nil && owner.outside {
		// The package of a base class calls its methods, _run as well as run, also when
		// the class calls one itself: self._run('echo hi').
		return true
	}
	if use != nil && (len(use.calls) > 0 || use.language) {
		return false // its callers are read, and they lead to it
	}
	if owner == nil && nestedFunction(d.node) {
		return false // nothing can reach it
	}
	name := functionName(d)
	return !strings.HasPrefix(name, "_") || strings.HasSuffix(name, "__") || s.namedElsewhere(name)
}

// privateText is what the project's text says about names: how often each private one
// occurs, the texts that start one, as '_run_' + name does, and the module paths that
// texts name, as 'tasks.job' and 'app.cli:main' do (the last two names).
type privateText struct {
	count    map[string]int
	prefixes []string
	paths    map[string]bool
}

var (
	privateWord   = regexp.MustCompile(`\b_\w+`)
	privatePrefix = regexp.MustCompile(`['"](_\w+)['"]`)
	modulePath    = regexp.MustCompile(`['"](?:[A-Za-z_][\w.]*\.)?([A-Za-z_]\w*)[.:]([A-Za-z_]\w*)['"]`)
)

// namedInText reports a function that a text names by its module and its name.
func (s *pythonSet) namedInText(d pythonDefinition) bool {
	if d.node.Kind() != "function_definition" || s.methodOwner(d) != nil {
		return false
	}
	s.readText()
	module := strings.TrimSuffix(d.module.file[strings.LastIndexByte(d.module.file, '/')+1:], ".py")
	if module == "__init__" {
		dir := strings.TrimSuffix(d.module.file, "/__init__.py")
		module = dir[strings.LastIndexByte(dir, '/')+1:]
	}
	return s.private.paths[module+"."+functionName(d)]
}

// namedElsewhere reports a private name that the project's code, outside of tests, writes
// more than once, or builds from a text: getattr(self, '_do_' + name). Only a private
// function whose name stands nowhere else is dead.
func (s *pythonSet) namedElsewhere(name string) bool {
	s.readText()
	if s.private.count[name] > 1 {
		return true
	}
	return slices.ContainsFunc(s.private.prefixes, func(p string) bool { return p != name && strings.HasPrefix(name, p) })
}

// rings returns the functions that only call each other. None of them is a root, and
// nothing leads to them: without this they would vanish.
func (s *pythonSet) rings(functions []pythonDefinition, graph *functionGraph, done map[string]bool) map[string]bool {
	calls, led, queue := map[string][]string{}, map[string]bool{}, []string{}
	for _, d := range functions {
		key, use := d.key(), graph.uses[d.key()]
		for _, caller := range graph.callers[key] {
			calls[caller] = append(calls[caller], key)
		}
		if done[key] || use != nil && (use.module || use.language) || s.isRoot(d, use) {
			led[key] = true
			queue = append(queue, key)
		}
	}
	for len(queue) > 0 {
		for _, key := range calls[queue[0]] {
			if !led[key] {
				led[key] = true
				queue = append(queue, key)
			}
		}
		queue = queue[1:]
	}
	rings := map[string]bool{}
	for start := range calls {
		if led[start] {
			continue
		}
		seen, next := map[string]bool{}, []string{start}
		for len(next) > 0 && !rings[start] {
			key := next[0]
			next = next[1:]
			for _, called := range calls[key] {
				rings[start] = rings[start] || called == start
				if !seen[called] {
					seen[called] = true
					next = append(next, called)
				}
			}
		}
	}
	return rings
}

func nestedFunction(n *sitter.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		if p.Kind() == "function_definition" {
			return true
		}
	}
	return false
}

// readFunction follows one function in a report of its own. What it stores is forgotten:
// a record of another entry must not change because of it. It also returns the route of
// the class when the function is a method of one. extra are gaps of the entry beside
// function_origin_unread. alone reads a method of a class with a route as a function entry.
func (s *pythonSet) readFunction(d pythonDefinition, graph *functionGraph, classes map[string]pythonRoute, extra []analysis.Gap, alone bool) (*analysis.AnalysisReport, string) {
	m := d.module
	var handed, calls, mentions []analysis.Evidence
	use := graph.uses[d.key()]
	if use != nil {
		handed, calls = use.handed, use.calls
	}
	r := pythonRoute{module: m, fn: d.node, decorator: d.node, owner: s.methodOwner(d),
		route: analysis.Route{ID: "function:" + d.key(), Framework: generalFramework, Method: anyMethod, Registration: parse.Span(m.file, d.node)}}
	name := functionName(d)
	if r.owner != nil {
		class := r.owner.classes[0]
		name = functionName(class) + "." + name
		r.methods = r.owner.methods
		if bases := class.node.ChildByFieldName("superclasses"); r.owner.outside && bases != nil {
			handed = append(append(handed[:len(handed):len(handed)], class.module.evidence("base_class", bases)), class.module.importOf(bases)...)
		}
	}
	location := m.evidence("function_definition", d.node)
	instance, route := generalInstance(m), ""
	known, routed := pythonRoute{}, false
	if r.owner != nil {
		known, routed = classes[r.owner.classes[0].key()]
	}
	if use != nil && len(use.handed) == 0 && (r.owner == nil || !r.owner.outside) && !s.namedInText(d) {
		mentions = use.unresolved // calls that are not resolved make it a root: the model sees them
	}
	if routed && alone {
		// The method is read on its own, with its parameters as data from outside, and the
		// route of its class is shown to the model beside the calls.
		mentions = append([]analysis.Evidence{known.site.evidence(analysis.FunctionMentionKind, known.decorator)}, mentions...)
	}
	e := analysis.NewFunctionEntry(parse.SnapshotID("entry", location, instance, r.route.ID), instance, name, location, handed, calls)
	e.Function.Mentions = firstMentions(mentions)
	e.Gaps = append(e.Gaps, extra...)
	r.function, r.gaps = &e, e.Gaps
	if r.owner != nil {
		if routed && !alone {
			// Read for the route of its class: the package calls it, as get_queryset of a view,
			// and what the request brings in it belongs to that route.
			route = known.route.ID
			r = known.handledBy(d, r.owner)
		}
		r.fields = s.constructorFields(r.owner, graph.built)
	}
	writes := map[string]int{}
	for key, w := range s.writes {
		writes[key] = len(w)
	}
	tmp := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{}, Uses: []analysis.CandidateUse{}, Gaps: []analysis.Gap{}}
	s.analyzeEntry(tmp, r)
	for key, w := range s.writes {
		s.writes[key] = w[:writes[key]]
	}
	return tmp, route
}

// firstMentions keeps the first lines that are not there yet, as many as an entry holds.
func firstMentions(lines []analysis.Evidence) []analysis.Evidence {
	var out []analysis.Evidence
	for _, l := range lines {
		if len(out) < maxUnresolvedLines && !slices.ContainsFunc(out, func(e analysis.Evidence) bool { return e.Span == l.Span }) {
			out = append(out, l)
		}
	}
	return out
}

// closureInputs binds the parameters of the functions around a nested function that is read
// on its own, as Thread(target=inner) runs it: inner uses them, and they can hold data
// from outside as its own parameters can.
func (f *pythonFlow) closureInputs(fn *sitter.Node) {
	for p := fn.Parent(); p != nil; p = p.Parent() {
		if p.Kind() != "function_definition" && p.Kind() != "lambda" {
			continue
		}
		params := p.ChildByFieldName("parameters")
		for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
			name := params.NamedChild(i)
			if name.Kind() != "identifier" {
				name = name.ChildByFieldName("name")
			}
			if name == nil || name.Kind() != "identifier" {
				continue
			}
			if key := pyText(f.module, name); key != "self" && key != "cls" && f.env[key].deps == nil {
				f.env[key] = f.generalInput(name, key)
			}
		}
	}
}

// readText reads the project's text for privateText once. Tests do not count.
func (s *pythonSet) readText() {
	if s.private != nil {
		return
	}
	s.private = &privateText{count: map[string]int{}, paths: map[string]bool{}}
	seen := map[string]bool{}
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || testCode(file) {
			continue
		}
		for _, w := range privateWord.FindAll(m.src, -1) {
			s.private.count[string(w)]++
		}
		for _, p := range privatePrefix.FindAllSubmatch(m.src, -1) {
			if text := string(p[1]); len(text) > 1 && !seen[text] {
				seen[text] = true
				s.private.prefixes = append(s.private.prefixes, text)
			}
		}
		for _, p := range modulePath.FindAllSubmatch(m.src, -1) {
			s.private.paths[string(p[1])+"."+string(p[2])] = true
		}
	}
}
