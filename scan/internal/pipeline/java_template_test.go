package pipeline

import (
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"slices"
	"testing"
)

func TestJavaTemplateEntries(t *testing.T) {
	checkJavaOperandEntries(t, "import com.github.jknack.handlebars.Handlebars;", "private final Handlebars engine;",
		"private void run(String source) { engine.compileInline(source); }", func(t *testing.T, u analysis.CandidateUse) {
			const contract = "java-handlebars-inline-v1"
			c := u.Code
			if u.Kind != "template_injection_candidate" || u.XSS != nil || u.Sink.Text != "engine.compileInline(source)" || u.APIModel == nil || u.APIModel.ID != contract || u.APIModel.Library != "com.github.jknack.handlebars.Handlebars" ||
				c == nil || c.ContractID != contract || c.Operation != "Handlebars.compileInline" || c.ExecutionContext != "template_engine" || c.Shape != "whole_program" ||
				len(c.Paths) != 1 || c.Paths[0].Operand != "code" || c.Paths[0].Dependency != 0 || c.Paths[0].Protection != "raw" {
				t.Fatalf("wrong template binding for %s: %+v", u.ID, c)
			}
			dep := u.Dependencies[0]
			steps := dep.Transfers
			if dep.SinkSlot != "code" || len(steps) != 3 || steps[1].Text != "String source" || steps[2].Kind != "code_operand" || steps[2].Text != "source" ||
				!slices.Equal(u.Completeness.Evidence["code_operand"], []analysis.Evidence{steps[2]}) {
				t.Fatalf("wrong operand for %s: %+v", u.ID, dep)
			}
		})
}
