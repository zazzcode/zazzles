package langjava

import (
	"fmt"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Positions belong to this visit, before an operation assigns any role.
type fieldInvocation struct {
	invocationID, typ string
	call              analysis.Evidence
	binding           []analysis.Evidence
	args              []fieldArgument
}

type fieldArgument struct {
	expression, origin, actual, formal analysis.Evidence
}

func (f *invocation) fieldCall(m *method, call *sitter.Node, args []argument) (fieldInvocation, bool) {
	s := m.class.src
	receiver := call.ChildByFieldName("object")
	if receiver == nil || len(args) == 0 || call.EndByte()-call.StartByte() > maxExcerptBytes {
		return fieldInvocation{}, false
	}
	member := f.receiverField(s, receiver)
	if member.instance == nil {
		return fieldInvocation{}, false
	}
	binding, ok := f.fieldBinding(m, call, member.typ)
	if !ok {
		return fieldInvocation{}, false
	}
	result := fieldInvocation{invocationID: f.ctx.ID, typ: member.typ, call: s.evidence("field_call", call), binding: binding}
	var params []*sitter.Node
	if f.via != nil {
		if f.via.EndByte()-f.via.StartByte() > maxExcerptBytes || m.node.ChildByFieldName("parameters").EndByte()-m.node.StartByte() > maxExcerptBytes {
			return fieldInvocation{}, false
		}
		params = codeChildren(m.node.ChildByFieldName("parameters"))
	}
	for _, arg := range args {
		if arg.response.declaration != nil {
			return fieldInvocation{}, false
		}
		item := fieldArgument{expression: s.evidence("argument", arg.node), origin: arg.dep.Source}
		origin := arg.node
		if origin.Kind() == "identifier" && f.via != nil {
			name := s.text(origin)
			origin = f.values[name].node
			item.actual = s.evidence("argument", origin)
			for _, param := range params {
				if s.text(param.ChildByFieldName("name")) == name {
					item.formal = s.evidence("parameter", param)
					break
				}
			}
		}
		if origin.Kind() == "string_literal" {
			item.origin = s.evidence("string_literal", origin)
		}
		result.args = append(result.args, item)
	}
	return result, true
}

func (f *invocation) recordOutbound(m *method, call *sitter.Node, args []argument) {
	const client = "org.springframework.web.client.RestOperations"
	s := m.class.src
	observed, ok := f.fieldCall(m, call, args)
	if s.text(call.ChildByFieldName("name")) != "headForHeaders" {
		return
	}
	gap := func() {
		f.out.Gaps = append(f.out.Gaps, analysis.Gap{Kind: "java_outbound_unresolved", At: parse.Span(s.file.Span.File, call), Detail: "Java headForHeaders requires a bound client and one ordinary literal destination."})
	}
	if !ok || observed.typ != client || len(args) != 1 || f.handlerEvidence.Kind == "" {
		gap()
		return
	}
	helper, ok := f.helperEvidence(m)
	arg := observed.args[0]
	// Preserve all arguments for general call evidence. Forwarding a
	// destination is narrower and requires one unambiguous formal.
	if arg.formal.Kind != "" && len(f.values) != 1 {
		gap()
		return
	}
	if !ok || arg.origin.Kind != "string_literal" || strings.HasPrefix(arg.origin.Text, `"""`) || strings.ContainsAny(arg.origin.Text, `\{}`) {
		gap()
		return
	}
	const kind = "outbound_http_candidate"
	sink := observed.call
	sink.Kind = kind
	key := kind
	if f.via != nil {
		key = fmt.Sprintf("%s:%d", kind, f.via.StartByte())
	}
	api := analysispacks.OutboundContract(client)
	arg.expression.Kind = "destination_operand"
	arg.origin.Kind = "destination_literal"
	origin := analysis.DestinationPath{Origin: analysis.DestinationConstant, Source: arg.origin}
	if arg.formal.Kind != "" {
		origin.Transfers = []analysis.Evidence{arg.actual, arg.formal}
	}
	// A helper may supply its own literal. Preserve the calling site even
	// when there is no actual-to-formal transfer in the destination path.
	binding := append(slices.Clone(observed.binding), helper...)
	context := slices.Clone(binding)
	if arg.formal.Kind != "" {
		context = append(context, arg.formal)
	}
	context = append(context, f.handlerEvidence)
	f.out.Uses = append(f.out.Uses, analysis.CandidateUse{
		ID:      parse.SnapshotID("candidate", sink, observed.invocationID, key),
		EntryID: f.ctx.EntryID, InvocationContextID: observed.invocationID, Kind: kind, Sink: sink,
		Context: context, APIModel: api, Assessment: analysis.Assessment{Status: "not_run"},
		Outbound: &analysis.OutboundFacts{
			Operation: "RestOperations.headForHeaders", ContractID: api.ID,
			DestinationOrigin: analysis.DestinationConstant,
			Provenance: &analysis.DestinationProvenance{
				Operand: arg.expression, Binding: binding,
				Origins: []analysis.DestinationPath{origin},
			},
		},
	})
}
