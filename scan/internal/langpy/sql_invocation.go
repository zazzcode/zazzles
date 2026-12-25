package langpy

import "github.com/zazzcode/zazzles/scan/internal/analysis"

// Historical call_binding evidence includes completed helpers. Compare only
// the ordered snapshots of the frames that were active at the operation.
func (f *pythonFlow) sameSQLInvocation(context []analysis.Evidence) bool {
	i := 0
	for _, e := range context {
		if e.Kind != "sql_invocation" {
			continue
		}
		if i >= len(f.sqlCalls) || e.Span != f.sqlCalls[i].Span {
			return false
		}
		i++
	}
	return i == len(f.sqlCalls)
}
