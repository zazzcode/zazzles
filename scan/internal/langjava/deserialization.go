package langjava

import (
	"fmt"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The reader checks the receiver against this fixed row.
var decoderMethod, _ = analysispacks.JavaDeserializationMethods.Get(analysispacks.JavaFromXML)

// A fromXML spelling alone cannot distinguish object reconstruction from
// plain parsing. Only the declared receiver and a bound String identify
// the overload. Neither establishes the receiver's configured permissions.
func (f *invocation) recordDeserialization(m *method, call *sitter.Node, args []argument) {
	binding, helper, ok := f.stringOperand(m, call, args, decoderMethod.Receiver, decoderMethod.Operation, "java_deserialization_unresolved")
	if ok {
		f.addDeserialization(call, args[0], binding, helper)
	}
}

func (f *invocation) addDeserialization(call *sitter.Node, arg argument, binding, helper []analysis.Evidence) {
	const kind = analysis.DeserializationKind
	const contract = analysispacks.JavaDeserializationContract
	s := f.handler.class.src
	sink := s.evidence(kind, call)
	operand := s.evidence("deserialization_operand", arg.node)
	dep := arg.dep
	dep.SinkSlot = "data"
	dep.Transfers = append(slices.Clone(dep.Transfers), operand)
	key := kind
	if f.via != nil {
		key = fmt.Sprintf("%s:%d", kind, f.via.StartByte())
	}
	use := analysis.CandidateUse{
		ID:      parse.SnapshotID("candidate", sink, f.ctx.ID, key),
		EntryID: f.ctx.EntryID, InvocationContextID: f.ctx.ID, Kind: kind, Sink: sink,
		Dependencies: []analysis.Dependency{dep}, Context: append(slices.Clone(binding), helper...),
		APIModel: analysispacks.DeserializationContract(contract),
		Deserialization: &analysis.DeserializationFacts{
			Operation: decoderMethod.Operation, ContractID: contract,
			Capability: analysis.DeserializationUnresolved, OptionGap: "version_unknown",
			Paths: []analysis.CommandPath{{Dependency: 0, Operand: "data", Protection: "raw"}},
		},
		Gaps:       []analysis.Gap{{Kind: "java_deserialization_type_policy", At: sink.Span, Detail: "The receiver's permitted types and configuration are unverified."}},
		Assessment: analysis.Assessment{Status: "not_run"},
	}
	control := append([]analysis.Evidence{sink}, helper...)
	prior := arg.prior
	if arg.priorRead != nil {
		prior = arg.priorRead
	}
	if prior != nil {
		control = append(control, s.deserializationPrior(&use, prior)...)
	}
	use.Completeness = &analysis.Completeness{
		ClaimKind: "deserialization", Required: []string{"input_source", "sink_binding", "invoked_callable", "control_flow", "deserialization_operand"},
		Evidence: map[string][]analysis.Evidence{
			"input_source": {dep.Source}, "sink_binding": binding, "invoked_callable": {f.handlerEvidence},
			"control_flow": control, "deserialization_operand": {operand},
		},
		Blockers: slices.Clone(use.Gaps), Coverage: slices.Clone(use.Gaps),
		Scope: "Java HTTP data operand and its bound receiver, input and invocation.",
	}
	f.out.Uses = append(f.out.Uses, use)
}

func (s *source) deserializationPrior(use *analysis.CandidateUse, prior *priorCall) []analysis.Evidence {
	const detail = "An earlier call received this HTTP field. Its effect on reaching the deserializer is unresolved."
	path := &use.Deserialization.Paths[0]
	path.Protection, path.Reason = "unknown", detail
	return s.priorEvidence(use, prior, "java_deserialization_prior_call", detail)
}
