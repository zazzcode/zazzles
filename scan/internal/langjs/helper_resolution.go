package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (s *moduleSet) resolveCall(m *sourceModule, call *sitter.Node) (*sourceModule, *sitter.Node) {
	return s.resolveCallWith(m, call, s.resolve)
}

// resolveCallBase resolves a call as resolveBase does.
func (s *moduleSet) resolveCallBase(m *sourceModule, call *sitter.Node) (*sourceModule, *sitter.Node) {
	return s.resolveCallWith(m, call, s.resolveBase)
}

// lookupOnlyCall reports a call whose callee only the shared module lookup
// finds: resolveBase gives no function a helper could be entered for.
func (s *moduleSet) lookupOnlyCall(m *sourceModule, call *sitter.Node) bool {
	_, fn := s.resolveCallBase(m, call)
	return fn == nil || !supportedCallee(fn)
}

func (s *moduleSet) resolveCallWith(m *sourceModule, call *sitter.Node, resolve func(*sourceModule, string) (*sourceModule, *sitter.Node)) (*sourceModule, *sitter.Node) {
	fn := call.ChildByFieldName("function")
	if fn == nil {
		return nil, nil
	}
	name := fn.Utf8Text(m.src)
	if m.cachedShadowed(call, strings.Split(name, ".")[0]) {
		return nil, nil
	}
	if fn.Kind() != "identifier" {
		return resolve(m, name)
	}
	for p := call.Parent(); p != nil; p = p.Parent() {
		if p.Kind() != "function_declaration" {
			continue
		}
		body := p.ChildByFieldName("body")
		if body == nil {
			continue
		}
		for i := uint(0); i < body.NamedChildCount(); i++ {
			d := body.NamedChild(i)
			id := d.ChildByFieldName("name")
			if d.Kind() == "function_declaration" && id != nil && id.Utf8Text(m.src) == name {
				return m, d
			}
		}
	}
	return resolve(m, name)
}

func (s *moduleSet) inputHelperGaps(m *sourceModule, body *sitter.Node, req string, fields []string) []analysis.Gap {
	gaps := []analysis.Gap{}
	// A destructured request parameter names the same members without the request
	// object (hardening 3 D-1).
	var pattern handlerParams
	if req == "" && body.Parent() != nil {
		if pattern = plainOrDestructuredParameters(body.Parent(), m.src); pattern.unsupported {
			pattern = handlerParams{}
		}
	}
	sinkStart := uint(0)
	sinkEnd := uint(0)
	walkCalls(body, func(call *sitter.Node) {
		fn := call.ChildByFieldName("function")
		if fn != nil && (strings.HasSuffix(fn.Utf8Text(m.src), "."+analysispacks.JSSQLQuery) || collectionWrite(fn.Utf8Text(m.src)) || s.verifiedSQLLibrarySink(m, call)) {
			if sinkStart == 0 || call.StartByte() < sinkStart {
				sinkStart = call.StartByte()
				sinkEnd = call.EndByte()
			}
		}
	})
	walkCalls(body, func(call *sitter.Node) {
		if sinkStart > 0 && (call.StartByte() > sinkStart || (call.StartByte() == sinkStart && call.EndByte() > sinkEnd)) {
			return
		}
		fn := call.ChildByFieldName("function")
		args := call.ChildByFieldName("arguments")
		if fn == nil || args == nil {
			return
		}
		name := fn.Utf8Text(m.src)
		if (name == analysispacks.JSNumber || name == analysispacks.JSString) && nativeStringOperation(m, call) {
			return
		}
		if strings.HasSuffix(name, "."+analysispacks.JSSQLQuery) || collectionWrite(name) || s.verifiedSQLLibrarySink(m, call) || s.zodParseCall(m, call) {
			return
		}
		relevant := false
		var inspect func(*sitter.Node)
		inspect = func(n *sitter.Node) {
			if n.Kind() == "identifier" && n.Utf8Text(m.src) == req {
				relevant = true
			}
			if n.Kind() == "identifier" && pattern.relevant(n.Utf8Text(m.src), "", fields) {
				relevant = true
			}
			if n.Kind() == "member_expression" {
				text := n.Utf8Text(m.src)
				if obj, prop := n.ChildByFieldName("object"), n.ChildByFieldName("property"); obj != nil && prop != nil && obj.Kind() == "identifier" && pattern.relevant(obj.Utf8Text(m.src), prop.Utf8Text(m.src), fields) {
					relevant = true
				}
				for _, f := range fields {
					if text == f || text == req+".body."+f || text == req+".query."+f || text == req+".payload."+f {
						relevant = true
					}
				}
				if text == req+".body" {
					relevant = true
				}
				return
			}
			for i := uint(0); i < n.NamedChildCount(); i++ {
				inspect(n.NamedChild(i))
			}
		}
		inspect(args)
		if !relevant {
			return
		}
		if nativeHashChainCall(m, call) {
			return
		}
		if len(inputPredicateEvidence(m, call)) > 0 {
			return
		}
		if _, helper := s.resolveCall(m, call); helper != nil {
			return
		}
		gaps = append(gaps, analysis.Gap{Kind: "input_helper_unresolved", Detail: "call receiving checked input lacks a definition: " + name, At: parse.Span(m.file, call)})
	})
	return gaps
}

// verifiedSQLLibrarySink reports a Prisma raw or better-sqlite3 statement call
// with a verified client binding: the sink itself, never an input helper.
func (s *moduleSet) verifiedSQLLibrarySink(m *sourceModule, call *sitter.Node) bool {
	_, _, _, ok := s.sqlLibraryCall(m, call)
	return ok
}

// shadowQuery keys an immutable lexical query by syntax node and name.
type shadowQuery struct {
	node uintptr
	name string
}

func (m *sourceModule) cachedShadowed(n *sitter.Node, name string) bool {
	k := shadowQuery{n.Id(), name}
	if v, ok := m.shadowQueries[k]; ok {
		return v
	}
	if m.shadowQueries == nil {
		m.shadowQueries = map[shadowQuery]bool{}
	}
	v := shadowed(n, name, m.src)
	m.shadowQueries[k] = v
	return v
}

// relevant mirrors the plain-parameter rule of inputHelperGaps for a name bound
// by a request pattern: the whole body, or a checked field of the body, query or
// payload. member is the property read on the name, "" for the bare name.
func (p handlerParams) relevant(name, member string, fields []string) bool {
	chain := p.projections[name]
	if chain == "" {
		return false
	}
	if member != "" {
		chain += "." + member
	}
	if chain == "body" {
		return true
	}
	for _, f := range fields {
		if chain == "body."+f || chain == "query."+f || chain == "payload."+f {
			return true
		}
	}
	return false
}
