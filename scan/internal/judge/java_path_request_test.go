package judge

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"

	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

func javaPathUse(t *testing.T, source string) analysis.CandidateUse {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "Demo.java"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	report, err := pipeline.Analyze(root, "Demo.java")
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Uses) != 1 || report.Uses[0].Path == nil {
		t.Fatalf("expected one path use, got %d uses", len(report.Uses))
	}
	return report.Uses[0]
}

func TestJavaPathRequest(t *testing.T) {
	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RequestHeader;
import java.nio.file.Files;
import java.nio.file.Path;
@RestController class Demo {
 @GetMapping("/download")
 public void download(@RequestParam("label") String title, @RequestHeader("file") String name) throws java.io.IOException {
  load(title, name);
 }
 private void load(String unused, String file) throws java.io.IOException {
  Files.readString(Path.of(file));
 }
}`
	use := javaPathUse(t, source)
	const contract = "java-nio-read-string-v1"
	if use.APIModel == nil || use.APIModel.ID != contract || use.Path.ContractID != contract || use.Components == nil {
		t.Fatal("missing Java path contract or selection")
	}
	client := Client{provider: "openai", model: "fixture-model"}
	trace, err := client.Preview(use)
	if err != nil {
		t.Fatal(err)
	}
	if trace.QuestionVersion != analysispacks.PathProtocol || trace.RequestBytes != len(trace.Request) ||
		trace.RequestDigest != fmt.Sprintf("%x", sha256.Sum256(trace.Request)) || !reflect.DeepEqual(trace.Components, use.Components) ||
		len(trace.EvidenceOmissions) != 0 || len(trace.Response) != 0 || use.Assessment.Status != "not_run" {
		t.Fatal("unexpected preview provenance, omissions or assessment")
	}
	again, err := client.Preview(use)
	if err != nil || !bytes.Equal(trace.Request, again.Request) {
		t.Fatal("repeated preview changed request bytes", err)
	}
	t.Logf("preview %d bytes, SHA256 %s", trace.RequestBytes, trace.RequestDigest)
	var envelope struct{ Input string }
	if err := json.Unmarshal(trace.Request, &envelope); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"language.path.java", "api." + contract, "argument zero of", "default filesystem", "POSIX", "UTF-8"} {
		if !strings.Contains(envelope.Input, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, ref := range use.Components.Components {
		if strings.HasPrefix(ref.ID, "language.") && ref.ID != "language.path.java" ||
			strings.HasPrefix(ref.ID, "api.") && ref.ID != "api."+contract || strings.HasPrefix(ref.ID, "source.") {
			t.Errorf("unexpected component %s", ref.ID)
		}
	}
	bundle, err := requestUse(trace.Request)
	if err != nil {
		t.Fatal(err)
	}
	index, err := indexWire(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if len(index.chains) != 1 {
		t.Fatal(index.chains)
	}
	var chain []string
	for _, id := range index.chains[0] {
		chain = append(chain, index.evidence[id].text)
	}
	want := []string{`@RequestHeader("file") String name`, "name", "String file", "file", "Files.readString(Path.of(file))"}
	if !slices.Equal(chain, want) {
		t.Fatalf("source chain %q, want %q", chain, want)
	}
	for _, text := range []string{"load(title, name)", "private void load(String unused, String file)", "import java.nio.file.Files;", "import java.nio.file.Path;"} {
		found := false
		for _, item := range index.evidence {
			if item.file == "Demo.java" && item.text == text {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing evidence %q", text)
		}
	}
	checkJavaPathWire(t, bundle, index)
	t.Run("unclassified guard", func(t *testing.T) {
		// Exercise the shared policy with a synthetic guard on the real Java flow.
		facts := *use.Path
		facts.Paths = slices.Clone(facts.Paths)
		facts.Paths[0].Protection = "guarded"
		facts.Paths[0].Controls = []int{0}
		facts.Guards = []analysis.PathGuard{{Kind: analysis.PathGuardUnclassified, Context: len(use.Context)}}
		use.Context = append(use.Context, analysis.Evidence{Kind: "guard_test", Text: "allowed(file)"})
		use.Path = &facts
		a := analysis.Assessment{QuestionVersion: trace.QuestionVersion, Answers: optimisticBoundary}
		applyPathPolicy(use, &a)
		if a.FindingStatus != "needs_evidence" || !slices.ContainsFunc(a.BlockingGaps, func(g analysis.Gap) bool {
			return g.Kind == "path_answers_inconsistent"
		}) {
			t.Fatal(a)
		}
	})
}

func TestJavaPathPriorCall(t *testing.T) {
	const fixture = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RequestHeader;
import java.nio.file.Files;
import java.nio.file.Path;
@RestController class Demo {
 @GetMapping("/download")
 public void download(%s String file, %s String note) throws java.io.IOException {
  %s
 }
 private void load(String file, String alias) throws java.io.IOException {
  %s
  Files.readString(Path.of(file));
 }
 private void check(String x) {
  if (!"public.txt".equals(x)) throw new IllegalArgumentException();
 }
}`
	const read = "Files.readString(Path.of(file));"
	const query = `@RequestParam("file")`
	const other = `@RequestParam("note")`
	const header = `@RequestHeader("file")`
	const helper = "load(file, note);"
	const prior = "check(note)"
	for _, tc := range []struct {
		name, first, second, handler, helper, want string
	}{
		{"direct", query, other, "check(file); " + read, "", "check(file)"},
		{"before transfer", query, other, "check(file); " + helper, "", "check(file)"},
		{"in helper", query, other, helper, "check(file);", "check(file)"},
		{"alias in helper", query, other, "load(file, file);", "check(alias);", "check(alias)"},
		{"unrelated", query, other, prior + "; " + read, "", ""},
		{"unrelated in helper", query, other, helper, "check(alias);", ""},
		{"same query", query, query, prior + "; " + read, "", prior},
		{"same query in helper", query, query, helper, "check(alias);", "check(alias)"},
		{"same header", header, `@RequestHeader("File")`, prior + "; " + read, "", prior},
		{"distinct roles", query, header, prior + "; " + read, "", ""},
		{"case-sensitive query", query, `@RequestParam("File")`, prior + "; " + read, "", ""},
		{"receiver", query, query, "note.trim(); " + read, "", "note.trim()"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(fixture, tc.first, tc.second, tc.handler, tc.helper)
			checkJavaPathPrior(t, source, tc.first+" String file", tc.want, false)
		})
	}
	padding := "/*" + strings.Repeat("x", 300) + "*/"
	for _, tc := range []struct{ name, call string }{
		{"wide argument", "check(" + padding + "note)"},
		{"wide receiver", "note." + padding + "trim()"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(fixture, query, query, tc.call+"; "+read, "")
			checkJavaPathPrior(t, source, query+" String file", "note", true)
		})
	}
}

