package langjava

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Count the syntax revisited through calls, including repeated expansions
// of one large helper. Each path stops after a single helper.
const maxExpansion = maxNodes
const maxArguments = 16

type argument struct {
	response         responseBinding
	node             *sitter.Node
	prior, priorRead *priorCall
	container, key   string
	dep              analysis.Dependency
}

// Retain the input separately. A long call can hide it beyond the excerpt.
type priorCall struct {
	call, input, method *sitter.Node
}

type invocation struct {
	handlerEvidence analysis.Evidence
	handler         *method
	out             *analysis.AnalysisReport
	ctx             *analysis.InvocationContext
	members         classFields
	// Every formal has a binding, even when the actual is a fixed literal.
	// A helper visit replaces both the bindings and their incoming call.
	values map[string]argument
	via    *sitter.Node
}

func (m *method) analyze(out *analysis.AnalysisReport, ctx analysis.InvocationContext, members classFields, response *sitter.Node) {
	values := map[string]argument{}
	for _, in := range ctx.Inputs {
		part := "query"
		if in.Role == "http.header" {
			part = "headers"
		}
		values[in.Parameter] = argument{container: part, key: in.Projection[0], dep: analysis.Dependency{Source: in.Origin.Evidence[0]}}
	}
	frame := invocation{handler: m, out: out, ctx: &ctx, members: members, values: values}
	s := m.class.src
	params := m.node.ChildByFieldName("parameters")
	if params.EndByte()-m.node.StartByte() <= maxExcerptBytes {
		frame.handlerEvidence = s.rangeEvidence("invoked_callable", m.node, params)
	}
	if response == nil && len(ctx.Inputs) != 0 {
		frame.visit(m, codeChildren(m.body), ordinaryCalls)
		return
	}
	phase := responseHandlers
	if len(ctx.Inputs) == 0 {
		// Only a fixed observation can originate in a handler with no
		// request fields. Spend only work left by all earlier handlers.
		phase = fixedHandlers
	}
	if response != nil {
		// The servlet response binds to a formal, never to an HTTP field.
		// Defer newly recognized handlers so existing entries keep their work.
		name := s.text(response.ChildByFieldName("name"))
		values[name] = argument{response: responseBinding{declaration: response, typ: servletResponse}}
	}
	s.pending = append(s.pending, pendingCall{phase: phase, frame: frame, method: m, statements: codeChildren(m.body), at: len(out.Uses)})
}

// The transfer names alone do not show which actual filled each formal.
// Keep both lists in full or let the operation report missing evidence.
func (f *invocation) helperEvidence(m *method) ([]analysis.Evidence, bool) {
	via := f.via
	if via == nil {
		return nil, true
	}
	params := m.node.ChildByFieldName("parameters")
	if via.EndByte()-via.StartByte() > maxExcerptBytes || params.EndByte()-m.node.StartByte() > maxExcerptBytes {
		return nil, false
	}
	src := m.class.src
	return []analysis.Evidence{
		src.evidence("helper_call", via),
		src.rangeEvidence("helper_signature", m.node, params),
	}, true
}

// Only the already bound formal parameters can be locals on the straight-line
// prefix. Inherited and on-demand static members have no local declaration.
func (f *invocation) staticBinding(m *method, call, operation *sitter.Node, qualified string) ([]analysis.Evidence, bool) {
	c := m.class
	s := c.src
	receiver := call.ChildByFieldName("object")
	if receiver == nil || call.ChildByFieldName("type_arguments") != nil ||
		s.wildcardImport || s.unicodeEscape || c.node.ChildByFieldName("superclass") != nil || c.node.ChildByFieldName("interfaces") != nil {
		return nil, false
	}
	raw := s.text(receiver)
	simple := qualified[strings.LastIndexByte(qualified, '.')+1:]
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
	evidence := []analysis.Evidence{s.rangeEvidence("sink_binding", receiver, operation.ChildByFieldName("name"))}
	if raw == simple {
		imported, ok := s.importEvidence(simple)
		if !ok {
			return nil, false
		}
		evidence = append(evidence, imported)
	}
	return evidence, true
}

// Preserve earlier results under the file limit. Each extension spends
// only the work remaining after the preceding traversal. A single ordered
// queue keeps calls in their original positions across handlers and helpers.
type pass uint8

const (
	ordinaryCalls pass = iota
	fileReads
	statementsSQL
	launches
	responseHandlers
	fixedHandlers
)

