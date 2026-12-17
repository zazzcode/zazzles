package langjs

import (
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// knownEntries leaves out what functionRoots adds: the entries of functions that the
// project does not call, the records in a function that a route hands to a package, and
// those through a method that is found by its name only. Tests of routes ask what the
// reader of the routes gives.
func knownEntries(r *analysis.AnalysisReport) *analysis.AnalysisReport {
	out, function := *r, map[string]bool{}
	out.Entries, out.Uses = nil, nil
	for _, e := range r.Entries {
		if function[e.ID] = e.Kind == analysis.FunctionEntryKind; !function[e.ID] {
			out.Entries = append(out.Entries, e)
		}
	}
	for _, u := range r.Uses {
		if !function[u.EntryID] && !gapKind(analysis.UnreadAround(u), analysis.FunctionOriginGap) && !byName(u) {
			out.Uses = append(out.Uses, u)
		}
	}
	out.Findings = slices.DeleteFunc(slices.Clone(r.Findings), func(f analysis.Finding) bool { return function[f.EntryID] })
	return &out
}
