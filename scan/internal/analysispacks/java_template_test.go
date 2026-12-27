package analysispacks

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestJavaTemplateSelection(t *testing.T) {
	const id = "java-handlebars-inline-v1"
	const script = "java-script-engine-v1"
	makeUse := func() analysis.CandidateUse {
		return analysis.CandidateUse{Kind: TemplateKind, EntryKind: "http", APIModel: CodeContract(id),
			Sink:         analysis.Evidence{Span: analysis.Span{File: "View.java"}},
			Completeness: &analysis.Completeness{ClaimKind: "code", Evidence: map[string][]analysis.Evidence{"sink_binding": {{Kind: "sink_binding"}}}},
			Dependencies: []analysis.Dependency{{SinkSlot: "code"}},
			Code:         &analysis.CodeFacts{Operation: "Handlebars.compileInline", ContractID: id, ExecutionContext: "template_engine", Shape: "whole_program", Paths: []analysis.CommandPath{{Operand: "code", Protection: "raw"}}}}
	}
	u := makeUse()
	if u.APIModel == nil || u.APIModel.Library != "com.github.jknack.handlebars.Handlebars" || !strings.Contains(u.APIModel.Semantics, "compileInline") || !contains(codeContracts, id) {
		t.Fatal("missing inline compiler contract")
	}
	Attach(&u)
	m, err := ForUse(u)
	if err != nil || m.Contract.ID != id || len(m.Questions) != 3 {
		t.Fatalf("missing template material: %v", err)
	}
	checkFailure := func(v analysis.CandidateUse) {
		t.Helper()
		Attach(&v)
		if v.Components == nil || !strings.Contains(v.Components.Failure, id) {
			t.Errorf("rejection must identify %q, got %+v", id, v.Components)
		}
	}
	for _, file := range []string{"a.js", "a.ts", "a.py", "a.php"} {
		v := makeUse()
		v.Sink.Span.File = file
		checkFailure(v)
		if _, err := Select(v); err == nil {
			t.Errorf("accepted template API for %s", file)
		}
	}
	for _, entry := range []string{"", "browser", "graphql", "grpc", analysis.FunctionEntryKind} {
		v := makeUse()
		v.EntryKind = entry
		if _, err := Select(v); err == nil {
			t.Errorf("accepted template entry %s", entry)
		}
	}
	for _, tc := range []struct {
		name   string
		change func(*analysis.CandidateUse)
	}{
		{"missing dependency", func(v *analysis.CandidateUse) { v.Dependencies = nil }},
		{"other slot", func(v *analysis.CandidateUse) { v.Dependencies[0].SinkSlot = "data" }},
		{"extra dependency", func(v *analysis.CandidateUse) { v.Dependencies = append(v.Dependencies, v.Dependencies[0]) }},
		{"script claim", func(v *analysis.CandidateUse) { v.Kind = "code_execution_candidate" }},
		{"script context", func(v *analysis.CandidateUse) { v.Code.ExecutionContext = "server" }},
		{"script operation", func(v *analysis.CandidateUse) { v.Code.Operation = "ScriptEngine.eval" }},
		{"script API", func(v *analysis.CandidateUse) { v.APIModel = CodeContract(script) }},
		{"script facts", func(v *analysis.CandidateUse) { v.Code.ContractID = script }},
		{"script contract", func(v *analysis.CandidateUse) { v.APIModel = CodeContract(script); v.Code.ContractID = script }},
		{"template on script", func(v *analysis.CandidateUse) {
			v.Code.ExecutionContext = "server"
			v.Kind = "code_execution_candidate"
			v.Code.Operation = "ScriptEngine.eval"
		}},
		{"resource", func(v *analysis.CandidateUse) { v.Code.Operation = "Handlebars.compile" }},
		{"foreign template", func(v *analysis.CandidateUse) {
			v.Code.ContractID = "python-template-source-v1"
			v.APIModel = CodeContract(v.Code.ContractID)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := makeUse()
			tc.change(&v)
			if tc.name == "script context" {
				checkFailure(v)
			}
			if _, err := Select(v); err == nil {
				t.Fatal("accepted exchanged template facts")
			}
		})
	}
}
