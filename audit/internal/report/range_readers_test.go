package report

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Python and Composer ranges are read in npm's order; that is kept here on purpose.
func TestRangeReadersKeepResults(t *testing.T) {
	database := affectedRange{introduced: "1.0.0", fixed: "1.5.0"}
	for _, tc := range []struct {
		ecosystem, version string
		in                 affectedRange
		inside, known      bool
	}{
		{"npm", "1.4.0", database, true, true},
		{"python", "1.4.0", database, true, true},
		{"python", "1.5.0", database, false, true},
		{"python", "1.4", database, false, true},
		{"python", "1.5.0rc1", database, false, true},
		{"python", "1.4.0", affectedRange{tool: ">=1.0.0,<1.5.0"}, false, false},
		{"php", "1.4.0", database, true, true},
		{"php", "1.5.0", database, false, true},
		{"php", "1.4.0", affectedRange{tool: ">=1.0.0,<1.5.0"}, false, false},
		{"php", "1.5.0", affectedRange{tool: "<1.5.0"}, false, true},
	} {
		if inside, known := tc.in.contains(tc.ecosystem, tc.version); inside != tc.inside || known != tc.known {
			t.Errorf("%s %s in %+v: inside %t, known %t", tc.ecosystem, tc.version, tc.in, inside, known)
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
		if got := fmt.Sprint(newAdvisoryBlock("GHSA-test", occurrences).Patch.Warnings); got != want {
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
	for _, r := range []affectedRange{{introduced: "1.0.0", fixed: "1.5.0"}, {tool: "<1.5.0"}} {
		if inside, known := r.contains("zz-unknown", "1.4.0"); inside || known {
			t.Errorf("%+v was decided", r)
		}
		if inside, known := r.contains("npm", "1.4.0"); !inside || !known {
			t.Errorf("%+v was not decided for npm", r)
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
