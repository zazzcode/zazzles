package report

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The page part of 350.29: the five tiles and the problem chips, the
// divider of the entry-specific findings, the Start here panel, the rank
// labels, the Shared findings column, the route filter, the mixed indicator
// and the previous report. Every number on them is read from the home index
// (analysis.Homes): its totals and its ranked items.

var (
	tilePattern     = regexp.MustCompile(`data-figure="([a-z-]+)">(\d+)<`)
	tileHeadPattern = regexp.MustCompile(`<div class="stat"><strong data-figure="([a-z-]+)">\d+</strong><span>([^<]+)</span>`)
	chipPattern     = regexp.MustCompile(`<span class="pill s-[a-z_]+" data-figure-outcome="([a-z_]+)">(\d+) ([A-Za-z ]+)</span>`)
	dividerPattern  = regexp.MustCompile(`<p class="divider" id="entry-findings"><strong>Entry-specific findings</strong> · (\d+) across (\d+) entry points</p>`)
)

func renderPrepared(t *testing.T, r *analysis.AnalysisReport) (string, *Prepared) {
	t.Helper()
	p, err := PrepareSaved(r)
	if err != nil {
		t.Fatal(err)
	}
	var page bytes.Buffer
	if err := HTMLPrepared(&page, p, nil); err != nil {
		t.Fatal(err)
	}
	return page.String(), p
}

// TestHTMLStatTiles: five tiles, Findings (problems whose worst result asks
// for a repair, each once, split by part), Review, Protected, Not
// applicable and Entry points, in this order; the chips split the findings
// by result, zero included; the divider counts the entry-specific findings
// and the entry points. Review never adds to Findings, and the record line
// stays apart.
func TestHTMLStatTiles(t *testing.T) {
	for _, tc := range []struct {
		name string
		r    *analysis.AnalysisReport
		want map[string]int
	}{
		// 350.26: three findings, one shared and two at route r00.
		{"ten routes", tenRoutes("confirmed_data_exposure", "confirmed_vulnerability"), map[string]int{"findings": 3, "entry-specific": 2, "shared": 1, "setting": 0,
			"review": 0, "protected": 0, "not-applicable": 0, "entries": 10, "server": 10, "browser": 0, "vulnerable": 2, "exposed": 1, "poor_practice": 0}},
		// A setting of unknown reach and a route repair; the Review card is no finding.
		{"unknown reach", impactCases()[4].r, map[string]int{"findings": 2, "entry-specific": 1, "shared": 0, "setting": 1,
			"review": 1, "protected": 0, "not-applicable": 0, "entries": 3, "server": 3, "browser": 0, "vulnerable": 0, "exposed": 0, "poor_practice": 2}},
		{"one affected", impactCases()[6].r, map[string]int{"findings": 2, "entry-specific": 0, "shared": 2, "setting": 0,
			"review": 0, "protected": 0, "not-applicable": 0, "entries": 14, "server": 13, "browser": 1, "vulnerable": 1, "exposed": 1, "poor_practice": 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page, _ := renderPrepared(t, tc.r)
			got := map[string]int{}
			for _, m := range tilePattern.FindAllStringSubmatch(page, -1) {
				n, _ := strconv.Atoi(m[2])
				got[m[1]] = n
			}
			for _, m := range chipPattern.FindAllStringSubmatch(page, -1) {
				n, _ := strconv.Atoi(m[2])
				got[m[1]] = n
			}
			for k, v := range tc.want {
				if g, ok := got[k]; !ok || g != v {
					t.Errorf("%s is %d (shown %v), want %d", k, g, ok, v)
				}
			}
			d := dividerPattern.FindStringSubmatch(page)
			if d == nil || d[1] != strconv.Itoa(tc.want["entry-specific"]) || d[2] != strconv.Itoa(tc.want["entries"]) {
				t.Errorf("divider %v", d)
			}
		})
	}
	// Every outcome in every part: the tiles are the totals of the home
	// index, Findings is its three repair columns, and the parts sum to it.
	page, p := renderPrepared(t, sixOutcomeReport())
	tot := p.Homes.Totals
	all := tot.Settings.Plus(tot.Shared).Plus(tot.Entries)
	repair := func(c analysis.OutcomeCounts) int { return c.Vulnerable + c.Exposed + c.PoorPractice }
	want := map[string]int{"findings": repair(all), "entry-specific": repair(tot.Entries), "shared": repair(tot.Shared), "setting": repair(tot.Settings),
		"review": all.Review, "protected": all.Protected, "not-applicable": all.NotApplicable, "vulnerable": all.Vulnerable, "exposed": all.Exposed, "poor_practice": all.PoorPractice}
	got := map[string]int{}
	for _, m := range append(tilePattern.FindAllStringSubmatch(page, -1), chipPattern.FindAllStringSubmatch(page, -1)...) {
		n, _ := strconv.Atoi(m[2])
		got[m[1]] = n
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("six outcomes: %s is %d, want %d", k, got[k], v)
		}
	}
	if got["entry-specific"]+got["shared"]+got["setting"] != got["findings"] || got["vulnerable"]+got["exposed"]+got["poor_practice"] != got["findings"] || all.Review == 0 {
		t.Errorf("the parts or the chips do not sum to the findings: %v", got)
	}
	var heads []string
	for _, m := range tileHeadPattern.FindAllStringSubmatch(page, -1) {
		heads = append(heads, m[1]+"="+m[2])
	}
	if strings.Join(heads, " ") != "findings=Findings review=Review protected=Protected not-applicable=Not applicable entries=Entry points" {
		t.Errorf("tiles %q", heads)
	}
	// The chips stand before the record line, which keeps its six results.
	chips, records := strings.Index(page, `<p class="meters"`), strings.Index(page, `<p class="record-totals"`)
	if chips < 0 || records < chips || strings.Count(page, `data-figure-outcome=`) != 3 {
		t.Errorf("chips at %d, record line at %d", chips, records)
	}
	// The entry point tile leads to both tables.
	for _, id := range []string{"server-entries", "browser-entries"} {
		if !strings.Contains(page, `href="#`+id+`"`) || strings.Count(page, ` id="`+id+`"`) != 1 {
			t.Errorf("no link to #%s", id)
		}
	}
	if strings.Contains(page, "problems to check") {
		t.Error("the page still counts problems to check")
	}
}

