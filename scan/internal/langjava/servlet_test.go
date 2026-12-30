package langjava

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// servletImports names the three types of a servlet API in one package.
func servletImports(api string) string {
	return "import " + api + ".annotation.WebServlet;\nimport " + api + ".http.HttpServletRequest;\nimport " + api + ".http.HttpServletResponse;\n"
}

func TestJavaServletEntries(t *testing.T) {
	const invented = "made.up.web"
	const params = "(HttpServletRequest req, HttpServletResponse res) {}"
	const get, post = "public void doGet" + params, "public void doPost" + params
	class := func(mapping, members string) string {
		return servletImports(invented) + mapping + " public class C { " + members + " }"
	}
	mapped := func(members string) string { return class(`@WebServlet("/a")`, members) }
	qualified := func(api string) string {
		return "@" + api + `.annotation.WebServlet("/a") class C { protected void doPost(final ` + api + ".http.HttpServletRequest req, " + api + ".http.HttpServletResponse res) {} }"
	}
	both := []string{"GET /a", "POST /a"}
	for _, tc := range []struct {
		name, src string
		entries   []string
		gap       string // The mapping that is reported as unread.
	}{
		{name: "javax", src: servletImports("javax.servlet") + `@WebServlet("/a") class C { ` + get + post + " }", entries: both},
		{name: "jakarta", src: servletImports("jakarta.servlet") + `@WebServlet("/a") class C { ` + get + post + " }", entries: both},
		{name: "invented", src: mapped(get + post), entries: both},
		{name: "javax in full", src: qualified("javax.servlet"), entries: []string{"POST /a"}},
		{name: "jakarta in full", src: qualified("jakarta.servlet"), entries: []string{"POST /a"}},
		{name: "invented in full", src: qualified(invented), entries: []string{"POST /a"}},
		{name: "value", src: class(`@WebServlet(value = "/a")`, get), entries: []string{"GET /a"}},
		{name: "urlPatterns", src: class(`@WebServlet(urlPatterns = "/a")`, get), entries: []string{"GET /a"}},
		{name: "other pairs", src: class(`@Shown @WebServlet(name = "x", loadOnStartup = 1, value = "/a", initParams = {@Init(name = "/n")})`, get), entries: []string{"GET /a"}},
		{name: "protected", src: mapped("protected void doGet" + params), entries: []string{"GET /a"}},
		{name: "package access", src: mapped("void doGet" + params), entries: []string{"GET /a"}},
		{name: "superclass", src: strings.Replace(mapped(get), "class C", "class C extends Base implements Shown", 1), entries: []string{"GET /a"}},
		{name: "other verbs beside", src: mapped("public void service" + params + " public void doPut" + params + " public void doHead" + params + get), entries: []string{"GET /a"}},
		{name: "overload beside", src: mapped("public void doGet(String name) {}" + get), entries: []string{"GET /a"}},
		{name: "the same method twice", src: mapped(get + get), entries: []string{"GET /a"}},
		{name: "controller mark beside", src: strings.Replace(mapped(get), "@WebServlet", "@made.up.Controller @WebServlet", 1)},
		{name: "two controller marks beside", src: strings.Replace(mapped(get), "@WebServlet", "@made.up.Controller @other.RestController @WebServlet", 1)},
		{name: "no annotation", src: servletImports(invented) + "class C extends HttpServlet { " + get + " }"},
		{name: "nested class", src: servletImports(invented) + `class Outer { @WebServlet("/a") static class C { ` + get + " } }"},

		{name: "private", src: mapped("private void doGet" + params), gap: `@WebServlet("/a")`},
		{name: "static", src: mapped("public static void doGet" + params), gap: `@WebServlet("/a")`},
		{name: "abstract", src: mapped("abstract void doGet(HttpServletRequest req, HttpServletResponse res);"), gap: `@WebServlet("/a")`},
		{name: "one parameter", src: mapped("public void doGet(HttpServletRequest req) {}"), gap: `@WebServlet("/a")`},
		{name: "swapped parameters", src: mapped("public void doGet(HttpServletResponse res, HttpServletRequest req) {}"), gap: `@WebServlet("/a")`},
		{name: "array parameter", src: mapped("public void doGet(HttpServletRequest req[], HttpServletResponse res) {}"), gap: `@WebServlet("/a")`},
		{name: "variable arity", src: mapped("public void doGet(HttpServletRequest req, HttpServletResponse... res) {}"), gap: `@WebServlet("/a")`},
		{name: "type parameter", src: mapped("public <HttpServletRequest> void doGet" + params), gap: `@WebServlet("/a")`},
		{name: "only another verb", src: mapped("public void doPut" + params), gap: `@WebServlet("/a")`},
		{name: "no method", src: mapped(""), gap: `@WebServlet("/a")`},
		{name: "types of another package", src: strings.Replace(mapped(get), "import made.up.web.annotation", "import javax.servlet.annotation", 1), gap: `@WebServlet("/a")`},
		{name: "response of another package", src: strings.Replace(mapped(get), "HttpServletResponse res", "javax.servlet.http.HttpServletResponse res", 1), gap: `@WebServlet("/a")`},
		{name: "array", src: class(`@WebServlet({"/a"})`, get), gap: `@WebServlet({"/a"})`},
		{name: "two paths", src: class(`@WebServlet(urlPatterns = {"/a", "/b"})`, get), gap: `@WebServlet(urlPatterns = {"/a", "/b"})`},
		{name: "value and urlPatterns", src: class(`@WebServlet(value = "/a", urlPatterns = "/a")`, get), gap: `@WebServlet(value = "/a", urlPatterns = "/a")`},
		{name: "constant", src: class("@WebServlet(PATH)", get), gap: "@WebServlet(PATH)"},
		{name: "wildcard", src: class(`@WebServlet("/a/*")`, get), gap: `@WebServlet("/a/*")`},
		{name: "default servlet", src: class(`@WebServlet("/")`, get), gap: `@WebServlet("/")`},
		{name: "extension", src: class(`@WebServlet("*.do")`, get), gap: `@WebServlet("*.do")`},
		{name: "no path", src: class(`@WebServlet(name = "a")`, get), gap: `@WebServlet(name = "a")`},
		{name: "no arguments", src: class("@WebServlet", get), gap: "@WebServlet"},
		{name: "two annotations", src: class(`@WebServlet("/a") @WebServlet("/b")`, get), gap: `@WebServlet("/a")`},
		{name: "unresolved", src: `@WebServlet("/a") class C { ` + get + " }", gap: `@WebServlet("/a")`},
		{name: "wildcard import", src: "import made.up.web.annotation.*;" + `@WebServlet("/a") class C { ` + get + " }", gap: `@WebServlet("/a")`},
		{name: "local annotation", src: "@interface WebServlet { String value(); } " + `@WebServlet("/a") class C { ` + get + " }", gap: `@WebServlet("/a")`},
		{name: "not in an annotation package", src: strings.Replace(mapped(get), "web.annotation.", "web.marks.", 1), gap: `@WebServlet("/a")`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httpReport(t, tc.src)
			var gaps []string
			if tc.gap != "" {
				gaps = []string{"java_servlet_unread " + tc.gap}
			}
			if got := gapsAt(tc.src, r.Gaps); !slices.Equal(got, gaps) {
				t.Errorf("gaps %q, want %q", got, gaps)
			}
			if err := r.Catalog().Validate(); err != nil {
				t.Error(err)
			}
			routes, unread, err := Routes(inventory(t, tc.src))
			if err != nil || !slices.Equal(gapsAt(tc.src, unread), gaps) {
				t.Errorf("route gaps %v, %v", unread, err)
			}
			var listed []string
			for _, route := range routes {
				listed = append(listed, route.Method+" "+route.PathPattern)
			}
			slices.Sort(listed)
			if got := servletRows(t, r); !slices.Equal(got, tc.entries) || !slices.Equal(listed, tc.entries) {
				t.Errorf("entries %q, routes %q, want %q", got, listed, tc.entries)
			}
		})
	}
}

