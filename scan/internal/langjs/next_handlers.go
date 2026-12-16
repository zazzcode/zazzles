package langjs

import (
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// nextResolved is a route export resolved to the function Next.js invokes, plus
// the verified wrappers around it. Wrapper checks are authorization context,
// never destination controls.
type nextResolved struct {
	module   *sourceModule
	fn       *sitter.Node
	wrappers []analysis.Evidence
	auth     []analysis.Evidence
	gaps     []analysis.Gap
}

func unwrapTS(n *sitter.Node) *sitter.Node {
	for n != nil {
		switch n.Kind() {
		case "parenthesized_expression", "as_expression", "satisfies_expression", "non_null_expression", "type_assertion":
			if n.NamedChildCount() == 0 {
				return n
			}
			n = n.NamedChild(0)
		default:
			return n
		}
	}
	return n
}

// nextHandler resolves an exported value to a callable. Supported: a function,
// an identifier bound to one (same module or imported), and a call to a resolved
// higher-order wrapper whose returned function forwards its own request and
// context unchanged to the wrapped handler.
func (s *moduleSet) nextHandler(m *sourceModule, n *sitter.Node, depth int) nextResolved {
	n = unwrapTS(n)
	if n == nil || depth > 4 {
		return nextResolved{gaps: []analysis.Gap{{Kind: "unresolved_handler", Detail: "no supported handler export"}}}
	}
	switch {
	case isFunction(n) || n.Kind() == "function_declaration":
		return nextResolved{module: m, fn: n}
	case n.Kind() == "identifier":
		name := n.Utf8Text(m.src)
		if v := topVariable(m, name); v != nil && !isFunction(v) && !bindingReassigned(m, name) {
			return s.nextHandler(m, v, depth+1)
		}
		hm, fn := s.resolve(m, name)
		if hm == nil || fn == nil {
			return nextResolved{gaps: []analysis.Gap{{Kind: "unresolved_handler", Detail: "handler binding is not resolved: " + name, At: parse.Span(m.file, n)}}}
		}
		if !supportedCallee(fn) {
			return s.nextHandler(hm, fn, depth+1)
		}
		return nextResolved{module: hm, fn: fn}
	case n.Kind() == "call_expression":
		callee, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
		if callee == nil || args == nil || args.NamedChildCount() == 0 {
			return nextResolved{gaps: []analysis.Gap{{Kind: "unresolved_wrapper", Detail: "handler factory call has no handler argument", At: parse.Span(m.file, n)}}}
		}
		wm, wrapper := s.resolveCall(m, n)
		if wm == nil || wrapper == nil || !supportedCallee(wrapper) {
			return nextResolved{gaps: []analysis.Gap{{Kind: "unresolved_wrapper", Detail: "wrapper is not a resolved function: " + callee.Utf8Text(m.src), At: parse.Span(m.file, n)}}}
		}
		auth, index, ok := s.forwardingWrapper(wm, wrapper, 0)
		if !ok || uint(index) >= args.NamedChildCount() {
			return nextResolved{gaps: []analysis.Gap{{Kind: "unresolved_wrapper", Detail: "wrapper does not provably forward the request and context unchanged: " + callee.Utf8Text(m.src), At: parse.Span(m.file, n)}}}
		}
		inner := s.nextHandler(m, args.NamedChild(uint(index)), depth+1)
		inner.wrappers = append([]analysis.Evidence{wm.evidence("wrapper_definition", wrapper)}, inner.wrappers...)
		inner.auth = append(auth, inner.auth...)
		return inner
	}
	return nextResolved{gaps: []analysis.Gap{{Kind: "unresolved_handler", Detail: "unsupported handler export shape: " + n.Kind(), At: parse.Span(m.file, n)}}}
}

// forwardingWrapper verifies `function w(handler) { return async (req, ctx) => {
// ...; return handler(req, ctx, extra) } }`, also when the returned value is
// another verified wrapper applied to such a forwarding function. Early returns
// before the forwarding call are returned as authorization context.
// forwardingWrapper verifies a handler factory whose returned function forwards
// its own request and context, unchanged, to exactly one factory parameter: the
// handler. It returns that parameter's index; the other arguments (allowed
// methods, options) are configuration. Checks in the returned function are
// recorded as context.
func (s *moduleSet) forwardingWrapper(m *sourceModule, wrapper *sitter.Node, depth int) ([]analysis.Evidence, int, bool) {
	if depth > 3 {
		return nil, 0, false
	}
	params := wrapperParameters(wrapper, m.src)
	if len(params) == 0 {
		return nil, 0, false
	}
	var ret *sitter.Node
	body := wrapper.ChildByFieldName("body")
	if body == nil {
		return nil, 0, false
	}
	if body.Kind() != "statement_block" {
		ret = body
	} else {
		for i := uint(0); i < body.NamedChildCount(); i++ {
			c := body.NamedChild(i)
			if c.Kind() == "return_statement" && c.NamedChildCount() == 1 {
				if ret != nil {
					return nil, 0, false
				}
				ret = c.NamedChild(0)
			}
		}
	}
	ret = unwrapTS(ret)
	if ret == nil {
		return nil, 0, false
	}
	if isFunction(ret) {
		index, found := -1, 0
		var auth []analysis.Evidence
		for i, p := range params {
			if p == "" {
				continue
			}
			if a, ok := forwardsTo(m, ret, p); ok {
				index, auth = i, a
				found++
			}
		}
		return auth, index, found == 1
	}
	if auth, index, ok := s.passesHandlerOn(m, wrapper, ret, params, depth); ok {
		return auth, index, true
	}
	if ret.Kind() == "call_expression" && len(params) == 1 && params[0] != "" {
		args := ret.ChildByFieldName("arguments")
		if args == nil || args.NamedChildCount() != 1 || !isFunction(args.NamedChild(0)) {
			return nil, 0, false
		}
		wm, outer := s.resolveCall(m, ret)
		if wm == nil || outer == nil || !supportedCallee(outer) {
			return nil, 0, false
		}
		outerAuth, outerIndex, ok := s.forwardingWrapper(wm, outer, depth+1)
		if !ok || outerIndex != 0 {
			return nil, 0, false
		}
		own, ok := forwardsTo(m, args.NamedChild(0), params[0])
		if !ok {
			return nil, 0, false
		}
		return append(append(outerAuth, wm.evidence("wrapper_definition", outer)), own...), 0, true
	}
	return nil, 0, false
}

// passesHandlerOn verifies a factory that returns a call of another verified
// forwarding wrapper and hands it one of its own parameters, unchanged, in that
// wrapper's handler position: `const post = (run) => endpoint(['POST'], run)`.
// The parameter has no other use in the factory, so nothing else can call,
// replace or wrap the handler. The rule reads structure only and names no helper.
func (s *moduleSet) passesHandlerOn(m *sourceModule, wrapper, ret *sitter.Node, params []string, depth int) ([]analysis.Evidence, int, bool) {
	if ret.Kind() != "call_expression" {
		return nil, 0, false
	}
	args := ret.ChildByFieldName("arguments")
	if args == nil {
		return nil, 0, false
	}
	wm, outer := s.resolveCall(m, ret)
	if wm == nil || outer == nil || !supportedCallee(outer) {
		return nil, 0, false
	}
	outerAuth, outerIndex, ok := s.forwardingWrapper(wm, outer, depth+1)
	if !ok || uint(outerIndex) >= args.NamedChildCount() || callHasSpread(ret) {
		return nil, 0, false
	}
	passed := unwrapTS(args.NamedChild(uint(outerIndex)))
	if passed == nil || passed.Kind() != "identifier" {
		return nil, 0, false
	}
	name := passed.Utf8Text(m.src)
	body := wrapper.ChildByFieldName("body")
	for i, p := range params {
		if p == "" || p != name {
			continue
		}
		if identifierUses(body, name, m.src) != 1 {
			return nil, 0, false
		}
		return append(append([]analysis.Evidence{}, outerAuth...), wm.evidence("wrapper_definition", outer)), i, true
	}
	return nil, 0, false
}

// identifierUses counts the identifier nodes named name under n.
func identifierUses(n *sitter.Node, name string, src []byte) int {
	if n == nil {
		return 0
	}
	count := 0
	if (n.Kind() == "identifier" || n.Kind() == "shorthand_property_identifier") && n.Utf8Text(src) == name {
		count++
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		count += identifierUses(n.NamedChild(i), name, src)
	}
	return count
}

// wrapperParameters lists a factory's parameter names in order, with "" for a
// pattern or defaulted parameter, which can never be the forwarded handler.
func wrapperParameters(fn *sitter.Node, src []byte) []string {
	p := fn.ChildByFieldName("parameters")
	if p == nil {
		if p = fn.ChildByFieldName("parameter"); p != nil && p.Kind() == "identifier" {
			return []string{p.Utf8Text(src)}
		}
		return nil
	}
	var names []string
	for i := uint(0); i < p.NamedChildCount(); i++ {
		n := p.NamedChild(i)
		if n.Kind() == "comment" {
			continue
		}
		if n.Kind() == "required_parameter" && n.ChildByFieldName("value") == nil {
			n = n.ChildByFieldName("pattern")
		}
		if n != nil && n.Kind() == "identifier" {
			names = append(names, n.Utf8Text(src))
		} else {
			names = append(names, "")
		}
	}
	return names
}

func forwardsTo(m *sourceModule, fn *sitter.Node, inner string) ([]analysis.Evidence, bool) {
	params := plainParameters(fn, m.src)
	if len(params) < 1 {
		return nil, false
	}
	calls := 0
	ok := true
	var auth []analysis.Evidence
	walkCalls(fn.ChildByFieldName("body"), func(call *sitter.Node) {
		callee := call.ChildByFieldName("function")
		if callee == nil || callee.Kind() != "identifier" || callee.Utf8Text(m.src) != inner {
			return
		}
		calls++
		args := call.ChildByFieldName("arguments")
		for i, p := range params {
			if i > 1 {
				break
			}
			if args == nil || args.NamedChildCount() <= uint(i) || args.NamedChild(uint(i)).Kind() != "identifier" || args.NamedChild(uint(i)).Utf8Text(m.src) != p {
				ok = false
			}
		}
	})
	if calls != 1 || !ok {
		return nil, false
	}
	body := fn.ChildByFieldName("body")
	for _, p := range params[:min(2, len(params))] {
		if writesName(body, p, m.src) {
			return nil, false
		}
	}
	if body != nil && body.Kind() == "statement_block" {
		for i := uint(0); i < body.NamedChildCount(); i++ {
			c := body.NamedChild(i)
			if c.Kind() == "if_statement" {
				auth = append(auth, m.evidence("authorization_context", c))
			}
		}
	}
	return auth, true
}

func writesName(n *sitter.Node, name string, src []byte) bool {
	if n == nil {
		return false
	}
	found := false
	var visit func(*sitter.Node)
	visit = func(c *sitter.Node) {
		if found {
			return
		}
		switch c.Kind() {
		case "assignment_expression", "augmented_assignment_expression":
			if l := c.ChildByFieldName("left"); l != nil && l.Kind() == "identifier" && l.Utf8Text(src) == name {
				found = true
			}
		case "variable_declarator":
			if l := c.ChildByFieldName("name"); l != nil && l.Kind() == "identifier" && l.Utf8Text(src) == name {
				found = true
			}
		}
		for i := uint(0); i < c.NamedChildCount(); i++ {
			visit(c.NamedChild(i))
		}
	}
	visit(n)
	return found
}

// nextParam is a handler parameter: a name, or an object pattern's fields.
type nextParam struct {
	name   string
	fields map[string]string // object pattern: property -> local name
	keys   []string          // fields' properties in source order
	node   *sitter.Node
}

func nextParams(fn *sitter.Node, src []byte) []nextParam {
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		if p := fn.ChildByFieldName("parameter"); p != nil && p.Kind() == "identifier" {
			return []nextParam{{name: p.Utf8Text(src), node: p}}
		}
		return nil
	}
	var out []nextParam
	for i := uint(0); i < params.NamedChildCount(); i++ {
		n := params.NamedChild(i)
		if n.Kind() == "required_parameter" || n.Kind() == "optional_parameter" {
			n = n.ChildByFieldName("pattern")
		}
		if n != nil && n.Kind() == "assignment_pattern" {
			n = n.ChildByFieldName("left")
		}
		p := nextParam{node: n}
		if n != nil && n.Kind() == "identifier" {
			p.name = n.Utf8Text(src)
		} else if n != nil && n.Kind() == "object_pattern" {
			p.fields = map[string]string{}
			for j := uint(0); j < n.NamedChildCount(); j++ {
				b := n.NamedChild(j)
				switch b.Kind() {
				case "shorthand_property_identifier_pattern":
					p.fields[b.Utf8Text(src)] = b.Utf8Text(src)
					p.keys = append(p.keys, b.Utf8Text(src))
				case "pair_pattern":
					k, v := b.ChildByFieldName("key"), b.ChildByFieldName("value")
					if k != nil && v != nil && v.Kind() == "identifier" {
						p.fields[k.Utf8Text(src)] = v.Utf8Text(src)
						p.keys = append(p.keys, k.Utf8Text(src))
					}
				}
			}
		}
		out = append(out, p)
	}
	return out
}

