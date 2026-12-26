package langjava

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const httpImports = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
`

func httpReport(t *testing.T, src string) *analysis.AnalysisReport {
	t.Helper()
	report, _, err := RunWithRegistrations(inventory(t, src), "C.java")
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func TestHTTPAnnotations(t *testing.T) {
	for _, tc := range []struct {
		name, imports, controller, mapping, param, verb, path, role string
	}{
		{"spring", httpImports, `@RestController @org.springframework.web.bind.annotation.RequestMapping("/api/")`, `@GetMapping("/items")`, `@RequestParam(/* key */ "term") String local`, "GET", "/api/items", "http.query"},
		{"micronaut", "", `@io.micronaut.http.annotation.Controller("/api")`, `@io.micronaut.http.annotation.Get("/items")`, `@io.micronaut.http.annotation.QueryValue("term") java.lang.String local`, "GET", "/api/items", "http.query"},
		{"invented", "import custom.web.Controller; import custom.web.PostMapping; import custom.web.RequestHeader;", "@Controller", `@PostMapping(path = "/items")`, `@RequestHeader(name = "term") final String local`, "POST", "/items", "http.header"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := tc.imports + tc.controller + " class C { // café\n" + tc.mapping + "\npublic void read(/* former */ " + tc.param + ") {} }"
			r := httpReport(t, src)
			if len(r.Entries) != 1 || len(r.Registrations) != 1 || len(r.DispatchBindings) != 1 || len(r.InvocationContexts) != 1 || len(r.Callables) != 1 {
				t.Fatalf("entries %v registrations %v dispatches %v contexts %v callables %v", r.Entries, r.Registrations, r.DispatchBindings, r.InvocationContexts, r.Callables)
			}
			e, d, ctx := r.Entries[0], r.DispatchBindings[0], r.InvocationContexts[0]
			if e.Kind != "http" || e.InstanceID == "" || e.HTTP == nil || e.HTTP.Framework != "java-annotation" || e.HTTP.Method != tc.verb || e.HTTP.Path != tc.path ||
				d.Resolution != "resolved" || d.CallableID != r.Callables[0].ID || ctx.DispatchBindingID != d.ID || len(ctx.Inputs) != 1 {
				t.Fatalf("entry %v dispatch %v context %v", e, d, ctx)
			}
			routes, gaps, err := Routes(inventory(t, src))
			if err != nil || len(gaps) != 0 || len(routes) != 1 {
				t.Fatalf("routes %v gaps %v err %v", routes, gaps, err)
			}
			route := routes[0]
			if route.ID == "" || route.Method != e.HTTP.Method || route.PathPattern != e.HTTP.Path || route.Registration != e.Location.Span ||
				route.Handler.Name != "read" || route.Handler.Span != r.Callables[0].Definition.Span {
				t.Fatal(route)
			}
			input := ctx.Inputs[0]
			if input.Role != tc.role || input.Parameter != "local" || len(input.Projection) != 1 || input.Projection[0] != "term" || input.Origin.Kind != "external" || len(input.Origin.Evidence) == 0 {
				t.Fatal(input)
			}
			for _, check := range []struct {
				evidence   analysis.Evidence
				kind, text string
			}{
				{r.Registrations[0].Origin, "java_http_mapping", tc.mapping},
				{input.Origin.Evidence[0], "input_source", tc.param},
			} {
				ev := check.evidence
				start := strings.Index(src, check.text)
				if ev.Kind != check.kind || ev.SHA256 != r.Files[0].SHA256 || ev.Span.File != "C.java" || ev.Span.StartByte != start || ev.Span.EndByte != start+len(check.text) || ev.Text != check.text {
					t.Fatal(ev)
				}
			}
		})
	}
}

func TestHTTPRejectsUnprovedForms(t *testing.T) {
	const method = `@GetMapping("/items") public void read(@RequestParam("term") String local) {}`
	const valid = "@RestController class C {" + method + "}"
	for _, tc := range []struct{ name, src string }{
		{"unimported", valid},
		{"wildcard", "import custom.web.*;" + valid},
		{"local annotation", httpImports + "@interface GetMapping { String value(); }" + valid},
		{"conflicting imports", httpImports + "import other.GetMapping;" + valid},
		{"no controller", httpImports + "class C {" + method + "}"},
		{"no registration", httpImports + "@RestController class C { public void read(){} }"},
		{"nested", httpImports + "class Outer {" + valid + "}"},
		{"dynamic path", httpImports + strings.Replace(valid, `"/items"`, "path", 1)},
		{"array", httpImports + strings.Replace(valid, `"/items"`, `{"/a","/b"}`, 1)},
		{"conflicting mappings", httpImports + strings.Replace(valid, "public", `@other.Get("/b") public`, 1)},
		{"dynamic prefix", httpImports + "@other.RequestMapping(prefix) " + valid},
		{"mixed namespace", httpImports + strings.Replace(valid, "@RequestParam", "@other.RequestParam", 1)},
		{"placeholder", httpImports + strings.Replace(valid, "/items", "/${path}", 1)},
		{"escaped path", httpImports + strings.Replace(valid, "/items", `/it\ems`, 1)},
		{"static", httpImports + strings.Replace(valid, "public", "public static", 1)},
		{"shadowed type", httpImports + "class String {}" + valid},
		{"private", httpImports + strings.Replace(valid, "public", "private", 1)},
		{"array parameter", httpImports + strings.Replace(valid, "String local", "String local[]", 1)},
		{"unbound", httpImports + strings.Replace(valid, `@RequestParam("term")`, "", 1)},
		{"unnamed", httpImports + strings.Replace(valid, `@RequestParam("term")`, "@RequestParam", 1)},
		{"too many", httpImports + strings.Replace(valid, "String local", "String local"+strings.Repeat(`, @RequestParam("other") String more`, 16), 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httpReport(t, tc.src)
			if len(r.Entries)+len(r.DispatchBindings)+len(r.InvocationContexts) != 0 {
				t.Fatal(r.Entries)
			}
		})
	}
}

func TestHTTPDistinctRegistrations(t *testing.T) {
	src := httpImports + `@RestController class C {
		@GetMapping("/items") public void first(@RequestParam("a") String x, /* next */ @RequestParam("b") String y) {}
		@GetMapping("/items") public void second(@RequestParam("z") String x) {}
	}`
	routes, gaps, err := Routes(inventory(t, src))
	if err != nil || len(gaps) != 0 || len(routes) != 2 || routes[0].ID == routes[1].ID {
		t.Fatalf("routes %v gaps %v err %v", routes, gaps, err)
	}
	r := httpReport(t, src)
	if len(r.Entries) != 2 || r.Entries[0].ID == r.Entries[1].ID || r.Entries[0].InstanceID != r.Entries[1].InstanceID || len(r.InvocationContexts) != 2 {
		t.Fatal(r.Entries)
	}
	for _, ctx := range r.InvocationContexts {
		switch len(ctx.Inputs) {
		case 1:
			if ctx.Inputs[0].Projection[0] != "z" {
				t.Fatal(ctx.Inputs)
			}
		case 2:
			if ctx.Inputs[0].Parameter != "x" || ctx.Inputs[1].Parameter != "y" || ctx.Inputs[0].Projection[0] != "a" || ctx.Inputs[1].Projection[0] != "b" {
				t.Fatal(ctx.Inputs)
			}
		default:
			t.Fatal(ctx.Inputs)
		}
	}
}

func TestHTTPScopedNames(t *testing.T) {
	const source = httpImports + `@RestController class C {
		@org.springframework.web.bind.annotation.GetMapping("/items") public void read(@RequestParam("term") String local) {}
	}`
	for _, tc := range []struct {
		name, old, replacement string
		want                   int
	}{
		{"sibling generic method", "@RestController", "class Other { <String> void other() {} } @RestController", 1},
		{"sibling type declaration", "@RestController", "class Other { @interface RequestParam {} } @RestController", 1},
		{"unrelated method type parameter", "{}", "{} <String> void other() {}", 1},
		{"unrelated local class", "{}", "{} void other() { class String {} }", 1},
		{"member type", "{}", "{} class String {}", 0},
		{"member annotation", "{}", "{} @interface RestController {}", 0},
		{"member parameter annotation", "{}", "{} @interface RequestParam {}", 0},
		{"enclosing type parameter", "class C", "class C<String>", 0},
		{"method type parameter", "public void", "public <String> void", 0},
		{"qualified annotation shadow", "class C", "class C<org>", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.Replace(source, tc.old, tc.replacement, 1)
			r := httpReport(t, src)
			if len(r.Entries) != tc.want {
				t.Fatalf("got %d entries, want %d", len(r.Entries), tc.want)
			}
		})
	}
}

func TestHTTPExplicitImports(t *testing.T) {
	for _, tc := range []struct {
		prefix, typ string
		want        int
	}{
		{"", "String", 1},
		{"import /* note */ other.String;", "String", 0},
		{"import static other.Types.String;", "String", 0},
		{"import /* note */ static /* note */ other.Types.String;", "String", 0},
		{"import static other.Types.String;", "java.lang.String", 1},
		{"import other./* note */String;", "String", 0},
		{"import /* note */ java.lang.String;", "String", 1},
		{"import /* note */ static other.Types.GetMapping;", "String", 0},
	} {
		imports := httpImports
		if tc.prefix == "" {
			imports = strings.ReplaceAll(imports, "import ", "import /* comment */ ")
		}
		src := tc.prefix + imports + `@RestController class C {
			@GetMapping("/items") public void read(@RequestParam("term") ` + tc.typ + ` /* note */ value) {}
		}`
		if got := len(httpReport(t, src).Entries); got != tc.want {
			t.Errorf("%s %s: got %d want %d", tc.prefix, tc.typ, got, tc.want)
		}
	}
}