// servletRows lists the entries and checks what each one is joined to.
func servletRows(t *testing.T, r *analysis.AnalysisReport) (entries []string) {
	t.Helper()
	ids := map[string]bool{}
	for i, e := range r.Entries {
		entries = append(entries, e.HTTP.Method+" "+e.HTTP.Path)
		if ids[e.ID] || e.Location.Kind != "java_http_mapping" || e.Location != r.Entries[0].Location || e.HTTP.Framework != "java-annotation" {
			t.Errorf("entry %d: %+v", i, e)
		}
		ids[e.ID] = true
	}
	for _, b := range r.DispatchBindings {
		if b.Mechanism != "java_class_handler" || b.Resolution != "resolved" {
			t.Errorf("dispatch %+v", b)
		}
	}
	for _, ctx := range r.InvocationContexts {
		if len(ctx.Inputs) != 1 {
			t.Fatalf("inputs %+v", ctx.Inputs)
		}
		in := ctx.Inputs[0]
		if in.Parameter != "req" || in.Role != "http.request" || len(in.Projection) != 0 || len(in.Origin.Evidence) != 1 ||
			in.Origin.Evidence[0].Kind != "input_source" || !strings.HasSuffix(in.Origin.Evidence[0].Text, "HttpServletRequest req") {
			t.Errorf("input %+v", in)
		}
	}
	slices.Sort(entries)
	return entries
}

