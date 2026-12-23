package facts_test

import (
	"encoding/json"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

// Only version ranges say where the affected versions end: a list of versions does not.
func TestOSVRangesHold(t *testing.T) {
	policy := facts.VersionPolicy{Valid: model.IsPythonVersion, Stable: model.StablePythonVersion,
		Compare: func(a, b string) int { result, _ := model.ComparePythonVersions(a, b); return result }}
	ended := []model.OSVRange{{Type: "ECOSYSTEM", Events: []model.OSVRangeEvent{{Introduced: "0"}, {LastAffected: "1.5.0"}}}}
	for _, tc := range []struct {
		name, version string
		entries       []model.OSVAffected
		want          bool
	}{
		{"in the range", "1.4", []model.OSVAffected{{Ranges: ended}}, true},
		{"listed above the range", "2.1.0", []model.OSVAffected{{Ranges: ended, Versions: []string{"1.5.0", "2.1.0"}}}, false},
		{"list only", "2.1.0", []model.OSVAffected{{Versions: []string{"2.1.0"}}}, false},
		{"list in another entry", "1.4", []model.OSVAffected{{Ranges: ended}, {Versions: []string{"1.4"}}}, false},
		{"no entry", "1.4", nil, false},
	} {
		if got := facts.OSVRangesHold(policy, tc.entries, tc.version); got != tc.want {
			t.Errorf("%s: got %t, want %t", tc.name, got, tc.want)
		}
	}
}

func TestAboveLastAffected(t *testing.T) {
	policies := map[string]facts.VersionPolicy{
		"python": {Match: model.MatchPythonSpecifier, Valid: model.IsPythonVersion, Stable: model.StablePythonVersion,
			Compare: func(a, b string) int { result, _ := model.ComparePythonVersions(a, b); return result }},
		"php": {Match: model.MatchComposerConstraint, Valid: model.IsComposerStable, Stable: model.IsComposerStable, Compare: model.CompareComposerVersions},
		"npm": {NPM: true, Match: npm.MatchRange, Valid: model.IsVersion, Stable: model.IsStableVersion, Compare: model.CompareVersions},
	}
	const first = `{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"last_affected":"1.5.0"}]}`
	const second = `{"type":"ECOSYSTEM","events":[{"introduced":"2.0.0"},{"last_affected":"2.10.1"}]}`
	const git = `{"type":"GIT","events":[{"introduced":"0"}]}`
	for _, tc := range []struct{ name, ecosystem, entries, version, last, specifier string }{
		{"above", "python", `[{"ranges":[` + second + `]}]`, "2.15.0", "2.10.1", ">=2.0.0,<=2.10.1"},
		{"the last affected version", "python", `[{"ranges":[` + second + `]}]`, "2.10.1", "", ">=2.0.0,<=2.10.1"},
		{"post release", "python", `[{"ranges":[` + second + `]}]`, "2.10.1.post1", "2.10.1", ">=2.0.0,<=2.10.1"},
		{"prerelease of the last affected version", "python", `[{"ranges":[` + second + `]}]`, "2.10.1rc1", "", ">=2.0.0,<=2.10.1"},
		{"between two ranges", "python", `[{"ranges":[` + first + `,` + second + `]}]`, "1.9.0", "1.5.0", "<=1.5.0 || >=2.0.0,<=2.10.1"},
		{"inside the second range", "python", `[{"ranges":[` + first + `,` + second + `]}]`, "2.4.0", "", "<=1.5.0 || >=2.0.0,<=2.10.1"},
		{"second record is wider", "python", `[{"ranges":[` + first + `]},{"ranges":[` + second + `]}]`, "2.4.0", "", "<=1.5.0 || >=2.0.0,<=2.10.1"},
		{"open second range", "python", `[{"ranges":[` + first + `,{"type":"ECOSYSTEM","events":[{"introduced":"2.0.0"}]}]}]`, "2.15.0", "", "<=1.5.0 || >=2.0.0"},
		{"listed version above the range", "python", `[{"ranges":[` + second + `],"versions":["2.9.0","2.15.0"]}]`, "2.15.0", "", "==2.15.0 || >=2.0.0,<=2.10.1"},
		{"no end", "python", `[{"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"}]}]}]`, "2.15.0", "", ""},
		{"commits only", "python", `[{"ranges":[` + git + `],"versions":["2.10.1"]}]`, "2.15.0", "", ""},
		{"commits beside a range", "python", `[{"ranges":[` + git + `,` + second + `]}]`, "2.15.0", "2.10.1", ">=2.0.0,<=2.10.1"},
		{"another record without an end", "python", `[{"ranges":[` + second + `]},{"ranges":[` + git + `]}]`, "2.15.0", "", ""},
		{"versions only", "python", `[{"versions":["2.10.1"]}]`, "2.15.0", "", ""},
		{"unreadable end", "python", `[{"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"last_affected":"unknown"}]}]}]`, "2.15.0", "", ""},
		{"fixed end", "python", `[{"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"fixed":"2.10.1"}]}]}]`, "2.15.0", "", "<2.10.1"},
		{"no record", "python", `[]`, "2.15.0", "", ""},
		{"npm", "npm", `[{"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"last_affected":"2.10.1"}]}]}]`, "2.10.2", "2.10.1", ""},
		{"npm prerelease above", "npm", `[{"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"last_affected":"2.10.1"}]}]}]`, "2.10.2-beta.1", "2.10.1", ""},
		{"npm prerelease below", "npm", `[{"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"last_affected":"2.10.1"}]}]}]`, "2.10.1-beta.1", "", ""},
		{"Composer", "php", `[{"ranges":[` + second + `]}]`, "v2.10.2", "2.10.1", ""},
		{"Composer branch", "php", `[{"ranges":[` + second + `]}]`, "dev-main", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var entries []model.OSVAffected
			if err := json.Unmarshal([]byte(tc.entries), &entries); err != nil {
				t.Fatal(err)
			}
			if got := facts.AboveLastAffected(policies[tc.ecosystem], entries, tc.version); got != tc.last {
				t.Errorf("last affected %q, want %q", got, tc.last)
			}
			if tc.ecosystem != "python" {
				return
			}
			if got := facts.PythonAdvisoryRange(policies["python"], entries); got != tc.specifier {
				t.Errorf("range %q, want %q", got, tc.specifier)
			}
		})
	}
}
