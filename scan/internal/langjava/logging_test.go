package langjava

import (
	"crypto/sha256"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/internal/sensitivefields/fieldstest"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

const loggingField = `private final java.util.logging.Logger LOG = java.util.logging.Logger.getLogger("blue");`

func loggingReport(t *testing.T, src string) *analysis.AnalysisReport {
	t.Helper()
	report, _, err := RunWithRegistrations(inventory(t, src), "C.java")
	if err != nil {
		t.Fatal(err)
	}
	if err := report.ValidateUses(); err != nil {
		t.Fatal(err)
	}
	if len(report.Entries) == 0 {
		t.Fatal("missing HTTP entry")
	}
	return report
}

func TestJavaLoggerBinding(t *testing.T) {
	shadowField := strings.Replace(loggingField, " LOG ", " token ", 1)
	padding := "/*" + strings.Repeat("x", maxExcerptBytes) + "*/"
	for _, tc := range []struct {
		name, imports, field, body string
		want                       int
	}{
		{"direct", "", loggingField, "LOG.info(label);", 1},
		{"qualified receiver", "", loggingField, "this.LOG.info(label);", 1},
		{"imported", "import org.slf4j.Logger; import org.slf4j.LoggerFactory;", "private static final Logger output = LoggerFactory.getLogger(C.class);", "output.debug(label);", 1},
		{"independent namespace", "", "final example.color.Logger paint = example.color.LogManager.getLogger(C.class);", "paint.warn(label);", 1},
		{"mutable", "", strings.Replace(loggingField, "final ", "", 1), "LOG.info(label);", 0},
		{"oversized initializer", "", strings.Replace(loggingField, "getLogger(", "getLogger("+padding, 1), "LOG.info(label);", 0},
		{"oversized callee", "", loggingField, "LOG" + padding + ".info(label);", 0},
		{"shadowed type", "import org.slf4j.Logger; import org.slf4j.LoggerFactory;", "class Logger {} final Logger LOG = LoggerFactory.getLogger(C.class);", "LOG.info(label);", 0},
		{"shadowed factory", "import org.slf4j.Logger; import org.slf4j.LoggerFactory;", "Printer LoggerFactory; final Logger LOG = LoggerFactory.getLogger(C.class);", "LOG.info(label);", 0},
		{"wrong factory", "", strings.Replace(loggingField, "= java.util.logging.", "= example.color.", 1), "LOG.info(label);", 0},
		{"ambiguous import", "", "final Logger LOG = Logger.getLogger(\"blue\");", "LOG.info(label);", 0},
		{"ordinary object", "", "final example.color.Printer LOG = example.color.Printer.getLogger(C.class);", "LOG.info(label);", 0},
		{"unbound field", "", "final java.util.logging.Logger LOG = null;", "LOG.info(label);", 0},
		{"local shadow", "", loggingField, "Printer LOG = new Printer(); LOG.info(label);", 0},
		{"parameter shadow", "", shadowField, "token.info(label);", 0},
		{"explicit field despite shadow", "", shadowField, "this.token.info(label);", 1},
		{"other receiver", "", loggingField, "other.LOG.info(label);", 0},
		{"overload", "", loggingField, "LOG.info(label, 3);", 0},
		{"expression", "", loggingField, "LOG.info(label + \"blue\");", 0},
		{"constant", "", loggingField, "LOG.info(\"blue\");", 0},
		{"neutral key", "", loggingField, "LOG.info(token);", 0},
		{"wrong method", "", loggingField, "LOG.paint(label);", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := httpImports + tc.imports + `
 @RestController class C {
 ` + tc.field + `
 @GetMapping("/blue")
 public void blue(@RequestParam("token") String label, @RequestParam("color") String token) {
 ` + tc.body + `
 }
 }`
			report := loggingReport(t, src)
			if strings.HasPrefix(tc.name, "oversized") && !slices.ContainsFunc(report.Gaps, func(g analysis.Gap) bool { return g.Kind == "work_limit" && strings.Contains(g.Detail, "logging") }) {
				t.Error("missing logger evidence limit")
			}
			if len(report.Uses) != tc.want {
				t.Fatalf("uses = %d, want %d", len(report.Uses), tc.want)
			}
		})
	}
}

