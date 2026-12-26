package analysispacks

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestJavaOutboundSelection(t *testing.T) {
	const client = "org.springframework.web.client.RestOperations"
	const id = "java-spring-head-observation-v1"
	valid := func() analysis.CandidateUse {
		return javaOutboundObservation("c.headForHeaders", false)
	}

	u := valid()
	if u.APIModel == nil || u.APIModel.ID != id || u.APIModel.Library != client || !strings.Contains(u.APIModel.Semantics, "headForHeaders") {
		t.Fatal("missing Java HTTP operation")
	}
	Attach(&u)
	material, err := ForUse(u)
	if err != nil || len(material.Questions) != 0 || material.Contract == nil || material.Contract.ID != id || material.Selection.Pack.ID != "pack.outbound" {
		t.Fatalf("invalid observation material: %v", err)
	}
	if embedded.components["api."+id].CompiledOwner != "internal/langjava/outbound.go" {
		t.Fatal("missing Java owner")
	}
	for _, lang := range []string{"js", "ts", "py", "php"} {
		v := valid()
		v.Sink.Span.File = "client." + lang
		if _, err := Select(v); err == nil {
			t.Errorf("Java client selected for %s", lang)
		}
		v.APIModel = nil
		if lang == "py" {
			v.APIModel = OutboundContract("requests")
		}
		if _, err := Select(v); err == nil {
			t.Errorf("Java outbound facts retained by %s", lang)
		}
	}
	for _, entry := range []string{"", "graphql", "grpc", "browser", analysis.FunctionEntryKind} {
		v := valid()
		v.EntryKind = entry
		if _, err := Select(v); err == nil {
			t.Errorf("Java client selected for %q", entry)
		}
	}
	for _, bad := range []struct {
		name   string
		change func(*analysis.CandidateUse)
	}{
		{"dispatch", func(v *analysis.CandidateUse) { v.CallableFacts = nil }},
		{"call outside handler", func(v *analysis.CandidateUse) { v.CallableFacts.Definition.Span.EndByte = v.Sink.Span.StartByte }},
		{"offset", func(v *analysis.CandidateUse) { v.Outbound.Provenance.Origins[0].Source.Span.StartByte++ }},
		{"decision", func(v *analysis.CandidateUse) { v.Assessment.QuestionVersion = "ssrf-components-v2" }},
		{"status", func(v *analysis.CandidateUse) { v.Assessment.Status = "assessed" }},
		{"handler", func(v *analysis.CandidateUse) { v.Context[2].Span.EndByte = v.Sink.Span.EndByte }},
		{"transfers", func(v *analysis.CandidateUse) {
			v.Outbound.Provenance.Origins[0].Transfers = []analysis.Evidence{v.Context[2]}
		}},
		{"invocation", func(v *analysis.CandidateUse) { v.InvocationContextID = "" }},
		{"operation", func(v *analysis.CandidateUse) { v.Outbound.Operation = "other" }},
		{"language", func(v *analysis.CandidateUse) { v.APIModel = OutboundContract("requests") }},
		{"missing contract", func(v *analysis.CandidateUse) { v.APIModel = nil }},
		{"missing binding", func(v *analysis.CandidateUse) { v.Context = nil }},
		{"contract", func(v *analysis.CandidateUse) { v.Outbound.ContractID = "other" }},
		{"kind", func(v *analysis.CandidateUse) { v.Kind = "ssrf_candidate" }},
		{"origin", func(v *analysis.CandidateUse) { v.Outbound.DestinationOrigin = "request" }},
		{"dependency", func(v *analysis.CandidateUse) { v.Dependencies = []analysis.Dependency{{SinkSlot: "destination"}} }},
		{"path", func(v *analysis.CandidateUse) { v.Outbound.Paths = []analysis.CommandPath{{Operand: "destination"}} }},
		{"provenance", func(v *analysis.CandidateUse) { v.Outbound.Provenance = nil }},
		{"literal", func(v *analysis.CandidateUse) { v.Outbound.Provenance.Origins[0].Source.Kind = "input_source" }},
		{"operand", func(v *analysis.CandidateUse) { v.Outbound.Provenance.Operand.Kind = "input_source" }},
		{"binding", func(v *analysis.CandidateUse) { v.Outbound.Provenance.Binding[0].Kind = "other" }},
	} {
		t.Run(bad.name, func(t *testing.T) {
			v := valid()
			bad.change(&v)
			if _, err := Select(v); err == nil {
				t.Fatal("accepted mismatched observation")
			}
		})
	}
}

