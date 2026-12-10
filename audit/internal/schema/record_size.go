package schema

import (
	"encoding/json"
	"slices"
)

// RecordLimit bounds the existing decision data in a dependencies.jsonl line.
const RecordLimit = 4096

// MemberRecordLimit bounds the full line when workspace member lists are present.
const MemberRecordLimit = 64 << 10

// DependencyRecordOverCap keeps the original limit for decision data while giving exact
// workspace lists a separate allowance. Only recognized, nonempty string arrays qualify.
func DependencyRecordOverCap(line []byte) bool {
	if len(line) <= RecordLimit {
		return false
	}
	if len(line) > MemberRecordLimit {
		return true
	}
	var record map[string]json.RawMessage
	if json.Unmarshal(line, &record) != nil {
		return true
	}
	memberBytes := memberFieldBytes(record, "other_members")
	for _, key := range []string{"clears", "leaves", "group"} {
		var opened map[string]json.RawMessage
		if json.Unmarshal(record[key], &opened) == nil {
			memberBytes += memberFieldBytes(opened, "members")
		}
	}
	return len(line)-memberBytes > RecordLimit
}

func memberFieldBytes(fields map[string]json.RawMessage, key string) int {
	raw := fields[key]
	var names []string
	if len(raw) == 0 || json.Unmarshal(raw, &names) != nil || len(names) == 0 || slices.Contains(names, "") {
		return 0
	}
	// Include the literal field name, its quotes and colon, and one adjacent comma when
	// removing the field leaves any siblings. Whitespace remains part of the base budget.
	n := len(key) + 3 + len(raw)
	if len(fields) > 1 {
		n++
	}
	return n
}
