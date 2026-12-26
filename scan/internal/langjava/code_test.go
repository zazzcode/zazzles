package langjava

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func TestJavaCodeSource(t *testing.T) {
	const handler = `@GetMapping("/one") public void route(@RequestParam("q") String input)`
	const call = "engine.eval(input)"
	for _, tc := range []struct {
		typ   string
		bound bool
	}{
		{"javax.script.ScriptEngine", true},
		{"org.springframework.expression.Expression", false},
		{"invented.Evaluator", false},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			src := httpImports + "@RestController class C { // café\n final " + tc.typ + " engine; " + handler + " { " + call + "; } }"
			r := httpReport(t, src)
			if !tc.bound {
				if len(r.Uses) != 0 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "java_code_unresolved" || r.Gaps[0].At.StartByte != strings.Index(src, call) || r.Gaps[0].At.EndByte != strings.Index(src, call)+len(call) {
					t.Fatal(r.Uses, r.Gaps)
				}
				return
			}
			if len(r.Uses) != 1 || r.Uses[0].Code == nil || r.Uses[0].Sink.Text != call || r.Uses[0].Code.ContractID != "java-script-engine-v1" {
				t.Fatal(r.Uses, r.Gaps)
			}
		})
	}
}

func TestJavaCodeSourceHelper(t *testing.T) {
	const imported = "import javax.script.ScriptEngine;"
	const field = "private final ScriptEngine lecteur;"
	const helper = "private void relay(String texte, String data)"
	const sink = "this.lecteur.eval(/* café */ texte)"
	const query = `@RequestParam("q") String clé`
	const header = `@RequestHeader("Name") String nom`
	const route = `@GetMapping("/one") public void route(` + query + ", " + header + ")"
	const prefix = httpImports + "import org.springframework.web.bind.annotation.RequestHeader;\n" + imported + "\n@RestController class C {\n" + field + "\n" + helper + " { " + sink + "; }\n" + route + " {\n"
	for _, calls := range [][]string{
		{"relay(clé, nom)", "relay(nom, clé)"},
		{"relay(nom, clé)", "relay(clé, nom)"},
		{"relay(clé, nom)", "relay(clé, nom)"},
	} {
		src := prefix + strings.Join(calls, ";\n") + `; relay("fixed", nom); } }`
		r := httpReport(t, src)
		if len(r.Uses) != 2 || len(r.InvocationContexts) != 1 || r.Uses[0].ID == r.Uses[1].ID || len(r.Gaps) != 0 {
			t.Fatal(r.Uses, r.Gaps)
		}
		digest := fmt.Sprintf("%x", sha256.Sum256([]byte(src)))
		check := func(e analysis.Evidence, kind, expected string, start int) {
			t.Helper()
			if e.Kind != kind || e.Text != expected || e.Span.File != "C.java" || e.Span.StartByte != start || e.Span.EndByte != start+len(expected) || e.SHA256 != digest {
				t.Fatalf("%s at %d: %+v", expected, start, e)
			}
		}
		for i, u := range r.Uses {
			ctx := r.InvocationContexts[0]
			if u.Kind != "code_execution_candidate" || u.EntryID != ctx.EntryID || u.InvocationContextID != ctx.ID || u.ID == "" {
				t.Fatal(u)
			}
			if u.APIModel == nil || u.APIModel.ID != "java-script-engine-v1" || u.Code == nil ||
				u.Code.Operation != "ScriptEngine.eval" || u.Code.ContractID != u.APIModel.ID ||
				u.Code.ExecutionContext != "server" || u.Code.Shape != "whole_program" || len(u.Dependencies) != 1 || len(u.Code.Paths) != 1 {
				t.Fatal(u)
			}
			if err := u.Code.Validate(len(u.Dependencies), len(u.Context)); err != nil {
				t.Fatal(err)
			}
			check(u.Sink, u.Kind, sink, strings.Index(src, sink))
			if strings.Contains(u.Sink.ModelText, "café") || !strings.Contains(u.Sink.ModelText, "texte") {
				t.Fatal(u.Sink)
			}
			dep := u.Dependencies[0]
			if dep.SinkSlot != "code" || len(dep.Transfers) != 3 {
				t.Fatal(dep)
			}
			call := calls[i]
			start := len(prefix)
			if i == 1 {
				start += len(calls[0]) + 2
			}
			actual, _, _ := strings.Cut(strings.TrimPrefix(call, "relay("), ",")
			input := query
			if actual == "nom" {
				input = header
			}
			check(dep.Source, "input_source", input, strings.Index(src, input))
			check(dep.Transfers[0], "argument", actual, start+len("relay("))
			check(dep.Transfers[1], "parameter", "String texte", strings.Index(src, "String texte"))
			check(dep.Transfers[2], "code_operand", "texte", strings.Index(src, sink)+strings.Index(sink, "texte"))
			c := u.Completeness
			if c == nil || c.ClaimKind != "code" || len(c.Evidence["sink_binding"]) != 3 {
				t.Fatal(c)
			}
			for _, role := range []string{"input_source", "sink_binding", "invoked_callable", "control_flow", "code_operand"} {
				if !slices.Contains(c.Required, role) || len(c.Evidence[role]) == 0 {
					t.Fatal(role, c)
				}
			}
			if len(u.Context) != 5+i {
				t.Fatal(c)
			}
			check(c.Evidence["invoked_callable"][0], "invoked_callable", route, strings.Index(src, route))
			check(c.Evidence["sink_binding"][0], "sink_binding", "this.lecteur.eval", strings.Index(src, sink))
			check(c.Evidence["sink_binding"][1], "java_field", field, strings.Index(src, field))
			check(c.Evidence["sink_binding"][2], "java_import", imported, strings.Index(src, imported))
			check(c.Evidence["code_operand"][0], "code_operand", "texte", dep.Transfers[2].Span.StartByte)
			check(c.Evidence["input_source"][0], "input_source", input, dep.Source.Span.StartByte)
			check(u.Context[3], "helper_call", call, start)
			check(u.Context[4], "helper_signature", helper, strings.Index(src, helper))
			want := "raw"
			if i == 1 {
				want = "unknown"
				check(u.Context[5], "prior_call", calls[0], len(prefix))
			}
			if u.Code.Paths[0].Protection != want || len(c.Blockers) != i || len(c.Coverage) != i || c.Blockers == nil || c.Coverage == nil {
				t.Fatal(u)
			}
		}
	}
}

