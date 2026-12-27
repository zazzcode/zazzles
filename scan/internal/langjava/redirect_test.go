package langjava

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func TestJavaRedirectDeclaredReceiver(t *testing.T) {
	// Probe the receiver and value independently of the HTTP formal allowlist.
	for _, typ := range []string{"custom.web.Reply", "demo.Out", "example.http.Response"} {
		t.Run(typ, func(t *testing.T) {
			parser, err := parse.OpenParser(java.Language())
			if err != nil {
				t.Fatal(err)
			}
			defer parser.Close()
			s := source{raw: []byte("class C { void route(" + typ + " out, String dest){out.sendRedirect(dest);} }"), imports: map[string]importBinding{}, remaining: maxExpansion}
			tree := parser.Parse(s.raw, nil)
			defer tree.Close()
			c := &class{src: &s, node: tree.RootNode().NamedChild(0)}
			m := &method{class: c, node: c.node.ChildByFieldName("body").NamedChild(0)}
			params := codeChildren(m.node.ChildByFieldName("parameters"))
			call := m.node.ChildByFieldName("body").NamedChild(0).NamedChild(0)
			f := invocation{handler: m, out: &analysis.AnalysisReport{}, values: map[string]argument{
				"out":  {response: responseBinding{declaration: params[0], typ: m.responseType(params[0])}},
				"dest": {key: "target", container: "query", dep: analysis.Dependency{Source: s.evidence("input_source", params[1])}},
			}}
			args, ok := s.arguments(call, f.values)
			receiver, got := f.redirectReceiver(m, call)
			if !ok || got != typ || receiver.declaration != params[0] || len(args) != 1 || args[0].key != "target" || s.text(args[0].node) != "dest" {
				t.Fatalf("receiver %q, arguments %+v", got, args)
			}
			f.recordRedirect(m, call, args)
			if len(f.out.Uses) != 0 || len(f.out.Gaps) != 1 || f.out.Gaps[0].Kind != "java_redirect_unresolved" {
				t.Fatal(f.out)
			}
		})
	}
}

func TestJavaRedirectDestination(t *testing.T) {
	const imports = "import jakarta.servlet.http.HttpServletResponse;\n"
	const query = `@RequestParam("target") String dest`
	const response = "HttpServletResponse out"
	const call = "out.sendRedirect(dest)"
	for _, tc := range []struct {
		name, prefix, param, body, extra string
		want                             bool
	}{
		{"invented", "import demo.Output;", "Output out", call, "", false},
		{"legacy", "import javax.servlet.http.HttpServletResponse;", response, call, "", false},
		{"custom", "import demo.HttpServletResponse;", response, call, "", false},
		{"unknown", "", response, call, "", false},
		{"conflict", imports + "import unrelated.HttpServletResponse;", response, call, "", false},
		{"shadow", imports, response, call, "class HttpServletResponse {}", false},
		{"field", imports, response, "this.out.sendRedirect(dest)", "HttpServletResponse out;", false},
		{"literal", imports, response, `out.sendRedirect("/home")`, "", false},
		{"rewrite", imports, response, "out = another; " + call, "", false},
		{"missing helper", imports, response, "forward(out, dest)", "", false},
		{"helper overload", imports, response, "forward(out, dest)", "private void forward(HttpServletResponse out, String dest) {" + call + ";} private void forward(String dest) {}", false},
		{"annotated", imports, `@RequestParam("out") ` + response, call, "", false},
		{"duplicate", imports, response + ", " + response, call, "", false},
		{"wrong position", imports, response, "forward(dest, out)", "private void forward(HttpServletResponse out, String dest) {" + call + ";}", false},

		{"first", imports, response, call, "", true},
		{"qualified", "", "jakarta.servlet.http.HttpServletResponse out", call, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := httpImports + tc.prefix + "@RestController class C { // café\n" + tc.extra + ` @GetMapping("/one") public void route(` + tc.param + ", " + query + ") {" + tc.body + ";} }"
			r := httpReport(t, src)
			if !tc.want {
				for _, u := range r.Uses {
					if u.Redirect != nil {
						t.Fatal(u)
					}
				}
				return
			}
			if len(r.Uses) != 1 || r.Uses[0].Redirect == nil {
				t.Fatalf("missing redirect: %+v", r.Gaps)
			}
			u := r.Uses[0]
			if len(r.InvocationContexts[0].Inputs) != 1 || u.Redirect.ContractID != "java-servlet-redirect-v1" || u.Sink.Text != call || u.Sink.Span.StartByte != strings.Index(src, call) || u.Sink.SHA256 != r.Files[0].SHA256 {
				t.Fatal(u)
			}
		})
	}
}

