package langjava

import (
	"strings"
	"testing"

	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestJavaEntryClassWalks calls each walk on the same declaration. A controller
// can prevent the caller from ever observing a mistaken servlet result.
func TestJavaEntryClassWalks(t *testing.T) {
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	const web = "@custom.web.annotation.WebServlet(\"/tile\")"
	const other = "@custom.web.annotation.WebServlet(\"/blue\")"
	const controller = "@custom.web.Controller"
	const rest = "@custom.web.RestController"
	const prefix = "@custom.web.RequestMapping(\"/base\")"
	for _, tc := range []struct {
		name, marks, mark, path string
		prefixes                int
		servlet                 bool
	}{
		{"ordinary", web, "", "/tile", 0, true},
		{"prefix", prefix + " " + web, "", "/tile", 1, true},
		{"after", web + " " + prefix, "", "/tile", 1, true},
		{"controller", controller + " " + web, controller, "", 0, false},
		{"controllerAfter", web + " " + controller, controller, "", 0, false},
		{"rest", rest + " " + web, rest, "", 0, false},
		{"restAfter", web + " " + rest, rest, "", 0, false},
		{"unresolved", "@Controller " + web, "", "", 0, false},
		{"unresolvedAfter", web + " @RestController", "", "", 0, false},
		{"unresolvedControllerAfter", web + " @Controller", "", "", 0, false},
		{"unresolvedRest", "@RestController " + web, "", "", 0, false},
		{"duplicate", prefix + " " + controller + " " + rest + " " + web, "", "", 0, false},
		{"conflict", web + " " + other, "", "", 0, true},
		{"lastMark", web + " " + other + " " + rest, rest, "", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := source{raw: []byte(tc.marks + " class C {}"), imports: map[string]importBinding{}}
			tree := parser.Parse(src.raw, nil)
			if tree == nil {
				t.Fatal("missing tree")
			}
			defer tree.Close()
			src.root = tree.RootNode()
			if src.root.HasError() || src.root.NamedChildCount() != 1 {
				t.Fatal(src.root.ToSexp())
			}
			c := &class{src: &src, node: src.root.NamedChild(0)}
			actual := readController(c)
			if len(actual.prefixes) != tc.prefixes || (actual.mark == nil) != (tc.mark == "") ||
				actual.mark != nil && src.text(actual.mark) != tc.mark {
				t.Fatalf("controller %+v", actual)
			}
			if tc.prefixes > 0 {
				p := actual.prefixes[0]
				if !p.read || p.onMark || p.namespace != "custom.web" || p.path != "/base" {
					t.Fatalf("prefix %+v", p)
				}
			}
			servlet := readServlet(c)
			if (servlet != nil) != tc.servlet {
				t.Fatalf("servlet %+v, want present %v", servlet, tc.servlet)
			}
			if servlet != nil && (servlet.path != tc.path || servlet.namespace != "custom.web" || src.text(servlet.mapping) != web) {
				t.Fatalf("wrong original mapping %+v", servlet)
			}
		})
	}
}

// TestJavaEntryServlet keeps the verb and URL fixed when two declarations
// compete. The request name shows whether the first eligible method won.
func TestJavaEntryServlet(t *testing.T) {
	const first = "public void doGet(HttpServletRequest amber, HttpServletResponse res) {}"
	const second = "public void doGet(HttpServletRequest birch, HttpServletResponse res) {}"
	const reversed = "public void doGet(HttpServletResponse res, HttpServletRequest amber) {}"
	const post = "protected void doPost(HttpServletRequest cedar, HttpServletResponse res) {}"
	const ordinary = "@WebServlet(\"/tile\")"
	const unread = "@WebServlet(\"/\")"
	const missing = "Java servlet has no doGet or doPost method that is read as a handler."
	const invalid = "Java servlet mapping is not read: it needs a resolved annotation and one literal path that is no wildcard and not \"/\"."
	for _, tc := range []struct{ name, mark, members, verb, param, gap string }{
		{"first", ordinary, first + second, "GET", "amber", ""},
		{"second", ordinary, second + first, "GET", "birch", ""},
		{"eligible", ordinary, reversed + second, "GET", "birch", ""},
		{"post", ordinary, post, "POST", "cedar", ""},
		{"sibling", ordinary, reversed + post, "POST", "cedar", ""},
		{"none", ordinary, reversed, "", "", missing},
		{"mapping", unread, first, "", "", invalid},
		{"controller", ordinary + " @custom.web.Controller", first, "", "", ""},
		{"shadow", "@RestController " + ordinary, first, "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := servletImports("custom.web") + tc.mark + " class C extends Base { " + tc.members + " }"
			report := httpReport(t, src)
			routes, gaps, err := Routes(inventory(t, src))
			if err != nil {
				t.Fatal(err)
			}
			for _, g := range [][]analysis.Gap{gaps, report.Gaps} {
				if tc.gap == "" {
					if len(g) != 0 {
						t.Fatalf("unexpected gaps %+v", g)
					}
					continue
				}
				if len(g) != 1 || g[0].Kind != "java_servlet_unread" || g[0].Detail != tc.gap || g[0].At != registrationSpan(t, src, tc.mark) {
					t.Fatalf("wrong gap %+v", g)
				}
			}
			want := 0
			if tc.verb != "" {
				want = 1
			}
			if len(routes) != want || len(report.Entries) != want || len(report.InvocationContexts) != want {
				t.Fatalf("want %d, routes %v entries %v", want, routes, report.Entries)
			}
			if want == 0 {
				return
			}
			route, entry := routes[0], report.Entries[0]
			if route.Method != tc.verb || route.PathPattern != "/tile" || entry.HTTP == nil ||
				entry.HTTP.Method != tc.verb || entry.HTTP.Path != "/tile" || route.Registration != entry.Location.Span {
				t.Fatalf("route %+v, entry %+v", route, entry)
			}
			inputs := report.InvocationContexts[0].Inputs
			if len(inputs) != 1 || inputs[0].Role != "http.request" || inputs[0].Parameter != tc.param || len(inputs[0].Projection) != 0 {
				t.Fatalf("expected request %s, got %+v", tc.param, inputs)
			}
		})
	}
}

