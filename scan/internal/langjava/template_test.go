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

const templateImports = httpImports + `import com.github.jknack.handlebars.Handlebars;
import org.springframework.web.bind.annotation.RequestHeader;
`
const templateClass = templateImports + `@RestController class C { // café
 private final Handlebars engine;
`
const templateRoute = `@GetMapping("/one") public void one(@RequestParam("q") String name) {`

func TestJavaTemplateSource(t *testing.T) {
	const call = "engine.compileInline(/* source */ name)"
	src := templateClass + templateRoute + call + ";} }"
	r := httpReport(t, src)
	if len(r.Uses) != 1 || len(r.Gaps) != 0 {
		t.Fatalf("uses %+v gaps %+v", r.Uses, r.Gaps)
	}
	verifyTemplate(t, src, r, r.Uses[0], call, "name", "name", "")
}

func verifyTemplate(t *testing.T, src string, r *analysis.AnalysisReport, u analysis.CandidateUse, call, parameter, operand, helper string) {
	t.Helper()
	const id = "java-handlebars-inline-v1"
	c := u.Code
	if u.Kind != "template_injection_candidate" || u.XSS != nil || c == nil || c.Operation != "Handlebars.compileInline" || c.ExecutionContext != "template_engine" || c.ContractID != id || c.Shape != "whole_program" {
		t.Fatal(u)
	}
	if u.APIModel == nil || u.APIModel.ID != id || u.APIModel.Library != "com.github.jknack.handlebars.Handlebars" {
		t.Fatal(u.APIModel)
	}
	if len(u.Dependencies) != 1 || u.Sink.Text != call || u.Sink.Span.StartByte != strings.Index(src, call) {
		t.Fatal(u)
	}
	if err := c.Validate(len(u.Dependencies), len(u.Context)); err != nil {
		t.Fatal(err)
	}
	dep := u.Dependencies[0]
	i := slices.IndexFunc(r.InvocationContexts, func(ctx analysis.InvocationContext) bool { return ctx.ID == u.InvocationContextID })
	if i < 0 || u.EntryID != r.InvocationContexts[i].EntryID || u.EntryID == "" || u.ID == "" {
		t.Fatal(u)
	}
	ctx := r.InvocationContexts[i]
	j := slices.IndexFunc(ctx.Inputs, func(input analysis.InputBinding) bool { return input.Parameter == parameter })
	if j < 0 || dep.Source != ctx.Inputs[j].Origin.Evidence[0] || dep.SinkSlot != "code" || !strings.HasSuffix(dep.Source.Text, " "+parameter) {
		t.Fatal(dep)
	}
	transfers := dep.Transfers
	if helper != "" {
		if len(transfers) != 3 || transfers[0].Text != parameter || transfers[1].Text != "String "+operand ||
			transfers[0].Span.StartByte != strings.Index(src, helper)+strings.Index(helper, parameter) ||
			transfers[1].Span.StartByte != strings.Index(src, "String "+operand) {
			t.Fatal(transfers)
		}
	} else if len(transfers) != 1 {
		t.Fatal(transfers)
	}
	terminal := transfers[len(transfers)-1]
	if terminal.Kind != "code_operand" || terminal.Text != operand || terminal.Span.StartByte != strings.Index(src, call)+strings.LastIndex(call, operand) {
		t.Fatal(terminal)
	}
	if u.Completeness == nil || !slices.Equal(u.Completeness.Evidence["code_operand"], []analysis.Evidence{terminal}) {
		t.Fatal(u)
	}
	evidence := append(slices.Clone(u.Context), transfers...)
	evidence = append(evidence, dep.Source, u.Sink)
	for _, entries := range u.Completeness.Evidence {
		evidence = append(evidence, entries...)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(src)))
	for _, e := range evidence {
		if e.SHA256 != digest || e.Span.File != "C.java" || e.Text != src[e.Span.StartByte:e.Span.EndByte] {
			t.Fatal(e)
		}
	}
	want := []string{"private final Handlebars engine;", "import com.github.jknack.handlebars.Handlebars;", "engine.compileInline"}
	if helper != "" {
		want = append(want, helper, "private void build(String pattern, String data)")
	}
	if !slices.Equal(u.Completeness.Evidence["input_source"], []analysis.Evidence{dep.Source}) || !slices.Contains(u.Completeness.Evidence["control_flow"], u.Sink) {
		t.Fatal(u.Completeness)
	}
	for _, text := range want {
		if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Text == text }) {
			t.Fatalf("missing %q in %+v", text, evidence)
		}
	}
}

