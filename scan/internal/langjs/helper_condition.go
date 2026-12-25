package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// sqlHelperExcluded applies only to SQL text checks. A different driver
// contract or a different use family keeps its existing reachability rules.
func (s *moduleSet) sqlHelperExcluded(u analysis.CandidateUse) bool {
	var at analysis.Span
	for _, e := range u.Context {
		if e.Kind == "helper_call" {
			at = e.Span
		}
	}
	m := s.modules[at.File]
	if m == nil {
		return false
	}
	call := parse.NodeAt(m.tree.RootNode(), at.StartByte, at.EndByte)
	if call == nil || call.HasError() || call.Kind() != "call_expression" || callHasSpread(call) {
		return false
	}
	fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
	if fn == nil || fn.Kind() != "identifier" || args == nil {
		return false
	}
	d, ok := s.onlyValue(m, fn, nil, 0)
	if !ok || d.m.file != u.Sink.Span.File || d.n.Kind() != "function_declaration" || d.n.HasError() {
		return false
	}
	body := d.n.ChildByFieldName("body")
	params, ok := functionParameters(d.n, d.m.src)
	if !ok || body == nil || !inSpan(u.Sink.Span, parse.Span(d.m.file, body)) || len(params) != int(args.NamedChildCount()) {
		return false
	}
	literals := map[string]*sitter.Node{}
	for i, p := range params {
		arg := args.NamedChild(uint(i))
		if p.optional || p.defaultValue != nil || arg.Kind() == "comment" || strings.Contains(p.name, "\\") {
			return false
		}
		if _, duplicate := literals[p.name]; duplicate {
			return false
		}
		literals[p.name] = arg
	}
	for name, arg := range literals {
		if arg.Kind() != "string" && arg.Kind() != "true" && arg.Kind() != "false" {
			delete(literals, name)
		}
	}
	return len(literals) > 0 && excludedSQLStatement(d.m, body, u.Sink.Span, m.src, literals)
}

// Limit the proof to a direct if and an unchanged parameter. A second
// mention (including a local declaration, assignment or capture) makes
// the binding uncertain. Unexpected forms keep both alternatives.
func excludedSQLStatement(m *sourceModule, body *sitter.Node, sink analysis.Span, caller []byte, literals map[string]*sitter.Node) bool {
	if body.EndByte()-body.StartByte() > 16000 {
		return false
	}
	valid := true
	mentions := map[string]int{}
	walkNodes(body, func(n *sitter.Node) {
		if n.Kind() == "with_statement" {
			valid = false
		}
		if !strings.Contains(n.Kind(), "identifier") {
			return
		}
		name := n.Utf8Text(m.src)
		if name == "arguments" || name == "eval" || strings.Contains(name, "\\") {
			valid = false
		}
		mentions[name]++
	})
	if !valid {
		return false
	}
	target := parse.NodeAt(body, sink.StartByte, sink.EndByte)
	if target == nil {
		return false
	}
	for n := target.Parent(); n != nil && n.Id() != body.Id(); n = n.Parent() {
		if isFunctionNode(n) || n.Kind() == "class_body" {
			return false
		}
	}
	for i := uint(0); i < body.NamedChildCount(); i++ {
		stmt := body.NamedChild(i)
		if int(stmt.StartByte()) >= sink.StartByte {
			break
		}
		if stmt.Kind() != "if_statement" {
			continue
		}
		test := stmt.ChildByFieldName("condition")
		if test == nil {
			continue
		}
		used := false
		yes, known := literalCondition(test, m.src, func(name string) (*sitter.Node, []byte) {
			if mentions[name] != 1 || literals[name] == nil {
				return nil, nil
			}
			used = true
			return literals[name], caller
		})
		if !known || !used {
			continue
		}
		taken, skipped := stmt.ChildByFieldName("consequence"), stmt.ChildByFieldName("alternative")
		if !yes {
			taken, skipped = skipped, taken
		}
		if skipped != nil && inSpan(sink, parse.Span(m.file, skipped)) {
			return true
		}
		if taken != nil && taken.Kind() == "return_statement" && int(stmt.EndByte()) <= sink.StartByte {
			return true
		}
	}
	return false
}