// analyzeNextHandler runs the shared flow over one Next.js entry. The adapter
// supplies only acquisition: the entry, the request and context bindings and
// web-request origins. Sinks, guards and claims are the shared engine's.
func (s *moduleSet) analyzeNextHandler(out *analysis.AnalysisReport, m *sourceModule, r analysis.Route, ex nextExport, p *nextProject, segments []nextSegment, surface, router string) {
	e := parse.HTTPEntry(r, m.evidence("entry_registration", ex.decl), m.file+":"+m.hash+":nextjs")
	e.HTTP.SourcePath = r.PathPattern
	e.HTTP.Router = router
	e.HTTP.Surface = surface
	for _, seg := range segments {
		e.HTTP.Segments = append(e.HTTP.Segments, seg.raw)
	}
	e.HTTP.Aliases = s.nextAliases(p, r.PathPattern)
	e.Gaps = append([]analysis.Gap{}, ex.gaps...)
	var res nextResolved
	if ex.value != nil {
		res = s.nextHandler(ex.owner, ex.value, 0)
	} else {
		res = nextResolved{gaps: []analysis.Gap{}}
	}
	e.Gaps = append(e.Gaps, res.gaps...)
	if res.fn == nil || res.module == nil {
		parse.RegisterInvocation(out, e, nil, "filesystem_route", nil, e.Gaps)
		noteHTTPDeclaration(out, r, nil)
		return
	}
	if res.module.tree.RootNode().HasError() {
		e.Gaps = append(e.Gaps, analysis.Gap{Kind: "parse_error", Detail: "handler module has syntax errors", At: parse.Span(res.module.file, res.fn)})
		parse.RegisterInvocation(out, e, nil, "filesystem_route", nil, e.Gaps)
		noteHTTPDeclaration(out, r, nil)
		return
	}
	hm, fn := res.module, res.fn
	body := fn.ChildByFieldName("body")
	r.Handler = analysis.Symbol{Name: ex.name, Kind: "function", Span: parse.Span(hm.file, fn)}
	params := nextParams(fn, hm.src)
	web := &webState{project: p, segments: map[string]nextSegment{}, framework: r.Framework, surface: surface}
	for _, seg := range segments {
		if seg.param != "" {
			web.segments[seg.param] = seg
		}
	}
	req := ""
	page := surface == "page" || surface == "page_metadata"
	action := surface == "server_action"
	if action {
		params = nil
	}
	if page {
		// A Server Component receives props, not a request.
		if len(params) > 0 && params[0].fields != nil {
			web.paramsName = params[0].fields["params"]
			web.searchParamsName = params[0].fields["searchParams"]
		} else if len(params) > 0 {
			web.context = params[0].name
		}
		params = nil
	}
	if len(params) > 0 && params[0].name != "" {
		req = params[0].name
	}
	if len(params) > 1 {
		web.context = params[1].name
		if params[1].fields != nil {
			web.paramsName = params[1].fields["params"]
		}
	}
	context := append([]analysis.Evidence{}, res.wrappers...)
	context = append(context, res.auth...)
	evidence := hm.evidence("handler", body)
	inputs := []analysis.InputBinding{}
	if req != "" {
		inputs = append(inputs, parse.HTTPInput("http.request", req, parameterEvidence(hm, body, 0)))
	} else if len(params) > 0 && router == "app" && !page {
		e.Gaps = append(e.Gaps, analysis.Gap{Kind: "request_projection_unresolved", Detail: "request parameter uses an unsupported projection", At: parse.Span(hm.file, fn)})
	}
	response := ""
	if router == "pages" && len(params) > 1 && params[1].name != "" {
		response = params[1].name
		web.context = ""
		inputs = append(inputs, parse.HTTPInput("http.response", response, parameterEvidence(hm, body, 1)))
	}
	s.rememberNodeHTTP(e, m, hm, routeRegistration{call: ex.decl}, body, req, "", context)
	if c := s.nodeHTTP[e.ID]; c != nil {
		c.controls = append(c.controls, res.auth...)
		c.stages = append(c.stages, s.nextMiddlewareStages(p, r.PathPattern, surface)...)
	}
	invocation := parse.RegisterInvocation(out, e, &evidence, "filesystem_route", inputs, e.Gaps)
	entryIndex := len(out.Entries) - 1
	f := flow{report: out, module: hm, set: s, entry: e, invocation: invocation, registration: m,
		env: map[string]value{}, context: append([]analysis.Evidence{m.evidence("registration", ex.decl), evidence}, context...),
		gaps: append([]analysis.Gap{}, e.Gaps...), helpers: &helperExpansion{budget: 24, stack: map[string]bool{}}, facts: newInputFacts(), web: web}
	if e.Kind == "http" {
		f.configuredLogs = &parse.ConfiguredLogging{}
	}
	f.seedInvocation()
	if action {
		f.actionParameters(fn)
	}
	// The middleware stage is entry context (authorization), not a destination control.
	if c := s.nodeHTTP[e.ID]; c != nil {
		for _, st := range c.stages {
			out.InvocationContexts[len(out.InvocationContexts)-1].Controls = append(out.InvocationContexts[len(out.InvocationContexts)-1].Controls, analysis.ApplicableControl{InvocationContextID: invocation.ID, DispatchBindingID: invocation.DispatchBindingID, Evidence: st.Evidence})
		}
	}
	for _, g := range s.nextMiddlewareGaps(p) {
		f.gaps = append(f.gaps, g)
	}
	// Extra wrapper arguments (an authenticated user) are values the wrapper
	// derived; they are not request origins and carry no gap of their own.
	for i := 2; i < len(params); i++ {
		if params[i].name != "" && len(res.wrappers) > 0 {
			f.env[params[i].name] = value{}
		}
	}
	if router == "pages" {
		// Pages Router handlers use the Express-shaped req.query/body/cookies members.
		f.web = nil
	}
	if page && surface == "page" && router == "app" {
		s.pageLayoutStages(out, m, p, e, invocation)
	}
	f.statements(body)
	f.finishValidation()
	out.Uses = append(out.Uses, f.uses...)
	out.Uses = append(out.Uses, f.configuredLogs.Uses()...)
	e.Gaps = append(e.Gaps, f.gaps[len(e.Gaps):]...)
	out.Entries[entryIndex].Gaps = e.Gaps
	noteHTTPDeclaration(out, r, context)
}