func TestJavaTemplateSourceCallers(t *testing.T) {
	const prefix = templateClass + `private void build(String pattern, String data) { engine.compileInline(pattern); }
 `
	const first = templateRoute + `build(name, "fixed");}`
	const second = `@GetMapping("/two") public void two(@RequestHeader("H") String title, @RequestParam("text") String body) {build(title, body);}`
	for _, order := range [][]string{{first, second}, {second, first}} {
		for _, actual := range []string{"title, body", "body, title"} {
			src := prefix + strings.Replace(strings.Join(order, "\n"), "title, body", actual, 1) + "}"
			r := httpReport(t, src)
			if len(r.Uses) != 2 || len(r.InvocationContexts) != 2 || r.Uses[0].ID == r.Uses[1].ID || r.Uses[0].EntryID == r.Uses[1].EntryID || r.Uses[0].InvocationContextID == r.Uses[1].InvocationContextID {
				t.Fatal(r.Uses, r.Gaps)
			}
			for i, u := range r.Uses {
				param, helper := "name", `build(name, "fixed")`
				if order[i] == second {
					param, _, _ = strings.Cut(actual, ",")
					helper = "build(" + actual + ")"
				}
				verifyTemplate(t, src, r, u, "engine.compileInline(pattern)", param, "pattern", helper)
				handler := u.Completeness.Evidence["invoked_callable"][0]
				if !strings.HasPrefix(order[i], handler.Text) {
					t.Fatal(handler)
				}
			}
		}
	}
}

func TestJavaTemplateSourceBoundary(t *testing.T) {
	const call = "engine.compileInline(name)"
	const helper = `private void build(String engine, String value) {engine.compileInline(value);}`
	for _, tc := range []struct {
		name, field, body, extra string
		uses                     int
		gap                      string
	}{
		{"resource", "", "engine.compile(name)", "", 0, ""},
		{"render", "", "page.apply(name)", "com.github.jknack.handlebars.Template page;", 0, ""},
		{"fixed", "", `engine.compileInline("fixed")`, "", 0, ""},
		{"fixed helper", "", `build("fixed", name)`, `private void build(String source, String data) {engine.compileInline(source);}`, 0, ""},
		{"overload", "", "engine.compileInline(name, name)", "", 0, "java_template_unresolved"},
		{"missing", "", "engine.compileInline()", "", 0, "java_template_unresolved"},
		{"unknown argument", "", "engine.compileInline(other)", "", 0, "java_template_unresolved"},
		{"chained", "", "getEngine().compileInline(name)", "", 0, "java_template_unresolved"},
		{"unbound", "", "other.compileInline(name)", "", 0, "java_template_unresolved"},
		{"shadow", "", `build("fixed", name)`, helper, 0, "java_template_unresolved"},
		{"explicit this", "", `build("fixed", name)`, strings.Replace(helper, "engine.compileInline", "this.engine.compileInline", 1), 1, ""},
		{"qualified", "com.github.jknack.handlebars.Handlebars", call, "", 1, ""},
		{"mustache", "com.github.mustachejava.MustacheFactory", call, "", 0, "java_template_unresolved"},
		{"other method", "com.github.mustachejava.MustacheFactory", "engine.compile(name)", "", 0, ""},
		{"invented", "example.Compiler", call, "", 0, "java_template_unresolved"},
		{"unsupported prefix", "", "String other = name; " + call, "", 0, ""},
		{"excerpt", "", "engine.compileInline(/*" + strings.Repeat("x", maxExcerptBytes) + "*/name)", "", 0, "work_limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prefix := templateClass
			if tc.field != "" {
				prefix = strings.Replace(prefix, "final Handlebars", "final "+tc.field, 1)
			}
			src := prefix + templateRoute + tc.body + ";} " + tc.extra + "}"
			r := httpReport(t, src)
			if len(r.Uses) != tc.uses {
				t.Fatal(r.Uses, r.Gaps)
			}
			if tc.gap == "" {
				if len(r.Gaps) != 0 {
					t.Fatal(r.Gaps)
				}
				return
			}
			if len(r.Gaps) != 1 || r.Gaps[0].Kind != tc.gap {
				t.Fatal(r.Gaps)
			}
			at := r.Gaps[0].At
			if at.File != "C.java" || !strings.Contains(src[at.StartByte:at.EndByte], "compileInline") {
				t.Fatal(at)
			}
		})
	}
}

