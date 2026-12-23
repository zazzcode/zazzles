package schema

import (
	"encoding/json"
	"slices"
)

// RecordLimit bounds the existing decision data in a dependencies.jsonl line.
const RecordLimit = 4096

// MemberRecordLimit bounds the full line when workspace member lists are present.
const MemberRecordLimit = 64 << 10

// SupportRecordLimit bounds the support dates of a line, which count toward neither limit: at most
// five objects of bounded fields. They must not push out a reference or stop the digest.
const SupportRecordLimit = 8 << 10

// DependencyRecordOverCap keeps the original limit for decision data while giving exact
// workspace lists a separate allowance. Only recognized, nonempty string arrays qualify.
func DependencyRecordOverCap(line []byte) bool {
	if len(line) <= RecordLimit {
		return false
	}
	if len(line) > MemberRecordLimit+SupportRecordLimit {
		return true
	}
	var record map[string]json.RawMessage
	if json.Unmarshal(line, &record) != nil {
		return true
	}
	rest := len(line) - min(supportBytes(record), SupportRecordLimit)
	if rest > MemberRecordLimit {
		return true
	}
	memberBytes := memberFieldBytes(record, "other_members")
	for _, key := range []string{"clears", "leaves", "group"} {
		var opened map[string]json.RawMessage
		if json.Unmarshal(record[key], &opened) == nil {
			memberBytes += memberFieldBytes(opened, "members")
		}
	}
	return rest-memberBytes > RecordLimit
}

// supportBytes counts the support objects of a record and of its alternatives.
func supportBytes(record map[string]json.RawMessage) int {
	total := objectFieldBytes(record, "support")
	var alternatives []map[string]json.RawMessage
	if json.Unmarshal(record["alternatives"], &alternatives) == nil {
		for _, a := range alternatives {
			total += objectFieldBytes(a, "support")
		}
	}
	return total
}

func objectFieldBytes(fields map[string]json.RawMessage, key string) int {
	var object map[string]json.RawMessage
	if json.Unmarshal(fields[key], &object) != nil || len(object) == 0 {
		return 0
	}
	return fieldBytes(fields, key)
}

func memberFieldBytes(fields map[string]json.RawMessage, key string) int {
	raw := fields[key]
	var names []string
	if len(raw) == 0 || json.Unmarshal(raw, &names) != nil || len(names) == 0 || slices.Contains(names, "") {
		return 0
	}
	return fieldBytes(fields, key)
}

func fieldBytes(fields map[string]json.RawMessage, key string) int {
	// Include the literal field name, its quotes and colon, and one adjacent comma when
	// removing the field leaves any siblings. Whitespace remains part of the base budget.
	n := len(key) + 3 + len(fields[key])
	if len(fields) > 1 {
		n++
	}
	return n
}
