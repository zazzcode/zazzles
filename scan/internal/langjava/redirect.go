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

// The receiver and destination have separate bindings. A declared type
// identifies the source-level operation only when its contract is known.
type responseBinding struct {
	declaration, actual, formal *sitter.Node
	typ                         string
}

func (m *method) responseType(p *sitter.Node) string {
	s := m.class.src
	if s.wildcardImport || s.unicodeEscape || len(httpAnnotations(modifiersOf(p))) != 0 {
		return ""
	}
	name := m.resolve(s.text(p.ChildByFieldName("type")))
	if s.declaresType(name) {
		return ""
	}
	return name
}

func (f *invocation) redirectReceiver(m *method, call *sitter.Node) (responseBinding, string) {
	receiver := call.ChildByFieldName("object")
	if receiver == nil || receiver.Kind() != "identifier" || call.ChildByFieldName("type_arguments") != nil {
		return responseBinding{}, ""
	}
	binding := f.values[m.class.src.text(receiver)].response
	if binding.declaration == nil {
		return responseBinding{}, ""
	}
	return binding, binding.typ
}

const servletResponse = "jakarta.servlet.http.HttpServletResponse"

// A mapped method can have a response type or signature we cannot bind.
// Inspect only direct calls in its straight-line prefix. Keep the location,
// without creating an HTTP invocation or inferring a destination.
func (m *method) unboundRedirects(out *analysis.AnalysisReport) {
	s := m.class.src
	for _, stmt := range codeChildren(m.body) {
		if stmt.Kind() != "expression_statement" && stmt.Kind() != "return_statement" {
			return
		}
		children := codeChildren(stmt)
		if len(children) != 1 || children[0].Kind() != "method_invocation" {
			return
		}
		call := children[0]
		if s.text(call.ChildByFieldName("name")) == "sendRedirect" {
			out.Gaps = append(out.Gaps, analysis.Gap{Kind: "java_redirect_unresolved", At: parse.Span(s.file.Span.File, call), Detail: "Java HTTP signature cannot establish the redirect receiver and its input."})
		}
		if stmt.Kind() == "return_statement" {
			return
		}
	}
}

func (f *invocation) recordRedirect(m *method, call *sitter.Node, args []argument) {
	s := m.class.src
	name := s.text(call.ChildByFieldName("name"))
	binding, typ := f.redirectReceiver(m, call)
	if name != "sendRedirect" && (binding.declaration == nil || !strings.HasSuffix(name, "Redirect")) {
		return
	}
	gap := func(kind, detail string) {
		f.out.Gaps = append(f.out.Gaps, analysis.Gap{Kind: kind, At: parse.Span(s.file.Span.File, call), Detail: detail})
	}
	if name != "sendRedirect" || typ != servletResponse || len(args) != 1 {
		gap("java_redirect_unresolved", "Java redirect operation, receiver or destination is unresolved.")
		return
	}
	arg := args[0]
	if arg.node.Kind() == "string_literal" {
		return
	}
	if actual := f.values[s.text(arg.node)].node; arg.key == "" && actual != nil && actual.Kind() == "string_literal" {
		return
	}
	if arg.key == "" || arg.dep.Source.Kind != "input_source" {
		gap("java_redirect_unresolved", "Java redirect destination lacks a bound HTTP input.")
		return
	}

	helper, ok := f.helperEvidence(m)
	if !ok || f.redirectHandler.Kind == "" || call.EndByte()-call.StartByte() > maxExcerptBytes {
		gap("work_limit", "Java redirect evidence exceeds the excerpt limit.")
		return
	}
	receiver := call.ChildByFieldName("object")
	evidence := []analysis.Evidence{s.rangeEvidence("sink_binding", receiver, call.ChildByFieldName("name")), s.evidence("response_parameter", binding.declaration)}
	if binding.actual != nil {
		evidence = append(evidence, s.evidence("response_argument", binding.actual), s.evidence("response_parameter", binding.formal))
	}
	for _, p := range []*sitter.Node{binding.declaration, binding.formal} {
		if p != nil && s.text(p.ChildByFieldName("type")) != servletResponse {
			imported, ok := s.importEvidence("HttpServletResponse")
			if !ok || imported.Span.EndByte-imported.Span.StartByte > maxExcerptBytes {
				gap("work_limit", "Java redirect import evidence is incomplete.")
				return
			}
			evidence = append(evidence, imported)
			break
		}
	}
	if arg.priorRead != nil {
		arg.prior = arg.priorRead
	}
	f.addRedirect(call, arg, evidence, helper, f.redirectHandler)
}

func (f *invocation) addRedirect(call *sitter.Node, arg argument, binding, helper []analysis.Evidence, handler analysis.Evidence) {
	const kind = "open_redirect_candidate"
	const contract = analysispacks.JavaRedirectContract
	s := f.handler.class.src
	sink := s.evidence(kind, call)
	operand := s.evidence("redirect_operand", arg.node)
	dep := arg.dep
	dep.SinkSlot = "destination"
	dep.Transfers = append(slices.Clone(dep.Transfers), operand)
	key := kind
	if f.via != nil {
		key = fmt.Sprintf("%s:%d", kind, f.via.StartByte())
	}
	use := analysis.CandidateUse{
		ID: parse.SnapshotID("candidate", sink, f.ctx.ID, key), EntryID: f.ctx.EntryID, InvocationContextID: f.ctx.ID, Kind: kind, Sink: sink,
		Dependencies: []analysis.Dependency{dep}, Context: append(slices.Clone(binding), helper...),
		APIModel: analysispacks.RedirectContract(contract),
		Redirect: &analysis.RedirectFacts{Operation: "HttpServletResponse.sendRedirect", ContractID: contract, DestinationOrigin: analysis.DestinationRequest,
			Paths: []analysis.CommandPath{{Dependency: 0, Operand: "destination", Protection: "raw"}}},
		Assessment: analysis.Assessment{Status: "not_run"},
	}
	control := []analysis.Evidence{sink}
	if arg.prior != nil {
		const detail = "An earlier call received this HTTP field. Its effect on reaching the redirect is unresolved."
		path := &use.Redirect.Paths[0]
		path.Protection, path.Reason = "unknown", detail
		at := parse.Span(s.file.Span.File, arg.prior.call)
		use.Gaps = []analysis.Gap{{Kind: "java_redirect_prior_call", At: at, Detail: detail}}
		if at.EndByte-at.StartByte <= maxExcerptBytes {
			control = append(control, s.evidence("prior_call", arg.prior.call))
		} else {
			control = append(control, s.evidence("prior_input", arg.prior.input))
			use.Gaps = append(use.Gaps, analysis.Gap{Kind: "work_limit", At: at, Detail: "The preceding Java call exceeds the excerpt limit."})
		}
		use.Context = append(use.Context, control[1:]...)
	}
	use.Completeness = &analysis.Completeness{ClaimKind: "redirect", Required: []string{"input_source", "sink_binding", "invoked_callable", "control_flow", "redirect_operand"},
		Evidence: map[string][]analysis.Evidence{"input_source": {dep.Source}, "sink_binding": binding, "invoked_callable": {handler}, "control_flow": control, "redirect_operand": {operand}},
		Blockers: append([]analysis.Gap{}, use.Gaps...), Coverage: append([]analysis.Gap{}, use.Gaps...),
		Scope: "Java HTTP redirect destination and its bound response, input and invocation."}
	f.out.Uses = append(f.out.Uses, use)
}
