//go:build cgo

package cli_test

import (
	"bytes"
	"strings"
	"testing"
)

func TestJavaDeserializationReceipts(t *testing.T) {
	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import com.thoughtworks.xstream.XStream;
@RestController class Demo {
 private final XStream reader;
 @GetMapping("/first") public void first(@RequestParam("item") String item) { pass(item); }
 @GetMapping("/second") public void second(@RequestParam("item") String item) { pass("fixed"); }
 private void pass(String data) { reader.fromXML(data); }
}`
	r, m := javaHTTPBundle(t, source, []string{"--entry", "Demo.java"})
	uses := tableRows(r, "uses")
	if len(uses) != 1 {
		t.Fatal("expected only the request caller")
	}
	u := uses[0]
	contexts := rowsBy(r, "invocation_contexts", "entry_id")
	owners := map[string]javaObject{}
	for _, entry := range tableRows(r, "entries") {
		owners[entry["http"].(javaObject)["path"].(string)] = contexts[entry["id"].(string)]
	}
	owner, other := owners["/first"], owners["/second"]
	if owner == nil || other == nil || owner["id"] == other["id"] || u["entry_id"] != owner["entry_id"] || u["invocation_context_id"] != owner["id"] || u["kind"] != "deserialization_candidate" {
		t.Fatal("wrong caller")
	}
	f := u["deserialization"].(javaObject)
	api := u["api_model"].(javaObject)
	if f["contract_id"] != "java-xstream-string-v1" || api["id"] != f["contract_id"] || f["operation"] != "XStream.fromXML" || f["capability"] != "unresolved" || f["option_gap"] != "version_unknown" {
		t.Fatal("decoder capability", f)
	}
	paths, deps := tableRows(f, "paths"), tableRows(u, "dependencies")
	if len(paths) != 1 || len(deps) != 1 || paths[0]["dependency"] != float64(0) || paths[0]["operand"] != "data" || deps[0]["sink_slot"] != "data" {
		t.Fatal("wrong path")
	}
	dep := deps[0]
	input := dep["source"].(javaObject)
	complete := u["completeness"].(javaObject)
	roles := complete["evidence"].(javaObject)
	transfers := tableRows(dep, "transfers")
	if len(transfers) != 3 || !bytes.Equal(scanJSON(t, roles["deserialization_operand"]), scanJSON(t, []javaObject{transfers[2]})) {
		t.Fatal("wrong data operand")
	}
	gaps := tableRows(u, "gaps")
	if len(gaps) != 1 || gaps[0]["kind"] != "java_deserialization_type_policy" {
		t.Fatal("missing type permissions")
	}
	for _, tc := range []struct {
		name  string
		row   javaObject
		key   string
		value any
	}{
		{"owner", u, "invocation_context_id", other["id"]},
		{"source digest", input, "sha256", strings.Repeat("a", 64)},
		{"entry", u, "entry_id", other["entry_id"]},
		{"API", api, "id", "js-yaml-v1"},
		{"library", api, "library", "example.Decoder"},
		{"operation", f, "operation", "parse"},
		{"contract", f, "contract_id", "js-yaml-v1"},
		{"capability", f, "capability", "object_injection"},
		{"option gap", f, "option_gap", "loader_unresolved"},
		{"version", f, "version", "1.0"},
		{"option", f, "option", "allow"},
		{"missing gap", u, "gaps", []javaObject{}},
		{"gap kind", gaps[0], "kind", "other"},
		{"gap site", gaps[0], "at", input["span"]},
		{"missing blocker", complete, "blockers", []javaObject{}},
		{"missing coverage", complete, "coverage", []javaObject{}},
		{"operand", paths[0], "operand", "code"},
		{"dependency", paths[0], "dependency", 1},
		{"slot", dep, "sink_slot", "code"},
		{"transfer", dep, "transfers", []javaObject{input}},
		{"citation", roles, "deserialization_operand", []javaObject{input}},
		{"field", roles, "sink_binding", []javaObject{input}},
		{"invocation", roles, "invoked_callable", []javaObject{input}},
		{"path protection", paths[0], "protection", "guarded"},
		{"protected", u["assessment"].(javaObject), "finding_status", "protected_for_claim"},
		{"sufficient", u["assessment"].(javaObject), "protection", "sufficient"},
		{"missing facts", u, "deserialization", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, exists := tc.row[tc.key]; !exists {
				defer delete(tc.row, tc.key)
			}
			javaHTTPReject(t, r, m, true)(tc.row, tc.key, tc.value)
		})
	}
}
