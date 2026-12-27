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

const decoderImports = httpImports + `import org.springframework.web.bind.annotation.RequestHeader;
import com.thoughtworks.xstream.XStream;
`

const decoderField = "private final XStream reader;"
const decoderHandler = `@GetMapping("/one") public void route(@RequestParam("q") String entrée, @RequestHeader("H") String note)`
const decoderPrefix = decoderImports + "@RestController class C { // café\n" + decoderField + "\n"
const decoderSink = "this.reader.fromXML(/* 文 */ second)"
const decoderHelper = "private void accept(String first, String second)"

func TestJavaDeserializationData(t *testing.T) {
	const query = `@RequestParam("q") String entrée`
	const header = `@RequestHeader("H") String note`
	for _, tc := range []struct {
		name, body, helper string
		inputs             []string
	}{
		{"direct", "reader.fromXML(entrée); reader.fromXML(note);", "", []string{query, header}},
		{"direct reversed", "reader.fromXML(note); reader.fromXML(entrée);", "", []string{header, query}},
		{"helper", "accept(\"first\", entrée); accept(\"second\", note);", decoderHelper + " { " + decoderSink + "; }", []string{query, header}},
		{"helper reversed", "accept(\"first\", note); accept(\"second\", entrée);", decoderHelper + " { " + decoderSink + "; }", []string{header, query}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := decoderPrefix + tc.helper + "\n" + decoderHandler + " { " + tc.body + " } }"
			r := httpReport(t, src)
			if len(r.Uses) != 2 || len(r.InvocationContexts) != 1 || r.Uses[0].ID == r.Uses[1].ID {
				t.Fatalf("expected two distinct data paths, got %d uses and gaps %v", len(r.Uses), r.Gaps)
			}
			ctx := r.InvocationContexts[0]
			for i, u := range r.Uses {
				checkDecoderData(t, src, ctx, u, tc.inputs[i], strings.Split(tc.body, "; ")[i])
			}
		})
	}
}

