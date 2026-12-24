package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (s *moduleSet) openSource(file string) parse.OpenSource {
	m := s.modules[file]
	if m == nil || m.tree == nil {
		return parse.OpenSource{}
	}
	f := flow{module: m, set: s}
	return parse.OpenSource{Indirect: func(call, fn *sitter.Node) bool {
		imp, ok := m.imports[fn.Utf8Text(m.src)]
		return ok && axiosURLMethods[imp.name]
	}, Root: m.tree.RootNode(), Source: m.src, Evidence: m.evidence, Operation: func(call, fn *sitter.Node) (string, int) {
		if fn == nil {
			return "", 0
		}
		if _, _, ok := f.nodeCommandBinding(call, fn); ok {
			return "command_execution_candidate", 0
		}
		if _, ok := f.nodeFSBinding(call, fn); ok {
			return "path_traversal_candidate", 0
		}
		if _, _, _, slot, ok := f.outboundOperation(call, fn, call.ChildByFieldName("arguments")); ok {
			return "ssrf_candidate", slot
		}
		name := fn.Utf8Text(m.src)
		if imp, ok := m.imports[name]; ok && axiosURLMethods[imp.name] && !shadowed(call, name, m.src) && (nodeHTTPModule(imp.module) || imp.module == "axios") {
			return "ssrf_candidate", 0
		}
		if name == "eval" && !shadowed(call, name, m.src) && !topLevelBinding(m, name) {
			return "code_execution_candidate", 0
		}
		if fn.Kind() == "member_expression" {
			switch name[strings.LastIndexByte(name, '.')+1:] {
			case "send", "write", "end":
				return "xss_candidate", 0
			case "redirect":
				return "open_redirect_candidate", 0
			case "query", "execute", "raw":
				return "sql_query_candidate", 0
			}
		}
		return "", 0
	}}
}
