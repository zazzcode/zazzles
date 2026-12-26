package langjava

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// enclosingMethods shares only this file's new uses with AttachFunctions.
// The tree and the method cache expire together, leaving just the rows to merge.
func (s *source) enclosingMethods(root *sitter.Node, uses []analysis.CandidateUse) ([]analysis.EnclosingFunction, parse.FunctionCounts, error) {
	if len(uses) == 0 {
		return nil, parse.FunctionCounts{}, nil
	}
	methods := map[uintptr]parse.Callable{}
	src := parse.FunctionSource{
		Root: root, Source: s.raw, SHA256: s.file.SHA256,
		Label: func(n *sitter.Node) (parse.Callable, bool) {
			if n.Kind() != "method_declaration" {
				return parse.Callable{}, false
			}
			c, seen := methods[n.Id()]
			if !seen {
				c = s.enclosingMethod(root, n)
				methods[n.Id()] = c
			}
			return c, c.Body != nil
		},
	}
	view := analysis.AnalysisReport{Uses: uses}
	counts, err := parse.AttachFunctions(&view, 0, func(file string) (parse.FunctionSource, bool) {
		return src, file == s.file.Span.File
	})
	return view.Functions, counts, err
}

// Only bodies of methods declared directly in a top-level class produce uses.
func (s *source) enclosingMethod(root, n *sitter.Node) parse.Callable {
	body := n.ChildByFieldName("body")
	parent := n.Parent()
	if body == nil || parent == nil || parent.Kind() != "class_body" {
		return parse.Callable{}
	}
	owner := parent.Parent()
	if owner == nil || owner.Kind() != "class_declaration" || !parse.SameNode(owner.Parent(), root) {
		return parse.Callable{}
	}
	// NameTarget bounds each identifier before we join them. AttachFunctions
	// checks the complete label against the saved limit.
	identifier := func(kind, _ string) bool { return kind == "identifier" }
	className, ok := parse.NameTarget(owner.ChildByFieldName("name"), s.raw, identifier)
	if !ok {
		return parse.Callable{}
	}
	methodName, ok := parse.NameTarget(n.ChildByFieldName("name"), s.raw, identifier)
	if !ok {
		return parse.Callable{}
	}
	return parse.Callable{Label: className + "." + methodName, Body: body, Method: true}
}
