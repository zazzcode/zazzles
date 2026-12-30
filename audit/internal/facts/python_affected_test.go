package facts_test

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// A commit range says nothing about a version, so it leaves a version open only when it stands alone. The same
// holds for a listed version that pip does not take.
func TestPythonAffected(t *testing.T) {
	policy := facts.VersionPolicy{Match: model.MatchPythonSpecifier, Valid: model.IsPythonVersion, Stable: model.StablePythonVersion,
		Compare: func(a, b string) int { result, _ := model.ComparePythonVersions(a, b); return result }}
	zero, fixed := "0", "2.0"
	versions := model.OSVRange{Type: "ECOSYSTEM", Events: []model.OSVRangeEvent{{Introduced: zero}, {Fixed: fixed}}}
	commits := model.OSVRange{Type: "GIT", Events: []model.OSVRangeEvent{{Introduced: zero}}}
	for name, tc := range map[string]struct {
		listed          []string
		ranges          []model.OSVRange
		version         string
		affected, known bool
	}{
		"in the range":             {nil, []model.OSVRange{versions}, "1.0", true, true},
		"after it":                 {nil, []model.OSVRange{versions}, "2.0", false, true},
		"after it, beside commits": {nil, []model.OSVRange{commits, versions}, "2.0", false, true},
		"in it, beside commits":    {nil, []model.OSVRange{commits, versions}, "1.0", true, true},
		"commits alone":            {nil, []model.OSVRange{commits}, "2.0", false, false},
		"a listed version that pip does not take": {[]string{"0.9-eevee", "1.0"}, []model.OSVRange{versions}, "2.0", false, true},
		"such a version alone":                    {[]string{"0.9-eevee"}, nil, "2.0", false, false},
		"a listed version":                        {[]string{"0.9-eevee", "2.0"}, []model.OSVRange{versions}, "2.0.0", true, true},
	} {
		advisories := []facts.PackageAdvisory{{ID: "GHSA-2222-3333-4444", Affected: []model.OSVAffected{{Ranges: tc.ranges, Versions: tc.listed}}}}
		affected, known := facts.PythonAffected(policy, advisories, tc.version)
		if affected != tc.affected || known != tc.known {
			t.Errorf("%s: %v, %v", name, affected, known)
		}
		if len(advisories[0].Affected[0].Ranges) != len(tc.ranges) {
			t.Errorf("%s: the advisory was changed", name)
		}
	}
}