func checkDecoderData(t *testing.T, src string, ctx analysis.InvocationContext, u analysis.CandidateUse, input, statement string) {
	t.Helper()
	const contract = "java-xstream-string-v1"
	const kind = "deserialization_candidate"
	if u.Kind != kind || u.EntryID != ctx.EntryID || u.InvocationContextID != ctx.ID || u.APIModel == nil || u.APIModel.ID != contract || u.Assessment.Status != "not_run" {
		t.Fatal(u)
	}
	f := u.Deserialization
	if f == nil || f.Operation != "XStream.fromXML" || f.ContractID != contract || f.Capability != "unresolved" || f.OptionGap != "version_unknown" || f.Option != "" || f.Version != "" || len(f.Controls) != 0 || len(f.Paths) != 1 || len(u.Dependencies) != 1 {
		t.Fatal(f)
	}
	if err := f.Validate(len(u.Dependencies), len(u.Context)); err != nil {
		t.Fatal(err)
	}
	p := f.Paths[0]
	dep := u.Dependencies[0]
	if p.Dependency != 0 || p.Operand != "data" || p.Protection != "raw" || len(p.Controls) != 0 || dep.SinkSlot != "data" {
		t.Fatal(p, dep)
	}
	c := u.Completeness
	if c == nil || c.ClaimKind != "deserialization" || !slices.Equal(c.Required, []string{"input_source", "sink_binding", "invoked_callable", "control_flow", "deserialization_operand", "entry_registration", "dispatch_binding", "invocation_binding"}) {
		t.Fatal(c)
	}
	if len(u.Gaps) != 1 || u.Gaps[0].Kind != "java_deserialization_type_policy" || u.Gaps[0].At != u.Sink.Span || !slices.Equal(c.Blockers, u.Gaps) || !slices.Equal(c.Coverage, u.Gaps) {
		t.Fatal(u.Gaps, c)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(src)))
	check := func(e analysis.Evidence, role, owner, value string) {
		t.Helper()
		if e.Kind != role || e.Text != value || e.Span != registrationSpanIn(t, src, owner, value) || e.SHA256 != digest {
			t.Fatalf("expected %s %q within %q, got %+v", role, value, owner, e)
		}
	}
	name := input[strings.LastIndexByte(input, ' ')+1:]
	if !slices.ContainsFunc(ctx.Inputs, func(b analysis.InputBinding) bool {
		return b.Parameter == name && len(b.Origin.Evidence) == 1 && b.Origin.Evidence[0] == dep.Source
	}) {
		t.Fatal(dep.Source, ctx.Inputs)
	}
	check(c.Evidence["entry_registration"][0], "java_http_mapping", decoderHandler, `@GetMapping("/one")`)
	check(c.Evidence["dispatch_binding"][0], "java_http_mapping", decoderHandler, `@GetMapping("/one")`)
	if !slices.Equal(c.Evidence["invocation_binding"], []analysis.Evidence{ctx.Inputs[0].Origin.Evidence[0], ctx.Inputs[1].Origin.Evidence[0]}) {
		t.Fatal(c.Evidence["invocation_binding"])
	}
	check(dep.Source, "input_source", decoderHandler, input)
	check(c.Evidence["invoked_callable"][0], "invoked_callable", src, decoderHandler)
	call := strings.TrimSuffix(statement, ";")
	transfers := dep.Transfers
	control := []analysis.Evidence{u.Sink}
	if strings.HasPrefix(call, "accept(") {
		if len(transfers) != 3 || len(u.Context) != 5 {
			t.Fatal(transfers, u.Context)
		}
		check(u.Context[3], "helper_call", src, call)
		check(u.Context[4], "helper_signature", src, decoderHelper)
		control = append(control, u.Context[3:]...)
		check(transfers[0], "argument", call, name)
		check(transfers[1], "parameter", decoderHelper, "String second")
		transfers = transfers[2:]
		call, name = decoderSink, "second"
	} else if len(u.Context) != 3 {
		t.Fatal(u.Context)
	}
	check(u.Sink, kind, src, call)
	if call == decoderSink && (u.Sink.ModelText == "" || strings.Contains(u.Sink.ModelText, "文") || len(u.Sink.ModelText) != len(call)) {
		t.Fatal(u.Sink)
	}
	check(u.Context[0], "sink_binding", call, strings.Split(call, "(")[0])
	check(u.Context[1], "java_field", src, decoderField)
	check(u.Context[2], "java_import", src, "import com.thoughtworks.xstream.XStream;")
	if len(transfers) != 1 {
		t.Fatal(transfers)
	}
	check(transfers[0], "deserialization_operand", call, name)
	if !slices.Equal(c.Evidence["input_source"], []analysis.Evidence{dep.Source}) || !slices.Equal(c.Evidence["sink_binding"], u.Context[:3]) || !slices.Equal(c.Evidence["deserialization_operand"], transfers) || !slices.Equal(c.Evidence["control_flow"], control) || u.ID == "" {
		t.Fatal(c, u.ID)
	}
}

func TestJavaDeserializationBinding(t *testing.T) {
	const full = "private final com.thoughtworks.xstream.XStream codec;"
	const call = "codec.fromXML(entrée)"
	for _, tc := range []struct {
		name, imports, fields, receiver string
		bound                           bool
	}{
		{"qualified", "", full, "codec", true},
		{"plain data", "", "final sample.docs.DocumentReader codec;", "codec", false},
		{"invented", "", "final unknown.dev.Reader codec;", "codec", false},
		{"conflicting import", "import other.XStream;", decoderField, "reader", false},
		{"type shadow", "", "class XStream {} " + decoderField, "reader", false},
		{"hidden", "", "final XStream note;", "note", false},
		{"explicit", "", "final XStream note;", "this.note", true},
		{"mutable", "", "XStream reader;", "reader", false},
		{"static", "", "static final XStream reader;", "reader", false},
		{"array", "", "final XStream reader[];", "reader", false},
		{"duplicate", "", decoderField + " int reader;", "reader", false},
		{"alias", "", decoderField, "other.reader", false},
		{"chained", "", decoderField, "reader.access()", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			operation := strings.Replace(call, "codec", tc.receiver, 1)
			src := decoderImports + tc.imports + "@RestController class C { " + tc.fields + " " + decoderHandler + " { " + operation + "; } }"
			r := httpReport(t, src)
			if !tc.bound {
				if len(r.Uses) != 0 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "java_deserialization_unresolved" || r.Gaps[0].At != registrationSpan(t, src, operation) {
					t.Fatal(r.Uses, r.Gaps)
				}
				return
			}
			if len(r.Uses) != 1 || r.Uses[0].Deserialization == nil || len(r.Gaps) != 0 {
				t.Fatal(r.Uses, r.Gaps)
			}
			u := r.Uses[0]
			if u.Sink.Text != operation || u.Context[0].Text != tc.receiver+".fromXML" || u.Context[1].Text != tc.fields || (len(u.Context) == 2) != (tc.fields == full) {
				t.Fatal(u.Context)
			}
		})
	}
}

