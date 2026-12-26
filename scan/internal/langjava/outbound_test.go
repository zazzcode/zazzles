package langjava

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

const outboundImport = "import org.springframework.web.client.RestOperations;"
const outboundField = "private final RestOperations client;"
const outboundHandler = `@GetMapping("/one") public void route(@RequestParam("token") String note)`
const outboundPrefix = httpImports + outboundImport + "\n@RestController class C { // café\n" + outboundField + "\n"
const outboundLiteral = `"https://fixed.invalid/文"`

func checkOutboundSpan(t *testing.T, src, owner, text, kind string, got analysis.Evidence) {
	t.Helper()
	if got.Kind != kind || got.Text != text || got.Span != registrationSpanIn(t, src, owner, text) || got.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(src))) {
		t.Fatalf("expected %s %q in %q, got %+v", kind, text, owner, got)
	}
}

func TestJavaOutboundArguments(t *testing.T) {
	for _, tc := range []struct {
		typ, receiver, method string
		literals              []string
	}{
		{"org.springframework.web.client.RestOperations", "client", "headForHeaders", []string{outboundLiteral}},
		{"org.springframework.web.client.RestOperations", "renamed", "inspect", []string{outboundLiteral}},
		{"other.net.Transport", "wire", "send", []string{`"HEAD"`, outboundLiteral}},
		{"other.net.Transport", "wire", "send", []string{outboundLiteral, `"HEAD"`}},
		{"invented.Builder", "plan", "prepare", []string{outboundLiteral}},
	} {
		for _, through := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%s/%t/%s", tc.typ, tc.method, through, tc.literals[0]), func(t *testing.T) {
				parser, err := parse.OpenParser(java.Language())
				if err != nil {
					t.Fatal(err)
				}
				defer parser.Close()
				imported := "import " + tc.typ + ";"
				field := "final " + tc.typ[strings.LastIndexByte(tc.typ, '.')+1:] + " " + tc.receiver + ";"
				operands := slices.Clone(tc.literals)
				var helper, via string
				if through {
					var formals []string
					for i := range operands {
						operands[i] = fmt.Sprintf("value%d", i)
						formals = append(formals, "String "+operands[i])
					}
					via = "relay(" + strings.Join(tc.literals, ", ") + ")"
					helper = "private void relay(" + strings.Join(formals, ", ") + ") {"
				}
				receiver := "this." + tc.receiver + "." + tc.method
				callText := receiver + "(/* 文 */ " + strings.Join(operands, ", ") + ")"
				body := callText + ";"
				if through {
					body = via + ";} " + helper + body
				}
				src := imported + " class C { // café\n" + field + " void route(){" + body + "} }"
				s := source{raw: []byte(src), imports: map[string]importBinding{}, remaining: maxExpansion, file: analysis.Evidence{Span: analysis.Span{File: "C.java"}, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(src)))}}
				tree := parser.Parse(s.raw, nil)
				defer tree.Close()
				for _, node := range codeChildren(tree.RootNode()) {
					s.declare(node)
				}
				c := &class{src: &s, node: tree.RootNode().NamedChild(1)}
				methods := codeChildren(c.node.ChildByFieldName("body"))
				m := &method{class: c, node: methods[1]}
				f := invocation{handler: m, members: indexFields(c), ctx: &analysis.InvocationContext{ID: "owner"}}
				call := m.node.ChildByFieldName("body").NamedChild(0).NamedChild(0)
				if through {
					f.via = call
					actuals, ok := s.arguments(call, nil)
					if !ok {
						t.Fatal("missing actuals")
					}
					m = &method{class: c, node: methods[2]}
					f.values = m.bind(actuals)
					call = m.node.ChildByFieldName("body").NamedChild(0).NamedChild(0)
				}
				args, ok := s.arguments(call, f.values)
				got, found := f.fieldCall(m, call, args)
				if !ok || !found || got.invocationID != "owner" || got.typ != tc.typ || len(got.args) != len(operands) || len(got.binding) != 3 {
					t.Fatal(got)
				}
				checkOutboundSpan(t, src, src, callText, "field_call", got.call)
				checkOutboundSpan(t, src, callText, receiver, "sink_binding", got.binding[0])
				checkOutboundSpan(t, src, src, field, "java_field", got.binding[1])
				checkOutboundSpan(t, src, src, imported, "java_import", got.binding[2])
				for i, arg := range got.args {
					checkOutboundSpan(t, src, callText, operands[i], "argument", arg.expression)
					owner := callText
					if through {
						owner = via
						checkOutboundSpan(t, src, via, tc.literals[i], "argument", arg.actual)
						checkOutboundSpan(t, src, helper, "String "+operands[i], "parameter", arg.formal)
					}
					checkOutboundSpan(t, src, owner, tc.literals[i], "string_literal", arg.origin)
				}
			})
		}
	}
}

