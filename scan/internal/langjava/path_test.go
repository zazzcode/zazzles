package langjava

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

const pathImports = `import java.nio.file.Files;
import java.nio.file.Path;
`

const pathHandler = httpImports + `import org.springframework.web.bind.annotation.RequestHeader;
@RestController class C {
 private final demo.Logger LOG = demo.Logger.getLogger("blue");
 @GetMapping("/file")
 public void show(@RequestParam("token") String note, @RequestHeader("item") String résumé) throws java.io.IOException {
 LOG.info(note);
`

func TestJavaPathOperand(t *testing.T) {
	for _, tc := range []struct {
		name, imports, body, helper, sink, operand string
		transfers                                  []string
	}{
		{"imported", pathImports, "Files.readString(Path.of(résumé));", "", "Files.readString(Path.of(résumé))", "Path.of(résumé)", []string{"résumé"}},
		{"qualified", "", "java.nio.file.Files.readString(java.nio.file.Path.of(résumé));", "", "java.nio.file.Files.readString(java.nio.file.Path.of(résumé))", "java.nio.file.Path.of(résumé)", []string{"résumé"}},
		{"renamed helper", "import java.nio.file.Path;", "openBook(note, résumé);", `private void openBook(String ignored, String title) throws java.io.IOException {
 java.nio.file.Files.readString(/* outer */ Path.of(/* inner */ title));
 }`, "java.nio.file.Files.readString(/* outer */ Path.of(/* inner */ title))", "Path.of(/* inner */ title)", []string{"résumé", "String title", "title"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := tc.imports + pathHandler + tc.body + "}" + tc.helper + "}"
			report := loggingReport(t, src)
			if len(report.Uses) != 2 {
				t.Fatalf("got %d uses, want logging and path, gaps %v", len(report.Uses), report.Gaps)
			}
			log, use := report.Uses[0], report.Uses[1]
			if log.Kind != "log_sink_candidate" || log.Dependencies[0].Source.Text != `@RequestParam("token") String note` ||
				use.Kind != "path_traversal_candidate" || use.EntryID != log.EntryID || use.InvocationContextID != log.InvocationContextID ||
				use.CallableFacts == nil || use.CallableFacts.Name != "show" || use.EntryFacts == nil || use.EntryFacts.Kind != "http" {
				t.Fatal("wrong caller or query source")
			}
			facts := use.Path
			if facts == nil || facts.ContractID != analysispacks.JavaReadStringContract || use.APIModel == nil || use.APIModel.ID != facts.ContractID ||
				facts.Operation != "Files.readString" || facts.Platform != "posix" || facts.Role != "read" || len(facts.Paths) != 1 || len(facts.Operands) != 1 || len(use.Dependencies) != 1 {
				t.Fatalf("wrong path facts: %+v", facts)
			}
			if err := facts.Validate(len(use.Dependencies), len(use.Context)); err != nil {
				t.Fatal(err)
			}
			flow, operand, dep := facts.Paths[0], facts.Operands[0], use.Dependencies[0]
			if flow.Dependency != 0 || flow.Operand != analysis.PathSlotFile || flow.Protection != "raw" || !slices.Equal(flow.Transforms, []string{analysis.PathTransformPathObject}) ||
				operand.Slot != flow.Operand || !operand.Dynamic || !slices.Equal(operand.Dependencies, []int{0}) || len(operand.Context) != 1 || dep.SinkSlot != flow.Operand {
				t.Fatal("wrong file operand or flow")
			}
			check := func(e analysis.Evidence, want string) {
				t.Helper()
				if e.Text != want || src[e.Span.StartByte:e.Span.EndByte] != want || e.SHA256 != report.Files[0].SHA256 {
					t.Fatalf("got %q at %+v, want %q", e.Text, e.Span, want)
				}
			}
			check(use.Sink, tc.sink)
			check(use.Context[operand.Context[0]], tc.operand)
			check(dep.Source, `@RequestHeader("item") String résumé`)
			if len(dep.Transfers) != len(tc.transfers) {
				t.Fatalf("transfers %v", dep.Transfers)
			}
			end := dep.Source.Span.EndByte
			for i, transfer := range dep.Transfers {
				check(transfer, tc.transfers[i])
				if transfer.Span.StartByte < end {
					t.Fatal("incorrect transfer order")
				}
				end = transfer.Span.EndByte
			}
			c := use.Completeness
			if c == nil || c.ClaimKind != "path_traversal" || len(c.Blockers) != 0 {
				t.Fatalf("completeness %+v", c)
			}
			for _, role := range []string{"input_source", "sink_binding", "invoked_callable", "control_flow", "path_operands"} {
				if !slices.Contains(c.Required, role) || len(c.Evidence[role]) == 0 {
					t.Errorf("missing %s", role)
				}
			}
			if len(c.Evidence["sink_binding"]) != 2 || len(c.Evidence["java_import"]) != strings.Count(tc.imports, "import ") {
				t.Fatal("missing qualifier evidence")
			}
			check(c.Evidence["invoked_callable"][0], `@GetMapping("/file")
 public void show(@RequestParam("token") String note, @RequestHeader("item") String résumé)`)
			if tc.helper != "" {
				if !strings.Contains(use.Sink.Text, "/*") || strings.Contains(use.Sink.ModelText, "/*") || !strings.Contains(use.Sink.ModelText, "title") {
					t.Fatal("missing comment projection")
				}
				check(c.Evidence["helper_call"][0], "openBook(note, résumé)")
				check(c.Evidence["helper_signature"][0], "private void openBook(String ignored, String title)")
			}
		})
	}
}