func TestJavaCodeSourceLimits(t *testing.T) {
	const field = "final javax.script.ScriptEngine engine;"
	const route = `@GetMapping("/one") public void route(@RequestParam("q") String q)`
	pad := "/*" + strings.Repeat("文", maxExcerptBytes) + "*/"
	for _, tc := range []struct {
		name, decl, body, helper, gap string
		uses                          int
	}{
		{"unqualified", field, "eval(q)", "", "java_code_unresolved", 0},
		{"type argument", field, "engine.<String>eval(q)", "", "java_code_unresolved", 0},
		{"unrelated method", field, "engine.put(q)", "", "", 0},
		{"literal", field, `engine.eval("fixed")`, "", "", 0},
		{"literal helper", field, `relay("fixed")`, "private void relay(String code){engine.eval(code);}", "", 0},
		{"shadow", field, "relay(q)", "private void relay(String engine){engine.eval(engine);}", "java_code_unresolved", 0},
		{"explicit", field, "relay(q)", "private void relay(String engine){this.engine.eval(engine);}", "", 1},
		{"static", field, "relay(q)", "private static void relay(String code){engine.eval(code);}", "java_code_unresolved", 0},
		{"mutable", "javax.script.ScriptEngine engine;", "engine.eval(q)", "", "java_code_unresolved", 0},
		{"array", field[:len(field)-1] + "[];", "engine.eval(q)", "", "java_code_unresolved", 0},
		{"duplicate", field + " int engine;", "engine.eval(q)", "", "java_code_unresolved", 0},
		{"unrelated", field + " final Other other;", "other.eval(q)", "", "java_code_unresolved", 0},
		{"chained", field, "engine.provider().eval(q)", "", "java_code_unresolved", 0},
		{"alias", field, "alias.eval(q)", "", "java_code_unresolved", 0},
		{"overload", field, `engine.eval("fixed", q)`, "", "java_code_unresolved", 0},
		{"no arguments", field, "engine.eval()", "", "java_code_unresolved", 0},
		{"nested", field, "engine.eval(clean(q))", "", "java_code_unresolved", 0},
		{"rewrite", field, "q = fixed; engine.eval(q)", "", "", 0},
		{"local alias", field, "String name=q; engine.eval(name)", "", "", 0},
		{"branch", field, "if (ok) check(q); engine.eval(q)", "", "", 0},
		{"large field", "final " + pad + " javax.script.ScriptEngine engine;", "engine.eval(q)", "", "java_code_unresolved", 0},
		{"large call", field, "engine.eval(" + pad + "q)", "", "work_limit", 0},
		{"large actual", field, "relay(" + pad + "q)", "private void relay(String code){engine.eval(code);}", "work_limit", 0},
		{"large formal", field, "relay(q)", "private void relay(" + pad + "String code){engine.eval(code);}", "work_limit", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := httpImports + "@RestController class C { " + tc.decl + " " + route + " { " + tc.body + "; } " + tc.helper + " }"
			r := httpReport(t, src)
			if len(r.Uses) != tc.uses || tc.gap == "" && len(r.Gaps) != 0 || tc.gap != "" && !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool { return g.Kind == tc.gap }) {
				t.Fatal(r.Uses, r.Gaps)
			}
		})
	}
}

