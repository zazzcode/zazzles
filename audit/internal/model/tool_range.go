package model

import "slices"

// ToolRange is the affected range that one record of an audit tool gives: a range expression, or
// the intervals of a Python record.
type ToolRange struct {
	Expression string
	Python     *PythonFixEvidence
}

// JoinToolRanges gives each advisory the ranges of every record of its package that shares an ID
// with it, also of a record that holds only another installed version. When one of these records
// has no range that can be read, the advisory gets none.
func JoinToolRanges(advisories, records []Advisory) {
	records = slices.Clone(records) // They can be the advisories themselves.
	for i := range advisories {
		var joined []ToolRange
		for _, record := range records {
			if !sameAdvisory(advisories[i], record) {
				continue
			}
			if len(record.ToolRanges) == 0 {
				joined = nil
				break
			}
			joined = append(joined, record.ToolRanges...)
		}
		advisories[i].ToolRanges = joined
	}
}