func TestJavaRedirectHelperOrder(t *testing.T) {
	const prefix = httpImports + `import jakarta.servlet.http.HttpServletResponse;
 import org.springframework.web.bind.annotation.RequestHeader;
 @RestController class C { // café
 private void jump(String target, HttpServletResponse result) { result.sendRedirect(target); }
 @GetMapping("/one") public void route(@RequestParam("q") String a, @RequestHeader("H") String b, HttpServletResponse out) {
 `
	for _, calls := range [][]string{{"jump(a, out)", "jump(b, out)"}, {"jump(b, out)", "jump(a, out)"}} {
		src := prefix + strings.Join(calls, "; ") + `; jump("fixed", out); } }`
		r := httpReport(t, src)
		if len(r.Uses) != 2 || len(r.InvocationContexts) != 1 || len(r.InvocationContexts[0].Inputs) != 2 || r.Uses[0].ID == r.Uses[1].ID {
			t.Fatal(r.Uses)
		}
		for i, u := range r.Uses {
			actual := calls[i][5:6]
			dep := u.Dependencies[0]
			if !strings.HasSuffix(dep.Source.Text, " "+actual) || dep.SinkSlot != "destination" || len(dep.Transfers) != 3 || dep.Transfers[0].Text != actual || dep.Transfers[1].Text != "String target" || dep.Transfers[2].Text != "target" || u.Redirect.RelatedUse != "" {
				t.Fatal(u)
			}
			if err := u.Redirect.Validate(len(u.Dependencies), len(u.Context)); err != nil {
				t.Fatal(err)
			}
			if u.Redirect.Paths[0].Protection != "raw" || !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == "helper_call" && e.Text == calls[i] }) {
				t.Fatal(u)
			}
			for _, e := range append(slices.Clone(u.Context), dep.Transfers...) {
				if e.SHA256 != r.Files[0].SHA256 || e.Span.File != "C.java" || e.Text != src[e.Span.StartByte:e.Span.EndByte] {
					t.Fatal(e)
				}
			}
			for _, want := range []string{"HttpServletResponse out", "HttpServletResponse result", "out", "result.sendRedirect", "import jakarta.servlet.http.HttpServletResponse;", "private void jump(String target, HttpServletResponse result)"} {
				if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Text == want }) {
					t.Fatalf("missing evidence %q", want)
				}
			}
		}
	}
}

func TestJavaRedirectPriorField(t *testing.T) {
	const prefix = httpImports + `import jakarta.servlet.http.HttpServletResponse;
 import org.springframework.web.bind.annotation.RequestHeader;
 @RestController class C {
 @GetMapping("/one") public void route(@RequestHeader("Token") String a, @RequestHeader("token") String b, @RequestParam("q") String other, HttpServletResponse out) {
 `
	for _, tc := range []struct{ check, protection string }{{"check(a)", "unknown"}, {"check(other)", "raw"}} {
		r := httpReport(t, prefix+tc.check+"; out.sendRedirect(b); } }")
		if len(r.Uses) != 1 {
			t.Fatal(r.Gaps)
		}
		u := r.Uses[0]
		if u.Redirect.Paths[0].Protection != tc.protection || (len(u.Completeness.Blockers) > 0) != (tc.protection == "unknown") || !strings.HasSuffix(u.Dependencies[0].Source.Text, " b") {
			t.Fatal(u)
		}
	}
}

func TestJavaRedirectLimit(t *testing.T) {
	const prefix = httpImports + `import jakarta.servlet.http.HttpServletResponse;
 @RestController class C { ` + loggingField + `
 @GetMapping("/one") public void route(@RequestParam("token") String a, HttpServletResponse out) {
 `
	padding := "/*" + strings.Repeat("x", maxExcerptBytes) + "*/"
	for _, body := range []string{"out.sendRedirect(" + padding + "a);", "jump(out,a); } private void jump(HttpServletResponse out, String a) {" + padding + "out.sendRedirect(a);"} {
		src := prefix + body + "} }"
		if strings.HasPrefix(body, "jump") {
			src = strings.Replace(src, "private void jump(", "private void jump("+padding, 1)
		}
		r := httpReport(t, src)
		if len(r.Uses) != 0 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "work_limit" {
			t.Fatal(r.Uses, r.Gaps)
		}
	}
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	raw := []byte(prefix + "out.sendRedirect(a); LOG.info(a); } }")
	s := source{raw: raw, imports: map[string]importBinding{}, remaining: 1}
	out := &analysis.AnalysisReport{}
	if _, err := s.readCallables(parser, out, "C.java", nil); err != nil {
		t.Fatal(err)
	}
	// The direct calls cost nothing. The value walk takes what is left.
	if len(out.Uses) != 2 || out.Uses[1].Kind != "log_sink_candidate" || s.remaining >= 0 {
		t.Fatal(out.Uses, out.Gaps, s.remaining)
	}
}