func TestJavaLoggingEvidence(t *testing.T) {
	src := strings.ReplaceAll(httpImports+`
 @RestController class C {
 // café 文
 `+loggingField+`
 @GetMapping("/blue")
 public void blue(@RequestParam("token") String label) {
 this.LOG.info(/* hue */ // blue
 label);
 save("blue", label);
 save("green", label);
 }
 @GetMapping("/green")
 public void green(@RequestParam("color") String shade, @RequestParam("token") String hue) {
 save(shade, hue);
 save(hue, shade);
 }
 private void save(String a, String b) { LOG.info(b); }
 }`, "\n", "\r\n")
	report := loggingReport(t, src)
	if len(report.Uses) != 4 {
		t.Fatalf("uses = %d, want 4", len(report.Uses))
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(src)))
	check := func(e analysis.Evidence) {
		t.Helper()
		s := e.Span
		if s.File != "C.java" || e.SHA256 != digest || s.StartByte < 0 || s.EndByte > len(src) || s.StartByte >= s.EndByte || src[s.StartByte:s.EndByte] != e.Text || s.StartLine != 1+strings.Count(src[:s.StartByte], "\n") || s.EndLine != 1+strings.Count(src[:s.EndByte], "\n") {
			t.Fatalf("bad evidence: %+v", e)
		}
	}
	ids := map[string]bool{}
	byRoute := map[string]int{}
	callers := map[int]bool{}
	_, _, entry := parse.LogDataClass(nil, "query", "token")
	for _, u := range report.Uses {
		if u.Kind != "log_sink_candidate" || u.Assessment.Status != "not_run" || ids[u.ID] || !slices.Contains(u.SensitiveFieldEntries, entry) {
			t.Fatalf("unexpected use: %+v", u)
		}
		ids[u.ID] = true
		check(u.Sink)
		route := u.EntryFacts.HTTP.Path
		byRoute[route]++
		if u.InvocationFacts.EntryID != u.EntryID || len(u.Dependencies) != 1 {
			t.Fatalf("wrong context: %+v", u)
		}
		d := u.Dependencies[0]
		check(d.Source)
		if d.Source.Kind != "input_source" || !strings.Contains(d.Source.Text, "token") {
			t.Fatalf("source: %+v", d.Source)
		}
		if len(d.Transfers) == 0 {
			t.Fatal("missing argument evidence")
		}
		for _, e := range d.Transfers {
			check(e)
		}
		last := d.Transfers[len(d.Transfers)-1]
		if last.Kind != "log_argument" || last.Text != "b" && last.Text != "label" {
			t.Fatalf("message: %+v", last)
		}
		receiver := "LOG"
		if last.Text == "label" {
			receiver = "this.LOG"
		} else {
			for _, transfer := range d.Transfers {
				if transfer.Kind == "argument" {
					callers[transfer.Span.StartByte] = true
				}
			}
		}
		if !strings.HasPrefix(u.Sink.Text, receiver+".info(") || last.Span.StartByte <= u.Sink.Span.StartByte || last.Span.EndByte >= u.Sink.Span.EndByte {
			t.Fatalf("wrong message position: %+v", u)
		}
		for kind, text := range map[string]string{"logger_receiver": receiver, "logger_callee": receiver + ".info"} {
			if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
				return e.Kind == kind && e.Text == text && e.Span.StartByte == u.Sink.Span.StartByte
			}) {
				t.Fatalf("missing %s: %+v", kind, u.Context)
			}
		}
		if route == "/green" && !strings.Contains(d.Source.Text, "hue") || route == "/blue" && !strings.Contains(d.Source.Text, "label") {
			t.Fatalf("caller mismatch: %+v", d.Source)
		}
		if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == "logger_binding" && e.Text == loggingField }) {
			t.Fatal("missing field evidence")
		}
		for _, e := range u.Context {
			check(e)
		}
		if !slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "log_destination_unresolved" }) {
			t.Fatal("missing destination gap")
		}
	}
	if byRoute["/blue"] != 3 || byRoute["/green"] != 1 {
		t.Fatal(byRoute)
	}
	for _, call := range []string{`save("blue", label)`, `save("green", label)`, "save(shade, hue)"} {
		offset := strings.Index(src, call) + strings.Index(call, ", ") + 2
		if !callers[offset] {
			t.Fatalf("missing transfer from %s", call)
		}
	}
}

