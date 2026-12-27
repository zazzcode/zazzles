package langpy

import (
	"fmt"

	sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// An operation has one record for each way of calls that leads to it in an entry, so that a
// checked call never stands for one that is not checked.

// waysPerOperation is the limit of such records of one operation in one entry.
const waysPerOperation = 24

// wayRecorded reports that the operation with this record ID needs no further record: it has one
// that came through the same calls, or as many as the limit allows, which is a gap.
func (f *pythonFlow) wayRecorded(id string, call *sitter.Node) bool {
	ways := 0
	for _, u := range f.report.Uses {
		if u.ID != id {
			continue
		}
		if analysis.SameCallPath(u.CallPath, f.path) {
			return true
		}
		ways++
	}
	if ways < waysPerOperation {
		return false
	}
	f.keepGaps([]analysis.Gap{{Kind: "work_limit", Detail: fmt.Sprintf("More calls lead to this operation than have a record: the limit is %d", waysPerOperation), At: parse.Span(f.module.file, call)}})
	return true
}

// sameWay reports two records of one entry whose operation is reached through the same calls.
func sameWay(a, b analysis.CandidateUse) bool {
	return a.EntryID == b.EntryID && analysis.SameCallPath(a.CallPath, b.CallPath)
}

// functionsOf counts the functions that have these records: each can have one for each way of
// calls that leads to the operation.
func functionsOf(taken []foundRecord) int {
	entries := map[string]bool{}
	for _, t := range taken {
		entries[t.use.EntryID] = true
	}
	return len(entries)
}
