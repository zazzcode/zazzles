package analysispacks

import (
	"maps"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestJavaCodeSelection(t *testing.T) {
	const id = "java-script-engine-v1"
	const kind = "code_execution_candidate"
	const library = "javax.script.ScriptEngine"
	const operation = "ScriptEngine.eval"
	c := CodeContract(id)
	if c == nil || c.Library != library || !strings.Contains(c.Semantics, operation) || !contains(contractIDs(FamilyForName("code")), id) {
		t.Fatal("missing script contract")
	}
	valid := func() analysis.CandidateUse {
		return analysis.CandidateUse{Kind: kind, EntryKind: "http", Sink: analysis.Evidence{Span: analysis.Span{File: "Processing.java"}}, APIModel: CodeContract(id),
			Dependencies: []analysis.Dependency{{SinkSlot: "code"}},
			Code:         &analysis.CodeFacts{Operation: operation, ContractID: id, ExecutionContext: "server", Shape: "whole_program", Paths: []analysis.CommandPath{{Dependency: 0, Operand: "code", Protection: "raw"}}},
			Completeness: &analysis.Completeness{ClaimKind: "code", Evidence: map[string][]analysis.Evidence{"sink_binding": {{Kind: "sink_binding"}}}}}
	}
	u := valid()
	sel, err := Select(u)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, part := range sel.Components {
		if strings.HasPrefix(part.ID, "source.") || strings.HasPrefix(part.ID, "api.") && part.ID != "api."+id || strings.HasPrefix(part.ID, "language.") && part.ID != "language.code.java" {
			t.Errorf("unexpected component %s", part.ID)
		}
		seen[part.ID] = true
	}
	for _, want := range []string{"pack.code", "claim.code", "evidence.code", "flow.code", "entry.http", "language.code.java", "api." + id} {
		if !seen[want] {
			t.Errorf("missing %s", want)
		}
	}
	for _, role := range []string{"input_source", "sink_binding", "invoked_callable", "control_flow", "code_operand"} {
		if !contains(sel.Required, role) {
			t.Errorf("missing %s", role)
		}
	}
	Attach(&u)
	material, err := ForUse(u)
	if err != nil || len(material.Questions) != 3 || material.Contract.ID != id {
		t.Fatalf("wrong material: %v", err)
	}
	for _, bad := range []struct {
		name   string
		change func(*analysis.CandidateUse)
	}{
		{"missing dependency", func(u *analysis.CandidateUse) { u.Dependencies = nil }},
		{"extra dependency", func(u *analysis.CandidateUse) { u.Dependencies = append(u.Dependencies, u.Dependencies[0]) }},
		{"wrong slot", func(u *analysis.CandidateUse) { u.Dependencies[0].SinkSlot = "data" }},
		{"missing facts", func(u *analysis.CandidateUse) { u.Code = nil }},
		{"missing binding", func(u *analysis.CandidateUse) { u.Completeness = nil }},
		{"foreign contract", func(u *analysis.CandidateUse) { u.APIModel = CodeContract("js-eval-v1") }},
		{"foreign facts", func(u *analysis.CandidateUse) { u.Code.ContractID = "js-eval-v1" }},
		{"template claim", func(u *analysis.CandidateUse) { u.Kind = TemplateKind }},
		{"template context", func(u *analysis.CandidateUse) { u.Code.ExecutionContext = "template_engine" }},
		{"client", func(u *analysis.CandidateUse) { u.Code.ExecutionContext = "browser" }},
		{"operation", func(u *analysis.CandidateUse) { u.Code.Operation = "Other.eval" }},
		{"shape", func(u *analysis.CandidateUse) { u.Code.Shape = "partial" }},
		{"control", func(u *analysis.CandidateUse) { u.Code.Paths[0].Protection = "guarded" }},
		{"constraint", func(u *analysis.CandidateUse) { u.Code.Constraint = "unproven" }},
		{"API text", func(u *analysis.CandidateUse) { u.APIModel.Semantics = "changed" }},
		{"other operand", func(u *analysis.CandidateUse) { u.Code.Paths[0].Operand = "data" }},
	} {
		t.Run(bad.name, func(t *testing.T) {
			v := valid()
			bad.change(&v)
			if _, err := Select(v); err == nil {
				t.Fatal("accepted conflicting script facts")
			}
		})
	}
	for _, entry := range []string{"", "browser", "graphql", "grpc", analysis.FunctionEntryKind} {
		v := valid()
		v.EntryKind = entry
		if _, err := Select(v); err == nil {
			t.Errorf("accepted %q entry", entry)
		}
	}
	for _, file := range []string{"app.js", "app.ts", "app.py", "app.php"} {
		v := valid()
		v.Sink.Span.File = file
		if _, err := Select(v); err == nil {
			t.Errorf("accepted Java script API in %s", file)
		}
	}
	prior := *embedded
	prior.components = maps.Clone(embedded.components)
	prior.refs = maps.Clone(embedded.refs)
	for _, key := range []string{"language.code.java", "api." + id} {
		delete(prior.components, key)
		delete(prior.refs, key)
	}
	for _, key := range codeContracts {
		if javaCodeContract(key) {
			continue
		}
		v := valid()
		v.APIModel = CodeContract(key)
		v.Code.ContractID = key
		if _, err := Select(v); err == nil {
			t.Errorf("accepted %s on Java", key)
		}
		if strings.Contains(key, "template-source") {
			v.Kind = TemplateKind
		}
		v.Code = nil
		file := "app.js"
		if strings.HasPrefix(key, "python-") {
			file = "app.py"
		} else if strings.HasPrefix(key, "php-") {
			file = "app.php"
		}
		v.Sink.Span.File = file
		before, err := prior.selectUse(v)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		after, err := Select(v)
		if err != nil || before.Digest != after.Digest {
			t.Errorf("changed %s selection: %v", key, err)
		}
	}
}
