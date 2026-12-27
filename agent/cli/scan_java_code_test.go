//go:build cgo

package cli_test

import (
	"bytes"
	"strings"
	"testing"
)

type javaCodeFixture struct {
	receiver, method, kind, contract, operation, context string
}

func TestJavaCodeReceipts(t *testing.T) {
	checkCodeReceipts(t, javaCodeFixture{"javax.script.ScriptEngine", "eval", "code_execution_candidate", "java-script-engine-v1", "ScriptEngine.eval", "server"})
}

func checkCodeReceipts(t *testing.T, op javaCodeFixture) {
	t.Helper()
	source := `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
@RestController class Demo {
 private final ` + op.receiver + ` engine;
 @GetMapping("/run") public void run(@RequestParam("name") String item) { use(item); }
 @GetMapping("/other") public void other(@RequestParam("name") String item) { use("fixed"); }
 private void use(String text) { engine.` + op.method + `(text); }
}`
	r, m := javaHTTPBundle(t, source, []string{"--entry", "Demo.java"})
	contexts := rowsBy(r, "invocation_contexts", "entry_id")
	owners := map[string]javaObject{}
	for _, entry := range tableRows(r, "entries") {
		owners[entry["http"].(javaObject)["path"].(string)] = contexts[entry["id"].(string)]
	}
	owner, other := owners["/run"], owners["/other"]
	uses := tableRows(r, "uses")
	if len(uses) != 1 || owner == nil || other == nil || owner["id"] == other["id"] {
		t.Fatal("missing distinct callers")
	}
	u := uses[0]
	if u["kind"] != op.kind || u["entry_id"] != owner["entry_id"] || u["invocation_context_id"] != owner["id"] || u["sink"].(javaObject)["text"] != "engine."+op.method+"(text)" {
		t.Fatal("wrong invocation")
	}
	code := u["code"].(javaObject)
	api := u["api_model"].(javaObject)
	if api["library"] != op.receiver || api["id"] != op.contract || code["operation"] != op.operation || code["contract_id"] != op.contract || code["execution_context"] != op.context {
		t.Fatal("wrong code API")
	}
	paths, deps := tableRows(code, "paths"), tableRows(u, "dependencies")
	if len(paths) != 1 || len(deps) != 1 || paths[0]["dependency"] != float64(0) || paths[0]["operand"] != "code" || deps[0]["sink_slot"] != "code" {
		t.Fatal("wrong operand")
	}
	d := deps[0]
	input := d["source"].(javaObject)
	evidence := u["completeness"].(javaObject)["evidence"].(javaObject)
	inputs := tableRows(owner, "inputs")
	if len(inputs) != 1 || !bytes.Equal(scanJSON(t, inputs[0]["origin"].(javaObject)["evidence"]), scanJSON(t, []javaObject{input})) {
		t.Fatal("source differs from bound input")
	}
	transfers := tableRows(d, "transfers")
	if len(transfers) == 0 || !bytes.Equal(scanJSON(t, evidence["code_operand"]), scanJSON(t, []javaObject{transfers[len(transfers)-1]})) {
		t.Fatal("wrong terminal citation")
	}
	otherKind := "template_injection_candidate"
	if op.kind == otherKind {
		otherKind = "code_execution_candidate"
	}
	for _, tc := range []struct {
		name  string
		row   javaObject
		key   string
		value any
	}{
		{"owner", u, "invocation_context_id", other["id"]},
		{"source digest", input, "sha256", strings.Repeat("a", 64)},
		{"contract", code, "contract_id", "js-eval-v1"},
		{"API", api, "id", "js-eval-v1"},
		{"library", api, "library", "example.Engine"},
		{"operation", code, "operation", "Other.eval"},
		{"context", code, "execution_context", "browser"},
		{"shape", code, "shape", "partial"},
		{"constraint", code, "constraint", "unproven"},
		{"unsupported control", paths[0], "protection", "guarded"},
		{"missing invocation", evidence, "invoked_callable", []javaObject{input}},
		{"field declaration", evidence, "sink_binding", []javaObject{tableRows(evidence, "sink_binding")[0], input}},
		{"dependency", paths[0], "dependency", 1},
		{"operand", paths[0], "operand", "data"},
		{"slot", d, "sink_slot", "data"},
		{"transfer", d, "transfers", []javaObject{input}},
		{"citation", evidence, "code_operand", []javaObject{input}},
		{"receiver", evidence, "sink_binding", []javaObject{input}},
		{"input citation", evidence, "input_source", evidence["code_operand"]},
		{"claim", u, "kind", otherKind},
	} {
		t.Run(tc.name, func(t *testing.T) { javaHTTPReject(t, r, m, true)(tc.row, tc.key, tc.value) })
	}
}
