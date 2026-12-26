package langjava

import (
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
	container, key string
	dep            analysis.Dependency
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
	frame.visit(m)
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

func (f *invocation) visit(m *method) {
	src := m.class.src
	if src.remaining < 0 {
		return
	}
	// Only a straight-line prefix with side-effect-free argument expressions
	// preserves these parameter bindings. A write, branch or closure ends it.
	for _, stmt := range codeChildren(m.body) {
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
			// Only a verified read may consume the nested expression.
			// Other operations still require the original simple arguments.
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
						child.visit(target)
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
