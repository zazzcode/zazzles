package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// pathComponentProof combines a surviving single-component constraint with
// the POSIX and file-only semantics of the verified sink. A bare parent token
// can resolve to a directory, which this sink does not return as a file.
func (s *moduleSet) pathComponentProof(u *analysis.CandidateUse, m *sourceModule, call *sitter.Node) (guard analysis.Evidence, evidence []analysis.Evidence) {
	if u.Path.Platform != "posix" || u.Path.ContractID != analysispacks.ExpressSendContract ||
		len(u.Path.Paths) != 1 || len(u.Dependencies) != 1 || u.Path.Paths[0].Dependency != 0 {
		return guard, nil
	}
	args := namedArgs(call.ChildByFieldName("arguments"))
	if len(args) != 1 {
		return guard, nil
	}
	resolver := unwrapTS(args[0])
	op, ok := nodePathModuleOp(m, resolver)
	if !ok || (op != analysispacks.PathResolveName && op != analysispacks.JSJoin) {
		return guard, nil
	}
	parts := namedArgs(resolver.ChildByFieldName("arguments"))
	if len(parts) != 2 || !constantPathValue(m, parts[0], 0) || !s.pathComponentStringSource(u) {
		return guard, nil
	}
	proof := s.provePathComponent(u, m, parts[1], 0)
	guard, evidence = proof.guard, proof.evidence
	if guard.Kind != "" {
		guard.ModelText = "The accepted branch excludes the POSIX separator on this filename. The supplied argument bindings and string reductions preserve that exclusion. The value is the only variable component under a fixed base; the verified response does not serve directories as files. This is lexical file containment under POSIX."
		evidence = append(evidence, m.evidence(analysis.PathComponentProof, resolver), guard)
	}
	return guard, evidence
}

func (s *moduleSet) pathComponentStringSource(u *analysis.CandidateUse) bool {
	c := s.nodeHTTP[u.EntryID]
	if c == nil || !s.stableExpressParameterChain(c) {
		return false
	}
	source := u.Dependencies[0].Source
	if source.Span.File != c.handler.file {
		return false
	}
	parts := strings.Split(source.Text, ".")
	if len(parts) == 3 && parts[0] == c.request && parts[1] == "params" {
		return namedHTTPParameter(c.entry.HTTP.Path, parts[2], "express") && s.handlerPreservesParams(c.handler, c.body, c.request, 0)
	}
	pattern := plainOrDestructuredParameters(c.body.Parent(), c.handler.src)
	if len(parts) == 2 && !pattern.unsupported && pattern.projections[parts[0]] == "params" &&
		namedHTTPParameter(c.entry.HTTP.Path, parts[1], "express") {
		// Destructured containers can be passed or rewritten by the handler.
		// Only the recorded single source read may refer to this container.
		refs := 0
		var visit func(*sitter.Node)
		visit = func(n *sitter.Node) {
			if n.Kind() == "identifier" && n.Utf8Text(c.handler.src) == parts[0] {
				refs++
			}
			for i := uint(0); i < n.NamedChildCount(); i++ {
				visit(n.NamedChild(i))
			}
		}
		visit(c.body)
		return refs == 1
	}
	return false
}

type componentTrace struct {
	isString bool
	guard    analysis.Evidence
	evidence []analysis.Evidence
}

func (t componentTrace) withEvidence(e ...analysis.Evidence) componentTrace {
	if t.isString {
		t.evidence = append(t.evidence, e...)
	}
	return t
}

func (s *moduleSet) provePathComponent(u *analysis.CandidateUse, m *sourceModule, expr *sitter.Node, depth int) componentTrace {
	expr = unwrapTS(expr)
	if expr == nil || depth > 7 {
		return componentTrace{}
	}
	if parse.Span(m.file, expr) == u.Dependencies[0].Source.Span {
		return componentTrace{isString: true, evidence: []analysis.Evidence{m.evidence(analysis.PathComponentProof, expr)}}
	}
	switch expr.Kind() {
	case "identifier":
		return s.pathComponentBinding(u, m, expr, depth)
	case "call_expression":
		if !callHasSpread(expr) {
			return s.pathComponentCall(u, m, expr, depth)
		}
	}
	return componentTrace{}
}

