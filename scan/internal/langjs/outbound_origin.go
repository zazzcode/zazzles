package langjs

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// outboundLiteral uses the same module-constant resolution as the existing
// destination classifier. A caller override is carried by its actual value in
// the flow environment, so it cannot inherit a callee's unused default.
func (f *flow) outboundLiteral(m *sourceModule, n *sitter.Node) []analysis.DestinationPath {
	n = unwrapTS(n)
	if f.set == nil || n == nil || f.entry.ID == "" || !f.set.literalConstFoldable(m, n, 0) {
		return nil
	}
	path := analysis.DestinationPath{Origin: analysis.DestinationConstant}
	for n.Kind() == "identifier" {
		path.Transfers = append(path.Transfers, m.evidence("constant_binding", n))
		m, n = f.set.literalConstBinding(m, n)
		if n == nil {
			return nil
		}
		n = unwrapTS(n)
	}
	slices.Reverse(path.Transfers)
	path.Source = m.evidence("destination_literal", n)
	return []analysis.DestinationPath{path}
}

func demonstratedDestinationValue(v value) bool {
	return len(v.deps)+len(v.configuration)+len(v.outboundLiterals) > 0
}

func destinationAlternatives(values []value, conditions []analysis.Evidence) (paths []analysis.DestinationPath, unresolved bool) {
	for i, v := range values {
		if len(values) > 1 {
			unresolved = unresolved || !demonstratedDestinationValue(v)
		}
		unresolved = unresolved || v.outboundUnresolved
		for _, p := range v.outboundLiterals {
			if len(conditions) > i && conditions[i].Span.File != "" {
				p.Transfers = append(slices.Clone(p.Transfers), conditions[i])
			}
			if len(paths) >= 32 {
				return paths, true
			}
			paths = append(paths, p)
		}
	}
	return paths, unresolved
}

func tagDestinationLiterals(paths []analysis.DestinationPath, e analysis.Evidence) []analysis.DestinationPath {
	out := slices.Clone(paths)
	for i := range out {
		out[i].Transfers = append(slices.Clone(out[i].Transfers), e)
	}
	return out
}

func (f *flow) joinOutboundFallback(out *value, a, b value, aCondition, bCondition analysis.Evidence) {
	out.outboundLiterals, out.outboundUnresolved = destinationAlternatives([]value{a, b}, []analysis.Evidence{aCondition, bCondition})
	out.configuration = parse.JoinConfiguration(a.configuration.Transfer(aCondition, ""), b.configuration.Transfer(bCondition, ""))
}

func (f *flow) outboundFallback(n, left *sitter.Node, a, b value) (value, bool) {
	op := n.ChildByFieldName("operator")
	if op == nil || left == nil || len(a.configuration)+len(b.configuration)+len(a.outboundLiterals)+len(b.outboundLiterals) == 0 {
		return value{}, false
	}
	var first, second string
	switch op.Utf8Text(f.module.src) {
	case "||":
		first, second = branchTruePrecondition, branchFalsePrecondition
	case "&&":
		first, second = branchFalsePrecondition, branchTruePrecondition
	case "??":
		first, second = "destination_left_not_nullish", "destination_left_nullish"
	default:
		return value{}, false
	}
	out := combine(a, b)
	f.joinOutboundFallback(&out, a, b, f.module.evidence(first, left), f.module.evidence(second, left))
	return f.transfer(out, "expression", n), true
}

func (f *flow) outboundDestination(arg *sitter.Node, v value, operation, contract string, binding []analysis.Evidence) *analysis.OutboundFacts {
	facts := &analysis.OutboundFacts{DestinationOrigin: analysis.DestinationUnestablished}
	if arg == nil {
		return facts
	}
	configured, unresolvedTransform := v.configuration.DestinationOrigins()
	origins := append(configured, v.outboundLiterals...)
	if len(origins)+len(v.deps) == 0 {
		// Transparent syntax wrappers may have stripped the literal metadata
		// from the ordinary expression value.
		origins = f.outboundLiteral(f.module, arg)
	}
	for _, d := range v.deps {
		origin := analysis.DestinationExternalData
		if d.Source.Kind == "input_source" {
			origin = analysis.DestinationRequest
		}
		origins = append(origins, analysis.DestinationPath{Origin: origin, Source: d.Source, StorageKey: d.StorageKey, Transfers: d.Transfers})
	}
	for _, path := range origins {
		switch {
		case path.Origin == analysis.DestinationRequest:
			facts.DestinationOrigin = path.Origin
		case facts.DestinationOrigin == analysis.DestinationUnestablished:
			facts.DestinationOrigin = path.Origin
		case facts.DestinationOrigin != analysis.DestinationRequest && facts.DestinationOrigin != path.Origin:
			facts.DestinationOrigin = analysis.DestinationMixed
		}
	}
	if len(binding) == 0 {
		return facts
	}
	p := &analysis.DestinationProvenance{
		Operand: f.module.evidence("destination_operand", arg),
		Binding: binding,
		Origins: origins,
	}
	operand := unwrapTS(arg)
	switch operand.Kind() {
	case "identifier", "member_expression", "subscript_expression":
		name := operand.Utf8Text(f.module.src)
		for _, e := range f.context {
			switch e.Kind {
			case branchTruePrecondition, branchFalsePrecondition:
				if e.Span.File == f.module.file && parse.MentionsAny(e.Text, []string{name}) {
					for i := range p.Origins {
						p.Origins[i].Transfers = append(slices.Clone(p.Origins[i].Transfers), e)
					}
				}
			}
		}
	}
	for _, gap := range v.gaps {
		if gap.Kind == "unknown_value" && tracedDestinationRead(gap.At, origins) {
			continue
		}
		p.Gaps = append(p.Gaps, gap)
	}
	if v.outboundUnresolved || len(origins) == 0 {
		p.Gaps = append(p.Gaps, f.gap("destination_origin_unestablished", "The origin is unresolved on a path to the destination", arg))
	}
	if unresolvedTransform {
		p.Gaps = append(p.Gaps, f.gap("destination_transform_unresolved", "A transformation of the configured destination is unresolved", arg))
	}
	p.Gaps = uniqueGaps(p.Gaps)
	facts.Operation, facts.ContractID, facts.Provenance = operation, contract, p
	return facts
}

func hasAlternativeDestination(p *analysis.DestinationProvenance) bool {
	if p == nil {
		return false
	}
	return slices.ContainsFunc(p.Origins, func(path analysis.DestinationPath) bool {
		return path.Origin != analysis.DestinationRequest
	}) || slices.ContainsFunc(p.Gaps, func(g analysis.Gap) bool {
		return g.Kind == "destination_origin_unestablished"
	})
}

func tracedDestinationRead(at analysis.Span, paths []analysis.DestinationPath) bool {
	contains := func(span analysis.Span) bool {
		return span.File == at.File && span.StartByte <= at.StartByte && at.EndByte <= span.EndByte
	}
	for _, path := range paths {
		if contains(path.Source.Span) {
			return true
		}
		for _, transfer := range path.Transfers {
			if (transfer.Kind == "constant_binding" || transfer.Kind == "configuration_alias") && contains(transfer.Span) {
				return true
			}
		}
	}
	return false
}
