package langjs

import (
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Finite bindings always refer to original syntax nodes, never rewritten source.
type registrationSeeds map[string]*sitter.Node

func literalRegistrationValue(n *sitter.Node) bool {
	if n == nil {
		return false
	}
	switch n.Kind() {
	case "string", "number", "true", "false", "null":
		return true
	}
	return false
}

func textNode(n *sitter.Node, src []byte) string {
	if n == nil {
		return ""
	}
	return n.Utf8Text(src)
}

func (s *moduleSet) literalFactory(m *sourceModule, h *sitter.Node, inherited registrationSeeds) (*sourceModule, *sitter.Node, string, registrationSeeds, []analysis.Evidence, bool) {
	if h == nil || h.Kind() != "call_expression" {
		return nil, nil, "", nil, nil, false
	}
	args, fn := h.ChildByFieldName("arguments"), h.ChildByFieldName("function")
	if args == nil || args.NamedChildCount() == 0 || fn == nil || fn.Kind() != "identifier" {
		return nil, nil, "", nil, nil, false
	}
	target, factory := s.resolve(m, fn.Utf8Text(m.src))
	if target != m || factory == nil || shadowed(h, fn.Utf8Text(m.src), m.src) {
		return nil, nil, "", nil, nil, false
	}
	state := newBrowserEvents(nil, m)
	if state.mutated(fn.Utf8Text(m.src), true) {
		return nil, nil, "", nil, nil, false
	}
	params, valid := functionParameters(factory, m.src)
	if !valid || len(params) != int(args.NamedChildCount()) {
		return nil, nil, "", nil, nil, false
	}
	seeds := registrationSeeds{}
	provenance := []analysis.Evidence{m.evidence("factory_call", h), m.evidence("factory_definition", factory)}
	for i, p := range params {
		v := args.NamedChild(uint(i))
		if v.Kind() == "identifier" {
			v = inherited[v.Utf8Text(m.src)]
		}
		if !literalRegistrationValue(v) || state.mutated(p.name, true) {
			return nil, nil, "", nil, nil, false
		}
		seeds[p.name] = v
		provenance = append(provenance, m.evidence("factory_argument", v))
	}
	body := factory.ChildByFieldName("body")
	var returned *sitter.Node
	if body != nil && isFunction(body) {
		returned = body
	} else if body != nil {
		for i := uint(0); i < body.NamedChildCount(); i++ {
			n := body.NamedChild(i)
			if n.Kind() == "comment" {
				continue
			}
			if n.Kind() != "return_statement" || n.NamedChildCount() != 1 || !isFunction(n.NamedChild(0)) || returned != nil {
				return nil, nil, "", nil, nil, false
			}
			returned = n.NamedChild(0)
		}
	}
	if returned == nil {
		return nil, nil, "", nil, nil, false
	}
	hp, valid := functionParameters(returned, m.src)
	if !valid || len(hp) == 0 {
		return nil, nil, "", nil, nil, false
	}
	return m, returned.ChildByFieldName("body"), hp[0].name, seeds, provenance, true
}

func registrationClosures(m *sourceModule, seeds registrationSeeds) []analysis.InputBinding {
	keys := make([]string, 0, len(seeds))
	for k := range seeds {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []analysis.InputBinding
	for _, k := range keys {
		var constant *string
		origin := "derived"
		if literalRegistrationValue(seeds[k]) {
			text := seeds[k].Utf8Text(m.src)
			if decoded, ok := stringLiteral(seeds[k], m.src); ok {
				text = decoded
			}
			constant = &text
			origin = "constant"
		}
		out = append(out, analysis.InputBinding{Constant: constant, Role: "closure", Parameter: k, Origin: analysis.InputOrigin{Kind: origin, Evidence: []analysis.Evidence{m.evidence("closure_binding", seeds[k])}}})
	}
	return out
}

func (f *flow) registrationCondition(n *sitter.Node) (bool, bool) {
	if n == nil || len(f.constants) == 0 {
		return false, false
	}
	if n.Kind() == "parenthesized_expression" && n.NamedChildCount() == 1 {
		return f.registrationCondition(n.NamedChild(0))
	}
	literal := func(n *sitter.Node) (string, bool) {
		if n == nil {
			return "", false
		}
		if n.Kind() == "identifier" {
			n = f.constants[n.Utf8Text(f.module.src)]
		}
		if !literalRegistrationValue(n) {
			return "", false
		}
		text := n.Utf8Text(f.module.src)
		if n.Kind() == "string" {
			if strings.Contains(text, "\\") {
				return "", false
			}
			text, _ = stringLiteral(n, f.module.src)
		}
		return n.Kind() + ":" + text, true
	}
	if n.Kind() == "identifier" || n.Kind() == "true" || n.Kind() == "false" {
		v, ok := literal(n)
		if ok && (v == "true:true" || v == "false:false") {
			return v == "true:true", true
		}
		return false, false
	}
	if n.Kind() == "binary_expression" {
		a, aok := literal(n.ChildByFieldName("left"))
		b, bok := literal(n.ChildByFieldName("right"))
		if !aok || !bok {
			return false, false
		}
		switch textNode(n.ChildByFieldName("operator"), f.module.src) {
		case "===":
			return a == b, true
		case "!==":
			return a != b, true
		}
	}
	return false, false
}

// literalParameters are the parameters of an entered helper that its call binds to
// a literal true or false and that the helper never writes. They hold in the text
// of that helper only: a walk that moves on to other code reads none of them.
type literalParameters struct {
	module *sourceModule
	helper *sitter.Node
	truth  map[string]bool
}

func (l *literalParameters) holds(m *sourceModule, at uint) bool {
	return l != nil && l.module == m && l.helper.StartByte() <= at && at < l.helper.EndByte()
}

// bindLiterals reads the literal arguments of a call. A parameter with a default
// value stays open, and so does one whose name has any other binding in the helper.
// A helper that names arguments can write a parameter through it: all stay open.
func bindLiterals(call *sitter.Node, m *sourceModule, helper *sitter.Node, params []boundParam) *literalParameters {
	args := call.ChildByFieldName("arguments")
	if args == nil || strings.Contains(textNode(helper.ChildByFieldName("body"), m.src), "arguments") {
		return nil
	}
	out := &literalParameters{module: m, helper: helper, truth: map[string]bool{}}
	for i := uint(0); i < args.NamedChildCount() && int(i) < len(params); i++ {
		arg, p := args.NamedChild(i), params[i]
		if arg.Kind() == "comment" {
			break // the arguments after it are not at their own position
		}
		if arg.Kind() != "true" && arg.Kind() != "false" || p.defaultValue != nil {
			continue
		}
		bindings := 0
		for _, b := range m.nameBindings().All(p.name) {
			if out.holds(m, b.At) {
				bindings++
			}
		}
		if bindings == 1 {
			out.truth[p.name] = arg.Kind() == "true"
		}
	}
	if len(out.truth) == 0 {
		return nil
	}
	return out
}

// literalCondition decides a condition that is one literal parameter, or its
// negation. Every other condition stays open.
func (f *flow) literalCondition(n *sitter.Node) (yes, known bool) {
	if n == nil || !f.literals.holds(f.module, n.StartByte()) {
		return false, false
	}
	switch n.Kind() {
	case "parenthesized_expression":
		if n.NamedChildCount() == 1 {
			return f.literalCondition(n.NamedChild(0))
		}
	case "unary_expression":
		if textNode(n.ChildByFieldName("operator"), f.module.src) == "!" {
			yes, known = f.literalCondition(n.ChildByFieldName("argument"))
			return known && !yes, known
		}
	case "identifier":
		yes, known = f.literals.truth[n.Utf8Text(f.module.src)]
	}
	return yes, known
}
