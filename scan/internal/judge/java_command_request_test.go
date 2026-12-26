package judge

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

func javaCommandReport(t *testing.T, body string) *analysis.AnalysisReport {
	t.Helper()
	source := `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import java.lang.Runtime;
@RestController class Demo {
 @GetMapping("/display")
 public void show(@RequestParam("label") String item) {
  ` + body + `
 }
}`
	report, err := pipeline.Analyze(writeFixture(t, map[string]string{"Demo.java": source}), "Demo.java")
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func TestJavaCommandRequest(t *testing.T) {
	for _, tc := range []struct {
		name, items, slot, mode, interpreter string
		constants                            []string
	}{
		{"program", `item, "one"`, "executable", "unknown", "", []string{"", "one"}},
		{"argument", `"/opt/tool", "one", item`, "argument:2", "unknown", "", []string{"/opt/tool", "one", ""}},
		{"interpreter", `"/bin/sh", "-c", item`, "shell_command", "enabled", "/bin/sh -c", []string{"/bin/sh", "-c", ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := "(new String[]{" + tc.items + "})"
			call := "Runtime.getRuntime().exec" + config
			uses := commandUsesOf(javaCommandReport(t, call+";"))
			if len(uses) != 1 {
				t.Fatalf("command uses %d", len(uses))
			}
			use := uses[0]
			preview := Client{provider: "openai", model: "fixture-model"}
			trace, err := preview.Preview(use)
			if err != nil {
				t.Fatal(err)
			}
			if trace.QuestionVersion != analysispacks.CommandProtocol || trace.RequestDigest != fmt.Sprintf("%x", sha256.Sum256(trace.Request)) || trace.HTTPStatus != 0 || len(trace.Response) != 0 || !strings.Contains(string(trace.Request), "language.command.java") {
				t.Fatal("missing offline command request provenance")
			}
			for _, question := range analysispacks.CommandQuestions() {
				if !strings.Contains(string(trace.Request), question.Name) {
					t.Errorf("missing question %s", question.Name)
				}
			}
			wire, err := requestUse(trace.Request)
			if err != nil {
				t.Fatal(err)
			}
			index, err := indexWire(wire)
			if err != nil {
				t.Fatal(err)
			}
			api := wire["api_model"].(map[string]any)
			facts := wire["command"].(map[string]any)
			if api["id"] != use.APIModel.ID || api["library"] != "java.lang.Runtime" || facts["contract_id"] != api["id"] || facts["operation"] != "Runtime.exec" || facts["platform"] != "posix" || facts["argv_shape"] != "literal_list" || facts["api_shell_mode"] != "disabled" || facts["effective_shell_mode"] != tc.mode || (tc.interpreter != "" && facts["interpreter"] != tc.interpreter) || facts["joined_shell_text"] == true {
				t.Fatalf("unexpected API or execution facts: %v %v", api, facts)
			}
			const source = `@RequestParam("label") String item`
			if len(index.chains) != 1 || index.evidence[index.chains[0][0]].text != source || index.evidence[index.sink].text != call {
				t.Fatal("wrong source or sink")
			}
			roles := map[string][]string{}
			for _, row := range wire["evidence_coverage"].([]any) {
				entry := row.(map[string]any)
				role := entry["role"].(string)
				for _, ref := range entry["evidence_refs"].([]any) {
					item := index.evidence[ref.(string)]
					if item.file != "Demo.java" {
						t.Fatalf("wrong evidence owner: %v", item)
					}
					roles[role] = append(roles[role], item.text)
				}
			}
			for role, want := range map[string]string{
				"input_source":            source,
				"sink_binding":            "Runtime.getRuntime().exec",
				"invoked_callable":        "@GetMapping(\"/display\")\n public void show(" + source + ")",
				"control_flow":            call,
				"command_operands":        "item",
				"execution_configuration": config,
			} {
				if !slices.Contains(roles[role], want) {
					t.Errorf("missing %s %q in %q", role, want, roles[role])
				}
			}
			ops := facts["operands"].([]any)
			if len(ops) != len(tc.constants) {
				t.Fatalf("operands: %v", ops)
			}
			for i, raw := range ops {
				op := raw.(map[string]any)
				slot := fmt.Sprintf("argument:%d", i)
				if i == 0 {
					slot = "executable"
				}
				if tc.constants[i] == "" {
					slot = tc.slot
				}
				if op["slot"] != slot {
					t.Errorf("wrong slot %v", op)
				}
				refs := op["context"].([]any)
				if len(refs) != 1 {
					t.Fatalf("wrong operand references: %v", refs)
				}
				item := index.evidence[refs[0].(string)]
				if tc.constants[i] == "" {
					deps := op["dependencies"].([]any)
					if op["dynamic"] != true || len(deps) != 1 || intOf(deps[0]) != 0 || item.text != "item" {
						t.Errorf("wrong input operand: %v %v", op, item)
					}
				} else if op["constant"] != tc.constants[i] || item.text != fmt.Sprintf("%q", tc.constants[i]) || op["dependencies"] != nil {
					t.Errorf("wrong fixed operand: %v %v", op, item)
				}
			}
			paths := facts["paths"].([]any)
			if len(paths) != 1 || paths[0].(map[string]any)["operand"] != tc.slot || intOf(paths[0].(map[string]any)["dependency"]) != 0 {
				t.Errorf("wrong path: %v", paths)
			}
		})
	}
}

func TestJavaCommandReview(t *testing.T) {
	const launch = `Runtime.getRuntime().exec(new String[]{"/bin/sh", "-c", item});`
	for _, tc := range []struct {
		name, body string
		missing    bool
	}{
		{"prior", "check(item); " + launch, false},
		{"missing", `Runtime.getRuntime().exec(new String[]{"/bin/sh", "-c", other(item)});`, true},
		{"uncertain", `Runtime.getRuntime().exec(new String[]{item});`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := javaCommandReport(t, tc.body)
			uses := commandUsesOf(r)
			if tc.missing {
				if len(uses) != 0 || !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool { return g.Kind == "java_command_unresolved" }) {
					t.Fatal("unresolved argument needs a gap without a launch")
				}
				return
			}
			if len(uses) != 1 {
				t.Fatalf("command uses %d", len(uses))
			}
			use := uses[0]
			if tc.name == "prior" && (!slices.ContainsFunc(use.Context, func(e analysis.Evidence) bool { return e.Kind == "prior_call" && e.Text == "check(item)" }) || use.Command.Paths[0].Protection != "unknown") {
				t.Fatal("prior call lost")
			}
			answers := rawShell
			if tc.name == "uncertain" {
				answers = commandAnswers{"shell_syntax_protection": "unknown", "executable_control": "unsafe", "argument_control": "not_applicable", "protection_coverage": "incomplete"}
			}
			a := analysis.Assessment{QuestionVersion: analysispacks.CommandProtocol, Answers: answers}
			applyCommandPolicy(use, &a)
			if a.FindingStatus != "needs_evidence" || len(a.BlockingGaps) == 0 {
				t.Fatalf("conclusive answer: %+v", a)
			}
		})
	}
}

func TestJavaCommandDecision(t *testing.T) {
	for _, tc := range []struct {
		name, vector string
		answers      commandAnswers
		want         string
	}{
		{"interpreter", `"/bin/sh", "-c", item`, rawShell, "confirmed_vulnerability"},
		{"utility", `"/opt/tool", item`, commandAnswers{"shell_syntax_protection": "not_applicable", "executable_control": "not_applicable", "argument_control": "unsafe", "protection_coverage": "incomplete"}, "needs_evidence"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uses := commandUsesOf(javaCommandReport(t, `Runtime.getRuntime().exec(new String[]{`+tc.vector+`});`))
			if len(uses) != 1 {
				t.Fatalf("command uses %d", len(uses))
			}
			a := analysis.Assessment{QuestionVersion: analysispacks.CommandProtocol, Answers: tc.answers}
			applyCommandPolicy(uses[0], &a)
			if a.FindingStatus != tc.want || (len(a.BlockingGaps) > 0) != (tc.want == "needs_evidence") {
				t.Fatalf("want %s, got %+v", tc.want, a)
			}
		})
	}
}
