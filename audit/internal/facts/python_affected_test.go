package facts_test

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// A commit range says nothing about a version, so it leaves a version open only when it stands alone.
func TestPythonAffected(t *testing.T) {
	policy := facts.VersionPolicy{Match: model.MatchPythonSpecifier, Valid: model.IsPythonVersion, Stable: model.StablePythonVersion,
		Compare: func(a, b string) int { result, _ := model.ComparePythonVersions(a, b); return result }}
	zero, fixed := "0", "2.0"
	versions := model.OSVRange{Type: "ECOSYSTEM", Events: []model.OSVRangeEvent{{Introduced: zero}, {Fixed: fixed}}}
	commits := model.OSVRange{Type: "GIT", Events: []model.OSVRangeEvent{{Introduced: zero}}}
	for name, tc := range map[string]struct {
		ranges          []model.OSVRange
		version         string
		affected, known bool
	}{
		"in the range":             {[]model.OSVRange{versions}, "1.0", true, true},
		"after it":                 {[]model.OSVRange{versions}, "2.0", false, true},
		"after it, beside commits": {[]model.OSVRange{commits, versions}, "2.0", false, true},
		"in it, beside commits":    {[]model.OSVRange{commits, versions}, "1.0", true, true},
		"commits alone":            {[]model.OSVRange{commits}, "2.0", false, false},
	} {
		advisories := []facts.PackageAdvisory{{ID: "GHSA-2222-3333-4444", Affected: []model.OSVAffected{{Ranges: tc.ranges}}}}
		affected, known := facts.PythonAffected(policy, advisories, tc.version)
		if affected != tc.affected || known != tc.known {
			t.Errorf("%s: %v, %v", name, affected, known)
		}
		if len(advisories[0].Affected[0].Ranges) != len(tc.ranges) {
			t.Errorf("%s: the advisory was changed", name)
		}
	}
}
