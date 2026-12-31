package langjava

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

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
	child.values, child.hidden, child.via = bound, nil, call
	child.visit(target, codeChildren(target.body), phase)
	return true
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

// A method's syntax belongs to the parsed file. Keep the incoming
// values on the invocation so two callers cannot share their arguments.
type helperDeclaration struct {
	formals []*sitter.Node
	fits    bool
}

// A name with any overload is absent from the method table. A private,
// final or static method cannot select an override on a subclass.
func (m *method) helperFormals() []*sitter.Node {
	if m.helper == nil {
		m.helper = &helperDeclaration{}
		if m.node.ChildByFieldName("type_parameters") == nil &&
			(hasModifier(m.node, "private") || hasModifier(m.node, "final") || m.isStatic()) {
			params := m.node.ChildByFieldName("parameters")
			m.helper.fits = params.EndByte()-m.node.StartByte() <= maxExcerptBytes
			m.helper.formals = codeChildren(params)
		}
	}
	return m.helper.formals
}

func (m *method) bind(args []argument) map[string]argument {
	// Charge every expansion, even when the declaration is already known.
	m.class.src.remaining -= int(m.node.DescendantCount())
	if m.class.src.remaining < 0 || len(args) == 0 {
		return nil
	}
	params := m.helperFormals()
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
		a.formal = p
		if a.response.declaration != nil {
			if m.responseType(p) != servletResponse {
				return nil
			}
			a.response.actual, a.response.formal = a.node, p
		} else if m.resolve(src.text(p.ChildByFieldName("type"))) != analysispacks.JavaQualifiedString {
			return nil
		}
		if a.key != "" {
			a.dep.Transfers = []analysis.Evidence{src.evidence("argument", a.node), src.evidence("parameter", p)}
		}
		bound[name] = a
	}
	return bound
}

// The incoming call is specific to the visit. Its target declaration
// and excerpt limit are shared by every operation in that method.
func (f *invocation) helperFits(m *method) bool {
	return m.helper != nil && m.helper.fits && f.via.EndByte()-f.via.StartByte() <= maxExcerptBytes
}

func (f *invocation) helperEvidence(m *method) ([]analysis.Evidence, bool) {
	if f.via == nil {
		return nil, true
	}
	return visit{f.via, m}.evidence()
}

// The transfer names alone do not show which actual filled each formal.
// Keep both lists in full or let the operation report missing evidence.
func (v visit) evidence() ([]analysis.Evidence, bool) {
	src, node := v.method.class.src, v.method.node
	params := node.ChildByFieldName("parameters")
	if params.EndByte()-node.StartByte() > maxExcerptBytes || v.call.EndByte()-v.call.StartByte() > maxExcerptBytes {
		return nil, false
	}
	return []analysis.Evidence{
		src.evidence("helper_call", v.call),
		src.rangeEvidence("helper_signature", node, params),
	}, true
}