// TestJavaEntryHidden examines the hidden names and response directly.
// Either can be lost without changing the route, name or verb.
func TestJavaEntryHidden(t *testing.T) {
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	const begin = "@custom.web.RestController class C { @custom.web.Get(\"/tile\") public void read("
	const finish = ") {} }"
	const response = "jakarta.servlet.http.HttpServletResponse output"
	for _, tc := range []struct{ name, unread string }{
		{"header", "@custom.web.Header String mystery"},
		{"repeated", "@custom.web.RequestParam @custom.web.RequestParam String mystery"},
		{"mixed", "@custom.web.Header(\"hint\") @custom.web.RequestParam String mystery"},
		{"foreign", "@elsewhere.web.QueryValue(\"hint\") String mystery"},
		{"separator", "@custom.web.Header(\"not/a/key\") String mystery"},
		{"type", "@custom.web.QueryValue int mystery"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text := begin + "@custom.web.RequestParam String item, " + tc.unread + ", " + response + finish
			s := source{raw: []byte(text), imports: map[string]importBinding{}}
			s.file.Span.File = "C.java"
			tree := parser.Parse(s.raw, nil)
			if tree == nil {
				t.Fatal("missing tree")
			}
			defer tree.Close()
			s.root = tree.RootNode()
			if s.root.HasError() {
				t.Fatal(s.root.ToSexp())
			}
			c := &class{src: &s, node: s.root.NamedChild(0)}
			c.http = readController(c)
			member := c.node.ChildByFieldName("body").NamedChild(0)
			m := &method{class: c, node: member, body: member.ChildByFieldName("body")}
			h, ok := httpInputs(m, "custom.web")
			if !ok || len(h.hidden) != 1 || !h.hidden["mystery"] || s.text(h.response) != response || len(h.inputs) != 1 {
				t.Fatalf("read = %t, hidden %v, response %s, inputs %v", ok, h.hidden, s.text(h.response), h.inputs)
			}
			u := h.inputs[0]
			checkJavaParameter(t, u.Role, u.Parameter, u.Projection, "http.query", "item", "item")
			expected := registrationSpan(t, text, tc.unread)
			typ := "String"
			if tc.name == "type" {
				typ = "int"
			}
			detail := "Java HTTP parameter of type " + typ + " is not read as request text."
			check := func(label string, gaps []analysis.Gap) {
				t.Helper()
				if len(gaps) != 1 || gaps[0].At != expected || gaps[0].Kind != "java_http_parameter_unread" || gaps[0].Detail != detail {
					t.Errorf("%s gaps %v, want unread parameter at %v", label, gaps, expected)
				}
			}
			check("parameter", h.gaps)
			r := httpReport(t, text)
			check("report", r.Gaps)
			routes, gaps, err := Routes(inventory(t, text))
			if err != nil || len(routes) != 1 || len(r.Entries) != 1 {
				t.Fatalf("%v, %v, %v", err, routes, r.Entries)
			}
			if len(gaps) != 0 {
				t.Errorf("unexpected route gaps %v", gaps)
			}
		})
	}
	for _, inheritance := range []string{" extends Base", " implements Read"} {
		text := strings.Replace(begin, "class C", "class C"+inheritance, 1) + response + finish
		checkJavaEntry(t, text, "", "", "", "")
	}
}

