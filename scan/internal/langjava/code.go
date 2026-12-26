package langjava

import (
	"fmt"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

type codeBinding struct {
	receiver, operation, contract, kind, context string
}

var scriptBinding = codeBinding{
	receiver:  "javax.script.ScriptEngine",
	operation: "ScriptEngine.eval",
	contract:  analysispacks.JavaScriptEngineContract,
	kind:      "code_execution_candidate",
	context:   "server",
}

// A method name identifies a candidate. The sole string operand and the
// declaration of its receiver must independently support the binding.
func (f *invocation) recordCode(m *method, call *sitter.Node, args []argument, b codeBinding) {
	s := m.class.src
	gap := func(kind, detail string) {
		f.out.Gaps = append(f.out.Gaps, analysis.Gap{Kind: kind, At: parse.Span(s.file.Span.File, call), Detail: detail})
	}
	unresolved := "java_code_unresolved"
	if b.kind == analysispacks.TemplateKind {
		unresolved = "java_template_unresolved"
	}
	if len(args) != 1 {
		gap(unresolved, "Java "+b.operation+" requires one bound string operand.")
		return
	}
	arg := args[0]
	if call.EndByte()-call.StartByte() > maxExcerptBytes || f.handlerEvidence.Kind == "" {
		gap("work_limit", "Java "+b.operation+" evidence exceeds the excerpt limit.")
		return
	}
	binding, ok := f.fieldBinding(m, call, b.receiver)
	if !ok {
		gap(unresolved, "Java "+b.operation+" receiver is unresolved.")
		return
	}
	if arg.node.Kind() == "string_literal" {
		return
	}
	// A fixed actual has the same formal name as a request argument on
	// another invocation. Only this visit's binding distinguishes them.
	if actual := f.values[s.text(arg.node)].node; arg.key == "" && actual != nil && actual.Kind() == "string_literal" {
		return
	}
	if arg.key == "" || arg.dep.Source.Kind != "input_source" {
		gap(unresolved, "Java "+b.operation+" lacks a bound HTTP input.")
		return
	}
	helper, ok := f.helperEvidence(m)
	if !ok || arg.dep.Source.Span.EndByte-arg.dep.Source.Span.StartByte > maxExcerptBytes {
		gap("work_limit", "Java "+b.operation+" evidence exceeds the excerpt limit.")
		return
	}
	f.addCode(call, arg, b, binding, helper)
}

func (f *invocation) addCode(call *sitter.Node, arg argument, b codeBinding, binding, helper []analysis.Evidence) {
	s := f.handler.class.src
	sink := s.evidence(b.kind, call)
	operand := s.evidence("code_operand", arg.node)
	dep := arg.dep
	dep.SinkSlot = "code"
	dep.Transfers = append(slices.Clone(dep.Transfers), operand)
	key := b.kind
	if f.via != nil {
		key = fmt.Sprintf("%s:%d", b.kind, f.via.StartByte())
	}
	use := analysis.CandidateUse{
		ID:      parse.SnapshotID("candidate", sink, f.ctx.ID, key),
		EntryID: f.ctx.EntryID, InvocationContextID: f.ctx.ID, Kind: b.kind, Sink: sink,
		Dependencies: []analysis.Dependency{dep}, Context: append(slices.Clone(binding), helper...),
		APIModel: analysispacks.CodeContract(b.contract),
		Code: &analysis.CodeFacts{Operation: b.operation, ContractID: b.contract, ExecutionContext: b.context, Shape: "whole_program",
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
	at := parse.Span(s.file.Span.File, prior.call)
	use.Gaps = []analysis.Gap{{Kind: kind, At: at, Detail: detail}}
	var evidence []analysis.Evidence
	if at.EndByte-at.StartByte <= maxExcerptBytes {
		evidence = append(evidence, s.evidence("prior_call", prior.call))
	} else {
		evidence = append(evidence, s.evidence("prior_input", prior.input))
		if name := prior.method; name != nil && name.EndByte()-name.StartByte() <= maxExcerptBytes {
			evidence = append(evidence, s.evidence("prior_method", name))
		}
		use.Gaps = append(use.Gaps, analysis.Gap{Kind: "work_limit", At: at, Detail: "The preceding Java call exceeds the excerpt limit."})
	}
	use.Context = append(use.Context, evidence...)
	return append(evidence, use.Sink)
}
