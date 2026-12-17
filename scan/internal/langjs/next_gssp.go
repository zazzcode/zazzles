package langjs

import (
	"path"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// pagesPageEntries registers a Pages Router page that exports
// getServerSideProps as a GET entry. getServerSideProps runs per request on
// the server with a context whose query, params and req are request data; the
// props it returns are the page component's props for the server render. One
// flow covers both stages, so a request value that reaches a raw-HTML or URL
// sink in the component through props is one record. Pages without
// getServerSideProps have no per-request server input and are analyzed as
// browser modules only.
func (s *moduleSet) pagesPageEntries(out *analysis.AnalysisReport, m *sourceModule, p *nextProject) {
	if p.pagesDir == "" || !strings.HasPrefix(m.file, p.pagesDir+"/") || strings.HasPrefix(m.file, p.pagesDir+"/api/") {
		return
	}
	rel := strings.TrimPrefix(m.file, p.pagesDir+"/")
	base, ext := nextFileBase(rel)
	if !nextSourceExt(ext) || strings.HasPrefix(base, "_") || base == "404" || base == "500" {
		return
	}
	var segments []string
	if dir := path.Dir(rel); dir != "." {
		segments = strings.Split(dir, "/")
	}
	if base != "index" {
		segments = append(segments, base)
	}
	pattern, converted, routable := nextRoutePattern(segments)
	if !routable {
		return
	}
	var gssp, component, static *nextExport
	exports := s.nextExports(m, 0)
	for i := range exports {
		switch exports[i].name {
		case "getStaticProps":
			static = &exports[i]
		case "getInitialProps", "getServerSideProps":
			gssp = &exports[i]
		case "default":
			component = &exports[i]
		}
	}
	if static != nil {
		ps := &practiceSet{out: out, seen: map[string]bool{}}
		ps.add("NEXT-BUILD", "Build-time page data", "observed", "getStaticProps executes at build/revalidation time; it is not a per-request input entry", pattern, m.evidence("build_time_entry", static.decl))
	}
	page := pageComponent{}
	if component != nil {
		page = s.pageComponent(component.owner, component.value, 0)
	}
	if gssp == nil {
		gssp = s.pagesInitialProps(m, component, page)
	}
	if component != nil {
		if cres := s.nextHandler(component.owner, component.value, 0); cres.fn != nil {
			page = pageComponent{fn: originRef{m: cres.module, n: cres.fn}} // a wrapper that is read
		}
	}
	// The code around the component does not run before the data function. Only the records of
	// the render get its limit; the entry says that it was not read.
	around := []analysis.Gap{}
	for _, g := range page.gaps {
		g.Kind = "unresolved_handler"
		around = append(around, g)
	}
	if gssp == nil {
		return
	}
	r := analysis.Route{ID: "nextjs-pages-page:" + m.file, Method: "GET", PathPattern: pattern, Framework: "nextjs-pages", Registration: parse.Span(m.file, gssp.decl)}
	e := parse.HTTPEntry(r, m.evidence("entry_registration", gssp.decl), m.file+":"+m.hash+":nextjs")
	e.HTTP.SourcePath = pattern
	e.HTTP.Router = "pages"
	e.HTTP.Surface = "page"
	for _, seg := range converted {
		e.HTTP.Segments = append(e.HTTP.Segments, seg.raw)
	}
	e.HTTP.Aliases = s.nextAliases(p, pattern)
	e.Gaps = append([]analysis.Gap{}, gssp.gaps...)
	res := nextResolved{gaps: []analysis.Gap{}}
	if gssp.value != nil && gssp.value.Kind() == "method_definition" {
		res.module, res.fn = gssp.owner, gssp.value
	} else if gssp.value != nil {
		res = s.nextHandler(gssp.owner, gssp.value, 0)
	} else if gssp.name == "getInitialProps" {
		res.gaps = append(res.gaps, analysis.Gap{Kind: "unresolved_handler", Detail: "getInitialProps of the page class is not read", At: parse.Span(m.file, gssp.decl)})
	}
	e.Gaps = append(e.Gaps, res.gaps...)
	if res.fn == nil || res.module == nil || res.module.tree.RootNode().HasError() {
		if res.module != nil && res.module.tree.RootNode().HasError() {
			e.Gaps = append(e.Gaps, analysis.Gap{Kind: "parse_error", Detail: "page module has syntax errors", At: parse.Span(res.module.file, res.fn)})
		}
		e.Gaps = append(e.Gaps, around...)
		parse.RegisterInvocation(out, e, nil, "filesystem_route", nil, e.Gaps)
		noteHTTPDeclaration(out, r, nil)
		return
	}
	hm, fn := res.module, res.fn
	body := fn.ChildByFieldName("body")
	r.Handler = analysis.Symbol{Name: gssp.name, Kind: "function", Span: parse.Span(hm.file, fn)}
	inputs := []analysis.InputBinding{}
	req := ""
	params := nextParams(fn, hm.src)
	paramEvidence := parameterEvidence(hm, body, 0)
	if len(params) > 0 {
		switch {
		case params[0].name != "":
			// context.query / context.params mirror req.query / req.params.
			req = params[0].name
			inputs = append(inputs, parse.HTTPInput("http.request", req, paramEvidence))
		case params[0].fields != nil:
			// Source order keeps invocation inputs, and so candidate IDs, stable.
			for _, key := range params[0].keys {
				local := params[0].fields[key]
				switch key {
				case "query":
					inputs = append(inputs, parse.HTTPInput("http.query", local, paramEvidence))
				case "params":
					inputs = append(inputs, parse.HTTPInput("http.params", local, paramEvidence))
				case "req":
					req = local
					inputs = append(inputs, parse.HTTPInput("http.request", local, paramEvidence))
				}
			}
		}
	}
	context := append([]analysis.Evidence{}, res.wrappers...)
	context = append(context, res.auth...)
	evidence := hm.evidence("handler", body)
	s.rememberNodeHTTP(e, m, hm, routeRegistration{call: gssp.decl}, body, req, "", context)
	invocation := parse.RegisterInvocation(out, e, &evidence, "filesystem_route", inputs, e.Gaps)
	entryIndex := len(out.Entries) - 1
	f := flow{report: out, module: hm, set: s, entry: e, invocation: invocation, registration: m,
		env: map[string]value{}, context: append([]analysis.Evidence{m.evidence("registration", gssp.decl), evidence}, context...),
		gaps: append([]analysis.Gap{}, e.Gaps...), helpers: &helperExpansion{budget: 24, stack: map[string]bool{}}, facts: newInputFacts()}
	f.seedInvocation()
	f.nextData = true
	if gssp.name == "getInitialProps" {
		f.unreadThis(fn)
	}
	f.statements(body)
	f.nextData = false
	// Stage 2: the page component renders with the returned props.
	if component != nil && component.value != nil {
		if page.found() {
			props := value{}
			for _, ret := range f.returns {
				if gssp.name == "getInitialProps" {
					props = combine(props, ret)
				}
				if p, ok := ret.fields["props"]; ok {
					props = combine(props, p)
				}
			}
			f.request, f.response, f.parts = "", "", nil
			f.env = map[string]value{}
			f.web = &webState{project: p, segments: map[string]nextSegment{}, framework: r.Framework, surface: "page"}
			before := len(f.uses)
			f.renderPage(page, props)
			for i := range f.uses[before:] {
				u := &f.uses[before+i]
				u.Gaps = append(slices.Clip(u.Gaps), page.gaps...)
			}
		} else {
			f.gaps = append(f.gaps, analysis.Gap{Kind: "unresolved_handler", Detail: "the page component is not read", At: parse.Span(component.owner.file, component.value)})
		}
	}
	f.finishValidation()
	out.Uses = append(out.Uses, f.uses...)
	e.Gaps = append(append(e.Gaps, f.gaps[len(e.Gaps):]...), around...)
	if f.helpers.pageLimit != nil {
		e.Gaps = append(e.Gaps, *f.helpers.pageLimit)
	}
	out.Entries[entryIndex].Gaps = e.Gaps
	noteHTTPDeclaration(out, r, context)
}

// renderFunction reads a page component that is a function with the props of the server.
func (f *flow) renderFunction(fn *sitter.Node, props value) {
	f.context = append(f.context, f.module.evidence("page_component", fn))
	if params := nextParams(fn, f.module.src); len(params) > 0 {
		switch {
		case params[0].name != "":
			f.env[params[0].name] = props
		case params[0].fields != nil:
			for key, local := range params[0].fields {
				if v, ok := props.fields[key]; ok {
					f.env[local] = f.transfer(v, "page_props", params[0].node)
				} else {
					f.env[local] = value{}
				}
			}
		}
	}
	if body := fn.ChildByFieldName("body"); body != nil {
		if body.Kind() == "statement_block" {
			f.statements(body)
		} else {
			f.eval(body)
		}
	}
}

// serverReactState binds `const [x, setX] = useState(init)` during a server
// render: the rendered state is the initial value; setters run only in the
// browser and are not traversed here.
func (f *flow) serverReactState(d, pattern *sitter.Node) bool {
	if f.web == nil || f.web.surface != "page" || f.client != nil || pattern.Kind() != "array_pattern" {
		return false
	}
	init := unwrapTS(d.ChildByFieldName("value"))
	if init == nil || init.Kind() != "call_expression" {
		return false
	}
	hook := reactHook(f.module, init.ChildByFieldName("function"), "useState", "useReducer", "useTransition", "useOptimistic")
	if hook == "" {
		return false
	}
	initial := value{}
	if args := init.ChildByFieldName("arguments"); args != nil && args.NamedChildCount() > 0 && (hook == "useState" || hook == "useOptimistic") {
		if a := args.NamedChild(0); !isFunction(a) {
			initial = f.transfer(f.eval(a), "react_state", d)
		}
	}
	for i := uint(0); i < pattern.NamedChildCount(); i++ {
		if c := pattern.NamedChild(i); c.Kind() == "identifier" {
			if i == 0 {
				f.env[c.Utf8Text(f.module.src)] = initial
			} else {
				f.env[c.Utf8Text(f.module.src)] = value{}
			}
		}
	}
	return true
}