func TestJavaTemplateSourcePrior(t *testing.T) {
	const route = `@GetMapping("/one") public void one(@RequestHeader("Token") String first, @RequestHeader("token") String second, @RequestParam("token") String other) {`
	for _, tc := range []struct{ check, protection string }{{"check(first)", "unknown"}, {"check(other)", "raw"}} {
		src := templateClass + route + tc.check + "; engine.compileInline(second); } }"
		r := httpReport(t, src)
		if len(r.Uses) != 1 {
			t.Fatal(r.Gaps)
		}
		u := r.Uses[0]
		if u.Code.Paths[0].Protection != tc.protection || (len(u.Completeness.Blockers) > 0) != (tc.protection == "unknown") || !strings.HasSuffix(u.Dependencies[0].Source.Text, " second") {
			t.Fatal(u)
		}
		if tc.protection == "unknown" && (len(u.Gaps) != 1 || u.Gaps[0].Kind != "java_template_prior_call" || u.Gaps[0].At.StartByte != strings.Index(src, tc.check)) {
			t.Fatal(u.Gaps)
		}
	}
}

func TestJavaTemplateSourceSibling(t *testing.T) {
	src := templateClass + `private final javax.script.ScriptEngine script;
 @GetMapping("/one") public void one(@RequestParam("q") String name, @RequestHeader("H") String body) {
 script.eval(body); engine.compileInline(name); engine.compileInline(name); } }`
	r := httpReport(t, src)
	if len(r.Uses) != 3 {
		t.Fatal(r.Uses, r.Gaps)
	}
	if r.Uses[0].Kind != "code_execution_candidate" || r.Uses[0].Code.ExecutionContext != "server" || r.Uses[0].APIModel.ID == r.Uses[1].APIModel.ID || r.Uses[1].ID == r.Uses[2].ID {
		t.Fatal(r.Uses, r.Gaps)
	}
	for i, protection := range []string{"raw", "unknown"} {
		u := r.Uses[i+1]
		if u.Kind != "template_injection_candidate" || u.Code.ExecutionContext != "template_engine" || u.Code.Paths[0].Protection != protection || !strings.HasSuffix(u.Dependencies[0].Source.Text, " name") {
			t.Fatal(u)
		}
	}
}

func TestJavaTemplateSourceDeclaredReceiver(t *testing.T) {
	// Check the same argument transfer independently of the operation contract.
	for _, tc := range []struct{ typ, method string }{
		{"com.github.jknack.handlebars.Handlebars", "compileInline"},
		{"com.github.mustachejava.MustacheFactory", "compile"},
		{"example.Compiler", "translate"},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			parser, err := parse.OpenParser(java.Language())
			if err != nil {
				t.Fatal(err)
			}
			defer parser.Close()
			raw := []byte("class C { final " + tc.typ + " compiler; void run(String text) {compiler." + tc.method + "(text);} }")
			s := source{raw: raw, imports: map[string]importBinding{}, remaining: maxExpansion}
			tree := parser.Parse(raw, nil)
			defer tree.Close()
			c := &class{src: &s, node: tree.RootNode().NamedChild(0)}
			m := &method{class: c, node: c.node.ChildByFieldName("body").NamedChild(1)}
			call := m.node.ChildByFieldName("body").NamedChild(0).NamedChild(0)
			param := codeChildren(m.node.ChildByFieldName("parameters"))[0]
			f := invocation{handler: m, members: indexFields(c), values: map[string]argument{
				"text": {key: "q", container: "query", dep: analysis.Dependency{Source: s.evidence("input_source", param)}},
			}}
			args, ok := s.arguments(call, f.values)
			binding, verified := f.fieldBinding(m, call, tc.typ)
			if !ok || !verified || len(args) != 1 || args[0].key != "q" || s.text(args[0].node) != "text" || args[0].dep.Source.Text != "String text" {
				t.Fatal(args, binding)
			}
			if len(binding) != 2 || binding[0].Text != "compiler."+tc.method || binding[1].Text != "final "+tc.typ+" compiler;" {
				t.Fatal(binding)
			}
		})
	}
}

