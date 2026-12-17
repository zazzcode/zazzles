package langpy

import (
	"fmt"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// functionRoots finds the dangerous calls that no entry reaches: in a GraphQL resolver, a
// gRPC method, a job, a hook, in any framework. It starts at the dangerous calls without a
// record and goes up to the functions that the project does not call itself. It reads these
// as if their parameters held data from outside. Only a dangerous call that has no record
// yet gives one, under the nearest such function, with the limit function_origin_unread.
// Who can set the parameters is asked later. A method of a class that has a route belongs
// to that route. It returns the routes that got such a record.
func (s *pythonSet) functionRoots(out *analysis.AnalysisReport, classes map[string]pythonRoute, known []pythonRoute, entry string) map[string]bool {
	holds := s.dangerousFunctions(out)
	if len(holds) == 0 {
		return nil
	}
	graph := s.functionUses()
	uses, reach := graph.uses, graph.leadTo(holds)
	functions := s.functionsIn(reach)
	have, done := map[string]bool{}, map[string]bool{}
	for _, u := range out.Uses {
		have[dangerousCall(u)] = true
	}
	for _, r := range known {
		done[pythonDefinition{r.module, r.fn}.key()] = true
		if r.dispatch != nil { // the function that a table of paths selects
			done[pythonDefinition{r.dispatch.module, r.dispatch.fn}.key()] = true
		}
	}
	type found struct {
		tmp   *analysis.AnalysisReport
		route string
		use   analysis.CandidateUse
	}
	var near, far []found // the function holds the call itself, or calls the one that does
	rings := s.rings(functions, graph, done)
	roots, left := 0, 0
	var limit analysis.Span
	for _, d := range functions {
		if entry != "" && entry != d.module.file || done[d.key()] || !rings[d.key()] && !s.isRoot(d, uses[d.key()]) {
			continue
		}
		if roots++; roots > analysis.MaxFunctionEntries {
			if left++; left == 1 {
				limit = parse.Span(d.module.file, d.node)
			}
			continue
		}
		tmp, route := s.readFunction(d, graph, classes)
		span := parse.Span(d.module.file, d.node)
		for _, u := range tmp.Uses {
			if have[dangerousCall(u)] || u.Kind == "input_validation_candidate" || u.Kind == "log_sink_candidate" && !sensitiveLog(u) {
				continue // a parameter without a check, and a log of no sensitive value, are no dangerous calls
			}
			if at := u.Sink.Span; at.File == span.File && at.StartByte >= span.StartByte && at.EndByte <= span.EndByte {
				near = append(near, found{tmp, route, u})
			} else {
				far = append(far, found{tmp, route, u})
			}
		}
	}
	used, keep := map[string]bool{}, map[*analysis.AnalysisReport][]analysis.CandidateUse{}
	var order []*analysis.AnalysisReport
	for _, f := range append(near, far...) {
		if key := dangerousCall(f.use); !have[key] {
			have[key], used[f.route] = true, true
			if keep[f.tmp] == nil {
				order = append(order, f.tmp)
			}
			keep[f.tmp] = append(keep[f.tmp], f.use)
		}
	}
	for _, tmp := range order {
		out.Entries = append(out.Entries, tmp.Entries...)
		out.Registrations = append(out.Registrations, tmp.Registrations...)
		out.DispatchBindings = append(out.DispatchBindings, tmp.DispatchBindings...)
		out.Callables = append(out.Callables, tmp.Callables...)
		out.InvocationContexts = append(out.InvocationContexts, tmp.InvocationContexts...)
		out.Uses = append(out.Uses, keep[tmp]...)
	}
	if left > 0 {
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", Detail: fmt.Sprintf("%d functions that the project does not call are not read: the limit is %d", left, analysis.MaxFunctionEntries), At: limit})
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
	if use != nil {
		if len(use.handed) > 0 || use.unclear {
			return true
		}
		if len(use.calls) > 0 || use.language {
			return false // its callers are read, and they lead to it
		}
	}
	if d.node.Kind() == "lambda" {
		return false // nothing uses its name
	}
	if s.methodOwner(d) == nil && nestedFunction(d.node) {
		return false // nothing can reach it
	}
	name := functionName(d)
	return !strings.HasPrefix(name, "_") || strings.HasSuffix(name, "__")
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
// the class when the function is a method of one.
func (s *pythonSet) readFunction(d pythonDefinition, graph *functionGraph, classes map[string]pythonRoute) (*analysis.AnalysisReport, string) {
	m := d.module
	var handed, calls []analysis.Evidence
	if use := graph.uses[d.key()]; use != nil {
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
	e := analysis.NewFunctionEntry(parse.SnapshotID("entry", location, instance, r.route.ID), instance, name, location, handed, calls)
	r.function, r.gaps = &e, e.Gaps
	if r.owner != nil {
		if known, ok := classes[r.owner.classes[0].key()]; ok {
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
