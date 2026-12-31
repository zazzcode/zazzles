package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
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
	tileHeadPattern = regexp.MustCompile(`<div class="stat(?: [^"]+)?"><strong data-figure="([a-z-]+)">\d+</strong><span>([^<]+)</span>`)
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
			"poor-practice": 0, "review": 0, "protected": 0, "not-applicable": 0, "entries": 10, "server": 10, "browser": 0, "vulnerable": 2, "exposed": 1, "poor_practice": 0}},
		// A setting of unknown reach and a route poor practice; Poor practice and Review stay apart from confirmed Findings.
		{"unknown reach", impactCases()[4].r, map[string]int{"findings": 0, "entry-specific": 0, "shared": 0, "setting": 0,
			"poor-practice": 2, "review": 1, "protected": 0, "not-applicable": 0, "entries": 3, "server": 3, "browser": 0, "vulnerable": 0, "exposed": 0, "poor_practice": 2}},
		{"one affected", impactCases()[6].r, map[string]int{"findings": 2, "entry-specific": 0, "shared": 2, "setting": 0,
			"poor-practice": 0, "review": 0, "protected": 0, "not-applicable": 0, "entries": 14, "server": 13, "browser": 1, "vulnerable": 1, "exposed": 1, "poor_practice": 0}},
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
	// index, Findings is Vulnerable + Exposed, Poor practice is its own tile,
	// and the parts sum to Findings.
	page, p := renderPrepared(t, sixOutcomeReport())
	tot := p.Homes.Totals
	all := tot.Settings.Plus(tot.Shared).Plus(tot.Entries)
	confirmed := func(c analysis.OutcomeCounts) int { return c.Vulnerable + c.Exposed }
	want := map[string]int{"findings": confirmed(all), "entry-specific": confirmed(tot.Entries), "shared": confirmed(tot.Shared), "setting": confirmed(tot.Settings),
		"poor-practice": all.PoorPractice, "review": all.Review, "protected": all.Protected, "not-applicable": all.NotApplicable,
		"vulnerable": all.Vulnerable, "exposed": all.Exposed, "poor_practice": all.PoorPractice}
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
	if got["entry-specific"]+got["shared"]+got["setting"] != got["findings"] || got["vulnerable"]+got["exposed"] != got["findings"] || all.Review == 0 {
		t.Errorf("the parts or the chips do not sum to the findings: %v", got)
	}
	var heads []string
	for _, m := range tileHeadPattern.FindAllStringSubmatch(page, -1) {
		heads = append(heads, m[1]+"="+m[2])
	}
	if strings.Join(heads, " ") != "findings=Findings poor-practice=Poor practice review=Review protected=Protected not-applicable=Not applicable entries=Entry points" {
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
	// A row whose only link is another shared result is no blank row: it
	// does not say that nothing was reported for the entry.
	if strings.Contains(protected, "No established findings reported") {
		t.Errorf("r01 holds a shared result and the sentence of an empty row: %s", protected)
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

var (
	routeViewPattern  = regexp.MustCompile(`<a class="route-view" href="#([^"]+)" data-route-filter="(\d+)" data-filter-table="([a-z-]+)" data-filter-place="[^"]*" data-filter-detail="([^"]*)" data-filter-return="([^"]+)">View ([^<]+)&nbsp;↓</a>`)
	affectedByPattern = regexp.MustCompile(`data-entry-id="([^"]+)"[^>]* data-affected-by="([\d ]+)"`)
)

// TestRouteFilterMarkup is the route filter without its script (T11, T12):
// "View N routes" on each card whose impact is known leads to the card's
// Affected list, a stable anchor that holds every affected entry, and
// browser entries are counted apart. Each entry row names the ranks of the
// cards that affect it and nothing else of the roster, which is printed once
// on the card; the two filter bars wait hidden above their tables.
func TestRouteFilterMarkup(t *testing.T) {
	page, p := renderPrepared(t, impactCases()[6].r) // two cards: lib/two.js (r11, b1), lib/one.js (r00; r01..r10 to verify)
	h := p.Homes
	views := routeViewPattern.FindAllStringSubmatch(page, -1)
	var got []string
	for _, v := range views {
		got = append(got, v[2]+" "+v[3]+" "+v[6]+" · "+html.UnescapeString(v[4]))
		rank, _ := strconv.Atoi(v[2])
		it := &h.Repair[rank-1]
		if v[1] != affectedAnchor(it.ID) || v[5] != cardAnchor(it.ID) || strings.Count(page, ` id="`+v[1]+`"`) != 1 {
			t.Errorf("view %s leads to #%s, returns to #%s", v[0], v[1], v[5])
		}
	}
	if want := "1 source-rows 1 route · SQL Injection · Vulnerable; 1 client-source-rows 1 browser entry · SQL Injection · Vulnerable; 2 source-rows 1 route · SQL Injection · Exposed"; strings.Join(got, "; ") != want {
		t.Errorf("views %q", got)
	}
	affected := map[string]string{}
	for _, m := range affectedByPattern.FindAllStringSubmatch(page, -1) {
		affected[m[1]] = m[2]
	}
	if len(affected) != 3 || affected["r11"] != "1" || affected["b1"] != "1" || affected["r00"] != "2" {
		t.Errorf("data-affected-by %v", affected)
	}
	for _, table := range []string{"source-rows", "client-source-rows"} {
		bar := regexp.MustCompile(`<div class="route-filter" id="route-filter-` + table + `" data-filter-for="` + table + `" data-filter-unit="[a-z ]+" data-filter-heading="[a-z-]+" role="status" tabindex="-1" hidden>`).FindStringIndex(page)
		head := strings.Index(page, `<div class="grid-head" data-sort-for="`+table+`"`)
		if bar == nil || head < bar[1] || head-bar[1] > 600 {
			t.Errorf("no hidden bar right above %s", table)
		}
	}
	// The bar and the head of its table stay in view together above the
	// rows, inside the table's own block (review pass 1 of P2).
	for _, table := range []string{"source-rows", "client-source-rows"} {
		if !regexp.MustCompile(`<div class="entry-table"><div class="table-top"><div class="route-filter" id="route-filter-` + table + `"[^>]*>.*</div>\n<div class="grid-head" data-sort-for="` + table + `"[^\n]*</div></div>\n<section id="` + table + `"`).MatchString(page) {
			t.Errorf("the bar and the head of %s are not one block above its rows", table)
		}
	}
	for _, rule := range []string{".table-top{position:sticky;top:0;", "@media(max-width:1100px){.table-top{display:contents}.route-filter{position:sticky;top:0;z-index:1;", "@media print{.table-top,.route-filter{position:static}"} {
		if !strings.Contains(page, rule) {
			t.Errorf("no style rule %s", rule)
		}
	}
	// The script opens the rows that a link's target holds itself: a card's
	// anchor stands on the element around its row.
	if !regexp.MustCompile(`<div class="place" id="` + cardAnchor(h.Cards[0].ID) + `"[^>]*><details class="entry card">`).MatchString(page) {
		t.Error("a card's anchor does not hold its row directly")
	}
	// No view without a known impact: the Review card of "review only".
	if review, _ := renderPrepared(t, impactCases()[7].r); strings.Contains(review, `class="route-view"`) || strings.Contains(review, " data-affected-by=") {
		t.Error("a card without impact has a route view")
	}
	// T12: a card of 2,000 callers prints each caller once, on the card;
	// each entry row adds one short rank and no copy of the roster.
	r := impactReport(2000)
	for k := range 2000 {
		impactRecord(r, fmt.Sprintf("r%02d", k), "lib/log.js", 3, "", "confirmed_data_exposure")
	}
	r.SharedCode = analysis.SharedCode(r)
	big, bp := renderPrepared(t, r)
	card := bp.Homes.Cards[0].ID
	if n := strings.Count(big, ` data-affected-by="1"`); n != 2000 || strings.Count(big, "data-affected-by") != 2000 {
		t.Errorf("%d rows name the card", n)
	}
	for _, id := range []string{"r00", "r777", "r1999"} {
		if strings.Count(big, `<li id="`+callerAnchor(card, id)+`"`) != 1 || strings.Count(big, `<span class="signature">GET /`+id+`</span>`) != 1 {
			t.Errorf("%s is not printed once on the card and once as its row", id)
		}
	}
	if !strings.Contains(big, `>View 2000 routes&nbsp;↓</a>`) || !strings.Contains(big, `data-filter-unit="routes"`) {
		t.Error("the view of 2,000 routes")
	}
}

// routeBar is a filter bar of the small document above the table "rows":
// three rows are affected by the card of rank 3, the rest is not, and a
// record of the Review row is a link target.
const routeBar = `
const barPart = (cls) => new El('span', { class: cls });
const back = new El('a', { class: 'route-filter-return', 'data-review-link': '' });
const clear = new El('button', { class: 'route-filter-clear' });
const empty = new El('p', { class: 'route-filter-empty', hidden: '' });
const bar = new El('div', { class: 'route-filter', id: 'route-filter-rows', 'data-filter-unit': 'routes', 'data-filter-heading': 'heading', hidden: '' },
  [barPart('route-filter-place'), barPart('route-filter-detail'), barPart('route-filter-count'), back, clear, empty]);
const heading = new El('h2', { id: 'heading' });
let focused = '';
heading.focus = () => { focused = 'heading'; };
bar.focus = () => { focused = 'bar'; };
const view = new El('a', { 'data-route-filter': '3', 'data-filter-table': 'rows', 'data-filter-place': 'log()', 'data-filter-detail': 'Sensitive Data Logging · Exposed', 'data-filter-return': 'review-card' });
body.append(heading); body.append(bar); body.append(view);
`

const routeTable = `
for (const id of ['exposed', 'safe', 'gone']) byId(body, id).setAttribute('data-affected-by', '1 3');
byId(body, 'review').append(new El('article', { class: 'finding', id: 'review-x' }));
let prevented = 0;
const click = (target) => { for (const f of listeners.click) f({ target, preventDefault: () => { prevented++; } }); };
const routeState = (label) => out.push(label + ' | ' + shown() + ' | ' + (bar.hidden ? 'bar hidden' : bar.querySelector('.route-filter-count').textContent
  + ' · ' + bar.querySelector('.route-filter-place').textContent + ' · ' + bar.querySelector('.route-filter-detail').textContent + ' · back ' + back.href
  + (empty.hidden ? '' : ' · No entry matches')) + ' | focus ' + focused);
`

// TestRouteFilterScript is the script half of the route filter (T11):
// "View N routes" filters the table to the affected rows and focuses its
// bar, which names the card and counts the rows shown, the rows linked and
// all rows; the protected filter narrows inside the set in either order; a
// sort keeps it; a link to a row outside the set clears it; Clear filter
// shows every row again and moves focus to the table's heading. The other
// table and the filter's own link target stay as they are.
func TestRouteFilterScript(t *testing.T) {
	got := runReportScript(t, sortTable+routeBar+routeTable+sortSource+`
routeState('start');
click(view); routeState('view');
toggle(hide, true); routeState('hide protected');
sortBy('vulnerable'); routeState('sorted');
toggle(hide, false); toggle(hide, true); routeState('again');
window.location.hash = '#review-x'; for (const f of listeners.hashchange) f(); routeState('link outside');
click(view); toggle(show, false); for (const id of ['exposed']) byId(body, id).setAttribute('data-affected-by', '9'); toggle(hide, true); routeState('narrowed');
for (const f of clear.listeners.click) f(); routeState('cleared');
out.push('prevented ' + prevented);
`)
	want := []string{
		"start | both exposed vulnerable poor review safe | bar hidden | focus ",
		// gone is affected too and hidden: Not applicable is off by default.
		"view | exposed safe | 2 of 7 routes · 3 linked · log() · Sensitive Data Logging · Exposed · back #review-card | focus bar",
		"hide protected | exposed | 1 of 7 routes · 3 linked · log() · Sensitive Data Logging · Exposed · back #review-card | focus bar",
		"sorted | exposed | 1 of 7 routes · 3 linked · log() · Sensitive Data Logging · Exposed · back #review-card | focus bar",
		"again | exposed | 1 of 7 routes · 3 linked · log() · Sensitive Data Logging · Exposed · back #review-card | focus bar",
		"link outside | both vulnerable exposed poor review | bar hidden | focus bar",
		"narrowed |  | 0 of 7 routes · 2 linked · log() · Sensitive Data Logging · Exposed · back #review-card · No entry matches | focus bar",
		"cleared | both vulnerable exposed poor review | bar hidden | focus heading",
		"prevented 2",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("route filter:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// mixedReport is contract section 4's mixed example at a shared function:
// r00 Exposed and Poor practice, r01 Vulnerable, one problem; r02 reaches
// nothing.
func mixedReport() *analysis.AnalysisReport {
	r := impactReport(3)
	impactRecord(r, "r00", "lib/send.js", 5, "fn-shared", "confirmed_data_exposure")
	impactRecord(r, "r00", "lib/send.js", 5, "fn-shared", "poor_practice")
	impactRecord(r, "r01", "lib/send.js", 5, "fn-shared", "confirmed_vulnerability")
	r.SharedCode = analysis.SharedCode(r)
	return r
}

// TestMixedIndicator is the rest of 350.29 and T14: a mixed problem counts
// once, as Vulnerable, and shows "also Exposed" beside that count and on
// its head, with data-also on its row, and no number. Without Also the page
// is the same but for those words and that attribute, so every count, sum
// and tile stays as P1 made it, and SARIF does not change at all: one
// result, an error.
func TestMixedIndicator(t *testing.T) {
	page, p := renderPrepared(t, mixedReport())
	card := regexp.MustCompile(`<div class="place" id="[^"]+" data-filter-row data-card-id="[^"]+" data-label="[^"]*" data-also="exposed" data-vulnerable="1" data-exposed="0" data-poor-practice="0" `).FindString(page)
	if card == "" || strings.Count(page, ` data-also="`) != 1 {
		t.Errorf("the card lacks data-also, or another row has it: %d", strings.Count(page, ` data-also="`))
	}
	for _, want := range []string{`<span class="count">1 <small>Vulnerable</small><span class="also">also Exposed</span></span><span class="count">0 <small>Exposed</small></span>`,
		`<span class="pill s-confirmed_vulnerability">Confirmed vulnerability</span> <span class="also">also Exposed</span> SQL Injection · affects 2 routes`} {
		if strings.Count(page, want) != 1 {
			t.Errorf("the page has %q %d times", want, strings.Count(page, want))
		}
	}
	sarif := func() string {
		b, err := json.Marshal(SARIFPrepared(p))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	before := sarif()
	if n := strings.Count(before, `"level":"error"`); n != 1 || strings.Count(before, `"kind":"fail"`) != 1 || strings.Count(before, `"level":`) != 2 {
		t.Errorf("SARIF has %d errors", n)
	}
	for i := range p.Homes.Problems {
		p.Homes.Problems[i].Also = nil
	}
	var plain bytes.Buffer
	if err := HTMLPrepared(&plain, p, nil); err != nil {
		t.Fatal(err)
	}
	stripped := strings.NewReplacer(`<span class="also">also Exposed</span>`, "", ` <span class="also">also Exposed</span>`, "", `data-also="exposed" `, "").Replace(page)
	if stripped != plain.String() || sarif() != before {
		t.Error("the indicator changes more than its words and its attribute")
	}
}

// TestMixedSort: under the Exposed sort a row whose mixed problem shows
// Exposed comes before the other rows of its Exposed count, in either
// direction; other columns ignore it.
func TestMixedSort(t *testing.T) {
	got := runReportScript(t, sortTable+`byId(body, 'poor').setAttribute('data-also', 'exposed');`+sortSource+`
for (const k of ['exposed', 'exposed', 'vulnerable']) out.push(sortBy(k));
`)
	want := []string{
		"exposed ↓ | Sorted by Exposed (highest first). Among equal rows, a row marked also Exposed comes first; the others keep the order of the report. | both exposed poor vulnerable review safe gone",
		"exposed ↑ | Sorted by Exposed (lowest first). Among equal rows, a row marked also Exposed comes last; the others keep the order of the report. | vulnerable review safe gone poor both exposed",
		"vulnerable ↓ | Sorted by Vulnerable (highest first). Equal rows keep the order of the report. | both vulnerable exposed poor review safe gone",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("sorts:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// previousPattern is the Previous report link of a page.
var previousPattern = regexp.MustCompile(`<a class="previous-report" target="_blank" rel="noopener" href="([^"]*)"(?: title="([^"]*)")?>Previous report ↗<span class="vh"> \(opens in a new tab\)</span></a>`)

// renderWith renders a report with renderer options.
func renderWith(t *testing.T, r *analysis.AnalysisReport, opts HTMLOptions) string {
	t.Helper()
	p, err := PrepareSaved(r)
	if err != nil {
		t.Fatal(err)
	}
	var page bytes.Buffer
	if err := HTMLPreparedWith(&page, p, nil, opts); err != nil {
		t.Fatal(err)
	}
	return page.String()
}

// TestPreviousReportLink is 350.29's previous report, a renderer input: a
// page shows "Previous report ↗" in a new tab only for a safe link, a
// relative sibling .html file or a host-less project-scoped route, and
// never to itself. Anything else is dropped, not repaired. With A, B and C
// of one project, B opens A, C opens B, and A has no link; two runs of one
// day keep distinct names, and a sibling name survives a moved folder.
func TestPreviousReportLink(t *testing.T) {
	r := mixedReport()
	link := func(opts HTMLOptions) string {
		m := previousPattern.FindAllStringSubmatch(renderWith(t, r, opts), -1)
		if len(m) > 1 {
			t.Fatalf("%d links", len(m))
		}
		if len(m) == 0 {
			return ""
		}
		return html.UnescapeString(m[0][1] + " | " + m[0][2])
	}
	title := "Juice Shop · 3 December 2026 · run 9d49263c"
	for _, c := range []struct{ href, self, want string }{
		{"juice-shop-20261203-9d49263ca79a.html", "juice-shop-20261203-b0c1d2e3f4a5.html", "juice-shop-20261203-9d49263ca79a.html | " + title},
		{"/projects/juice-shop/runs/9d49263ca79a/report", "", "/projects/juice-shop/runs/9d49263ca79a/report | " + title},
		{"same.html", "same.html", ""},
		{"same.html", "reports/same.html", ""},
		{"/projects/p/runs/a/report", "/projects/p/runs/a/report", ""},
		{"https://reports.example.com/a.html", "", ""},
		{"//reports.example.com/a.html", "", ""},
		{"javascript:alert(1)//.html", "", ""},
		{"../other-project/a.html", "", ""},
		{"reports/a.html", "", ""},
		{"a.html?x=1", "", ""},
		{"a.html#top", "", ""},
		{"a.htm", "", ""},
		{".html", "", ""},
		{"a b.html", "", ""},
		{`a".html`, "", ""},
		{`a\b.html`, "", ""},
		{"/projects/../admin/report", "", ""},
		{"/projects//runs/a", "", ""},
		{"/other/runs/a/report", "", ""},
		{"/projects/p/runs/a/report?token=x", "", ""},
		{"", "", ""},
	} {
		if got := link(HTMLOptions{Previous: &PreviousReport{Href: c.href, Title: title}, Self: c.self}); got != c.want {
			t.Errorf("%q from %q: %q, want %q", c.href, c.self, got, c.want)
		}
	}
	// A, B and C of one project, two of them on one day.
	history := []string{"app-20261203-aaaaaaaa.html", "app-20261203-bbbbbbbb.html", "app-20261204-cccccccc.html"}
	for i, self := range history {
		opts := HTMLOptions{Self: self}
		want := ""
		if i > 0 {
			opts.Previous = &PreviousReport{Href: history[i-1]}
			want = history[i-1] + " | "
		}
		if got := link(opts); got != want {
			t.Errorf("%s opens %q, want %q", self, got, want)
		}
	}
	if page := renderWith(t, r, HTMLOptions{Previous: &PreviousReport{Href: history[0], Title: strings.Repeat("t", 5000)}}); len(previousPattern.FindStringSubmatch(page)[2]) > reviewLabelLimit+4 {
		t.Error("an unbounded title")
	}
}

// TestReportWithoutHistory: a page rendered without history, by every
// entry point that takes no options, has no Previous report link and no
// word of it, and is the page of empty options byte for byte.
func TestReportWithoutHistory(t *testing.T) {
	page, _ := renderPrepared(t, mixedReport())
	if strings.Contains(page, "Previous report") || strings.Contains(page, "previous-report") {
		t.Error("a page without history names a previous report")
	}
	if page != renderWith(t, mixedReport(), HTMLOptions{}) || page != renderWith(t, mixedReport(), HTMLOptions{Previous: &PreviousReport{}}) {
		t.Error("empty options change the page")
	}
	var plain bytes.Buffer
	if err := HTML(&plain, mixedReport()); err != nil || strings.Contains(plain.String(), "Previous report") {
		t.Errorf("HTML: %v", err)
	}
}

// TestRouteFilterWords (review pass 1 of P2): the bar of the route filter
// names each problem type of the card's top priority with its own result,
// so a card with a Vulnerable and an Exposed problem does not call both
// Vulnerable; and the word for the rows, routes or entries, comes from one
// place for "View N routes" and for the bar's count, by the kind of entry.
func TestRouteFilterWords(t *testing.T) {
	r := impactReport(3)
	// An http entry that the report holds without its HTTP part.
	r.Entries[2].HTTP = nil
	for _, id := range routeIDs(0, 3) {
		impactRecord(r, id, "lib/send.js", 5, "fn-shared", "confirmed_vulnerability")
	}
	for _, id := range routeIDs(0, 2) {
		impactRecord(r, id, "lib/send.js", 7, "fn-shared", "confirmed_data_exposure")
		r.Findings[len(r.Findings)-1].TypeIDs = []string{"sensitive-data-logging"}
	}
	impactRecord(r, "r02", "lib/send.js", 9, "fn-shared", "poor_practice")
	r.SharedCode = analysis.SharedCode(r)
	page, _ := renderPrepared(t, r)
	views := routeViewPattern.FindAllStringSubmatch(page, -1)
	if len(views) != 1 {
		t.Fatalf("views %q", views)
	}
	if got, want := views[0][6]+" · "+html.UnescapeString(views[0][4]), "3 routes · SQL Injection · Vulnerable; "+typeLabel("sensitive-data-logging")+" · Exposed"; got != want {
		t.Errorf("view %q, want %q", got, want)
	}
	if !strings.Contains(page, `id="route-filter-source-rows" data-filter-for="source-rows" data-filter-unit="routes"`) {
		t.Error("the bar counts entries where the view counts routes")
	}
	// A function entry among the rows: both say entries.
	r.Entries[2].Kind = analysis.FunctionEntryKind
	r.SharedCode = analysis.SharedCode(r)
	page, _ = renderPrepared(t, r)
	if v := routeViewPattern.FindStringSubmatch(page); v == nil || v[6] != "3 entries" || !strings.Contains(page, `data-filter-for="source-rows" data-filter-unit="entries"`) {
		t.Errorf("view %q with a function entry", v)
	}
}

// revealRows are a card, whose anchor is on the element around its row, and
// a settings group of two rows in the small document, with a Start here
// link to each; a summary that takes focus says so.
const revealRows = `
const summary = (name) => { const s = new El('summary'); s.focus = () => { focused = name; }; return s; };
const inner = new El('details', { class: 'evidence' }, [summary('evidence')]);
const cardRow = new El('details', { class: 'entry card' }, [summary('card'), inner]);
body.append(new El('div', { class: 'place', id: 'review-card', 'data-filter-row': '' }, [cardRow]));
const settings = ['one', 'two'].map((n) => new El('details', { class: 'entry setting', id: 'review-setting-' + n, 'data-filter-row': '' }, [summary('setting ' + n)]));
body.append(new El('div', { class: 'settings-group', id: 'review-group' }, [new El('p', { class: 'repair-line' }), ...settings]));
bar.offsetHeight = 40;
const follow = (link, hash) => { link.hash = hash; click(link); };
const start = new El('a', { 'data-review-link': '' });
const revealState = (label) => out.push(label + ' | focus ' + focused + ' | card ' + cardRow.open + ' evidence ' + inner.open + ' | settings ' + settings.map((x) => x.open).join(' ')
  + ' | bar ' + (bar.hidden ? 'hidden' : 'shown') + ' | padding ' + (document.documentElement.style.scrollPaddingTop || 'none'));
`

// TestRevealOpensRows (review pass 1 of P2, walkthrough step 3 of the
// repair impact): "Return to shared code" opens the card and moves focus to
// its row, and the route filter stays; a Start here link does the same for
// a card and for a settings group, whose rows open with focus on the first
// one shown. Only the rows open, not the disclosures inside them. While the
// filter is on, the page keeps the height of its bar clear above a focused
// row, and gives it back when the filter is cleared.
func TestRevealOpensRows(t *testing.T) {
	got := runReportScript(t, sortTable+routeBar+routeTable+revealRows+sortSource+`
revealState('start');
click(view); revealState('view');
follow(back, back.href); revealState('return');
follow(start, '#review-group'); revealState('start here settings');
cardRow.open = false;
follow(start, '#review-card'); revealState('start here card');
settings[0].open = false; settings[0].hidden = true;
follow(start, '#review-group'); revealState('first row hidden');
for (const f of clear.listeners.click) f(); revealState('cleared');
`)
	want := []string{
		"start | focus  | card false evidence false | settings false false | bar hidden | padding none",
		"view | focus bar | card false evidence false | settings false false | bar shown | padding 48px",
		"return | focus card | card true evidence false | settings false false | bar shown | padding 48px",
		"start here settings | focus setting one | card true evidence false | settings true true | bar shown | padding 48px",
		"start here card | focus card | card true evidence false | settings true true | bar shown | padding 48px",
		"first row hidden | focus setting two | card true evidence false | settings false true | bar shown | padding 48px",
		"cleared | focus heading | card true evidence false | settings false true | bar hidden | padding none",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("reveal:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
