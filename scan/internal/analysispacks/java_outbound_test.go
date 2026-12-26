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
		{"receiver prefix", func(v *analysis.CandidateUse) {
			receiver := v.Context[0]
			receiver.Text = "c"
			receiver.Span.EndByte = receiver.Span.StartByte + 1
			v.Context[0], v.Outbound.Provenance.Binding[0] = receiver, receiver
		}},
		{"client name", func(v *analysis.CandidateUse) {
			receiver := v.Context[0]
			receiver.Text = "d.headForHeaders"
			v.Sink.Text = strings.Replace(v.Sink.Text, "c.headForHeaders", "d.headForHeaders", 1)
			v.Context[0], v.Outbound.Provenance.Binding[0] = receiver, receiver
		}},
		{"method spelling", func(v *analysis.CandidateUse) {
			receiver := v.Context[0]
			receiver.Text = "c.readForHeaders"
			v.Sink.Text = strings.Replace(v.Sink.Text, "headForHeaders", "readForHeaders", 1)
			v.Context[0], v.Outbound.Provenance.Binding[0] = receiver, receiver
		}},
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

func TestJavaOutboundSelectionReceiver(t *testing.T) {
	for _, tc := range []struct {
		name, receiver string
		forwarded      bool
	}{
		{"direct", "c.headForHeaders", false},
		{"forwarded", "c . headForHeaders", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := javaOutboundObservation(tc.receiver, tc.forwarded)
			if _, err := Select(u); err != nil {
				t.Fatalf("rejected the original observation: %v", err)
			}
			receiver := u.Context[0]
			offset := strings.LastIndex(u.Sink.Text, receiver.Text)
			if offset <= len(receiver.Text) {
				t.Fatal("missing repeated receiver in comment")
			}
			receiver.Span.StartByte += offset
			receiver.Span.EndByte += offset
			u.Context[0], u.Outbound.Provenance.Binding[0] = receiver, receiver
			if _, err := Select(u); err == nil {
				t.Error("accepted a receiver inside a comment")
			}
		})
	}
}

func TestJavaOutboundSelectionDeclaration(t *testing.T) {
	const field = `@Tag("c") private final RestOperations other, c;`
	const imported = "import org.springframework.web.client.RestOperations;"
	const signature = `@Tag("pass") private void pass(/*String data*/ String data)`
	fixture := func() analysis.CandidateUse {
		return javaOutboundFixture("this.c.headForHeaders", field, imported, signature)
	}
	if _, err := Select(fixture()); err != nil {
		t.Fatalf("rejected original declarations: %v", err)
	}
	for _, tc := range []struct {
		name, old, replacement string
		index                  int
	}{
		{"field name", ", c;", ", d;", 1},
		{"field type", "RestOperations", "RestTransports", 1},
		{"nonfinal field", "final ", "      ", 1},
		{"static field", "private", "static ", 1},
		{"foreign import", "org.", "com.", 2},
		{"helper target", "this.pass", "this.send", 3},
		{"helper qualifier", "this.pass", "that.pass", 3},
		{"helper visibility", "private", "public ", 4},
		{"helper name", "void pass", "void send", 4},
		{"extra slot", "/*String data*/", "String extra,  ", 4},
		{"formal type", "String data)", "Object data)", 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := fixture()
			changed := v.Context[tc.index]
			if len(tc.old) != len(tc.replacement) || !strings.Contains(changed.Text, tc.old) {
				t.Fatalf("invalid substitution in %q", changed.Text)
			}
			changed.Text = strings.Replace(changed.Text, tc.old, tc.replacement, 1)
			v.Context[tc.index], v.Outbound.Provenance.Binding[tc.index] = changed, changed
			if tc.name == "formal type" {
				formal := v.Context[5]
				formal.Text = "Object data"
				v.Context[5], v.Outbound.Provenance.Origins[0].Transfers[1] = formal, formal
			}
			if _, err := Select(v); err == nil {
				t.Fatal("accepted inconsistent declaration")
			}
		})
	}
	t.Run("formal in comment", func(t *testing.T) {
		v := fixture()
		formal := v.Context[5]
		start := v.Context[4].Span.StartByte + strings.Index(signature, "/*String data*/") + 2
		formal.Span.StartByte, formal.Span.EndByte = start, start+len(formal.Text)
		v.Context[5], v.Outbound.Provenance.Origins[0].Transfers[1] = formal, formal
		if _, err := Select(v); err == nil {
			t.Fatal("accepted a formal inside a comment")
		}
	})
}

func TestJavaOutboundParameterScope(t *testing.T) {
	const field = "final org.springframework.web.client.RestOperations data;"
	const helper = "private void pass(String data)"
	for _, tc := range []struct {
		receiver string
		valid    bool
	}{
		{"this.data.headForHeaders", true},
		{"data.headForHeaders", false},
	} {
		u := javaOutboundFixture(tc.receiver, field, "", helper)
		if _, err := Select(u); (err == nil) != tc.valid {
			t.Errorf("%s with matching parameter, got %v", tc.receiver, err)
		}
	}
}