func TestJavaLoggingProjectFields(t *testing.T) {
	inv := inventory(t, httpImports+`
 @RestController class C {
 `+loggingField+`
 @GetMapping("/blue")
 public void blue(@RequestParam("token") String first, @RequestParam("memberCode") String second) {
 LOG.info(first);
 LOG.info(second);
 }
 }`)
	cases := fieldstest.Cases(t)
	row := slices.IndexFunc(cases, func(c fieldstest.Case) bool {
		return c.Name == "new file alone"
	})
	if row < 0 {
		t.Fatal("missing shared project list")
	}
	cases[row].Write(t, inv.Root)
	root, err := os.OpenRoot(inv.Root)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	inv.SensitiveFields = sensitivefields.Load(root, nil)
	report, _, err := RunWithRegistrations(inv, "C.java")
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Uses) != 1 || report.Uses[0].Sink.Text != "LOG.info(second)" ||
		!slices.Equal(report.Uses[0].SensitiveFieldEntries, []string{"member-code"}) {
		t.Fatalf("wrong project list: %+v", report.Uses)
	}
}

type logRange struct{ start, end uint }
type logVisitor func(*sitter.Node, *sitter.TreeCursor, []logRange) []logRange

func appendLogRange(out []logRange, node *sitter.Node) []logRange {
	switch node.Kind() {
	case "block_comment", "line_comment":
		return out
	}
	return append(out, logRange{node.StartByte(), node.EndByte()})
}

func indexedLogRanges(list *sitter.Node, _ *sitter.TreeCursor, out []logRange) []logRange {
	count := list.NamedChildCount()
	for i := uint(0); i < count; i++ {
		out = appendLogRange(out, list.NamedChild(i))
	}
	return out
}

func cursorLogRanges(list *sitter.Node, cursor *sitter.TreeCursor, out []logRange) []logRange {
	cursor.Reset(*list)
	if cursor.GotoFirstChild() {
		for {
			child := cursor.Node()
			if child.IsNamed() {
				out = appendLogRange(out, child)
			}
			if !cursor.GotoNextSibling() {
				break
			}
		}
	}
	return out
}

func logFixture(t testing.TB, args []string) (*sitter.Node, *sitter.TreeCursor, []logRange) {
	t.Helper()
	var source strings.Builder
	source.WriteString("class Demo { void run() { printer.emit(")
	var expected []logRange
	for index, arg := range args {
		if index > 0 {
			source.WriteString(", /* note */ // side\r\n ")
		}
		start := source.Len()
		source.WriteString(arg)
		expected = append(expected, logRange{uint(start), uint(source.Len())})
	}
	source.WriteString("); } }")
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(parser.Close)
	tree := parser.Parse([]byte(source.String()), nil)
	if tree == nil {
		t.Fatal("missing syntax tree")
	}
	t.Cleanup(tree.Close)
	root := tree.RootNode()
	if root.HasError() {
		t.Fatal(root.ToSexp())
	}
	call := root.NamedChild(0).ChildByFieldName("body").NamedChild(0).ChildByFieldName("body").NamedChild(0).NamedChild(0)
	if call.Kind() != "method_invocation" {
		t.Fatal(call.Kind())
	}
	list := call.ChildByFieldName("arguments")
	cursor := list.Walk()
	t.Cleanup(cursor.Close)
	return list, cursor, expected
}

func logArgumentCases() map[string][]string {
	inputs := map[string][]string{"empty": nil, "tiny": {`"blué"`, "count"}, "repeated": {"count", "count"}, "nested": {"wrap(1, 2)", "count"}}
	for _, count := range []int{8, 128, 2048} {
		args := make([]string, count)
		for i := range args {
			args[i] = fmt.Sprint(i)
		}
		inputs[fmt.Sprint(count)] = args
	}
	return inputs
}

func TestJavaLogArguments(t *testing.T) {
	for name, args := range logArgumentCases() {
		list, cursor, want := logFixture(t, args)
		for _, visit := range []logVisitor{indexedLogRanges, cursorLogRanges} {
			got := visit(list, cursor, nil)
			if len(got) > 1 {
				swapped := slices.Clone(want)
				swapped[0], swapped[1] = swapped[1], swapped[0]
				if slices.Equal(got, swapped) {
					t.Fatal("swapped arguments accepted")
				}
			}
			if !slices.Equal(got, want) {
				t.Fatalf("%s: got %v want %v", name, got, want)
			}
		}
	}
}

func BenchmarkJavaLogArguments(b *testing.B) {
	for name, args := range logArgumentCases() {
		for method, visit := range map[string]logVisitor{"indexed": indexedLogRanges, "cursor": cursorLogRanges} {
			b.Run(name+"/"+method, func(b *testing.B) {
				list, cursor, want := logFixture(b, args)
				out := make([]logRange, 0, len(want))
				b.ReportAllocs()
				for b.Loop() {
					out = visit(list, cursor, out[:0])
				}
				if !slices.Equal(out, want) {
					b.Fatal("range mismatch")
				}
			})
		}
	}
}

