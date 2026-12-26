package report

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// targetWords is what the report says about a plan's target, from an advisory database range or, when
// osv is empty, from the audit tool's range.
func targetWords(ecosystem, version, target, osv, tool string) string {
	o := toolOccurrence("left", version, tool, "")
	if osv != "" {
		o.advisory.Enrichment = &model.Enrichment{OSV: &model.OSVDetail{Affected: []model.OSVAffected{{Package: "left", Ranges: []model.OSVRange{{
			Type: "ECOSYSTEM", Events: []model.OSVRangeEvent{{Introduced: "1.0.0"}, {Fixed: osv}}}}}}}}
	}
	_, fixed := patchSources([]occurrence{o})
	lines, warnings := confirmations([]digest.CopyState{{Ecosystem: ecosystem, Name: "left", Version: version, Location: "left", ClearedBy: "row", Target: target}}, fixed)
	return fmt.Sprintf("%s %s", lines, warnings)
}

// The expected texts were taken from a run before the reader got the version scheme of the ecosystem.
// Python and Composer ranges are read in npm's order; that is kept here on purpose.
func TestRangeReadersKeepResults(t *testing.T) {
	for _, tc := range []struct{ ecosystem, target, osv, tool, want string }{
		{"npm", "1.4.0", "1.5.0", "", `[] [<code>left 1.2.0</code> at <code>left</code>: plan installs <code>1.4.0</code>, inside the affected range <code>&gt;=1.0.0 &lt;1.5.0</code>]`},
		{"python", "1.4.0", "1.5.0", "", `[] [<code>left 1.2.0</code> at <code>left</code>: plan installs <code>1.4.0</code>, inside the affected range <code>&gt;=1.0.0 &lt;1.5.0</code>]`},
		{"python", "1.5.0", "1.5.0", "", `[<code>left 1.2.0</code> at <code>left</code>: plan installs <code>1.5.0</code>, outside every affected range; at or above the fixed version <code>1.5.0</code>] []`},
		{"python", "1.4", "1.5.0", "", `[<code>left 1.2.0</code> at <code>left</code>: plan installs <code>1.4</code>, outside every affected range] []`},
		{"python", "1.5.0rc1", "1.5.0", "", `[<code>left 1.2.0</code> at <code>left</code>: plan installs <code>1.5.0rc1</code>, outside every affected range] []`},
		{"python", "1.4.0", "", ">=1.0.0,<1.5.0", `[<code>left 1.2.0</code> at <code>left</code>: plan installs <code>1.4.0</code>; no affected range or fixed version stated] []`},
		{"php", "1.4.0", "1.5.0", "", `[] [<code>left 1.2.0</code> at <code>left</code>: plan installs <code>1.4.0</code>, inside the affected range <code>&gt;=1.0.0 &lt;1.5.0</code>]`},
		{"php", "1.5.0", "1.5.0", "", `[<code>left 1.2.0</code> at <code>left</code>: plan installs <code>1.5.0</code>, outside every affected range; at or above the fixed version <code>1.5.0</code>] []`},
		{"php", "1.4.0", "", ">=1.0.0,<1.5.0", `[<code>left 1.2.0</code> at <code>left</code>: plan installs <code>1.4.0</code>; no affected range or fixed version stated] []`},
		{"php", "1.5.0", "", "<1.5.0", `[<code>left 1.2.0</code> at <code>left</code>: plan installs <code>1.5.0</code>, outside every affected range] []`},
	} {
		if got := targetWords(tc.ecosystem, "1.2.0", tc.target, tc.osv, tc.tool); got != tc.want {
			t.Errorf("%s %s, osv %q, tool %q:\n got %s\nwant %s", tc.ecosystem, tc.target, tc.osv, tc.tool, got, tc.want)
		}
	}
}