func BenchmarkJavaRedirectRepeated(b *testing.B) {
	for _, n := range []int{1, 32, 128} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			raw := []byte(httpImports + `import jakarta.servlet.http.HttpServletResponse;
 @RestController class C { @GetMapping("/one") public void route(@RequestParam("target") String a, HttpServletResponse out) {
 ` + strings.Repeat("jump(out,a);", n) + `} private void jump(HttpServletResponse out, String value){ out.sendRedirect(value); } }`)
			parser, err := parse.OpenParser(java.Language())
			if err != nil {
				b.Fatal(err)
			}
			defer parser.Close()
			b.ReportAllocs()
			for b.Loop() {
				s := source{raw: raw, imports: map[string]importBinding{}, remaining: maxExpansion}
				out := &analysis.AnalysisReport{}
				if _, err := s.readCallables(parser, out, "C.java", nil); err != nil {
					b.Fatal(err)
				}
				if len(out.Uses) != n {
					b.Fatalf("got %d uses, want %d", len(out.Uses), n)
				}
				b.ReportMetric(float64(maxExpansion-s.remaining), "nodes/op")
			}
		})
	}
}

func TestJavaRedirectCallers(t *testing.T) {
	const prefix = httpImports + `import jakarta.servlet.http.HttpServletResponse;
 @RestController class C { // café
 private void jump(HttpServletResponse res, String value) {res.sendRedirect(value);}
 `
	const first = `@GetMapping("/first") public void one(HttpServletResponse left, @RequestParam("a") String x) {jump(left,x);}`
	const second = `@GetMapping("/second") public void two(@RequestParam("b") String y, HttpServletResponse right) {jump(right,y);}`
	for _, order := range [][]string{{first, second}, {second, first}} {
		src := prefix + strings.Join(order, "\n") + "}"
		r := httpReport(t, src)
		if len(r.Uses) != 2 || len(r.InvocationContexts) != 2 || r.Uses[0].ID == r.Uses[1].ID {
			t.Fatal(r.Uses)
		}
		for _, u := range r.Uses {
			i := slices.IndexFunc(r.InvocationContexts, func(c analysis.InvocationContext) bool { return c.ID == u.InvocationContextID })
			if i < 0 {
				t.Fatal(u.InvocationContextID)
			}
			ctx := r.InvocationContexts[i]
			caller := first
			if ctx.Inputs[0].Parameter == "y" {
				caller = second
			}
			dep := u.Dependencies[0]
			if ctx.ID != u.InvocationContextID || ctx.EntryID != u.EntryID || dep.Source != ctx.Inputs[0].Origin.Evidence[0] || !strings.Contains(caller, dep.Source.Text) {
				t.Fatal(u)
			}
			for _, e := range u.Context {
				if e.Kind == "helper_call" && !strings.Contains(caller, e.Text) {
					t.Fatal(e)
				}
			}
			if got := u.Completeness.Evidence["invoked_callable"][0]; !strings.HasPrefix(caller, got.Text) {
				t.Fatal(got)
			}
		}
	}
}

