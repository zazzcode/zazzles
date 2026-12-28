package langjava

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const fixedNote = "java_branch_not_walked"

// fixedNames stand for #1 to #5 in a row. A result must not depend on them.
var fixedNames = [][]string{{"total", "unit", "spare", "text", "given"}, {"größe", "_n", "$2", "held", "x1"}}

// checkFixed scans one handler body and compares the number of records and the
// places of the notes. In the body, $( starts the marked call, #4 is a string that
// holds nothing and #5 is the input.
func checkFixed(t *testing.T, body string, records int, notes []string) {
	t.Helper()
	for _, names := range fixedNames {
		named := func(text string) string {
			for i, name := range names {
				text = strings.ReplaceAll(text, "#"+string(rune('1'+i)), name)
			}
			return text
		}
		src := named(httpImports + `@RestController class C { static final int LIMIT = 2; private int size = 7; private String label = "x";
 @GetMapping("/a") public void show(@RequestParam("a") String #5, Integer boxed, int count) { String #4 = "x"; ` + strings.ReplaceAll(body, "$(", `port.mark("SELECT * FROM t WHERE x = ?", `) + ` } }`)
		r := loggingReport(t, src)
		var at, want []string
		for _, g := range r.Gaps {
			if g.Kind == fixedNote {
				at = append(at, src[g.At.StartByte:g.At.EndByte])
				if !strings.HasPrefix(g.Detail, "Java test has a fixed answer in the source") {
					t.Error(g.Detail)
				}
			}
			if g.Kind == "java_value_walk_failed" || g.Kind == "java_syntax_error" {
				t.Errorf("%s\n%s", src, g.Detail)
			}
		}
		for _, note := range notes {
			want = append(want, named(note))
		}
		if len(r.Uses) != records || !slices.Equal(at, want) {
			t.Errorf("%s\n%d records and notes at %q, want %d and %q", src, len(r.Uses), at, records, want)
		}
		for _, u := range r.Uses {
			if slices.ContainsFunc(slices.Concat(u.Completeness.Judged, u.Completeness.Coverage), func(g analysis.Gap) bool { return g.Kind == fixedNote }) {
				t.Errorf("%s\nthe note is a limit of %s", src, u.Sink.Text)
			}
		}
	}
}

