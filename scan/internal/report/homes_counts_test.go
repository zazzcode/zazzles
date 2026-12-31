package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestHomeTotalsAddUpPage: the repair columns of each part
// sum to its findings figure, and the figures to the findings; the entry with four
// application settings and three shared problems shows 7 elsewhere; the
// parts have one
// header pattern.
func TestHomeTotalsAddUpPage(t *testing.T) {
	r := homePageReport()
	page := renderSharedHTML(t, r)
	figures := map[string]int{}
	for _, m := range figurePattern.FindAllStringSubmatch(page, -1) {
		figures[m[1]], _ = strconv.Atoi(m[2])
	}
	settings := page[strings.Index(page, `id="settings"`):strings.Index(page, `<section class="part shared-code"`)]
	shared := page[strings.Index(page, `<section class="part shared-code"`):strings.Index(page, `<h2 id="server-entries">`)]
	entries := page[strings.Index(page, `<h2 id="server-entries">`):]
	got := map[string]int{
		"setting":        partCounts(t, settings, regexp.MustCompile(`<details class="entry setting"[^>]*>`)),
		"shared":         partCounts(t, shared, regexp.MustCompile(`<div class="place"[^>]*>`)),
		"entry-specific": partCounts(t, entries, regexp.MustCompile(`<details class="entry" id="review-entry-[^>]*>`)),
	}
	if figures["findings"] != figures["setting"]+figures["shared"]+figures["entry-specific"] || figures["setting"] != 0 || figures["shared"] != 2 || figures["entry-specific"] != 0 || figures["poor-practice"] != 4 {
		t.Fatalf("figures: %v", figures)
	}
	if got["setting"]+got["shared"]+got["entry-specific"] != figures["findings"]+figures["poor-practice"] {
		t.Errorf("part repair columns %v do not match findings (%d) + poor-practice (%d)", got, figures["findings"], figures["poor-practice"])
	}
	// r00 reaches two problems of notify(), the query and four settings.
	if !strings.Contains(page, `data-entry-id="r00" data-filter-row data-elsewhere="7"`) {
		t.Fatalf("r00 does not show its 4 settings and 3 shared problems elsewhere")
	}
	for _, head := range regexp.MustCompile(`<div class="grid-head"[^>]*>(.*?)</div>`).FindAllStringSubmatch(page, -1) {
		cells := regexp.MustCompile(`^<span>|</span><span>|</span><button|</button><span|</button><button|</span><span class=`).FindAllString(head[1], -1)
		if len(cells) < 6 {
			t.Errorf("header with %d cells: %s", len(cells), head[1])
		}
	}
	if strings.Count(page, `<div class="grid-head"`) != 4 || strings.Count(page, `aria-label="Sort by shared findings" disabled>Shared findings<`) != 2 || strings.Count(page, ">Entries behind it<") != 2 {
		t.Fatal("the four tables do not share one header pattern")
	}
}

