package langjs

import (
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

type documentScalar struct {
	typ     string
	sources []*sitter.Node
}

// documentOperandTypes proves literal selector structure separately from the
// values in its equality operands and the data written by a fixed modifier.
func (s *moduleSet) documentOperandTypes(u *analysis.CandidateUse, c *nodeHTTPContext) {
	if u.Kind != "nosql_query_candidate" || u.Completeness == nil || u.InputFacts == nil || len(u.Completeness.Blockers) != 0 ||
		u.APIModel == nil || u.APIModel.ID != "marsdb-collection-v1" || len(u.Completeness.Evidence["sink_binding"]) == 0 {
		return
	}
	m := s.modules[u.Sink.Span.File]
	if m == nil {
		return
	}
	call := parse.NodeAt(m.tree.RootNode(), u.Sink.Span.StartByte, u.Sink.Span.EndByte)
	if call == nil || call.Kind() != "call_expression" {
		return
	}
	fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
	if fn == nil || args == nil || fn.Kind() != "member_expression" {
		return
	}
	operands := namedArgs(args)
	method := memberName(m, fn)
	switch method {
	case analysispacks.JSFind, analysispacks.JSFindOne, analysispacks.JSModelRemove:
		if len(operands) != 1 {
			return
		}
	case analysispacks.JSModelUpdate:
		if len(operands) != 2 {
			return
		}
	default:
		return
	}
	stableParams := c.handler == m && s.stableExpressRouteParameters(c)
	evidence := []analysis.Evidence{}
	var scalars []documentScalar
	add := func(obj *sitter.Node, role string) bool {
		if obj == nil || obj.Kind() != "object" {
			return false
		}
		props, ok := jsOptions(m, obj)
		if !ok || len(props) == 0 {
			return false
		}
		keys := make([]string, 0, len(props))
		for key := range props {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if strings.HasPrefix(key, "$") || strings.Contains(key, "\\") || key == "__proto__" {
				return false
			}
			node := props[key]
			scalar := documentScalarType(m, node, c, stableParams, 0)
			if scalar.typ == "" {
				return false
			}
			ev := m.evidence(analysis.DocumentScalarOperands, node)
			ev.ModelText = role + " for fixed key " + key + " is a " + scalar.typ + " at this call: " + ev.Text
			evidence = append(evidence, ev)
			for _, src := range scalar.sources {
				proof := m.evidence(analysis.DocumentScalarOperands, src)
				if proof.Span != ev.Span {
					evidence = append(evidence, proof)
				}
			}
			scalars = append(scalars, scalar)
		}
		return true
	}
	if !add(operands[0], "Equality selector value") {
		return
	}
	if method == analysispacks.JSModelUpdate {
		if operands[1].Kind() != "object" {
			return
		}
		props, ok := jsOptions(m, operands[1])
		if !ok || len(props) != 1 || !add(props["$set"], "Data written by the fixed $set modifier") {
			return
		}
	}
	for i := range u.InputFacts.Values {
		fact := &u.InputFacts.Values[i]
		typ := ""
		for _, scalar := range scalars {
			if !scalar.uses(fact, m.file) {
				continue
			}
			if typ != "" && typ != scalar.typ {
				typ = ""
				break
			}
			typ = scalar.typ
		}
		if typ != "" {
			fact.SinkType = typ
		}
	}
	u.Completeness.Evidence[analysis.DocumentScalarOperands] = evidence
	u.Completeness.Required = append(u.Completeness.Required, analysis.DocumentScalarOperands)
	u.Completeness.ModelFacts = append(u.Completeness.ModelFacts,
		"The verified document operation has fixed equality keys and primitive scalar values. Any fixed update modifier stores scalar values as data. These operands do not construct NoSQL operators. Assess this separately from business validation and authorization.")
}

func (d documentScalar) uses(fact *analysis.InputValueFact, file string) bool {
	contains := func(e analysis.Evidence) bool {
		if e.Span.File != file {
			return false
		}
		for _, node := range d.sources {
			if int(node.StartByte()) <= e.Span.StartByte && e.Span.EndByte <= int(node.EndByte()) {
				return true
			}
		}
		return false
	}
	if contains(fact.Source) {
		return true
	}
	for _, transfer := range fact.Transfers {
		if contains(transfer) {
			return true
		}
	}
	return false
}

func documentScalarType(m *sourceModule, n *sitter.Node, c *nodeHTTPContext, stableParams bool, depth int) documentScalar {
	n = unwrapTS(n)
	if n == nil || depth > 5 {
		return documentScalar{}
	}
	typ := ""
	switch n.Kind() {
	case "string":
		typ = "string"
	case "number":
		typ = "number"
	case "true", "false":
		typ = "boolean"
	case "unary_expression":
		if op := n.ChildByFieldName("operator"); op != nil && op.Utf8Text(m.src) == "!" {
			typ = "boolean"
		}
	case "ternary_expression":
		left := documentScalarType(m, n.ChildByFieldName("consequence"), c, stableParams, depth+1)
		right := documentScalarType(m, n.ChildByFieldName("alternative"), c, stableParams, depth+1)
		if left.typ == right.typ {
			typ = left.typ
		}
	case "member_expression":
		parts := strings.Split(n.Utf8Text(m.src), ".")
		if stableParams && len(parts) == 3 && parts[0] == c.request && parts[1] == "params" &&
			namedHTTPParameter(c.entry.HTTP.Path, parts[2], "express") {
			typ = "string"
		}
	case "identifier", "shorthand_property_identifier":
		if init := localConstBefore(m, n); init != nil {
			scalar := documentScalarType(m, init, c, stableParams, depth+1)
			scalar.sources = append(scalar.sources, n)
			return scalar
		}
	case "parenthesized_expression":
		if n.NamedChildCount() == 1 {
			return documentScalarType(m, n.NamedChild(0), c, stableParams, depth+1)
		}
	}
	return documentScalar{typ: typ, sources: []*sitter.Node{n}}
}

// localConstBefore resolves an immutable initializer from a preceding
// statement in the current function. A declaration in a nearer block wins.
func localConstBefore(m *sourceModule, use *sitter.Node) *sitter.Node {
	name := use.Utf8Text(m.src)
	statement := use
	for parent := use.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Kind() {
		case "catch_clause", "for_statement", "for_in_statement", "switch_body":
			return nil
		}
		if isFunction(parent) {
			return nil
		}
		if parent.Kind() != "statement_block" {
			statement = parent
			continue
		}
		for i := uint(0); i < parent.NamedChildCount(); i++ {
			decl := parent.NamedChild(i)
			if head := decl.ChildByFieldName("name"); head != nil && head.Utf8Text(m.src) == name {
				return nil
			}
			if decl.Kind() != "lexical_declaration" && decl.Kind() != "variable_declaration" {
				continue
			}
			for j := uint(0); j < decl.NamedChildCount(); j++ {
				d := decl.NamedChild(j)
				id := d.ChildByFieldName("name")
				if id == nil || !parse.MentionsAny(id.Utf8Text(m.src), []string{name}) {
					continue
				}
				if id.Kind() != "identifier" || id.Utf8Text(m.src) != name ||
					decl.StartByte() >= statement.StartByte() || !strings.HasPrefix(decl.Utf8Text(m.src), "const") {
					return nil
				}
				return d.ChildByFieldName("value")
			}
		}
		statement = parent
	}
	return nil
}
