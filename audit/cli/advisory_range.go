package cli

import "github.com/zazzcode/zazzles/audit/internal/compare"

// OutsideAdvisoryRange tells the remediation tool whether an installed version lies outside an
// advisory's affected range, by the rules of audit compare. readable is false when the range is
// missing, or it or the version cannot be evaluated; a caller must then leave the copy undecided.
func OutsideAdvisoryRange(ecosystem, affected, installed string) (outside, readable bool) {
	return compare.OutsideRange(ecosystem, affected, installed)
}