func TestJavaCodeSourcePrior(t *testing.T) {
	const prefix = httpImports + `import org.springframework.web.bind.annotation.RequestHeader;
 @RestController class C {
 final javax.script.ScriptEngine engine;
 @GetMapping("/one") public void route(@RequestHeader("Key") String a, @RequestHeader("key") String b, @RequestParam("Key") String c) { `
	pad := "/*" + strings.Repeat("x", maxExcerptBytes) + "*/"
	for _, tc := range []struct {
		earlier, protection string
		gaps                int
	}{
		{"check(a)", "unknown", 1},
		{"check(c)", "raw", 0},
		{"engine.eval(a)", "unknown", 1},
		{"java.nio.file.Files.readString(java.nio.file.Path.of(a))", "unknown", 1},
		{"check(" + pad + "a)", "unknown", 2},
	} {
		src := prefix + tc.earlier + "; engine.eval(b); } }"
		r := httpReport(t, src)
		if len(r.Uses) == 0 {
			t.Fatal(r.Gaps)
		}
		u := r.Uses[len(r.Uses)-1]
		if u.Code == nil || u.Code.Paths[0].Protection != tc.protection || len(u.Gaps) != tc.gaps ||
			!slices.Equal(u.Gaps, u.Completeness.Blockers) || !slices.Equal(u.Gaps, u.Completeness.Coverage) ||
			u.Dependencies[0].Source.Text != `@RequestHeader("key") String b` {
			t.Fatal(u)
		}
		if tc.gaps == 0 {
			continue
		}
		if u.Gaps[0].Kind != "java_code_prior_call" || u.Gaps[0].At.StartByte != len(prefix) || u.Gaps[0].At.EndByte != len(prefix)+len(tc.earlier) {
			t.Fatal(u.Gaps)
		}
		control := u.Completeness.Evidence["control_flow"]
		if tc.gaps == 2 {
			if u.Gaps[1].Kind != "work_limit" || len(control) != 3 || control[0].Kind != "prior_input" || control[0].Text != "a" || control[1].Kind != "prior_method" || control[1].Text != "check" {
				t.Fatal(control)
			}
		} else if len(control) != 2 || control[0].Kind != "prior_call" || control[0].Text != tc.earlier {
			t.Fatal(control)
		}
	}
}

func TestJavaCodeBudget(t *testing.T) {
	const body = `
 LOG.info(note);
 Files.readString(Path.of(résumé));
 relay(résumé);
 desk.send("SELECT * FROM labels WHERE name = " + note);
 relay(note);
 java.lang.Runtime.getRuntime().exec(new String[]{"fixed", note});
 }
 private final javax.script.ScriptEngine engine;
 private void relay(String text){engine.eval(text);}
 @GetMapping("/jump") public void jump(@RequestParam("item") String item, jakarta.servlet.http.HttpServletResponse out) {
 out.sendRedirect(item);
 relay(item);
 }
 @GetMapping("/end") public void last(@RequestParam("token") String note) {
 LOG.info(note);
 `
	full, left := sqlOrderSource(t, body, maxExpansion)
	const log, script = "log_sink_candidate", "code_execution_candidate"
	want := []string{log, log, "path_traversal_candidate", script, "sql_query_candidate", script, "command_execution_candidate", "open_redirect_candidate", script, log}
	if len(full.Uses) != len(want) {
		t.Fatalf("unexpected complete inventory: %d uses, gaps %v", len(full.Uses), full.Gaps)
	}
	for i, u := range full.Uses {
		if u.Kind != want[i] {
			t.Fatalf("use %d: %s", i, u.Kind)
		}
	}
	cost := maxExpansion - left
	if cost <= 0 || cost > 500 {
		t.Fatalf("unexpected helper expansion %d", cost)
	}
	// This spelling consumes the same argument, through the same helper,
	// without a script contract. The two runs must spend the same budget.
	control := strings.Replace(body, "engine.eval", "engine.emit", 1)
	for budget := 0; budget <= cost; budget++ {
		after, available := sqlOrderSource(t, body, budget)
		before, remaining := sqlOrderSource(t, control, budget)
		if available != remaining {
			t.Fatalf("budget %d changed from %d to %d", budget, remaining, available)
		}
		if budget < cost && (len(after.Gaps) != 1 || after.Gaps[0].Kind != "work_limit" || after.Gaps[0].At != after.Files[0].Span) {
			t.Fatalf("budget %d: gaps %v", budget, after.Gaps)
		}
		if budget == cost && (len(after.Gaps) > 0 || len(after.Uses) != len(want)) {
			t.Fatalf("incomplete at budget %d", budget)
		}
		pos, older := 0, 0
		for _, u := range after.Uses {
			off := slices.IndexFunc(full.Uses[pos:], func(w analysis.CandidateUse) bool { return u.ID == w.ID })
			if off < 0 || !reflect.DeepEqual(u, full.Uses[pos+off]) {
				t.Fatalf("budget %d changed %s", budget, u.Sink.Text)
			}
			pos += off + 1
			if u.Code != nil {
				continue
			}
			if older >= len(before.Uses) || u.Sink.Span != before.Uses[older].Sink.Span || u.Kind != before.Uses[older].Kind {
				t.Fatalf("budget %d displaced earlier use %d", budget, older)
			}
			older++
		}
		if older != len(before.Uses) {
			t.Fatalf("budget %d dropped earlier uses", budget)
		}
	}
}

