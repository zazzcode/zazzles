package langjava

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

const commandImports = httpImports + "import java.lang.Runtime;\n"
const commandHandler = `@RestController class C {
 @GetMapping("/view") public void show(@RequestParam("a") String résumé, @RequestParam("b") String item) throws java.io.IOException {
`

func TestJavaCommandVector(t *testing.T) {
	const first = `Runtime.getRuntime().exec(new String[]{/* café */ résumé, "fixed"})`
	const second = `java.lang.Runtime.getRuntime().exec(new java.lang.String[] {"fixed", item, résumé,})`
	src := commandImports + commandHandler + first + ";" + second + ";}}"
	r := loggingReport(t, src)
	if len(r.Uses) != 2 {
		t.Fatalf("uses %d gaps %v", len(r.Uses), r.Gaps)
	}
	for i, u := range r.Uses {
		facts := u.Command
		if u.Kind != "command_execution_candidate" || facts == nil || facts.ContractID != analysispacks.JavaRuntimeContract || u.APIModel == nil || u.APIModel.ID != facts.ContractID || facts.Operation != "Runtime.exec" || facts.Platform != "posix" || facts.APIShellMode != "disabled" || facts.ArgvShape != "literal_list" || u.EntryID != r.InvocationContexts[0].EntryID || u.InvocationContextID != r.InvocationContexts[0].ID || u.CallableFacts == nil || u.CallableFacts.Name != "show" {
			t.Fatalf("wrong invocation %+v", u)
		}
		if err := facts.Validate(len(u.Dependencies), len(u.Context)); err != nil {
			t.Fatal(err)
		}
		check := func(e analysis.Evidence, want string) {
			t.Helper()
			if e.Text != want || src[e.Span.StartByte:e.Span.EndByte] != want || e.SHA256 != r.Files[0].SHA256 {
				t.Fatalf("evidence %+v want %q", e, want)
			}
		}
		check(u.Sink, []string{first, second}[i])
		if i == 0 && (u.Sink.ModelText == "" || strings.Contains(u.Sink.ModelText, "café")) {
			t.Fatal("comment exposed")
		}
		for _, role := range u.Completeness.Required {
			if len(u.Completeness.Evidence[role]) == 0 {
				t.Fatal("missing", role)
			}
		}
		want := [][]string{{"résumé", `"fixed"`}, {`"fixed"`, "item", "résumé"}}[i]
		if len(facts.Operands) != len(want) || len(facts.Paths) != i+1 || len(u.Dependencies) != i+1 {
			t.Fatal("wrong vector counts")
		}
		for j, op := range facts.Operands {
			slot := []string{"executable", "argument:1", "argument:2"}[j]
			if op.Slot != slot || len(op.Context) != 1 {
				t.Fatal(op)
			}
			check(u.Context[op.Context[0]], want[j])
			if want[j] == `"fixed"` {
				if op.Dynamic || op.Constant != "fixed" || len(op.Dependencies) != 0 {
					t.Fatal(op)
				}
				continue
			}
			index := j - i
			path, dep := facts.Paths[index], u.Dependencies[index]
			if !op.Dynamic || !slices.Equal(op.Dependencies, []int{index}) || dep.SinkSlot != slot || path.Operand != slot || path.Dependency != index || len(dep.Transfers) != 1 {
				t.Fatal(op, path, dep)
			}
			check(dep.Transfers[0], want[j])
			check(dep.Source, map[string]string{"item": `@RequestParam("b") String item`, "résumé": `@RequestParam("a") String résumé`}[want[j]])
		}
	}
}

