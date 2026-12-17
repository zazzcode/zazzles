package langjs

import (
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// markedRoutes reads the routes that a class declares by marks: @Get('list') on a method
// of a class with @Controller('files'). As in general_routes.go no framework is named. A
// mark whose name is an HTTP verb registers the method; any other mark does with a text
// that starts with a slash. The mark of the class with a text, from the same package, gives
// the first part of the path. Which prefix, login or check stands before it is not known.
func (s *moduleSet) markedRoutes(out *analysis.AnalysisReport, selected []string) {
	for _, file := range selected {
		m := s.modules[file]
		if m == nil || testPath(file) || m.tree.RootNode().HasError() {
			continue
		}
		walkNodes(m.tree.RootNode(), func(n *sitter.Node) {
			if n.Kind() != "class_body" {
				return
			}
			marks := decoratorsOf(n.Parent())
			for i := uint(0); len(marks) > 0 && i < n.NamedChildCount(); i++ {
				if c := n.NamedChild(i); c.Kind() == "method_definition" && c.ChildByFieldName("body") != nil {
					for _, d := range decoratorsOf(c) {
						s.markedRoute(out, m, marks, d, c)
					}
				}
			}
		})
	}
}

func (s *moduleSet) markedRoute(out *analysis.AnalysisReport, m *sourceModule, classMarks []*sitter.Node, mark, method *sitter.Node) {
	call := mark.NamedChild(0)
	name := markName(m, mark)
	if name == "" || call.Kind() != "call_expression" {
		return
	}
	verb := httpMethod(name)
	paths, read := s.markedPaths(m, call)
	if verb == "" {
		if len(paths) == 0 || !strings.HasPrefix(paths[0], "/") {
			return // @Arg('dir'), @Cron('* * * * *')
		}
		verb = "ALL"
	}
	prefixes := []string{""}
	for _, c := range classMarks {
		inner := c.NamedChild(0)
		if inner.Kind() != "call_expression" || m.imports[rootName(m, inner)].module != m.imports[rootName(m, call)].module {
			continue
		}
		given, whole := s.markedPaths(m, inner)
		if read = read && whole; len(given) > 0 {
			prefixes = given
			break
		}
	}
	if len(paths) == 0 {
		paths = []string{""}
	}
	for _, prefix := range prefixes {
		for _, path := range paths {
			path = "/" + strings.Trim(strings.Trim(prefix, "/")+"/"+strings.Trim(path, "/"), "/")
			r := analysis.Route{ID: fmt.Sprintf("%s:%s:%s:%d", m.file, verb, path, mark.StartByte()), Method: verb, PathPattern: path, Framework: generalFramework, Registration: parse.Span(m.file, call)}
			before := len(out.Entries)
			s.analyzeHTTPHandler(out, m, m, r, routeRegistration{call: call}, "", marksOf(m, method), path, "", nil, routeValue{m: m, n: method})
			if !read {
				for i := range out.Entries[before:] {
					out.Entries[before+i].Gaps = append(out.Entries[before+i].Gaps, analysis.Gap{Kind: "dynamic_path", Detail: "a part of the path in the marks is not read", At: r.Registration})
				}
			}
		}
	}
}

// markedPaths returns the texts of the first argument of a mark, or those at path in an
// object. A mark without an argument has no path of its own, and that is read too.
func (s *moduleSet) markedPaths(m *sourceModule, call *sitter.Node) (paths []string, read bool) {
	args := namedArgs(call.ChildByFieldName("arguments"))
	if len(args) == 0 {
		return nil, true
	}
	at := args[0]
	if at.Kind() == "object" {
		if at = property(at, "path", m.src); at == nil {
			return nil, true
		}
	}
	values, read := s.listed(routeValue{m: m, n: at})
	for _, v := range values {
		texts, whole := s.textsOf(v, 0)
		paths, read = append(paths, texts...), read && whole
	}
	return paths, read
}

// markName is the last name of a mark: Get in @Get('a') and in @http.Get('a').
func markName(m *sourceModule, mark *sitter.Node) string {
	n := mark.NamedChild(0)
	if n.Kind() == "call_expression" {
		n = calleeOf(n)
	}
	if n.Kind() == "member_expression" {
		n = n.ChildByFieldName("property")
	}
	return textNode(n, m.src)
}

// rootName is the first name of a call: http in http.Get('a').
func rootName(m *sourceModule, call *sitter.Node) string {
	n := calleeOf(call)
	for n != nil && n.Kind() == "member_expression" {
		n = n.ChildByFieldName("object")
	}
	return textNode(n, m.src)
}