func TestJavaDeserializationOtherOperands(t *testing.T) {
	for _, tc := range []struct{ name, call, gap string }{
		{"fixed", `reader.fromXML("fixed")`, ""},
		{"rewrite", "entrée = note; reader.fromXML(entrée)", ""},
		{"local", "String value = entrée; reader.fromXML(value)", ""},
		{"branch", "if (ready) check(note); reader.fromXML(entrée)", ""},
		{"plain parser", "document.parse(entrée)", ""},
		{"empty", "reader.fromXML()", "java_deserialization_unresolved"},
		{"extra", "reader.fromXML(entrée, note)", "java_deserialization_unresolved"},
		{"file", "reader.fromXML(new java.io.File(entrée))", "java_deserialization_unresolved"},
		{"stream", "reader.fromXML(stream)", "java_deserialization_unresolved"},
		{"URL", "reader.fromXML(new java.net.URL(entrée))", "java_deserialization_unresolved"},
		{"reader", "reader.fromXML(new java.io.StringReader(entrée))", "java_deserialization_unresolved"},
		{"unbound", "reader.fromXML(unknown)", "java_deserialization_unresolved"},
		{"expression", "reader.fromXML(entrée + note)", "java_deserialization_unresolved"},
		{"explicit type", "reader.<String>fromXML(entrée)", "java_deserialization_unresolved"},
		{"long call", "reader.fromXML(" + strings.Repeat(" ", maxExcerptBytes) + "entrée)", "work_limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := decoderPrefix + "final java.io.InputStream stream; final sample.docs.Parser document; " + decoderHandler + " { " + tc.call + "; } }"
			r := httpReport(t, src)
			r.Gaps = withoutCallUnread(r.Gaps)
			if len(r.Uses) != 0 || tc.gap == "" && len(r.Gaps) != 0 {
				t.Fatal(r.Uses, r.Gaps)
			}
			if tc.gap != "" && (len(r.Gaps) != 1 || r.Gaps[0].Kind != tc.gap || r.Gaps[0].At != registrationSpan(t, src, tc.call)) {
				t.Fatal(r.Gaps)
			}
		})
	}
}

func TestJavaDeserializationFixedHelper(t *testing.T) {
	const helper = decoderHelper + " { " + decoderSink + "; }"
	const fixed = `accept(entrée, "fixed")`
	const dynamic = `accept("fixed", note)`
	for _, calls := range []string{fixed + "; " + dynamic, dynamic + "; " + fixed} {
		src := decoderPrefix + helper + decoderHandler + " { " + calls + "; } }"
		r := httpReport(t, src)
		if len(r.Uses) != 1 || len(r.Gaps) != 0 {
			t.Fatal(r.Uses, r.Gaps)
		}
		checkDecoderData(t, src, r.InvocationContexts[0], r.Uses[0], `@RequestHeader("H") String note`, dynamic)
	}
}

