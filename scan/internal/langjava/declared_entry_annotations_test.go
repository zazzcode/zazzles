package langjava

import (
	"strings"
	"testing"
)

// TestJavaEntryAnnotations pairs each unsupported name with a supported
// mapping because an empty verb must reject the whole method in either order.
func TestJavaEntryAnnotations(t *testing.T) {
	const class = "@custom.web.RestController @custom.web.RequestMapping(\"/base/\") class C { "
	const method = " public void amber() {} }"
	const get = "@custom.web.Get(\"/tile\")"
	mapping := func(name string) string { return "@custom.web." + name + "(\"/tile\")" }
	for _, tc := range []struct{ tag, verb string }{
		{"Get", "GET"}, {"GetMapping", "GET"}, {"Post", "POST"}, {"PostMapping", "POST"},
		{"Put", ""}, {"PutMapping", ""}, {"Patch", ""}, {"PatchMapping", ""},
		{"Delete", ""}, {"DeleteMapping", ""}, {"RequestMapping", ""},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			mark := mapping(tc.tag)
			checkJavaEntry(t, class+mark+method, "amber", tc.verb, "/base/tile", mark)
			for _, pair := range []string{mark + " " + get, get + " " + mark} {
				checkJavaEntry(t, class+pair+method, "", "", "", "")
			}
		})
	}
	for _, tc := range []struct{ name, mark, verb string }{
		{"unknown", mapping("RequestMarking") + " " + get, "GET"},
		{"unknownAfter", get + " " + mapping("RequestMarking"), "GET"},
		{"case", get + " " + mapping("requestMapping"), "GET"},
		{"unresolved", "@Get(\"/tile\")", ""},
		{"unresolvedVeto", get + " @Put", ""},
		{"unresolvedVetoBefore", "@Put " + get, ""},
		{"sameVerb", get + " " + mapping("GetMapping"), ""},
		{"unresolvedOther", "@Tag " + get, "GET"},
		{"twoNamespaces", get + " @other.web.Post", ""},
	} {
		t.Run(tc.name, func(t *testing.T) { checkJavaEntry(t, class+tc.mark+method, "amber", tc.verb, "/base/tile", get) })
	}
	for _, tc := range []struct{ name, marks, path string }{
		{"noController", "@custom.web.RequestMapping(\"/base\")", ""},
		{"rest", "@custom.web.RestController(\"/skip\")", "/tile"},
		{"controller", "@custom.web.Controller(\"/base\")", "/base/tile"},
		{"foreign", "@other.web.Controller(\"/base\")", "/tile"},
		{"unresolvedClass", "@Controller", ""},
		{"double", "@custom.web.Controller @custom.web.RestController", ""},
		{"separate", "@custom.web.RestController(\"/skip\") @custom.web.RequestMapping(\"/base/\")", "/base/tile"},
		{"conflict", "@custom.web.Controller(\"/base\") @custom.web.RequestMapping(\"/base\")", ""},
		{"foreignMapping", "@custom.web.Controller @other.web.RequestMapping(\"/base\")", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			verb := "GET"
			if tc.path == "" {
				verb = ""
			}
			checkJavaEntry(t, tc.marks+" class C { "+get+method, "amber", verb, tc.path, get)
		})
	}
}

func checkJavaEntry(t *testing.T, src, handler, verb, path, mark string) {
	t.Helper()
	report := httpReport(t, src)
	routes, gaps, err := Routes(inventory(t, src))
	if err != nil || len(gaps) != 0 || len(report.Gaps) != 0 {
		t.Fatalf("read %v, route gaps %+v, report gaps %+v", err, gaps, report.Gaps)
	}
	want := 0
	if verb != "" {
		want = 1
	}
	if len(routes) != want || len(report.Entries) != want || len(report.Registrations) != want ||
		len(report.DispatchBindings) != want || len(report.InvocationContexts) != want {
		t.Fatalf("want %d, routes %+v, entries %+v, registrations %+v", want, routes, report.Entries, report.Registrations)
	}
	if want == 0 {
		return
	}
	r, e := routes[0], report.Entries[0]
	if r.Method != verb || r.PathPattern != path || r.Handler.Name != handler || e.HTTP == nil ||
		e.HTTP.Method != verb || e.HTTP.Path != path || e.InstanceID == "" || r.Registration != e.Location.Span {
		t.Fatalf("expected %s %s on %s, route %+v entry %+v", verb, path, handler, r, e)
	}
	origin := report.Registrations[0].Origin
	if origin.Text != mark || origin.Span != registrationSpan(t, src, mark) || origin.Span != r.Registration {
		t.Fatalf("expected registration at %s, got %+v", mark, origin)
	}
}