func checkJavaPathPrior(t *testing.T, source, declaration, want string, limited bool) {
	t.Helper()
	const gap = "java_path_prior_call"
	use := javaPathUse(t, source)
	if len(use.Path.Paths) != 1 || use.Completeness == nil || len(use.Dependencies) != 1 ||
		use.Dependencies[0].Source.Text != declaration {
		t.Fatal("expected one path flow from the file parameter")
	}
	client := Client{provider: "openai", model: "fixture-model"}
	trace, err := client.Preview(use)
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := requestUse(trace.Request)
	if err != nil {
		t.Fatal(err)
	}
	index, err := indexWire(bundle)
	if err != nil {
		t.Fatal(err)
	}
	hasGap := func(g analysis.Gap) bool { return g.Kind == gap }
	flow := use.Path.Paths[0]
	if want == "" {
		a := analysis.Assessment{QuestionVersion: trace.QuestionVersion, Answers: honestRaw}
		applyPathPolicy(use, &a)
		if flow.Protection != "raw" || slices.ContainsFunc(use.Completeness.Blockers, hasGap) || a.FindingStatus != "confirmed_vulnerability" {
			t.Errorf("unrelated call changed raw flow %s or policy %s", flow.Protection, a.FindingStatus)
		}
		return
	}
	if limited {
		workLimit := func(g analysis.Gap) bool { return g.Kind == "work_limit" }
		if !slices.ContainsFunc(use.Completeness.Blockers, workLimit) || !slices.ContainsFunc(slices.Collect(maps.Values(index.gaps)), func(item wireItem) bool { return item.kind == "work_limit" }) {
			t.Error("wide preceding call lacks an excerpt limit in the record or request")
		}
	}
	if flow.Protection != "unknown" || !slices.ContainsFunc(use.Completeness.Blockers, hasGap) {
		t.Errorf("protection %q, blockers %v, want unknown and %s", flow.Protection, use.Completeness.Blockers, gap)
	}
	if !slices.ContainsFunc(use.Completeness.Evidence["control_flow"], func(e analysis.Evidence) bool {
		return e.Text == want && e.Span.File == "Demo.java" && e.Span.EndByte <= use.Sink.Span.StartByte
	}) {
		t.Errorf("missing control flow evidence for %s", want)
	}
	if !slices.ContainsFunc(slices.Collect(maps.Values(index.gaps)), func(item wireItem) bool {
		return item.kind == gap
	}) {
		t.Errorf("preview omitted %s", gap)
	}
	var coverage []evidenceCoverage
	raw, err := json.Marshal(bundle["evidence_coverage"])
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &coverage); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(coverage, func(row evidenceCoverage) bool {
		return row.Role == "control_flow" && slices.ContainsFunc(row.Evidence, func(id string) bool {
			return index.evidence[id].text == want
		})
	}) {
		t.Errorf("preview omitted %s", want)
	}
	for _, answers := range []pathAnswers{honestRaw, optimisticAllowlist} {
		a := analysis.Assessment{QuestionVersion: trace.QuestionVersion, Answers: answers}
		applyPathPolicy(use, &a)
		if a.FindingStatus != "needs_evidence" || !slices.ContainsFunc(a.BlockingGaps, hasGap) {
			t.Errorf("%s gave %s with blockers %v", answers["path_traversal"], a.FindingStatus, a.BlockingGaps)
		}
	}
}

