package enrich

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// rangeResult is what the range readers say about one version: the OSV fix, whether the OSV record's
// symbols apply, NVD's fixed release, and the fix that the library gets.
func rangeResult(t *testing.T, ecosystem, collection, fixed, version string) string {
	t.Helper()
	osv := &osvRecord{}
	if err := json.Unmarshal(fmt.Appendf(nil, `{"id":"GHSA-f82v-jwr5-mffw","affected":[{"package":{"name":"acme/left","ecosystem":%q},
		"ecosystem_specific":{"symbols":["read"]},"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"1.0.0"},{"fixed":%q}]}]}]}`, ecosystem, fixed), osv); err != nil {
		t.Fatal(err)
	}
	detail, fix := osv.detail(ecosystem, "acme/left", version)
	nvd := &nvdRecord{}
	if err := json.Unmarshal(fmt.Appendf(nil, `{"id":"CVE-2025-29927","descriptions":[{"lang":"en","value":"The issue is fixed in version %s."}],
		"affected":[{"source":"test","affectedData":[{"packageName":"acme/left","collectionURL":%q,
		"versions":[{"version":"1.0.0","lessThan":%q,"status":"affected"}]}]}]}`, fixed, collection, fixed), nvd); err != nil {
		t.Fatal(err)
	}
	release := ""
	if d := nvd.detail(ecosystem, "acme/left", version); d.FixedRelease != nil {
		release = d.FixedRelease.Version
	}
	l := model.Library{Name: "acme/left", Version: version, Advisories: []model.Advisory{{IDs: []string{"GHSA-1"}}}, Fix: model.Fix{Unresolved: []string{"GHSA-1"}}}
	fillFixes([]*advisoryTarget{{ecosystem: ecosystem, library: &l, advisory: &l.Advisories[0], fix: fix, fixSource: "osv"}})
	return fmt.Sprintf("osv %q symbols %d nvd %q target %q %q named %t", fix, len(detail.AffectedSymbols), release, l.Fix.Target, l.Fix.Change,
		namesFixedRelease(ecosystem, version, detail.Affected))
}

// The expected texts were taken from a run before the readers got the version scheme of the
// ecosystem. PyPI and Packagist ranges are read in npm's order; that is kept here on purpose.
func TestRangeReadersKeepResults(t *testing.T) {
	const pypi, packagist, npmjs = "https://pypi.org", "https://packagist.org", "https://registry.npmjs.org"
	for _, tc := range []struct{ ecosystem, collection, fixed, version, want string }{
		{"npm", npmjs, "1.5.0", "1.2.0", `osv "1.5.0" symbols 1 nvd "1.5.0" target "1.5.0" "minor" named true`},
		{"PyPI", pypi, "1.5.0", "1.2.0", `osv "1.5.0" symbols 1 nvd "1.5.0" target "" "" named true`},
		{"PyPI", pypi, "1.5.0", "1.5.0", `osv "" symbols 0 nvd "" target "" "" named false`},
		{"PyPI", pypi, "1.5", "1.2.0", `osv "" symbols 0 nvd "" target "" "" named true`},
		{"PyPI", pypi, "1.5.0", "1.2", `osv "" symbols 0 nvd "" target "" "" named true`},
		{"PyPI", pypi, "1.5.0", "1.2.0rc1", `osv "" symbols 0 nvd "" target "" "" named true`},
		{"Packagist", packagist, "1.5.0", "1.2.0", `osv "1.5.0" symbols 1 nvd "1.5.0" target "1.5.0" "minor" named true`},
		{"Packagist", packagist, "1.5.0", "v1.2.0", `osv "1.5.0" symbols 1 nvd "1.5.0" target "1.5.0" "minor" named true`},
		{"Packagist", packagist, "1.5.0", "2.0.0", `osv "" symbols 0 nvd "" target "" "" named false`},
		{"Packagist", packagist, "1.5", "1.2.0", `osv "" symbols 0 nvd "" target "" "" named true`},
	} {
		if got := rangeResult(t, tc.ecosystem, tc.collection, tc.fixed, tc.version); got != tc.want {
			t.Errorf("%s %s, fixed %s:\n got %s\nwant %s", tc.ecosystem, tc.version, tc.fixed, got, tc.want)
		}
	}
}

// Without a version scheme no range is read, so no fix is found and no symbol applies.
func TestUnknownEcosystemIsRefused(t *testing.T) {
	want := `osv "" symbols 0 nvd "" target "" "" named false`
	if got := rangeResult(t, "zz-unknown", "https://registry.npmjs.org", "1.5.0", "1.2.0"); got != want {
		t.Errorf("got %s\nwant %s", got, want)
	}
	entry := nvdVersion{Version: "1.0.0", LessThan: "1.5.0", Status: "affected"}
	if entry.covers(model.VersionsOf("zz-unknown"), "1.2.0") || !entry.covers(model.VersionsOf("npm"), "1.2.0") {
		t.Error("an NVD entry was read with the wrong versions")
	}
	l := model.Library{Name: "left", Version: "1.2.0", Advisories: []model.Advisory{{IDs: []string{"GHSA-1"}}}, Fix: model.Fix{Unresolved: []string{"GHSA-1"}}}
	fillFixes([]*advisoryTarget{{ecosystem: "zz-unknown", library: &l, advisory: &l.Advisories[0], fix: "1.5.0", fixSource: "osv"}})
	if l.Fix.Target != "" || len(l.Fix.Unresolved) != 1 {
		t.Errorf("a fix was filled in: %+v", l.Fix)
	}
}

// The rows and their answers are those of the scanner's reader (TestMavenFixTarget in osvscanner).
// The fix of a Maven library stays as that reader chose it.
func TestMavenRangeReadersAgree(t *testing.T) {
	data, err := os.ReadFile("../../testdata/maven/ranges.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Name, Version string
		Affected      []json.RawMessage
		Inside        bool
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		covered := false
		for _, events := range row.Affected {
			osv := &osvRecord{}
			if err := json.Unmarshal(fmt.Appendf(nil, `{"id":"GHSA-f82v-jwr5-mffw","affected":[{"package":{"name":"g:a","ecosystem":"Maven"},
				"ecosystem_specific":{"symbols":["read"]},"ranges":[{"type":"ECOSYSTEM","events":%s}]}]}`, events), osv); err != nil {
				t.Fatal(err)
			}
			detail, _ := osv.detail("Maven", "g:a", row.Version)
			covered = covered || len(detail.AffectedSymbols) > 0
		}
		if covered != row.Inside {
			t.Errorf("%s: covered %v, want %v", row.Name, covered, row.Inside)
		}
	}
	l := model.Library{Name: "g:a", Version: "1.0", Advisories: []model.Advisory{{IDs: []string{"GHSA-1"}}}, Fix: model.Fix{Unresolved: []string{"GHSA-1"}}}
	fillFixes([]*advisoryTarget{{ecosystem: "Maven", library: &l, advisory: &l.Advisories[0], fix: "1.5", fixSource: "osv"}})
	if l.Fix.Target != "" || len(l.Fix.Unresolved) != 1 || l.ToolFix != nil {
		t.Errorf("advisory detail changed the fix: %+v", l.Fix)
	}
}
