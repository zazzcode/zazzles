package langjava

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// markedCalls lists what reaches each argument beside the fixed statement of a
// port.mark call, as "argument<-parameters", in report order.
func markedCalls(t *testing.T, r *analysis.AnalysisReport) (calls []string) {
	t.Helper()
	for _, u := range r.Uses {
		if u.Kind != "sql_query_candidate" || !strings.HasPrefix(u.Sink.Text, "port.mark(") {
			t.Fatalf("unexpected record %s %s", u.Kind, u.Sink.Text)
		}
		var args []string
		for _, arg := range u.Completeness.Evidence["bound_parameters"] {
			var from []string
			for _, d := range u.Dependencies {
				last := d.Transfers[len(d.Transfers)-1]
				if d.SinkSlot != parse.SQLTextParametersSlot || !parse.SQLTextCovered(u.Context, last.Span) {
					t.Fatalf("wrong dependency %+v", d)
				}
				if last.Span.StartByte >= arg.Span.StartByte && last.Span.EndByte <= arg.Span.EndByte {
					from = append(from, d.Source.Text[strings.LastIndexByte(d.Source.Text, ' ')+1:])
				}
			}
			args = append(args, arg.Text+"<-"+strings.Join(from, "+"))
		}
		calls = append(calls, strings.Join(args, ", "))
	}
	return calls
}

func gapsAt(src string, gaps []analysis.Gap) (out []string) {
	rest, _ := splitUnread(gaps)
	for _, g := range rest {
		out = append(out, g.Kind+" "+src[g.At.StartByte:g.At.EndByte])
	}
	return out
}