// TestExposureOnPage: the page shows a confirmed data exposure as a repair
// with its own status, orders it with the vulnerabilities, and never counts
// it as Review.
func TestExposureOnPage(t *testing.T) {
	r := homePageReport()
	for i := range r.Findings {
		f, u := &r.Findings[i], r.Uses[i]
		// The query, one caller Protected, and one setting.
		if u.Sink.Span.File == "lib/q.js" && f.Status == "confirmed_vulnerability" || u.Configuration != nil && u.Configuration.Check == "debug_enabled" {
			f.Status = "confirmed_data_exposure"
		}
	}
	r.SharedCode = analysis.SharedCode(r)
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	// The query leaves Vulnerable and the setting leaves Poor practice; every
	// other total stays.
	was, _ := analysis.BuildHomes(homePageReport())
	want := was.Totals
	want.Shared.Vulnerable, want.Shared.Exposed = want.Shared.Vulnerable-1, want.Shared.Exposed+1
	want.Settings.PoorPractice, want.Settings.Exposed = want.Settings.PoorPractice-1, want.Settings.Exposed+1
	if h.Totals != want {
		t.Errorf("the totals %+v, want %+v", h.Totals, want)
	}
	page := renderSharedHTML(t, r)
	card := page[strings.Index(page, `id="`+cardAnchor(cardAt(t, h, "lib/q.js").ID)+`"`):]
	card = card[:strings.Index(card, ">")]
	if want := `data-vulnerable="0" data-exposed="1" data-poor-practice="0" data-review="0"`; !strings.Contains(card, want) {
		t.Errorf("the card lacks %s: %s", want, card)
	}
	if worst := cardAt(t, h, "lib/q.js").Worst; worst != analysis.OutcomeExposed {
		t.Errorf("the worst result of the card is %s", worst.Words())
	}
	// Nothing reads the place of a card in repair order from its row: the
	// rows stand in that order, and a column sorts by its own number.
	if strings.Contains(card, "data-worst") {
		t.Errorf("the card row holds data-worst: %s", card)
	}
	for _, want := range []string{"Exposed: 1 record", "status-confirmed_data_exposure", "Confirmed data exposure · 1 route"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	// A route's records sort by the priority of the outcome whose place they
	// take: Vulnerable and Exposed share the first.
	for status, want := range map[string]analysis.Outcome{"confirmed_vulnerability": analysis.OutcomeConfirmed,
		"confirmed_data_exposure": analysis.OutcomeExposed, "poor_practice": analysis.OutcomePoorPractice, "needs_review": analysis.OutcomeReview,
		"needs_evidence": analysis.OutcomeReview, "supported_potential": analysis.OutcomeReview, "not_applicable": analysis.OutcomeReview,
		"protected_for_claim": analysis.OutcomeProtected, "a_new_status": analysis.OutcomeReview} {
		_, kind, _ := scanmeaning.FinalStatus(status)
		if got := itemOutcome(analysis.Finding{Status: status, RecordType: kind}); got != want {
			t.Errorf("%s takes the place of %s, not %s", status, got.Words(), want.Words())
		}
	}
	if analysis.OutcomeConfirmed.Priority() != analysis.OutcomeExposed.Priority() {
		t.Error("Vulnerable and Exposed records of a route do not share a place")
	}
	var pills []string
	records := make([]int, 0, 8)
	every := &analysis.AnalysisReport{}
	for i, status := range scanmeaning.FinalStatuses() {
		_, kind, _ := scanmeaning.FinalStatus(status)
		every.Findings, records = append(every.Findings, analysis.Finding{Status: status, RecordType: kind}), append(records, i)
	}
	for _, p := range settingPills(every, records) {
		pills = append(pills, p.Status+" "+p.Label)
	}
	if want := []string{"confirmed_vulnerability Vulnerable: 1 record", "confirmed_data_exposure Exposed: 1 record", "poor_practice Poor practice: 1 record",
		"review Review: 3 records", "protected_for_claim Protected: 1 record", "not_applicable Not applicable: 1 record"}; !slices.Equal(pills, want) {
		t.Errorf("the pills of a setting are %q", pills)
	}
}

// TestExposureCardCallers checks the callers of a card and the
// SARIF result of a group. A caller stands by its worst result over every
// problem of the card, whatever the order of the problems. A caller with a
// vulnerability and one with an exposure tie, so the label decides. Where one
// record must stand for a group, it is the vulnerability, whatever its ID.
func TestExposureCardCallers(t *testing.T) {
	backLabel := regexp.MustCompile(`aria-label="Back to the entry GET /(r\d\d)"`)
	for _, exposedFirst := range []bool{false, true} {
		early, late := "confirmed_vulnerability", "confirmed_data_exposure"
		if exposedFirst {
			early, late = late, early
		}
		r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, PresentationVersion: 7,
			Functions: []analysis.EnclosingFunction{{ID: "fn-send", Name: "send"}}}
		add := func(entry string, line int, status string) {
			n := len(r.Uses)
			u := analysis.CandidateUse{ID: fmt.Sprintf("use-%03d", n), EntryID: entry, InvocationContextID: "ctx-" + entry, Kind: "sql_query_candidate", FunctionID: "fn-send",
				Sink: analysis.Evidence{Kind: "operation", Text: "send()", SHA256: homeTestDigest,
					Span: analysis.Span{File: "lib/send.js", StartLine: line, EndLine: line, StartByte: 10 * line, EndByte: 10*line + 5}}}
			_, kind, _ := scanmeaning.FinalStatus(status)
			r.Uses = append(r.Uses, u)
			r.Findings = append(r.Findings, analysis.Finding{ID: "finding-" + u.ID, UseID: u.ID, EntryID: entry, Status: status, RecordType: kind,
				TypeIDs: []string{"sql-injection"}, Title: "Record " + u.ID, AssessmentState: "completed"})
		}
		for n := range 5 {
			id := fmt.Sprintf("r%02d", n)
			r.Entries = append(r.Entries, testHTTPEntry(analysis.Route{ID: id, Method: "GET", PathPattern: "/" + id,
				Registration: analysis.Span{File: "routes/" + id + ".js", StartLine: 1}}))
		}
		add("r00", 5, early)
		add("r01", 5, late)
		add("r02", 5, "poor_practice")
		// The worst result of r03 stands at the first line and that of r04 at
		// the last, so neither the first nor the last problem alone decides.
		add("r03", 5, "confirmed_vulnerability")
		add("r03", 9, "protected_for_claim")
		add("r04", 5, "protected_for_claim")
		add("r04", 9, "confirmed_data_exposure")
		r.SharedCode = analysis.SharedCode(r)
		var callers []string
		for _, m := range backLabel.FindAllStringSubmatch(renderSharedHTML(t, r), -1) {
			callers = append(callers, m[1])
		}
		if want := []string{"r00", "r01", "r03", "r04", "r02"}; !slices.Equal(callers, want) {
			t.Errorf("%s at r00: the callers of the card stand as %q, not %q", early, callers, want)
		}

		group := &analysis.AnalysisReport{Findings: []analysis.Finding{
			{ID: "finding-a", Status: early, RecordType: "finding"}, {ID: "finding-b", Status: late, RecordType: "finding"},
			{ID: "finding-0", Status: "poor_practice", RecordType: "finding"}}}
		w := &sarifWriter{r: group}
		for _, records := range [][]int{{0, 1, 2}, {2, 1, 0}} {
			if got := group.Findings[w.representative(records)].Status; got != "confirmed_vulnerability" {
				t.Errorf("%s has the lower ID: %s stands for the group %v", early, got, records)
			}
		}
		same := &sarifWriter{r: &analysis.AnalysisReport{Findings: []analysis.Finding{
			{ID: "finding-b", Status: late, RecordType: "finding"}, {ID: "finding-a", Status: late, RecordType: "finding"}}}}
		if got := same.representative([]int{0, 1}); got != 1 {
			t.Errorf("two records of %s: the higher finding ID stands for the group", late)
		}
	}
}