// TestJavaEntryOrder keeps the published order observable even when both
// methods have the same path. Each verb must still select its own input.
func TestJavaEntryOrder(t *testing.T) {
	type operation struct {
		method, verb, argument, mark, declaration string
	}
	const web = `@WebServlet("/tile")`
	const get = `@custom.web.Get("/tile")`
	const post = `@custom.web.Post("/tile")`
	servletGet := operation{"doGet", "GET", "amber", web, "public void doGet(HttpServletRequest amber, HttpServletResponse out) {}"}
	servletPost := operation{"doPost", "POST", "birch", web, "public void doPost(HttpServletRequest birch, HttpServletResponse out) {}"}
	mappedGet := operation{"one", "GET", "amber", get, get + " public void one(@custom.web.RequestParam String amber) {}"}
	mappedPost := operation{"two", "POST", "birch", post, post + " public void two(@custom.web.RequestParam String birch) {}"}
	servlet := servletImports("custom.web") + web + " class C { "
	const controller = "@custom.web.RestController class C { "
	for _, tc := range []struct {
		name, begin   string
		first, second operation
	}{
		{"servletGet", servlet, servletGet, servletPost},
		{"servletPost", servlet, servletPost, servletGet},
		{"controllerGet", controller, mappedGet, mappedPost},
		{"controllerPost", controller, mappedPost, mappedGet},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := tc.begin + tc.first.declaration + " " + tc.second.declaration + " }"
			routes, gaps, err := Routes(inventory(t, src))
			r := httpReport(t, src)
			if err != nil || len(gaps)+len(r.Gaps) != 0 || len(routes) != 2 || len(r.Entries) != 2 ||
				len(r.Registrations) != 2 || len(r.DispatchBindings) != 2 || len(r.InvocationContexts) != 2 {
				t.Fatalf("routes %+v, error %v, entries %+v, registrations %v, bindings %v, contexts %v, gaps %v %v", routes, err, r.Entries, r.Registrations, r.DispatchBindings, r.InvocationContexts, gaps, r.Gaps)
			}
			if r.Entries[0].InstanceID == "" || r.Entries[0].InstanceID != r.Entries[1].InstanceID {
				t.Fatalf("expected two entries on one instance, got %+v", r.Entries)
			}
			for i, want := range []operation{tc.first, tc.second} {
				route := routes[i]
				if route.Method != want.verb || route.PathPattern != "/tile" || route.Handler.Name != want.method ||
					route.Registration != registrationSpan(t, src, want.mark) || route.Handler.Span != registrationSpan(t, src, want.declaration) {
					t.Fatalf("position %d, want %s %s, route %+v", i, want.verb, want.method, route)
				}
				checkJavaOrderedBinding(t, r, route, want.argument)
			}
			// Each report list is sorted by its own ID, independently of the routes.
			if r.Entries[0].ID >= r.Entries[1].ID || r.Registrations[0].ID >= r.Registrations[1].ID ||
				r.DispatchBindings[0].ID >= r.DispatchBindings[1].ID || r.InvocationContexts[0].ID >= r.InvocationContexts[1].ID {
				t.Fatal("expected two distinct records in ID order in each list")
			}
		})
	}
}

func checkJavaOrderedBinding(t *testing.T, r *analysis.AnalysisReport, route analysis.Route, parameter string) {
	t.Helper()
	for _, e := range r.Entries {
		if e.HTTP == nil || e.HTTP.Method != route.Method {
			continue
		}
		if e.HTTP.Path != route.PathPattern || e.Location.Span != route.Registration {
			t.Fatalf("entry %+v does not match route %+v", e, route)
		}
		reg := r.Registrations[0]
		if reg.EntryID != e.ID {
			reg = r.Registrations[1]
		}
		binding := r.DispatchBindings[0]
		if binding.EntryID != e.ID {
			binding = r.DispatchBindings[1]
		}
		ctx := r.InvocationContexts[0]
		if ctx.EntryID != e.ID {
			ctx = r.InvocationContexts[1]
		}
		if reg.EntryID != e.ID || reg.Origin.Span != e.Location.Span || binding.EntryID != e.ID ||
			binding.RegistrationID != reg.ID || ctx.EntryID != e.ID || ctx.DispatchBindingID != binding.ID ||
			len(ctx.Inputs) != 1 || ctx.Inputs[0].Parameter != parameter {
			t.Fatalf("want %s on %s, got %+v, %+v", parameter, route.Method, binding, ctx)
		}
		for _, callable := range r.Callables {
			if callable.ID == binding.CallableID && callable.Definition.Span == route.Handler.Span {
				return
			}
		}
		t.Fatalf("missing callable for %s at %v", route.Handler.Name, route.Handler.Span)
	}
	t.Fatalf("missing entry for %s", route.Method)
}