// nextAliases lists literal rewrite sources whose destination reaches pattern.
func (s *moduleSet) nextAliases(p *nextProject, pattern string) []string {
	cfg := s.nextConfig(p)
	if cfg == nil {
		return nil
	}
	var out []string
	for _, rw := range cfg.rewrites {
		dest := strings.ReplaceAll(rw.destination, ":path*", ":path")
		pat := pattern
		pat = strings.ReplaceAll(pat, "*?", "")
		pat = strings.ReplaceAll(pat, "*", "")
		if routePatternMatch(pat, strings.ReplaceAll(dest, "*", "")) || strings.TrimSuffix(dest, "/:path") == strings.TrimSuffix(pat, "/:path") {
			out = append(out, rw.source)
		}
	}
	sort.Strings(out)
	return out
}

// nextClaimFacts names the library and validation facts of a Next.js claim.
func (s *moduleSet) nextClaimFacts(use analysis.CandidateUse) []string {
	var out []string
	if fact := s.sqlStatementFact(use); fact != "" {
		out = append(out, fact+": "+use.Sink.Text+" at "+use.Sink.Span.File)
	}
	seen := map[string]bool{}
	for _, d := range use.Dependencies {
		for _, t := range d.Transfers {
			if t.Kind == "validated_parse" && !seen[t.Text] {
				seen[t.Text] = true
				out = append(out, "zod_schema_supplied: "+t.Text+" at "+t.Span.File)
			}
		}
	}
	return out
}