func TestJavaCommandHelper(t *testing.T) {
	const helper = `private void forward(String x, String y) throws java.io.IOException {
 Runtime.getRuntime().exec(new String[]{y,x});
 }`
	const body = `forward(item,résumé); forward(résumé,item); forward(item,"fixed");`
	for _, src := range []string{commandImports + commandHandler + body + "}" + helper + "}", commandImports + strings.Replace(commandHandler, "class C {", "class C {"+helper, 1) + body + "}}"} {
		r := loggingReport(t, src)
		if len(r.Uses) != 3 {
			t.Fatal(len(r.Uses), r.Gaps)
		}
		seen := map[string]bool{}
		for i, u := range r.Uses {
			if seen[u.ID] || u.InvocationContextID != r.InvocationContexts[0].ID || u.CallableFacts.Name != "show" {
				t.Fatal("caller identity", u.ID)
			}
			seen[u.ID] = true
			want := [][]string{{"résumé", "item"}, {"item", "résumé"}, {"item"}}[i]
			if len(u.Dependencies) != len(want) {
				t.Fatal(u.Dependencies)
			}
			for j, d := range u.Dependencies {
				formal := []string{"y", "x"}[j]
				if i == 2 {
					formal = "x"
				}
				if !strings.HasSuffix(d.Source.Text, " "+want[j]) || len(d.Transfers) != 3 || d.Transfers[0].Text != want[j] || d.Transfers[1].Text != "String "+formal || d.Transfers[2].Text != formal {
					t.Fatal(d)
				}
			}
			if i == 2 && (len(u.Command.Operands[0].Context) != 2 || u.Context[u.Command.Operands[0].Context[1]].Text != `"fixed"`) {
				t.Fatal("missing fixed actual")
			}
			if i == 2 && (u.Command.Operands[0].Constant != "fixed" || u.Command.Operands[0].Dynamic || u.Dependencies[0].SinkSlot != "argument:1") {
				t.Fatal(u.Command)
			}
		}
	}
}

func TestJavaCommandLimits(t *testing.T) {
	const call = `Runtime.getRuntime().exec(new String[]{résumé})`
	for _, tc := range []struct {
		name, body, member string
		uses, gaps         int
	}{
		{"constant", `Runtime.getRuntime().exec(new String[]{"fixed"});` + call + ";", "", 1, 0},
		{"unrelated ordinary", `sender.exec(item); Runtime.getRuntime().exec(new String[]{résumé});`, "", 1, 0},

		{"array type", `Runtime.getRuntime().exec(new Object[]{item});`, "", 0, 1},
		{"multidimensional", `Runtime.getRuntime().exec(new String[][]{{item}});`, "", 0, 1},
		{"dimension", `Runtime.getRuntime().exec(new String[1]);`, "", 0, 1},
		{"escaped", `Runtime.getRuntime().exec(new String[]{"fixed\t",item});`, "", 0, 1},
		{"getter", `Runtime.getRuntime(item).exec(new String[]{item});`, "", 0, 2},
		{"builder", `new ProcessBuilder(item);`, "", 0, 0},
		{"other", `Tool.getRuntime().exec(new String[]{item});`, "", 0, 1},
		{"shadowed", call + ";", "class Runtime {}", 0, 1},
		{"field", call + ";", "Object Runtime;", 0, 1},
		{"package field", `java.lang.Runtime.getRuntime().exec(new String[]{item});`, "Object java;", 0, 1},
		{"missing", `Runtime.getRuntime().exec(new String[]{item,other()});`, "", 0, 1},
		{"empty", `Runtime.getRuntime().exec(new String[]{});`, "", 0, 1},
		{"overload", `Runtime.getRuntime().exec(new String[]{item},null);`, "", 0, 1},
		{"string", `Runtime.getRuntime().exec(item);`, "", 0, 1},
		{"arity", `Runtime.getRuntime().exec(new String[]{` + strings.Repeat("item,", maxArguments-1) + "item});", "", 1, 0},
		{"overflow", `Runtime.getRuntime().exec(new String[]{` + strings.Repeat("item,", maxArguments) + "item});", "", 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := loggingReport(t, commandImports+commandHandler+tc.body+"}"+tc.member+"}")
			if tc.name == "overflow" && (len(r.Gaps) != 1 || r.Gaps[0].Kind != "work_limit") {
				t.Fatalf("missing vector limit: %v", r.Gaps)
			}
			if len(r.Uses) != tc.uses || len(r.Gaps) != tc.gaps {
				t.Fatal(len(r.Uses), r.Gaps)
			}
		})
	}
}

