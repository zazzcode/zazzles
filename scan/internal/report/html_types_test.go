package report

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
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
			{"confirmed_vulnerability", "vulnerable", "confirmed-vulnerability", 1, 0, 0},
			{"confirmed_data_exposure", "exposed", "confirmed-data-exposure", 0, 1, 0},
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
				if p.Named != tt.label+" (1)" || p.Tone != tt.tone || p.Confirmed != tt.confirmed || p.Exposed != tt.exposed || p.Review != tt.review {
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
	if validation.Review != 1 || validation.Exposed != 0 || validation.Named != "review (1)" {
		t.Errorf("the validation pill reads the status of the record: %+v", validation)
	}
	if exposure.Count != 3 || exposure.Confirmed != 1 || exposure.Exposed != 1 || exposure.Review != 1 || exposure.Named != "vulnerable (1) · exposed (1)" || exposure.Others != 1 {
		t.Errorf("the pill of a mixed type: %+v", exposure)
	}
	r := homePageReport()
	ownRecords(r, "r06", map[string]int{"confirmed_data_exposure": 2})
	page := renderSharedHTML(t, r)
	for _, want := range []string{`aria-label="SQL Injection glossary: exposed (2); 2 records: 0 Vulnerable, 2 Exposed, 0 Poor practice, 0 Review, 0 Protected, 0 Not applicable"`,
		`<span class="pill-status">· exposed (2)</span>`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
}

// TestMixedPill: the pill of a type with several results takes the tone and
// the word of its worst outcome, as the category of a card does, counts the
// records of that outcome and says how many records have another result.
// Vulnerable and Exposed have one priority, so a pill with both names both,
// with the tone of Vulnerable. The name a screen
// reader reads says the same and counts every outcome by its column word.
func TestMixedPill(t *testing.T) {
	tones := map[scanmeaning.Outcome]string{scanmeaning.OutcomeConfirmed: "confirmed-vulnerability", scanmeaning.OutcomeExposed: "confirmed-data-exposure",
		scanmeaning.OutcomePoorPractice: "poor-practice", scanmeaning.OutcomeReview: "review", scanmeaning.OutcomeProtected: "protected", scanmeaning.OutcomeNotApplicable: "analysis"}
	pill := regexp.MustCompile(`<button type="button" class="type-pill ([a-z-]+)"[^>]*aria-label="SQL Injection glossary: ([^"]*)">SQL Injection <span class="pill-status">· ([^<]*)</span>`)
	for _, a := range scanmeaning.FinalStatuses() {
		for _, b := range scanmeaning.FinalStatuses() {
			oa, _, _ := scanmeaning.FinalStatus(a)
			ob, _, _ := scanmeaning.FinalStatus(b)
			if oa == ob {
				continue
			}
			worst := scanmeaning.Worst(oa, ob)
			r := homePageReport()
			ownRecords(r, "r06", map[string]int{a: 1, b: 2})
			var found []string
			for _, m := range pill.FindAllStringSubmatch(renderSharedHTML(t, r), -1) {
				if strings.Contains(m[2], "; 3 records: ") {
					found = append(found, m[1], html.UnescapeString(m[3]), html.UnescapeString(m[2]))
				}
			}
			n, others := 1, 2
			if worst == ob {
				n, others = 2, 1
			}
			words := fmt.Sprintf("%s (%d) +%s", strings.ToLower(worst.Column()), n, plural(others, "other record"))
			if oa.Priority() == ob.Priority() {
				words = fmt.Sprintf("vulnerable (%d) · exposed (%d)", n, others)
			}
			var counts []string
			for _, o := range scanmeaning.Outcomes() {
				c := 0
				if o == oa {
					c = 1
				} else if o == ob {
					c = 2
				}
				counts = append(counts, fmt.Sprintf("%d %s", c, o.Column()))
			}
			name := words + "; 3 records: " + strings.Join(counts, ", ")
			if a == "supported_potential" || b == "supported_potential" {
				name += "; Review includes " + plural(map[bool]int{true: 1, false: 2}[a == "supported_potential"], "potential issue")
			}
			if len(found) != 3 || found[0] != tones[worst] || found[1] != words || found[2] != name {
				t.Errorf("%s and two %s: the pill is %q, want the tone %s, the words %q and the name %q", a, b, found, tones[worst], words, name)
			}
		}
	}
	// Two records with two further results are two records after the plus.
	r := homePageReport()
	ownRecords(r, "r06", map[string]int{"confirmed_vulnerability": 1, "confirmed_data_exposure": 2, "poor_practice": 1, "needs_review": 1})
	if page, want := renderSharedHTML(t, r), `<span class="pill-status">· vulnerable (1) · exposed (2) +2 other records</span>`; !strings.Contains(page, want) {
		t.Errorf("the page lacks %q", want)
	}
	// One outcome in two statuses is no mix, and one record is "1 record".
	r = homePageReport()
	ownRecords(r, "r06", map[string]int{"needs_review": 1, "supported_potential": 1})
	ownRecords(r, "r07", map[string]int{"confirmed_data_exposure": 1})
	page := renderSharedHTML(t, r)
	for _, want := range []string{`aria-label="SQL Injection glossary: review (2); 2 records: 0 Vulnerable, 0 Exposed, 0 Poor practice, 2 Review, 0 Protected, 0 Not applicable; Review includes 1 potential issue">SQL Injection <span class="pill-status">· review (2)</span>`,
		`aria-label="SQL Injection glossary: exposed (1); 1 record: 0 Vulnerable, 1 Exposed, 0 Poor practice, 0 Review, 0 Protected, 0 Not applicable">SQL Injection <span class="pill-status">· exposed (1)</span>`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
}
