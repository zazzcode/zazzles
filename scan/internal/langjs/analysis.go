// Package langjs is the JavaScript/TypeScript language adapter: Node HTTP
// frameworks (Express, Next.js), browser frameworks, GraphQL and gRPC entries,
// with bounded module, value and control flow. It builds the base report that
// parse.Assemble requires for a full scan, and it owns the browser bridge
// (AnalyzeInlineScripts) that internal/langpy uses for inline scripts in
// templates. It builds on the language core API exported by internal/parse
// (core_api.go). Run produces the JS/TS report and Routes the JS/TS part of the
// route inventory; only internal/pipeline calls them.
package langjs

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/guidelines"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Run resolves JS/TS route and browser entries and extracts bounded
// security evidence. It always returns the base report with its fixed
// limitations; a repository with no JS/TS files opens no grammar and loads no
// module. A non-empty entry must be a normalized, selected JS/TS file.
func Run(inv parse.Inventory, entry string, checks []analysis.Check, options parse.Options) (*analysis.AnalysisReport, error) {
	set, selected, err := openJavaScriptSet(inv)
	if err != nil {
		return nil, err
	}
	defer set.close()
	return set.javascriptReport(selected, entry, checks, options)
}

// openJavaScriptSet allows the inventory's JS/TS files in walk order. It opens
// the grammars only when there is at least one such file.
func openJavaScriptSet(inv parse.Inventory) (*moduleSet, []string, error) {
	var ps *parsers
	if inv.HasLanguage(lang.JavaScript, lang.TypeScript) {
		var err error
		if ps, err = newParsers(); err != nil {
			return nil, nil, err
		}
	}
	set := &moduleSet{root: inv.Root, inputs: inv.Inputs, sensitiveFields: inv.SensitiveFields, parsers: ps, modules: map[string]*sourceModule{}, allowed: map[string]bool{}}
	if newModuleSetHook != nil {
		newModuleSetHook(set)
	}
	var selected []string
	for _, f := range inv.Files {
		if f.Language == lang.JavaScript || f.Language == lang.TypeScript {
			set.allowed[f.Path] = true
			selected = append(selected, f.Path)
		}
	}
	return set, selected, nil
}