func TestJavaPathBindings(t *testing.T) {
	const read = "Files.readString(Path.of(résumé));"
	const qualified = "java.nio.file.Files.readString(java.nio.file.Path.of(résumé));"
	const helper = "private void open(String title) throws java.io.IOException { Files.readString(Path.of(title)); LOG.info(title); }"
	for _, tc := range []struct {
		name, imports, change, body, members string
	}{
		{"wildcard", "import java.nio.file.*;", "", read, ""},
		{"unrelated reader", "import example.Files; import java.nio.file.Path;", "", read, ""},
		{"unrelated constructor", "import java.nio.file.Files; import example.Path;", "", read, ""},
		{"conflicting import", pathImports + "import example.Path;", "", read, ""},
		{"static field", pathImports + "import static demo.Library.Files;", "", read, ""},
		{"static wildcard", pathImports + "import static demo.Library.*;", "", read, ""},
		{"static wildcard qualified", "import static demo.Library.*;", "", qualified, ""},
		{"unicode preprocessing", pathImports + "// \\u000a\n", "", read, ""},
		{"static java", "import static demo.Library.java;", "", qualified, ""},
		{"top-level type", pathImports + "class Path {}", "", read, ""},
		{"member type", pathImports, "", read, "class Files {}"},
		{"field", pathImports, "", read, "Reader other, Files;"},
		{"field qualified", "", "", qualified, "Object java;"},
		{"wildcard and explicit", pathImports + "import demo.*;", "", read, ""},
		{"inner field", pathImports, "", read, "Builder Path;"},
		{"parameter", pathImports, "show(@RequestParam(\"flag\") String Files, ", read, ""},
		{"inner parameter", pathImports, "show(@RequestParam(\"flag\") String Path, ", read, ""},
		{"parameter qualified", "", "show(@RequestParam(\"flag\") String java, ", qualified, ""},
		{"helper parameter", pathImports, "", "open(résumé);", strings.ReplaceAll(helper, "title", "Path")},
		{"class variable", pathImports, "class C<Path>", read, ""},
		{"method variable", pathImports, "public <Files> void show(", read, ""},
		{"type variable qualified", "", "class C<java>", qualified, ""},
		{"inherited field", pathImports, "class C extends Reader", read, ""},
		{"inherited interface", pathImports, "class C implements Reader", read, ""},
		{"second outer argument", pathImports, "", "Files.readString(Path.of(résumé), encoding);", ""},
		{"second inner argument", pathImports, "", "Files.readString(Path.of(résumé, note));", ""},
		{"outer type arguments", pathImports, "", "Files.<String>readString(Path.of(résumé));", ""},
		{"inner type arguments", pathImports, "", "Files.readString(Path.<String>of(résumé));", ""},
		{"unknown source", pathImports, "", "Files.readString(Path.of(alias));", ""},
		{"unknown constructor", pathImports, "", "Files.readString(Builder.of(résumé));", ""},
		{"other receiver", pathImports, "", "this.Files.readString(Path.of(résumé));", ""},
		{"unqualified call", pathImports, "", "readString(Path.of(résumé));", ""},
		{"expression", pathImports, "", "Files.readString(Path.of(résumé + note));", ""},
		{"local declaration", pathImports, "", "Reader Files = other;" + read, ""},
		{"helper argument limit", pathImports, "", "open(" + strings.Repeat("note,", maxArguments) + "résumé);", helper},
		{"helper overload", pathImports, "", "open(résumé);", helper + "private void open(Object other){}"},
		{"helper type", pathImports, "", "open(résumé);", strings.Replace(helper, "String title", "Object title", 1)},
		{"helper type variable", pathImports, "", "open(résumé);", strings.Replace(helper, "private void", "private <Path> void", 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prefix := pathHandler
			if tc.change != "" {
				switch {
				case strings.HasPrefix(tc.change, "class"):
					prefix = strings.Replace(prefix, "class C", tc.change, 1)
				case strings.HasPrefix(tc.change, "public"):
					prefix = strings.Replace(prefix, "public void show(", tc.change, 1)
				default:
					prefix = strings.Replace(prefix, "show(", tc.change, 1)
				}
			}
			r := loggingReport(t, tc.imports+prefix+tc.body+"LOG.info(note); }"+tc.members+"}")
			if len(r.Uses) == 0 || r.Uses[0].Kind != "log_sink_candidate" {
				t.Fatal("missing preceding log")
			}
			for _, u := range r.Uses {
				if u.Kind != "log_sink_candidate" {
					t.Fatalf("unverified read recorded at %s", u.Sink.Text)
				}
			}
			if !strings.HasPrefix(tc.body, "open(") && len(r.Uses) != 1 {
				t.Fatal("continued after an unproved operation")
			}
			if strings.Contains(tc.body, "readString") && tc.name != "local declaration" && !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool { return g.Kind == "java_path_unresolved" }) {
				t.Fatalf("missing unresolved gap: %v", r.Gaps)
			}
		})
	}
}

