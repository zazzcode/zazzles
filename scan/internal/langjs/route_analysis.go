package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"sort"
)

func (s *moduleSet) analyzeRoute(out *analysis.AnalysisReport, m, owner *sourceModule, r analysis.Route, reg routeRegistration, receiver string, context []analysis.Evidence, sourcePath, mount string) {
	s.analyzeSeededRoute(out, m, owner, r, reg, receiver, context, sourcePath, mount, nil)
}

func (s *moduleSet) analyzeSeededRoute(out *analysis.AnalysisReport, m, owner *sourceModule, r analysis.Route, reg routeRegistration, receiver string, context []analysis.Evidence, sourcePath, mount string, seeds registrationSeeds) {
	h := routeValue{m: m}
	if stages := s.stagesOf(m, reg); len(stages) > 0 {
		h = seeded(m, stages[len(stages)-1], seeds)
	}
	s.analyzeHTTPHandler(out, m, owner, r, reg, receiver, context, sourcePath, mount, seeds, h)
	s.analyzePathChainHandlers(out, m, owner, r, reg, receiver, context, sourcePath, mount, seeds)
}

// seeded returns what a loop gives a handler that is its variable.
func seeded(m *sourceModule, h routeValue, seeds registrationSeeds) routeValue {
	if h.m == m && h.n.Kind() == "identifier" && seeds[h.n.Utf8Text(m.src)] != nil {
		h.n = seeds[h.n.Utf8Text(m.src)]
	}
	return h
}