type pendingCall struct {
	phase      pass
	sql        *sitter.Node
	frame      invocation
	method     *method
	statements []*sitter.Node
	at         int
}

func (s *source) resume(out *analysis.AnalysisReport, phase pass) {
	// Skip unused phases without copying any recorded uses.
	if !slices.ContainsFunc(s.pending, func(p pendingCall) bool { return p.phase == phase }) {
		return
	}
	pending := s.pending
	s.pending = nil
	if s.remaining < 0 {
		return
	}
	// Reinsert each continuation in traversal order. Copy at most the
	// interrupted file's suffix, never the accumulated uses of earlier files.
	start := pending[0].at
	tail := slices.Clone(out.Uses[start:])
	out.Uses = out.Uses[:start]
	for _, p := range pending {
		if s.remaining < 0 {
			break
		}
		n := p.at - start
		out.Uses = append(out.Uses, tail[:n]...)
		tail, start = tail[n:], p.at
		if p.phase > phase {
			p.at = len(out.Uses)
			s.pending = append(s.pending, p)
			continue
		}
		if p.sql != nil && !p.frame.recordSQLText(p.method, p.sql, len(p.statements) > 0) {
			continue
		}
		if len(p.statements) > 0 {
			p.frame.visit(p.method, p.statements, phase)
		}
	}
	out.Uses = append(out.Uses, tail...)
}

func (f *invocation) visit(m *method, statements []*sitter.Node, phase pass) {
	src := m.class.src
	if src.remaining < 0 {
		return
	}
	// Only a straight-line prefix with side-effect-free argument expressions
	// preserves these parameter bindings. A write, branch or closure ends it.
	for i, stmt := range statements {
		if stmt.Kind() != "expression_statement" && stmt.Kind() != "return_statement" {
			return
		}
		children := codeChildren(stmt)
		if len(children) != 1 || children[0].Kind() != "method_invocation" {
			return
		}
		call := children[0]
		args, ok := src.arguments(call, f.values)
		receiver := call.ChildByFieldName("object")
		if receiver != nil && receiver.Kind() == "method_invocation" && src.text(call.ChildByFieldName("name")) == "exec" {
			ok = false
		}
		if !ok {
			f.recordOperation(m, call, nil, false)
			if phase == fixedHandlers || !f.nestedCall(m, call, statements[i:], phase) || stmt.Kind() == "return_statement" || src.remaining < 0 {
				return
			}
			continue
		}
		if receiver == nil || receiver.Kind() == "this" {
			if !f.visitHelper(m, call, args, phase) {
				f.recordOperation(m, call, args, false)
			}
		} else {
			f.recordOperation(m, call, args, phase == responseHandlers)
			if receiver.Kind() != "identifier" && !(receiver.Kind() == "field_access" && src.text(receiver.ChildByFieldName("object")) == "this") {
				return
			}
			f.recordLog(m, call, args)
			// With ordinary arguments a statement needs at least one
			// fixed piece and one request value in separate positions.
			if receiver.Kind() == "identifier" && mixedArguments(args) {
				f.statement(m, call, nil, phase)
			}
		}
		if stmt.Kind() == "return_statement" || src.remaining < 0 {
			return
		}
		// A helper inherits what happened before its call, never the call itself.
		// Looking up a method can walk every comment before its name.
		// Capture it once for an oversized call, even if many reads follow.
		var method *sitter.Node
		if call.EndByte()-call.StartByte() > maxExcerptBytes {
			method = call.ChildByFieldName("name")
		}
		for _, a := range args {
			f.notePrior(call, a.node, method, a)
		}
		if receiver != nil && receiver.Kind() == "identifier" {
			f.notePrior(call, receiver, method, f.values[src.text(receiver)])
		}
	}
}

// Resolve a local helper first. A name can identify an unresolved
// candidate, but never establishes its receiver or operand. A response
// call with a readable empty argument list also has a nil args slice.
func (f *invocation) recordOperation(m *method, call *sitter.Node, args []argument, responseCall bool) {
	f.recordOutbound(m, call, args)
	if len(f.ctx.Inputs) == 0 {
		return
	}
	switch m.class.src.text(call.ChildByFieldName("name")) {
	case "fromXML":
		f.recordDeserialization(m, call, args)
	case "compileInline":
		f.recordCode(m, call, args, templateBinding)
	case "eval":
		f.recordCode(m, call, args, scriptBinding)
	case "sendRedirect":
		f.recordRedirect(m, call, args)
	default:
		if responseCall {
			f.recordRedirect(m, call, args)
		}
	}
}