func TestJavaPathStringBinding(t *testing.T) {
	for _, src := range []string{
		"import demo.String;" + pathImports + pathHandler + "Files.readString(Path.of(résumé)); }}",
		pathImports + strings.Replace(pathHandler, "class C", "class C<String>", 1) + "Files.readString(Path.of(résumé)); }}",
		pathImports + strings.Replace(pathHandler, "public void show", "public <String> void show", 1) + "Files.readString(Path.of(résumé)); }}",
		pathImports + strings.Replace(pathHandler, "String résumé", "String[] résumé", 1) + "Files.readString(Path.of(résumé)); }}",
	} {
		r := httpReport(t, src)
		_, unread := splitUnread(r.Gaps)
		if len(r.Entries) != 1 || slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Kind == "path_traversal_candidate" }) || !slices.ContainsFunc(unread, func(g analysis.Gap) bool {
			return strings.HasSuffix(src[g.At.StartByte:g.At.EndByte], " résumé")
		}) || slices.ContainsFunc(r.InvocationContexts[0].Inputs, func(in analysis.InputBinding) bool { return in.Parameter == "résumé" }) {
			t.Fatalf("unproved String parameter became an HTTP source: %d entries, %d uses, gaps %v", len(r.Entries), len(r.Uses), r.Gaps)
		}
	}
}