func checkJavaPathWire(t *testing.T, bundle map[string]any, index *wireIndex) {
	t.Helper()
	var wire struct {
		Invocation struct {
			Kind   string `json:"entry_kind"`
			Inputs []struct {
				Role, Parameter string
				Projection      []string
				Origin          []string `json:"origin_evidence"`
			}
		}
		Dependencies []struct {
			Slot string `json:"sink_slot"`
		}
		Path struct {
			Contract                  string `json:"contract_id"`
			Operation, Role, Platform string
			Paths                     []analysis.PathFlow
			Operands                  []struct {
				Slot         string
				Dynamic      bool
				Dependencies []int
				Context      []string
			}
		}
		Coverage []evidenceCoverage `json:"evidence_coverage"`
	}
	raw, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	invocation := wire.Invocation
	if invocation.Kind != "http" || len(invocation.Inputs) != 2 || len(wire.Dependencies) != 1 || wire.Dependencies[0].Slot != analysis.PathSlotFile {
		t.Fatal("wrong invocation or dependency slot")
	}
	header := invocation.Inputs[1]
	if header.Role != "http.header" || header.Parameter != "name" || !slices.Equal(header.Projection, []string{"file"}) ||
		!slices.Equal(header.Origin, index.chains[0][:1]) {
		t.Fatal("wrong header binding", header)
	}
	path := wire.Path
	if path.Contract != "java-nio-read-string-v1" || path.Operation != "Files.readString" || path.Platform != "posix" ||
		path.Role != "read" || len(path.Paths) != 1 || len(path.Operands) != 1 {
		t.Fatal(path)
	}
	flow, operand := path.Paths[0], path.Operands[0]
	if flow.Dependency != 0 || flow.Operand != analysis.PathSlotFile || flow.Protection != "raw" ||
		!slices.Equal(flow.Transforms, []string{analysis.PathTransformPathObject}) || operand.Slot != flow.Operand ||
		!operand.Dynamic || !slices.Equal(operand.Dependencies, []int{0}) || len(operand.Context) != 1 ||
		index.evidence[operand.Context[0]].text != "Path.of(file)" {
		t.Fatal("wrong file operand or flow", operand, flow)
	}
	for _, role := range pathRoles {
		if !slices.ContainsFunc(wire.Coverage, func(row evidenceCoverage) bool {
			return row.Role == role && row.Required && row.State == "supplied" && len(row.Evidence) > 0 &&
				(role != "path_operands" || slices.Equal(row.Evidence, operand.Context))
		}) {
			t.Errorf("missing evidence for %s", role)
		}
	}
}