func TestJavaDeserializationPrior(t *testing.T) {
	const handler = `@GetMapping("/one") public void route(@RequestParam("q") String entrée, @RequestParam("q") String copy, @RequestHeader("Q") String token, @RequestHeader("q") String alias)`
	const helper = "private void deliver(String value) { reader.fromXML(value); }"
	large := "check(/*文*/" + strings.Repeat(" ", maxExcerptBytes) + "entrée)"
	for _, tc := range []struct {
		name, prior, target, source, expected string
	}{
		{"query alias", "check(entrée)", "reader.fromXML(copy)", "copy", "check(entrée)"},
		{"header alias", "check(token)", "reader.fromXML(alias)", "alias", "check(token)"},
		{"different container", "check(token)", "reader.fromXML(entrée)", "entrée", ""},
		{"earlier data", "reader.fromXML(entrée)", "reader.fromXML(copy)", "copy", "reader.fromXML(entrée)"},
		{"read followed by check", "Files.readString(Path.of(entrée)); check(copy)", "deliver(copy)", "copy", "Files.readString(Path.of(entrée))"},
		{"callee", "check(entrée)", "deliver(copy)", "copy", "check(entrée)"},
		{"read", "Files.readString(Path.of(entrée))", "deliver(copy)", "copy", "Files.readString(Path.of(entrée))"},
		{"earlier sibling", "accept(token, entrée)", "deliver(alias)", "alias", "accept(token, entrée)"},
		{"oversized", large, "reader.fromXML(copy)", "copy", large},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := pathImports + decoderPrefix + helper + decoderHelper + " { reader.fromXML(second); } " + handler + " { " + tc.prior + "; " + tc.target + "; } }"
			r := httpReport(t, src)
			if len(r.Uses) == 0 || len(withoutCallUnread(r.Gaps)) != 0 {
				t.Fatal(r.Uses, r.Gaps)
			}
			u := r.Uses[len(r.Uses)-1]
			if u.Deserialization == nil || len(u.Dependencies) != 1 || !strings.HasSuffix(u.Dependencies[0].Source.Text, " "+tc.source) {
				t.Fatal(u)
			}
			path := u.Deserialization.Paths[0]
			if tc.expected == "" {
				if path.Protection != "raw" || len(u.Gaps) != 1 || u.Gaps[0].Kind != "java_deserialization_type_policy" {
					t.Fatal(path, u.Gaps)
				}
				return
			}
			if path.Protection != "unknown" || len(u.Gaps) < 2 || u.Gaps[0].Kind != "java_deserialization_type_policy" || u.Gaps[1].Kind != "java_deserialization_prior_call" || u.Gaps[1].At != registrationSpan(t, src, tc.expected) || path.Reason != u.Gaps[1].Detail {
				t.Fatal(path, u.Gaps)
			}
			c := u.Completeness
			if !slices.Equal(u.Gaps, c.Blockers) || !slices.Equal(u.Gaps, c.Coverage) {
				t.Fatal(c)
			}
			witnesses := []string{tc.expected}
			if len(tc.expected) > maxExcerptBytes {
				if len(u.Gaps) != 3 || u.Gaps[2].Kind != "work_limit" || u.Gaps[2].At != u.Gaps[1].At {
					t.Fatal(u.Gaps)
				}
				witnesses = []string{"entrée", "check"}
			}
			for _, text := range witnesses {
				if !slices.ContainsFunc(c.Evidence["control_flow"], func(e analysis.Evidence) bool {
					return e.Text == text && e.Span == registrationSpanIn(t, src, tc.expected, text) && e.SHA256 == u.Sink.SHA256 && slices.Contains(u.Context, e)
				}) {
					t.Fatal(c.Evidence["control_flow"])
				}
			}
		})
	}
}

func TestJavaDeserializationCallers(t *testing.T) {
	const helper = "private void deliver(String data) { reader.fromXML(data); }"
	const first = `@GetMapping("/a") public void a(@RequestParam("one") String a) { deliver(a); }`
	const second = `@GetMapping("/b") public void b(@RequestHeader("two") String b) { deliver(b); }`
	for _, callers := range []string{first + second, second + first} {
		src := decoderPrefix + helper + callers + "}"
		r := httpReport(t, src)
		if len(r.Uses) != 2 || len(r.InvocationContexts) != 2 || r.Uses[0].ID == r.Uses[1].ID || r.Uses[0].InvocationContextID == r.Uses[1].InvocationContextID {
			t.Fatal(r.Uses, r.Gaps)
		}
		for _, u := range r.Uses {
			i := slices.IndexFunc(r.InvocationContexts, func(ctx analysis.InvocationContext) bool {
				return ctx.ID == u.InvocationContextID && ctx.EntryID == u.EntryID
			})
			if i < 0 || u.Deserialization == nil || len(u.Dependencies) != 1 || len(u.Context) != 5 {
				t.Fatal(u)
			}
			input := r.InvocationContexts[i].Inputs[0]
			dep := u.Dependencies[0]
			if dep.Source != input.Origin.Evidence[0] || u.Context[3].Text != "deliver("+input.Parameter+")" || dep.Transfers[0].Span != registrationSpanIn(t, src, u.Context[3].Text, input.Parameter) || dep.Transfers[2].Text != "data" {
				t.Fatal(u)
			}
		}
	}
}