// TestHTMLSixColumns checks the page: the settings, the shared cards,
// the server and the browser entries name the same six outcomes in one order
// in the header, in the cells of a row and in its data attributes, and the
// grid has a track for every cell. Each value carries its own label.
func TestHTMLSixColumns(t *testing.T) {
	r := homePageReport()
	r.Findings[0].Status = "confirmed_data_exposure"
	r.SharedCode = analysis.SharedCode(r)
	page := renderSharedHTML(t, r)
	var words []string
	for _, o := range scanmeaning.Outcomes() {
		words = append(words, o.Column())
	}
	grid := regexp.MustCompile(`--grid:([^}]*)}`).FindStringSubmatch(page)[1]
	tracks := len(strings.Fields(regexp.MustCompile(`\([^)]*\)`).ReplaceAllString(grid, "")))
	if want := 3 + len(words) + 2; tracks != want {
		t.Errorf("the grid has %d tracks, want %d: %s", tracks, want, grid)
	}
	tag := regexp.MustCompile(`<[^>]*>`)
	heads := regexp.MustCompile(`(?s)<div class="grid-head"[^>]*>(.*?)</div>`).FindAllStringSubmatch(page, -1)
	if len(heads) != 4 {
		t.Fatalf("%d table headers", len(heads))
	}
	for _, head := range heads {
		text := strings.Join(strings.Fields(strings.ReplaceAll(tag.ReplaceAllString(head[1], " "), "↕", " ")), " ")
		if !strings.Contains(text, strings.Join(words, " ")) {
			t.Errorf("a header reads %q", text)
		}
		// The settings stand in groups and have no sort.
		if n := strings.Count(head[1], "data-sort="); n != 0 && n != 1+len(words)+1 {
			t.Errorf("a header has %d sort buttons", n)
		}
	}
	rows := regexp.MustCompile(`(?s)<[^>]* data-filter-row [^>]*>.*?</summary>`).FindAllString(page, -1)
	kinds := map[string]int{}
	data := regexp.MustCompile(` data-vulnerable="(\d+)" data-exposed="(\d+)" data-poor-practice="(\d+)" data-review="(\d+)" data-protected="(\d+)" data-not-applicable="(\d+)"`)
	cell := regexp.MustCompile(`<span class="count">(\d+) <small>([^<]+)</small></span>`)
	for _, row := range rows {
		values, cells := data.FindStringSubmatch(row), cell.FindAllStringSubmatch(row, -1)
		if values == nil || len(cells) != len(words) {
			t.Fatalf("a row has %d count cells: %.600s", len(cells), row)
		}
		for i, c := range cells {
			if c[1] != values[i+1] || c[2] != words[i] {
				t.Errorf("cell %d reads %q %q, want %q %q", i, c[1], c[2], values[i+1], words[i])
			}
		}
		switch {
		case strings.Contains(row, "entry setting"):
			kinds["setting"]++
		case strings.Contains(row, "data-card-id"):
			kinds["card"]++
		case strings.Contains(row, `<span class="source">Browser `):
			kinds["browser"]++
		default:
			kinds["server"]++
		}
	}
	if len(kinds) != 4 {
		t.Errorf("rows by kind: %v", kinds)
	}
}