func TestJavaCodeUnbound(t *testing.T) {
	for _, tc := range []struct {
		params, body, method string
		gaps, unread         int
	}{
		{`@RequestParam("q") String name, javax.script.ScriptEngine engine`, "engine.eval(name);", "", 1, 1},
		{`@RequestParam("q") String name`, "eval(name);", "private void eval(String value){}", 0, 0},
		{`@RequestParam("q") String name`, "this.eval(name);", "private void eval(String value){}", 0, 0},
		{`@RequestParam("q") String name`, "eval(name);", "", 1, 0},
	} {
		r := httpReport(t, httpImports+`@RestController class C { @GetMapping("/page") public void page(`+tc.params+"){"+tc.body+"}"+tc.method+"}")
		gaps, unread := splitUnread(r.Gaps)
		if len(r.Uses) != 0 || len(unread) != tc.unread || len(gaps) != tc.gaps || tc.gaps > 0 && gaps[0].Kind != "java_code_unresolved" {
			t.Fatalf("%s: %d uses, gaps %v", tc.body, len(r.Uses), r.Gaps)
		}
	}
}

const (
	javaCodeImport = "import javax.script.ScriptEngine;"
	javaCodeField  = "private final ScriptEngine lecteur;"
	javaCodeHelper = "private void relay(String texte, String data)"
	javaCodeSink   = "this.lecteur.eval(/* café */ texte)"
	javaCodeQuery  = `@RequestParam("q") String clé`
	javaCodeHeader = `@RequestHeader("Name") String nom`
	javaCodeRoute  = `@GetMapping("/one") public void route(` + javaCodeQuery + ", " + javaCodeHeader + ")"
	javaCodePrefix = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RequestHeader;
` + javaCodeImport + "\n@RestController class C {\n" + javaCodeField + "\n" + javaCodeHelper + " { " + javaCodeSink + "; }\n" + javaCodeRoute + " {\n"
	javaCodeCall = "relay(clé, nom)"
)

func BenchmarkJavaCodeRepeated(b *testing.B) {
	for _, n := range []int{1, 32, 128} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			raw := []byte(javaCodePrefix + strings.Repeat(javaCodeCall+";\n", n) + "} }")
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

func TestJavaCodeInheritedReceiver(t *testing.T) {
	const field = "final javax.script.ScriptEngine engine;"
	const call = "engine.eval(input)"
	for _, tc := range []struct{ name, base, relation, member string }{
		{"base and own field", "class Base {}", "extends Base", field},
		{"interface and own field", "interface Parent {}", "implements Parent", field},
		{"inherited only", "class Base {" + field + "}", "extends Base", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := httpImports + tc.base + " @RestController class C " + tc.relation + " { " + tc.member +
				` @GetMapping("/one") public void route(@RequestParam("q") String input) { ` + call + "; } }"
			report := httpReport(t, src)
			if len(report.InvocationContexts) != 1 || len(report.Uses) != 0 || len(report.Gaps) != 1 || report.Gaps[0].Kind != "java_code_unresolved" || report.Gaps[0].At != registrationSpan(t, src, call) {
				t.Fatalf("expected an unresolved receiver at the call, got %d contexts, %d uses and %+v", len(report.InvocationContexts), len(report.Uses), report.Gaps)
			}
		})
	}
}