func TestJavaOutboundDestination(t *testing.T) {
	const method = "this.client.headForHeaders"
	const helper = "private void relay(String target)"
	const sink = method + "(/* 文 */ target)"
	for _, order := range [][]string{{"first", "second"}, {"second", "first"}} {
		for _, lit := range [][]string{{outboundLiteral, `"https://other.invalid/"`}, {`"https://other.invalid/"`, outboundLiteral}} {
			src := outboundPrefix + loggingField + "\n" + helper + " { " + sink + "; }\n"
			var handlers, calls []string
			for i, name := range order {
				handler := strings.ReplaceAll(strings.ReplaceAll(outboundHandler, "route", name), "/one", "/"+name)
				handlers = append(handlers, handler)
				calls = append(calls, "relay("+lit[i]+")")
				src += handler + " { LOG.info(note); " + calls[i] + "; }\n"
			}
			src += "}"
			r := httpReport(t, src)
			if len(r.Uses) != 4 || len(r.InvocationContexts) != 2 || len(r.Gaps) != 0 {
				t.Fatal(r.Uses, r.Gaps)
			}
			for i := range handlers {
				u := r.Uses[2*i+1]
				index := slices.IndexFunc(r.InvocationContexts, func(ctx analysis.InvocationContext) bool { return ctx.ID == u.InvocationContextID })
				if index < 0 {
					t.Fatal(u.InvocationContextID)
				}
				ctx := r.InvocationContexts[index]
				if u.Kind != "outbound_http_candidate" || u.EntryID != ctx.EntryID || u.InvocationContextID != ctx.ID || u.APIModel == nil || u.APIModel.ID != "java-spring-head-observation-v1" || u.Assessment.Status != "not_run" || len(u.Dependencies) != 0 || len(u.Gaps) != 0 || len(u.Context) != 7 || r.Uses[2*i].Kind != "log_sink_candidate" {
					t.Fatal(u)
				}
				f := u.Outbound
				if f == nil || f.Operation != "RestOperations.headForHeaders" || f.ContractID != u.APIModel.ID || f.DestinationOrigin != "constant" || len(f.Paths) != 0 || f.Transport != "" || f.Operand != "" || f.Provenance == nil {
					t.Fatal(f)
				}
				p := f.Provenance
				if !slices.Equal(p.Binding, u.Context[:5]) || len(p.Origins) != 1 || p.Origins[0].Origin != "constant" || len(p.Gaps) != 0 {
					t.Fatal(p)
				}
				checkOutboundSpan(t, src, src, sink, u.Kind, u.Sink)
				checkOutboundSpan(t, src, sink, method, "sink_binding", u.Context[0])
				checkOutboundSpan(t, src, src, outboundField, "java_field", u.Context[1])
				checkOutboundSpan(t, src, src, outboundImport, "java_import", u.Context[2])
				checkOutboundSpan(t, src, src, calls[i], "helper_call", u.Context[3])
				checkOutboundSpan(t, src, src, helper, "helper_signature", u.Context[4])
				checkOutboundSpan(t, src, src, handlers[i], "invoked_callable", u.Context[6])
				checkOutboundSpan(t, src, sink, "target", "destination_operand", p.Operand)
				checkOutboundSpan(t, src, calls[i], lit[i], "destination_literal", p.Origins[0].Source)
				transfers := p.Origins[0].Transfers
				if len(transfers) != 2 {
					t.Fatal(transfers)
				}
				checkOutboundSpan(t, src, calls[i], lit[i], "argument", transfers[0])
				checkOutboundSpan(t, src, helper, "String target", "parameter", transfers[1])
				if transfers[1] != u.Context[5] {
					t.Fatal("wrong formal in helper binding")
				}
			}
		}
	}
	for _, field := range []string{outboundField, "final org.springframework.web.client.RestOperations client;"} {
		call := method + "(" + outboundLiteral + ")"
		src := strings.Replace(outboundPrefix, outboundField, field, 1) + outboundHandler + " { " + call + "; } }"
		r := httpReport(t, src)
		if len(r.Uses) != 1 || len(r.Gaps) != 0 {
			t.Fatal(r)
		}
		p := r.Uses[0].Outbound.Provenance
		checkOutboundSpan(t, src, call, outboundLiteral, "destination_operand", p.Operand)
		checkOutboundSpan(t, src, call, outboundLiteral, "destination_literal", p.Origins[0].Source)
		if len(p.Origins[0].Transfers) != 0 || len(p.Binding) != 2+strings.Count(field, "final RestOperations") {
			t.Fatal(p.Binding)
		}
	}
}

