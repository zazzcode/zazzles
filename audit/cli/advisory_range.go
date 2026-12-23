package cli

import "github.com/zazzcode/zazzles/audit/internal/compare"

// OutsideAdvisoryRange tells the remediation tool whether an installed version lies outside an
// advisory's affected range, or outside its fix versions when it has no range, by the rules of
// audit compare. from is the affected version of the baseline. readable is false when the range
// or the version cannot be evaluated; a caller must then leave the copy undecided.
func OutsideAdvisoryRange(ecosystem, affected string, fixVersions []string, from, installed string) (outside, readable bool) {
	return compare.OutsidePredicate(ecosystem, compare.Advisory{Affected: affected, FixVersions: fixVersions}, from, installed)
}
