//go:build cgo

package cli_test

import "testing"

func TestJavaTemplateReceipts(t *testing.T) {
	checkCodeReceipts(t, javaCodeFixture{
		receiver: "com.github.jknack.handlebars.Handlebars", method: "compileInline", kind: "template_injection_candidate",
		contract: "java-handlebars-inline-v1", operation: "Handlebars.compileInline", context: "template_engine",
	})
	t.Run("exchanged records", checkJavaCodeExchange)
}

func checkJavaCodeExchange(t *testing.T) {
	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
@RestController class Demo {
 private final com.github.jknack.handlebars.Handlebars compiler;
 private final javax.script.ScriptEngine engine;
 @GetMapping("/show") public void show(@RequestParam("first") String a,@RequestParam("second") String b){
  compiler.compileInline(a);
  engine.eval(b);
 }
}`
	r, m := javaHTTPBundle(t, source, []string{"--entry", "Demo.java"})
	uses := tableRows(r, "uses")
	if len(uses) != 2 || uses[0]["kind"] != "template_injection_candidate" || uses[1]["kind"] != "code_execution_candidate" ||
		uses[0]["invocation_context_id"] != uses[1]["invocation_context_id"] {
		t.Fatal("expected two operations within one invocation")
	}
	for i, dst := range uses {
		other := uses[1-i]
		t.Run(dst["kind"].(string), func(t *testing.T) {

			for _, name := range []string{"api_model", "code", "kind", "dependencies", "context"} {
				t.Run(name, func(t *testing.T) { javaHTTPReject(t, r, m, true)(dst, name, other[name]) })
			}
			evidence := dst["completeness"].(javaObject)["evidence"].(javaObject)
			foreign := other["completeness"].(javaObject)["evidence"].(javaObject)
			for _, name := range []string{"input_source", "sink_binding", "code_operand"} {
				t.Run(name, func(t *testing.T) { javaHTTPReject(t, r, m, true)(evidence, name, foreign[name]) })
			}
			path := tableRows(dst["code"].(javaObject), "paths")[0]
			if path["dependency"] != float64(0) || path["protection"] != "raw" {
				t.Fatal("wrong standalone path")
			}
		})
	}
}
