package langjava

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func splitUnread(gaps []analysis.Gap) (rest, unread []analysis.Gap) {
	for _, g := range gaps {
		if g.Kind == "java_http_parameter_unread" {
			unread = append(unread, g)
		} else {
			rest = append(rest, g)
		}
	}
	return rest, unread
}

// The value walk marks calls that it does not read, also inside an operation
// that another analyzer reads. TestJavaValueWalk checks those gaps.
func withoutCallUnread(gaps []analysis.Gap) []analysis.Gap {
	return slices.DeleteFunc(slices.Clone(gaps), func(g analysis.Gap) bool { return g.Kind == "java_call_unread" })
}

func TestJavaHandlerForms(t *testing.T) {
	const spring = "org.springframework.web.bind.annotation."
	const stereotype = "org.springframework.stereotype."
	const micronaut = "io.micronaut.http.annotation."
	const read = `@GetMapping("/a") public void read(@RequestParam("q") String q) {}`
	class := func(member string) string { return httpImports + "@RestController class C { " + member + " }" }
	handler := func(params, body string) string {
		return class(`@GetMapping("/a") public void read(` + params + `) { ` + body + ` }`)
	}
	param := func(annotation string) string { return handler(annotation+" String q", "") }
	mapping := func(args string) string { return class("@GetMapping(" + args + ") public void read() {}") }
	const client = `import org.springframework.web.client.RestOperations; import other.Client; `
	const field = `private final RestOperations client; `
	const call = `client.headForHeaders("https://example.test/a")`
	const engine = `private final javax.script.ScriptEngine engine = null; `
	const decoder = `private final com.thoughtworks.xstream.XStream reader = null; `

	for _, tc := range []struct {
		name, src string
		// Each entry is a verb and path. Each input is a parameter, role and key.
		entries, inputs, unread []string
		gaps, uses              []string
	}{
		{name: "class annotations", src: "import lib.Slf4j; " + httpImports + `@Slf4j @Unknown @lib.Hints({"a", "b"}) @RestController class C { ` + read + " }",
			entries: []string{"GET /a"}, inputs: []string{"q http.query q"}},
		{name: "mapping of another package than the mark", src: class(`@other.Get("/b") public void read(@other.QueryValue("x") String q) {}`), entries: []string{"GET /b"}, inputs: []string{"q http.query x"}},
		{name: "method annotations", src: class(`@ResponseBody @lib.Allowed(role = "x") ` + read), entries: []string{"GET /a"}, inputs: []string{"q http.query q"}},
		{name: "spring", src: "@" + spring + "RestController class C { @" + spring + `GetMapping("/a") public void a() {} @` + spring + `PostMapping("/b") public void b() {} }`,
			entries: []string{"GET /a", "POST /b"}},
		{name: "spring controller", src: "@" + stereotype + "Controller class C { @" + spring + `GetMapping("/a") public void a(@` + spring + `RequestParam("x") String q) {} }`,
			entries: []string{"GET /a"}, inputs: []string{"q http.query x"}},
		{name: "spring controller with name and prefix", src: "@" + stereotype + `Controller("/bean") @` + spring + `RequestMapping("/x") class C { @` + spring + `GetMapping("/a") public void a() {} }`,
			entries: []string{"GET /x/a"}},
		{name: "spring controller with name", src: "@" + stereotype + `Controller("bean") class C { @` + spring + `GetMapping("/a") public void a() {} }`, entries: []string{"GET /a"}},
		{name: "rest controller with name", src: "@" + spring + `RestController("/bean") class C { @` + spring + `GetMapping("/a") public void a() {} }`, entries: []string{"GET /a"}},
		{name: "rest controller with name and prefix", src: "@" + spring + `RequestMapping("/x") @` + spring + `RestController(value = "bean") class C { @` + spring + `GetMapping("/a") public void a() {} }`,
			entries: []string{"GET /x/a"}},
		{name: "micronaut", src: "@" + micronaut + `Controller("/x") class C { @` + micronaut + `Get("/a") public void a() {} @` + micronaut + `Post("/b") public void b() {} }`,
			entries: []string{"GET /x/a", "POST /x/b"}},
		{name: "invented", src: `import made.up.Controller; import made.up.Get; import made.up.Post; @Controller class C { @Get("/a") public void a() {} @Post("/b") public void b() {} }`,
			entries: []string{"GET /a", "POST /b"}},
		{name: "put", src: class("@" + spring + `PutMapping("/p") public void put() {} ` + read), entries: []string{"GET /a"}, inputs: []string{"q http.query q"}},
		{name: "value", src: mapping(`value = "/a"`), entries: []string{"GET /a"}},
		{name: "path", src: mapping(`path = "/a"`), entries: []string{"GET /a"}},
		{name: "consumes and produces", src: mapping(`consumes = "a/b", path = "/a", produces = {"c/d", OTHER}`), entries: []string{"GET /a"}},
		{name: "prefix with other pairs", src: strings.Replace(class(read), "@RestController class", "@"+spring+`RequestMapping(value = "/x", produces = "a/b") @RestController class`, 1),
			entries: []string{"GET /x/a"}, inputs: []string{"q http.query q"}},

		{name: "parameter name as key", src: param("@RequestParam"), entries: []string{"GET /a"}, inputs: []string{"q http.query q"}},
		{name: "empty arguments", src: param("@RequestParam()"), entries: []string{"GET /a"}, inputs: []string{"q http.query q"}},
		{name: "key among pairs", src: param(`@RequestParam(value = "x", required = false)`), entries: []string{"GET /a"}, inputs: []string{"q http.query x"}},
		{name: "key beside another annotation", src: param(`@lib.Size(max = 3) @RequestParam("x")`), entries: []string{"GET /a"}, inputs: []string{"q http.query x"}},
		{name: "no key among pairs", src: param(`@RequestParam(required = false, defaultValue = "z")`), entries: []string{"GET /a"}, inputs: []string{"q http.query q"}},
		{name: "constant key", src: param("@RequestParam(name = KEY)"), entries: []string{"GET /a"}, unread: []string{"@RequestParam(name = KEY) String q"}},
		{name: "header key", src: param("@" + spring + `RequestHeader(value = "x", required = false)`), entries: []string{"GET /a"}, inputs: []string{"q http.header x"}},
		{name: "header without key", src: param("@" + spring + "RequestHeader"), entries: []string{"GET /a"}, unread: []string{"@" + spring + "RequestHeader String q"}},
		{name: "header without key among pairs", src: param("@" + spring + "RequestHeader(required = false)"), entries: []string{"GET /a"}, unread: []string{"@" + spring + "RequestHeader(required = false) String q"}},
		{name: "two keys", src: param(`@RequestParam(value = "x", name = "y")`), entries: []string{"GET /a"}, unread: []string{`@RequestParam(value = "x", name = "y") String q`}},
		{name: "two sources", src: param(`@RequestParam("x") @` + spring + `RequestHeader("x")`), entries: []string{"GET /a"}, unread: []string{`@RequestParam("x") @` + spring + `RequestHeader("x") String q`}},
		{name: "other package", src: param(`@other.RequestParam("x")`), entries: []string{"GET /a"}, unread: []string{`@other.RequestParam("x") String q`}},
		{name: "no annotation", src: handler("String q", ""), entries: []string{"GET /a"}, unread: []string{"String q"}},
		{name: "own String type", src: "class String {} " + param(`@RequestParam("x")`), entries: []string{"GET /a"}, unread: []string{`@RequestParam("x") String q`}},
		{name: "array", src: handler(`@RequestParam("x") String q[]`, ""), entries: []string{"GET /a"}, unread: []string{`@RequestParam("x") String q[]`}},
		{name: "variable arity", src: handler(`@RequestParam("x") String... q`, ""), entries: []string{"GET /a"}, unread: []string{`@RequestParam("x") String... q`}},
		{name: "mixed parameters", src: handler(`@RequestParam("x") String q, int n, Form form, @RequestBody String body`, ""),
			entries: []string{"GET /a"}, inputs: []string{"q http.query x"}, unread: []string{"int n", "Form form", "@RequestBody String body"}},

		{name: "field read", src: client + class(field+`@GetMapping("/a") public void read(Client other) { `+call+"; }"),
			entries: []string{"GET /a"}, unread: []string{"Client other"}, uses: []string{call}},
		{name: "hidden field", src: client + class(field+`@GetMapping("/a") public void read(Client client) { `+call+"; }"),
			entries: []string{"GET /a"}, unread: []string{"Client client"}, gaps: []string{"java_outbound_unresolved " + call}},
		{name: "hidden field beside an input", src: client + class(field+`@GetMapping("/a") public void read(Client client, @RequestParam("x") String q) { `+call+"; }"),
			entries: []string{"GET /a"}, inputs: []string{"q http.query x"}, unread: []string{"Client client"}, gaps: []string{"java_outbound_unresolved " + call}},
		{name: "name not hidden in helper", src: client + class(field+`@GetMapping("/a") public void read(Client client, @RequestParam("x") String q) { relay(q); } private void relay(String s) { `+call+"; }"),
			entries: []string{"GET /a"}, inputs: []string{"q http.query x"}, unread: []string{"Client client"}, uses: []string{call}},
		{name: "hidden type", src: "import java.nio.file.Files; import java.nio.file.Path; " + handler(`Tool Files, @RequestParam("x") String q`, "Files.readString(Path.of(q));"),
			entries: []string{"GET /a"}, inputs: []string{"q http.query x"}, unread: []string{"Tool Files"}, gaps: []string{"java_path_unresolved Files.readString(Path.of(q))", "java_call_unread Path.of(q)"}},
		{name: "unread operand", src: class(decoder + `@GetMapping("/a") public void read(int n) { reader.fromXML(n); }`),
			entries: []string{"GET /a"}, unread: []string{"int n"}, gaps: []string{"java_deserialization_unresolved reader.fromXML(n)"}},
		{name: "operation after an unread call", src: client + class(field+`@GetMapping("/a") public void read(int n) { use(n); `+call+"; }"),
			entries: []string{"GET /a"}, unread: []string{"int n"}, gaps: []string{"java_outbound_unresolved " + call}},

		{name: "input after an unread call", src: class(engine + `@GetMapping("/a") public void read(int n, @RequestParam("x") String q) { use(n); engine.eval(q); }`),
			entries: []string{"GET /a"}, inputs: []string{"q http.query x"}, unread: []string{"int n"}, gaps: []string{"java_code_unresolved engine.eval(q)"}},
		{name: "literal redirect", src: handler(`int n, @RequestParam("x") String q, jakarta.servlet.http.HttpServletResponse res`, `res.sendRedirect("/home");`),
			entries: []string{"GET /a"}, inputs: []string{"q http.query x"}, unread: []string{"int n"}},
		{name: "literal script", src: class(engine + `@GetMapping("/a") public void read(int n, @RequestParam("x") String q) { engine.eval("1+1"); }`),
			entries: []string{"GET /a"}, inputs: []string{"q http.query x"}, unread: []string{"int n"}},
		{name: "literal script without input", src: class(engine + `@GetMapping("/a") public void read(int n) { engine.eval("1+1"); }`),
			entries: []string{"GET /a"}, unread: []string{"int n"}},
		{name: "operation in a helper of its name", src: class(engine + `@GetMapping("/a") public void read(int n, @RequestParam("x") String q) { eval(q); } private void eval(String s) { engine.eval(s); }`),
			entries: []string{"GET /a"}, inputs: []string{"q http.query x"}, unread: []string{"int n"}, uses: []string{"engine.eval(s)"}},
		{name: "input read before an unread call", src: class(engine + `@GetMapping("/a") public void read(int n, @RequestParam("x") String q) { engine.eval(q); use(n); }`),
			entries: []string{"GET /a"}, inputs: []string{"q http.query x"}, unread: []string{"int n"}, uses: []string{"engine.eval(q)"}},

		{name: "put beside get", src: class("@" + spring + `PutMapping("/p") ` + read)},
		{name: "request mapping beside get", src: class("@" + spring + `RequestMapping("/p") ` + read)},
		{name: "unresolved verb beside get", src: class(`@Delete("/p") ` + read)},
		{name: "request mapping alone", src: class("@" + spring + `RequestMapping("/p") public void read() {}`)},
		{name: "two mappings", src: class("@" + spring + `PostMapping("/b") ` + read)},
		{name: "mapping of another package beside", src: class(`@other.Get("/b") ` + read)},
		{name: "prefix of another package", src: strings.Replace(class(read), "@RestController class", `@other.RequestMapping("/x") @RestController class`, 1)},
		{name: "mark and mapping prefix", src: "@" + micronaut + `Controller("/x") @` + micronaut + `RequestMapping("/y") class C { @` + micronaut + `Get("/a") public void a() {} }`},
		{name: "two marks", src: strings.Replace(class(read), "@RestController class", "@"+stereotype+"Controller @RestController class", 1)},
		{name: "mark of another package beside", src: strings.Replace(class(read), "@RestController class", "@other.Controller @RestController class", 1)},
		{name: "local mapping", src: "@interface GetMapping { String value(); } " + class(read)},
		{name: "constant path", src: mapping("PATH")},
		{name: "value and path", src: mapping(`value = "/a", path = "/a"`)},
		{name: "static", src: class(strings.Replace(read, "public", "public static", 1))},
		{name: "private", src: class(strings.Replace(read, "public", "private", 1))},
		{name: "receiver parameter", src: handler("C this", "")},
		{name: "duplicate name", src: handler("int q, long q", "")},
		{name: "too many", src: handler("int a, int b, int c, int d, int e, int f, int g, int h, int i, int j, int k, int l, int m, int n, int o, int p, int q", "")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httpReport(t, tc.src)
			text := func(at analysis.Span) string { return tc.src[at.StartByte:at.EndByte] }
			var entries, inputs, unread, gaps, uses []string
			for _, e := range r.Entries {
				entries = append(entries, e.HTTP.Method+" "+e.HTTP.Path)
			}
			slices.Sort(entries) // The report orders entries by ID.
			for _, ctx := range r.InvocationContexts {
				for _, in := range ctx.Inputs {
					inputs = append(inputs, in.Parameter+" "+in.Role+" "+strings.Join(in.Projection, "."))
				}
			}
			rest, skipped := splitUnread(r.Gaps)
			for _, g := range skipped {
				unread = append(unread, text(g.At))
			}
			for _, g := range rest {
				gaps = append(gaps, g.Kind+" "+text(g.At))
			}
			for _, u := range r.Uses {
				uses = append(uses, u.Sink.Text)
			}
			for _, check := range []struct {
				what      string
				got, want []string
			}{{"entries", entries, tc.entries}, {"inputs", inputs, tc.inputs}, {"unread", unread, tc.unread}, {"gaps", gaps, tc.gaps}, {"uses", uses, tc.uses}} {
				if !slices.Equal(check.got, check.want) {
					t.Errorf("%s %q, want %q", check.what, check.got, check.want)
				}
			}
			if err := r.Catalog().Validate(); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestJavaUnreadParameterType(t *testing.T) {
	r := httpReport(t, httpImports+`@RestController class C { @GetMapping("/a") public void read(java.util.List<Item> items) {} }`)
	if len(r.Gaps) != 1 || !strings.Contains(r.Gaps[0].Detail, "java.util.List<Item>") {
		t.Fatal(r.Gaps)
	}
}

// Both handlers need the same work, and the limit leaves enough for one.
func TestJavaUnreadParameterOrder(t *testing.T) {
	const body = ` } @GetMapping("/first") public void first(int n, @RequestParam("token") String early) { relay(early); }
 private void relay(String value) { LOG.info(value); }
 @GetMapping("/second") public void second(@RequestParam("token") String late) { relay(late);`
	callers := func(budget int) (names []string, left int) {
		r, left := sqlOrderSource(t, body, budget)
		for _, u := range r.Uses {
			if u.Sink.Text == "LOG.info(value)" {
				names = append(names, u.Dependencies[0].Transfers[0].Text)
			}
		}
		return names, left
	}
	all, left := callers(maxExpansion)
	if !slices.Equal(all, []string{"early", "late"}) {
		t.Fatal(all)
	}
	if one, _ := callers((maxExpansion - left) / 2); !slices.Equal(one, []string{"late"}) {
		t.Fatalf("walked %v before the limit, want the handler without an unread parameter", one)
	}
}