// A servlet file belongs to the folder set of its entry, as a controller does.
func TestJavaServletRegistrationFolder(t *testing.T) {
	src := servletImports("made.up.web") + `@WebServlet("/a") class C { void doGet(HttpServletRequest req, HttpServletResponse res) {} }` + registrationFixture
	out, g, err := RunWithRegistrations(inventory(t, src), "")
	if err != nil || len(out.Entries) != 1 || len(g.CollectedCandidates) != 1 {
		t.Fatalf("%v %+v", err, g)
	}
	sets := g.CollectedCandidates[0].Sets
	if len(sets) != 1 || sets[0].By != analysis.EntrySetFolder || !slices.Equal(sets[0].Entries, []int{0}) {
		t.Fatalf("missing servlet entry in the folder set: %+v", sets)
	}
}

// markedReads lists, for each marked call, its entry and what reaches it as
// "source: steps", followed by the limits of its record.
func markedReads(t *testing.T, r *analysis.AnalysisReport) (calls []string) {
	t.Helper()
	verbs := map[string]string{}
	for _, e := range r.Entries {
		verbs[e.ID] = e.HTTP.Method
	}
	for _, u := range r.Uses {
		if u.Kind != "sql_query_candidate" || !strings.HasPrefix(u.Sink.Text, "port.mark(") {
			t.Fatalf("unexpected record %s %s", u.Kind, u.Sink.Text)
		}
		call := verbs[u.EntryID]
		for _, d := range u.Dependencies {
			last := len(d.Transfers) - 1
			if d.Source.Kind != "input_source" || d.Transfers[last].Kind != "sql_argument" || !parse.SQLTextCovered(u.Context, d.Transfers[last].Span) {
				t.Fatalf("wrong dependency %+v", d)
			}
			if last == 0 && d.Transfers[0].Span != d.Source.Span {
				t.Errorf("argument %q, want the read %q", d.Transfers[0].Text, d.Source.Text)
			}
			call += " " + d.Source.Text + ":"
			for _, step := range d.Transfers[:last] {
				call += " " + step.Kind
			}
		}
		for _, g := range u.Completeness.Judged {
			call += " " + g.Kind
		}
		calls = append(calls, call)
	}
	return calls
}

// servletBody puts a body into doGet. In it, $(x) is the marked call with x.
func servletBody(body string) string {
	return servletImports("made.up.web") + `@WebServlet("/a") public class C extends Base {
 public void doGet(HttpServletRequest request, HttpServletResponse response) { ` +
		strings.ReplaceAll(body, "$(", `port.mark("SELECT * FROM t WHERE x = ?", `) + " } }"
}