func TestJavaValueWalk(t *testing.T) {
	const call, statement, method = "java_call_unread ", "java_statement_unread ", "java_method_overridable "
	for _, tc := range []struct {
		name, body  string // $(x) stands for the marked call with the argument x.
		calls, gaps []string
	}{
		{name: "declaration", body: `String q = a; $(q);`, calls: []string{"q<-a"}},
		{name: "reassignment", body: `String q = a; q = b; $(q);`, calls: []string{"q<-b"}},
		{name: "assignment as an expression", body: `String q; $(q = a); $(q);`, calls: []string{"q = a<-a", "q<-a"}},
		{name: "compound assignment", body: `String q = a; q += b; $(q);`, calls: []string{"q<-a+b"}},
		{name: "concatenation", body: `$("x" + a + 1 + b, a);`, calls: []string{`"x" + a + 1 + b<-a+b, a<-a`}},
		{name: "cast", body: `Object o = a; $((String) o);`, calls: []string{"(String) o<-a"}},
		{name: "conditional expression", body: `$(a.isEmpty() ? b : "x");`, calls: []string{`a.isEmpty() ? b : "x"<-b`}},
		{name: "comparison", body: `boolean q = a == b; $(q);`},
		{name: "array", body: `String[] q = {a, "x"}; $(q); $(new String[]{b});`, calls: []string{"q<-a", "new String[]{b}<-b"}},
		{name: "literal after an input", body: `String q = a; q = "x"; $(q);`},
		{name: "parameter set to a literal", body: `a = "x"; $(a, b);`, calls: []string{"a<-, b<-b"}},
		{name: "field", body: `held = a; this.held = a; $(held, this.held);`},
		{name: "field after a local of its name", body: `{ String held = a; $(held); } $(held);`, calls: []string{"held<-a"}},

		{name: "if without else", body: `String q = a; if (a == b) { q = "x"; } $(q);`, calls: []string{"q<-a"}},
		{name: "literal in one branch", body: `String q; if (a == b) q = "x"; else q = a; $(q);`, calls: []string{"q<-a"}},
		{name: "literal in both branches", body: `String q = a; if (a == b) q = "x"; else q = "y"; $(q);`},
		{name: "input in both branches", body: `String q; if (a == b) { q = b; } else { q = a; } $(q);`, calls: []string{"q<-b+a"}},
		{name: "early return", body: `String q = "x"; if (a == b) { q = a; return; } $(q, b);`, calls: []string{"q<-, b<-b"}},
		{name: "return on every path", body: `if (a == b) { return; } else { throw new Error(); } $(a);`},
		{name: "try with resources", body: `try (Port c = port.open(a); Port d = c) { $(c, b); } $(b);`,
			calls: []string{"c<-a, b<-b", "b<-b"}, gaps: []string{call + "port.open(a)"}},
		{name: "catch", body: `String q = "x"; try { q = a; q = "y"; } catch (Exception e) { $(q); } $(q, b);`,
			calls: []string{"q<-a", "q<-a, b<-b"}},
		{name: "finally", body: `String q = a; try { q = "x"; return; } finally { $(q); } $(b);`, calls: []string{"q<-a"}},
		{name: "after finally", body: `String q = a; try { q = "x"; } finally { $(b); } $(q);`, calls: []string{"b<-b"}},
		{name: "for", body: `String q = "x"; for (int i = 0; i < 3; i++) { q += a; } $(q);`, calls: []string{"q<-a"}},
		{name: "enhanced for", body: `String[] all = {a, b}; for (String q : all) { $(q); }`, calls: []string{"q<-a+b"}},
		{name: "while", body: `String q = a; while (q == b) { q = "x"; } $(q);`, calls: []string{"q<-a"}},
		{name: "break", body: `String q = "x"; while (true) { if (a == b) { q = a; break; } $(q, b); } $(q);`, calls: []string{"q<-, b<-b", "q<-a"}},
		{name: "continue", body: `String q = "x"; for (;;) { if (a == b) { q = a; continue; } $(q, b); } $(q);`, calls: []string{"q<-, b<-b", "q<-a"}},
		{name: "switch", body: `String q = "x"; switch (a) { case "1": q = a; break; case "2": $(q, b); default: q = b; } $(q);`,
			calls: []string{"q<-, b<-b", "q<-b+a"}},
		{name: "fall through", body: `String q = "x"; switch (a) { case "1": q = a; case "2": $(q); }`, calls: []string{"q<-a"}},
		{name: "switch value", body: `String q = switch (a) { case "1" -> b; case "2" -> { yield a; } default -> "x"; }; $(q);`, calls: []string{"q<-b+a"}},

		{name: "unknown call", body: `String q = a.trim(); $(q);`, calls: []string{"q<-a"}, gaps: []string{call + "a.trim()"}},
		{name: "unknown static call", body: `$(URLDecoder.decode(a, "UTF-8"));`, calls: []string{`URLDecoder.decode(a, "UTF-8")<-a`}, gaps: []string{call + `URLDecoder.decode(a, "UTF-8")`}},
		{name: "unknown creation", body: `Object q = new Text(a); $(q);`, calls: []string{"q<-a"}, gaps: []string{call + "new Text(a)"}},
		{name: "call without an input", body: `$(port.name(), a);`, calls: []string{"port.name()<-, a<-a"}},
		{name: "result not used", body: `port.check(a); $(b);`, calls: []string{"b<-b"}},
		{name: "call in a lambda", body: `port.later(() -> { $(a); return; }); $(b);`, calls: []string{"a<-a", "b<-b"}},
		{name: "statement that is not read", body: `synchronized (port) { a = b; } $(a);`, calls: []string{"a<-b"}, gaps: []string{statement + "synchronized (port) { a = b; }"}},
		{name: "labeled break", body: `String q = "x"; out: { if (a == b) { q = a; break out; } } $(q);`, calls: []string{"q<-a"},
			gaps: []string{statement + `out: { if (a == b) { q = a; break out; } }`}},

		{name: "private method", body: `use(a, "x"); } private void use(String x, String y) { $(x); $(y);`, calls: []string{"x<-a"}},
		{name: "protected method", body: `this.use(a); } protected void use(String x) { $(x);`, calls: []string{"x<-a"}, gaps: []string{method + "this.use(a)"}},
		{name: "public method", body: `use(a); } public void use(String x) { $(x);`, calls: []string{"x<-a"}, gaps: []string{method + "use(a)"}},
		{name: "returned parameter", body: `$(same(a, b)); } private String same(String x, String y) { if (x == y) return "x"; return x;`, calls: []string{"same(a, b)<-a"}},
		{name: "two of one name", body: `$(use(a)); } private String use(String x) { return x; } private String use(int x) { return "";`, calls: []string{"use(a)<-a"}, gaps: []string{call + "use(a)"}},
		{name: "recursion", body: `again(a); } private void again(String x) { $(x); again(x);`, calls: []string{"x<-a", "x<-a", "x<-a"}, gaps: []string{call + "again(x)"}},
		{name: "depth four", body: `one(a); } private void one(String x) { two(x); } private void two(String x) { three(x); } private void three(String x) { $(x); four(x); } private void four(String x) { $(x);`,
			calls: []string{"x<-a"}, gaps: []string{call + "four(x)"}},
		{name: "two callers", body: `use(a); } private void use(String x) { $(x); } @GetMapping("/other") public void other(@RequestParam("c") String c) { use(c);`,
			calls: []string{"x<-a", "x<-c"}},
		{name: "one name in two methods", body: `String q = "x"; use(a); $(q, b); } private void use(String b) { String q = b; $(q);`, calls: []string{"q<-a", "q<-, b<-b"}},
		{name: "unread parameter", body: `$(form); $(form.name(), a);`, calls: []string{"form.name()<-, a<-a"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.ReplaceAll(tc.body, "$(", `port.mark("SELECT * FROM t WHERE x = ?", `)
			src := httpImports + `@RestController class C extends Base implements Shown { private String held;
 @GetMapping("/a") public void show(@RequestParam("a") String a, @RequestParam("b") String b, Form form) { ` + body + ` } }`
			r := loggingReport(t, src)
			if calls := markedCalls(t, r); !slices.Equal(calls, tc.calls) {
				t.Errorf("calls %q, want %q", calls, tc.calls)
			}
			if gaps := gapsAt(src, r.Gaps); !slices.Equal(gaps, tc.gaps) {
				t.Errorf("gaps %q, want %q", gaps, tc.gaps)
			}
		})
	}
}

