package langjs

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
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
	if e.HTTP.Framework != "express" && e.HTTP.Framework != generalFramework && !nextFramework(e.HTTP.Framework) {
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
	shape, ok := s.readRouteShape(m, call)
	if args := namedArgs(call.ChildByFieldName("arguments")); server.framework == "hapi" && len(args) == 1 && property(args[0], "path", m.src) == nil {
		ok = false // Hapi knows no url
	}
	if !ok || !shape.whole {
		addNodeGap(out, analysis.Gap{Kind: "node_route_unresolved", Detail: "route needs a method, a path and a handler that are read", At: m.callSpan(call)})
	}
	if !ok {
		return
	}
	fn, _ := memberCall(call)
	receiver := textNode(serverObject(m.src, fn.ChildByFieldName("object")), m.src)
	for _, verb := range shape.methods {
		for _, path := range shape.paths {
			s.nodeServerRoute(out, m, call, server, shape.handler, receiver, verb, path)
		}
	}
}

func (s *moduleSet) nodeServerRoute(out *analysis.AnalysisReport, m *sourceModule, call *sitter.Node, server *nodeServer, handler routeValue, receiver, verb, path string) {
	full := server.path(path)
	r := analysis.Route{ID: m.file + ":" + receiver + ":" + verb + ":" + full + server.id(), Method: verb, PathPattern: full, Framework: server.framework, Registration: m.callSpan(call)}
	id := fmt.Sprintf("%s:%d", r.ID, call.StartByte())
	if s.servers.ids[id] {
		return // two ways of one server to this call
	}
	s.servers.ids[id] = true
	before := len(out.Entries)
	s.analyzeHTTPHandler(out, m, m, r, routeRegistration{call: call, first: 1, server: server}, receiver, server.binding, path, server.prefix, nil, handler)
	if server.openPrefix && len(out.Entries) > before {
		e := &out.Entries[len(out.Entries)-1]
		e.Gaps = append(e.Gaps, analysis.Gap{Kind: "dynamic_path", Detail: "the prefix of a plugin is not read; the path is shown without it", At: m.callSpan(call)})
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