func TestJavaOutboundUnresolved(t *testing.T) {
	for _, tc := range []struct {
		field, call, extra string
		gap                bool
	}{
		{outboundField, `client.headForHeaders(note)`, "", true},
		{outboundField, `client.headForHeaders("a"+"b")`, "", true},
		{outboundField, `client.headForHeaders("a\tb")`, "", true},
		{outboundField, `client.headForHeaders("a/{id}")`, "", true},
		{outboundField, `client.headForHeaders("a", "b")`, "", true},
		{outboundField, `client.headForHeaders(new URI("a"))`, "", true},
		{outboundField, "client.headForHeaders(\"\"\"\nabc\n\"\"\")", "", true},
		{outboundField, `client.headForHeaders(target)`, "", true},
		{outboundField, `client.headForHeaders("a")`, "class RestOperations {}", true},
		{"static final RestOperations client;", `client.headForHeaders("a")`, "", true},
		{"final invented.Builder client;", `client.headForHeaders("a")`, "", true},
		{"final invented.Builder client;", `client.prepare("a")`, "", false},
		{outboundField, `client.inspect("a")`, "", false},
		{outboundField, `headForHeaders("a")`, "private void headForHeaders(String a) {}", false},
	} {
		src := strings.Replace(outboundPrefix, outboundField, tc.field, 1) + tc.extra + outboundHandler + " { " + tc.call + "; } }"
		r := httpReport(t, src)
		if len(r.Uses) != 0 || (len(r.Gaps) > 0) != tc.gap || tc.gap && (len(r.Gaps) != 1 || r.Gaps[0].Kind != "java_outbound_unresolved" || r.Gaps[0].At != registrationSpan(t, src, tc.call)) {
			t.Errorf("%s %s: %v %v", tc.field, tc.call, r.Uses, r.Gaps)
		}
	}
}

func TestJavaOutboundHelperIsolation(t *testing.T) {
	const helper = "private void relay(String target) { client.headForHeaders(target); }"
	for _, calls := range []string{
		"relay(note); relay(" + outboundLiteral + ");",
		"relay(" + outboundLiteral + "); relay(note);",
	} {
		src := outboundPrefix + helper + outboundHandler + " { " + calls + " } }"
		r := httpReport(t, src)
		if len(r.Uses) != 1 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "java_outbound_unresolved" || r.Gaps[0].At != registrationSpan(t, src, "client.headForHeaders(target)") {
			t.Fatal(r.Uses, r.Gaps)
		}
		u := r.Uses[0]
		checkOutboundSpan(t, src, calls, outboundLiteral, "destination_literal", u.Outbound.Provenance.Origins[0].Source)
	}
}