func TestJavaFixedValues(t *testing.T) {
	const open, yes, no = "open", "yes", "no"
	// Each test stands in every form that has one, with the input on either side.
	for _, tc := range []struct{ name, setup, test, answer string }{
		{"sum that overflows", `int #1 = 2147483647;`, `#1 + 1 > 0`, no},
		{"the same sum as long", `long #1 = 2147483647;`, `#1 + 1 > 0`, yes},
		{"long literal beside an int", `int #1 = 2147483647;`, `#1 + 1L > 0`, yes},
		{"narrowing cast", `int #1 = 200;`, `(byte) #1 > 0`, no},
		{"narrowing declaration", `byte #1 = (byte) 200;`, `#1 == -56`, yes},
		{"compound assignment that narrows a char", `char #1 = 65535; #1 += 1;`, `#1 == 0`, open},
		{"compound assignment that narrows a short", `short #1 = 1; #1 <<= 15;`, `#1 < 0`, open},
		{"increment of a byte", `byte #1 = 127; #1++;`, `#1 == -128`, open},
		{"decrement in front", `int #1 = 6; --#1;`, `#1 > 5`, open},
		{"increment in parentheses", `int #1 = 5; (#1)++;`, `#1 > 5`, open},
		{"declaration that widens a character", `long #1 = 'A';`, `#1 == 65`, yes},
		{"declaration that widens a byte", `short #1 = (byte) 200; long #2 = #1;`, `#2 + 56 == 0`, yes},
		{"declaration of a narrow character", `char #1 = (char) 65601;`, `#1 == 'A'`, yes},
		{"shift count past the width", `int #1 = 33;`, `1 << #1 == 2`, yes},
		{"shift count past the width of a long", `int #1 = 33;`, `1L << #1 == 2`, no},
		{"negative shift count", `int #1 = -1;`, `1 << #1 < 0`, yes},
		{"unsigned shift", `int #1 = -1;`, `#1 >>> 28 == 15`, yes},
		{"division", `int #1 = 7; int #2 = #1 / -2;`, `#2 == -3 && #1 % -2 == 1`, open + yes},
		{"division by zero", `int #1 = 0;`, `4 / #1 > 1`, open},
		{"remainder by zero", `int #1 = 0; int #2 = 4;`, `#2 % #1 > 1`, open},
		{"literals in other bases", `int #1 = 0x1_0 + 010 + 0b11;`, `#1 == 27`, yes},
		{"character arithmetic", `char #1 = 'C';`, `#1 - 'A' == 2`, yes},
		{"octal escape", `char #1 = '\101';`, `#1 == 'A'`, yes},
		{"Unicode escape in a character", `char #1 = '\u0041';`, `#1 == 65`, open},
		{"Unicode escape in a string", `int #1 = 1; String #2 = "caf\u00e9";`, `#1 > 5`, open},
		{"Unicode escape in a comment that ends it", "int #1 = 1; // \\u000a #1 = 9;\n", `#1 > 5`, open},
		{"Unicode escape in a comment block", `int #1 = 1; /* \u002a/ #1 = 9; /* */`, `#1 > 5`, open},
		{"Unicode escape in a comment and a test on a literal", `/* \u0041 */`, `!false`, open},
		{"carriage return that ends a comment", "int #1 = 1; // first\r #1 = 9;\n", `#1 > 5`, open},
		{"carriage return in front of a line end", "int #1 = 1; //\r#1 = 9; // last\r\r\n", `#1 > 5`, open},
		{"carriage return in a comment block", "int #1 = 1; /* first\r last */", `#1 > 5`, no},
		{"carriage return between statements", "int #1 = 1;\r", `#1 > 5`, no},
		{"line ends of two characters", "int #1 = 1; // first\r\n port.go(); // #1 = 9;\r\n", `#1 > 5`, no},
		{"other escapes", `int #1 = 1; String #2 = "\t\\ u0041";`, `#1 > 5`, no},
		{"truth value", `boolean #1 = true; boolean #2 = !#1 | false;`, `#2`, no},
		{"negated test", `boolean #1 = false;`, `!#1`, "inner yes"},
		{"conditional expression in a value", `int #1 = 3; int #2 = #1 > 2 ? 10 : 20;`, `#2 == 10`, "value yes"},
		{"conditional expression with a long in the other arm", `boolean #1 = true; int #2 = 2147483647;`, `(#1 ? #2 : 0L) + 1 > 0`, "value #1"},
		{"conditional expression with a floating point number in the other arm", `boolean #1 = true;`, `(#1 ? 1 : 2.0) / 2 > 0`, "open #1"},
		{"conditional expression with a character and a number", `boolean #1 = true; int #2 = 66;`, `(#1 ? 'A' : #2) == 'A'`, "open #1"},
		{"declaration without a value", `int #1; #1 = 4;`, `#1 > 5`, open},
		{"long name of the string type", `java.lang.String #1 = "p"; String #2 = #1 + 1 + 'c' + true + 2L;`, `(#2 + "") == #2`, open},
		{"cast to a string type in a sum", `int #1 = 1;`, `#1 + (int) 'A' == 66`, yes},
		{"handler parameter that is assigned", `count = 3;`, `count > 5`, open},
		{"same value in both branches", `int #1; if (port.x()) { #1 = 4; } else { #1 = 2 + 2; }`, `#1 == 4`, open},
		{"values that differ between branches", `int #1 = 4; if (port.x()) { #1 = 6; }`, `#1 > 5`, open},
		{"same value from a try and its catch", `int #1 = 4; try { port.go(); #1 = 4; } catch (Exception e) { }`, `#1 > 5`, open},
		{"value set in a try before a call that can throw", `int #1 = 1; try { #1 = 9; port.go(); #1 = 1; } catch (Exception e) { }`, `#1 > 5`, open},
		{"value set in a finally", `int #1 = 1; try { #1 = 9; port.go(); } finally { #1 = 2; }`, `#1 > 5`, open},
		{"value changed in a loop", `int #1 = 1; while (port.x()) { #1 = #1 + 1; }`, `#1 > 5`, open},
		{"value set in a loop alone", `int #1 = 1; for (int #2 = 0; #2 < port.n(); #2++) { #1 = 1; }`, `#1 > 5`, open},
		{"value that a loop does not change", `int #1 = 1; while (port.x()) { port.go(); }`, `#1 > 5`, no},
		{"value from a switch", `int #1 = 1; switch (port.n()) { case 1: #1 = 9; }`, `#1 > 5`, open},

		{"method of a string", `String #1 = "x";`, `#1.equals("x")`, open},
		{"method of a literal", ``, `"x".isEmpty()`, open},
		{"two strings as objects", `String #1 = "x"; String #2 = "x";`, `#1 == #2`, open},
		{"two strings as other objects", `String #1 = "x"; String #2 = "x";`, `#1 != #2`, open},
		{"boxed numbers", `Integer #1 = 1000; Integer #2 = 1000;`, `#1 == #2`, open},
		{"boxed parameter that is assigned", `boxed = 3;`, `boxed > 5`, open},
		{"parameter that is not assigned", ``, `count > 5`, open},
		{"field", ``, `size > 5`, open},
		{"constant field", ``, `LIMIT > 5`, open},
		{"field of this", `this.size = 1;`, `this.size > 5`, open},
		{"set again from a call", `int #1 = 1; #1 = port.n();`, `#1 > 5`, open},
		{"set from a method of the class", `int #1 = port.n(1);`, `#1 > 5`, open},
		{"inferred type", `var #1 = 1;`, `#1 > 5`, open},
		{"other type", `Object #1 = 1;`, `(int) #1 > 5`, open},
		{"array", `int[] #1 = {1}; int #2[] = {1};`, `#1[0] > 5 || #2[0] > 5`, open},
		{"floating point", `double #1 = 1; float #2 = 1f;`, `#1 > 5`, open},
		{"floating point operand", `int #1 = 1;`, `#1 > 5.0`, open},
		{"null", `String #1 = null;`, `#1 == null`, open},
		{"value from an increment", `int #1 = 1; int #2 = #1++;`, `#2 > 5`, open},
		{"value from an assignment", `int #1; int #2 = #1 = 1;`, `#2 > 5`, open},
		{"variable of an enhanced for", `int #1 = 0; for (int #2 : port.all()) { #2 = 9; #1 = #2; }`, `#1 > 5`, open},
	} {
		t.Run(tc.name, func(t *testing.T) {
			answer, notes := tc.answer, []string{tc.test}
			var before []string // Notes of the setup.
			switch answer {
			case open:
				notes = nil
			case open + yes:
				answer, notes = yes, strings.Split(tc.test, " && ")
			case "inner yes":
				answer, notes = yes, []string{strings.TrimPrefix(tc.test, "!")}
			case "value yes":
				answer, before = yes, []string{"#1 > 2"}
			case "value #1":
				answer, before = yes, []string{"#1"}
			case "open #1":
				answer, before, notes = open, []string{"#1"}, nil
			}
			notes = append(before, notes...)
			reached := map[bool]int{true: 1, false: 0}
			whenTrue, whenFalse := reached[answer != no], reached[answer != yes]
			for _, form := range []struct {
				body    string
				records int
			}{
				{`if (%) { $(#5); }`, whenTrue},
				{`if (%) { } else { $(#5); }`, whenFalse},
				{`if (%) { #4 = #5; } $(#4);`, whenTrue},
				{`#4 = #5; if (%) { #4 = "y"; } $(#4);`, whenFalse},
				{`if (%) return; $(#5);`, whenFalse},
				{`$(% ? #5 : "y");`, whenTrue},
				{`#4 = % ? "y" : #5; $(#4);`, whenFalse},
			} {
				checkFixed(t, tc.setup+" "+strings.ReplaceAll(form.body, "%", tc.test), form.records, notes)
			}
			// The test of a loop is never settled. A conditional expression in it is.
			for _, body := range []string{
				`while (%) { $(#5); break; }`,
				`while (%) { #4 = "y"; } $(#5);`,
				`for (; %; ) { #4 = #5; break; } $(#4);`,
				`do { if (port.x()) continue; #4 = #5; } while (%); $(#4);`,
				`do { if (port.x()) break; #4 = #5; } while (%); $(#4);`,
				`do { if (port.x()) break; #4 = #5; } while (port.y() || !(%)); $(#4);`,
			} {
				checkFixed(t, tc.setup+" "+strings.ReplaceAll(body, "%", tc.test), 1, before)
			}
		})
	}

	// Each selector stands in every form of a switch, and is compared with its label.
	for _, tc := range []struct{ name, setup, selector, label, answer string }{
		{"character that is computed", `char #1 = 'A' + 2;`, `#1`, `'C'`, yes},
		{"number", `int #1 = 3;`, `#1 * 2`, `6`, yes},
		{"other number", `int #1 = 3;`, `#1 * 2`, `7`, no},
		{"character", `char #1 = 'A'; #1 += 2;`, `#1`, `'C'`, open},
		{"character and number", `int #1 = 65;`, `#1`, `'A'`, yes},
		{"string", `String #1 = "é" + 1;`, `#1`, `"é1"`, yes},
		{"other string", `String #1 = "e" + 1;`, `#1`, `"é1"`, no},
		{"one of several labels", `int #1 = 3;`, `#1`, `1, 3`, yes},
		{"label that is a fixed name", `int #1 = 3; final int #2 = 3;`, `#1`, `#2`, yes},
		{"label that is a field", `int #1 = 3;`, `#1`, `LIMIT`, open},
		{"method of a string", ``, `"xyz".charAt(1)`, `'y'`, open},
		{"field", ``, `size`, `6`, open},
		{"text block", "String #1 = \"\"\"\n  y\"\"\";", `#1`, `"y"`, open},
		{"character of two units", `String #1 = "😀";`, `#1`, `"y"`, open},
		{"half of a character", `String #1 = "" + (char) 0xD800;`, `#1`, `"y"`, open},
	} {
		t.Run("switch on "+tc.name, func(t *testing.T) {
			// A label that is not known stays open beside a default arm that does too.
			hit, miss, notes := 1, 1, []string{tc.selector}
			switch tc.answer {
			case yes:
				miss = 0
			case no:
				hit = 0
			default:
				notes = nil
			}
			for _, form := range []struct {
				body    string
				records int
			}{
				{`switch (@) { case %: $(#5); break; default: port.go(); }`, hit},
				{`switch (@) { case %: port.go(); break; default: $(#5); }`, miss},
				{`switch (@) { default -> { $(#5); } case % -> { port.go(); } }`, miss},
				{`#4 = switch (@) { case % -> #5; default -> "y"; }; $(#4);`, hit},
				{`#4 = switch (@) { case % -> "y"; case null, default -> { yield #5; } }; $(#4);`, miss},
				{`#4 = #5; switch (@) { case %: #4 = "y"; } $(#4);`, miss},
				{`switch (@) { case %: port.go(); default: $(#5); }`, 1},
			} {
				checkFixed(t, tc.setup+" "+strings.NewReplacer("@", tc.selector, "%", tc.label).Replace(form.body), form.records, notes)
			}
		})
	}

	for _, tc := range []struct {
		name, body string
		records    int
		notes      []string
	}{
		{"right side that does not run", `int #1 = 1; if (#1 > 5 && (#4 = #5) != null) { } $(#4);`, 0, []string{"#1 > 5"}},
		{"right side that runs", `int #1 = 9; if (#1 > 5 && (#4 = #5) != null) { } $(#4);`, 1, []string{"#1 > 5"}},
		{"right side of or", `int #1 = 9; if (#1 > 5 || (#4 = #5) != null) { } $(#4);`, 0, []string{"#1 > 5"}},
		{"left side that is not known", `int #1 = 1; if (port.x() && #1 > 5) { $(#5); }`, 0, []string{"#1 > 5"}},
		{"code that is not walked has no note", `int #1 = 1; if (#1 > 5) { if (#1 > 6) { $(#5); } }`, 0, []string{"#1 > 5"}},
		{"stored answer", `int #1 = 1; boolean #2 = #1 > 5; if (#2) { $(#5); }`, 0, []string{"#2"}},
		{"stored answer that is not tested", `int #1 = 1; boolean #2 = !(#1 > 5) && port.x(); $(#5, #2);`, 1, []string{"#1 > 5"}},
		{"stored answer of a comparison", `int #1 = 1; boolean #2 = #1 > 5; port.use(#1 < 5); $(#5);`, 1, nil},
		{"endless loop", `while (true) { if (port.x()) { #4 = #5; break; } } $(#4);`, 1, nil},
		{"loop without a test", `for (;;) { if (port.x()) { #4 = #5; break; } } $(#4);`, 1, nil},
		{"loop that never starts", `boolean #1 = false; while (#1) { #4 = #5; } $(#4);`, 1, nil},
		{"body of a do runs once", `boolean #1 = false; do { #4 = #5; } while (#1); $(#4);`, 1, nil},
		{"value of a later round out of a do", `do { if (port.x()) break; #4 = #5; } while (true); $(#4);`, 1, nil},
		{"value of a later round out of a do with a flag", `boolean #1 = true; do { if (port.x()) break; #4 = #5; } while (#1); $(#4);`, 1, nil},
		{"value of a later round out of a do with a sum", `int #1 = 3; do { if (port.x()) break; #4 = #5; } while (#1 + 1 == 4); $(#4);`, 1, nil},
		{"value of a later round out of a do in a loop with a label", `again: while (port.y()) { do { if (port.x()) break again; #4 = #5; } while (true); } $(#4);`, 1, nil},
		{"value of a later round out of a switch in a do", `do { switch (count) { case 7: break; default: #4 = #5; continue; } break; } while (true); $(#4);`, 1, nil},
		{"value of a later round out of a do with a label", `again: do { if (port.x()) break again; #4 = #5; } while (true); $(#4);`, 1, nil},
		{"value of a later round out of a do in a while", `while (port.y()) { do { if (port.x()) break; #4 = #5; } while (true); } $(#4);`, 1, nil},
		{"value of a later round yielded from a do", `int #1 = switch (count) { case 7 -> { do { if (port.x()) yield 1; #4 = #5; } while (true); } default -> 2; }; $(#4);`, 1, nil},
		{"value of a later round out of a do in a method", `$(last(#5)); } private String last(String x) { String kept = "y"; do { if (port.x()) break; kept = x; } while (true); return kept;`, 1, nil},
		{"value of a later round out of a try in a do", `do { try { if (port.x()) break; } finally { port.go(); } #4 = #5; } while (true); $(#4);`, 1, nil},
		{"value of a retry out of a do", `do { try { port.go(#4); break; } catch (Exception e) { #4 = #5; } } while (true); $(#4);`, 1, nil},
		{"value of a later round out of a do that goes on with the outer loop", `again: for (int #1 = 0; #1 < count; #1++) { do { if (port.x()) continue again; #4 = #5; } while (true); } $(#4);`, 1, nil},
		{"value of a later round out of a while", `while (true) { if (port.x()) break; #4 = #5; } $(#4);`, 1, nil},
		{"value of a later round out of a while with a flag", `boolean #1 = true; while (#1) { if (port.x()) break; #4 = #5; } $(#4);`, 1, nil},
		{"value of a retry out of a while", `while (true) { try { port.go(#4); break; } catch (Exception e) { #4 = #5; } } $(#4);`, 1, nil},
		{"value of a later round out of a while in a loop with a label", `again: while (port.y()) { while (true) { if (port.x()) break again; #4 = #5; } } $(#4);`, 1, nil},
		{"value of a later round out of a for", `for (;;) { if (port.x()) break; #4 = #5; } $(#4);`, 1, nil},
		{"value of a later round out of a for with a test", `for (; true; ) { if (port.x()) break; #4 = #5; } $(#4);`, 1, nil},
		{"value of the update of a for", `for (; true; #4 = #5) { if (port.x()) break; } $(#4);`, 1, nil},
		{"left side of the test of a do", `boolean #1 = true; do { if (port.x()) break; #4 = #5; } while (#1 || port.y()); $(#4);`, 1, nil},
		{"right side of the test of a while", `boolean #1 = false; while (port.y() && #1) { $(#5); }`, 1, nil},
		{"body that never runs", `while (false) { $(#5); }`, 1, nil},
		{"code behind an endless loop", `boolean #1 = true; while (#1) { port.go(); } $(#5);`, 1, nil},
		{"branch in a while", `int #1 = 1; while (true) { if (#1 > 5) { $(#5); } if (port.x()) break; }`, 0, []string{"#1 > 5"}},
		{"branch in a do that ends the round", `boolean #1 = true; do { if (#1) continue; $(#5); } while (port.x());`, 0, []string{"#1"}},
		{"conditional expression in a for", `int #1 = 1; for (;;) { $(#1 > 5 ? #5 : "y"); if (port.x()) break; }`, 0, []string{"#1 > 5"}},
		{"conditional expression in the test of a while", `int #1 = 1; while (port.go(#1 > 5 ? $(#5) : "y")) { }`, 0, []string{"#1 > 5"}},
		{"switch in a do", `int #1 = 2; do { switch (#1) { case 1: $(#5); break; default: port.go(); } } while (port.x());`, 0, []string{"#1"}},
		{"switch in an enhanced for", `int #1 = 2; for (String #2 : port.all()) { switch (#1) { case 1 -> { $(#5); } case 2 -> port.go(); } }`, 0, []string{"#1"}},
		{"counted loop", `for (int #1 = 0; #1 < 3; #1++) { #4 = #5; } $(#4);`, 1, nil},
		{"name set in the head of a for", `int #1; for (#1 = 3; #1 > 5; ) { #4 = #5; } $(#4);`, 1, nil},
		{"test before the change of a later round", `int #1 = 1; while (port.x()) { if (#1 > 5) { $(#5); } #1 = 9; }`, 1, nil},
		{"value set in front of the first round", `int #1 = 1; for (String #2 : port.all(#1 = 9, #1 = 1)) { if (#1 > 5) { $(#5); } #1 = 9; }`, 1, nil},
		{"fixed value set in the head of an enhanced for", `int #1; for (String #2 : port.all(#1 = 1)) { if (#1 > 5) { $(#5); } }`, 1, nil},
		{"change in the update", `int #1 = 1; for (; port.x(); #1 = 9) { if (#1 > 5) { $(#5); } }`, 1, nil},
		{"change in the test", `int #1 = 1; do { if (#1 > 5) { $(#5); } } while (port.x(#1 = 9));`, 1, nil},
		{"change in parentheses in a loop", `int #1 = 5; while (port.x()) { if (#1 > 5) { $(#5); } (#1)++; }`, 1, nil},
		{"change after a break", `int #1 = 1; while (true) { if (port.x()) { #1 = 9; break; } } if (#1 > 5) { $(#5); }`, 1, nil},
		{"way that a settled test ends", `int #1 = 1; if (#1 < 5) { return; } $(#5);`, 0, []string{"#1 < 5"}},
		{"way through a finally", `int #1 = 1; try { #1 = 9; return; } finally { if (#1 > 5) { $(#5); } }`, 1, nil},

		{"fall into the group with the input", `int #1 = 1; switch (#1) { case 1: port.go(); case 2: $(#5); break; default: port.go(); }`, 1, []string{"#1"}},
		{"group between that ends", `int #1 = 1; switch (#1) { case 1: port.go(); case 2: break; case 3: $(#5); }`, 0, []string{"#1"}},
		{"no equal label and no default", `int #1 = 5; #4 = #5; switch (#1) { case 1: #4 = "y"; break; case 2: #4 = "z"; } $(#4);`, 1, []string{"#1"}},
		{"default in front of the equal label", `int #1 = 2; switch (#1) { default: $(#5); break; case 2: port.go(); }`, 0, []string{"#1"}},
		{"only a default arm", `int #1 = 2; switch (#1) { default: $(#5); }`, 1, nil},
		{"unknown label beside the equal one", `int #1 = 3; switch (#1) { case LIMIT: $(#5); break; case 3: port.go(); }`, 1, []string{"#1"}},
		{"unknown label below the equal one", `int #1 = 3; switch (#1) { case 3 -> port.go(); case LIMIT -> { $(#5); } case 4 -> port.go(); }`, 1, []string{"#1"}},
		{"guarded pattern above the equal label", `String #1 = "y"; switch (#1) { case CharSequence #2 when #2.length() > 0 -> { $(#5); } case "y" -> port.go(); default -> port.go(); }`, 1, []string{"#1"}},
		{"equal label below a guarded pattern", `String #1 = "y"; #4 = switch (#1) { case String #2 when port.x(#2) -> "z"; case "y" -> #5; default -> "z"; }; $(#4);`, 1, []string{"#1"}},
		{"default arm below a guarded pattern and the equal label", `String #1 = "y"; switch (#1) { case String #2 when port.x(#2): break; case "y": break; default: $(#5); }`, 0, []string{"#1"}},
		{"guarded pattern above the equal label in groups", `String #1 = "y"; #4 = #5; switch (#1) { case Object #2 when port.x(#2): break; case "y": #4 = "z"; } $(#4);`, 1, []string{"#1"}},
		{"nothing closed", `String #1 = "y"; switch (#1) { case String #2 when port.x(#2) -> { $(#5); } case "y", default -> port.go(); }`, 1, nil},
		{"unknown label without an equal one", `int #1 = 3; switch (#1) { case LIMIT: $(#5); break; case 4: port.go(); }`, 1, []string{"#1"}},
		{"pattern of a case", `String #1 = "y"; switch (#1) { case "x" -> port.go(); case String #2 when port.x() -> { $(#5); } default -> port.go(); }`, 1, []string{"#1"}},
		{"name declared in a group that is not entered", `int #1 = 2; switch (#1) { case 1: String #2 = "y"; break; case 2: #2 = #5; $(#2); }`, 1, []string{"#1"}},
		{"number declared in a group that is not entered", `int #1 = 2; switch (#1) { case 1: int #2 = 9, #3; break; case 2: #3 = 1; if (#3 > 5) { $(#5); } }`, 1, []string{"#1"}},
		{"name declared after a settled end", `boolean #1 = true; switch (port.n()) { case 1: if (#1) break; String #2 = "y"; case 2: #2 = #5; $(#2); }`, 1, []string{"#1"}},

		{"argument of a private method", `use(3, #5); } private void use(int size, String x) { if (size > 5) { $(x); }`, 1, nil},
		{"arguments of two calls", `use(3, #5); use(8, #5); } private void use(int size, String x) { if (size > 5) { $(x); } else { $(x); }`, 4, nil},
		{"argument that a later one changes", `int #1 = 9; use(#1, #1 = 1, #5); } private void use(int size, int other, String x) { if (size > 5) { $(x); }`, 1, nil},
		{"parameter of a method that is assigned", `use(9, #5); } private void use(long size, String x) { size = 'A'; if (size != 65) { $(x); }`, 1, nil},
		{"counter of a recursion", `walk(#5, 0); } private void walk(String x, int level) { if (level == 6) { $(x); return; } walk(x, level + 1);`, 3, nil},
		{"countdown of a recursion", `walk(4, #5); } private void walk(int left, String x) { switch (left) { case 0 -> { $(x); } default -> walk(left - 1, x); }`, 3, nil},
		{"recursion after a failure", `send(#5, false); } private void send(String x, boolean last) { if (last) { $(x); return; } try { port.go(); } catch (Exception e) { send(x, true); }`, 3, nil},
		{"call past the depth limit", `use(#5, "off"); one(#5); } private void one(String x) { two(x); } private void two(String x) { three(x); } private void three(String x) { use(x, "on"); } private void use(String x, String mode) { switch (mode) { case "on": $(x); }`, 1, nil},
		{"call through this class", `use(#5, 'a'); C.this.use(#5, 'b'); } private void use(String x, char mode) { $(mode == 'b' ? x : "y");`, 1, nil},
		{"call through the name of the class", `use(#5, 1L); C.use(#5, 7L); } private static void use(String x, long size) { while (size > 5) { $(x); break; }`, 1, nil},
		{"call on a new object", `use(#5, true); new C().use(#5, false); } private void use(String x, boolean dry) { if (!dry) { $(x); }`, 1, nil},
		{"call in an anonymous class", `use(#5, 1); port.later(new Task() { public void run() { use(#5, 8); } }); } private void use(String x, int size) { if (size < 5) return; $(x);`, 1, nil},
		{"call in a local class", `use(#5, 1); class Job { void run() { use(#5, 8); } } new Job().run(); } private void use(String x, int size) { if (size < 5) return; $(x);`, 1, nil},
		{"call through a method reference", `use(#5, 1); port.each(#5, this::use); } private void use(String x, int size) { if (size < 5) { return; } $(x);`, 1, nil},
		{"result of a method", `int #1 = size(); if (#1 > 5) { $(#5); } } private int size() { return 3;`, 1, nil},

		{"assertion that assigns", `boolean #1 = false; assert #1 = true; if (!#1) { $(#5); }`, 1, nil},
		{"assertion that assigns, and runs", `boolean #1 = false; assert (#1 = true); if (#1) { $(#5); }`, 1, nil},
		{"assertion on an assigned number", `int #1 = 1; assert (#1 = 8) > 5; $(#1 > 5 ? "y" : #5);`, 1, nil},
		{"message of an assertion", `int #1 = 1; try { assert port.x() : #1 = 8; } catch (Error e) { } while (#1 > 5) { $(#5); break; }`, 1, nil},
		{"test and message of an assertion", `int #1 = 1; assert (#1 = 8) > 5 : #1 = 1; if (#1 > 5) { $(#5); }`, 1, nil},
		{"input that an assertion assigns", `assert (#4 = #5) != null; $(#4);`, 1, nil},
		{"message of an assertion that always throws", `assert port.x() : fail(); $(#5); } private String fail() { boolean on = true; if (on) throw new Error(); return "";`, 1, []string{"on"}},
		{"test of an assertion that always throws", `assert ready(); $(#5); } private boolean ready() { boolean on = true; if (on) { throw new Error(); } return true;`, 1, []string{"on"}},
		{"input that an assertion replaces", `#4 = #5; assert (#4 = "y") != null; $(#4);`, 1, nil},
		{"assertion that assigns nothing", `int #1 = 1; assert #1 > 5 : "small"; if (#1 > 5) { $(#5); }`, 0, []string{"#1 > 5"}},
		{"labeled switch", `int #1 = 1; done: switch (count) { case 4: #1 = 8; break done; default: port.go(); } if (#1 > 5) { $(#5); }`, 1, nil},
		{"labeled switch with rules", `char #1 = 'a'; done: switch (count) { case 4 -> #1++; default -> { } } switch (#1) { case 'b': $(#5); }`, 1, nil},
		{"labeled switch in a try", `int #1 = 1; try { done: switch (count) { case 4: #1 -= 8; port.go(); } } catch (Exception e) { $(#1 < 0 ? #5 : "y"); }`, 1, nil},
		{"labeled switch in front of a new value", `int #1 = 1; done: switch (count) { case 4: #1 = 8; } #1 = 2; if (#1 > 5) { $(#5); }`, 1, nil},
		{"labeled switch behind the test", `int #1 = 1; if (#1 > 5) { $(#5); } done: switch (count) { case 4: #1 = 8; }`, 1, nil},
		{"labeled switch on another name", `int #1 = 1, #2 = 1; done: switch (count) { case 4: #2 = 8; } if (#1 > 5) { $(#5); }`, 0, []string{"#1 > 5"}},
		{"labeled switch that no way reaches", `int #1 = 1; if (#1 > 5) { done: switch (count) { case 4: #1 = 8; } } if (#1 > 6) { $(#5); }`, 1, nil},
		{"labeled switch in a finally that one way does not reach", `int #1 = 1; switch (count) { case 7: try { if (port.x()) break; return; } finally { done: switch (count) { case 4: #1 = 8; } } } if (#1 > 5) { $(#5); }`, 1, nil},
		{"labeled switch in a finally after one way out", `int #1 = 1; all: { try { if (port.x()) break all; throw new Error(); } finally { done: switch (count) { case 4 -> #1 = 8; default -> { } } } } $(#1 > 5 ? #5 : "y");`, 1, nil},
		{"labeled switch that leaves an outer block", `boolean #1 = true; all: { step: switch (count) { case 1: break all; } if (#1) return; } $(#5);`, 1, []string{"#1"}},
		{"labeled switch that leaves an outer block in front of a return", `all: { step: switch (count) { case 1 -> { break all; } default -> port.go(); } return; } $(#5);`, 1, nil},
		{"labeled switch that leaves an endless do", `again: do { step: switch (port.n()) { case 1: break again; } port.go(); } while (true); $(#5);`, 1, nil},
		{"labeled switch that leaves an endless while", `boolean #1 = true; again: while (#1) { step: switch (count) { case 3 -> { break again; } default -> port.go(); } } $(#5);`, 1, nil},
		{"labeled switch that returns from an endless loop", `await(count); $(#5); } private void await(int size) { while (true) { step: switch (size) { case 3: return; default: port.go(); } }`, 1, nil},
		{"labeled switch that goes on with an outer loop", `int #1 = 9; again: do { #1 = 9; step: switch (count) { case 1: continue again; } #1 = 1; } while (#1 > 5 ? $(#5) == null : false);`, 1, nil},
		{"labeled switch that goes on with the update", `int #1 = 9; again: for (; port.x(); port.use(#1 > 5 ? $(#5) : null)) { #1 = 9; step: switch (count) { case 1: continue again; } #1 = 1; }`, 1, nil},
		{"labeled switch in front of a new value in a block", `int #1 = 9; all: { step: switch (count) { case 1: break all; } #1 = 1; } $(#1 > 5 ? #5 : "y");`, 1, nil},
		{"labeled switch that keeps an input", `#4 = #5; all: { step: switch (count) { case 1: break all; } #4 = "y"; } $(#4);`, 1, nil},
		{"labeled switch that yields", `#4 = switch (count) { case 1 -> { while (true) { step: switch (port.n()) { case 1: yield #5; } } } default -> "y"; }; $(#4);`, 1, nil},
		{"call in a labeled switch", `step: switch (count) { case 1: $(#5); break step; default: #4 = #5; } $(#4);`, 2, nil},
		{"labeled switch on a fixed number", `int #1 = 2; step: switch (#1) { case 1: $(#5); break step; case 2: port.go(); }`, 0, []string{"#1"}},
		{"update after a change in a labeled switch", `int #1 = 0; for (int #2 = 0; #2 < count; #2++, port.use(#1 > 5 ? $(#5) : null)) { #1 = 1; step: switch (count) { case 1: #1 = 8; } }`, 1, nil},
		{"update after a change in a qualifier", `int #1 = 0; for (; port.x(); port.use(#1 > 5 ? $(#5) : "y")) { #1 = 1; Object #2 = port.open(#1 = 8).new Part(); }`, 1, nil},
		{"update that passes on a changed answer", `boolean #1 = false; for (; port.x(); use(#1 ? #5 : "y")) { #1 = false; step: switch (count) { case 1: #1 = true; } } } private void use(String x) { $(x);`, 1, nil},
		{"update on a number that nothing assigns", `int #1 = 1; for (; port.x(); port.use(#1 > 5 ? $(#5) : "y")) { port.go(); }`, 0, []string{"#1 > 5"}},
		{"qualifier of a new object", `int #1 = 1; Object #2 = port.open(#1 = 8).new Part(); if (#1 > 5) { $(#5); }`, 1, nil},
		{"template of a string", `int #1 = 1; String #2 = STR."is \{#1 = 8}"; if (#1 > 5) { $(#5); }`, 1, nil},
		{"class with a name of its own", `int #1 = 1; class Job { int #1; void run() { #1 = 8; } } if (#1 > 5) { $(#5); }`, 1, nil},
		{"lambda with a name of its own", `port.later(() -> { int #1 = 1; #1 = 8; }); int #1 = 1; if (#1 > 5) { $(#5); }`, 1, nil},
		{"assignment in a lambda that is read inside it", `port.later(() -> { int #1 = 1; #1 = 2; if (#1 > 5) { $(#5); } });`, 1, nil},
		{"name read in a lambda", `int #1 = 1; port.later(() -> { if (#1 > 5) { $(#5); } });`, 0, []string{"#1 > 5"}},
		{"parameter of a lambda", `port.later((int #1) -> { if (#1 > 5) { $(#5); } });`, 1, nil},
		{"parameter of a lambda that is assigned", `port.later((int #1) -> { #1 = 1; if (#1 > 5) { $(#5); } });`, 1, nil},
		{"pattern variable that is assigned", `Object #1 = port.x(); if (#1 instanceof String #2) { #2 = "y"; switch (#2) { case "z": $(#5); } }`, 1, nil},
		{"variable of an enhanced for that is assigned", `for (int #1 : port.all()) { #1 = 1; if (#1 > 5) { $(#5); } }`, 1, nil},
		{"string parameter that is assigned", `$(#5); #5 = "y"; switch (#5) { case "z": port.go(); }`, 1, nil},
		{"carriage return elsewhere in the file", "int #1 = 1; if (#1 > 5) { $(#5); } } void other() { // first\r port.go();\n", 1, nil},

		// Java applies ++ and -- to the name, before the sign or the cast in front of it.
		{"increment under a cast", `int #1 = 5; short #2 = (short) #1++; if (#1 > 5) { $(#5); }`, 1, nil},
		{"decrement under a sign", `int #1 = 6; port.use(-#1--); $(#1 > 5 ? "y" : #5);`, 1, nil},
		{"increment under a plus in a sum", `int #1 = 5; int #2 = 2 * +#1++; if (#1 <= 5) return; $(#5);`, 1, nil},
		{"decrement under a complement", `long #1 = 6; if (~#1-- < 0 && #1 < 6) { $(#5); }`, 1, nil},
		{"increment under a cast in an index", `int #1 = 5; int[] #2 = new int[9]; #2[(int) #1++]--; if (#1 > 5) { $(#5); }`, 1, nil},
		{"character that a cast hides", `char #1 = 'm'; int #2 = (int) #1++; switch (#1) { case 'n': $(#5); break; default: port.go(); }`, 1, nil},
		{"increment under two casts and a sign", `byte #1 = 5; long #2 = (long) -(int) #1++; if (#1 == 6) { $(#5); }`, 1, nil},
		{"increment in parentheses under a sign", `int #1 = 5; port.use(-((#1))++); if (#1 > 5) { $(#5); }`, 1, nil},
		{"increment in front, under a sign", `int #1 = 5; port.use(- ++#1); if (#1 > 5) { $(#5); }`, 1, nil},
		{"increment under a cast in a lambda", `port.later(() -> { int #1 = 5; port.use((byte) #1++); if (#1 > 5) { $(#5); } });`, 1, nil},
		{"comment in front of the operator", `int #1 = 5; port.use(-#1 /* one */ ++); if (#1 > 5) { $(#5); }`, 1, nil},
		{"signs without an assignment", `int #1 = 5; port.use(-#1 - -#1 + +#1, #1 == 5, #1 <= 5, #1 >= 5, #1 != 5, (byte) #1); if (#1 > 5) { $(#5); }`, 0, []string{"#1 > 5"}},
		{"operator of another name", `int #1 = 5, #2 = 1; port.use(#2++ + #1, #1 - --#2); if (#1 > 5) { $(#5); }`, 0, []string{"#1 > 5"}},

		// The grammar takes the text between two text blocks for a comment or a string.
		{"comment that opens in a text block", "int #1 = 1; String #2 = \"\"\"\n  /* top\"\"\"; #1 = 9; String #3 = \"\"\"\n end */\"\"\"; if (#1 > 5) { $(#5); }", 1, nil},
		{"javadoc that opens in a text block", "boolean #1 = true; String #2 = \"\"\"\n  /**\n   * Page\n  \"\"\";\n #1 = false;\n String #3 = \"\"\"\n  */\n  \"\"\"; if (#1) return; $(#5);", 1, nil},
		{"line comment in a text block", "int #1 = 1; String #2 = \"\"\"\n // top\"\"\"; #1 = 9; String #3 = \"\"\"\n end\"\"\"; if (#1 > 5) { $(#5); }", 1, nil},
		{"comment behind an escape in a text block", "int #1 = 1; String #2 = \"\"\"\n \\t/* top\"\"\"; #1++; String #3 = \"\"\"\n \\t end */ x\"\"\"; switch (#1) { case 2: $(#5); }", 1, nil},
		{"pattern of files in a text block", "int #1 = 1; port.go(\"\"\"\n /**\"\"\", #1 = 9, \"\"\"\n **/ x\"\"\"); if (#1 > 5) { $(#5); }", 1, nil},
		{"jump between two text blocks", "boolean #1 = true; all: { String #2 = \"\"\"\n /* top\"\"\"; if (port.x()) break all; String #3 = \"\"\"\n end */\"\"\"; if (#1) return; } $(#5);", 1, nil},
		{"text blocks without a comment", "int #1 = 1; String #2 = \"\"\"\n #1 = 9 \\\"\"\" /*\"\"\"; if (#1 > 5) { $(#5); }", 0, []string{"#1 > 5"}},
		// It takes the inside of a text block for code, which changes what stands behind it.
		{"assignment that looks like a declaration", "int #1 = 1; while (port.x()) { if (#1 > 5) { $(#5); } String #2 = \"\"\"\n /* \"\"\"; /* one */ String #3 = \"\"\"\n ; long /* \"\"\"; /**/ #1 = 8; }", 1, nil},
		{"assignment that looks like one of a field", "int #1 = 1; String #2 = \"\"\"\n /* \"\"\"; /* one */ String #3 = \"\"\"\n ; this. /* \"\"\"; /**/ #1 = 8; if (#1 > 5) { $(#5); }", 1, nil},
		{"assignment that looks like one in another method", "int #1 = 1; do { $(#1 > 5 ? #5 : \"y\"); String #2 = \"\"\"\n /* \"\"\"; /* one */ String #3 = \"\"\"\n ; } while (port.x()); } void other() { do { /* \"\"\"; /**/ #1 = 8; } while (port.x());", 1, nil},
		{"carriage return that moves an assignment to another method", "int #1 = 1; while (port.x()) { if (#1 > 5) { $(#5); }\n // one\r class Job { void run() { {\n } } void other() { {\n // two\r } } }\n #1 = 8; }", 1, nil},

		{"name in comments and strings", `int #1 = 1; // #1 = 9;
 /* #1++ */ /** {@code #1 = 9} */ String #2 = "#1 = 9;" + '"' + "\"#1++"; if (#1 > 5) { $(#5); }`, 0, []string{"#1 > 5"}},
		{"name of a field, a label and a method", `int #1 = 1; port.#1(); #1: while (port.x()) { break #1; } if (#1 > 5) { $(#5); }`, 0, []string{"#1 > 5"}},
		{"part of a longer name", `int #1 = 1; int #1s = 1, #12 = 1, $#1 = 1; #1s = 9; #12++; $#1 -= 9; if (#1 > 5) { $(#5); }`, 0, []string{"#1 > 5"}},
		// These only cost a settled test.
		{"field of the same name that is assigned", `int #1 = 1; port.#1 = 9; if (#1 > 5) { $(#5); }`, 1, nil},
		{"second declaration of the name", `{ int #1 = 1; port.use(#1); } int #1 = 1; if (#1 > 5) { $(#5); }`, 1, nil},
		{"name in parentheses in front of an increment", `boolean #1 = false; int #2 = 1; if (#1) ++#2; if (#1) { $(#5); }`, 1, nil},

		// Two places where the grammar groups code in another way than Java.
		{"subtraction that looks like a cast", `int #1 = 9; int #2 = (#1) - 1 * 2; if (#2 < 5) { port.go(); } else { $(#5); }`, 1, nil},
		{"lambda behind a label that is a name", `int #1 = 3; final int #3 = 3; Object #2 = switch (#1) { case #3 -> x -> $(#5); default -> null; };`, 1, nil},

		// A stated limit, not a goal. The value arrives by a way that the walk does not
		// follow, and without the branch that cannot run there is no record either.
		{"stated limit: value of a later round of a loop", `boolean #1 = false; while (port.x()) { if (#1) { #4 = #5; } $(#4); #4 = #5; }`, 0, []string{"#1"}},
		{"stated limit: the same loop without the branch", `while (port.x()) { $(#4); #4 = #5; }`, 0, nil},
		{"stated limit: value of a field", `int #1 = 4; label = #5; $(#1 < 3 ? #5 : label);`, 0, []string{"#1 < 3"}},
		{"stated limit: the same field without the branch", `label = #5; $(label);`, 0, nil},
		{"input in a settled value", `int #1 = 1; $(#5 + (#1 > 0 ? "y" : #5));`, 1, []string{"#1 > 0"}},
	} {
		t.Run(tc.name, func(t *testing.T) { checkFixed(t, tc.body, tc.records, tc.notes) })
	}
}