func (s *moduleSet) javascriptReport(selected []string, entry string, checks []analysis.Check, options parse.Options) (*analysis.AnalysisReport, error) {
	logging, checks := analysis.SplitLoggingChecks(checks)
	root := s.root
	out0 := &analysis.AnalysisReport{}
	s.detectNextProjects(selected)
	if entry == "" {
		selected = s.applyNextScope(out0, selected)
	}
	if entry != "" {
		entry = filepath.ToSlash(filepath.Clean(entry))
		if !s.allowed[entry] {
			return nil, fmt.Errorf("entry must be a selected JS/TS file relative to target root: %s", entry)
		}
		if s.inputs != nil {
			for _, file := range selected {
				if file != entry {
					s.inputs.RecordPathExclusion(file, "registration", "entry_not_selected")
				}
			}
		}
		selected = []string{entry}
	}
	s.routeObjects = map[string]bool{}
	out := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, Root: root, Entries: []analysis.EntryPoint{}, Uses: []analysis.CandidateUse{}, Gaps: []analysis.Gap{}, Files: []analysis.Evidence{}, Limitations: []string{
		"ESM relative imports, literal CommonJS requires and direct exported handlers are resolved; dynamic imports, re-exports and mutated module bindings remain uncertain",
		"Verified Express receiver construction required, with direct registrations or route(path) chains on it; a stored route object, mount composition and effective middleware are not resolved",
		"Supported helpers bind identifier parameters and direct returns; finite literal tables and local literal-argument factories retain closure contexts. Unsupported branches/captures, wrappers, unknown calls, recursion and asynchronous continuations remain gaps",
		"SQL text, NoSQL $where strings, query documents, and request-field validation are candidate findings, not confirmed vulnerabilities",
	}}
	out.LoggingPrivacyChecks = logging
	out.Gaps = append(out.Gaps, out0.Gaps...)
	s.findStorePackages()
	s.passReceivers(selected)
	s.servers = s.findNodeServers(selected)
	for _, file := range selected {
		m, err := s.load(file)
		if err != nil {
			return nil, err
		}
		if m.tree.RootNode().HasError() {
			out.Gaps = append(out.Gaps, analysis.Gap{Kind: "parse_error", Detail: "registration file has syntax errors", At: parse.Span(file, m.tree.RootNode())})
			continue
		}
		if options.DiscoverRoutes {
			out.Discovery = s.nodeDiscoveryAlternatives(m, out.Discovery, 1000)
		}
		s.graphqlEntries(out, m)
		s.grpcEntries(out, m)
		s.nodeFrameworkEntries(out, m)
		if p := s.nextProjectFor(file); p != nil {
			s.nextRouteEntries(out, m, p)
			s.pagesAPIEntries(out, m, p)
			s.pagesPageEntries(out, m, p)
			s.nextPageEntries(out, m, p)
			s.nextActionEntries(out, m, p)
		}
		locals := map[string]*sitter.Node{}
		collectFuncs(m.tree.RootNode(), m.src, locals)
		expanded := map[uintptr]bool{}
		walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
			reg, ok := readRegistration(m.src, call)
			if !ok {
				return
			}
			if reg.receiver.Kind() != "identifier" {
				s.registrationGap(out, m, reg)
				return
			}
			if !m.receivers[reg.receiver.Utf8Text(m.src)] {
				return
			}
			receiver := reg.receiver.Utf8Text(m.src)
			if s.finiteRoutes(out, m, reg, receiver) {
				if reg.route != nil {
					expanded[reg.route.Id()] = true
				}
				return
			}
			usable := receiverUsable(m, call, receiver)
			routes, _ := routesFromCall(file, m.src, call, locals, usable)
			if len(routes) == 0 && usable {
				whole := true
				if routes, whole = s.valueRoutes(m, reg, locals); !whole {
					valueGap(out, m, reg)
				} else if reg.route != nil && len(routes) > 0 {
					expanded[reg.route.Id()] = true
				}
			}
			for _, r := range routes {
				s.analyzeRoute(out, m, m, r, reg, receiver, nil, r.PathPattern, "")
			}
			if len(routes) == 0 {
				s.registrationGap(out, m, reg)
			}
		})
		s.routeObjectGaps(out, m, expanded)
	}
	s.remainingNodeEntries(out, selected)
	s.mountedRoutes(out, selected)
	s.pathConfiguredMounts(out, selected)
	s.generalRoutes(out, selected)
	s.exposureCandidates(out, selected)
	s.configurationCandidates(out, selected)
	s.passwordHashCandidates(out, selected)
	s.finishResponseDisclosures(out)
	s.enumerationCandidates(out)
	s.authorizationCandidates(out)
	s.massAssignmentCandidates(out)
	if err := s.browser(out); err != nil {
		return nil, err
	}
	s.registerRESTResources()
	s.linkStoredXSS(out)
	// After stored links, so an own-API stored row is not read as linked.
	s.linkOwnAPIOrigins(out)
	s.linkCrossTierXSS(out)
	s.linkTokenClaims(out)
	parse.AssembleXSSClaims(out)
	s.attachStoredWriteSets(out)
	s.assembleCommandClaims(out)
	s.assemblePathClaims(out)
	s.assembleSSRFClaims(out)
	s.assembleInterpreterClaims(out)
	s.assemblePollutionClaims(out)
	// Check assembly rebuilds the use list for its own claim families; the
	// command and path claims are independent of explicit check files and are kept whole.
	var commandUses []analysis.CandidateUse
	rest := out.Uses[:0:0]
	for _, u := range out.Uses {
		if u.Kind == "command_execution_candidate" || u.Kind == "path_traversal_candidate" || u.Kind == "ssrf_candidate" || u.Code != nil || u.Redirect != nil || u.Pollution != nil {
			commandUses = append(commandUses, u)
		} else {
			rest = append(rest, u)
		}
	}
	if len(checks) > 0 {
		out.Uses = rest
		s.buildChecks(out, checks)
		out.Uses = append(out.Uses, commandUses...)
	} else {
		s.automaticQueries(out)
	}
	// After check assembly, which rebuilds the use list, and before input facts.
	s.uploadCandidates(out, selected)
	s.assembleNodeInputs(out)
	// After check assembly: a generated endpoint is an entry of its own, and an
	// explicit check must keep matching the entries registered in source.
	s.generatedResources(out, selected)
	s.nextPractice(out, selected)
	keepUnreadAround(out)
	keys := make([]string, 0, len(s.modules))
	for k := range s.modules {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		m := s.modules[k]
		out.Files = append(out.Files, m.evidence("file", m.tree.RootNode()))
	}
	for _, key := range s.texts().Files() {
		if s.modules[key] != nil {
			continue
		}
		e, _ := s.texts().Get(key)
		e.Kind, e.Text = "file", ""
		out.Files = append(out.Files, e)
	}
	for _, item := range guidelines.ForPaths(keys) {
		out.AnalysisGuidelines = append(out.AnalysisGuidelines, analysis.GuidelinesRef{ID: item.ID, Version: item.Version, Languages: item.Languages})
	}
	return out, nil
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