// Resolve a local call before considering its name as an operation.
// A bound helper can contain its own verified operation or none at all.
func (f *invocation) visitHelper(m *method, call *sitter.Node, args []argument, phase pass) bool {
	if f.via != nil || call.ChildByFieldName("type_arguments") != nil {
		return false
	}
	target := m.class.methods[m.class.src.text(call.ChildByFieldName("name"))]
	if target == nil || target == m {
		return false
	}
	bound := target.bind(args)
	if bound == nil {
		return false
	}
	child := *f
	child.values, child.via = bound, call
	child.visit(target, codeChildren(target.body), phase)
	return true
}

// Keep the preceding call or its bounded witnesses in source order.
// The operation determines the effect on its own path.
func (s *source) priorEvidence(use *analysis.CandidateUse, prior *priorCall, kind, detail string) []analysis.Evidence {
	at := parse.Span(s.file.Span.File, prior.call)
	use.Gaps = append(use.Gaps, analysis.Gap{Kind: kind, At: at, Detail: detail})
	var evidence []analysis.Evidence
	if at.EndByte-at.StartByte <= maxExcerptBytes {
		evidence = append(evidence, s.evidence("prior_call", prior.call))
	} else {
		// Show the exact operand and the method name when the complete call
		// would be truncated. Mark the omitted context explicitly.
		evidence = append(evidence, s.evidence("prior_input", prior.input))
		if name := prior.method; name != nil && name.EndByte()-name.StartByte() <= maxExcerptBytes {
			evidence = append(evidence, s.evidence("prior_method", name))
		}
		use.Gaps = append(use.Gaps, analysis.Gap{Kind: "work_limit", At: at, Detail: "The preceding Java call exceeds the excerpt limit."})
	}
	use.Context = append(use.Context, evidence...)
	return evidence
}

// Different parameters can read the same HTTP field. Track uncertainty by
// field within this invocation, retaining each parameter's own source span.
func (f *invocation) notePrior(call, input, method *sitter.Node, a argument) {
	f.noteCall(call, input, method, a, false)
}

// Keep a completed read for later launches. Prior read-only reports
// retain their evidence about unclassified operations unchanged.
func (f *invocation) noteCall(call, input, method *sitter.Node, a argument, read bool) {
	if a.key == "" || a.prior != nil || (read && a.priorRead != nil) {
		return
	}
	prior := &priorCall{call: call, input: input, method: method}
	for name, bound := range f.values {
		if bound.container != a.container {
			continue
		}
		if bound.key == a.key || (a.container == "headers" && strings.EqualFold(bound.key, a.key)) {
			if read {
				bound.priorRead = prior
			} else {
				bound.prior = prior
			}
			f.values[name] = bound
		}
	}
}

func (s *source) arguments(call *sitter.Node, values map[string]argument) ([]argument, bool) {
	var args []argument
	for _, node := range parse.Children(call.ChildByFieldName("arguments")) {
		var a argument
		switch node.Kind() {
		case "line_comment", "block_comment":
			continue
		case "string_literal":
		case "identifier":
			var known bool
			a, known = values[s.text(node)]
			if !known {
				return nil, false
			}
		default:
			return nil, false
		}
		if len(args) >= maxArguments {
			return nil, false
		}
		a.node = node
		args = append(args, a)
	}
	return args, true
}

// A name with any overload is absent from the method table. A private,
// final or static method cannot select an override on a subclass.
func (m *method) bind(args []argument) map[string]argument {
	// Charge before reading the signature. An unsupported declaration may
	// itself have many parameters and be called repeatedly.
	m.class.src.remaining -= int(m.node.DescendantCount())
	if m.class.src.remaining < 0 || len(args) == 0 || m.node.ChildByFieldName("type_parameters") != nil {
		return nil
	}
	mods := modifiersOf(m.node)
	fixed := false
	if mods != nil {
		for i := range mods.ChildCount() {
			switch mods.Child(i).Kind() {
			case "private", "final", "static":
				fixed = true
			}
		}
	}
	if !fixed {
		return nil
	}
	params := codeChildren(m.node.ChildByFieldName("parameters"))
	if len(args) != len(params) {
		return nil
	}
	src := m.class.src
	bound := map[string]argument{}
	for i, p := range params {
		if p.Kind() != "formal_parameter" || p.ChildByFieldName("dimensions") != nil {
			return nil
		}
		name := src.text(p.ChildByFieldName("name"))
		if _, duplicate := bound[name]; duplicate || name == "" {
			return nil
		}
		a := args[i]
		if a.response.declaration != nil {
			if m.responseType(p) != servletResponse {
				return nil
			}
			a.response.actual, a.response.formal = a.node, p
		} else if m.resolve(src.text(p.ChildByFieldName("type"))) != "java.lang.String" {
			return nil
		}
		if a.key != "" {
			a.dep.Transfers = []analysis.Evidence{src.evidence("argument", a.node), src.evidence("parameter", p)}
		}
		bound[name] = a
	}
	return bound
}

