package langpy

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (s *pythonSet) openSource(file string) parse.OpenSource {
	m := s.modules[file]
	if m == nil || m.tree == nil {
		return parse.OpenSource{}
	}
	return parse.OpenSource{Root: m.tree.RootNode(), Source: m.src, Evidence: m.evidence, Input: func(n *sitter.Node) bool { return s.openInput(m, n) }, Operation: func(call, fn *sitter.Node) (string, int) {
		if call.Kind() == "return_statement" {
			return "xss_candidate", 0
		}
		name := pyText(m, fn)
		q := s.qualified(m, name)
		if _, ok := pythonCommandOps[q]; ok {
			return "command_execution_candidate", 0
		}
		if pythonRedirects[q] != "" {
			return "open_redirect_candidate", 0
		}
		if clientCall.MatchString(q) {
			return "ssrf_candidate", clientMethods[q[strings.LastIndexByte(q, '.')+1:]]
		}
		if m.funcs[name] == nil && m.vars[name] == nil && m.imports[name].module == "" {
			switch name {
			case "eval", "exec", "compile":
				return "code_execution_candidate", 0
			case "open":
				return "path_traversal_candidate", 0
			}
		}
		switch name[strings.LastIndexByte(name, '.')+1:] {
		case "execute", "executemany", "executescript":
			return "sql_query_candidate", 0
		}
		return "", 0
	}}
}

func (s *pythonSet) openInput(m *pythonModule, n *sitter.Node) bool {
	return n.Kind() == "attribute" && pyWholeRequestPart[strings.ToLower(pyText(m, n.ChildByFieldName("attribute")))] != "" && s.qualified(m, pyText(m, n.ChildByFieldName("object"))) == "flask.request"
}