// TestJavaEntryParameters exchanges the rejected annotation between two
// declarations. A path or route count alone cannot tell which one won.
func TestJavaEntryParameters(t *testing.T) {
	const hit, miss = "@custom.web.RequestMapping(\"/tag\")", "@custom.web.RequestMarking(\"/tag\")"
	const get = "@custom.web.Get(\"/tile\")"
	const class = "@custom.web.RestController @custom.web.RequestMapping(\"/base/\") class C { "
	for _, tc := range []struct {
		handler, first, second, param, role string
		last                                bool
	}{
		{"birch", hit, miss, "b", "http.header", true},
		{"amber", miss, hit, "a", "http.query", false},
	} {
		t.Run(tc.handler, func(t *testing.T) {
			src := class + tc.first + " " + get + " public void amber(@custom.web.QueryValue(\"tone\") String a) {} " +
				tc.second + " " + get + " public void birch(@custom.web.Header(\"tone\") String b) {} }"
			pos := strings.Index(src, get)
			if tc.last {
				pos = strings.LastIndex(src, get)
			}
			r := httpReport(t, src)
			routes, gaps, err := Routes(inventory(t, src))
			if err != nil || len(gaps) != 0 || len(r.Gaps) != 0 || len(routes) != 1 || len(r.Entries) != 1 ||
				len(r.Registrations) != 1 || len(r.InvocationContexts) != 1 || len(r.InvocationContexts[0].Inputs) != 1 {
				t.Fatalf("routes %v, error %v, gaps %v %v, entries %v, contexts %v", routes, err, gaps, r.Gaps, r.Entries, r.InvocationContexts)
			}
			route, origin := routes[0], r.Registrations[0].Origin
			if route.Method != "GET" || route.PathPattern != "/base/tile" || route.Handler.Name != tc.handler ||
				origin.Text != get || origin.Span.StartByte != pos || origin.Span.EndByte != pos+len(get) ||
				route.Registration != origin.Span || r.Entries[0].Location.Span != origin.Span {
				t.Fatalf("selected %+v at %+v, want %s at %d", route, origin, tc.handler, pos)
			}
			u := r.InvocationContexts[0].Inputs[0]
			checkJavaParameter(t, u.Role, u.Parameter, u.Projection, tc.role, tc.param, "tone")
		})
	}
	for _, tc := range []struct{ param, role, key string }{
		{"@custom.web.RequestParam", "http.query", "a"},
		{"@custom.web.QueryValue(\"tone\")", "http.query", "tone"},
		{"@custom.web.RequestHeader(name=\"color\")", "http.header", "color"},
		{"@custom.web.Header(\"tone\")", "http.header", "tone"},
	} {
		t.Run(tc.param, func(t *testing.T) {
			src := class + get + " public void amber(" + tc.param + " String a) {} }"
			checkJavaEntry(t, src, "amber", "GET", "/base/tile", get)
			r := httpReport(t, src)
			inputs := r.InvocationContexts[0].Inputs
			if len(inputs) != 1 {
				t.Fatalf("expected one parameter, got %+v", inputs)
			}
			u := inputs[0]
			checkJavaParameter(t, u.Role, u.Parameter, u.Projection, tc.role, "a", tc.key)
		})
	}
}

func checkJavaParameter(t *testing.T, role, name string, projection []string, wantRole, wantName, wantKey string) {
	t.Helper()
	if role != wantRole || name != wantName || len(projection) != 1 || projection[0] != wantKey {
		t.Fatalf("got %s %s %q, want %s %s [%s]", role, name, projection, wantRole, wantName, wantKey)
	}
}