func TestJavaOutboundBindingLimits(t *testing.T) {
	const call = `client.headForHeaders("a")`
	static := outboundPrefix + "private static void relay(String target) { " + call + "; }" + outboundHandler + " { relay(note); } }"
	r := httpReport(t, static)
	if len(r.Uses) != 0 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "java_outbound_unresolved" || r.Gaps[0].At != registrationSpan(t, static, call) {
		t.Fatal(r.Uses, r.Gaps)
	}
	for _, tc := range []struct{ from, to string }{
		{"class C {", "class C extends Base {"},
		{outboundImport, outboundImport + " import other.RestOperations;"},
		{outboundImport, outboundImport + " import other.*;"},
		{"String note", "String client"},
		{outboundField, "private RestOperations client;"},
		{outboundField, outboundField + outboundField},
	} {
		src := strings.Replace(outboundPrefix+outboundHandler+" { "+call+"; } }", tc.from, tc.to, 1)
		r := httpReport(t, src)
		if len(r.Uses) != 0 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "java_outbound_unresolved" || r.Gaps[0].At != registrationSpan(t, src, call) {
			t.Errorf("%q: %v %v", tc.to, r.Uses, r.Gaps)
		}
	}
}

func BenchmarkJavaOutbound(b *testing.B) {
	for _, shape := range []struct{ name, helper, call string }{
		{"direct", "", "client.headForHeaders(" + outboundLiteral + ");"},
		{"helper", "private void relay(String target) { client.headForHeaders(target); }", "relay(" + outboundLiteral + ");"},
	} {
		for _, n := range []int{1, 32, 128} {
			b.Run(fmt.Sprintf("%s/%d", shape.name, n), func(b *testing.B) {
				raw := []byte(outboundPrefix + shape.helper + outboundHandler + " { " + strings.Repeat(shape.call, n) + "} }")
				parser, err := parse.OpenParser(java.Language())
				if err != nil {
					b.Fatal(err)
				}
				defer parser.Close()
				b.ReportAllocs()
				var out *analysis.AnalysisReport
				var cost int
				for range b.N {
					s := &source{raw: raw, imports: map[string]importBinding{}, remaining: maxExpansion}
					out = &analysis.AnalysisReport{}
					if _, err := s.readCallables(parser, out, "C.java", nil); err != nil {
						b.Fatal(err)
					}
					cost = maxExpansion - s.remaining
				}
				b.StopTimer()
				if len(out.Uses) != n || len(out.Gaps) != 0 {
					b.Fatal(len(out.Uses), out.Gaps)
				}
				data, err := json.Marshal(out)
				if err != nil {
					b.Fatal(err)
				}
				b.ReportMetric(float64(cost), "steps/op")
				b.ReportMetric(float64(len(data)), "reportB/op")
			})
		}
	}
}