// One advisory that an npm and a Maven project share: the fixes of each are compared in its own
// order, whichever project comes first. 1.0-final is 1.0 for Maven and another version for npm.
func TestDisagreementIsPerVersionScheme(t *testing.T) {
	shared := func(ecosystem, database, nvd string) occurrence {
		o := toolOccurrence(ecosystem+":left", "0.9.0", "", "")
		o.ecosystem = ecosystem
		o.advisory.Enrichment = &model.Enrichment{
			OSV: &model.OSVDetail{Affected: []model.OSVAffected{{Package: ecosystem + ":left", Ranges: []model.OSVRange{{Type: "ECOSYSTEM",
				Events: []model.OSVRangeEvent{{Introduced: "0"}, {Fixed: database}}}}}}},
			NVD: []model.NVDDetail{{CVE: "CVE-2026-0001", FixedRelease: &model.FixedRelease{Version: nvd}}},
		}
		return o
	}
	left, right := shared("npm", "1.0.0", "1.1.0"), shared("maven", "2.0", "2.0-final")
	want := `[Sources disagree: NVD fixes in <code>1.1.0</code>, the advisory database in <code>1.0.0</code>.]`
	for _, occurrences := range [][]occurrence{{left, right}, {right, left}} {
		if got := fmt.Sprint(newAdvisoryBlock("GHSA-test", occurrences, nil).Patch.Warnings); got != want {
			t.Errorf("%s first: %s", occurrences[0].ecosystem, got)
		}
	}
	both := shared("maven", "2.0", "2.1.Final")
	if a, b := fmt.Sprint(disagreements([]occurrence{left, both})), fmt.Sprint(disagreements([]occurrence{both, left})); a != b || a == want {
		t.Errorf("the order of the projects matters: %s, %s", a, b)
	}
}

// Nothing is said about a version that Audit cannot order.
func TestUnknownEcosystemIsRefused(t *testing.T) {
	want := `[<code>left 1.2.0</code> at <code>left</code>: plan installs <code>1.4.0</code>] []`
	for _, ranges := range [][2]string{{"1.5.0", ""}, {"", ">=1.0.0 <1.5.0"}} {
		if got := targetWords("zz-unknown", "1.2.0", "1.4.0", ranges[0], ranges[1]); got != want {
			t.Errorf("%v:\n got %s\nwant %s", ranges, got, want)
		}
		if got := targetWords("npm", "1.2.0", "1.4.0", ranges[0], ranges[1]); got == want {
			t.Errorf("%v: npm lost its statement", ranges)
		}
	}
	for _, r := range []affectedRange{{introduced: "1.0.0", fixed: "1.5.0"}, {tool: "<1.5.0"}} {
		if inside, known := r.contains("zz-unknown", "1.4.0"); inside || known {
			t.Errorf("%+v was decided", r)
		}
	}
	v := fixedVersions{database: map[string][]string{"left": {"1.4.0"}}, nvd: []string{"1.5.0"}}
	if len(disagreement(model.VersionsOf("zz-unknown"), v)) != 0 || len(disagreement(model.VersionsOf("npm"), v)) != 1 {
		t.Error("the fixes were compared with the wrong versions")
	}
}

// The rows and their answers are those of the scanner's reader (TestMavenFixTarget in osvscanner).
func TestMavenRangeReadersAgree(t *testing.T) {
	data, err := os.ReadFile("../../testdata/maven/ranges.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Name, Version string
		Affected      [][]model.OSVRangeEvent
		Inside        bool
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		inside := map[string]bool{}
		for _, events := range row.Affected {
			for _, segment := range segments(model.OSVRange{Type: "ECOSYSTEM", Events: events}) {
				for source, r := range map[string]affectedRange{"database": segment, "tool": {tool: cmp.Or(segment.text, ">=0")}} {
					in, known := r.contains(model.EcosystemMaven, row.Version)
					if !known {
						t.Errorf("%s: %s range %+v was not read", row.Name, source, r)
					}
					inside[source] = inside[source] || in
				}
			}
		}
		if inside["database"] != row.Inside || inside["tool"] != row.Inside {
			t.Errorf("%s: %v, want %v", row.Name, inside, row.Inside)
		}
	}
}
