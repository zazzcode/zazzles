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

// Only the already bound formal parameters can be locals on the straight-line
// prefix. Inherited and on-demand static members have no local declaration.
func (f *invocation) pathBinding(m *method, call *sitter.Node, simple string) ([]analysis.Evidence, bool) {
	c := m.class
	s := c.src
	receiver := call.ChildByFieldName("object")
	if receiver == nil || call.ChildByFieldName("type_arguments") != nil ||
		s.wildcardImport || s.unicodeEscape || c.node.ChildByFieldName("superclass") != nil || c.node.ChildByFieldName("interfaces") != nil {
		return nil, false
	}
	raw := s.text(receiver)
	qualified := "java.nio.file." + simple
	if (raw != simple && raw != qualified) || m.resolve(raw) != qualified {
		return nil, false
	}
	first, _, _ := strings.Cut(raw, ".")
	if _, shadowed := f.values[first]; shadowed {
		return nil, false
	}
	// The field index includes non-logger declarations and duplicate names.
	if _, shadowed := f.members[first]; shadowed {
		return nil, false
	}
	evidence := []analysis.Evidence{s.rangeEvidence("sink_binding", receiver, call.ChildByFieldName("name"))}
	if raw == simple {
		imported, ok := s.importEvidence(simple)
		if !ok {
			return nil, false
		}
		evidence = append(evidence, imported)
	}
	return evidence, true
}

// A fully resolved read can continue the prefix, including a literal with
// no request source. Keep nested calls out of the ordinary argument reader.
func (f *invocation) recordPath(m *method, call *sitter.Node) bool {
	s := m.class.src
	if s.text(call.ChildByFieldName("name")) != "readString" {
		return false
	}
	// Field lookups can walk every comment between declaration tokens.
	// Charge the direct children each time, including repeated helper visits.
	s.remaining -= int(call.DescendantCount() + m.class.node.ChildCount() + f.handler.node.ChildCount())
	if f.via != nil {
		s.remaining -= int(m.node.ChildCount())
	}
	if s.remaining < 0 {
		return false
	}
	if call.EndByte()-call.StartByte() > maxExcerptBytes {
		return f.pathGap(call, "work_limit")
	}
	outer := codeChildren(call.ChildByFieldName("arguments"))
	if len(outer) != 1 || outer[0].Kind() != "method_invocation" || s.text(outer[0].ChildByFieldName("name")) != "of" {
		return f.pathGap(call, "java_path_unresolved")
	}
	operand := outer[0]
	args, ok := s.arguments(operand, f.values)
	if !ok || len(args) != 1 {
		return f.pathGap(call, "java_path_unresolved")
	}
	context := []analysis.Evidence{s.evidence("path_operand", operand)}
	for _, binding := range []struct {
		call *sitter.Node
		name string
	}{{call, "Files"}, {operand, "Path"}} {
		evidence, ok := f.pathBinding(m, binding.call, binding.name)
		if !ok {
			return f.pathGap(call, "java_path_unresolved")
		}
		context = append(context, evidence...)
	}
	helper, ok := f.helperEvidence(m)
	params := f.handler.node.ChildByFieldName("parameters")
	if !ok || params.EndByte()-f.handler.node.StartByte() > maxExcerptBytes {
		return f.pathGap(call, "work_limit")
	}
	for _, e := range context {
		if e.Span.EndByte-e.Span.StartByte > maxExcerptBytes {
			return f.pathGap(call, "work_limit")
		}
	}
	arg := args[0]
	if arg.key == "" {
		return true
	}
	if arg.dep.Source.Kind != "input_source" {
		return f.pathGap(call, "java_path_unresolved")
	}
	context = append(context, helper...)
	f.addPath(call, arg, context, s.rangeEvidence("invoked_callable", f.handler.node, params))
	return true
}

func (f *invocation) pathGap(call *sitter.Node, kind string) bool {
	detail := "Java readString receiver or operand is unresolved."
	if kind == "work_limit" {
		detail = "Java readString evidence exceeds the excerpt limit."
	}
	f.out.Gaps = append(f.out.Gaps, analysis.Gap{Kind: kind, At: parse.Span(f.handler.class.src.file.Span.File, call), Detail: detail})
	return false
}

func (f *invocation) addPath(call *sitter.Node, arg argument, context []analysis.Evidence, handler analysis.Evidence) {
	const kind = "path_traversal_candidate"
	const slot = analysis.PathSlotFile
	const contract = analysispacks.JavaReadStringContract
	src := f.handler.class.src
	sink := src.evidence(kind, call)
	dep := arg.dep
	dep.SinkSlot = slot
	dep.Transfers = append(slices.Clone(dep.Transfers), src.evidence("path_argument", arg.node))
	// Repeated calls through a helper share the sink and invocation.
	key := kind
	if f.via != nil {
		key = fmt.Sprintf("%s:%d", kind, f.via.StartByte())
	}
	use := analysis.CandidateUse{
		ID:      parse.SnapshotID("candidate", sink, f.ctx.ID, key),
		EntryID: f.ctx.EntryID, InvocationContextID: f.ctx.ID, Kind: kind, Sink: sink,
		Dependencies: []analysis.Dependency{dep}, Context: context,
		APIModel: analysispacks.PathContract(contract),
		Path: &analysis.PathFacts{
			Operation: "Files.readString", ContractID: contract, Platform: "posix", Role: "read",
			Operands: []analysis.PathOperand{{Slot: slot, Dynamic: true, Dependencies: []int{0}, Context: []int{0}}},
			Paths:    []analysis.PathFlow{{Dependency: 0, Operand: slot, Protection: "raw", Transforms: []string{analysis.PathTransformPathObject}}},
			Guards:   []analysis.PathGuard{},
		},
		Assessment: analysis.Assessment{Status: "not_run"},
	}
	control := []analysis.Evidence{sink}
	if arg.prior != nil {
		control = src.pathPrior(&use, arg.prior)
	}
	use.Completeness = parse.PathCompleteness(&use, map[string][]analysis.Evidence{
		"invoked_callable": {handler},
		"control_flow":     control,
	}, use.Gaps, use.Gaps)
	f.out.Uses = append(f.out.Uses, use)
}

// A call that received this input can reject it before the read. The
// straight-line walk does not establish what that call did.
func (s *source) pathPrior(use *analysis.CandidateUse, prior *priorCall) []analysis.Evidence {
	const detail = "A preceding call received this input. Its effect on reaching the file read is unresolved."
	use.Path.Paths[0].Protection = "unknown"
	use.Path.Paths[0].Reason = detail
	at := parse.Span(s.file.Span.File, prior.call)
	use.Gaps = []analysis.Gap{{Kind: "java_path_prior_call", At: at, Detail: detail}}
	var evidence []analysis.Evidence
	if at.EndByte-at.StartByte <= maxExcerptBytes {
		evidence = append(evidence, s.evidence("prior_call", prior.call))
	} else {
		// Show the exact operand and the method name when the complete call
		// would be truncated. Mark the omitted context explicitly.
		evidence = append(evidence, s.evidence("prior_input", prior.input))
		name := prior.call.ChildByFieldName("name")
		if name.EndByte()-name.StartByte() <= maxExcerptBytes {
			evidence = append(evidence, s.evidence("prior_method", name))
		}
		use.Gaps = append(use.Gaps, analysis.Gap{Kind: "work_limit", At: at, Detail: "The preceding Java call exceeds the excerpt limit."})
	}
	use.Context = append(use.Context, evidence...)
	return append(evidence, use.Sink)
}