func TestJavaRequestReads(t *testing.T) {
	const unread = "java_call_unread "
	const read = `request.getHeader("x"):`
	for _, tc := range []struct {
		name, body  string
		calls, gaps []string
	}{
		{name: "argument", body: `$(request.getHeader("x"));`, calls: []string{"GET " + read}},
		{name: "local", body: `String q = request.getHeader("x"); $(q);`, calls: []string{"GET " + read + " assignment"}},
		{name: "name that is no literal", body: `$(request.getHeader(port.key()));`, calls: []string{"GET request.getHeader(port.key()):"}},
		{name: "cast and parentheses", body: `$(((HttpServletRequest) (request)).getHeader("x"));`, calls: []string{`GET ((HttpServletRequest) (request)).getHeader("x"):`}},
		{name: "alias", body: `HttpServletRequest r = request; HttpServletRequest s; s = r; $(s.getHeader("x"));`, calls: []string{`GET s.getHeader("x"):`}},
		{name: "alias in both branches", body: `HttpServletRequest r; if (port.x()) { r = request; } else { r = request; } $(r.getHeader("x"));`, calls: []string{`GET r.getHeader("x"):`}},
		{name: "alias in one branch", body: `HttpServletRequest r = null; if (port.x()) { r = request; } $(r.getHeader("x"));`, calls: []string{`GET r.getHeader("x"):`}},
		{name: "alias in a try", body: `HttpServletRequest r = null; try { r = request; } catch (Exception e) { port.log(); } $(r.getHeader("x"));`, calls: []string{`GET r.getHeader("x"):`}},
		{name: "wrapped in one branch", body: `HttpServletRequest r = request; if (port.x()) { r = new Wrapper(request); } $(r.getHeader("x"));`,
			calls: []string{`GET r.getHeader("x"): java_call_unread`}, gaps: []string{unread + "new Wrapper(request)"}},
		{name: "text in one branch", body: `Object r = "y"; if (port.x()) { r = request; } $(r, request.getHeader("x"));`,
			calls: []string{"GET " + read + " java_call_unread"}, gaps: []string{unread + "if (port.x()) { r = request; }"}},
		{name: "text with an escape in one branch", body: `Object r = "\n"; if (port.x()) { r = request; } $(r, request.getHeader("x"));`,
			calls: []string{"GET " + read + " java_call_unread"}, gaps: []string{unread + "if (port.x()) { r = request; }"}},
		{name: "read in one branch", body: `Object r = port.x() ? request : request.getHeader("x"); $(r);`,
			calls: []string{"GET " + read + " assignment java_call_unread"}, gaps: []string{unread + `port.x() ? request : request.getHeader("x")`}},
		{name: "record pattern", body: `if (request instanceof Pair(HttpServletRequest r, String s)) { $(r.getHeader("x"), request.getHeader("x")); }`,
			calls: []string{"GET " + read + " java_call_unread"}, gaps: []string{unread + "Pair(HttpServletRequest r, String s)"}},
		{name: "other object", body: `Mail request2 = port.mail(); $(request2.getHeader("x")); $(getHeader("x")); $(response.getHeader("x"));`},
		{name: "numbers and truth values", body: `$(request.getContentLength()); $(request.isSecure(), request.getIntHeader("x"));`},
		{name: "number in the statement", body: `port.mark("SELECT * FROM t WHERE n = " + request.getIntHeader("n") + " AND x = ?", request.getHeader("x"));`, calls: []string{"GET " + read + " java_sql_text_unread"}},
		{name: "truth value in the statement", body: `port.mark("SELECT * FROM t WHERE n = " + request.isSecure() + " AND x = ?", request.getHeader("x"));`, calls: []string{"GET " + read + " java_sql_text_unread"}},
		{name: "number of a local in the statement", body: `int n = request.getServerPort(); port.mark("SELECT * FROM t WHERE n = " + n + " AND x = ?", request.getHeader("x"));`, calls: []string{"GET " + read + " java_sql_text_unread"}},
		{name: "number as a character in the statement", body: `port.mark("SELECT * FROM t WHERE n = '" + (char) request.getIntHeader("n") + "' AND x = ?", request.getHeader("x"));`, calls: []string{"GET " + read + " java_sql_text_unread"}},
		{name: "number added to a character in the statement", body: `char c = 'a'; c += request.getIntHeader("n"); port.mark("SELECT * FROM t WHERE n = '" + c + "' AND x = ?", request.getHeader("x"));`, calls: []string{"GET " + read + " java_sql_text_unread"}},
		{name: "stored values", body: `$(request.getSession().getAttribute("x"), request.getHeader("x")); $(request.getAttribute("x"));`,
			calls: []string{"GET " + read + " java_call_unread"}, gaps: []string{unread + "request.getSession()", unread + `request.getAttribute("x")`}},
		{name: "stored value in the statement", body: `$("x" + request.getSession().getAttribute("x") + request.getHeader("x"));`,
			calls: []string{"GET " + read + " java_call_unread"}, gaps: []string{unread + "request.getSession()"}},
		{name: "request of a started context", body: `AsyncContext c = request.startAsync(request, response); HttpServletRequest r = (HttpServletRequest) c.getRequest(); $("x" + r.getParameter("x"));`,
			gaps: []string{unread + "request.startAsync(request, response)"}},
		{name: "chain on a started context", body: `$(request.startAsync().getRequest().getParameter("x"));`, gaps: []string{unread + "request.startAsync()"}},
		{name: "chain on the open context", body: `$(request.getAsyncContext().getRequest().getParameter("x"));`, gaps: []string{unread + "request.getAsyncContext()"}},
		{name: "read in a started task", body: `AsyncContext c = request.startAsync(); c.start(() -> { $(c.getRequest().getParameter("x"), request.getHeader("x")); });`,
			calls: []string{"GET " + read + " java_call_unread"}, gaps: []string{unread + "request.startAsync()"}},
		{name: "statement given to the request", body: `request.setAttribute("SELECT * FROM t WHERE x = ?", request.getHeader("x"));`},
		{name: "request as text", body: `$("x" + request);`, gaps: []string{unread + `"x" + request`}},
		{name: "method of a wider type", body: `Multi m = (Multi) request; $("x" + m.getFile("f").getOriginalFilename());`, gaps: []string{unread + `m.getFile("f")`}},
		{name: "method of a wider pattern", body: `if (request instanceof Multi m) { $("x" + m.getFile("f").getOriginalFilename()); }`, gaps: []string{unread + `m.getFile("f")`}},
		{name: "request of a wrapper", body: `$(((Wrapper) request).getRequest().getParameter("x"));`, gaps: []string{unread + "((Wrapper) request).getRequest()"}},
		{name: "own method of a wider type", body: `$("x" + ((MyRequest) request).findParam("x"));`, gaps: []string{unread + `((MyRequest) request).findParam("x")`}},
		{name: "method of a wider type beside a read", body: `$("x" + ((Multi) request).getFile("f").getName() + request.getHeader("x"));`,
			calls: []string{"GET " + read + " java_call_unread"}, gaps: []string{unread + `((Multi) request).getFile("f")`}},
		{name: "string of the request beside a read", body: `$("x" + request.toString() + request.getHeader("x"));`,
			calls: []string{"GET " + read + " java_call_unread"}, gaps: []string{unread + "request.toString()"}},
		{name: "statement given to a wider type", body: `$(((Multi) request).find("SELECT * FROM t WHERE x = ?", 1)); ((Multi) request).keep();`,
			gaps: []string{unread + `((Multi) request).find("SELECT * FROM t WHERE x = ?", 1)`}},
		{name: "request compared", body: `boolean q = request == null; $(q);`},
		{name: "read as text", body: `$("x" + request.getHeader("x"));`, calls: []string{"GET " + read}},
		{name: "literal after a read", body: `String q = request.getHeader("x"); q = "y"; $(q);`},
		{name: "same header read twice", body: `$(request.getHeader("x") + request.getHeader("x"));`, calls: []string{"GET " + read + " " + read}},

		{name: "doPost below doGet", body: `doPost(request, response); } protected void doPost(HttpServletRequest request, HttpServletResponse response) { $(request.getHeader("x"));`,
			calls: []string{"GET " + read, "POST " + read}},
		{name: "helper with another name", body: `$(find(request)); } String find(HttpServletRequest from) { return from.getHeader("x");`,
			calls: []string{`GET from.getHeader("x"): return_value`}},
		{name: "helper called twice", body: `$(find(request) + this.find(request)); } String find(HttpServletRequest from) { return from.getHeader("x");`,
			calls: []string{`GET from.getHeader("x"): return_value`}},
		{name: "helper that returns the request", body: `$(same(request).getHeader("x")); } HttpServletRequest same(HttpServletRequest from) { return from;`,
			calls: []string{`GET same(request).getHeader("x"):`}},
		{name: "read in finally", body: `String q = "y"; try { port.go(); } finally { q = request.getHeader("x"); } $(q);`, calls: []string{"GET " + read + " assignment"}},
		{name: "read in a loop", body: `for (String s : port.all()) { String q = request.getHeader("x"); $(q); }`, calls: []string{"GET " + read + " assignment"}},

		{name: "array element", body: `String[] values = request.getParameterValues("x"); $(values[0]);`,
			calls: []string{`GET request.getParameterValues("x"): assignment unread_call java_call_unread`}, gaps: []string{unread + "values[0]"}},
		{name: "map entry", body: `$(request.getParameterMap().get("x"));`,
			calls: []string{"GET request.getParameterMap(): unread_call java_call_unread"}, gaps: []string{unread + `request.getParameterMap().get("x")`}},
		{name: "enumeration", body: `$(request.getHeaders("x").nextElement());`,
			calls: []string{`GET request.getHeaders("x"): unread_call java_call_unread`}, gaps: []string{unread + `request.getHeaders("x").nextElement()`}},
		{name: "cookies", body: `for (Cookie c : request.getCookies()) { $(c.getValue()); }`,
			calls: []string{"GET request.getCookies(): assignment unread_call java_call_unread"}, gaps: []string{unread + "c.getValue()"}},

		{name: "request given to a constructor", body: `Helper h = new Helper(request); $(h.value("x"));`, gaps: []string{unread + "new Helper(request)"}},
		{name: "request given to another class", body: `$(util.find(request));`, gaps: []string{unread + "util.find(request)"}},
		{name: "request given beside a read", body: `$(util.find(request, request.getHeader("x")));`, calls: []string{"GET " + read + " unread_call java_call_unread"},
			gaps: []string{unread + `util.find(request, request.getHeader("x"))`}},
		{name: "request in an array creation", body: `$(util.find(new Object[]{request}), request.getHeader("x"));`,
			calls: []string{"GET " + read + " java_call_unread"}, gaps: []string{unread + "{request}"}},
		{name: "request in an array initializer", body: `HttpServletRequest[] a = {request}; $(a[0].getHeader("x"), request.getHeader("x"));`,
			calls: []string{"GET " + read + " java_call_unread"}, gaps: []string{unread + "{request}"}},
		{name: "result dropped", body: `new Helper(request); util.find(request); super.doGet(request, response);`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := servletBody(tc.body)
			r := loggingReport(t, src)
			if calls := markedReads(t, r); !slices.Equal(calls, tc.calls) {
				t.Errorf("calls %q, want %q", calls, tc.calls)
			}
			if gaps := gapsAt(src, r.Gaps); !slices.Equal(gaps, tc.gaps) {
				t.Errorf("gaps %q, want %q", gaps, tc.gaps)
			}
		})
	}
}