func (m *sourceModule) evidence(kind string, n *sitter.Node) analysis.Evidence {
	if !m.commentsReady {
		m.comments = parse.SourceComments(m.tree.RootNode(), m.src, false)
		m.commentsReady = true
	}
	modelText := ""
	if kind != "file" {
		modelText = parse.ModelSource(m.src, n.StartByte(), n.EndByte(), m.comments)
	}
	text := n.Utf8Text(m.src)
	if kind == "file" {
		text = ""
	}
	return analysis.Evidence{ModelText: modelText, Kind: kind, Text: text, Span: parse.Span(m.file, n), SHA256: m.hash}
}

func (s *moduleSet) handler(m *sourceModule, n *sitter.Node) (*sourceModule, *sitter.Node, string, []analysis.Gap) {
	gaps := []analysis.Gap{}
	if n == nil {
		return nil, nil, "", []analysis.Gap{{Kind: "unresolved_handler", Detail: "no supported handler argument"}}
	}
	unwrapped := false
	if fn, name := memberCall(n); name != nil && name.Utf8Text(m.src) == "bind" {
		if len(namedArgs(n.ChildByFieldName("arguments"))) > 1 { // show.bind(null, db) moves the request
			return nil, nil, "", []analysis.Gap{{Kind: "unresolved_factory", Detail: "bound arguments require parameter binding", At: parse.Span(m.file, n)}}
		}
		n = fn.ChildByFieldName("object") // this.show.bind(this)
	}
	if n.Kind() == "member_expression" && n.ChildByFieldName("object").Kind() == "this" {
		if refs := distinct(s.resolveRefs(m, n, nil, 0)); len(refs) == 1 && len(refs[0].fields) == 0 {
			m, n = refs[0].m, refs[0].n
		}
	}
	if n.Kind() == "identifier" || n.Kind() == "member_expression" {
		// const show = asyncHandler(async (req, res) => {}), also from another file
		if refs := distinct(s.resolveRefs(m, n, nil, 0)); len(refs) == 1 && len(refs[0].fields) == 0 && refs[0].n.Kind() == "call_expression" {
			if at := refs[0]; s.wrappedHandler(at.m, at.n.ChildByFieldName("function"), at.n.ChildByFieldName("arguments")) != nil {
				m, n = at.m, at.n
			}
		}
	}
	if n.Kind() == "call_expression" {
		fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
		if _, ok := s.transparentWrapper(m, n); ok {
			n = args.NamedChild(0)
			unwrapped = true
		} else if inner := s.wrappedHandler(m, fn, args); inner != nil {
			gaps = append(gaps, analysis.Gap{Kind: "unresolved_wrapper", Detail: "wrapper semantics not modeled", At: parse.Span(m.file, n)})
			n = inner
		}
	}
	factory := n.Kind() == "call_expression"
	if factory {
		args := n.ChildByFieldName("arguments")
		if args == nil || args.NamedChildCount() != 0 {
			return nil, nil, "", append(gaps, analysis.Gap{Kind: "unresolved_factory", Detail: "factory arguments require parameter binding", At: parse.Span(m.file, n)})
		}
		n = n.ChildByFieldName("function")
	}
	target := m
	if n != nil && (n.Kind() == "identifier" || n.Kind() == "member_expression") {
		name := n.Utf8Text(m.src)
		if unwrapped && !contractBindingStable(m, strings.Split(name, ".")[0], n) {
			return nil, nil, "", append(gaps, analysis.Gap{Kind: "unresolved_handler", Detail: "wrapped handler binding is mutable or escapes", At: parse.Span(m.file, n)})
		}
		// A method of an instance of the application's own class or constructor
		// function, handler.show where handler = new Handler(...), is resolved in
		// the scope it is written in, so a local instance is not a shadow.
		var instance []originRef
		if !unwrapped && !factory {
			instance = s.instanceMethods(m, n)
		}
		if len(instance) != 1 && shadowed(n, strings.Split(name, ".")[0], m.src) {
			return nil, nil, "", append(gaps, analysis.Gap{Kind: "unresolved_handler", Detail: "handler binding is shadowed", At: parse.Span(m.file, n)})
		}
		id := n
		target, n = s.resolve(m, name)
		if n != nil && id.Kind() == "identifier" && len(instance) != 1 {
			// A function declaration or a destructured parameter around the call, which
			// shadowed does not see, hides a function at the top of the file.
			if local, _ := s.localFunction(m, id); local {
				return nil, nil, "", append(gaps, analysis.Gap{Kind: "unresolved_handler", Detail: "handler binding is shadowed", At: parse.Span(m.file, id)})
			}
		}
		if n == nil && len(instance) == 1 {
			target, n = instance[0].m, instance[0].n
		}
	}
	if target == nil || n == nil || (!isFunction(n) && n.Kind() != "function_declaration" && n.Kind() != "method_definition") {
		return nil, nil, "", append(gaps, analysis.Gap{Kind: "unresolved_handler", Detail: "handler is not a directly resolved function", At: parse.Span(m.file, m.tree.RootNode())})
	}
	if target.tree.RootNode().HasError() {
		return nil, nil, "", append(gaps, analysis.Gap{Kind: "parse_error", Detail: "handler module has syntax errors", At: parse.Span(target.file, n)})
	}
	if unwrapped && factory && asyncFunction(n) {
		return nil, nil, "", append(gaps, analysis.Gap{Kind: "unresolved_factory", Detail: "async factory returns a promise rather than a handler", At: parse.Span(target.file, n)})
	}
	if unwrapped && !stableFunctionBinding(target, n) {
		return nil, nil, "", append(gaps, analysis.Gap{Kind: "unresolved_handler", Detail: "wrapped callable binding is mutable", At: parse.Span(target.file, n)})
	}
	if factory {
		body := n.ChildByFieldName("body")
		var returned *sitter.Node
		if body != nil && isFunction(body) {
			returned = body
		}
		// `() => handler` returns a named function of the same module.
		if body != nil && body.Kind() == "identifier" {
			if hm, fn := s.resolve(target, body.Utf8Text(target.src)); hm == target && fn != nil && supportedCallee(fn) {
				returned = fn
			}
		}
		if body != nil && !isFunction(body) {
			for i := uint(0); i < body.NamedChildCount(); i++ {
				c := body.NamedChild(i)
				if c.Kind() == "return_statement" && c.NamedChildCount() == 1 && isFunction(c.NamedChild(0)) {
					if returned != nil {
						return nil, nil, "", append(gaps, analysis.Gap{Kind: "unresolved_factory", Detail: "multiple returned handlers", At: parse.Span(target.file, body)})
					}
					returned = c.NamedChild(0)
				}
			}
		}
		n = returned
	}
	if n == nil {
		return nil, nil, "", append(gaps, analysis.Gap{Kind: "unresolved_factory", Detail: "no direct returned function", At: parse.Span(target.file, target.tree.RootNode())})
	}
	if unwrapped && !stableFunctionBinding(target, n) {
		return nil, nil, "", append(gaps, analysis.Gap{Kind: "unresolved_handler", Detail: "returned handler binding is mutable", At: parse.Span(target.file, n)})
	}
	params := n.ChildByFieldName("parameters")
	req := ""
	if params != nil && params.NamedChildCount() > 0 {
		p := params.NamedChild(0)
		if p.Kind() == "required_parameter" || p.Kind() == "optional_parameter" {
			p = p.ChildByFieldName("pattern")
		}
		if p != nil && p.Kind() == "identifier" {
			req = p.Utf8Text(target.src)
		}
	}
	if req == "" {
		// An object pattern binds request members (hardening 3 D-1). The request
		// name stays empty; requestParts gives the flow the bound names.
		if p := plainOrDestructuredParameters(n, target.src); p.destructured && !p.unsupported {
			return target, n.ChildByFieldName("body"), "", gaps
		}
		return target, n.ChildByFieldName("body"), "", append(gaps, analysis.Gap{Kind: "request_projection_unresolved", Detail: "request parameter uses an unsupported projection", At: parse.Span(target.file, n)})
	}
	return target, n.ChildByFieldName("body"), req, gaps
}