func TestJavaPathRepeatedHelper(t *testing.T) {
	r := loggingReport(t, pathImports+pathHandler+`fetch(résumé); fetch(résumé); }
private void fetch(String file) throws java.io.IOException { Files.readString(Path.of(file)); }
}`)
	if len(r.Uses) != 3 {
		t.Fatalf("got %d uses", len(r.Uses))
	}
	a, b := r.Uses[1], r.Uses[2]
	if a.ID == b.ID || a.Sink != b.Sink || a.InvocationContextID != b.InvocationContextID ||
		a.Dependencies[0].Transfers[0].Span.StartByte >= b.Dependencies[0].Transfers[0].Span.StartByte {
		t.Fatal("lost individual helper call sites")
	}
}

func TestJavaPathFixed(t *testing.T) {
	for _, body := range []string{
		`Files.readString(Path.of("fixed")); LOG.info(note); }`,
		`save("fixed", note); } private void save(String title, String note) throws java.io.IOException { Files.readString(Path.of(title)); LOG.info(note); }`,
	} {
		r := loggingReport(t, pathImports+pathHandler+body+"}")
		if len(r.Uses) != 2 || len(r.Gaps) != 0 {
			t.Fatalf("%s: got %d uses, gaps %v", body, len(r.Uses), r.Gaps)
		}
		for _, u := range r.Uses {
			if u.Kind != "log_sink_candidate" {
				t.Fatal("fixed literal has a request source")
			}
		}
	}
}

func TestJavaPathEvidenceLimit(t *testing.T) {
	padding := "/*" + strings.Repeat("x", maxExcerptBytes) + "*/"
	for _, tc := range []struct{ name, imports, body string }{
		{"outer", pathImports, "Files.readString(" + padding + "Path.of(résumé));"},
		{"inner", pathImports, "Files.readString(Path.of(" + padding + "résumé));"},
		{"import", strings.Replace(pathImports, "import ", "import "+padding, 1), "Files.readString(Path.of(résumé));"},
		{"helper call", pathImports, "open(" + padding + "résumé); } private void open(String label) throws java.io.IOException { Files.readString(Path.of(label));"},
		{"helper signature", pathImports, "open(résumé); } private void open(" + padding + "String label) throws java.io.IOException { Files.readString(Path.of(label));"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := loggingReport(t, tc.imports+pathHandler+tc.body+"LOG.info(note); }}")
			r.Gaps = withoutCallUnread(r.Gaps)
			if len(r.Uses) != 1 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "work_limit" {
				t.Fatalf("uses %d gaps %v", len(r.Uses), r.Gaps)
			}
		})
	}
	wide := strings.Replace(pathHandler, "public void", padding+" public void", 1)
	r := loggingReport(t, pathImports+wide+"Files.readString(Path.of(résumé)); LOG.info(note); }}")
	r.Gaps = withoutCallUnread(r.Gaps)
	if len(r.Uses) != 1 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "work_limit" {
		t.Fatal("missing handler evidence limit")
	}
	r = httpReport(t, pathImports+pathHandler+"Files.readString(Path.of(résumé); }}")
	if len(r.Uses) != 0 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "java_syntax_error" {
		t.Fatalf("malformed Java: uses %d gaps %v", len(r.Uses), r.Gaps)
	}
}

func TestJavaPathExpansion(t *testing.T) {
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	raw := []byte(pathImports + pathHandler + strings.Repeat("Files.readString(Path.of(résumé));", 3) + "LOG.info(note); }}")
	s := source{raw: raw, imports: map[string]importBinding{}, remaining: 1}
	out := &analysis.AnalysisReport{}
	s.readCallables(parser, out, "C.java", nil)
	if len(out.Uses) != 1 || out.Uses[0].Kind != "log_sink_candidate" || len(out.Gaps) != 1 || out.Gaps[0].Kind != "work_limit" || s.remaining >= 0 {
		t.Fatalf("uses %d gaps %v remaining %d", len(out.Uses), out.Gaps, s.remaining)
	}
}

