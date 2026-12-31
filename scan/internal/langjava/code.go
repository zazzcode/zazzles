package langjava

import (
	"fmt"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Read the fixed row once. Both switches still match the method by name.
var scriptBinding, _ = analysispacks.JavaCodeMethods.Get(analysispacks.JavaEval)

// A method name identifies a candidate. The sole string operand and the
// declaration of its receiver must independently support the binding.
func (f *invocation) recordCode(m *method, call *sitter.Node, args []argument, b analysispacks.JavaCodeMethod) {
	unresolved := "java_code_unresolved"
	if b.Kind == analysispacks.TemplateKind {
		unresolved = "java_template_unresolved"
	}
	binding, helper, ok := f.stringOperand(m, call, args, b.Receiver, b.Operation, unresolved)
	if !ok {
		return
	}
	arg := args[0]
	f.addCode(call, arg, b, binding, helper)
}

func (f *invocation) addCode(call *sitter.Node, arg argument, b analysispacks.JavaCodeMethod, binding, helper []analysis.Evidence) {
	s := f.handler.class.src
	sink := s.evidence(b.Kind, call)
	operand := s.evidence("code_operand", arg.node)
	dep := arg.dep
	dep.SinkSlot = "code"
	dep.Transfers = append(slices.Clone(dep.Transfers), operand)
	key := b.Kind
	if f.via != nil {
		key = fmt.Sprintf("%s:%d", b.Kind, f.via.StartByte())
	}
	use := analysis.CandidateUse{
		ID:      parse.SnapshotID("candidate", sink, f.ctx.ID, key),
		EntryID: f.ctx.EntryID, InvocationContextID: f.ctx.ID, Kind: b.Kind, Sink: sink,
		Dependencies: []analysis.Dependency{dep}, Context: append(slices.Clone(binding), helper...),
		APIModel: analysispacks.CodeContract(b.Contract),
		Code: &analysis.CodeFacts{Operation: b.Operation, ContractID: b.Contract, ExecutionContext: b.Context, Shape: "whole_program",
			Paths: []analysis.CommandPath{{Dependency: 0, Operand: "code", Protection: "raw"}}},
		Assessment: analysis.Assessment{Status: "not_run"},
	}
	control := []analysis.Evidence{sink}
	prior := arg.prior
	if arg.priorRead != nil {
		prior = arg.priorRead
	}
	if prior != nil {
		control = s.codePrior(&use, prior)
	}
	use.Completeness = &analysis.Completeness{
		ClaimKind: "code", Required: []string{"input_source", "sink_binding", "invoked_callable", "control_flow", "code_operand"},
		Evidence: map[string][]analysis.Evidence{
			"input_source": {dep.Source}, "sink_binding": binding, "invoked_callable": {f.handlerEvidence},
			"control_flow": control, "code_operand": {operand},
		},
		Blockers: append([]analysis.Gap{}, use.Gaps...),
		Coverage: append([]analysis.Gap{}, use.Gaps...),
		Scope:    "Java HTTP source operand and its bound receiver, input and invocation.",
	}
	f.out.Uses = append(f.out.Uses, use)
}

func (s *source) codePrior(use *analysis.CandidateUse, prior *priorCall) []analysis.Evidence {
	kind := "java_code_prior_call"
	if use.Kind == analysispacks.TemplateKind {
		kind = "java_template_prior_call"
	}
	detail := "An earlier call received this HTTP field. Its effect on reaching " + use.Code.Operation + " is unresolved."
	path := &use.Code.Paths[0]
	path.Protection, path.Reason = "unknown", detail
	evidence := s.priorEvidence(use, prior, kind, detail)
	return append(evidence, use.Sink)
}