// TestStartHerePanel is the panel of G8: the first two repairs by rank, the
// second here a route linked by its entry's own anchor, then one line with
// the findings of every other item by result; equal local repairs stand by
// entry ID. With only Review the panel leads with the investigation, and
// without anything to repair or investigate there is no panel.
func TestStartHerePanel(t *testing.T) {
	r := tenRoutes("confirmed_data_exposure", "confirmed_vulnerability")
	impactRecord(r, "r03", "routes/r03.js", 7, "", "poor_practice")
	impactRecord(r, "r02", "routes/r02.js", 7, "", "confirmed_vulnerability")
	impactRecord(r, "r01", "routes/r01.js", 7, "", "confirmed_vulnerability")
	r.SharedCode = analysis.SharedCode(r)
	page, _ := renderPrepared(t, r)
	rows := startRowsOf(page)
	if len(rows) != 2 || rows[0].Words != "Repair 1 · 1 Exposed · 10 affected routes · shared() at lib/shared.js:5" ||
		rows[1].Words != "Repair 2 · 2 Vulnerable · 1 affected route · GET /r00" || rows[1].Anchor != reviewAnchor("entry", "r00") {
		t.Fatalf("rows %+v", rows)
	}
	if !strings.Contains(page, `<p class="start-rest">3 more findings · 2 Vulnerable and 1 Poor practice</p>`) {
		t.Error("the rest line")
	}
	// Each row's place is its own row: the rank 2 entry row says Repair 2.
	row := regexp.MustCompile(`<details class="entry" id="` + rows[1].Anchor + `"[^>]*>.*?</summary>`).FindString(page)
	if !strings.Contains(row, `data-repair-rank="2"`) || !strings.Contains(row, `<small class="rank-label">Repair 2 · 2 Vulnerable · 1 affected route</small>`) {
		t.Errorf("the entry row of rank 2: %s", row)
	}
	// The words of the rest line.
	for _, c := range []struct {
		v, e, p int
		want    string
	}{{0, 0, 0, ""}, {1, 0, 0, "1 more finding · 1 Vulnerable"}, {38, 0, 2, "40 more findings · 38 Vulnerable and 2 Poor practice"},
		{1, 2, 3, "6 more findings · 1 Vulnerable, 2 Exposed and 3 Poor practice"}} {
		if got := restWords(c.v, c.e, c.p); got != c.want {
			t.Errorf("restWords(%d, %d, %d) = %q", c.v, c.e, c.p, got)
		}
	}
	review, _ := renderPrepared(t, impactCases()[7].r)
	if rows := startRowsOf(review); len(rows) != 1 || !strings.HasPrefix(rows[0].Words, "Investigate · rank 1 · ") ||
		!strings.Contains(review, "No repair is established. Investigate in this order.") || strings.Contains(review, `class="rank-label"`) {
		t.Errorf("investigation only: %+v", rows)
	}
}