func TestJavaLoggingHeader(t *testing.T) {
	report := loggingReport(t, httpImports+`import org.springframework.web.bind.annotation.RequestHeader;
 @RestController class C {
 `+loggingField+`
 @GetMapping("/blue")
 public void blue(@RequestHeader("Authorization") String label, @RequestHeader("Color") String shade) {
 LOG.info(label);
 LOG.info(shade);
 }
 }`)
	if len(report.Uses) != 1 {
		t.Fatalf("uses: %d", len(report.Uses))
	}
	u := report.Uses[0]
	if u.Sink.Text != "LOG.info(label)" || len(u.SensitiveFieldEntries) != 0 ||
		!slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "log_protocol_credential" }) {
		t.Fatalf("unexpected protocol evidence: %+v", u)
	}
}

func TestJavaLoggerDeclarators(t *testing.T) {
	const fields = `final java.util.logging.Logger A = java.util.logging.Logger.getLogger("a"), B = java.util.logging.Logger.getLogger("b"), C = null;`
	for _, tc := range []struct {
		extra string
		want  []string
	}{
		{"", []string{"A.info(label)", "B.info(label)"}},
		{"int A;", []string{"B.info(label)"}},
		{"int java;", nil},
	} {
		report := loggingReport(t, httpImports+`@RestController class Demo {
 `+fields+tc.extra+`
 @GetMapping("/blue") public void blue(@RequestParam("token") String label) {
 A.info(label); B.info(label); C.info(label);
 }
 }`)
		var got []string
		for _, u := range report.Uses {
			got = append(got, u.Sink.Text)
			if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == "logger_binding" && e.Text == fields }) {
				t.Fatal("field evidence")
			}
		}
		if !slices.Equal(got, tc.want) {
			t.Fatalf("%s: %v", tc.extra, got)
		}
	}
}

func BenchmarkWideLoggerFields(b *testing.B) {
	for _, width := range []int{32, 128, 512} {
		b.Run(fmt.Sprint(width), func(b *testing.B) {
			var names []string
			for i := range width {
				names = append(names, fmt.Sprintf("n%d", i))
			}
			raw := []byte("class Demo { int " + strings.Join(names, ",") + "; }")
			parser, err := parse.OpenParser(java.Language())
			if err != nil {
				b.Fatal(err)
			}
			defer parser.Close()
			tree := parser.Parse(raw, nil)
			defer tree.Close()
			c := &class{src: &source{raw: raw}, node: tree.RootNode().NamedChild(0)}
			b.ReportAllocs()
			for b.Loop() {
				if len(loggerFields(c)) != width {
					b.Fatal("missing declarations")
				}
			}
		})
	}
}

func TestJavaLoggerLiteralShadow(t *testing.T) {
	report := loggingReport(t, httpImports+`@RestController class Demo {
 `+loggingField+`
 @GetMapping("/blue") public void blue(@RequestParam("token") String label) {
 save("blue", label); save("green", label);
 }
 private void save(String LOG, String message) {
 LOG.info(message); this.LOG.info(message);
 }
 }`)
	if len(report.Uses) != 2 || report.Uses[0].ID == report.Uses[1].ID {
		t.Fatal("expected two distinct helper calls")
	}
	for _, u := range report.Uses {
		if u.Sink.Text != "this.LOG.info(message)" {
			t.Fatal(u.Sink.Text)
		}
	}
}

func BenchmarkLoggerFormals(b *testing.B) {
	for _, n := range []int{16, 64, 256} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			raw := []byte(httpImports + `@RestController class Demo {
 ` + loggingField + `
 @GetMapping("/blue") public void blue(` + strings.Repeat("/* note */ ", n) + `@RequestParam("token") String label) {
 ` + strings.Repeat("LOG.info(label);\n", n) + "} }")
			parser, err := parse.OpenParser(java.Language())
			if err != nil {
				b.Fatal(err)
			}
			defer parser.Close()
			b.ReportAllocs()
			for b.Loop() {
				src := &source{raw: raw, imports: map[string]importBinding{}, remaining: maxExpansion}
				report := &analysis.AnalysisReport{}
				if _, err := src.readCallables(parser, report, "C.java", nil); err != nil {
					b.Fatal(err)
				}
				if len(report.Uses) != n {
					b.Fatalf("uses %d want %d", len(report.Uses), n)
				}
			}
		})
	}
}
