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

// Preserve ordinary calls and statement text on an unrelated receiver.
func commandForm(call *sitter.Node) bool {
	if receiver := call.ChildByFieldName("object"); receiver != nil && receiver.Kind() == "method_invocation" {
		return true
	}
	args := codeChildren(call.ChildByFieldName("arguments"))
	return len(args) > 0 && args[0].Kind() == "array_creation_expression"
}

// Read the vector independently of the operation and receiver.
func commandArray(call *sitter.Node) (*sitter.Node, []*sitter.Node) {
	args := codeChildren(call.ChildByFieldName("arguments"))
	if len(args) != 1 || args[0].Kind() != "array_creation_expression" {
		return nil, nil
	}
	array := args[0]
	typ, dim, init := array.ChildByFieldName("type"), array.ChildByFieldName("dimensions"), array.ChildByFieldName("value")
	if typ == nil || dim == nil || dim.Kind() != "dimensions" || init == nil || init.Kind() != "array_initializer" {
		return nil, nil
	}
	// Exactly one unsized dimension and no annotations.
	count := 0
	for i := range dim.ChildCount() {
		switch dim.Child(i).Kind() {
		case "[":
			count++
		case "]", "line_comment", "block_comment":
		default:
			return nil, nil
		}
	}
	if count != 1 {
		return nil, nil
	}
	items := codeChildren(init)
	if len(items) == 0 {
		return nil, nil
	}
	return typ, items
}

// Load the runtime names once. Binding still belongs to the reader.
var commandMethod, _ = analysispacks.JavaCommandMethods.Get(analysispacks.JavaExec)

func (f *invocation) recordCommand(m *method, call *sitter.Node) bool {
	s := m.class.src
	if s.text(call.ChildByFieldName("name")) != analysispacks.JavaExec {
		return false
	}
	s.remaining -= int(call.DescendantCount() + m.class.node.ChildCount() + f.handler.node.ChildCount())
	if f.via != nil {
		s.remaining -= int(m.node.ChildCount())
	}
	if s.remaining < 0 {
		return false
	}
	if call.EndByte()-call.StartByte() > maxExcerptBytes {
		return f.commandGap(call, "work_limit")
	}
	typ, items := commandArray(call)
	if len(items) > maxArguments {
		return f.commandGap(call, "work_limit")
	}
	if typ == nil || m.resolve(s.text(typ)) != analysispacks.JavaQualifiedString {
		return f.commandGap(call, "java_command_unresolved")
	}
	binding, ok := f.commandBinding(m, call)
	if !ok {
		return f.commandGap(call, "java_command_unresolved")
	}
	helper, ok := f.helperEvidence(m)
	params := f.handler.node.ChildByFieldName("parameters")
	if !ok || params.EndByte()-f.handler.node.StartByte() > maxExcerptBytes {
		return f.commandGap(call, "work_limit")
	}
	for _, e := range binding {
		if e.Span.EndByte-e.Span.StartByte > maxExcerptBytes {
			return f.commandGap(call, "work_limit")
		}
	}
	context := append(binding, helper...)
	context = append(context, s.evidence("execution_configuration", call.ChildByFieldName("arguments")))
	use := f.commandUse(call, context)
	if !f.commandOperands(items, &use) {
		return f.commandGap(call, "java_command_unresolved")
	}
	if len(use.Dependencies) == 0 {
		return true
	}
	f.finishCommand(&use, s.rangeEvidence("invoked_callable", f.handler.node, params))
	for _, item := range items {
		if item.Kind() == "identifier" {
			f.notePrior(call, item, nil, f.values[s.text(item)])
		}
	}
	return true
}

func (f *invocation) commandGap(call *sitter.Node, kind string) bool {
	detail := "Java " + analysispacks.JavaExec + " receiver or argument vector is unresolved."
	if kind == "work_limit" {
		detail = "Java " + analysispacks.JavaExec + " exceeds the vector or excerpt limit."
	}
	f.out.Gaps = append(f.out.Gaps, analysis.Gap{Kind: kind, At: parse.Span(f.handler.class.src.file.Span.File, call), Detail: detail})
	return false
}

func (f *invocation) commandBinding(m *method, call *sitter.Node) ([]analysis.Evidence, bool) {
	getter := call.ChildByFieldName("object")
	if getter == nil || getter.Kind() != "method_invocation" || m.class.src.text(getter.ChildByFieldName("name")) != commandMethod.Getter ||
		len(codeChildren(getter.ChildByFieldName("arguments"))) != 0 || call.ChildByFieldName("type_arguments") != nil {
		return nil, false
	}
	return f.staticBinding(m, getter, call, commandMethod.Receiver)
}

func (f *invocation) commandUse(call *sitter.Node, context []analysis.Evidence) analysis.CandidateUse {
	const kind = "command_execution_candidate"
	const contract = analysispacks.JavaRuntimeContract
	sink := f.handler.class.src.evidence(kind, call)
	key := kind
	if f.via != nil {
		key = fmt.Sprintf("%s:%d", kind, f.via.StartByte())
	}
	return analysis.CandidateUse{
		ID: parse.SnapshotID("candidate", sink, f.ctx.ID, key), EntryID: f.ctx.EntryID, InvocationContextID: f.ctx.ID,
		Kind: kind, Sink: sink, Context: context, APIModel: analysispacks.CommandContract(contract),
		Command:    &analysis.CommandFacts{Operation: commandMethod.Operation, ContractID: contract, Platform: "posix", APIShellMode: "disabled", EffectiveShellMode: "unknown", ArgvShape: "literal_list"},
		Assessment: analysis.Assessment{Status: "not_run"},
	}
}

