//go:build cgo

package cli_test

import (
	"bytes"
	"strings"
	"testing"
)

func TestJavaRedirectReceipts(t *testing.T) {
	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import jakarta.servlet.http.HttpServletResponse;
@RestController class Demo {
 @GetMapping("/go") public void goTo(HttpServletResponse out, @RequestParam("next") String url) { jump(url, out); }
 @GetMapping("/fixed") public void fixed(HttpServletResponse out, @RequestParam("other") String value) { out.sendRedirect("/local"); }
 private void jump(String target, HttpServletResponse response) { response.sendRedirect(target); }
}`
	r, m := javaHTTPBundle(t, source, []string{"--entry", "Demo.java"})
	contexts := rowsBy(r, "invocation_contexts", "entry_id")
	owners := map[string]javaObject{}
	for _, entry := range tableRows(r, "entries") {
		owners[entry["http"].(javaObject)["path"].(string)] = contexts[entry["id"].(string)]
	}
	goTo, fixed := owners["/go"], owners["/fixed"]
	uses := tableRows(r, "uses")
	if len(uses) != 1 || goTo == nil || fixed == nil || goTo["id"] == fixed["id"] {
		t.Fatal("missing redirect or distinct invocations")
	}
	use := uses[0]
	if use["kind"] != "open_redirect_candidate" || use["entry_id"] != goTo["entry_id"] || use["invocation_context_id"] != goTo["id"] || use["sink"].(javaObject)["text"] != "response.sendRedirect(target)" {
		t.Fatal("wrong owner or sink")
	}
	inputs := tableRows(goTo, "inputs")
	deps := tableRows(use, "dependencies")
	redirect := use["redirect"].(javaObject)
	paths := tableRows(redirect, "paths")
	if len(inputs) != 1 || inputs[0]["parameter"] != "url" || len(deps) != 1 || deps[0]["sink_slot"] != "destination" || len(paths) != 1 || paths[0]["dependency"] != float64(0) || paths[0]["operand"] != "destination" || redirect["contract_id"] != "java-servlet-redirect-v1" || use["api_model"].(javaObject)["id"] != redirect["contract_id"] {
		t.Fatal("wrong destination binding")
	}
	input := deps[0]["source"].(javaObject)
	if input["text"] != `@RequestParam("next") String url` || !bytes.Equal(scanJSON(t, inputs[0]["origin"].(javaObject)["evidence"]), scanJSON(t, []javaObject{input})) {
		t.Fatal("wrong source")
	}
	api := use["api_model"].(javaObject)
	if api["library"] != "jakarta.servlet.http.HttpServletResponse" || redirect["operation"] != "HttpServletResponse.sendRedirect" {
		t.Fatal("wrong redirect API")
	}
	citations := use["completeness"].(javaObject)["evidence"].(javaObject)
	for _, tc := range []struct {
		name  string
		row   javaObject
		field string
		value any
	}{
		{"owner", use, "invocation_context_id", fixed["id"]},
		{"source digest", input, "sha256", strings.Repeat("a", 64)},
		{"destination index", paths[0], "dependency", 1},
		{"operand citation", citations, "redirect_operand", []javaObject{input}},
		{"operand", paths[0], "operand", "body"},
		{"sink slot", deps[0], "sink_slot", "body"},
		{"contract", redirect, "contract_id", "named-redirect-v1"},
		{"operation", redirect, "operation", "other"},
		{"library", api, "library", "other.Response"},
		{"API", api, "id", "named-redirect-v1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			javaHTTPReject(t, r, m, true)(tc.row, tc.field, tc.value)
		})
	}
}