// Doubling and branching must not multiply the work or the evidence.
func TestJavaValueWalkBounds(t *testing.T) {
	report := func(body string) *analysis.AnalysisReport {
		return loggingReport(t, httpImports+`@RestController class C {
 @GetMapping("/a") public void show(@RequestParam("a") String a, @RequestParam("b") String b) { `+body+` } }`)
	}
	const mark = `port.mark("SELECT * FROM t WHERE x = ?", q);`
	r := report(`String q = a;` + strings.Repeat(` if (a == b) { q += q + b; }`, 200) + mark)
	if calls := markedCalls(t, r); !slices.Equal(calls, []string{"q<-a+b"}) || len(r.Gaps) != 1 || r.Gaps[0].Kind != "work_limit" {
		t.Fatal(calls, r.Gaps)
	}
	r = report(`String q = a;` + strings.Repeat(` q = q;`, maxValueSteps) + mark)
	if len(r.Gaps) != 1 || r.Gaps[0].Kind != "work_limit" || len(r.Uses) != 1 || len(r.Uses[0].Dependencies[0].Transfers) != maxValueSteps+1 ||
		!slices.Contains(r.Uses[0].Completeness.Judged, r.Gaps[0]) {
		t.Fatal(len(r.Uses), r.Gaps)
	}
	r = report(`String q = ""` + strings.Repeat(` + a`, maxValueInputs+1) + `;` + mark)
	if len(r.Gaps) != 1 || r.Gaps[0].Kind != "work_limit" || !slices.Equal(markedCalls(t, r), []string{"q<-a"}) {
		t.Fatal(len(r.Uses), r.Gaps)
	}
	// Each level calls the next one many times. Only the file limit ends it.
	fan := strings.Repeat("%(x);", 120)
	level := func(name, next string) string {
		return "} private void " + name + "(String x) { " + strings.ReplaceAll(fan, "%", next)
	}
	r = report("one(a);" + level("one", "two") + level("two", "three") + "} private void three(String x) { " + strings.Repeat("port.check(x);", 40))
	if len(r.Gaps) != 1 || r.Gaps[0].Kind != "work_limit" || r.Gaps[0].At != r.Files[0].Span {
		t.Fatal(r.Gaps)
	}
}