// localFunction reports that a name is bound in a function around it, and lists the
// functions that it names. With more than one definition it lists none.
func (s *moduleSet) localFunction(m *sourceModule, id *sitter.Node) (bool, []originRef) {
	defs := s.nameDefs(m, id)
	for _, d := range defs {
		bound := d.at
		if bound == nil && d.imp == nil {
			bound = d.ref.n
		}
		if d.param != nil || bound != nil && enclosingFunction(bound) != nil {
			if len(defs) > 1 {
				return true, nil
			}
			return true, distinct(s.functionsOf(m, id))
		}
	}
	return false, nil
}

func shadowed(call *sitter.Node, name string, src []byte) bool {
	for p := call.Parent(); p != nil; p = p.Parent() {
		params := p.ChildByFieldName("parameters")
		if params != nil {
			for i := uint(0); i < params.NamedChildCount(); i++ {
				param := params.NamedChild(i)
				if param.Kind() == "required_parameter" || param.Kind() == "optional_parameter" {
					param = param.ChildByFieldName("pattern")
				}
				if param != nil && param.Kind() == "identifier" && param.Utf8Text(src) == name {
					return true
				}
			}
		}
		if p.Kind() == "statement_block" {
			for i := uint(0); i < p.NamedChildCount(); i++ {
				d := p.NamedChild(i)
				if d.Kind() != "lexical_declaration" && d.Kind() != "variable_declaration" {
					continue
				}
				for j := uint(0); j < d.NamedChildCount(); j++ {
					n := d.NamedChild(j).ChildByFieldName("name")
					if n != nil && n.Utf8Text(src) == name {
						return true
					}
				}
			}
		}
	}
	return false
}

