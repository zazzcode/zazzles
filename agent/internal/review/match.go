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
// file on either side, every item of the kind is possible.
func (s *state) resolve(p codescan.SavedItem) (string, *itemState, []*itemState) {
	if id, ok := s.byFind[p.FindingID]; ok {
		return matchSame, s.items[id], nil
	}
	want := map[string]bool{p.Kind + "\x00" + entryKey(p.EntryKind, p.EntryMethod, p.EntryPath): true}
	if p.OperationPath != nil {
		want[p.Kind+"\x00file\x00"+*p.OperationPath] = true
	}
	var possible []*itemState
	for _, id := range s.order {
		it := s.items[id]
		if it.Last.Kind != p.Kind || otherRecord(it, p) {
			continue
		}
		hit := p.OperationPath == nil || it.Keys[p.Kind+"\x00anyfile"]
		for k := range it.Keys {
			hit = hit || want[k]
		}
		if hit {
			possible = append(possible, it)
		}
	}
	if len(possible) > 0 {
		return matchPossible, nil, possible
	}
	return matchNew, nil, nil
}

// otherRecord reports that an item holds another finding of the same scan
// that the same saved packet lists: two records of one scan are two items.
// Without that proof the item stays possible.
func otherRecord(it *itemState, p codescan.SavedItem) bool {
	for f, scan := range it.Scans {
		if f != p.FindingID && scan == p.FindingsSHA256 && p.PacketFindings[f] {
			return true
		}
	}
	return false
}
