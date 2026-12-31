package langjava

import (
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// A servletInfo is the annotation that maps a class to a path. The path is empty
// when the mapping is not read.
type servletInfo struct {
	mapping *sitter.Node
	// The package that holds the package of the annotation. The types of a
	// handler must come from the same one.
	namespace, path string
}

// A class with a controller mark stays a controller, also when its mark is not read.
func readServlet(c *class) *servletInfo {
	var info *servletInfo
	for _, annotation := range httpAnnotations(modifiersOf(c.node)) {
		pkg, role := annotationRole(c.src, c.resolve, annotation)
		kind, _ := analysispacks.JavaClassAnnotations.Get(role)
		switch kind {
		case analysispacks.JavaController, analysispacks.JavaRestController:
			return nil
		case analysispacks.JavaServletMapping:
			if info != nil {
				info.path = "" // Two mappings compete.
				continue
			}
			info = &servletInfo{mapping: annotation}
			if namespace, ok := strings.CutSuffix(pkg, analysispacks.JavaServletAnnotationSuffix); ok {
				info.namespace = namespace
				if path, _ := mappingPath(c.src, annotation, analysispacks.JavaServletElement); path != "/" {
					info.path = path // The path "/" serves everything that no other servlet does.
				}
			}
		}
	}
	return info
}

func servletHandler(m *method) (handler, bool) {
	s, servlet := m.class.src, m.class.servlet
	entry, _ := analysispacks.JavaServletHandlers.Get(m.callable.Name)
	verb := entry.Verb
	if verb == "" || servlet.path == "" || hasModifier(m.node, "private") || m.isStatic() {
		return handler{}, false
	}
	params := codeChildren(m.node.ChildByFieldName("parameters"))
	if len(params) != 2 || !m.servletParameter(params[0], analysispacks.JavaServletRequestClass) || !m.servletParameter(params[1], redirectMethod.SimpleReceiver) {
		return handler{}, false
	}
	_, request := parameterParts(s, params[0])
	h := handler{
		instance:     classInstance(m.class),
		registration: s.evidence("java_http_mapping", servlet.mapping),
		inputs:       []analysis.InputBinding{parse.HTTPInput("http.request", request, s.evidence("input_source", params[0]))},
	}
	h.route = m.route(h.registration.Span, verb, servlet.path)
	return h, true
}

func (m *method) servletParameter(p *sitter.Node, name string) bool {
	return p.Kind() == "formal_parameter" && p.ChildByFieldName("dimensions") == nil &&
		m.resolve(m.class.src.text(p.ChildByFieldName("type"))) == m.class.servlet.namespace+analysispacks.JavaServletHTTPSegment+name
}

// servletEntries registers each handler of a servlet class. A class without one
// leaves a gap at its mapping.
func (s *source) servletEntries(out *analysis.AnalysisReport, c *class, methods []*method, routes *[]analysis.Route) (followed []valueHandler) {
	found := map[string]bool{}
	for _, m := range methods {
		h, ok := servletHandler(m)
		if !ok || found[h.route.Method] {
			continue // Java allows one method of a signature, and a second would repeat the entry.
		}
		found[h.route.Method] = true
		if routes != nil {
			*routes = append(*routes, h.route)
			continue
		}
		followed = append(followed, valueHandler{m, s.register(out, m, h, "java_class_handler")})
	}
	if len(found) == 0 {
		detail := "Java servlet has no doGet or doPost method that is read as a handler."
		if c.servlet.path == "" {
			detail = "Java servlet mapping is not read: it needs a resolved annotation and one literal path that is no wildcard and not \"/\"."
		}
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "java_servlet_unread", Detail: detail, At: parse.Span(s.file.Span.File, c.servlet.mapping)})
	}
	return followed
}

// classInstance identifies the object that serves the handlers of a class.
func classInstance(c *class) string {
	return fmt.Sprintf("java:%s:%s:%d", c.src.file.Span.File, c.src.file.SHA256, c.node.StartByte())
}

// requestRead gives the value of a read. It is a source of its own. The same call has
// one, however often the walk reaches it. The gaps say that the object can be another one.
func (w *valueWalk) requestRead(n *sitter.Node, object value) value {
	at := n.StartByte()
	if w.reads[at] == nil {
		read := w.src.evidence("input_source", n)
		w.reads[at] = &read
	}
	return value{inputs: []heldInput{{source: w.reads[at], at: n}}, gaps: object.gaps}
}
