package langjs

import (
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// sensitiveMiddlewareCallees are member/identifier names that justify analyzing a
// nonfinal Express stage for any family (not only path).
var sensitiveMiddlewareCallees = func() map[string]bool {
	names := map[string]bool{
		"sendFile": true, "sendfile": true, "download": true, "render": true,
		"extractAllTo": true, "extractAllToAsync": true,
		analysispacks.JSSQLQuery: true,
		// XSS-shaped response bodies (not bare res.end()/write() which almost every mw uses).
		"send": true, "json": true,
		analysispacks.JSFind: true, analysispacks.JSFindOne: true, analysispacks.JSFindAll: true,
		analysispacks.JSFindByID: true, analysispacks.JSFindByPK: true,
		analysispacks.JSLogInfo: true, analysispacks.JSLogError: true, analysispacks.JSLogWarn: true,
		analysispacks.JSLogDebug: true, analysispacks.JSLogVerbose: true, analysispacks.JSLogSilly: true,
		"createLogger": true,
		// Outbound clients (not Express router verbs).
		analysispacks.JSFetch: true, "axios": true,
	}
	// A call of a process function by its last name, whatever it is a member of.
	for _, name := range analysispacks.NodeCommandCalls.Names() {
		names[name] = true
	}
	return names
}()

// mayContainPathSink checks whether a middleware function or its reachable local
// callees contain a sensitive sink before running a full HTTP handler pass over
// nonfinal Express route arguments (all assessed families after E4).
func (s *moduleSet) mayContainPathSink(m *sourceModule, fn *sitter.Node) bool {
	visited := map[string]bool{}
	found := false
	var check func(*sourceModule, *sitter.Node, int)
	check = func(mod *sourceModule, node *sitter.Node, depth int) {
		if found || mod == nil || node == nil || depth > 3 {
			return
		}
		walkCalls(node, func(c *sitter.Node) {
			if found {
				return
			}
			callee := c.ChildByFieldName("function")
			if callee == nil {
				return
			}
			if _, ok := fsMember(mod, c, callee); ok {
				found = true
				return
			}
			if _, _, ok := unzipperBufferCall(mod, c); ok {
				found = true
				return
			}
			switch callee.Kind() {
			case "member_expression":
				if p := callee.ChildByFieldName("property"); p != nil && sensitiveMiddlewareCallees[p.Utf8Text(mod.src)] {
					found = true
					return
				}
			case "identifier":
				name := callee.Utf8Text(mod.src)
				if sensitiveMiddlewareCallees[name] || mod.commandNames[name].module != "" || mod.fsNames[name].module != "" {
					found = true
					return
				}
			}
			cm, next := s.resolveCall(mod, c)
			if cm == nil || next == nil {
				return
			}
			key := fmt.Sprintf("%s:%d", cm.file, next.StartByte())
			if visited[key] {
				return
			}
			visited[key] = true
			check(cm, next, depth+1)
		})
	}
	check(m, fn, 0)
	return found
}

// analyzePathChainHandlers adds sibling invocations for source-resolved nonfinal
// Express handlers across families. Existing final-handler records are left unchanged.
func (s *moduleSet) analyzePathChainHandlers(out *analysis.AnalysisReport, m, owner *sourceModule, r analysis.Route, reg routeRegistration, receiver string, context []analysis.Evidence, sourcePath, mount string, seeds registrationSeeds) {
	if r.Framework != "express" && r.Framework != generalFramework {
		return
	}
	last := s.lastStage(m, reg)
	for n, h := range s.stagesOf(m, reg) {
		i := reg.first + uint(n)
		if i == last {
			break
		}
		hm, node := s.pathHandler(h.m, h.n)
		if hm == nil || !s.mayContainPathSink(hm, node) {
			continue
		}
		sibling := r
		sibling.ID = fmt.Sprintf("%s:path-chain:%d", r.ID, i)
		sibling.Handler = analysis.Symbol{}
		extra := &analysis.AnalysisReport{}
		s.analyzeHTTPHandler(extra, m, owner, sibling, reg, receiver, context, sourcePath, mount, seeds, h, pathHandlerTarget{module: hm, node: node, index: int(i)})
		appendPathAcquisition(out, extra)
	}
}

func pathRequestParts(m *sourceModule, body *sitter.Node, parts map[string]string, gaps []analysis.Gap) (map[string]string, []analysis.Gap) {
	fn := body.Parent()
	if fn == nil {
		return parts, gaps
	}
	params := fn.ChildByFieldName("parameters")
	if params == nil || params.NamedChildCount() == 0 {
		return parts, gaps
	}
	p := params.NamedChild(0)
	if p.Kind() == "required_parameter" || p.Kind() == "optional_parameter" {
		p = p.ChildByFieldName("pattern")
	}
	if p == nil || p.Kind() != "object_pattern" {
		return parts, gaps
	}
	if parts == nil {
		parts = map[string]string{}
	}
	found := false
	var other []string
	for i := uint(0); i < p.NamedChildCount(); i++ {
		c := p.NamedChild(i)
		name := c.Utf8Text(m.src)
		if c.Kind() == "shorthand_property_identifier_pattern" && (name == "file" || name == "files") {
			parts[name] = name
			found = true
		} else if !requestContainers[name] {
			other = append(other, name)
		}
	}
	if !found {
		return parts, gaps
	}
	var remaining []analysis.Gap
	for _, g := range gaps {
		if g.Kind != "request_projection_unresolved" && g.Kind != "request_projection_partial" {
			remaining = append(remaining, g)
		}
	}
	if len(other) > 0 {
		remaining = append(remaining, analysis.Gap{Kind: "request_projection_partial", Detail: "unmodeled request members: " + strings.Join(other, ", "), At: parse.Span(m.file, p)})
	}
	return parts, remaining
}
