package report

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestAnalyzerPillsPreserveFindingStatus(t *testing.T) {
	for id := range findingTypesByID {
		// The validation pill reads the validation assessment, not the status
		// of the record it stands on.
		if id == "input-validation" {
			continue
		}
		for _, tt := range []struct {
			status, label, tone        string
			confirmed, exposed, review int
		}{
			{"confirmed_vulnerability", "vulnerability", "confirmed-vulnerability", 1, 0, 0},
			{"confirmed_data_exposure", "data exposure", "confirmed-data-exposure", 0, 1, 0},
			{"poor_practice", "poor practice", "poor-practice", 0, 0, 0},
			{"needs_evidence", "review", "review", 0, 0, 1},
			{"not_applicable", "not applicable", "analysis", 0, 0, 0},
			{"protected_for_claim", "protected", "protected", 0, 0, 0},
		} {
			t.Run(id+"/"+tt.status, func(t *testing.T) {
				pills := rowTypePills([]htmlItem{{Finding: analysis.Finding{
					TypeIDs: []string{id}, Status: tt.status,
				}}})
				if len(pills) != 1 {
					t.Fatalf("pills = %+v", pills)
				}
				p := pills[0]
				if p.Status != tt.label || p.Tone != tt.tone || p.Confirmed != tt.confirmed || p.Exposed != tt.exposed || p.Review != tt.review {
					t.Fatalf("pill contradicts finding status %s: %+v", tt.status, p)
				}
			})
		}
	}
}

// TestExposurePill: the pill of a type with several records counts an
// exposure apart from a vulnerability and from Review, also in the name a
// screen reader reads, and an exposure says nothing about the validation of
// its input.
func TestExposurePill(t *testing.T) {
	item := func(status string, types ...string) htmlItem {
		return htmlItem{Finding: analysis.Finding{Status: status, TypeIDs: types}}
	}
	pills := rowTypePills([]htmlItem{item("confirmed_data_exposure", "sensitive-data-logging", "input-validation"),
		item("confirmed_vulnerability", "sensitive-data-logging"), item("needs_review", "sensitive-data-logging")})
	if len(pills) != 2 {
		t.Fatalf("pills = %+v", pills)
	}
	validation, exposure := pills[0], pills[1]
	if validation.Review != 1 || validation.Exposed != 0 || validation.Status != "review" {
		t.Errorf("the validation pill reads the status of the record: %+v", validation)
	}
	if exposure.Count != 3 || exposure.Confirmed != 1 || exposure.Exposed != 1 || exposure.Review != 1 || exposure.Status != "mixed status" {
		t.Errorf("the pill of a mixed type: %+v", exposure)
	}
	r := homePageReport()
	ownRecords(r, "r06", map[string]int{"confirmed_data_exposure": 2})
	page := renderSharedHTML(t, r)
	for _, want := range []string{"0 confirmed vulnerabilities, 2 confirmed data exposures, 0 poor practice, 0 potential issues, 0 to review, 0 protected, 0 not applicable",
		`<span class="pill-status">· data exposure (2)</span>`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
}