// Recover fixed actuals by position. The invocation frame already proves
// the signature, arity and the actual-to-formal association.
func (f *invocation) commandOperands(items []*sitter.Node, use *analysis.CandidateUse) bool {
	for i, item := range items {
		slot := fmt.Sprintf("%s%d", analysis.CommandSlotArgumentPrefix, i)
		if i == 0 {
			slot = analysis.CommandSlotExecutable
		} else if i == 2 && commandInterpreter(use.Command) {
			slot = analysis.CommandSlotShell
		}
		op, ok := f.commandOperand(use, item, slot)
		if !ok {
			return false
		}
		use.Command.Operands = append(use.Command.Operands, op)
	}
	return true
}

func (f *invocation) commandOperand(use *analysis.CandidateUse, item *sitter.Node, slot string) (analysis.CommandOperand, bool) {
	s := f.handler.class.src
	op := analysis.CommandOperand{Slot: slot, Context: []int{len(use.Context)}}
	operand := s.evidence("command_operand", item)
	use.Context = append(use.Context, operand)
	literal := item
	if item.Kind() == "identifier" {
		name := s.text(item)
		arg, ok := f.values[name]
		if !ok {
			return op, false
		}
		if arg.key != "" {
			if arg.dep.Source.Kind != "input_source" {
				return op, false
			}
			op.Dynamic = true
			index := len(use.Dependencies)
			op.Dependencies = []int{index}
			dep := arg.dep
			dep.SinkSlot = slot
			dep.Transfers = append(slices.Clone(dep.Transfers), operand)
			use.Dependencies = append(use.Dependencies, dep)
			path := analysis.CommandPath{Operand: slot, Dependency: index, Protection: "raw"}
			if prior := arg.priorRead; prior != nil {
				f.commandPrior(use, &path, prior)
			} else if arg.prior != nil {
				f.commandPrior(use, &path, arg.prior)
			}
			use.Command.Paths = append(use.Command.Paths, path)
			return op, true
		}
		literal = arg.node
		if literal == nil {
			return op, false
		}
		op.Context = append(op.Context, len(use.Context))
		use.Context = append(use.Context, s.evidence("argument", literal))
	}
	raw := s.text(literal)
	if literal.Kind() != "string_literal" || len(raw) < 2 || strings.HasPrefix(raw, `"""`) || strings.Contains(raw, `\`) {
		return op, false
	}
	op.Constant = raw[1 : len(raw)-1]
	return op, true
}

// The API supplies an argument vector. A literal interpreter and flag
// establish a separate shell operand only when its position is present.
func commandInterpreter(facts *analysis.CommandFacts) bool {
	exe := facts.Operands[0].Constant
	if _, ok := analysispacks.JavaInterpreters.Get(exe); !ok || facts.Operands[1].Constant != analysispacks.JavaInterpreterFlag {
		return false
	}
	facts.EffectiveShellMode = "enabled"
	facts.Interpreter = exe + " " + analysispacks.JavaInterpreterFlag
	return true
}

func (f *invocation) commandPrior(use *analysis.CandidateUse, path *analysis.CommandPath, prior *priorCall) {
	const detail = "A preceding call received this input. Its effect on reaching the Java launch is unresolved."
	s := f.handler.class.src
	path.Protection = "unknown"
	path.Reason = detail
	at := parse.Span(s.file.Span.File, prior.call)
	use.Gaps = append(use.Gaps, analysis.Gap{Kind: "java_command_prior_call", At: at, Detail: detail})
	if at.EndByte-at.StartByte <= maxExcerptBytes {
		s.appendCommandWitness(use, "prior_call", prior.call)
		return
	}
	s.appendCommandWitness(use, "prior_input", prior.input)
	if name := prior.method; name != nil && name.EndByte()-name.StartByte() <= maxExcerptBytes {
		s.appendCommandWitness(use, "prior_method", name)
	}
	use.Gaps = append(use.Gaps, analysis.Gap{Kind: "work_limit", At: at, Detail: "The preceding Java call exceeds the excerpt limit."})
}

// Multiple operand paths can share a witness. Compare source positions before
// extracting text so identical spellings at different calls stay distinct.
func (s *source) appendCommandWitness(use *analysis.CandidateUse, kind string, node *sitter.Node) {
	span := parse.Span(s.file.Span.File, node)
	if slices.ContainsFunc(use.Context, func(e analysis.Evidence) bool {
		return e.Kind == kind && e.Span == span
	}) {
		return
	}
	use.Context = append(use.Context, s.evidence(kind, node))
}

func (f *invocation) finishCommand(use *analysis.CandidateUse, handler analysis.Evidence) {
	control := []analysis.Evidence{}
	for _, e := range use.Context {
		switch e.Kind {
		case "prior_call", "prior_input", "prior_method":
			control = append(control, e)
		}
	}
	control = append(control, use.Sink)
	use.Gaps = parse.DedupeGaps(use.Gaps)
	use.Completeness = parse.CommandCompleteness(use, map[string][]analysis.Evidence{
		"invoked_callable": {handler}, "control_flow": control,
	}, use.Gaps, use.Gaps)
	f.out.Uses = append(f.out.Uses, *use)
}
