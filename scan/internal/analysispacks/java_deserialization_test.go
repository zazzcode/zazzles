package analysispacks

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestJavaDeserializationSelection(t *testing.T) {
	const id = "java-xstream-string-v1"
	valid := func() analysis.CandidateUse {
		return analysis.CandidateUse{
			Kind: analysis.DeserializationKind, EntryKind: "http",
			Sink: analysis.Evidence{Span: analysis.Span{File: "Reader.java"}}, APIModel: DeserializationContract(id),
			Dependencies: []analysis.Dependency{{SinkSlot: "data"}},
			Deserialization: &analysis.DeserializationFacts{Operation: "XStream.fromXML", ContractID: id,
				Capability: analysis.DeserializationUnresolved, OptionGap: "version_unknown",
				Paths: []analysis.CommandPath{{Operand: "data", Protection: "raw"}}},
			Gaps:         []analysis.Gap{{Kind: "java_deserialization_type_policy", At: analysis.Span{File: "Reader.java"}}},
			Completeness: &analysis.Completeness{ClaimKind: "deserialization", Evidence: map[string][]analysis.Evidence{"sink_binding": {{Kind: "sink_binding"}}}},
		}
	}
	u := valid()
	if u.APIModel == nil || u.APIModel.Library != "com.thoughtworks.xstream.XStream" || !strings.Contains(u.APIModel.Semantics, "fromXML") || !contains(deserializationContracts, id) {
		t.Fatal("missing string decoder contract")
	}
	Attach(&u)
	m, err := ForUse(u)
	if err != nil || m.Contract.ID != id || len(m.Questions) != 4 {
		t.Fatalf("missing decoder material: %v", err)
	}
	if !strings.Contains(m.Guidelines.Body, "type permissions") || strings.Contains(m.Guidelines.Body, "PHP") {
		t.Error("expected guidance for the Java receiver")
	}
	if embedded.components["api."+id].CompiledOwner != "internal/langjava/deserialization.go" {
		t.Error("missing Java decoder component owner")
	}
	for _, tc := range []struct{ file, api string }{
		{"a.js", JSYAML}, {"a.ts", NodeSerialize}, {"a.py", PythonYAML}, {"a.php", PHPUnserialize},
	} {
		v := valid()
		v.Sink.Span.File = tc.file
		v.Gaps[0].At = v.Sink.Span
		if _, err := Select(v); err == nil {
			t.Errorf("accepted Java decoder in %s", tc.file)
		}
		v.APIModel = DeserializationContract(tc.api)
		if _, err := Select(v); err == nil {
			t.Errorf("accepted Java decoder facts with %s in %s", tc.api, tc.file)
		}
		v.Deserialization = nil
		v.Gaps = nil
		if _, err := Select(v); err != nil {
			t.Errorf("original %s selection failed: %v", tc.api, err)
		}
	}
	for _, entry := range []string{"", "graphql", "grpc", "browser", analysis.FunctionEntryKind} {
		v := valid()
		v.EntryKind = entry
		if _, err := Select(v); err == nil {
			t.Errorf("accepted %q entry", entry)
		}
	}
	for _, key := range deserializationContracts {
		if key == id {
			continue
		}
		v := valid()
		v.APIModel = DeserializationContract(key)
		v.Deserialization.ContractID = key
		if _, err := Select(v); err == nil {
			t.Errorf("accepted %s on Java", key)
		}
	}
	for _, tc := range []struct {
		name   string
		change func(*analysis.CandidateUse)
	}{
		{"API", func(v *analysis.CandidateUse) { v.APIModel = DeserializationContract(PythonYAML) }},
		{"facts", func(v *analysis.CandidateUse) { v.Deserialization.ContractID = PHPUnserialize }},
		{"operation", func(v *analysis.CandidateUse) { v.Deserialization.Operation = "parse" }},
		{"capability", func(v *analysis.CandidateUse) {
			v.Deserialization.Capability = analysis.DeserializationObjectInjection
			v.Deserialization.OptionGap = ""
		}},
		{"version", func(v *analysis.CandidateUse) { v.Deserialization.Version = "1.0" }},
		{"option", func(v *analysis.CandidateUse) { v.Deserialization.Option = "Allow" }},
		{"option gap", func(v *analysis.CandidateUse) { v.Deserialization.OptionGap = "loader_unresolved" }},
		{"type permissions", func(v *analysis.CandidateUse) { v.Gaps = nil }},
		{"operand", func(v *analysis.CandidateUse) { v.Deserialization.Paths[0].Operand = "code" }},
		{"missing slot", func(v *analysis.CandidateUse) { v.Dependencies = nil }},
		{"extra slot", func(v *analysis.CandidateUse) { v.Dependencies = append(v.Dependencies, v.Dependencies[0]) }},
		{"wrong slot", func(v *analysis.CandidateUse) { v.Dependencies[0].SinkSlot = "code" }},
		{"guarded path", func(v *analysis.CandidateUse) { v.Deserialization.Paths[0].Protection = "guarded" }},
		{"controls", func(v *analysis.CandidateUse) {
			v.Deserialization.Controls = []analysis.DeserializationControl{{Kind: analysis.DeserializationClassList}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := valid()
			tc.change(&v)
			if _, err := Select(v); err == nil {
				t.Fatal("accepted conflicting decoder facts")
			}
		})
	}
}