func mixedArguments(args []argument) bool {
	for i := 1; i < len(args); i++ {
		if (args[i].key == "") != (args[0].key == "") {
			return true
		}
	}
	return false
}

// Continue past nested expressions only after the operation and every
// argument have been read. Each new form gets the remaining work budget.
func (f *invocation) nestedCall(m *method, call *sitter.Node, rest []*sitter.Node, phase pass) bool {
	s := m.class.src
	if s.text(call.ChildByFieldName("name")) == "exec" && commandForm(call) {
		if phase < launches {
			s.pending = append(s.pending, pendingCall{phase: launches, frame: *f, method: m, statements: rest, at: len(f.out.Uses)})
			return false
		}
		return f.recordCommand(m, call)
	}
	if s.text(call.ChildByFieldName("name")) == "readString" {
		if phase < fileReads {
			s.pending = append(s.pending, pendingCall{phase: fileReads, frame: *f, method: m, statements: rest, at: len(f.out.Uses)})
			return false
		}
		if f.recordPath(m, call) {
			return true
		}
		if s.remaining < 0 {
			return false
		}
		// A different receiver can have the same method name. Retain
		// the path gap. A nested method argument rules out SQL as well.
		for _, operand := range codeChildren(call.ChildByFieldName("arguments")) {
			if operand.Kind() == "method_invocation" {
				return false
			}
		}
	}
	receiver := call.ChildByFieldName("object")
	if receiver == nil || receiver.Kind() != "identifier" {
		return false
	}
	tail := rest[1:]
	if rest[0].Kind() == "return_statement" {
		tail = nil
	}
	return f.statement(m, call, tail, phase)
}

// A nil tail records only the call. Its ordinary arguments already
// updated the earlier-call evidence in visit. Never replay those effects.
func (f *invocation) statement(m *method, call *sitter.Node, tail []*sitter.Node, phase pass) bool {
	if phase >= statementsSQL {
		return f.recordSQLText(m, call, len(tail) > 0)
	}
	s := m.class.src
	s.pending = append(s.pending, pendingCall{phase: statementsSQL, frame: *f, method: m, sql: call, statements: tail, at: len(f.out.Uses)})
	return false
}

// A mapped method can have a response type or signature we cannot bind.
// Inspect only direct calls in its straight-line prefix. Keep the location,
// without creating an HTTP invocation or inferring a destination.
func (m *method) unboundOperations(out *analysis.AnalysisReport) {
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
		switch s.text(call.ChildByFieldName("name")) {
		case "headForHeaders":
			out.Gaps = append(out.Gaps, analysis.Gap{Kind: "java_outbound_unresolved", At: parse.Span(s.file.Span.File, call), Detail: "Java HTTP signature cannot establish the client and its destination."})
		case "fromXML":
			out.Gaps = append(out.Gaps, analysis.Gap{Kind: "java_deserialization_unresolved", At: parse.Span(s.file.Span.File, call), Detail: "Java HTTP signature cannot establish the object decoder and its data."})
		case "compileInline":
			out.Gaps = append(out.Gaps, analysis.Gap{Kind: "java_template_unresolved", At: parse.Span(s.file.Span.File, call), Detail: "Java HTTP signature cannot establish a template compiler and its input."})
		case "eval":
			out.Gaps = append(out.Gaps, analysis.Gap{Kind: "java_code_unresolved", At: parse.Span(s.file.Span.File, call), Detail: "Java HTTP signature cannot establish the script receiver and its input."})
		case "sendRedirect":
			out.Gaps = append(out.Gaps, analysis.Gap{Kind: "java_redirect_unresolved", At: parse.Span(s.file.Span.File, call), Detail: "Java HTTP signature cannot establish the redirect receiver and its input."})
		}
		if stmt.Kind() == "return_statement" {
			return
		}
	}
}