func TestJavaRedirectBoundary(t *testing.T) {
	const prefix = httpImports + `import jakarta.servlet.http.HttpServletResponse;
 @RestController class C `
	const param = `HttpServletResponse out, @RequestParam("dest") String dest`
	const direct = `out.sendRedirect(dest);`
	const helper = `private void forward(String value, HttpServletResponse response) {response.sendRedirect(value);}`
	for _, tt := range []struct {
		name, extends, params, body, extra string
		uses, gaps, unread                 int
	}{
		{"no response", "", `@RequestParam("dest") String dest`, direct, "", 0, 1, 0},
		{"unbound", "", `custom.web.Reply out, @RequestParam("dest") String dest`, direct, "", 0, 1, 1},
		{"inherited", "extends Parent", param, direct, "", 0, 1, 0},
		{"unrelated", "", param, "audit.countRedirects(dest);", "", 0, 0, 0},
		{"missing receiver", "", param, "sendRedirect(dest);", "", 0, 1, 0},
		{"other type", "", param, "other.sendRedirect(dest);", "", 0, 1, 0},
		{"project method", "", param, "out.recordRedirect(dest);", "", 0, 1, 0},
		{"empty argument list", "", param, "out.recordRedirect();", "", 0, 1, 0},
		{"comment only", "", param, "out.recordRedirect(/* no target */);", "", 0, 1, 0},
		{"unresolved argument", "", param, "out.recordRedirect(other);", "", 0, 0, 0},
		{"fixed helper", "", param, `forward("/home",out);`, helper, 0, 0, 0},
		{"local redirect helper", "", param, `sendRedirect(out,dest);`, `private void sendRedirect(HttpServletResponse result,String target){result.sendRedirect(target);}`, 1, 0, 0},
		{"explicit local helper", "", param, `this.sendRedirect(out,dest);`, `private void sendRedirect(HttpServletResponse result,String target){result.sendRedirect(target);}`, 1, 0, 0},
		{"local non-redirect", "", `@RequestParam("dest") String dest`, "sendRedirect(dest);", "private void sendRedirect(String text){}", 0, 0, 0},
		{"local overloaded", "", param, "sendRedirect(dest);", "private void sendRedirect(String text){} private void sendRedirect(){}", 0, 2, 0},
		{"same-name helper", "", param, `redirect(dest,out);`, strings.Replace(helper, "forward", "redirect", 1), 1, 0, 0},
		{"duplicate", "", param + ", HttpServletResponse extra", direct, "", 1, 0, 1},
		{"over limit", "", param + strings.Repeat(`, @RequestParam("next") String field`, 15), direct, "", 0, 1, 0},
		{"overload", "", param, `out.sendRedirect(dest, "extra");`, "", 0, 1, 0},
		{"arg alias", "", param, "out.sendRedirect(other);", "", 0, 1, 0},
		{"response argument", "", param, "out.sendRedirect(out);", "", 0, 1, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			params := tt.params
			for i := 0; strings.Contains(params, "String field"); i++ {
				params = strings.Replace(params, "String field", fmt.Sprintf("String p%d", i), 1)
			}
			src := prefix + tt.extends + ` { @GetMapping("/route") public void handle(` + params + "){" + tt.body + "}" + tt.extra + "}"
			r := httpReport(t, src)
			gaps, unread := splitUnread(r.Gaps)
			if len(r.Uses) != tt.uses || len(unread) != tt.unread || len(gaps) != tt.gaps || tt.gaps > 0 && gaps[0].Kind != "java_redirect_unresolved" {
				t.Fatalf("uses %d gaps %+v", len(r.Uses), r.Gaps)
			}
		})
	}
}

func TestJavaRedirectLocalDeclaration(t *testing.T) {
	const leaf = `class HttpServletResponse {void sendRedirect(String value){}}`
	const nested = `class http {static ` + leaf + `}`
	const deep = `class servlet {static ` + nested + `}`
	const route = `@RestController class Controller {
 @GetMapping("/go") public void go(@RequestParam("input") String item, jakarta.servlet.http.HttpServletResponse out) {out.sendRedirect(item);}
 }`
	for _, tc := range []struct {
		name, pkg, local string
		want             int
	}{
		{"own namespace", "package jakarta.servlet.http;", leaf, 0},
		{"comments", "package jakarta /* provider */ .servlet.http;", leaf, 0},
		{"one nested segment", "package jakarta.servlet;", nested, 0},
		{"two nested segments", "package jakarta;", deep, 0},
		{"namespace conflict", "package jakarta.servlet;", "interface http {}", 0},
		{"substring", "package jakarta.serv;", nested, 1},
		{"different top level", "package jakarta.servlet;", "class http2 {}", 1},
		{"unrelated", "package example;", leaf, 1},
		{"unrelated nested", "package example;", nested, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, simple := range []bool{false, true} {
				handler, imports := route, httpImports
				if simple {
					if tc.want > 0 && tc.local == leaf {
						continue
					}
					handler = strings.Replace(route, servletResponse, "HttpServletResponse", 1)
					imports += "import " + servletResponse + ";"
				}
				for _, decls := range []string{tc.local + handler, handler + tc.local} {
					r := httpReport(t, tc.pkg+imports+decls)
					gap := slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool { return g.Kind == "java_redirect_unresolved" })
					if len(r.Uses) != tc.want || gap != (tc.want == 0) {
						t.Errorf("simple %v, uses %d, gaps %v", simple, len(r.Uses), r.Gaps)
					}
				}
			}
		})
	}
}
