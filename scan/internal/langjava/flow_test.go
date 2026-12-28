package langjava

import (
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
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
	const loop, mark = "java_loop_unresolved ", `port.mark("SELECT * FROM t WHERE x = ?", `
	for _, tc := range []struct {
		name, class string
		body        string // $(x) stands for the marked call with the argument x.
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
		{name: "finally after a change", body: `String q = a; try { q = "x"; } finally { $(q); }`, calls: []string{"q<-a"}},
		{name: "finally after two changes", body: `String q = "x"; try { q = a; q = "y"; } finally { $(q, b); } $(q, b);`, calls: []string{"q<-a, b<-b", "q<-, b<-b"}},
		{name: "assignment in catch before finally", body: `String q = "x"; try { port.go(); } catch (Exception e) { q = a; return; } finally { $(q); }`, calls: []string{"q<-a"}},
		{name: "break before finally", body: `String q = "x"; switch (b) { case "1": try { port.go(); break; } finally { q = a; } default: q = "y"; } $(q);`, calls: []string{"q<-a"}},
		{name: "continue before finally", body: `String q = "x"; for (String s : port.all()) { try { q = a; continue; } finally { q = "y"; } } $(q, b);`, calls: []string{"q<-, b<-b"},
			gaps: []string{loop + `for (String s : port.all()) { try { q = a; continue; } finally { q = "y"; } }`}},
		{name: "yield that finally replaces", body: `$(switch (b) { default -> { try { yield a; } finally { yield b; } } });`, calls: []string{`switch (b) { default -> { try { yield a; } finally { yield b; } } }<-b`}},
		{name: "yield through a switch statement", body: `$(switch (b) { default -> { switch (a) { default: yield b; } } });`, calls: []string{`switch (b) { default -> { switch (a) { default: yield b; } } }<-b`}},
		{name: "return that finally replaces", body: `$(use(a, b)); } private String use(String x, String y) { try { return x; } finally { return y; }`, calls: []string{"use(a, b)<-b"}},
		{name: "method that always throws", body: `String q = a; use(q); $(q); } private void use(String x) { $(x); throw new Error();`, calls: []string{"x<-a"}},
		{name: "test that never gives false", body: `if (b == null || stop()) { return; } $(a); } private boolean stop() { throw new Error();`},
		{name: "return in finally", body: `try { port.go(); } finally { if (a == null) { $(b); } return; } $(a);`, calls: []string{"b<-b"}},
		{name: "after finally", body: `String q = a; try { q = "x"; } finally { $(b); } $(q);`, calls: []string{"b<-b"}},
		{name: "for", body: `String q = "x"; for (int i = 0; i < 3; i++) { q += a; } $(q);`, calls: []string{"q<-a"}, gaps: []string{loop + `for (int i = 0; i < 3; i++) { q += a; }`}},
		{name: "enhanced for", body: `String[] all = {a, b}; for (String q : all) { $(q); }`, calls: []string{"q<-a+b"}},
		{name: "while", body: `String q = a; while (q == b) { q = "x"; } $(q);`, calls: []string{"q<-a"}, gaps: []string{loop + `while (q == b) { q = "x"; }`}},
		{name: "break", body: `String q = "x"; while (true) { if (a == b) { q = a; break; } $(q, b); } $(q);`, calls: []string{"q<-, b<-b", "q<-a"},
			gaps: []string{"java_branch_not_walked true", loop + `while (true) { if (a == b) { q = a; break; } ` + mark + `q, b); }`}},
		{name: "continue", body: `String q = "x"; for (;;) { if (a == b) { q = a; continue; } $(q, b); } $(q);`, calls: []string{"q<-, b<-b", "q<-a"},
			gaps: []string{loop + `for (;;) { if (a == b) { q = a; continue; } ` + mark + `q, b); }`}},
		{name: "change after the call in a loop", body: `String q = "x"; for (String s : port.all()) { $(q, b); q = a; }`, calls: []string{"q<-, b<-b"},
			gaps: []string{loop + `for (String s : port.all()) { ` + mark + `q, b); q = a; }`}},
		{name: "change in the update", body: `String q = "x"; for (int i = 0; i < 3; q = a) { $(q, b); } $(q);`, calls: []string{"q<-, b<-b", "q<-a"},
			gaps: []string{"java_branch_not_walked i < 3", loop + `for (int i = 0; i < 3; q = a) { ` + mark + `q, b); }`}},
		{name: "head name changed in the update", body: `for (String q = "x"; b != null; q = a) $(q, b);`, calls: []string{"q<-, b<-b"},
			gaps: []string{loop + `for (String q = "x"; b != null; q = a) ` + mark + `q, b);`}},
		{name: "change in the condition", body: `String q; while ((q = port.next(a)) != null) { $(q); }`, calls: []string{"q<-a"},
			gaps: []string{call + "port.next(a)", loop + `while ((q = port.next(a)) != null) { ` + mark + `q); }`}},
		{name: "do", body: `String q = "x"; do { $(q, b); q = a; } while (port.more(q)); $(q);`, calls: []string{"q<-, b<-b", "q<-a"},
			gaps: []string{loop + `do { ` + mark + `q, b); q = a; } while (port.more(q));`}},
		{name: "call in the condition of a do", body: `String q = "x"; do { q = a; } while ($(q)); `, calls: []string{"q<-a"},
			gaps: []string{loop + `do { q = a; } while (` + mark + `q));`}},
		{name: "method called in a loop", body: `String q = "x"; while (b != null) { use(q, b); q = a; } } private void use(String x, String y) { $(x, y);`, calls: []string{"x<-, y<-b"},
			gaps: []string{loop + `while (b != null) { use(q, b); q = a; }`}},
		{name: "loop that changes its own names", body: `for (int i = 0; i < 3; i++) { String q = "x"; q = a; $(q); }`, calls: []string{"q<-a"}},
		{name: "changed name not used after a loop", body: `String q = "x"; while (b != null) { q = a; } $(b);`, calls: []string{"b<-b"}},
		{name: "counter from outside", body: `int n = 0; while (b != null) { $(b); n++; }`, calls: []string{"b<-b"},
			gaps: []string{loop + `while (b != null) { ` + mark + `b); n++; }`}},
		{name: "counter", body: `int n = 0; n++; --n; $(a, n);`, calls: []string{"a<-a, n<-"}},
		{name: "switch", body: `String q = "x"; switch (a) { case "1": q = a; break; case "2": $(q, b); default: q = b; } $(q);`,
			calls: []string{"q<-, b<-b", "q<-b+a"}},
		{name: "switch with a default", body: `String q = a; switch (b) { case "1": q = "x"; break; default: q = "y"; } $(q, b);`, calls: []string{"q<-, b<-b"}},
		{name: "switch without a default", body: `String q = a; switch (b) { case "1": q = "x"; } $(q);`, calls: []string{"q<-a"}},
		{name: "text and name with the word default", body: `String q = a; switch (b) { case "default": q = "x"; break; case defaultMode: q = "y"; } $(q);`, calls: []string{"q<-a"}},
		{name: "null with default", body: `String q = a; switch (b) { case "1": q = "x"; break; case null, default: return; } $(q, b);`, calls: []string{"q<-, b<-b"}},
		{name: "null with default in a rule", body: `String q = a; switch (b) { case "1" -> q = "x"; case null, default -> { return; } } $(q, b);`, calls: []string{"q<-, b<-b"}},
		{name: "null without default", body: `String q = a; switch (b) { case "1": q = "x"; break; case null: return; } $(q);`, calls: []string{"q<-a"}},
		{name: "null with the text default", body: `String q = a; switch (b) { case "1": q = "x"; break; case null, "default": return; } $(q);`, calls: []string{"q<-a"}},
		{name: "empty body of a while", body: `while (port.x()); $(a);`, calls: []string{"a<-a"}},
		{name: "empty body of a for", body: `for (int i = 0; i < 3; i++); $(a);`, calls: []string{"a<-a"}},
		{name: "empty branches", body: `if (port.x()); else; $(a);`, calls: []string{"a<-a"}},
		{name: "empty body of a do", body: `do; while (port.x()); $(a);`, calls: []string{"a<-a"}},
		{name: "local of the group before", body: `switch (b) { case "1": String q = a; String p = a; case "2": $(q); break; case "3": p = b; $(p); $(q, b); }`,
			calls: []string{"q<-a", "p<-b", "q<-, b<-b"}},
		{name: "local set in a group between", body: `switch (b) { case "1": String q = "x"; case "2": q = a; case "3": $(q); }`, calls: []string{"q<-a"}},
		{name: "assignment after and", body: `String q = a; if (b != null && (q = b) != null) { $(q); } $(q);`, calls: []string{"q<-b", "q<-b+a"}},
		{name: "assignment after or", body: `String q = a; boolean c = b == null || (q = "x") == null; $(q);`, calls: []string{"q<-a"}},
		{name: "assignment in both arms", body: `String q; String p = a == b ? (q = a) : (q = b); $(q, p);`, calls: []string{"q<-a+b, p<-a+b"}},
		{name: "arms that are dropped", body: `if (a == b ? port.x(a) : port.y(b)) { $(a); }`, calls: []string{"a<-a"}},
		{name: "pattern of instanceof", body: `Object o = a; if (b != null && o instanceof String s) { $(s); }`, calls: []string{"s<-a"}},
		{name: "pattern after a return", body: `Object o = a; if (!(o instanceof String s)) { return; } $(s);`, calls: []string{"s<-a"}},
		{name: "pattern name declared again in an if", body: `Object o = a; if (o instanceof String s) { $(s); } if (b == null) { String s = b; $(s); } $(a);`, calls: []string{"s<-a", "s<-b", "a<-a"}},
		{name: "pattern name declared again in a for", body: `Object o = a; if (o instanceof String s) { } for (String s = b; port.more(); ) { $(s); } $(a);`, calls: []string{"s<-b", "a<-a"}},
		{name: "pattern name declared again in a try", body: `Object o = a; boolean c = o instanceof String s; try { String s = b; $(s); } catch (Exception s) { $(s); } $(a);`, calls: []string{"s<-b", "a<-a"}},
		{name: "pattern name declared again in a switch", body: `Object o = a; port.is(o instanceof String s); switch (b) { case "1": String s = b; $(s); } $(a);`, calls: []string{"s<-b", "a<-a"}},
		{name: "pattern name in the other branch", body: `Object o = a; if (o instanceof String held) { } else { $(held); } $(held, a);`, calls: []string{"held<-, a<-a"}},
		{name: "pattern name of a branch that ended", body: `Object o = a; if (o instanceof String held) { return; } $(held, a);`, calls: []string{"held<-, a<-a"}},
		{name: "pattern after or", body: `Object o = a; if (!(o instanceof String s) || port.bad(s)) { return; } $(s);`, calls: []string{"s<-a"}},
		{name: "pattern after a loop with a break", body: `Object o = a; while (!(o instanceof String held)) { break; } $(held, a);`, calls: []string{"held<-, a<-a"}},
		{name: "assignment in a guard", body: `Object o = a; String q = "x"; switch (o) { case String s when port.ok(s) && (q = b) != null -> $(q); default -> port.go(); }`, calls: []string{"q<-b"}},
		{name: "parameter hidden in a block", body: `{ String a = "x"; $(a, b); } $(a);`, calls: []string{"a<-, b<-b", "a<-a"}},
		{name: "pattern after a loop", body: `Object o = a; while (!(o instanceof String s)) { o = b; } $(s);`, calls: []string{"s<-a"},
			gaps: []string{loop + `while (!(o instanceof String s)) { o = b; }`}},
		{name: "negated pattern before a break in a switch group", body: `switch (b) { case "1": if (!(a instanceof String held)) break; $(held); case "2": $(held, b); }`, calls: []string{"held<-a", "held<-, b<-b"}},
		{name: "negated pattern before a return in a loop body without braces", body: `do if (!(a instanceof String held)) return; while (port.more()); $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before a continue in a loop body without braces", body: `for (String s : port.all()) if (!(a instanceof String held)) continue; $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern in a branch without braces", body: `if (a == b) if (!(a instanceof String held)) return; $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before a method that always throws", body: `if (!(a instanceof String held)) stop(); $(held, b); } private void stop() { throw new Error();`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before an endless loop", body: `if (!(a instanceof String s)) while (true) { port.go(); } $(s);`, calls: []string{"s<-a"}, gaps: []string{"java_branch_not_walked true"}},
		{name: "negated pattern before an endless loop with a break", body: `if (!(a instanceof String held)) for (;;) { break; } $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before a do that ends", body: `if (!(a instanceof String s)) do { return; } while (port.more()); $(s);`, calls: []string{"s<-a"}},
		{name: "negated pattern before a do that goes on", body: `if (!(a instanceof String held)) do { continue; } while (port.more()); $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before a switch that ends", body: `if (!(a instanceof String s)) switch (b) { case "1": return; default: throw new Error(); } $(s);`, calls: []string{"s<-a"}},
		{name: "negated pattern before rules that end with null and default", body: `if (!(a instanceof String s)) { switch (b) { case null, default -> throw new Error(); } } $(s);`, calls: []string{"s<-a"}},
		{name: "negated pattern before a switch and a semicolon", body: `if (!(a instanceof String s)) switch (b) { case null, default: return; }; $(s);`, calls: []string{"s<-a"}},
		{name: "negated pattern before a switch that goes on and a semicolon", body: `if (!(a instanceof String held)) switch (b) { case "1": return; }; $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before an empty statement", body: `if (!(a instanceof String held)); $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before a switch without a default", body: `if (!(a instanceof String held)) switch (b) { case "1": return; } $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before a switch with a break", body: `if (!(a instanceof String held)) switch (b) { case "1": break; default: return; } $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before rules that end", body: `if (!(a instanceof String s)) switch (b) { case "1" -> throw new Error(); default -> { return; } } $(s);`, calls: []string{"s<-a"}},
		{name: "negated pattern before a try that ends", body: `if (!(a instanceof String s)) try { return; } catch (Exception e) { throw new Error(); } $(s);`, calls: []string{"s<-a"}},
		{name: "negated pattern before a catch that goes on", body: `if (!(a instanceof String held)) try { return; } catch (Exception e) { } $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before a finally that ends", body: `if (!(a instanceof String s)) try { port.go(); } finally { return; } $(s);`, calls: []string{"s<-a"}},
		{name: "negated pattern before two branches that end", body: `if (!(a instanceof String s)) { if (b == a) return; else throw new Error(); } $(s);`, calls: []string{"s<-a"}},
		{name: "negated pattern before an else that goes on", body: `if (!(a instanceof String held)) { if (b == a) return; else port.go(); } $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before a branch that goes on", body: `if (!(a instanceof String held)) { if (b == a) port.go(); else return; } $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before a branch without else", body: `if (!(a instanceof String held)) { if (b == a) return; } $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before a do with a break", body: `if (!(a instanceof String held)) do { break; } while (port.more()); $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before an endless do", body: `if (!(a instanceof String s)) do { port.go(); } while (true); $(s);`, calls: []string{"s<-a"}, gaps: []string{"java_branch_not_walked true"}},
		{name: "negated pattern before a for without a test", body: `if (!(a instanceof String s)) for (;;) { port.go(); } $(s);`, calls: []string{"s<-a"}},
		{name: "negated pattern before a labeled block with a break", body: `if (!(a instanceof String held)) out: { break out; } $(held, b);`, calls: []string{"held<-, b<-b"}, gaps: []string{statement + `out: { break out; }`}},
		{name: "negated pattern before a labeled block that ends", body: `if (!(a instanceof String s)) out: { return; } $(s);`, calls: []string{"s<-a"}, gaps: []string{statement + `out: { return; }`}},
		{name: "negated pattern before a synchronized block that ends", body: `if (!(a instanceof String s)) synchronized (port) { return; } $(s);`, calls: []string{"s<-a"}, gaps: []string{statement + `synchronized (port) { return; }`}},
		{name: "negated pattern before a rule that goes on", body: `if (!(a instanceof String held)) switch (b) { case "1" -> port.go(); default -> { return; } } $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before a group that falls through", body: `if (!(a instanceof String s)) switch (b) { case "1": port.go(); default: return; } $(s);`, calls: []string{"s<-a"}},
		{name: "negated pattern before a continue in a switch in a do", body: `if (!(a instanceof String held)) do { switch (b) { default: continue; } } while (port.more()); $(held, b);`, calls: []string{"held<-, b<-b"}},
		{name: "negated pattern before a break of an outer label in a loop", body: `if (!(a instanceof String held)) out: while (true) { while (true) { break out; } } $(held, b);`, calls: []string{"held<-, b<-b"}, gaps: []string{statement + `out: while (true) { while (true) { break out; } }`, "java_branch_not_walked true", "java_branch_not_walked true"}},
		{name: "break of an outer loop with a label", body: `out: while (b != null) { while (!(a instanceof String held)) { break out; } $(held); }`, calls: []string{"held<-a"}, gaps: []string{statement + "out: while (b != null) { while (!(a instanceof String held)) { break out; } " + mark + "held); }"}},
		{name: "break of the loop itself with a label", body: `out: while (!(a instanceof String held)) { for (;;) { break out; } } $(held, b);`, calls: []string{"held<-, b<-b"}, gaps: []string{statement + "out: while (!(a instanceof String held)) { for (;;) { break out; } }"}},
		{name: "pattern variable in a lambda", body: `port.later(o -> { if (!(a instanceof String held)) return; $(held); }); $(held, b);`, calls: []string{"held<-a", "held<-, b<-b"}},
		{name: "name of a resource", body: `try (Port held = port.open(a)) { } $(held, b);`, calls: []string{"held<-, b<-b"}, gaps: []string{call + "port.open(a)"}},
		{name: "pattern in a conditional expression", body: `Object o = a; $(o instanceof String held ? held : held);`, calls: []string{"o instanceof String held ? held : held<-a"}},
		{name: "assignment in a guard that is false", body: `Object o = a; String q = "x"; switch (o) { case String s when (q = b) == null -> port.go(); default -> $(q); }`, calls: []string{"q<-b"}},
		{name: "assignment in the second dropped arm", body: `String q = "x"; if ((a == b ? port.go() : (q = a)) == null) { } $(q);`, calls: []string{"q<-a"}},
		{name: "record pattern", body: `Object o = a; if (o instanceof Box(String s, Box(var t))) { $(s, t); }`, calls: []string{"s<-a, t<-a"}},
		{name: "pattern name in the next case", body: `Object o = a; switch (o) { case String held: $(held); case "1": $(held, b); }`, calls: []string{"held<-a", "held<-, b<-b"}},
		{name: "call in a guard", body: `Object o = a; switch (o) { case String s when $(s) -> port.go(); default -> port.go(); }`, calls: []string{"s<-a"}},
		{name: "pattern of a case", body: `Object o = a; switch (o) { case String s when port.ok(s) -> $(s); case Box(var t) -> $(t); default -> $(b); }`, calls: []string{"s<-a", "t<-a", "b<-b"}},
		{name: "fall through", body: `String q = "x"; switch (a) { case "1": q = a; case "2": $(q); }`, calls: []string{"q<-a"}},
		{name: "switch value", body: `String q = switch (a) { case "1" -> b; case "2" -> { yield a; } default -> "x"; }; $(q);`, calls: []string{"q<-b+a"}},

		{name: "unknown call", body: `String q = a.trim(); $(q);`, calls: []string{"q<-a"}, gaps: []string{call + "a.trim()"}},
		{name: "unknown static call", body: `$(URLDecoder.decode(a, "UTF-8"));`, calls: []string{`URLDecoder.decode(a, "UTF-8")<-a`}, gaps: []string{call + `URLDecoder.decode(a, "UTF-8")`}},
		{name: "unknown creation", body: `Object q = new Text(a); $(q);`, calls: []string{"q<-a"}, gaps: []string{call + "new Text(a)"}},
		{name: "call without an input", body: `$(port.name(), a);`, calls: []string{"port.name()<-, a<-a"}},
		{name: "returned call", body: `return port.f(a);`, gaps: []string{call + "port.f(a)"}},
		{name: "chain", body: `$(port.open().with(a).name.with(b).build());`, calls: []string{"port.open().with(a).name.with(b).build()<-b+a"}, gaps: []string{call + "port.open().with(a)"}},
		{name: "call on a marked name", body: `String q = a.trim(); $(q.strip());`, calls: []string{"q.strip()<-a"}, gaps: []string{call + "a.trim()", call + "q.strip()"}},
		{name: "marked argument of a call", body: `$(port.with(a.trim()));`, calls: []string{"port.with(a.trim())<-a"}, gaps: []string{call + "a.trim()", call + "port.with(a.trim())"}},
		{name: "chain on a read method", body: `$(same(a).trim()); } private String same(String x) { return x;`, calls: []string{"same(a).trim()<-a"}, gaps: []string{call + "same(a).trim()"}},
		{name: "result not used", body: `port.check(a); $(b);`, calls: []string{"b<-b"}},
		{name: "call in a lambda", body: `port.later(() -> { $(a); return; }); $(b);`, calls: []string{"a<-a", "b<-b"}},
		{name: "statement that is not read", body: `synchronized (port) { a = b; } $(a);`, calls: []string{"a<-b"}, gaps: []string{statement + "synchronized (port) { a = b; }"}},
		{name: "labeled break", body: `String q = "x"; out: { if (a == b) { q = a; break out; } } $(q);`, calls: []string{"q<-a"},
			gaps: []string{statement + `out: { if (a == b) { q = a; break out; } }`}},

		{name: "private method", body: `use(a, "x"); } private void use(String x, String y) { $(x); $(y);`, calls: []string{"x<-a"}},
		{name: "protected method", body: `this.use(a); } protected void use(String x) { $(x);`, calls: []string{"x<-a"}, gaps: []string{method + "this.use(a)"}},
		{name: "public method", body: `use(a); } public void use(String x) { $(x);`, calls: []string{"x<-a"}, gaps: []string{method + "use(a)"}},
		{name: "final method", body: `use(a); } public final void use(String x) { $(x);`, calls: []string{"x<-a"}},
		{name: "static method", body: `use(a); } static void use(String x) { $(x);`, calls: []string{"x<-a"}},
		{name: "final class", class: "final ", body: `use(a); } void use(String x) { $(x);`, calls: []string{"x<-a"}},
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
			src := httpImports + `@RestController ` + tc.class + `class C extends Base implements Shown { private String held;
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
	r = report(`String q = a` + strings.Repeat(` + b`, 400) + `;` + mark)
	if len(r.Gaps) != 1 || r.Gaps[0].Kind != "work_limit" || !slices.Equal(markedCalls(t, r), []string{"q<-a+b"}) {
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

func TestJavaValueWalkFailure(t *testing.T) {
	const src = httpImports + `@RestController class C { ` + loggingField + `
 @GetMapping("/a") public void first(@RequestParam("token") String a) { LOG.info(a); String q = a; port.mark("SELECT * FROM t WHERE x = ?", q); fail(q.trim()); }
 @GetMapping("/b") public void second(@RequestParam("token") String b) { LOG.info(b); fail(b); }
 @GetMapping("/c") public void third(@RequestParam("token") String c) { String q = c; port.mark("SELECT * FROM t WHERE x = ?", q); }}`
	valueStatementHook = func(s *source, n *sitter.Node) {
		if strings.HasPrefix(s.text(n), "fail(") {
			var none map[string]int
			none["x"] = 1
		}
	}
	defer func() { valueStatementHook = nil }()
	r := loggingReport(t, src)
	var uses []string
	for _, u := range r.Uses {
		uses = append(uses, u.Kind+" "+u.Dependencies[0].Source.Text)
	}
	slices.Sort(uses)
	if !slices.Equal(uses, []string{`log_sink_candidate @RequestParam("token") String a`, `log_sink_candidate @RequestParam("token") String b`, `sql_query_candidate @RequestParam("token") String c`}) {
		t.Errorf("uses %q", uses)
	}
	if len(r.Gaps) != 1 || r.Gaps[0].Kind != "java_value_walk_failed" || r.Gaps[0].At != r.Files[0].Span || !strings.Contains(r.Gaps[0].Detail, "nil map") {
		t.Errorf("gaps %v", r.Gaps)
	}
}