func BenchmarkJavaPathRepeated(b *testing.B) {
	for _, n := range []int{1, 32, 128} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			raw := []byte(pathImports + pathHandler + strings.Repeat("fetch(résumé);", n) + `} private void fetch(String item) throws java.io.IOException { Files.readString(Path.of(item)); }}`)
			parser, err := parse.OpenParser(java.Language())
			if err != nil {
				b.Fatal(err)
			}
			defer parser.Close()
			b.ReportAllocs()
			for b.Loop() {
				s := source{raw: raw, imports: map[string]importBinding{}, remaining: maxExpansion}
				out := &analysis.AnalysisReport{}
				s.readCallables(parser, out, "C.java", nil)
				if len(out.Uses) != n+1 {
					b.Fatalf("uses %d want %d", len(out.Uses), n+1)
				}
				b.ReportMetric(float64(maxExpansion-s.remaining), "nodes/op")
			}
		})
	}
}

func TestJavaPathPreservesLogging(t *testing.T) {
	const unchanged = "Java analysis is partial. It covers annotated HTTP handlers and selected logging calls, directly or through one same-class helper."
	r := loggingReport(t, pathImports+pathHandler+"}}")
	if len(r.Uses) != 1 || !slices.Equal(r.Limitations, []string{unchanged}) {
		t.Fatalf("logging-only report changed: %v", r.Limitations)
	}
}

func TestJavaPathLateLog(t *testing.T) {
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	// The original helper traversal fits. Repeating the read does not.
	src := pathImports + pathHandler + strings.Repeat("fetch(résumé);", 4000) +
		"LOG.info(note); } private void fetch(String item) throws java.io.IOException { Files.readString(Path.of(item)); } }"
	s := source{raw: []byte(src), imports: map[string]importBinding{}, remaining: maxExpansion}
	out := &analysis.AnalysisReport{}
	s.readCallables(parser, out, "C.java", nil)
	if len(out.Gaps) != 1 || out.Gaps[0].Kind != "work_limit" || len(out.Uses) < 3 {
		t.Fatalf("expected partial reads and a limit gap, got %d uses, gaps %v", len(out.Uses), out.Gaps)
	}
	first, last := out.Uses[0], out.Uses[len(out.Uses)-1]
	if first.Kind != "log_sink_candidate" || last.Kind != "log_sink_candidate" || last.Sink.Span.StartByte != strings.LastIndex(src, "LOG.info") || out.Uses[1].Path == nil {
		t.Fatalf("lost logging around read expansion: %s, %s (%d uses)", first.Kind, last.Kind, len(out.Uses))
	}
}

func TestJavaPathRepeatedPrior(t *testing.T) {
	const read = "Files.readString(Path.of(résumé));"
	const count = 32
	pad := strings.Repeat("/*x*/", 256)
	for _, earlier := range []string{"résumé." + pad + "trim();", "résumé.trim(" + pad + ");"} {
		r := loggingReport(t, pathImports+pathHandler+earlier+strings.Repeat(read, count)+"}}")
		if len(r.Uses) != count+1 || r.Uses[0].Kind != "log_sink_candidate" {
			t.Fatalf("expected a log and %d reads, got %d uses", count, len(r.Uses))
		}
		for _, u := range r.Uses[1:] {
			if u.Path == nil || len(u.Path.Paths) != 1 || u.Path.Paths[0].Protection != "unknown" || u.Completeness == nil {
				t.Fatal("repeated read lost the effect of the earlier call")
			}
			control := u.Completeness.Evidence["control_flow"]
			for kind, want := range map[string]string{"prior_method": "trim", "prior_input": "résumé"} {
				if !slices.ContainsFunc(control, func(e analysis.Evidence) bool { return e.Kind == kind && e.Text == want }) {
					t.Fatalf("missing %s in %v", kind, control)
				}
			}
			for _, kind := range []string{"java_path_prior_call", "work_limit"} {
				if !slices.ContainsFunc(u.Completeness.Blockers, func(g analysis.Gap) bool { return g.Kind == kind }) {
					t.Fatalf("missing %s in %v", kind, u.Completeness.Blockers)
				}
			}
		}
	}
}