// The methods of ServletRequest and HttpServletRequest, in javax and jakarta, through
// Servlet 6, by the declared type of the result. The first list returns text of the
// sender, or an object that holds it.
const (
	requestReadNames = `getAuthType getCharacterEncoding getContentType getContextPath getCookies getHeader getHeaderNames getHeaders
 getHttpServletMapping getInputStream getLocale getLocales getMethod getParameter getParameterMap getParameterNames
 getParameterValues getPart getParts getPathInfo getPathTranslated getProtocol getQueryString getReader getRealPath
 getRemoteAddr getRemoteHost getRemoteUser getRequestURI getRequestURL getRequestedSessionId getScheme getServerName
 getServletPath getTrailerFields getUserPrincipal newPushBuilder`
	// String, an enum, an interface or a type parameter.
	requestObjectNames = `changeSessionId getAsyncContext getAttribute getAttributeNames getDispatcherType getLocalAddr getLocalName
 getProtocolRequestId getRequestDispatcher getRequestId getServletConnection getServletContext getSession startAsync
 upgrade`
	// int, long or boolean.
	requestPrimitiveNames = `authenticate getContentLength getContentLengthLong getDateHeader getIntHeader getLocalPort getRemotePort getServerPort
 isAsyncStarted isAsyncSupported isRequestedSessionIdFromCookie isRequestedSessionIdFromURL isRequestedSessionIdFromUrl
 isRequestedSessionIdValid isSecure isTrailerFieldsReady isUserInRole`
	requestVoidNames = `login logout removeAttribute setAttribute setCharacterEncoding`
)

