package langjava

import (
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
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
		switch role {
		case "Controller", "RestController":
			return nil
		case "WebServlet":
			if info != nil {
				info.path = "" // Two mappings compete.
				continue
			}
			info = &servletInfo{mapping: annotation}
			if namespace, ok := strings.CutSuffix(pkg, ".annotation"); ok {
				info.namespace = namespace
				if path, _ := mappingPath(c.src, annotation, "urlPatterns"); path != "/" {
					info.path = path // The path "/" serves everything that no other servlet does.
				}
			}
		}
	}
	return info
}

// The verbs that both readers of a saved report accept.
var servletVerbs = map[string]string{"doGet": "GET", "doPost": "POST"}

func servletHandler(m *method) (handler, bool) {
	s, servlet := m.class.src, m.class.servlet
	verb := servletVerbs[m.callable.Name]
	if verb == "" || servlet.path == "" || hasModifier(m.node, "private") || m.isStatic() {
		return handler{}, false
	}
	params := codeChildren(m.node.ChildByFieldName("parameters"))
	if len(params) != 2 || !m.servletParameter(params[0], "HttpServletRequest") || !m.servletParameter(params[1], "HttpServletResponse") {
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
		m.resolve(m.class.src.text(p.ChildByFieldName("type"))) == m.class.servlet.namespace+".http."+name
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

// The methods of the servlet request interface whose result holds text that the
// sender wrote, also inside an object. TestJavaRequestReadTable classifies the
// whole interface and gives the reason for each doubtful method.
var requestReads = map[string]bool{
	"getParameter": true, "getParameterValues": true, "getParameterMap": true, "getParameterNames": true,
	"getHeader": true, "getHeaders": true, "getHeaderNames": true,
	"getContentType": true, "getCharacterEncoding": true, "getLocale": true, "getLocales": true, "getTrailerFields": true,
	"getCookies": true, "getRequestedSessionId": true,
	"getMethod": true, "getProtocol": true, "getScheme": true, "getServerName": true, "getQueryString": true,
	"getRequestURI": true, "getRequestURL": true, "getContextPath": true, "getServletPath": true, "getHttpServletMapping": true,
	"getPathInfo": true, "getPathTranslated": true, "getRealPath": true,
	"getInputStream": true, "getReader": true, "getPart": true, "getParts": true,
	"getAuthType": true, "getRemoteUser": true, "getUserPrincipal": true, "getRemoteAddr": true, "getRemoteHost": true,
	"newPushBuilder": true,
}

// requestCall gives the value of a call on the request object. A read is a source
// of its own. The same call has one, however often the walk reaches it. The gaps say
// that the object can be another one.
func (w *valueWalk) requestCall(n *sitter.Node, object value) value {
	if !requestReads[w.src.text(n.ChildByFieldName("name"))] {
		return value{}
	}
	at := n.StartByte()
	if w.reads[at] == nil {
		read := w.src.evidence("input_source", n)
		w.reads[at] = &read
	}
	return value{inputs: []heldInput{{source: w.reads[at], at: n}}, gaps: object.gaps}
}
