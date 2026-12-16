package review

import (
	"github.com/zazzcode/zazzles/agent/internal/codescan"
)

// Matches of check (spec 04, 4.4). Go never guesses: an item that may be an
// earlier one waits for the agent's decision.
const (
	matchSame     = "same"
	matchPossible = "possible"
	matchNew      = "new"
)

func entryKey(kind, method, route *string) string {
	return "entry\x00" + deref(kind) + "\x00" + deref(method) + "\x00" + deref(route)
}

func deref(s *string) string {
	if s == nil {
		return "\x01null"
	}
	return *s
}

// keys are the places an entry records: its entry and its operation's file.
func keys(e entry) []string {
	k := []string{e.Kind + "\x00" + entryKey(e.Entry.Kind, e.Entry.Method, e.Entry.Path)}
	if e.Operation.File != nil {
		return append(k, e.Kind+"\x00file\x00"+*e.Operation.File)
	}
	return append(k, e.Kind+"\x00anyfile")
}

// resolve finds the log item of a packet item. A finding ID recorded before is
// the same item. Otherwise items of the same kind on an entry or operation
// file that any of their lines recorded are possible. Without an operation
// file on either side, every item of the kind is possible. An item whose first
// entry came from this same scan under another finding ID is certainly
// another record of that scan and is returned as excluded, unless both have
// the same operation (file and lines): they may be one weakness in shared
// code. An item that reached this scan only through continues stays possible.
func (s *state) resolve(p codescan.SavedItem) (string, *itemState, []*itemState, []*itemState) {
	if id, ok := s.byFind[p.FindingID]; ok {
		return matchSame, s.items[id], nil, nil
	}
	want := map[string]bool{p.Kind + "\x00" + entryKey(p.EntryKind, p.EntryMethod, p.EntryPath): true}
	if p.OperationPath != nil {
		want[p.Kind+"\x00file\x00"+*p.OperationPath] = true
	}
	var possible, excluded []*itemState
	for _, id := range s.order {
		it := s.items[id]
		if it.Last.Kind != p.Kind {
			continue
		}
		hit := p.OperationPath == nil || it.Keys[p.Kind+"\x00anyfile"]
		for k := range it.Keys {
			hit = hit || want[k]
		}
		switch {
		case !hit:
		case it.FirstScan == p.FindingsSHA256 && it.FirstFinding != p.FindingID && !sameOperation(it, p):
			excluded = append(excluded, it)
		default:
			possible = append(possible, it)
		}
	}
	if len(possible) > 0 {
		return matchPossible, nil, possible, excluded
	}
	return matchNew, nil, nil, excluded
}

// sameOperation reports that the packet item's operation has the file and
// lines of the item's first entry.
func sameOperation(it *itemState, p codescan.SavedItem) bool {
	return it.FirstOp != "" && it.FirstOp == opKey(p.OperationPath, p.OperationStart, p.OperationEnd)
}