// entryRow is the opening tag and body of an entry row with an ID.
func entryRow(t *testing.T, page, id string) string {
	t.Helper()
	at := strings.Index(page, `data-entry-id="`+id+`"`)
	if at < 0 {
		t.Fatalf("no row of %s", id)
	}
	end := strings.Index(page[at:], `<details class="entry" id=`)
	if end < 0 {
		end = strings.Index(page[at:], "</section>")
	}
	return page[at : at+end]
}

// TestSharedFindingsColumn is G7 and G6: an entry's Shared findings count
// the problems elsewhere where its own result asks for a repair, each once;
// its other results there stay listed apart, outside the count, and keep
// the row in sight. The card splits its callers into Affected and
// Additional entries to verify, each caller in exactly one list.
func TestSharedFindingsColumn(t *testing.T) {
	r := impactCases()[6].r // lib/one.js: r00 Exposed, r01..r10 Protected
	page, p := renderPrepared(t, r)
	exposed := entryRow(t, page, "r00")
	if !strings.Contains(exposed, ` data-elsewhere="1" data-shared="1"`) || !strings.Contains(exposed, `1<small>shared finding</small>`) ||
		!strings.Contains(exposed, "<h4>Shared findings, reached by this entry</h4>") || strings.Contains(exposed, "Other shared results") {
		t.Errorf("r00: %s", exposed)
	}
	protected := entryRow(t, page, "r01")
	if !strings.Contains(protected, ` data-elsewhere="1" data-shared="0"`) || !strings.Contains(protected, `0<small>shared findings</small>`) ||
		strings.Contains(protected, "<h4>Shared findings") || !strings.Contains(protected, "<h4>Other shared results, not counted as findings here</h4>") ||
		!strings.Contains(protected, `<span class="pill s-protected_for_claim">Protected here</span>`) {
		t.Errorf("r01: %s", protected)
	}
	// The card of lib/one.js: one affected route, ten to verify.
	card := p.Homes.RankOf("card", cardAt(t, p.Homes, "lib/one.js").ID)
	at := strings.Index(page, `id="`+affectedAnchor(card.ID)+`"`)
	end := strings.Index(page[at:], "</div></div>")
	roster := page[at : at+end]
	verify := strings.Index(roster, `id="`+reviewAnchor("verify", card.ID)+`"`)
	if at < 0 || verify < 0 || !strings.Contains(roster, ">Affected · 1 route</h5>") || !strings.Contains(roster, ">Additional entries to verify · 10 routes</h5>") {
		t.Fatalf("roster: %s", roster)
	}
	for _, id := range routeIDs(0, 11) {
		line := `<li id="` + callerAnchor(card.ID, id) + `"`
		if strings.Count(roster, line) != 1 || (strings.Index(roster, line) < verify) != (id == "r00") {
			t.Errorf("%s stands %d times, in the wrong list or none", id, strings.Count(roster, line))
		}
	}
}