func BenchmarkJavaTemplateRepeated(b *testing.B) {
	for _, n := range []int{1, 32, 128} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			prefix := strings.NewReplacer(javaCodeImport, "import com.github.jknack.handlebars.Handlebars;", javaCodeField, "private final Handlebars pages;", javaCodeSink, "this.pages.compileInline(/* café */ texte)").Replace(javaCodePrefix)
			raw := []byte(prefix + strings.Repeat(javaCodeCall+";\n", n) + "} }")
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

func TestJavaTemplateBudget(t *testing.T) {
	const body = `
 build(note);
 relay(résumé);
 Files.readString(Path.of(résumé));
 build(résumé);
 desk.send("SELECT * FROM labels WHERE name = " + note);
 relay(note);
 java.lang.Runtime.getRuntime().exec(new String[]{"fixed", note});
 }
 private final com.github.jknack.handlebars.Handlebars compiler;
 private final javax.script.ScriptEngine script;
 private void build(String source) { compiler.compileInline(source); }
 private void relay(String text) { script.eval(text); }
 @GetMapping("/jump") public void jump(@RequestParam("item") String item, jakarta.servlet.http.HttpServletResponse out) {
 relay(item);
 out.sendRedirect(item);
 build(item);
 }
 @GetMapping("/later") public void later(@RequestParam("token") String key) {
 compiler.compileInline(key);
 LOG.info(key);
 `
	const template, script = "template_injection_candidate", "code_execution_candidate"
	want := []string{"log_sink_candidate", template, script, "path_traversal_candidate", template,
		"sql_query_candidate", script, "command_execution_candidate", script, "open_redirect_candidate",
		template, template, "log_sink_candidate"}
	full, left := sqlOrderSource(t, body, maxExpansion)
	var kinds []string
	for _, u := range full.Uses {
		kinds = append(kinds, u.Kind)
	}
	if !slices.Equal(kinds, want) || len(full.Gaps) != 0 {
		t.Fatalf("uses %v, gaps %v", kinds, full.Gaps)
	}
	cost := maxExpansion - left
	if cost <= 0 || cost > 500 {
		t.Fatalf("unexpected work %d", cost)
	}
	// Keep the helper, source offsets and argument flow. The spelling changes
	// the digest, so compare earlier bindings by location across snapshots.
	control := strings.ReplaceAll(body, "compileInline", "compileSource")
	for budget := 0; budget <= cost; budget++ {
		got, remaining := sqlOrderSource(t, body, budget)
		before, prior := sqlOrderSource(t, control, budget)
		if remaining != prior || !reflect.DeepEqual(got.Gaps, before.Gaps) {
			t.Fatalf("budget %d changed remaining work or gaps: %d %v vs %d %v", budget, prior, before.Gaps, remaining, got.Gaps)
		}
		if budget < cost && (len(got.Gaps) != 1 || got.Gaps[0].Kind != "work_limit" || got.Gaps[0].At != got.Files[0].Span) {
			t.Fatalf("budget %d: gaps %v", budget, got.Gaps)
		}
		if budget == cost && (remaining != 0 || len(got.Gaps) != 0 || len(got.Uses) != len(full.Uses)) {
			t.Fatalf("incomplete at exact budget %d", budget)
		}
		pos, earlier := 0, 0
		for _, u := range got.Uses {
			i := slices.IndexFunc(full.Uses[pos:], func(v analysis.CandidateUse) bool { return u.ID == v.ID })
			if i < 0 || !reflect.DeepEqual(u, full.Uses[pos+i]) {
				t.Fatalf("budget %d changed evidence or order of %s", budget, u.Sink.Text)
			}
			pos += i + 1
			if u.Kind == template {
				continue
			}
			if earlier >= len(before.Uses) {
				t.Fatalf("budget %d added %s", budget, u.Sink.Text)
			}
			old := before.Uses[earlier]
			if u.Kind != old.Kind || u.Sink.Span != old.Sink.Span || len(u.Dependencies) != 1 || len(old.Dependencies) != 1 ||
				!reflect.DeepEqual(u.Code, old.Code) || !reflect.DeepEqual(u.APIModel, old.APIModel) || !slices.Equal(u.Gaps, old.Gaps) {
				t.Fatalf("budget %d changed prior use %d (%s)", budget, earlier, u.Sink.Text)
			}
			dep, original := u.Dependencies[0], old.Dependencies[0]
			if dep.Source.Span != original.Source.Span || !slices.EqualFunc(dep.Transfers, original.Transfers, func(a, b analysis.Evidence) bool {
				return a.Kind == b.Kind && a.Span == b.Span && a.Text == b.Text
			}) {
				t.Fatalf("budget %d changed prior use %d (%s)", budget, earlier, u.Sink.Text)
			}
			earlier++
		}
		if earlier != len(before.Uses) {
			t.Fatalf("budget %d dropped earlier uses", budget)
		}
	}
}

func TestJavaTemplateSourceUnresolved(t *testing.T) {
	const call = "engine.compileInline(name)"
	for _, tc := range []struct {
		name, prefix, route string
		unread              int
	}{
		{"non-string input", templateClass, strings.Replace(templateRoute, "String name", "int name", 1), 1},
		{"superclass", strings.Replace(templateClass, "class C", "class C extends Base", 1), templateRoute, 0},
		{"interface", strings.Replace(templateClass, "class C", "class C implements View", 1), templateRoute, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := tc.prefix + tc.route + call + "; } }"
			r := httpReport(t, src)
			gaps, unread := splitUnread(r.Gaps)
			if len(r.InvocationContexts) != 1 || len(unread) != tc.unread || len(r.Uses) != 0 || len(gaps) != 1 || gaps[0].Kind != "java_template_unresolved" || gaps[0].At != registrationSpan(t, src, call) {
				t.Fatal(r.InvocationContexts, r.Uses, r.Gaps)
			}
		})
	}
}