// A walk that fails takes its notes back, and another handler can write them again.
func TestJavaFixedValuesFailure(t *testing.T) {
	const src = httpImports + `@RestController class C {
 @GetMapping("/a") public void first(@RequestParam("a") String a) { int own = 1; if (own > 5) { port.go(); } shared(); fail(a); }
 @GetMapping("/b") public void second(@RequestParam("b") String b) { shared(); port.mark("SELECT * FROM t WHERE x = ?", b); }
 @GetMapping("/c") public void third(@RequestParam("c") String c) { shared(); fail(c); }
 private void shared() { int size = 1; if (size > 5) { port.go(); } } }`
	valueStatementHook = func(s *source, n *sitter.Node) {
		if strings.HasPrefix(s.text(n), "fail(") {
			panic("stop")
		}
	}
	defer func() { valueStatementHook = nil }()
	r := loggingReport(t, src)
	var got []string
	for _, g := range r.Gaps {
		if g.Kind == fixedNote {
			got = append(got, src[g.At.StartByte:g.At.EndByte])
		} else {
			got = append(got, g.Kind)
		}
	}
	if len(r.Uses) != 1 || !slices.Equal(got, []string{"java_value_walk_failed", "size > 5"}) {
		t.Errorf("%d records, gaps %q", len(r.Uses), got)
	}
}

