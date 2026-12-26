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
	node           *sitter.Node
	prior          *priorCall
	container, key string
	dep            analysis.Dependency
}

// Retain the input separately. A long call can hide it beyond the excerpt.
type priorCall struct {
	call, input, method *sitter.Node
}

type invocation struct {
	handler *method
	out     *analysis.AnalysisReport
	ctx     *analysis.InvocationContext
	members classFields
	// Every formal has a binding, even when the actual is a fixed literal.
	// A helper visit replaces both the bindings and their incoming call.
	values map[string]argument
	via    *sitter.Node
}

func (m *method) analyze(out *analysis.AnalysisReport, ctx analysis.InvocationContext, members classFields) {
	values := map[string]argument{}
	for _, in := range ctx.Inputs {
		part := "query"
		if in.Role == "http.header" {
			part = "headers"
		}
		values[in.Parameter] = argument{container: part, key: in.Projection[0], dep: analysis.Dependency{Source: in.Origin.Evidence[0]}}
	}
	frame := invocation{handler: m, out: out, ctx: &ctx, members: members, values: values}
	frame.visit(m, codeChildren(m.body), false)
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

// A nested argument used to end the traversal. Keep that boundary for the
// first pass, so reads can only spend work left after the original calls.
type pendingRead struct {
	frame      invocation
	method     *method
	statements []*sitter.Node
	at         int
}

func (s *source) resumeReads(out *analysis.AnalysisReport) {
	pending := s.pending
	s.pending = nil
	if len(pending) == 0 || s.remaining < 0 {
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
		p.frame.visit(p.method, p.statements, true)
	}
	out.Uses = append(out.Uses, tail...)
}

func (f *invocation) visit(m *method, statements []*sitter.Node, extending bool) {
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
		if !ok {
			if !extending {
				if src.text(call.ChildByFieldName("name")) == "readString" {
					src.pending = append(src.pending, pendingRead{*f, m, statements[i:], len(f.out.Uses)})
				}
				return
			}
			if !f.recordPath(m, call) || stmt.Kind() == "return_statement" || src.remaining < 0 {
				return
			}
			continue
		}
		receiver := call.ChildByFieldName("object")
		if receiver == nil || receiver.Kind() == "this" {
			if f.via == nil && call.ChildByFieldName("type_arguments") == nil {
				target := m.class.methods[src.text(call.ChildByFieldName("name"))]
				if target != nil && target != m {
					if bound := target.bind(args); bound != nil {
						child := *f
						child.values, child.via = bound, call
						child.visit(target, codeChildren(target.body), extending)
					}
				}
			}
		} else {
			if receiver.Kind() != "identifier" && !(receiver.Kind() == "field_access" && src.text(receiver.ChildByFieldName("object")) == "this") {
				return
			}
			f.recordLog(m, call, args)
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

// Different parameters can read the same HTTP field. Track uncertainty by
// field within this invocation, retaining each parameter's own source span.
func (f *invocation) notePrior(call, input, method *sitter.Node, a argument) {
	if a.key == "" || a.prior != nil {
		return
	}
	prior := &priorCall{call: call, input: input, method: method}
	for name, bound := range f.values {
		if bound.container != a.container {
			continue
		}
		if bound.key == a.key || (a.container == "headers" && strings.EqualFold(bound.key, a.key)) {
			bound.prior = prior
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
		if p.Kind() != "formal_parameter" || p.ChildByFieldName("dimensions") != nil || m.resolve(src.text(p.ChildByFieldName("type"))) != "java.lang.String" {
			return nil
		}
		name := src.text(p.ChildByFieldName("name"))
		if _, duplicate := bound[name]; duplicate || name == "" {
			return nil
		}
		a := args[i]
		if a.key != "" {
			a.dep.Transfers = []analysis.Evidence{src.evidence("argument", a.node), src.evidence("parameter", p)}
		}
		bound[name] = a
	}
	return bound
}