// parameterReceiver accepts a declared function's receiver parameter only when a
// same-module call supplies a module-level Express receiver at that position.
func parameterReceiver(m *sourceModule, call *sitter.Node, receiver string) bool {
	return len(parameterReceivers(m, call, receiver)) > 0
}

func oneObject(places []receiverPlace) bool {
	return len(places) > 0 && !slices.ContainsFunc(places, func(p receiverPlace) bool { return p.object != places[0].object })
}

// callsNamed lists the calls of a plain name.
func (m *sourceModule) callsNamed(name string) []*sitter.Node {
	if m.callsByName == nil {
		m.callsByName = map[string][]*sitter.Node{}
		walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
			if callee := call.ChildByFieldName("function"); callee != nil && callee.Kind() == "identifier" {
				text := callee.Utf8Text(m.src)
				m.callsByName[text] = append(m.callsByName[text], call)
			}
		})
	}
	return m.callsByName[name]
}

// parameterReceivers lists the receivers that calls pass for the parameter, in
// this module or in another one.
func parameterReceivers(m *sourceModule, call *sitter.Node, receiver string) []receiverPlace {
	for p := call.Parent(); p != nil; p = p.Parent() {
		params := p.ChildByFieldName("parameters")
		if params == nil {
			continue
		}
		if places := m.passedReceivers[p.Id()][receiver]; len(places) > 0 {
			return places
		}
		name := p.ChildByFieldName("name")
		if p.Kind() != "function_declaration" || name == nil {
			return nil
		}
		declared := m.funcs[name.Utf8Text(m.src)]
		if declared == nil || declared.StartByte() != p.StartByte() {
			return nil
		}
		pos := -1
		for i := uint(0); i < params.NamedChildCount(); i++ {
			v := params.NamedChild(i)
			if v.Kind() == "required_parameter" || v.Kind() == "optional_parameter" {
				v = v.ChildByFieldName("pattern")
			}
			if v != nil && v.Kind() == "identifier" && v.Utf8Text(m.src) == receiver {
				pos = int(i)
			}
		}
		if pos < 0 {
			return nil
		}
		key := fmt.Sprintf("%d:%d", p.StartByte(), pos)
		if known, ok := m.parameterPlaces[key]; ok {
			return known
		}
		if m.parameterPlaces == nil {
			m.parameterPlaces = map[string][]receiverPlace{}
		}
		m.parameterPlaces[key] = nil // for a function that calls itself
		var found []receiverPlace
		verified := false
		for _, site := range m.callsNamed(name.Utf8Text(m.src)) {
			args := site.ChildByFieldName("arguments")
			if args == nil || args.NamedChildCount() <= uint(pos) {
				continue
			}
			// A call that passes something that is not read still runs the function.
			place := placeOf(m, fmt.Sprintf("argument:%d", site.StartByte()), site, p)
			if arg := args.NamedChild(uint(pos)); arg.Kind() == "identifier" && m.receivers[arg.Utf8Text(m.src)] {
				// The receiver itself, or the parameter of a function that passes it on.
				if text := arg.Utf8Text(m.src); receiverUsable(m, site, text) {
					verified = true
					if outer := receiverPlaces(m, arg, text); oneObject(outer) {
						place.object = outer[0].object
					}
				}
			}
			found = append(found, place)
		}
		if !verified {
			return nil
		}
		// run(add): what the function gets there is not read.
		for _, id := range m.identifiers(name.Utf8Text(m.src)) {
			if q := id.Parent(); !sameNode(id, name) && !exported(m, id) && q.Kind() != "call_expression" {
				found = append(found, placeOf(m, fmt.Sprintf("argument:%d", id.StartByte()), id, p))
			}
		}
		m.parameterPlaces[key] = found
		return found
	}
	return nil
}
