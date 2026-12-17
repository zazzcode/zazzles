package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

func (s *moduleSet) stableExpressRouteParameters(c *nodeHTTPContext) bool {
	return c.request != "" && s.stableExpressParameterChain(c) && s.handlerPreservesParams(c.handler, c.body, c.request, 0)
}

// Express resets req.params at each matched routing layer. Earlier handlers
// within the selected layer share the same object and need a bounded proof.
func (s *moduleSet) stableExpressParameterChain(c *nodeHTTPContext) bool {
	if c.entry.HTTP.Framework != "express" || c.body == nil || c.route.call == nil ||
		c.registration == nil || hasParamRegistration(c.registration) {
		return false
	}
	if _, literal := stringLiteral(c.route.path, c.registration.src); !literal {
		return false
	}
	stages := s.stagesBefore(c.registration, c.route, s.lastStage(c.registration, c.route)+1)
	for i, at := range stages {
		if at.n.Kind() == "comment" {
			continue
		}
		hm, body, req, gaps := s.handler(at.m, at.n)
		if len(gaps) != 0 || body == nil {
			return false
		}
		if hm == c.handler && body.Id() == c.body.Id() && i == len(stages)-1 {
			return true
		}
		if req == "" || !s.handlerPreservesParams(hm, body, req, 0) {
			return false
		}
	}
	return false
}

func (s *moduleSet) handlerPreservesParams(m *sourceModule, body *sitter.Node, req string, depth int) bool {
	return requestParamsStableWith(m, body, req, func(call, argument *sitter.Node) bool {
		if call == nil || call.Kind() != "call_expression" || depth >= 3 || callHasSpread(call) {
			return false
		}
		args := namedArgs(call.ChildByFieldName("arguments"))
		if len(args) != 1 || args[0].Id() != argument.Id() {
			return false
		}
		callee := call.ChildByFieldName("function")
		if callee == nil || !contractBindingStable(m, strings.Split(callee.Utf8Text(m.src), ".")[0], callee) {
			return false
		}
		hm, fn := s.resolveCall(m, call)
		if fn == nil || !supportedCallee(fn) || !stableFunctionBinding(hm, fn) {
			return false
		}
		hb := fn.ChildByFieldName("body")
		if hb == nil || strings.Contains(hb.Utf8Text(hm.src), "arguments") || strings.Contains(hb.Utf8Text(hm.src), "eval") {
			return false
		}
		p := plainOrDestructuredParameters(fn, hm.src)
		if p.destructured && !p.unsupported && len(p.projections) > 0 {
			for _, part := range p.projections {
				member, _, _ := strings.Cut(part, ".")
				switch member {
				case "headers", "cookies", "query", "body":
				default:
					return false
				}
			}
			return true
		}
		params, ok := functionParameters(fn, hm.src)
		return ok && len(params) == 1 && !params[0].optional && s.handlerPreservesParams(hm, hb, params[0].name, depth+1)
	})
}
