package langjs

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// nodeHTTPContext is adapter output consumed by common source/flow assembly.
// No adapter chooses a database contract or a vulnerability status.
type nodeHTTPContext struct {
	pathOnly              bool
	pathIndex             int
	entry                 analysis.EntryPoint
	registration, handler *sourceModule
	route                 routeRegistration
	body                  *sitter.Node
	request, receiver     string
	stages                []analysis.InputStage
	controls              []analysis.Evidence
	gaps                  []analysis.Gap
}

func (s *moduleSet) rememberNodeHTTP(e analysis.EntryPoint, m, hm *sourceModule, route routeRegistration, body *sitter.Node, req, receiver string, context []analysis.Evidence) {
	if e.HTTP == nil {
		return
	}
	if s.nodeHTTP == nil {
		s.nodeHTTP = map[string]*nodeHTTPContext{}
	}
	c := &nodeHTTPContext{entry: e, registration: m, handler: hm, route: route, body: body, request: req, receiver: receiver}
	if e.HTTP.Framework != "express" && !nextFramework(e.HTTP.Framework) {
		c.controls, c.gaps, c.stages = s.nodeHTTPControls(m, route.call, route.server)
	}
	s.nodeHTTP[e.ID] = c
}

// nodeFrameworkEntries adds the routes of one file, in the order of the source.
func (s *moduleSet) nodeFrameworkEntries(out *analysis.AnalysisReport, m *sourceModule) {
	uses := s.servers.uses[m.file]
	sort.SliceStable(uses, func(i, j int) bool { return uses[i].call.StartByte() < uses[j].call.StartByte() })
	for _, use := range uses {
		s.nodeRoute(out, m, use.call, use.server)
	}
	for _, gap := range s.servers.gaps[m.file] {
		addNodeGap(out, gap)
	}
}

// addNodeGap adds a gap once, also when several registrations reach its call.
func addNodeGap(out *analysis.AnalysisReport, gap analysis.Gap) {
	if !slices.Contains(out.Gaps, gap) {
		out.Gaps = append(out.Gaps, gap)
	}
}

func (s *moduleSet) nodeRoute(out *analysis.AnalysisReport, m *sourceModule, call *sitter.Node, server *nodeServer) {
	framework, args := server.framework, call.ChildByFieldName("arguments")
	if args.NamedChildCount() == 0 {
		return
	}
	fn, prop := memberCall(call)
	object, _ := serverObject(m.src, fn.ChildByFieldName("object"))
	unresolved := func(detail string) {
		addNodeGap(out, analysis.Gap{Kind: "node_route_unresolved", Detail: detail, At: parse.Span(m.file, call)})
	}
	method := prop.Utf8Text(m.src)
	var config, h, pathNode, methodNode *sitter.Node
	if method == "route" {
		config = args.NamedChild(0)
		if _, valid := jsOptions(m, config); config.Kind() != "object" || !valid {
			unresolved("route options are not a literal object")
			return
		}
		h = property(config, "handler", m.src)
		pathNode = property(config, "path", m.src)
		if framework == "fastify" {
			if url := property(config, "url", m.src); url != nil {
				if pathNode != nil {
					a, okA := stringLiteral(pathNode, m.src)
					b, okB := stringLiteral(url, m.src)
					if !okA || !okB || a != b {
						unresolved("conflicting path/url options")
						return
					}
				}
				pathNode = url
			}
		}
		methodNode = property(config, "method", m.src)
	} else if framework == "fastify" && httpMethod(method) != "" && args.NamedChildCount() >= 2 {
		pathNode = args.NamedChild(0)
		h = args.NamedChild(args.NamedChildCount() - 1)
	} else {
		return
	}
	path, ok := stringLiteral(pathNode, m.src)
	methods := []string{httpMethod(method)}
	if methodNode != nil {
		methods = nodeMethods(methodNode, m.src)
	}
	if !ok || h == nil || len(methods) == 0 || methods[0] == "" || !s.runsBesideName(m, object, call) {
		unresolved("route needs literal method/path and a handler")
		return
	}
	hm := m
	if local, refs := s.localFunction(m, h); h.Kind() == "identifier" && local && len(refs) == 1 {
		hm, h = refs[0].m, refs[0].n // a handler that the plugin defines itself
	}
	full := server.path(path)
	receiver := textNode(object, m.src)
	for _, verb := range methods {
		r := analysis.Route{ID: m.file + ":" + receiver + ":" + verb + ":" + full + server.id(), Method: verb, PathPattern: full, Framework: framework, Registration: parse.Span(m.file, call)}
		if id := fmt.Sprintf("%s:%d", r.ID, call.StartByte()); s.servers.ids[id] {
			continue // two ways of one server to this call
		} else {
			s.servers.ids[id] = true
		}
		before := len(out.Entries)
		s.analyzeHTTPHandler(out, m, hm, r, routeRegistration{call: call, first: 1, server: server}, receiver, server.binding, path, server.prefix, nil, h)
		if server.openPrefix && len(out.Entries) > before {
			e := &out.Entries[len(out.Entries)-1]
			e.Gaps = append(e.Gaps, analysis.Gap{Kind: "dynamic_path", Detail: "the prefix of a plugin is not read; the path is shown without it", At: parse.Span(m.file, call)})
		}
	}
}
func httpMethod(s string) string {
	switch strings.ToUpper(s) {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "TRACE":
		return strings.ToUpper(s)
	}
	return ""
}
func nodeMethods(n *sitter.Node, src []byte) []string {
	if t, ok := stringLiteral(n, src); ok {
		if m := httpMethod(t); m != "" {
			return []string{m}
		}
	}
	if n != nil && n.Kind() == "array" {
		out := []string{}
		seen := map[string]bool{}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			m := nodeMethods(n.NamedChild(i), src)
			if len(m) != 1 {
				return nil
			}
			if !seen[m[0]] {
				out = append(out, m[0])
				seen[m[0]] = true
			}
		}
		return out
	}
	return nil
}
