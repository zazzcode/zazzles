package judge

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

const (
	javaCodeImport = "import javax.script.ScriptEngine;"
	javaCodeField  = "private final ScriptEngine lecteur;"
	javaCodeHelper = "private void relay(String texte, String data)"
	javaCodeSink   = "this.lecteur.eval(/* café */ texte)"
	javaCodeQuery  = `@RequestParam("q") String clé`
	javaCodeHeader = `@RequestHeader("Name") String nom`
	javaCodeRoute  = `@GetMapping("/one") public void route(` + javaCodeQuery + ", " + javaCodeHeader + ")"
	javaCodePrefix = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RequestHeader;
` + javaCodeImport + "\n@RestController class C {\n" + javaCodeField + "\n" + javaCodeHelper + " { " + javaCodeSink + "; }\n" + javaCodeRoute + " {\n"
	javaCodeCall = "relay(clé, nom)"
)

func TestJavaCodeRequest(t *testing.T) {
	for _, tc := range []struct{ name, prior, protection string }{
		{"query", "", "raw"},
		{"other field", "check(nom)", "raw"},
		{"same field", "check(clé)", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := javaCodePrefix
			if tc.prior != "" {
				src += tc.prior + ";\n"
			}
			src += javaCodeCall + "; } private void check(String value) {} }"
			u, r := familyFixtureUse(t, map[string]string{"C.java": src}, "code_execution_candidate")
			if len(r.Uses) != 1 || u.Code == nil || u.Code.Operation != "ScriptEngine.eval" || u.Code.ExecutionContext != "server" || u.Code.ContractID != "java-script-engine-v1" || u.APIModel == nil || u.APIModel.ID != u.Code.ContractID || u.Components == nil || len(u.Code.Paths) != 1 || u.Code.Paths[0].Protection != tc.protection {
				t.Fatal("unexpected script selection", u.Code)
			}
			request := javaCodePreview(t, u)
			bundle, index := javaCodeQuestions(t, u, request)
			roles := map[string][]string{
				"input_source": {javaCodeQuery}, "sink_binding": {"this.lecteur.eval", javaCodeField, javaCodeImport},
				"invoked_callable": {javaCodeRoute}, "control_flow": {"this.lecteur.eval( texte)"}, "code_operand": {"texte"},
			}
			if tc.protection == "unknown" {
				roles["control_flow"] = append([]string{tc.prior}, roles["control_flow"]...)
			}
			javaCodeEvidence(t, bundle, index, maps.Clone(roles), []string{javaCodeQuery, "clé", "String texte", "texte", "this.lecteur.eval( texte)"}, javaCodeCall, javaCodeHelper)
			if tc.protection == "unknown" {
				if !slices.ContainsFunc(u.Completeness.Blockers, func(g analysis.Gap) bool { return g.Kind == "java_code_prior_call" }) || !slices.ContainsFunc(slices.Collect(maps.Values(index.gaps)), func(g wireItem) bool { return g.kind == "java_code_prior_call" && g.file == "C.java" }) {
					t.Fatal("missing prior call gap")
				}
				javaCodeDecision(t, u, "allowlist_grammar", "complete", "needs_evidence")
				return
			}
			if len(u.Completeness.Blockers) != 0 || len(index.gaps) != 0 {
				t.Fatal("unexpected gap")
			}
			javaCodeDecision(t, u, "none", "incomplete", "confirmed_vulnerability")
			for role := range roles {
				missing := u
				c := *u.Completeness
				c.Evidence = maps.Clone(c.Evidence)
				delete(c.Evidence, role)
				missing.Completeness = &c
				missingResult := javaCodeDecision(t, missing, "none", "incomplete", "needs_evidence")
				if !slices.ContainsFunc(missingResult.BlockingGaps, func(g analysis.Gap) bool { return g.Kind == "code_evidence_missing" && g.Detail == role }) {
					t.Errorf("missing blocker for %s", role)
				}
				javaCodeDecision(t, missing, "allowlist_grammar", "complete", "needs_evidence")
			}
		})
	}
}

func javaCodePreview(t *testing.T, u analysis.CandidateUse) []byte {
	t.Helper()
	client := Client{provider: "openai", model: "fixture-model"}
	trace, err := client.Preview(u)
	if err != nil || trace.QuestionVersion != "code-components-v2" || trace.RequestBytes != len(trace.Request) || len(trace.Request) == 0 || trace.RequestDigest != fmt.Sprintf("%x", sha256.Sum256(trace.Request)) || len(trace.EvidenceOmissions) != 0 || len(trace.Response) != 0 || trace.HTTPStatus != 0 || u.Assessment.Status != "not_run" {
		t.Fatal("invalid preview", err)
	}
	return trace.Request
}

func javaCodeQuestions(t *testing.T, u analysis.CandidateUse, request []byte) (map[string]any, *wireIndex) {
	t.Helper()
	if !bytes.Equal(request, javaCodePreview(t, u)) {
		t.Fatal("unstable preview")
	}
	var envelope struct {
		Input     string
		Questions []struct {
			Type, Name, Instructions string
			Choices                  []map[string]string
		}
	}
	if err := json.Unmarshal(request, &envelope); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"language.code.java", "api." + u.Code.ContractID, u.Code.Operation} {
		if !strings.Contains(envelope.Input, text) {
			t.Errorf("missing %q", text)
		}
	}
	names := []string{"code_control", "code_restriction", "protection_coverage"}
	expected := interpreterComponentQuestions("code")
	if len(envelope.Questions) != len(names) || len(expected) != len(names) {
		t.Fatal("wrong question count")
	}
	for i, sent := range envelope.Questions {
		q := expected[i]
		if sent.Type != "choice" || sent.Name != names[i] || sent.Name != q.name || sent.Instructions != q.instructions || !slices.EqualFunc(sent.Choices, q.choices, maps.Equal[map[string]string]) {
			t.Fatalf("question %d differs: %+v", i, sent)
		}
	}
	bundle, err := requestUse(request)
	if err != nil {
		t.Fatal(err)
	}
	var facts analysis.CodeFacts
	raw, err := json.Marshal(bundle["code"])
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &facts); err != nil {
		t.Fatal(err)
	}
	if facts.Operation != u.Code.Operation || facts.ContractID != u.Code.ContractID || facts.ExecutionContext != u.Code.ExecutionContext || facts.Shape != "whole_program" || len(facts.Paths) != 1 || facts.Paths[0].Dependency != 0 || facts.Paths[0].Operand != "code" || facts.Paths[0].Protection != u.Code.Paths[0].Protection {
		t.Fatal("wrong wire code", facts)
	}
	index, err := indexWire(bundle)
	if err != nil {
		t.Fatal(err)
	}
	return bundle, index
}

func javaCodeEvidence(t *testing.T, bundle map[string]any, index *wireIndex, roles map[string][]string, path []string, call, helper string) {
	t.Helper()
	deps := bundle["dependencies"].([]any)
	if len(deps) != 1 || deps[0].(map[string]any)["sink_slot"] != "code" || len(index.chains) != 1 {
		t.Fatal("wrong dependency", deps)
	}
	chain := index.chains[0]
	var texts []string
	for _, ref := range chain {
		texts = append(texts, index.evidence[ref].text)
	}
	if !slices.Equal(texts, path) || chain[len(chain)-1] != index.sink || index.evidence[chain[len(chain)-2]].kind != "code_operand" {
		t.Fatal("wrong transfer", chain, index.evidence)
	}
	for _, raw := range bundle["evidence_coverage"].([]any) {
		row := raw.(map[string]any)
		if row["required"] != true {
			continue
		}
		role := row["role"].(string)
		if row["state"] != "supplied" {
			t.Fatal(row)
		}
		want, ok := roles[role]
		if !ok {
			continue
		}
		var got []string
		for _, ref := range row["evidence_refs"].([]any) {
			item := index.evidence[ref.(string)]
			if item.file != "C.java" {
				t.Fatal(item)
			}
			got = append(got, item.text)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s got %q want %q", role, got, want)
		}
		delete(roles, role)
	}
	if len(roles) != 0 {
		t.Fatal("missing roles", roles)
	}
	for _, text := range []string{call, helper} {
		if !slices.ContainsFunc(slices.Collect(maps.Values(index.evidence)), func(item wireItem) bool { return item.file == "C.java" && item.text == text }) {
			t.Errorf("missing %q", text)
		}
	}
}

func javaCodeDecision(t *testing.T, u analysis.CandidateUse, restriction, coverage, status string) analysis.Assessment {
	t.Helper()
	a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.CodeProtocol, Answers: map[string]string{"code_control": "whole_program", "code_restriction": restriction, "protection_coverage": coverage}}
	applyPolicy(u, &a)
	if a.FindingStatus != status || (len(a.BlockingGaps) > 0) != (status == "needs_evidence") {
		t.Fatal(a)
	}
	return a
}

func TestJavaCodeRequestGrowth(t *testing.T) {
	for _, n := range []int{1, 32, 128} {
		src := javaCodePrefix + strings.Repeat(javaCodeCall+";\n", n) + "} }"
		r, err := pipeline.Analyze(writeFixture(t, map[string]string{"C.java": src}), "C.java")
		if err != nil || len(r.Uses) != n || len(r.Gaps) != 0 {
			t.Fatalf("%d calls: %d uses, %v gaps, %v", n, len(r.Uses), r.Gaps, err)
		}
		seen := map[string]bool{}
		size := 0
		for i, u := range r.Uses {
			if seen[u.ID] || u.Code == nil || len(u.Code.Paths) != 1 || (u.Code.Paths[0].Protection == "unknown") != (i > 0) {
				t.Fatal("wrong identity or path", i)
			}
			seen[u.ID] = true
			size += len(javaCodePreview(t, u))
		}
		t.Logf("%d calls, %d preview bytes", n, size)
	}
}
