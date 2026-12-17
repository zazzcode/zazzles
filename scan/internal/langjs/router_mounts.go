package langjs

import (
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func expressConstructor(m *sourceModule, fn *sitter.Node) bool {
	if fn.Kind() == "identifier" {
		imp := m.imports[fn.Utf8Text(m.src)]
		return m.express[fn.Utf8Text(m.src)] || (imp.module == "express" && imp.name == "Router")
	}
	if fn.Kind() == "member_expression" {
		obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
		if obj != nil && prop != nil && prop.Utf8Text(m.src) == "Router" {
			imp := m.imports[obj.Utf8Text(m.src)]
			return imp.module == "express" && (imp.name == "*" || imp.name == "default") && !bindingReassigned(m, obj.Utf8Text(m.src))
		}
	}
	return false
}

func exportedReceiver(m *sourceModule) string {
	result := ""
	root := m.tree.RootNode()
	for i := uint(0); i < root.NamedChildCount(); i++ {
		n := root.NamedChild(i)
		var value *sitter.Node
		if n.Kind() == "expression_statement" && n.NamedChildCount() == 1 {
			a := n.NamedChild(0)
			left := a.ChildByFieldName("left")
			if a.Kind() == "assignment_expression" && left != nil && left.Utf8Text(m.src) == "module.exports" && !topLevelBinding(m, "module") {
				value = a.ChildByFieldName("right")
			}
		}
		if n.Kind() == "export_statement" {
			value = n.ChildByFieldName("value")
		}
		if value != nil && value.Kind() == "identifier" && m.receivers[value.Utf8Text(m.src)] && !bindingReassigned(m, value.Utf8Text(m.src)) {
			result = value.Utf8Text(m.src)
		} else if value != nil {
			result = ""
		}
	}
	return result
}

func (s *moduleSet) mountedRoutes(out *analysis.AnalysisReport, selected []string) {
	s.mountedOrigins = map[string]bool{}
	for _, file := range selected {
		if m := s.modules[file]; m != nil {
			s.scanMounts(out, m, m, "", 0, map[string]bool{})
		}
	}
	entries := []analysis.EntryPoint{}
	for _, entry := range out.Entries {
		if !s.mountedOrigins[entry.HTTPRoute().ID] {
			entries = append(entries, entry)
		}
	}
	uses := []analysis.CandidateUse{}
	for _, use := range out.Uses {
		if !s.mountedOrigins[use.EntryID] {
			uses = append(uses, use)
		}
	}
	out.Entries, out.Uses = entries, uses
	keep := map[string]bool{}
	for _, e := range entries {
		keep[e.ID] = true
	}
	out.SelectEntries(keep)
}

func (s *moduleSet) scanMounts(out *analysis.AnalysisReport, m, owner *sourceModule, prefix string, depth int, stack map[string]bool) {
	if depth > 3 || stack[m.file] {
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "router_mount_limit", Detail: "Router mount nesting is cyclic or exceeds three levels", At: parse.Span(m.file, m.tree.RootNode())})
		return
	}
	stack[m.file] = true
	defer delete(stack, m.file)
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		reg, ok := readRegistration(m.src, call)
		if !ok || reg.verb.Utf8Text(m.src) != "use" {
			return
		}
		args := reg.arguments()
		receiver := reg.receiver.Utf8Text(m.src)
		if len(args) < 2 || !m.receivers[receiver] || shadowed(call, receiver, m.src) {
			return
		}
		path, ok := pathLiteral(args[0], m.src)
		if !ok || !strings.HasPrefix(path, "/") {
			return
		}
		mount := args[len(args)-1]
		at := reg.span(m.file)
		imp, imported := m.imports[mount.Utf8Text(m.src)]
		if !imported || !strings.HasPrefix(imp.module, ".") || (imp.name != "*" && imp.name != "default") || bindingReassigned(m, mount.Utf8Text(m.src)) {
			return
		}
		target := s.importModule(m, imp.module)
		if target == nil {
			return
		}
		exported := exportedReceiver(target)
		if exported == "" {
			return
		}
		for i := range out.Entries {
			entry := &out.Entries[i]
			if entry.HTTPRoute().Method == "USE" && entry.HTTPRoute().Registration.File == m.file && entry.HTTPRoute().Registration.StartByte == at.StartByte {
				var gaps []analysis.Gap
				for _, gap := range entry.Gaps {
					if gap.Kind != "unresolved_handler" {
						gaps = append(gaps, gap)
					}
				}
				entry.Gaps = append(gaps, analysis.Gap{Kind: "router_container", Detail: "Imported router endpoints are listed separately; effective middleware remains unresolved.", At: entry.HTTPRoute().Registration})
			}
		}
		fullPrefix := strings.TrimRight(prefix, "/") + path
		context := []analysis.Evidence{m.registrationEvidence("router_mount", reg), m.evidence("router_import", imp.declaration)}
		locals := map[string]*sitter.Node{}
		collectFuncs(target.tree.RootNode(), target.src, locals)
		expanded := map[uintptr]bool{}
		walkCalls(target.tree.RootNode(), func(child *sitter.Node) {
			reg, ok := readRegistration(target.src, child)
			if !ok || reg.receiver.Utf8Text(target.src) != exported {
				return
			}
			if s.finiteRoutesAt(out, target, owner, reg, exported, fullPrefix, context) {
				if reg.route != nil {
					expanded[reg.route.Id()] = true
				}
				return
			}
			routes, _ := routesFromCall(target.file, target.src, child, locals, true)
			if len(routes) == 0 {
				whole := true
				if routes, whole = s.valueRoutes(target, reg, locals); !whole {
					valueGap(out, target, reg)
				} else if reg.route != nil && len(routes) > 0 {
					expanded[reg.route.Id()] = true
				}
			}
			if len(routes) == 0 {
				s.registrationGap(out, target, reg)
			}
			for _, route := range routes {
				rawPath := route.PathPattern
				s.mountedOrigins[parse.HTTPEntry(route, target.registrationEvidence("entry_registration", reg), target.file+":"+target.hash+":"+exported).ID] = true
				route.PathPattern = strings.TrimRight(fullPrefix, "/") + "/" + strings.TrimLeft(route.PathPattern, "/")
				route.PathPattern = strings.TrimRight(route.PathPattern, "/")
				if route.PathPattern == "" {
					route.PathPattern = "/"
				}
				route.ID = fmt.Sprintf("%s:mount:%s:%d:%s", route.ID, m.file, at.StartByte, fullPrefix)
				s.analyzeRoute(out, target, owner, route, reg, exported, context, rawPath, fullPrefix)
			}
		})
		s.routeObjectGaps(out, target, expanded)
		s.scanMounts(out, target, owner, fullPrefix, depth+1, stack)
	})
}
