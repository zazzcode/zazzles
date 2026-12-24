package langphp

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (s *phpSet) openSource(file string) parse.OpenSource {
	m := s.modules[file]
	if m == nil || m.tree == nil {
		return parse.OpenSource{}
	}
	f := phpFlow{module: m, set: s}
	return parse.OpenSource{Indirect: func(call, fn *sitter.Node) bool { return strings.EqualFold(phpText(m, fn), "header") }, Root: m.tree.RootNode(), Source: m.src, Evidence: m.evidence, Input: func(n *sitter.Node) bool {
		return n.Kind() == "variable_name" && phpRequestElementPrefix(strings.TrimPrefix(phpText(m, n), "$")) != ""
	}, Operation: func(call, fn *sitter.Node) (string, int) {
		if call.Kind() == "echo_statement" || call.Kind() == "print_intrinsic" {
			return "xss_candidate", 0
		}
		if fn == nil {
			return "", 0
		}
		name := phpText(m, fn)
		if literal, ok := phpStringLiteral(m, fn); ok {
			name = literal
		}
		name = strings.ToLower(strings.TrimPrefix(name, "\\"))
		if !phpDangerousNames[name] {
			return "", 0
		}
		if phpCommandOps[name] != "" {
			return "command_execution_candidate", 0
		}
		switch name {
		case "eval", "assert":
			return "code_execution_candidate", 0
		case "header":
			if args := phpArgs(call); len(args) > 0 {
				if prefix := f.headerPrefix(args[0]); prefix != "" && !phpIsLocationHeader(prefix) {
					return "", 0
				}
			}
			return "open_redirect_candidate", 0
		case "redirect":
			return "open_redirect_candidate", 0
		case "readfile", "fopen", "file", "file_get_contents", "file_put_contents", "unlink", "copy":
			return "path_traversal_candidate", 0
		case "curl_init":
			return "ssrf_candidate", 0
		case "mysqli_query", "mysqli_real_query", "mysqli_multi_query", "mysqli_prepare":
			return "sql_query_candidate", 1
		case "query", "prepare":
			return "sql_query_candidate", 0
		}
		return "", 0
	}}
}