func javaOutboundObservation(receiverText string, forwarded bool) analysis.CandidateUse {
	const field = "final org.springframework.web.client.RestOperations c;"
	if forwarded {
		return javaOutboundFixture(receiverText, field, "", "private void pass(String data)")
	}
	return javaOutboundFixture(receiverText, field, "", "")
}

func javaOutboundFixture(receiverText, fieldText, imported, signature string) analysis.CandidateUse {
	const declaration = "void call()"
	const literal = `"fixed"`
	const helperCall = "this.pass(" + literal + ")"
	forwarded := signature != ""
	operand := literal
	if forwarded {
		operand = "data"
	}
	call := receiverText + "(/* " + receiverText + " */ " + operand + " )"
	method := declaration + "{" + call + ";}"
	source := imported + fieldText + method
	if forwarded {
		method = declaration + "{" + helperCall + ";}"
		source = imported + fieldText + method + signature + "{" + call + ";}"
	}
	at := func(kind, text string) analysis.Evidence {
		start := strings.Index(source, text)
		return analysis.Evidence{Kind: kind, Text: text, Span: analysis.Span{File: "Reader.java", StartByte: start, EndByte: start + len(text), StartLine: 1, EndLine: 1}}
	}
	binding := []analysis.Evidence{at("sink_binding", receiverText), at("java_field", fieldText)}
	if imported != "" {
		binding = append(binding, at("java_import", imported))
	}
	origin := analysis.DestinationPath{Origin: "constant", Source: at("destination_literal", literal)}
	operandEvidence := at("destination_operand", operand)
	operandEvidence.Span.StartByte = strings.LastIndex(source, operand)
	operandEvidence.Span.EndByte = operandEvidence.Span.StartByte + len(operand)
	context := binding
	if forwarded {
		binding = append(binding, at("helper_call", helperCall), at("helper_signature", signature))
		formal := at("parameter", "String data")
		formal.Span.StartByte = strings.LastIndex(source, formal.Text)
		formal.Span.EndByte = formal.Span.StartByte + len(formal.Text)
		origin.Transfers = []analysis.Evidence{at("argument", literal), formal}
		context = append(binding, formal)
	}
	def := at("java_method", method)
	def.Text = declaration
	return analysis.CandidateUse{Kind: "outbound_http_candidate", EntryKind: "http", InvocationContextID: "visit",
		CallableFacts: &analysis.Callable{Definition: def}, Sink: at("outbound_http_candidate", call), APIModel: OutboundContract("org.springframework.web.client.RestOperations"),
		Assessment: analysis.Assessment{Status: "not_run"},
		Context:    append(context, at("invoked_callable", declaration)),
		Outbound: &analysis.OutboundFacts{Operation: "RestOperations.headForHeaders", ContractID: "java-spring-head-observation-v1", DestinationOrigin: "constant",
			Provenance: &analysis.DestinationProvenance{Operand: operandEvidence, Binding: binding,
				Origins: []analysis.DestinationPath{origin}}}}
}

// Both readers accept what the Java reader writes: a direct call, a spaced
// receiver, a helper, an import and annotations beside the declarations.
func TestJavaOutboundSelectionForms(t *testing.T) {
	const field = `@Tag("c") private final RestOperations other, c;`
	const imported = "import org.springframework.web.client.RestOperations;"
	const signature = `@Tag("pass") private void pass(/*String data*/ String data)`
	for name, u := range map[string]analysis.CandidateUse{
		"direct":       javaOutboundObservation("c.headForHeaders", false),
		"forwarded":    javaOutboundObservation("c . headForHeaders", true),
		"declarations": javaOutboundFixture("this.c.headForHeaders", field, imported, signature),
	} {
		if _, err := Select(u); err != nil {
			t.Errorf("%s: rejected the original observation: %v", name, err)
		}
	}
}