func TestJavaDeserializationRepeatedHelper(t *testing.T) {
	const helper = "private Object deliver(String data) { return reader.fromXML(data); }"
	const caller = "deliver(entrée)"
	src := decoderPrefix + helper + decoderHandler + " { " + caller + "; " + caller + "; } }"
	r := httpReport(t, src)
	if len(r.Uses) != 2 || r.Uses[0].ID == r.Uses[1].ID || r.Uses[0].Sink != r.Uses[1].Sink {
		t.Fatal(r.Uses, r.Gaps)
	}
	first, second := r.Uses[0], r.Uses[1]
	if first.Deserialization.Paths[0].Protection != "raw" || second.Deserialization.Paths[0].Protection != "unknown" || len(second.Gaps) != 2 || second.Gaps[1].At != first.Context[3].Span {
		t.Fatal(first, second)
	}
	for i, u := range r.Uses {
		start := strings.Index(src, caller) + i*(len(caller)+2)
		if u.Context[3].Span.StartByte != start || u.Dependencies[0].Transfers[0].Span.StartByte != start+len("deliver(") {
			t.Fatal(u)
		}
	}
}

func TestJavaDeserializationEvidenceLimit(t *testing.T) {
	pad := "/*" + strings.Repeat("文", maxExcerptBytes) + "*/"
	const helper = "private void deliver(String data) { reader.fromXML(data); }"
	for _, tc := range []struct{ name, handler, body, helper, gap string }{
		{"actual", decoderHandler, "deliver(" + pad + "entrée)", helper, "work_limit"},
		{"formal", decoderHandler, "deliver(entrée)", strings.Replace(helper, "String data", pad+"String data", 1), "work_limit"},
		{"handler", strings.Replace(decoderHandler, "public", pad+"public", 1), "reader.fromXML(entrée)", "", "work_limit"},
		{"hidden", decoderHandler, "deliver(entrée)", "private void deliver(String reader) { reader.fromXML(reader); }", "java_deserialization_unresolved"},
		{"static", decoderHandler, "deliver(entrée)", "private static void deliver(String data) { reader.fromXML(data); }", "java_deserialization_unresolved"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httpReport(t, decoderPrefix+tc.handler+" { "+tc.body+"; } "+tc.helper+" }")
			if len(r.Uses) != 0 || len(r.Gaps) != 1 || r.Gaps[0].Kind != tc.gap {
				t.Fatal(r.Uses, r.Gaps)
			}
		})
	}
}