// An escape in the name of a variable is a syntax error for the grammar, so nothing
// of the file is read and nothing is settled.
func TestJavaFixedValuesEscapedName(t *testing.T) {
	r, _, err := RunWithRegistrations(inventory(t, httpImports+`@RestController class C {
 @GetMapping("/a") public void show(@RequestParam("a") String a) { int size = 1; s\u0069ze = 9; if (size > 5) { port.mark("SELECT * FROM t WHERE x = ?", a); } } }`), "C.java")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Uses) != 0 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "java_syntax_error" {
		t.Errorf("%d records, gaps %v", len(r.Uses), r.Gaps)
	}
}

// The arm that cannot run leaves no doubt about the text of the statement.
func TestJavaFixedValuesText(t *testing.T) {
	for _, tc := range []struct{ test, limit string }{{"size > 5", ""}, {"port.x()", "java_sql_text_unread"}} {
		r := loggingReport(t, httpImports+`@RestController class C {
 @GetMapping("/a") public void show(@RequestParam("a") String a) { int size = 1; port.mark("SELECT * FROM " + (`+tc.test+` ? "t" : "u") + " WHERE x = ?", a); } }`)
		if len(r.Uses) != 1 {
			t.Fatalf("%s: %d records", tc.test, len(r.Uses))
		}
		limit := ""
		for _, g := range r.Uses[0].Completeness.Judged {
			limit += g.Kind
		}
		if limit != tc.limit {
			t.Errorf("%s: limits %q, want %q", tc.test, limit, tc.limit)
		}
	}
}

