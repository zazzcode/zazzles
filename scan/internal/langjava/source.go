package langjava

import (
	"bytes"
	"strings"
	"unicode/utf8"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// source and its symbol tables live only while the syntax tree is open.
type source struct {
	packageName   string
	root          *sitter.Node
	sqlSource     *parse.SourceFile
	raw           []byte
	file          analysis.Evidence
	fields        *sensitivefields.List
	imports       map[string]importBinding
	masked        []byte
	remaining     int
	registrations *registrationCollector
	// Invocations grouped by top-level declaration, only for files with method references.
	invocations map[uint][]*sitter.Node
	pending     []pendingCall
	// Direct calls that the walk of their handler has decided, by position.
	walked map[uint]bool

	reading *javaText // Made when the value walk first needs it.

	wildcardImport bool
	unicodeEscape  bool
}

type importBinding struct {
	name string
	node *sitter.Node
}

type class struct {
	inherited bool
	shadows   map[string]bool
	src       *source
	node      *sitter.Node
	http      *controllerInfo
	// Nil when the class is no servlet.
	servlet *servletInfo
	// The annotation that makes the class hold handlers.
	mark    *sitter.Node
	methods map[string]*method
}

type method struct {
	helper                *helperDeclaration
	checkedStatic, static bool
	shadows               map[string]bool
	class                 *class
	node, body            *sitter.Node
	callable              analysis.Callable
	assigned              map[string]int // Made when the value walk first needs it.
}

func (s *source) text(n *sitter.Node) string {
	if n == nil {
		return ""
	}
	return string(s.raw[n.StartByte():n.EndByte()])
}

func (s *source) evidence(kind string, n *sitter.Node) analysis.Evidence {
	return s.rangeEvidence(kind, n, n)
}

func (s *source) rangeEvidence(kind string, first, last *sitter.Node) analysis.Evidence {
	span := parse.Span(s.file.Span.File, first)
	span.EndByte = int(last.EndByte())
	span.EndLine = int(last.EndPosition().Row) + 1
	e := analysis.Evidence{Kind: kind, SHA256: s.file.SHA256, Span: span, Text: excerpt(s.raw, first.StartByte(), last.EndByte())}
	s.project(&e)
	return e
}

// The bounded syntax walk supplies exact comment ranges even for text blocks
// and truncated excerpts. Keep original bytes and offsets in local evidence.
func (s *source) maskComment(n *sitter.Node) {
	if s.masked == nil {
		s.masked = bytes.Clone(s.raw)
	}
	part := s.masked[n.StartByte():n.EndByte()]
	for i, c := range part {
		if c != '\n' && c != '\r' && c != '\t' {
			part[i] = ' '
		}
	}
}

func (s *source) project(e *analysis.Evidence) {
	if s.masked == nil {
		return
	}
	start := e.Span.StartByte
	masked := s.masked[start : start+len(e.Text)]
	if !bytes.Equal(masked, s.raw[start:start+len(e.Text)]) {
		e.ModelText = string(masked)
	}
}

func (s *source) importEvidence(name string) (analysis.Evidence, bool) {
	binding := s.imports[name]
	if binding.name == "" || binding.node == nil {
		return analysis.Evidence{}, false
	}
	return s.evidence("java_import", binding.node), true
}

func excerpt(raw []byte, start, end uint) string {
	return excerptOf(raw[start:end], maxExcerptBytes)
}

func excerptOf(raw []byte, limit int) string {
	text := raw[:min(len(raw), limit)]
	for !utf8.Valid(text) {
		text = text[:len(text)-1]
	}
	return string(text)
}

// Only direct children of the compilation unit contribute file-wide names.
func (s *source) declare(n *sitter.Node) {
	switch n.Kind() {
	case "package_declaration":
		for _, part := range codeChildren(n) {
			switch part.Kind() {
			case "identifier", "scoped_identifier":
				var name strings.Builder
				packageIdentifier(&name, s, part)
				s.packageName = name.String()
			}
		}
	case "import_declaration":
		var path *sitter.Node
		static, wildcard := false, false
		cursor := n.Walk()
		defer cursor.Close()
		for found := cursor.GotoFirstChild(); found; found = cursor.GotoNextSibling() {
			child := cursor.Node()
			switch child.Kind() {
			case "static":
				static = true
			case "asterisk":
				wildcard = true
			case "scoped_identifier":
				path = child
			}
		}
		if wildcard {
			s.wildcardImport = true
		}
		if path == nil || wildcard {
			return
		}
		name := s.text(path.ChildByFieldName("name"))
		full := s.text(path)
		if static || strings.ContainsAny(full, " /\r\n\t") {
			full = ""
		}
		if prev, ok := s.imports[name]; ok && prev.name != full {
			full = ""
		}
		s.imports[name] = importBinding{full, n}
	case "class_declaration", "annotation_type_declaration", "interface_declaration", "enum_declaration", "record_declaration":
		s.imports[s.text(n.ChildByFieldName("name"))] = importBinding{}
	}
}

// Read the package once, without whitespace, comments or annotations.
// Keep the prefix separate so a large package name is never copied per type.
func packageIdentifier(name *strings.Builder, s *source, n *sitter.Node) {
	if n.Kind() == "identifier" {
		if name.Len() > 0 {
			name.WriteByte('.')
		}
		name.WriteString(s.text(n))
		return
	}
	for _, part := range codeChildren(n) {
		packageIdentifier(name, s, part)
	}
}

// The first segment after this unit's package can be a project type.
// If so, the suffix could name a nested member of that type. Neither
// a qualified reference nor an explicit import proves the library API.
func (s *source) declaresType(qualified string) bool {
	rest := qualified
	if s.packageName != "" {
		after, ok := strings.CutPrefix(qualified, s.packageName)
		if !ok || len(after) < 2 || after[0] != '.' {
			return false
		}
		rest = after[1:]
	}
	first, _, _ := strings.Cut(rest, ".")
	binding, found := s.imports[first]
	return found && binding.node == nil
}

func (s *source) resolve(name string) string {
	if first, _, ok := strings.Cut(name, "."); ok {
		if _, shadow := s.imports[first]; shadow || strings.ContainsAny(name, " \r\n\t/") {
			return ""
		}
		return name
	}
	if binding, ok := s.imports[name]; ok {
		return binding.name
	}
	implicit, _ := analysispacks.JavaImplicitTypes.Get(name)
	return implicit.Qualified
}

func (s *source) discover(root *sitter.Node, out *analysis.AnalysisReport, defs []analysis.Callable, routes *[]analysis.Route) {
	s.root = root
	uses, gaps := len(out.Uses), len(out.Gaps)
	s.unicodeEscape = bytes.Contains(s.raw, []byte(`\u`))
	byStart := make(map[int]analysis.Callable, len(defs))
	for i := range defs {
		s.project(&defs[i].Definition)
		def := defs[i]
		if def.Definition.Kind == "java_method" {
			byStart[def.Definition.Span.StartByte] = def
		}
	}
	if s.invocations != nil && len(defs) > 0 {
		s.registrations.collect(s, root, byStart)
	}
	var unbound []*method
	var followed []valueHandler
	for _, n := range parse.Children(root) {
		if n.Kind() != "class_declaration" {
			continue
		}
		c := &class{src: s, node: n, methods: make(map[string]*method)}
		c.inherited = n.ChildByFieldName("superclass") != nil || n.ChildByFieldName("interfaces") != nil
		c.http, c.servlet = readController(c), readServlet(c)
		switch {
		case c.http.mark != nil:
			c.mark = c.http.mark
		case c.servlet != nil:
			c.mark = c.servlet.mapping
		default:
			continue
		}
		ordered := c.readMethods(byStart)
		if c.servlet != nil {
			followed = append(followed, s.servletEntries(out, c, ordered, routes)...)
			continue
		}
		var members classFields
		for _, m := range ordered {
			h, ok := httpHandler(m, out)
			if !ok {
				continue
			}
			if len(h.hidden) > 0 {
				unbound = append(unbound, m)
			}
			if routes != nil {
				*routes = append(*routes, h.route)
				continue
			}
			out.Gaps = append(out.Gaps, h.gaps...)
			ctx := s.register(out, m, h, "java_http_handler")
			if members == nil {
				members = indexFields(c)
			}
			m.analyze(out, *ctx, members, h)
			if len(ctx.Inputs) > 0 {
				followed = append(followed, valueHandler{m, ctx})
			}
		}
	}
	s.resume(out, fileReads)
	s.resume(out, statementsSQL)
	s.resume(out, launches)
	s.resume(out, responseHandlers)
	s.resume(out, fixedHandlers)
	for _, m := range unbound {
		m.unboundOperations(out)
	}
	s.followValues(out, followed, out.Uses[uses:], out.Gaps[gaps:])
	if s.remaining < 0 {
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", At: s.file.Span, Detail: "Java invocation expansion reached its per-file limit."})
	}
}

// readMethods lists the concrete methods of a class. A name with more than one
// declaration has no method in the table.
func (c *class) readMethods(byStart map[int]analysis.Callable) (ordered []*method) {
	for _, member := range parse.Children(c.node.ChildByFieldName("body")) {
		if member.Kind() != "method_declaration" {
			continue
		}
		name := c.src.text(member.ChildByFieldName("name"))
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
	return ordered
}

// register adds the entry of a handler and its invocation to the report.
func (s *source) register(out *analysis.AnalysisReport, m *method, h handler, mechanism string) *analysis.InvocationContext {
	if s.registrations != nil {
		s.registrations.handler(m, h)
	}
	entry := parse.HTTPEntry(h.route, h.registration, h.instance)
	ctx := parse.RegisterKnownInvocation(out, entry, m.callable, mechanism, h.inputs)
	return &ctx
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