// TestTextSixColumns checks that each count display of the text output names
// the three repair outcomes apart, zeros included, and no line keeps the one
// count.
func TestTextSixColumns(t *testing.T) {
	r := homePageReport()
	for i := range r.Findings {
		if r.Uses[i].Sink.Span.File == "lib/q.js" && r.Findings[i].Status == "confirmed_vulnerability" {
			r.Findings[i].Status = "confirmed_data_exposure"
		}
	}
	// One entry with a different number in each column, so a line that
	// prints zeros, or one count under another name, is seen.
	ownRecords(r, "r06", map[string]int{"confirmed_vulnerability": 1, "confirmed_data_exposure": 2, "poor_practice": 3, "needs_review": 4,
		"protected_for_claim": 5, "not_applicable": 6})
	r.SharedCode = analysis.SharedCode(r)
	prepared, err := PrepareSaved(r)
	if err != nil {
		t.Fatal(err)
	}
	var out, console bytes.Buffer
	TextPrepared(&out, prepared)
	SharedCodeConsoleLinePrepared(&console, prepared)
	for _, want := range []string{
		" problems=4 vulnerable=0 exposed=0 poor-practice=4 review=0 protected=0 rank=",
		"(vulnerable=1 exposed=1 poor-practice=0 review=4 protected=1)\n",
		" vulnerable=0 exposed=1 poor-practice=0 review=0 protected=0 behind=",
		"  own: vulnerable=0 exposed=0 poor-practice=0 review=1 protected=0 not-applicable=0 rank=",
		"entry r06 GET /r06 [http] routes/r06.js:1\n  own: vulnerable=1 exposed=2 poor-practice=3 review=4 protected=5 not-applicable=6 rank=",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the text lacks %q", want)
		}
	}
	if want := "hold 6 problems to check (vulnerable=1 exposed=1 poor-practice=0 review=4);"; !strings.Contains(console.String(), want) {
		t.Errorf("the console line lacks %q: %s", want, console.String())
	}
	if old := regexp.MustCompile(`findings[= ]\d|\d findings`).FindAllString(out.String()+console.String(), -1); old != nil {
		t.Errorf("the one count is still printed: %q", old)
	}
}

// ownRecords adds records at an entry's own file, one problem each, so the
// entry is their home: for each final status the given number, on lines of
// their own.
func ownRecords(r *analysis.AnalysisReport, entry string, statuses map[string]int) {
	line := 100
	for _, status := range scanmeaning.FinalStatuses() {
		for range statuses[status] {
			line++
			u := analysis.CandidateUse{ID: fmt.Sprintf("own-%s-%d", entry, line), EntryID: entry, InvocationContextID: "ctx-" + entry, Kind: "sql_query_candidate",
				Sink: analysis.Evidence{Kind: "operation", Text: "own()", SHA256: homeTestDigest,
					Span: analysis.Span{File: "routes/" + entry + ".js", StartLine: line, EndLine: line, StartByte: 10 * line, EndByte: 10*line + 5}}}
			_, kind, _ := scanmeaning.FinalStatus(status)
			r.Uses = append(r.Uses, u)
			r.Findings = append(r.Findings, analysis.Finding{ID: "finding-" + u.ID, UseID: u.ID, EntryID: entry, Status: status, RecordType: kind,
				TypeIDs: []string{"sql-injection"}, Title: "Record " + u.ID, AssessmentState: "completed"})
		}
	}
}