// A handler with no inputs can precede real request handlers. Its
// helper visit must wait until the older operations have had their turn.
func TestJavaOutboundBudget(t *testing.T) {
	const body = `
 client.headForHeaders("first");
 decode(résumé);
 Files.readString(Path.of(résumé));
 desk.send("SELECT label FROM labels WHERE name = " + note);
 }
 private final org.springframework.web.client.RestOperations client;
 private final com.thoughtworks.xstream.XStream reader;
 private void fetch(String data) { client.headForHeaders(data); }
 private void decode(String data) { reader.fromXML(data); }
 @GetMapping("/alone") public void alone() { fetch("fixed"); }
 @GetMapping("/redirect") public void jump(@RequestParam("item") String item, jakarta.servlet.http.HttpServletResponse out) {
 out.sendRedirect(item);
 }
 @GetMapping("/last") public void last(@RequestParam("token") String key) {
 decode(key);
 LOG.info(key);
 `
	const kind = "outbound_http_candidate"
	full, left := sqlOrderSource(t, body, maxExpansion)
	kinds := []string{}
	for _, u := range full.Uses {
		kinds = append(kinds, u.Kind)
	}
	want := []string{"log_sink_candidate", kind, "deserialization_candidate", "path_traversal_candidate", "sql_query_candidate", kind, "open_redirect_candidate", "deserialization_candidate", "log_sink_candidate"}
	cost := maxExpansion - left
	if cost <= 0 || cost > 500 || !slices.Equal(kinds, want) || len(full.Gaps) > 0 {
		t.Fatal(cost, kinds, full.Gaps)
	}
	// The old walk skipped the parameterless handler. An unbound name
	// of the same width suppresses its expansion without moving any span.
	control := strings.Replace(body, `fetch("fixed")`, `other("fixed")`, 1)
	control = strings.ReplaceAll(control, "headForHeaders", "renamedRequest")
	_, oldLeft := sqlOrderSource(t, control, maxExpansion)
	if oldLeft <= left {
		t.Fatal("helper expansion was not charged")
	}
	t.Logf("earlier %d nodes, complete %d nodes", maxExpansion-oldLeft, cost)
	for limit := 0; limit <= cost; limit++ {
		got, rest := sqlOrderSource(t, body, limit)
		old, before := sqlOrderSource(t, control, limit)
		if before < 0 && (rest != before || !reflect.DeepEqual(got.Gaps, old.Gaps)) {
			t.Fatalf("changed earlier work at %d", limit)
		}
		if limit < cost && (len(got.Gaps) != 1 || got.Gaps[0].Kind != "work_limit") || limit == cost && (rest != 0 || len(got.Gaps) > 0 || !reflect.DeepEqual(full.Uses, got.Uses)) {
			t.Fatalf("unexpected result at %d", limit)
		}
		pos, idx := 0, 0
		for _, u := range got.Uses {
			offset := slices.IndexFunc(full.Uses[pos:], func(v analysis.CandidateUse) bool { return u.ID == v.ID })
			if offset < 0 || !reflect.DeepEqual(full.Uses[pos+offset], u) {
				t.Fatalf("changed evidence or order at %d", limit)
			}
			pos += offset + 1
			if u.Kind == kind {
				continue
			}
			if idx >= len(old.Uses) {
				t.Fatalf("extra earlier operation at %d", limit)
			}
			v := old.Uses[idx]
			if u.Kind != v.Kind || u.Sink.Span != v.Sink.Span || u.Sink.Text != v.Sink.Text || !slices.Equal(u.Gaps, v.Gaps) || !reflect.DeepEqual(u.APIModel, v.APIModel) {
				t.Fatalf("changed earlier operation at %d", limit)
			}
			idx++
		}
		if idx != len(old.Uses) {
			t.Fatalf("lost operation at %d", limit)
		}
	}
}

func TestJavaOutboundForwardingArity(t *testing.T) {
	const sink = "client.headForHeaders(second)"
	const relay = "private void relay(String first, String second) { " + sink + "; }"
	for _, call := range []string{`relay("one", "two")`, `relay("two", "one")`} {
		src := outboundPrefix + relay + outboundHandler + " { " + call + "; } }"
		r := httpReport(t, src)
		if len(r.Uses) != 0 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "java_outbound_unresolved" || r.Gaps[0].At != registrationSpan(t, src, sink) {
			t.Errorf("%s produced %d uses and %d gaps", call, len(r.Uses), len(r.Gaps))
		}
	}
}

// A parameter or local with the field's name hides the client. Only the
// qualified field is still the declared receiver.
func TestJavaOutboundHiddenReceiver(t *testing.T) {
	const call = `client.headForHeaders("a")`
	for _, tc := range []struct {
		name, helper, body string
		uses               int
	}{
		{"helper parameter", "private void relay(String client) { " + call + "; }", `relay("b");`, 0},
		{"qualified beside helper parameter", "private void relay(String client) { this." + call + "; }", `relay("b");`, 1},
		{"local", "", "RestOperations client = null; " + call + ";", 0},
	} {
		src := outboundPrefix + tc.helper + outboundHandler + " { " + tc.body + " } }"
		r := httpReport(t, src)
		if len(r.Uses) != tc.uses {
			t.Errorf("%s: %d uses, gaps %v", tc.name, len(r.Uses), r.Gaps)
		}
	}
}
