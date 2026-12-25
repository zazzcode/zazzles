package langjs

import (
	"fmt"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The provisional use ID identifies the entry and operation. Distinct calls
// can reach it before check assembly, even through the same inner call.
type sqlTextKey struct{ id, path string }

func sqlTextKeyFor(id string, calls []analysis.Evidence) sqlTextKey {
	var key strings.Builder
	for _, call := range calls {
		sp := call.Span
		fmt.Fprintf(&key, "/%q:%d:%d", sp.File, sp.StartByte, sp.EndByte)
	}
	return sqlTextKey{id: id, path: key.String()}
}

func sqlHelperCalls(use analysis.CandidateUse) []analysis.Evidence {
	var calls []analysis.Evidence
	for _, e := range use.Context {
		if e.Kind == "helper_call" {
			calls = append(calls, e)
		}
	}
	return calls
}

func (s *moduleSet) sqlInvocationSources(use *analysis.CandidateUse, info *sqlTextInfo) {
	calls := info.calls
	if len(calls) == 0 {
		return
	}
	refs := append([]analysis.Span{}, info.defs...)
	for _, e := range use.Context {
		if e.Kind == "route_registration" {
			refs = append(refs, e.Span)
		}
	}
	parse.SQLInvocationSources(use, calls, refs, s.sqlSourceFile)
}