// TestEntryRowsExposureOrder checks the entry tables: in the order the
// page starts with, two exposures stand before one vulnerability, one
// exposure and one vulnerability tie and keep their order, and an exposure
// stands before any number of poor practices and reviews.
func TestEntryRowsExposureOrder(t *testing.T) {
	r := homePageReport()
	ownRecords(r, "r10", map[string]int{"needs_review": 9})
	ownRecords(r, "r09", map[string]int{"poor_practice": 9})
	ownRecords(r, "r08", map[string]int{"confirmed_vulnerability": 1})
	ownRecords(r, "r07", map[string]int{"confirmed_data_exposure": 1})
	ownRecords(r, "r06", map[string]int{"confirmed_data_exposure": 2})
	r.SharedCode = analysis.SharedCode(r)
	page := renderSharedHTML(t, r)
	var order []string
	for _, row := range regexp.MustCompile(`<details class="entry" [^>]*data-entry-id="(r\d\d)"[^>]*>`).FindAllStringSubmatch(page, -1) {
		if n := row[1]; n >= "r06" && n <= "r10" {
			order = append(order, n)
		}
	}
	if want := []string{"r06", "r07", "r08", "r09", "r10"}; !slices.Equal(order, want) {
		t.Errorf("the entry rows start in the order %v, want %v", order, want)
	}
}

// TestSharedPlaceTextExposure: the SARIF text of a shared place names its
// three repair counts, each with its own number.
func TestSharedPlaceTextExposure(t *testing.T) {
	r := homePageReport()
	for i := range r.Findings {
		if r.Uses[i].Sink.Span.File != "lib/notify.js" || r.Uses[i].Sink.Span.StartLine != 18 {
			continue
		}
		switch r.Findings[i].EntryID {
		case "r00", "r01":
			r.Findings[i].Status, r.Findings[i].RecordType = "confirmed_data_exposure", "finding"
		case "r02", "r03", "r04":
			r.Findings[i].Status, r.Findings[i].RecordType = "poor_practice", "finding"
		}
	}
	r.SharedCode = analysis.SharedCode(r)
	prepared, err := PrepareSaved(r)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(SARIFPrepared(prepared))
	if err != nil {
		t.Fatal(err)
	}
	if want := "Shared code: operation, reached by 12 entries, vulnerable=1 exposed=2 poor-practice=3"; !strings.Contains(string(raw), want) {
		t.Errorf("the SARIF log lacks %q; it holds %q", want, regexp.MustCompile(`Shared code: [^"]*`).FindAllString(string(raw), 3))
	}
}