// A read is a source, a number, a truth value or void is nothing, and every other call
// is one that is not read, also when the interface does not have its name.
func TestJavaRequestReadTable(t *testing.T) {
	const source, nothing, gap = "source", "nothing", "gap"
	listed := map[string]bool{}
	for _, group := range []struct{ outcome, names string }{
		{source, requestReadNames}, {gap, requestObjectNames}, {nothing, requestPrimitiveNames}, {nothing, requestVoidNames},
		{gap, "findParam getRequest toString hashCode equals getClass"},
	} {
		for _, name := range strings.Fields(group.names) {
			if listed[name] {
				t.Errorf("%s is listed twice", name)
			}
			listed[name] = true
			var calls, gaps []string
			switch group.outcome {
			case source:
				calls = []string{"GET request." + name + `("x"):`}
			case gap:
				gaps = []string{"java_call_unread request." + name + `("x")`}
			}
			src := servletBody(`$(request.` + name + `("x"));`)
			r := loggingReport(t, src)
			if got := markedReads(t, r); !slices.Equal(got, calls) || !slices.Equal(gapsAt(src, r.Gaps), gaps) {
				t.Errorf("%s: %q, gaps %v, want %s", name, got, r.Gaps, group.outcome)
			}
		}
	}
	for _, name := range analysispacks.JavaRequestMethods.Names() {
		if !listed[name] {
			t.Errorf("%s is in the table and not in the interface", name)
		}
	}
	for group, returns := range map[string]analysispacks.JavaRequestReturn{
		requestReadNames:      analysispacks.JavaRequestObject,
		requestObjectNames:    analysispacks.JavaRequestObject,
		requestPrimitiveNames: analysispacks.JavaRequestPrimitive,
		requestVoidNames:      analysispacks.JavaRequestVoid,
	} {
		for _, name := range strings.Fields(group) {
			if method, known := analysispacks.JavaRequestMethods.Get(name); !known || method.Returns != returns || method.Read != (group == requestReadNames) {
				t.Errorf("%s: %+v in the table, known %t", name, method, known)
			}
		}
	}
}

// BenchmarkJavaRequestMethod mixes the four result groups with four misses.
func BenchmarkJavaRequestMethod(b *testing.B) {
	names := [...]string{"getParameter", "getAttribute", "getIntHeader", "removeAttribute", "missing", "GetParameter", "other", "findParam"}
	hits, reads, i := 0, 0, 0
	b.ReportAllocs()
	for b.Loop() {
		method, ok := analysispacks.JavaRequestMethods.Get(names[i&7])
		if ok {
			hits++
		}
		if method.Read {
			reads++
		}
		i++
	}
	if hits != b.N/8*4+min(b.N%8, 4) || reads != (b.N+7)/8 {
		b.Fatalf("unexpected membership totals for %d lookups, %d hits and %d reads", b.N, hits, reads)
	}
}