// Each name can double the one before it. A string past the bound on the text of a
// value is not fixed, so nothing of its length is ever built.
func TestJavaFixedValuesStringBound(t *testing.T) {
	const other = ` switch (%) { case "z": $(#5); break; default: port.go(); }`
	at := func(selector string) string { return strings.ReplaceAll(other, "%", selector) }
	long := strings.Repeat("n", maxTextBytes-1)
	// Two bytes for a character, as the bound counts them.
	wide := strings.Repeat("é", maxTextBytes/2)
	for _, tc := range []struct {
		name, body string
		records    int
		notes      []string
	}{
		{"sum at the bound", `String #1 = "` + long + `"; String #2 = #1 + 1;` + at("#2"), 0, []string{"#2"}},
		{"sum above the bound", `String #1 = "` + long + `"; String #2 = #1 + 12;` + at("#2"), 1, nil},
		{"sum above the bound in a selector", `String #1 = "` + long + `";` + at(`"m" + #1 + 'm'`), 1, nil},
		{"literal at the bound", `String #1 = "` + long + `n";` + at("#1"), 0, []string{"#1"}},
		{"literal above the bound", `String #1 = "` + long + `nn";` + at("#1"), 1, nil},
		{"wide literal at the bound", `String #1 = "` + wide + `";` + at("#1"), 0, []string{"#1"}},
		{"wide literal above the bound", `String #1 = "` + wide + `n";` + at("#1"), 1, nil},
	} {
		t.Run(tc.name, func(t *testing.T) { checkFixed(t, tc.body, tc.records, tc.notes) })
	}
	var doubling strings.Builder
	doubling.WriteString(`String s0 = "0123456789";`)
	for i := range 24 {
		fmt.Fprintf(&doubling, " String s%d = s%d + s%d;", i+1, i, i)
	}
	checkFixed(t, doubling.String()+at("s8"), 0, []string{"s8"}) // 2,560 bytes.
	checkFixed(t, doubling.String()+at("s9"), 1, nil)
	checkFixed(t, doubling.String()+at("s24"), 1, nil)
}