func TestJavaCommandArrayShape(t *testing.T) {
	for _, receiver := range []string{"alpha", "beta", "invented"} {
		raw := []byte(receiver + `.send(new String[]{one, /* note */ "two", three,});`)
		parser := sitter.NewParser()
		defer parser.Close()
		if err := parser.SetLanguage(sitter.NewLanguage(java.Language())); err != nil {
			t.Fatal(err)
		}
		tree := parser.Parse(raw, nil)
		defer tree.Close()
		call := tree.RootNode().NamedChild(0).NamedChild(0)
		s := source{raw: raw}
		typ, items := commandArray(call)
		if s.text(typ) != "String" || len(items) != 3 || s.text(items[0]) != "one" || s.text(items[1]) != `"two"` || s.text(items[2]) != "three" {
			t.Fatal(receiver, "wrong positions")
		}
	}
}

func TestJavaCommandPrior(t *testing.T) {
	const launch = `Runtime.getRuntime().exec(new String[]{résumé,item,résumé});`
	const helper = `private void forward(String résumé, String item) throws java.io.IOException {` + launch + `}`
	for _, tc := range []struct {
		name, handler, earlier, body, methods string
		blocked                               bool
	}{
		{"same query", strings.Replace(commandHandler, `"b"`, `"a"`, 1), "check(item);", launch, "", true},
		{"other query", commandHandler, "check(item);", launch, "", false},
		{"same header through helper", strings.ReplaceAll(strings.Replace(commandHandler, `"b"`, `"A"`, 1), "@RequestParam", "@org.springframework.web.bind.annotation.RequestHeader"), "check(item);", "forward(résumé,item);", helper, true},
		{"oversized prior", commandHandler, "check(/*" + strings.Repeat("x", maxExcerptBytes) + "*/item);", "forward(résumé,item);", helper, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := loggingReport(t, commandImports+tc.handler+tc.earlier+tc.body+"}"+tc.methods+"}")
			if len(r.Uses) != 1 {
				t.Fatal(len(r.Uses), r.Gaps)
			}
			u := r.Uses[0]
			for i, path := range u.Command.Paths {
				want := "raw"
				if i == 1 || tc.blocked {
					want = "unknown"
				}
				if path.Protection != want {
					t.Fatal(path)
				}
			}
			if len(u.Completeness.Blockers) == 0 || u.Completeness.Blockers[0].Kind != "java_command_prior_call" {
				t.Fatal(u.Completeness.Blockers)
			}
			control := u.Completeness.Evidence["control_flow"]
			if control[len(control)-1].Text != u.Sink.Text {
				t.Fatal(control)
			}
			if tc.name == "oversized prior" {
				if len(u.Completeness.Blockers) != 2 || u.Completeness.Blockers[1].Kind != "work_limit" || control[0].Text != "item" || control[1].Text != "check" {
					t.Fatal(control, u.Completeness.Blockers)
				}
			} else if control[0].Text != "check(item)" {
				t.Fatal(control)
			}
		})
	}
}

func TestJavaCommandPriorSpans(t *testing.T) {
	pad := "/*" + strings.Repeat("x", maxExcerptBytes) + "*/"
	for _, tc := range []struct {
		name, earlier, items   string
		calls, inputs, methods int
	}{
		{"repeated", "check(item);", "item,item,item", 1, 0, 0},
		{"shared call", "check(item,résumé);", "item,résumé,item", 1, 0, 0},
		{"distinct calls", "check(item);check(résumé);", "item,résumé,item", 2, 0, 0},
		{"oversized repeated", "check(" + pad + "item);", "item,item,item", 0, 1, 1},
		{"oversized shared", "check(" + pad + "item,résumé);", "item,résumé,item", 0, 2, 1},
		{"oversized distinct", "check(" + pad + "item);check(" + pad + "résumé);", "item,résumé,item", 0, 2, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := commandImports + commandHandler + tc.earlier + "Runtime.getRuntime().exec(new String[]{" + tc.items + "});}}"
			r := loggingReport(t, src)
			if len(r.Uses) != 1 {
				t.Fatal(r.Uses, r.Gaps)
			}
			u := r.Uses[0]
			if len(u.Command.Paths) != 3 || len(u.Dependencies) != 3 {
				t.Fatal(u.Command.Paths, u.Dependencies)
			}
			for i, path := range u.Command.Paths {
				if path.Protection != "unknown" || path.Dependency != i || path.Reason == "" {
					t.Fatal(path)
				}
			}
			for role, evidence := range map[string][]analysis.Evidence{"Context": u.Context, "control_flow": u.Completeness.Evidence["control_flow"]} {
				counts := map[string]int{}
				seen := map[analysis.Span]bool{}
				for _, e := range evidence {
					if !strings.HasPrefix(e.Kind, "prior_") {
						continue
					}
					if seen[e.Span] || src[e.Span.StartByte:e.Span.EndByte] != e.Text {
						t.Errorf("%s duplicate or invalid witness %+v", role, e)
					}
					seen[e.Span] = true
					counts[e.Kind]++
				}
				if counts["prior_call"] != tc.calls || counts["prior_input"] != tc.inputs || counts["prior_method"] != tc.methods {
					t.Errorf("%s got %v", role, counts)
				}
			}
		})
	}
}