// TestMixedExposureCounts checks the page: entry A holds an exposure and a
// poor practice and entry B a
// vulnerability of one problem. The saved place counts the three records and
// two entries to repair; the card, the setting, the figures and the text count
// one problem by its worst result, and the page keeps every result in sight.
// Another order of the records changes none of it.
func TestMixedExposureCounts(t *testing.T) {
	var first string
	for _, reverse := range []bool{false, true} {
		r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, PresentationVersion: 7,
			Applications: []analysis.Application{{ID: "app1", Root: ".", EntryIDs: []string{"a", "b"}}}}
		add := func(entry, file, status string, setting bool) {
			u := analysis.CandidateUse{ID: fmt.Sprintf("use-%s-%s-%s", file, entry, status), EntryID: entry, InvocationContextID: "ctx-" + entry, Kind: "sql_query_candidate",
				Sink: analysis.Evidence{Kind: "operation", Text: "send()", SHA256: homeTestDigest,
					Span: analysis.Span{File: file, StartLine: 5, EndLine: 5, StartByte: 50, EndByte: 60}}}
			if setting {
				u.Kind, u.Configuration = "configuration_candidate", &analysis.ConfigurationFacts{Check: "debug_enabled", Scope: "project"}
				u.SettingScope = &analysis.SettingScope{Kind: analysis.SettingApplication, ApplicationID: "app1"}
			}
			r.Uses = append(r.Uses, u)
			r.Findings = append(r.Findings, analysis.Finding{ID: "finding-" + u.ID, UseID: u.ID, EntryID: entry, Status: status, RecordType: "finding",
				TypeIDs: []string{"sensitive-data-exposure"}, Title: "Record " + u.ID, AssessmentState: "completed"})
		}
		for _, id := range []string{"a", "b"} {
			r.Entries = append(r.Entries, testHTTPEntry(analysis.Route{ID: id, Method: "GET", PathPattern: "/" + id}))
		}
		add("a", "lib/send.js", "confirmed_data_exposure", false)
		add("a", "lib/send.js", "poor_practice", false)
		add("b", "lib/send.js", "confirmed_vulnerability", false)
		add("a", "config.yml", "poor_practice", true)
		add("b", "config.yml", "confirmed_data_exposure", true)
		if reverse {
			slices.Reverse(r.Uses)
			slices.Reverse(r.Findings)
		}
		r.SharedCode = analysis.SharedCode(r)
		counts := map[string]analysis.SharedPlaceCounts{}
		for _, p := range r.SharedCode.Places {
			counts[p.Location.File] = p.Counts
		}
		if want := (analysis.SharedPlaceCounts{Entries: 2, EntriesToRepair: 2, Vulnerable: 1, Exposed: 1, PoorPractice: 1}); counts["lib/send.js"] != want {
			t.Fatalf("reversed %v: the place counts %+v, want %+v", reverse, counts["lib/send.js"], want)
		}
		prepared, err := PrepareSaved(r)
		if err != nil {
			t.Fatal(err)
		}
		var page, text bytes.Buffer
		if err := HTMLPrepared(&page, prepared, nil); err != nil {
			t.Fatal(err)
		}
		TextPrepared(&text, prepared)
		columns := regexp.MustCompile(`data-vulnerable="\d+" data-exposed="\d+" data-poor-practice="\d+" data-review="\d+"`).FindAllString(page.String(), -1)
		want := []string{`data-vulnerable="0" data-exposed="1" data-poor-practice="0" data-review="0"`, `data-vulnerable="1" data-exposed="0" data-poor-practice="0" data-review="0"`,
			`data-vulnerable="0" data-exposed="0" data-poor-practice="0" data-review="0"`, `data-vulnerable="0" data-exposed="0" data-poor-practice="0" data-review="0"`}
		if !slices.Equal(columns, want) {
			t.Errorf("reversed %v: the setting, the card and the two entries have %q", reverse, columns)
		}
		for _, want := range []string{`data-figure="findings">2<`,
			"Confirmed vulnerability · 1 route", "Confirmed data exposure · 1 route", "Poor practice · 1 route", "Exposed: 1 record", "Poor practice: 1 record"} {
			if !strings.Contains(page.String(), want) {
				t.Errorf("reversed %v: the page lacks %q", reverse, want)
			}
		}
		for _, want := range []string{"problems=1 vulnerable=0 exposed=1 poor-practice=0", "1 card (vulnerable=1 exposed=0 poor-practice=0"} {
			if !strings.Contains(text.String(), want) {
				t.Errorf("reversed %v: the text lacks %q", reverse, want)
			}
		}
		if reverse && strings.Join(columns, "\n") != first {
			t.Error("the columns follow the order of the records")
		}
		first = strings.Join(columns, "\n")
	}
}

// TestRouteRecordsOrder pins the order of a route's own records on the page:
// by the priority of the outcome whose place each takes, then by ID. The IDs
// run against the priorities, so a reversed comparison and an order by ID
// alone both fail. Vulnerable and Exposed share the first place, and Not
// applicable stands with Review.
func TestRouteRecordsOrder(t *testing.T) {
	r := homePageReport()
	for i, status := range []string{"protected_for_claim", "needs_review", "poor_practice", "confirmed_data_exposure", "confirmed_vulnerability", "not_applicable"} {
		line := 101 + i
		u := analysis.CandidateUse{ID: fmt.Sprintf("order-%c", 'a'+i), EntryID: "r10", InvocationContextID: "ctx-r10", Kind: "sql_query_candidate",
			Sink: analysis.Evidence{Kind: "operation", Text: "own()", SHA256: homeTestDigest,
				Span: analysis.Span{File: "routes/r10.js", StartLine: line, EndLine: line, StartByte: 10 * line, EndByte: 10*line + 5}}}
		_, kind, _ := scanmeaning.FinalStatus(status)
		r.Uses = append(r.Uses, u)
		r.Findings = append(r.Findings, analysis.Finding{ID: "finding-" + u.ID, UseID: u.ID, EntryID: "r10", Status: status, RecordType: kind,
			TypeIDs: []string{"sql-injection"}, Title: "Record " + u.ID, AssessmentState: "completed"})
	}
	r.SharedCode = analysis.SharedCode(r)
	v, err := BuildReview(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, row := range v.Rows {
		for _, it := range row.Items {
			if id, ok := strings.CutPrefix(it.Finding.ID, "finding-order-"); ok {
				order = append(order, id+" "+it.Finding.Status)
			}
		}
	}
	want := []string{"d confirmed_data_exposure", "e confirmed_vulnerability", "c poor_practice", "b needs_review", "f not_applicable", "a protected_for_claim"}
	if !slices.Equal(order, want) {
		t.Errorf("the records of the route stand in the order %v, want %v", order, want)
	}
}