func (s *moduleSet) pathComponentBinding(u *analysis.CandidateUse, m *sourceModule, expr *sitter.Node, depth int) componentTrace {
	name := expr.Utf8Text(m.src)
	lang := componentBindingLanguage(m)
	scope := lang.Scope(expr)
	if capturedComponentWrite(m, scope, name) {
		return componentTrace{}
	}
	var result componentTrace
	if value, write := componentWrite(m, expr, u.Dependencies[0]); value != nil {
		result = s.provePathComponent(u, m, value, depth+1).withEvidence(m.evidence(analysis.PathComponentProof, write))
	} else if !lang.AssignedBetween(scope, scope.StartByte(), expr.StartByte(), []string{name}) {
		result = s.pathComponentParameter(u, m, scope, name, depth)
	}
	if !result.isString {
		return componentTrace{}
	}
	lang.Climb(expr, func(site parse.GuardSite) {
		if result.guard.Kind == "" && excludesSlash(m, site.Cond, name, site.Polarity == parse.GuardEnforcesWhenTrue, 0) &&
			!lang.AssignedBetween(scope, site.Cond.StartByte(), expr.StartByte(), []string{name}) {
			result.guard = m.evidence(analysis.PathComponentProof, site.Whole)
		}
	})
	return result
}

func (s *moduleSet) pathComponentParameter(u *analysis.CandidateUse, m *sourceModule, scope *sitter.Node, name string, depth int) componentTrace {
	params, ok := functionParameters(scope, m.src)
	if !ok {
		return componentTrace{}
	}
	sites := jsHelperCallSites(m, u.Context, scope)
	if len(sites) != 1 || callHasSpread(sites[0]) {
		return componentTrace{}
	}
	hm, fn := s.resolveCall(m, sites[0])
	if hm != m || fn == nil || fn.Id() != scope.Id() {
		return componentTrace{}
	}
	args := namedArgs(sites[0].ChildByFieldName("arguments"))
	for i, p := range params {
		if p.name == name && i < len(args) {
			return s.provePathComponent(u, m, args[i], depth+1).withEvidence(
				m.evidence(analysis.PathComponentProof, sites[0]),
				m.evidence(analysis.PathComponentProof, p.node))
		}
	}
	return componentTrace{}
}

func (s *moduleSet) pathComponentCall(u *analysis.CandidateUse, m *sourceModule, expr *sitter.Node, depth int) componentTrace {
	fn := expr.ChildByFieldName("function")
	args := namedArgs(expr.ChildByFieldName("arguments"))
	if fn == nil {
		return componentTrace{}
	}
	ev := m.evidence(analysis.PathComponentProof, expr)
	if obj := fn.ChildByFieldName("object"); obj != nil && substringOf(m, expr, obj.Utf8Text(m.src)) {
		return s.provePathComponent(u, m, obj, depth+1).withEvidence(ev)
	}
	if len(args) != 1 || !contractBindingStable(m, strings.Split(fn.Utf8Text(m.src), ".")[0], fn) {
		return componentTrace{}
	}
	hm, helper := s.resolveCall(m, expr)
	if helper == nil || !supportedCallee(helper) || asyncFunction(helper) {
		return componentTrace{}
	}
	params, ok := functionParameters(helper, hm.src)
	if !ok || len(params) != 1 || params[0].optional || !componentReducer(hm, helper, params[0].name) {
		return componentTrace{}
	}
	return s.provePathComponent(u, m, args[0], depth+1).withEvidence(ev, hm.evidence(analysis.PathComponentProof, helper))
}

