package langjava

import (
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

type handler struct {
	response     *sitter.Node
	route        analysis.Route
	registration analysis.Evidence
	inputs       []analysis.InputBinding
	instance     string
	// Parameters without a binding still hide fields and types in the body.
	hidden map[string]bool
	gaps   []analysis.Gap
}

type controllerInfo struct {
	mark     *sitter.Node
	prefixes []classPrefix
	instance string
}

type classPrefix struct {
	namespace, path string
	read, onMark    bool
}

func httpHandler(m *method, out *analysis.AnalysisReport) (handler, bool) {
	c := m.class
	s := c.src
	modifiers := modifiersOf(m.node)
	if !publicHandler(modifiers) {
		return handler{}, false
	}
	var mapping *sitter.Node
	var verb, namespace string
	for _, annotation := range httpAnnotations(modifiers) {
		pkg, role := annotationRole(s, m.resolve, annotation)
		entry, known := analysispacks.JavaHandlerAnnotations.Get(role)
		if !known {
			continue
		}
		if entry.Verb == "" {
			return handler{}, false
		}
		verb = entry.Verb
		if mapping != nil || pkg == "" {
			return handler{}, false
		}
		mapping, namespace = annotation, pkg
	}
	if mapping == nil {
		return handler{}, false
	}
	path, ok := mappingPath(s, mapping, analysispacks.JavaPathElement)
	if !ok {
		return handler{}, false
	}
	prefix, ok := c.http.prefix(namespace)
	if !ok {
		return handler{}, false
	}
	path = strings.TrimSuffix(prefix, "/") + path
	if len(path) > 256 {
		return handler{}, false
	}
	h, ok := httpInputs(m, namespace)
	if !ok || h.response != nil && c.inherited {
		if out != nil {
			m.unboundOperations(out)
		}
		return handler{}, false
	}
	h.instance = c.http.instance
	h.registration = s.evidence("java_http_mapping", mapping)
	h.route = m.route(h.registration.Span, verb, path)
	return h, true
}

func (m *method) route(mapping analysis.Span, verb, path string) analysis.Route {
	return analysis.Route{
		ID:     fmt.Sprintf("route:%s:%d:%s:%s", mapping.File, mapping.StartByte, verb, path),
		Method: verb, PathPattern: path, Framework: "java-annotation", Registration: mapping,
		Handler: analysis.Symbol{Name: m.callable.Name, Kind: "function", Span: m.callable.Definition.Span},
	}
}

// The mark says that the class is a controller. Its package decides nothing,
// because a framework can declare its mappings in another one.
func readController(c *class) *controllerInfo {
	s := c.src
	info := &controllerInfo{instance: classInstance(c)}
	for _, annotation := range httpAnnotations(modifiersOf(c.node)) {
		pkg, role := annotationRole(s, c.resolve, annotation)
		kind, _ := analysispacks.JavaClassAnnotations.Get(role)
		switch kind {
		case analysispacks.JavaController, analysispacks.JavaRestController:
			if pkg == "" || info.mark != nil {
				return &controllerInfo{}
			}
			info.mark = annotation
			if kind == analysispacks.JavaRestController || len(codeChildren(annotation.ChildByFieldName("arguments"))) == 0 {
				continue
			}
		case analysispacks.JavaClassPrefix:
		default:
			continue
		}
		path, ok := mappingPath(s, annotation, analysispacks.JavaPathElement)
		info.prefixes = append(info.prefixes, classPrefix{namespace: pkg, path: path, read: ok, onMark: kind == analysispacks.JavaController})
	}
	return info
}

// The argument of a mark is a path only in the package of the mapping.
// Elsewhere it names the component.
func (c *controllerInfo) prefix(namespace string) (string, bool) {
	path, found := "", false
	for _, p := range c.prefixes {
		if p.onMark && p.namespace != namespace {
			continue
		}
		if found || !p.read || p.namespace != namespace {
			return "", false
		}
		path, found = p.path, true
	}
	return path, true
}

// Keep each parameter that is no request text as a gap. Only a list that
// cannot be read by name leaves the method without a handler.
func httpInputs(m *method, namespace string) (handler, bool) {
	s := m.class.src
	params := m.node.ChildByFieldName("parameters")
	if params == nil {
		return handler{}, false
	}
	h := handler{hidden: map[string]bool{}}
	seen := map[string]bool{}
	for _, p := range codeChildren(params) {
		typ, name := parameterParts(s, p)
		if name == "" || seen[name] || len(seen) >= maxArguments {
			return handler{}, false
		}
		seen[name] = true
		if p.Kind() == "formal_parameter" && p.ChildByFieldName("dimensions") == nil {
			if m.resolve(s.text(typ)) == analysispacks.JavaQualifiedString {
				if part, key := requestField(m, p, namespace, name); key != "" {
					input := parse.HTTPInput(part, name, s.evidence("input_source", p))
					input.Projection = []string{key}
					h.inputs = append(h.inputs, input)
					continue
				}
			} else if h.response == nil && m.responseType(p) == servletResponse {
				h.response = p
				continue
			}
		}
		h.hidden[name] = true
		h.gaps = append(h.gaps, analysis.Gap{Kind: "java_http_parameter_unread", At: parse.Span(s.file.Span.File, p),
			Detail: "Java HTTP parameter of type " + excerpt(s.raw, typ.StartByte(), typ.EndByte()) + " is not read as request text."})
	}
	return h, true
}

// A variable-arity parameter keeps its name in a declarator, and its type
// has no field name. Other kinds, such as a receiver, have no usable name.
func parameterParts(s *source, p *sitter.Node) (typ *sitter.Node, name string) {
	switch p.Kind() {
	case "formal_parameter":
		return p.ChildByFieldName("type"), s.text(p.ChildByFieldName("name"))
	case "spread_parameter":
		for _, child := range codeChildren(p) {
			switch child.Kind() {
			case "modifiers":
			case "variable_declarator":
				return typ, s.text(child.ChildByFieldName("name"))
			default:
				if typ == nil {
					typ = child
				}
			}
		}
	}
	return nil, ""
}

// An empty key means that the parameter has no known request field.
func requestField(m *method, p *sitter.Node, namespace, name string) (part, key string) {
	s := m.class.src
	var source *sitter.Node
	for _, annotation := range httpAnnotations(modifiersOf(p)) {
		pkg, role := annotationRole(s, m.resolve, annotation)
		input, known := analysispacks.JavaInputAnnotations.Get(role)
		if !known {
			continue
		}
		part = input.Part
		if source != nil || pkg != namespace {
			return "", ""
		}
		source = annotation
	}
	if source == nil {
		return "", ""
	}
	value, ok := annotationValue(s, source, analysispacks.JavaNameElement)
	if ok && value == nil && part == "http.query" {
		return part, name
	}
	// The default name of a header depends on the framework.
	key = plainLiteral(s, value)
	if !ok || strings.Contains(key, "/") {
		return "", ""
	}
	return part, key
}

func publicHandler(modifiers *sitter.Node) bool {
	if modifiers == nil {
		return false
	}
	public := false
	for i := uint(0); i < modifiers.ChildCount(); i++ {
		switch modifiers.Child(i).Kind() {
		case "public":
			public = true
		case "private", "protected", "static", "abstract", "native":
			return false
		}
	}
	return public
}

func httpAnnotations(modifiers *sitter.Node) []*sitter.Node {
	var annotations []*sitter.Node
	for _, child := range parse.Children(modifiers) {
		if child.Kind() == "annotation" || child.Kind() == "marker_annotation" {
			annotations = append(annotations, child)
		}
	}
	return annotations
}

// The role is the simple name as written. The package is empty when the
// name does not resolve, so that a known role still counts as a conflict.
func annotationRole(s *source, resolve func(string) string, annotation *sitter.Node) (string, string) {
	name := annotation.ChildByFieldName("name")
	role := name
	if name.Kind() == "scoped_identifier" {
		role = name.ChildByFieldName("name")
	}
	pkg, _ := strings.CutSuffix(resolve(s.text(name)), "."+s.text(role))
	return pkg, s.text(role)
}

func mappingPath(s *source, annotation *sitter.Node, alias analysispacks.JavaAnnotationElement) (string, bool) {
	value, ok := annotationValue(s, annotation, alias)
	path := plainLiteral(s, value)
	if !ok || !strings.HasPrefix(path, "/") || strings.Contains(path, "//") {
		return "", false
	}
	return path, true
}

// The unnamed argument, or the pair named value or its alias. The value is
// nil when there is none, and two of them compete.
func annotationValue(s *source, annotation *sitter.Node, alias analysispacks.JavaAnnotationElement) (value *sitter.Node, ok bool) {
	for _, arg := range codeChildren(annotation.ChildByFieldName("arguments")) {
		if arg.Kind() == "element_value_pair" {
			key := s.text(arg.ChildByFieldName("key"))
			element, found := analysispacks.JavaAnnotationElements.Get(key)
			if !found || (element != analysispacks.JavaDefaultElement && element != alias) {
				continue
			}
			arg = arg.ChildByFieldName("value")
		}
		if value != nil {
			return nil, false
		}
		value = arg
	}
	return value, true
}

// A single unescaped literal avoids guessing the result of constant evaluation,
// placeholder expansion or arrays.
func plainLiteral(s *source, value *sitter.Node) string {
	if value == nil || value.Kind() != "string_literal" || value.EndByte()-value.StartByte() > 258 {
		return ""
	}
	literal := s.text(value)
	if len(literal) < 3 || !strings.HasPrefix(literal, "\"") || !strings.HasSuffix(literal, "\"") {
		return ""
	}
	text := literal[1 : len(literal)-1]
	for _, ch := range text {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || strings.ContainsRune("-._~/", ch)) {
			return ""
		}
	}
	return text
}