func BenchmarkJavaDeserializationRepeated(b *testing.B) {
	for _, n := range []int{1, 32, 128} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			prefix := strings.NewReplacer(javaCodeImport, "import com.thoughtworks.xstream.XStream;", javaCodeField, decoderField, javaCodeHelper, "private void relay(String data)", javaCodeSink, "this.reader.fromXML(data)").Replace(javaCodePrefix)
			raw := []byte(prefix + strings.Repeat("relay(clé);\n", n) + "} }")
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

func TestJavaDeserializationBudget(t *testing.T) {
	const body = `
 build(note);
 deliver(résumé);
 relay(résumé);
 Files.readString(Path.of(résumé));
 reader.fromXML(résumé);
 desk.send("SELECT * FROM labels WHERE name = " + note);
 deliver(note);
 java.lang.Runtime.getRuntime().exec(new String[]{"fixed", note});
 }
 private final com.thoughtworks.xstream.XStream reader;
 private final com.github.jknack.handlebars.Handlebars compiler;
 private final javax.script.ScriptEngine script;
 private void build(String source) { compiler.compileInline(source); }
 private void relay(String text) { script.eval(text); }
 private void deliver(String data) { reader.fromXML(data); }
 @GetMapping("/jump") public void jump(@RequestParam("item") String item, jakarta.servlet.http.HttpServletResponse out) {
 relay(item);
 out.sendRedirect(item);
 deliver(item);
 build(item);
 }
 @GetMapping("/later") public void later(@RequestParam("token") String key) {
 reader.fromXML(key);
 LOG.info(key);
 `

	const decoder, template, script = "deserialization_candidate", "template_injection_candidate", "code_execution_candidate"
	want := []string{"log_sink_candidate", template, decoder, script, "path_traversal_candidate", decoder,
		"sql_query_candidate", decoder, "command_execution_candidate", script, "open_redirect_candidate",
		decoder, template, decoder, "log_sink_candidate"}
	full, left := sqlOrderSource(t, body, maxExpansion)
	var kinds []string
	ids := make(map[string]bool)
	for _, u := range full.Uses {
		kinds = append(kinds, u.Kind)
		if u.ID == "" || ids[u.ID] {
			t.Fatalf("missing or repeated identity for %s", u.Sink.Text)
		}
		ids[u.ID] = true
	}
	if !slices.Equal(kinds, want) || len(full.Gaps) != 0 {
		t.Fatalf("uses %v, gaps %v", kinds, full.Gaps)
	}
	cost := maxExpansion - left
	if cost <= 0 || cost > 500 {
		t.Fatalf("unexpected work %d", cost)
	}
	// Keep the same call shapes and byte offsets. Only the snapshot digest
	// changes, so compare older bindings by location across the two sources.
	control := strings.ReplaceAll(body, "fromXML", "readDoc")
	for budget := 0; budget <= cost; budget++ {
		got, remaining := sqlOrderSource(t, body, budget)
		before, prior := sqlOrderSource(t, control, budget)
		if remaining != prior || !reflect.DeepEqual(got.Gaps, before.Gaps) {
			t.Fatalf("budget %d changed work or gaps: %d %v vs %d %v", budget, remaining, got.Gaps, prior, before.Gaps)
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
			if u.Kind == decoder {
				continue
			}
			if earlier >= len(before.Uses) {
				t.Fatalf("budget %d added %s", budget, u.Sink.Text)
			}
			old := before.Uses[earlier]
			if u.Kind != old.Kind || u.Sink.Span != old.Sink.Span || u.Sink.Text != old.Sink.Text ||
				len(u.Dependencies) != 1 || len(old.Dependencies) != 1 ||
				!reflect.DeepEqual(u.Code, old.Code) || !reflect.DeepEqual(u.APIModel, old.APIModel) || !slices.Equal(u.Gaps, old.Gaps) {
				t.Fatalf("budget %d changed prior use %d (%s)", budget, earlier, u.Sink.Text)
			}
			dep, original := u.Dependencies[0], old.Dependencies[0]
			if dep.Source.Span != original.Source.Span || dep.Source.Text != original.Source.Text ||
				!slices.EqualFunc(dep.Transfers, original.Transfers, func(a, b analysis.Evidence) bool {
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

func TestJavaDeserializationUnresolved(t *testing.T) {
	const call = "reader.fromXML(entrée)"
	for _, tc := range []struct {
		name, prefix, route string
		unread              int
	}{
		{"non-string input", decoderPrefix, strings.Replace(decoderHandler, "String entrée", "int entrée", 1), 1},
		{"superclass", strings.Replace(decoderPrefix, "class C", "class C extends Base", 1), decoderHandler, 0},
		{"interface", strings.Replace(decoderPrefix, "class C", "class C implements View", 1), decoderHandler, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := tc.prefix + tc.route + "{" + call + "; } }"
			r := httpReport(t, src)
			gaps, unread := splitUnread(r.Gaps)
			if len(r.InvocationContexts) != 1 || len(unread) != tc.unread || len(r.Uses) != 0 || len(gaps) != 1 || gaps[0].Kind != "java_deserialization_unresolved" || gaps[0].At != registrationSpan(t, src, call) {
				t.Fatal(r.InvocationContexts, r.Uses, r.Gaps)
			}
		})
	}
}