func excludesSlash(m *sourceModule, n *sitter.Node, name string, accepted bool, depth int) bool {
	n = unwrapTS(n)
	if n == nil || depth > 6 {
		return false
	}
	switch n.Kind() {
	case "parenthesized_expression":
		return n.NamedChildCount() == 1 && excludesSlash(m, n.NamedChild(0), name, accepted, depth+1)
	case "unary_expression":
		op := n.ChildByFieldName("operator")
		return op != nil && op.Utf8Text(m.src) == "!" && excludesSlash(m, n.ChildByFieldName("argument"), name, !accepted, depth+1)
	case "binary_expression":
		op := n.ChildByFieldName("operator")
		if op == nil {
			return false
		}
		if accepted && op.Utf8Text(m.src) == "&&" || !accepted && op.Utf8Text(m.src) == "||" {
			return excludesSlash(m, n.ChildByFieldName("left"), name, accepted, depth+1) ||
				excludesSlash(m, n.ChildByFieldName("right"), name, accepted, depth+1)
		}
	case "call_expression":
		fn := n.ChildByFieldName("function")
		if fn == nil || fn.Kind() != "member_expression" || memberName(m, fn) != analysispacks.JSIncludes || accepted {
			return false
		}
		obj := fn.ChildByFieldName("object")
		args := namedArgs(n.ChildByFieldName("arguments"))
		if obj != nil && obj.Kind() == "identifier" && obj.Utf8Text(m.src) == name && len(args) == 1 {
			text, ok := stringLiteral(args[0], m.src)
			return ok && text == "/"
		}
	}
	return false
}

// componentWrite follows a reaching simple write from the dependency chain.
// A conditional or later competing write cannot satisfy this lexical proof.
func componentWrite(m *sourceModule, expr *sitter.Node, d analysis.Dependency) (*sitter.Node, *sitter.Node) {
	name := expr.Utf8Text(m.src)
	lang := componentBindingLanguage(m)
	scope := lang.Scope(expr)
	for i := len(d.Transfers) - 1; i >= 0; i-- {
		e := d.Transfers[i]
		if e.Kind != "assignment" || e.Span.File != m.file || e.Span.EndByte > int(expr.StartByte()) {
			continue
		}
		n := parse.NodeAt(m.tree.RootNode(), e.Span.StartByte, e.Span.EndByte)
		if n == nil || !precedingComponentWrite(n, expr) ||
			lang.AssignedBetween(scope, n.EndByte(), expr.StartByte(), []string{name}) {
			continue
		}
		var id, value *sitter.Node
		switch n.Kind() {
		case "assignment_expression":
			id, value = n.ChildByFieldName("left"), n.ChildByFieldName("right")
		case "variable_declarator":
			id, value = n.ChildByFieldName("name"), n.ChildByFieldName("value")
		}
		if id != nil && id.Kind() == "identifier" && id.Utf8Text(m.src) == name {
			return value, n
		}
	}
	return nil, nil
}

func precedingComponentWrite(write, use *sitter.Node) bool {
	block := write.Parent()
	if block != nil && (block.Kind() == "expression_statement" || block.Kind() == "lexical_declaration") {
		block = block.Parent()
	}
	if block == nil || block.Kind() != "statement_block" {
		return false
	}
	for n := use.Parent(); n != nil; n = n.Parent() {
		if n.Id() == block.Id() {
			return true
		}
		if isFunction(n) {
			return false
		}
	}
	return false
}

func capturedComponentWrite(m *sourceModule, scope *sitter.Node, name string) bool {
	found := false
	lang := componentBindingLanguage(m)
	var visit func(*sitter.Node)
	visit = func(n *sitter.Node) {
		if found {
			return
		}
		if n.Id() != scope.Id() && isFunction(n) {
			found = lang.AssignedBetween(n, n.StartByte(), n.EndByte(), []string{name})
			return
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			visit(n.NamedChild(i))
		}
	}
	visit(scope)
	return found
}

// The component proof also cares about declarations that shadow a checked
// local and update operators that replace its string value.
func componentBindingLanguage(m *sourceModule) parse.GuardLang {
	lang := m.guardLang()
	writes := lang.Writes
	lang.Writes = func(n *sitter.Node) []*sitter.Node {
		switch n.Kind() {
		case "variable_declarator":
			if target := n.ChildByFieldName("name"); target != nil {
				return []*sitter.Node{target}
			}
		case "update_expression":
			if target := n.ChildByFieldName("argument"); target != nil {
				return []*sitter.Node{target}
			}
		}
		return writes(n)
	}
	return lang
}