func (s *moduleSet) analyzeHTTPHandler(out *analysis.AnalysisReport, m, owner *sourceModule, r analysis.Route, reg routeRegistration, receiver string, context []analysis.Evidence, sourcePath, mount string, seeds registrationSeeds, h routeValue, pathPass ...pathHandlerTarget) {
	chainStage := len(pathPass) > 0
	// A handler before the last one is guarded by what runs before it only.
	stage := s.lastStage(m, reg)
	if chainStage {
		stage = uint(pathPass[0].index)
	}
	context = append(m.routeCallEvidence(reg), context...)
	e := parse.HTTPEntry(r, m.registrationEvidence("entry_registration", reg), owner.file+":"+owner.hash+":"+receiver)
	e.HTTP.Receiver = receiver
	e.HTTP.SourcePath = sourcePath
	e.HTTP.Mount = mount
	e.Gaps = []analysis.Gap{}
	if reg.server == nil && r.Framework != generalFramework && shadowed(reg.call, receiver, m.src) && !parameterReceiver(m, reg.call, receiver) {
		// This name is not the application here. What it is, is not known, so the call is
		// a route of an unknown framework.
		e.Gaps = append(e.Gaps, analysis.Gap{Kind: "ambiguous_receiver", Detail: "receiver is shadowed in enclosing scope", At: r.Registration})
		r.Framework, e.HTTP.Framework = generalFramework, generalFramework
	}
	context = append(append([]analysis.Evidence{}, context...), s.wrapperEvidence(h.m, h.n)...)
	hm, body, req, gaps := s.handler(h.m, h.n)
	if chainStage {
		hm, body, req, gaps = s.handler(pathPass[0].module, pathPass[0].node)
	}
	mechanism := "direct_registration"
	if len(seeds) > 0 {
		mechanism = "table_expansion"
	}
	if fm, fb, fr, fs, provenance, ok := s.literalFactory(h.m, h.n, seeds); ok {
		hm, body, req, gaps = fm, fb, fr, nil
		seeds = fs
		context = append(context, provenance...)
		mechanism = "factory_expansion"
	}
	general := r.Framework == generalFramework
	var parts map[string]string
	if general {
		req = ""
		gaps = append(gaps, analysis.Gap{Kind: "framework_unknown", Detail: "the route is known by its shape only: each parameter of the handler can hold input, and what runs before the handler is not read", At: r.Registration})
	}
	if body != nil && req == "" && !general {
		parts, gaps = requestParts(hm, body, gaps)
	}
	if body != nil && !general {
		parts, gaps = pathRequestParts(hm, body, parts, gaps)
	}
	e.Gaps = append(e.Gaps, gaps...)
	if body != nil {
		if r.Handler.Span.File == "" {
			r.Handler = analysis.Symbol{Name: h.name(), Kind: "function", Span: parse.Span(hm.file, body.Parent())}
		}
		evidence := hm.evidence("handler", body)
		s.rememberNodeHTTP(e, m, hm, reg, body, req, receiver, context)
		if chainStage {
			// pathOnly marks Express middleware-chain sibling stages for chain evidence.
			s.nodeHTTP[e.ID].pathOnly = true
			s.nodeHTTP[e.ID].pathIndex = pathPass[0].index
		}
		inputs := []analysis.InputBinding{}
		if req != "" {
			inputs = append(inputs, parse.HTTPInput("http.request", req, parameterEvidence(hm, body, 0)))
		}
		keys := []string{}
		for name := range parts {
			keys = append(keys, name)
		}
		sort.Strings(keys)
		for _, name := range keys {
			inputs = append(inputs, parse.HTTPInput("http."+parts[name], name, hm.evidence("input_binding", body.Parent().ChildByFieldName("parameters"))))
		}
		if general {
			inputs = generalInputs(hm, body)
		}
		response := handlerParameter(body, 1, hm.src)
		if response != "" {
			inputs = append(inputs, parse.HTTPInput("http.response", response, parameterEvidence(hm, body, 1)))
		}
		invocation := parse.RegisterInvocation(out, e, &evidence, mechanism, inputs, e.Gaps)
		invocation.Closures = registrationClosures(m, seeds)
		out.InvocationContexts[len(out.InvocationContexts)-1] = invocation
		f := flow{loggingReport: out, module: hm, set: s, entry: e, invocation: invocation, registration: owner,
			constants: seeds, env: map[string]value{}, context: append([]analysis.Evidence{m.registrationEvidence("registration", reg), evidence}, context...),
			gaps: append([]analysis.Gap{}, e.Gaps...), helpers: &helperExpansion{budget: 24, stack: map[string]bool{}}, facts: newInputFacts(), parts: parts}
		f.configuredLogs = &parse.ConfiguredLogging{}
		f.seedInvocation()
		if req == "" && !general {
			f.seedRequestFields(requestFieldBindings(hm, body))
		}
		for name, node := range seeds {
			f.env[name] = f.eval(node)
		}
		f.gaps = append(f.gaps, analysis.Gap{Kind: "middleware_unresolved", Detail: "effective middleware/guard chain is not modeled", At: r.Registration})
		if r.Framework == "express" {
			s.noteMiddlewareFields(&f, m, reg, stage)
		}
		f.statements(body)
		f.finishValidation()
		s.requestLineLogs(&f, m, reg.call, receiver)
		out.Uses = append(out.Uses, f.uses...)
		out.Uses = append(out.Uses, f.configuredLogs.Uses()...)
		e.Gaps = append(e.Gaps, f.gaps[len(e.Gaps):]...)
	}
	if body == nil {
		parse.RegisterInvocation(out, e, nil, "direct_registration", nil, e.Gaps)
	} else {
		out.Entries[len(out.Entries)-1].Gaps = e.Gaps
	}
	if r.Framework == "express" && r.Method != "USE" {
		rel := r.PathPattern
		if mount != "" && sourcePath != "" {
			rel = sourcePath
		}
		// A result of none is stored as no record (see expressEntryAccess), so
		// the serialized report of an unguarded Express entry is unchanged.
		if access := s.expressAccess(m, reg, stage, rel, context); access.Authentication != analysis.AccessNone {
			out.Entries[len(out.Entries)-1].Access = &access
		}
	}
	noteHTTPDeclaration(out, r, context)
}

func noteHTTPDeclaration(out *analysis.AnalysisReport, r analysis.Route, derived []analysis.Evidence) {
	reg := &out.Registrations[len(out.Registrations)-1]
	reg.DeclaredHandler = &r.Handler
	reg.SyntaxSteps = r.Steps
	reg.DerivedFrom = append([]analysis.Evidence{}, derived...)
}

func parameterEvidence(m *sourceModule, body *sitter.Node, index uint) analysis.Evidence {
	fn := body.Parent()
	if fn != nil {
		params := fn.ChildByFieldName("parameters")
		if params != nil && params.NamedChildCount() > index {
			return m.evidence("input_binding", params.NamedChild(index))
		}
	}
	return m.evidence("input_binding", body)
}
