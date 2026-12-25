package langjava

import (
	"strings"
	"unicode/utf8"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// source and its symbol tables live only while the syntax tree is open.
type source struct {
	raw       []byte
	file      analysis.Evidence
	fields    *sensitivefields.List
	imports   map[string]string
	remaining int
}

type class struct {
	src     *source
	node    *sitter.Node
	http    *controllerInfo
	methods map[string]*method
}

type method struct {
	class      *class
	node, body *sitter.Node
	callable   analysis.Callable
}

func (s *source) text(n *sitter.Node) string {
	if n == nil {
		return ""
	}
	return string(s.raw[n.StartByte():n.EndByte()])
}

func (s *source) evidence(kind string, n *sitter.Node) analysis.Evidence {
	return analysis.Evidence{Kind: kind, SHA256: s.file.SHA256, Span: parse.Span(s.file.Span.File, n), Text: excerpt(s.raw, n.StartByte(), n.EndByte())}
}

func excerpt(raw []byte, start, end uint) string {
	text := raw[start:min(end, start+maxExcerptBytes)]
	for !utf8.Valid(text) {
		text = text[:len(text)-1]
	}
	return string(text)
}

// Record explicit imports. A conflicting declaration anywhere in this
// compilation unit makes a simple name unavailable.
func (s *source) declare(n *sitter.Node) {
	switch n.Kind() {
	case "import_declaration":
		parts := parse.Children(n)
		if len(parts) != 1 || parts[0].Kind() != "scoped_identifier" || n.Child(1).Kind() == "static" {
			return
		}
		full := s.text(parts[0])
		name := s.text(parts[0].ChildByFieldName("name"))
		if prev, ok := s.imports[name]; ok && prev != full {
			full = ""
		}
		s.imports[name] = full
	case "class_declaration", "annotation_type_declaration", "interface_declaration", "enum_declaration", "record_declaration":
		s.imports[s.text(n.ChildByFieldName("name"))] = ""
	case "type_parameter":
		for _, p := range parse.Children(n) {
			if p.Kind() == "type_identifier" {
				s.imports[s.text(p)] = ""
			}
		}
	}
}

func (s *source) resolve(name string) string {
	if first, _, ok := strings.Cut(name, "."); ok {
		if _, shadow := s.imports[first]; shadow || strings.ContainsAny(name, " \r\n\t/") {
			return ""
		}
		return name
	}
	if full, ok := s.imports[name]; ok {
		return full
	}
	if name == "String" {
		return "java.lang.String"
	}
	return ""
}

func (s *source) discover(root *sitter.Node, out *analysis.AnalysisReport, defs []analysis.Callable, routes *[]analysis.Route) {
	byStart := make(map[int]analysis.Callable, len(defs))
	for _, def := range defs {
		if def.Definition.Kind == "java_method" {
			byStart[def.Definition.Span.StartByte] = def
		}
	}
	for _, n := range parse.Children(root) {
		if n.Kind() != "class_declaration" {
			continue
		}
		c := &class{src: s, node: n, methods: make(map[string]*method)}
		c.http = readController(c)
		if c.http.namespace == "" {
			continue
		}
		var ordered []*method
		for _, member := range parse.Children(n.ChildByFieldName("body")) {
			if member.Kind() != "method_declaration" {
				continue
			}
			name := s.text(member.ChildByFieldName("name"))
			def, concrete := byStart[int(member.StartByte())]
			var m *method
			if concrete {
				m = &method{class: c, node: member, body: member.ChildByFieldName("body"), callable: def}
				ordered = append(ordered, m)
			}
			if _, duplicate := c.methods[name]; duplicate {
				m = nil
			}
			c.methods[name] = m
		}
		var log loggers
		for _, m := range ordered {
			h, ok := httpHandler(m)
			if !ok {
				continue
			}
			if routes != nil {
				*routes = append(*routes, h.route)
				continue
			}
			entry := parse.HTTPEntry(h.route, h.registration, h.instance)
			ctx := parse.RegisterKnownInvocation(out, entry, m.callable, "java_http_handler", h.inputs)
			if len(ctx.Inputs) == 0 {
				continue
			}
			if log == nil {
				log = loggerFields(c)
			}
			m.analyze(out, ctx, log)
		}
	}
	if s.remaining < 0 {
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", At: s.file.Span, Detail: "Java invocation expansion reached its per-file limit."})
	}
}
func modifiersOf(node *sitter.Node) *sitter.Node {
	children := codeChildren(node)
	if len(children) == 0 || children[0].Kind() != "modifiers" {
		return nil
	}
	return children[0]
}

func codeChildren(node *sitter.Node) []*sitter.Node {
	var children []*sitter.Node
	for _, child := range parse.Children(node) {
		if child.Kind() != "line_comment" && child.Kind() != "block_comment" {
			children = append(children, child)
		}
	}
	return children
}