func TestJavaCommandReceiver(t *testing.T) {
	const call = `Runtime.getRuntime().exec(new String[]{item});`
	for _, tc := range []struct{ name, imports, handler, body string }{
		{"implicit", httpImports, commandHandler, call},
		{"wildcard", commandImports + "import other.*;", commandHandler, call},
		{"static import", httpImports + "import static other.Runtime;", commandHandler, call},
		{"ambiguous", commandImports + "import other.Runtime;", commandHandler, call},
		{"formal", commandImports, strings.Replace(commandHandler, "résumé", "Runtime", 1), call},
		{"type parameter", commandImports, strings.Replace(commandHandler, "class C", "class C<Runtime>", 1), call},
		{"inherited", commandImports, strings.Replace(commandHandler, "class C", "class C extends Other", 1), call},
		{"unicode escape", commandImports, commandHandler, `/* \u0041 */` + call},
		{"other receiver", commandImports, commandHandler, `other.exec(new String[]{item});`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := loggingReport(t, tc.imports+tc.handler+tc.body+"}}")
			r.Gaps = withoutCallUnread(r.Gaps)
			if len(r.Uses) != 0 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "java_command_unresolved" {
				t.Fatal(len(r.Uses), r.Gaps)
			}
		})
	}
}

func TestJavaCommandInterpreter(t *testing.T) {
	for _, tc := range []struct{ name, items, mode, interpreter, slot string }{
		{"literal interpreter", `"/bin/sh", "-c", item`, "enabled", "/bin/sh -c", "shell_command"},
		{"unresolved flag", `"/bin/sh", item`, "unknown", "", "argument:1"},
		{"unmodeled executable", `"fixed", item`, "unknown", "", "argument:1"},
		{"dynamic executable", `résumé, item`, "unknown", "", "executable"},
		{"unmodeled platform", `"cmd", item`, "unknown", "", "argument:1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := loggingReport(t, commandImports+commandHandler+`Runtime.getRuntime().exec(new String[]{`+tc.items+"});}}")
			if len(r.Uses) != 1 {
				t.Fatal(len(r.Uses), r.Gaps)
			}
			u := r.Uses[0]
			if u.Command.APIShellMode != "disabled" || u.Command.EffectiveShellMode != tc.mode || u.Command.Interpreter != tc.interpreter || u.Dependencies[0].SinkSlot != tc.slot || u.Command.Paths[0].Operand != tc.slot || u.Command.JoinedShellText {
				t.Fatal(u.Command)
			}
		})
	}
}

func BenchmarkJavaCommandRepeated(b *testing.B) {
	for _, count := range []int{1, 32, 128} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			raw := []byte(commandImports + commandHandler + strings.Repeat("forward(item);", count) + `} private void forward(String x) throws java.io.IOException {
 Runtime.getRuntime().exec(new String[]{"fixed",x});
 }}`)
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
				if len(out.Uses) != count {
					b.Fatalf("uses %d want %d", len(out.Uses), count)
				}
				b.ReportMetric(float64(maxExpansion-s.remaining), "nodes/op")
			}
		})
	}
}

