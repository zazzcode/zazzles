package langjava

import (
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

type handler struct {
	response     *sitter.Node
	route        analysis.Route
	registration analysis.Evidence
	inputs       []analysis.InputBinding
	instance     string
}

type controllerInfo struct {
	mark                        *sitter.Node
	namespace, prefix, instance string
}

func httpHandler(m *method, out *analysis.AnalysisReport) (handler, bool) {
	c := m.class
	s := c.src
	modifiers := modifiersOf(m.node)
	if !publicHandler(modifiers) {
		return handler{}, false
	}
	var mapping *sitter.Node
	var verb string
	for _, annotation := range httpAnnotations(modifiers) {
		namespace, role := annotationRole(s, m.resolve, annotation)
		switch role {
		case "GetMapping", "Get":
			verb = "GET"
		case "PostMapping", "Post":
			verb = "POST"
		default:
			return handler{}, false
		}
		if mapping != nil || namespace != c.http.namespace {
			return handler{}, false
		}
		mapping = annotation
	}
	if mapping == nil {
		return handler{}, false
	}
	path, ok := mappingPath(s, mapping)
	if !ok {
		return handler{}, false
	}
	path = strings.TrimSuffix(c.http.prefix, "/") + path
	if len(path) > 256 {
		return handler{}, false
	}
	inputs, response, ok := httpInputs(m, c.http.namespace)
	if !ok || response != nil && c.inherited {
		if out != nil {
			m.unboundOperations(out)
		}
		return handler{}, false
	}
	registration := s.evidence("java_http_mapping", mapping)
	span := registration.Span
	route := analysis.Route{
		ID:     fmt.Sprintf("route:%s:%d:%s:%s", span.File, span.StartByte, verb, path),
		Method: verb, PathPattern: path, Framework: "java-annotation", Registration: span,
		Handler: analysis.Symbol{Name: m.callable.Name, Kind: "function", Span: m.callable.Definition.Span},
	}
	return handler{response: response, route: route, registration: registration, inputs: inputs, instance: c.http.instance}, true
}

func readController(c *class) *controllerInfo {
	s := c.src
	var controller, prefix *sitter.Node
	var namespace string
	for _, annotation := range httpAnnotations(modifiersOf(c.node)) {
		pkg, role := annotationRole(s, c.resolve, annotation)
		if pkg == "" || namespace != "" && namespace != pkg {
			return &controllerInfo{}
		}
		namespace = pkg
		switch role {
		case "Controller", "RestController":
			if controller != nil {
				return &controllerInfo{}
			}
			controller = annotation
			if len(codeChildren(annotation.ChildByFieldName("arguments"))) > 0 {
				if role != "Controller" || prefix != nil {
					return &controllerInfo{}
				}
				prefix = annotation
			}
		case "RequestMapping":
			if prefix != nil {
				return &controllerInfo{}
			}
			prefix = annotation
		default:
			return &controllerInfo{}
		}
	}
	if controller == nil {
		return &controllerInfo{}
	}
	info := &controllerInfo{mark: controller, namespace: namespace, instance: fmt.Sprintf("java:%s:%s:%d", s.file.Span.File, s.file.SHA256, c.node.StartByte())}
	if prefix != nil {
		path, ok := mappingPath(s, prefix)
		if !ok {
			return &controllerInfo{}
		}
		info.prefix = path
	}
	return info
}

func httpInputs(m *method, namespace string) ([]analysis.InputBinding, *sitter.Node, bool) {
	s := m.class.src
	params := m.node.ChildByFieldName("parameters")
	if params == nil {
		return nil, nil, false
	}
	var inputs []analysis.InputBinding
	var response *sitter.Node
	seen := map[string]bool{}
	for _, p := range codeChildren(params) {
		if p.Kind() != "formal_parameter" || len(seen) >= maxArguments || p.ChildByFieldName("dimensions") != nil {
			return nil, nil, false
		}
		typ := s.text(p.ChildByFieldName("type"))
		name := s.text(p.ChildByFieldName("name"))
		if name == "" || seen[name] {
			return nil, nil, false
		}
		seen[name] = true
		if m.resolve(typ) != "java.lang.String" {
			if response != nil || m.responseType(p) != servletResponse {
				return nil, nil, false
			}
			response = p
			continue
		}
		annotations := httpAnnotations(modifiersOf(p))
		if len(annotations) != 1 {
			return nil, nil, false
		}
		pkg, role := annotationRole(s, m.resolve, annotations[0])
		if pkg != namespace {
			return nil, nil, false
		}
		var part string
		switch role {
		case "RequestParam", "QueryValue":
			part = "http.query"
		case "RequestHeader", "Header":
			part = "http.header"
		default:
			return nil, nil, false
		}
		key := annotationLiteral(s, annotations[0], "name")
		if key == "" || strings.Contains(key, "/") {
			return nil, nil, false
		}
		input := parse.HTTPInput(part, name, s.evidence("input_source", p))
		input.Projection = []string{key}
		inputs = append(inputs, input)
	}
	return inputs, response, true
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

func annotationRole(s *source, resolve func(string) string, annotation *sitter.Node) (string, string) {
	name := resolve(s.text(annotation.ChildByFieldName("name")))
	index := strings.LastIndexByte(name, '.')
	if index < 1 {
		return "", ""
	}
	return name[:index], name[index+1:]
}

func mappingPath(s *source, annotation *sitter.Node) (string, bool) {
	path := annotationLiteral(s, annotation, "path")
	if !strings.HasPrefix(path, "/") || strings.Contains(path, "//") {
		return "", false
	}
	return path, true
}

// A single unescaped literal avoids guessing the result of constant evaluation,
// placeholder expansion, arrays or competing aliases in a mapping.
func annotationLiteral(s *source, annotation *sitter.Node, alias string) string {
	args := codeChildren(annotation.ChildByFieldName("arguments"))
	if len(args) != 1 {
		return ""
	}
	value := args[0]
	if value.Kind() == "element_value_pair" {
		key := s.text(value.ChildByFieldName("key"))
		if key != "value" && key != alias {
			return ""
		}
		value = value.ChildByFieldName("value")
	}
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
