package langjs

import (
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// storeBinding is the binding evidence and contract of a recorded call whose
// callee derives from a database package.
func (s *moduleSet) storeBinding(use analysis.CandidateUse) ([]analysis.Evidence, string) {
	m := s.modules[use.Sink.Span.File]
	if m == nil {
		return nil, ""
	}
	call := parse.NodeAt(m.tree.RootNode(), use.Sink.Span.StartByte, use.Sink.Span.EndByte)
	pkg, path := s.storeOrigin(m, call)
	if pkg == "" {
		return nil, ""
	}
	row, _ := analysispacks.JSStorePackages.Get(pkg)
	if row.Kind != use.Kind {
		return nil, ""
	}
	return path, row.Contract
}

// storeCall records a call on a value from a database package that receives
// request data. It is additive: the call is then handled exactly as before, so
// the candidates, gaps and identities of every other family are unchanged, and
// no request field is marked as consumed.
func (f *flow) storeCall(n, args *sitter.Node, values []value) {
	if f.client != nil || f.set == nil || !f.set.storeActive {
		return
	}
	if !requestDeps(values) {
		f.storeAliasCall(n)
		f.storeClosureCall(n, args)
		return
	}
	f.recordStore(n, args, values)
}

// recordStore records the call when its callee derives from a database package.
func (f *flow) recordStore(n, args *sitter.Node, values []value) {
	pkg, _ := f.set.storeOrigin(f.module, n)
	if pkg == "" {
		return
	}
	row, _ := analysispacks.JSStorePackages.Get(pkg)
	kind := row.Kind
	v := value{}
	for _, a := range values {
		v = combine(v, a)
	}
	gaps := append(append([]analysis.Gap{}, f.gaps...), v.gaps...)
	text := ""
	if args != nil {
		text = ownArgumentText(args, f.module.src)
	}
	if strings.Contains(text, "$where") {
		gaps = append(gaps, f.gap("query_text_interpolated", "a value is built into a NoSQL $where string", n))
	} else {
		gaps = append(gaps, f.gap("query_document_unvalidated", "request-controlled value enters a query, update, or insert document without a modeled type constraint", n))
	}
	gaps = append(gaps, f.gap("sink_binding_unverified", "candidate API shape; library binding/argument roles require review", n))
	f.addUse(analysis.CandidateUse{ID: fmt.Sprintf("use:%s:%s:%d", f.invocation.ID, f.module.file, n.StartByte()), EntryID: f.entry.ID, InvocationContextID: f.invocation.ID, Kind: kind, Sink: f.module.evidence(kind, n), Dependencies: v.deps, Context: append([]analysis.Evidence{}, f.context...), Gaps: gaps, Assessment: analysis.Assessment{Status: "not_run"}})
}

// storeHardBlockers are the limits that still fix the outcome of a database
// package operation: the entry chain is not established, or the walk was cut.
var storeHardBlockers = map[string]bool{
	"unresolved_wrapper": true, "unresolved_handler": true, "unresolved_factory": true,
	"applicable_middleware_unresolved": true, "middleware_mount_unresolved": true,
	"work_limit": true, "dependency_limit": true, "gap_limit": true, "transfer_limit": true,
}

// judgeStoreLimits leaves the scanner's own reading limits of a database
// package operation to the decision model. The model has the source and four
// coverage questions for exactly this: whether the source, the library, the
// guards and the path are established. Each limit moves from the blockers to
// the coverage the model reads, and is listed as judged, so the policy never
// answers protected on it.
func judgeStoreLimits(c *analysis.Completeness) {
	if c == nil {
		return
	}
	var hard []analysis.Gap
	for _, g := range c.Blockers {
		if storeHardBlockers[g.Kind] {
			hard = append(hard, g)
			continue
		}
		c.Coverage = append(c.Coverage, g)
		c.Judged = append(c.Judged, g)
	}
	c.Blockers = hard
}