func TestJavaCommandEvidenceLimit(t *testing.T) {
	const launch = `Runtime.getRuntime().exec(new String[]{item});`
	pad := "/*" + strings.Repeat("x", maxExcerptBytes) + "*/"
	for _, tc := range []struct{ name, imports, header, body, helper string }{
		{"import", strings.Replace(commandImports, "import java.lang.Runtime;", "import "+pad+" java.lang.Runtime;", 1), commandHandler, launch, ""},
		{"signature", commandImports, strings.Replace(commandHandler, "public void", pad+" public void", 1), launch, ""},
		{"launch", commandImports, commandHandler, strings.Replace(launch, "item", pad+"item", 1), ""},
		{"helper", commandImports, commandHandler, "forward(" + pad + "item);", `private void forward(String item) throws java.io.IOException {` + launch + "}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := loggingReport(t, tc.imports+tc.header+tc.body+"}"+tc.helper+"}")
			if len(r.Uses) != 0 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "work_limit" {
				t.Fatal(len(r.Uses), r.Gaps)
			}
		})
	}
}

func TestJavaCommandExpansion(t *testing.T) {
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	header := strings.Replace(commandHandler, `@RequestParam("b")`, `@org.springframework.web.bind.annotation.RequestHeader("Authorization")`, 1)
	raw := []byte(commandImports + strings.Replace(header, "class C {", "class C {"+loggingField, 1) + `LOG.info(item);
 Runtime.getRuntime().exec(new String[]{résumé}); LOG.info(item);}` +
		`@GetMapping("/late") public void late(@org.springframework.web.bind.annotation.RequestHeader("Authorization") String value){LOG.info(value);}}`)
	s := source{raw: raw, imports: map[string]importBinding{}, remaining: 1}
	out := &analysis.AnalysisReport{}
	if _, err := s.readCallables(parser, out, "C.java", nil); err != nil {
		t.Fatal(err)
	}
	if len(out.Uses) != 2 || out.Uses[0].Sink.Text != "LOG.info(item)" || out.Uses[1].Sink.Text != "LOG.info(value)" || len(out.Gaps) != 1 || out.Gaps[0].Kind != "work_limit" || s.remaining >= 0 {
		t.Fatal(len(out.Uses), out.Gaps, s.remaining)
	}
}

func TestJavaCommandInterleaved(t *testing.T) {
	const launch = `java.lang.Runtime.getRuntime().exec(new String[]{"fixed", résumé})`
	const statement = `store.exec("SELECT name FROM items WHERE title = " + résumé)`
	const simple = `store.exec("SELECT name FROM items WHERE title = ?", résumé)`
	const read = `Files.readString(Path.of(résumé))`
	const log = `LOG.info(note)`
	const late = ` } @GetMapping("/late") public void late(@RequestParam("token") String note, @RequestHeader("item") String résumé) throws java.io.IOException {`
	for _, seq := range [][]string{
		{statement, launch, read, simple, log},
		{launch, read, simple, statement, log},
		{simple, read, launch, statement, log},
		{read, launch, simple, statement, log},
	} {
		body := strings.Join(seq, ";") + ";" + late + log + ";" + simple + ";" + read + ";" + log + ";"
		full, left := sqlOrderSource(t, body, maxExpansion)
		expected := append([]string{log}, seq...)
		expected = append(expected, log, simple, read, log)
		var got []string
		for _, u := range full.Uses {
			got = append(got, u.Sink.Text)
		}
		if !slices.Equal(got, expected) {
			t.Errorf("sequence %v, got %v", seq, got)
			continue
		}
		first := full.Uses[1]
		for _, u := range full.Uses[2:5] {
			if u.Path != nil || u.Command != nil {
				if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == "prior_call" && e.Span == first.Sink.Span }) {
					t.Errorf("first %s, missing earlier input on %s", seq[0], u.Sink.Text)
				}
			}
		}
		for _, budget := range []int{0, 1, (maxExpansion - left) / 2, maxExpansion - left - 1, maxExpansion - left} {
			subset, _ := sqlOrderSource(t, body, budget)
			pos := 0
			for _, u := range subset.Uses {
				i := slices.IndexFunc(full.Uses[pos:], func(want analysis.CandidateUse) bool { return want.ID == u.ID })
				if i < 0 {
					t.Fatalf("budget %d reordered %s after %d", budget, u.Sink.Text, pos)
				}
				pos += i + 1
			}
			if !slices.ContainsFunc(subset.Uses, func(u analysis.CandidateUse) bool { return u.ID == full.Uses[6].ID }) {
				t.Fatalf("budget %d lost late log", budget)
			}
		}
	}
}
