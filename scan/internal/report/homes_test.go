package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

var homeTestDigest = strings.Repeat("c", 64)

// homePageReport is a saved report with every kind of home: 12 routes, a
// function entry and two browser entries with one label; notify() reached
// by 11 routes and the function entry at two lines; a query with a
// Confirmed vulnerability and a Protected caller; a place every caller of which is
// Protected; places a route and a browser entry, and two browser entries,
// reach; four application settings; a record at one route; a hostile path.
func homePageReport() *analysis.AnalysisReport {
	r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, PresentationVersion: 7,
		Functions: []analysis.EnclosingFunction{{ID: "fn-notify", Name: "notify"}}}
	for n := range 12 {
		path := fmt.Sprintf("/r%02d", n)
		if n == 11 {
			path = `/x"<script>alert(1)</script>`
		}
		r.Entries = append(r.Entries, testHTTPEntry(analysis.Route{ID: fmt.Sprintf("r%02d", n), Method: "GET", PathPattern: path,
			Registration: analysis.Span{File: fmt.Sprintf("routes/r%02d.js", n), StartLine: 1}}))
	}
	r.Entries = append(r.Entries,
		analysis.EntryPoint{ID: "job", Kind: analysis.FunctionEntryKind, Name: "nightly", Location: analysis.Evidence{Span: analysis.Span{File: "jobs/nightly.js", StartLine: 3}}},
		analysis.EntryPoint{ID: "b1", Kind: "browser", Name: "click #go", Browser: &analysis.BrowserEntryMetadata{Category: "dom_event", Event: "click", Target: "#go"}, Location: analysis.Evidence{Span: analysis.Span{File: "web/a.js", StartLine: 4}}},
		analysis.EntryPoint{ID: "b2", Kind: "browser", Name: "click #go", Browser: &analysis.BrowserEntryMetadata{Category: "dom_event", Event: "click", Target: "#go"}, Location: analysis.Evidence{Span: analysis.Span{File: "web/b.js", StartLine: 9}}},
	)
	r.Applications = []analysis.Application{{ID: "app1", Root: ".", EntryIDs: []string{"r00", "r01", "r02"}}}
	add := func(entry, file string, line, start int, fn, typ, status string) {
		n := len(r.Uses)
		u := analysis.CandidateUse{ID: fmt.Sprintf("use-%03d", n), EntryID: entry, InvocationContextID: "ctx-" + entry, Kind: "sql_query_candidate", FunctionID: fn,
			Sink: analysis.Evidence{Kind: "operation", Text: "call(" + file + ")", SHA256: homeTestDigest,
				Span: analysis.Span{File: file, StartLine: line, EndLine: line, StartByte: start, EndByte: start + 10}}}
		_, kind, _ := scanmeaning.FinalStatus(status)
		r.Uses = append(r.Uses, u)
		r.Findings = append(r.Findings, analysis.Finding{ID: "finding-" + u.ID, UseID: u.ID, EntryID: entry, Status: status, RecordType: kind,
			TypeIDs: []string{typ}, Title: "Record " + u.ID, AssessmentState: "completed"})
	}
	for n := range 11 {
		add(fmt.Sprintf("r%02d", n), "lib/notify.js", 18, 400, "fn-notify", "sql-injection", "needs_review")
		add(fmt.Sprintf("r%02d", n), "lib/notify.js", 40, 900, "fn-notify", "log-injection", "needs_review")
	}
	add("job", "lib/notify.js", 18, 400, "fn-notify", "server-side-request-forgery", "confirmed_vulnerability")
	add("r00", "lib/q.js", 2, 10, "", "sql-injection", "confirmed_vulnerability")
	add("r01", "lib/q.js", 2, 10, "", "sql-injection", "protected_for_claim")
	add("r02", "lib/safe.js", 2, 10, "", "sql-injection", "protected_for_claim")
	add("r03", "lib/safe.js", 2, 10, "", "sql-injection", "protected_for_claim")
	add("r04", "lib/mixed.js", 2, 10, "", "cross-site-scripting-reflected", "needs_review")
	add("b1", "lib/mixed.js", 2, 10, "", "cross-site-scripting-reflected", "needs_review")
	add("b1", "web/dom.js", 2, 10, "", "cross-site-scripting-dom", "needs_review")
	add("b2", "web/dom.js", 2, 10, "", "cross-site-scripting-dom", "needs_review")
	add("r05", "routes/r05.js", 7, 70, "", "sql-injection", "needs_review")
	for k, check := range []string{"csrf_disabled", "debug_enabled", "session_cookie_script_readable", "session_cookie_insecure_transport"} {
		add("r00", "config/app.yml", k+1, 20*k, "", "insecure-configuration", "poor_practice")
		u := &r.Uses[len(r.Uses)-1]
		u.Kind = "configuration_candidate"
		u.Configuration = &analysis.ConfigurationFacts{Check: check, Scope: "project"}
		u.SettingScope = &analysis.SettingScope{Kind: analysis.SettingApplication, ApplicationID: "app1"}
	}
	r.SharedCode = analysis.SharedCode(r)
	return r
}

var (
	figurePattern = regexp.MustCompile(`data-figure="([a-z-]+)">(\d+)<`)
	rowCounts     = regexp.MustCompile(`data-vulnerable="(\d+)" data-exposed="(\d+)" data-poor-practice="(\d+)" data-review="(\d+)"`)
)

// partCounts sums the three repair columns of the rows that match a row's
// opening pattern in one part of the page.
func partCounts(t *testing.T, part string, row *regexp.Regexp) int {
	t.Helper()
	sum := 0
	for _, m := range row.FindAllString(part, -1) {
		c := rowCounts.FindStringSubmatch(m)
		if c == nil {
			t.Fatalf("row without counts: %s", m)
		}
		for _, column := range c[1:4] {
			n, _ := strconv.Atoi(column)
			sum += n
		}
	}
	return sum
}

// TestHomeTotalsAddUpPage (03.16, 350 P2): the repair columns of each part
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
	for part, n := range got {
		if figures[part] != n {
			t.Errorf("%s: figure %d, columns %d", part, figures[part], n)
		}
	}
	if figures["findings"] != figures["setting"]+figures["shared"]+figures["entry-specific"] || figures["setting"] != 4 || figures["shared"] != 2 || figures["entry-specific"] != 0 {
		t.Fatalf("figures: %v", figures)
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

// TestExposureCardCallers is 350.5 for the callers of a card and for the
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

// cardAt is the card of the operation in a file.
func cardAt(t *testing.T, h *analysis.Homes, file string) *analysis.Card {
	t.Helper()
	for i := range h.Cards {
		if h.Cards[i].Operations[0].File == file {
			return &h.Cards[i]
		}
	}
	t.Fatalf("no card in %s", file)
	return nil
}

// TestHomesOutputs (03.7, 350 P2): the findings of the page are the text's
// repair problems, the page's entry-specific findings the text's own repair
// counts, and the notices of selected entries, selected families and a report
// without function rows appear in both.
func TestHomesOutputs(t *testing.T) {
	r := homePageReport()
	page := renderSharedHTML(t, r)
	var text bytes.Buffer
	saved, err := PrepareSaved(homePageReport())
	if err != nil {
		t.Fatal(err)
	}
	TextPrepared(&text, saved)
	figures := map[string]string{}
	for _, m := range figurePattern.FindAllStringSubmatch(page, -1) {
		figures[m[1]] = m[2]
	}
	want := fmt.Sprintf("repair problems: %s (", figures["findings"])
	if !strings.Contains(text.String(), "\n"+want) {
		t.Fatalf("text %q, want %q", firstLine(text.String(), "repair problems:"), want)
	}
	cards := strings.Count(page, `<div class="place" id=`)
	if !strings.Contains(text.String(), fmt.Sprintf(" on %d cards ", cards)) || strings.Count(text.String(), "\nplace ") != cards {
		t.Fatalf("text cards differ from the page's %d", cards)
	}
	own := 0
	for _, m := range regexp.MustCompile(`(?m)^  own: vulnerable=(\d+) exposed=(\d+) poor-practice=(\d+) review=(\d+)`).FindAllStringSubmatch(text.String(), -1) {
		for _, column := range m[1:4] {
			n, _ := strconv.Atoi(column)
			own += n
		}
	}
	if strconv.Itoa(own) != figures["entry-specific"] {
		t.Fatalf("text entries own %d, page %s", own, figures["entry-specific"])
	}
	r = homePageReport()
	r.SelectedScope = &analysis.EntrySelection{Route: "/r00"}
	r.SkippedFamilies = []string{"xss"}
	r.Functions = nil
	page = renderSharedHTML(t, r)
	text.Reset()
	Text(&text, r)
	for _, want := range []string{`data-shared-code="entry-scope"`, `data-settings="entry-scope"`, `data-shared-code="families"`, `data-shared-code="no-functions"`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s", want)
		}
	}
	for _, want := range []string{"callers outside them are not shown", "does not record the function around each line"} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("text lacks %q", want)
		}
	}
}

// TestHomeKindWords (03.13, 03.17): entries behind a place are counted by
// kind in one wording, and two entries with one label are told apart by
// their declaration line.
func TestHomeKindWords(t *testing.T) {
	r := homePageReport()
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	w := newHomeWords(r, h)
	for _, c := range []struct {
		ids  []string
		want string
	}{
		{[]string{"r00", "job"}, "2 entries · 1 route · 1 function entry"},
		{[]string{"r00", "r01"}, "2 routes"},
		{[]string{"r04", "b1"}, "2 entries · 1 route · 1 browser"},
		{[]string{"b1", "b2"}, "2 browser entries"},
	} {
		if got := w.entriesWords(c.ids); got != c.want {
			t.Errorf("%v: %q, want %q", c.ids, got, c.want)
		}
	}
	if a, b := w.label("b1"), w.label("b2"); a == b || !strings.HasSuffix(a, "web/a.js:4") {
		t.Fatalf("browser labels %q and %q", a, b)
	}
	page := renderSharedHTML(t, r)
	for _, want := range []string{`title="12 entries · 11 routes · 1 function entry">12<small>entries · 11 routes · 1 function entry</small>`,
		`title="2 entries · 1 route · 1 browser">2<small>entries · 1 route · 1 browser</small>`, `title="2 browser entries">2<small>browser entries</small>`,
		"<h4>All 12 entries that reach this function · 11 routes · 1 function entry</h4>"} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	// Each browser caller links to its line on the card and back to its row.
	for _, id := range []string{"b1", "b2"} {
		row := page[strings.Index(page, `data-entry-id="`+id+`"`):]
		if end := strings.Index(row, `<details class="entry" id=`); end > 0 {
			row = row[:end]
		}
		if !strings.Contains(row, `href="#review-caller-`) {
			t.Errorf("%s does not link to its caller line", id)
		}
		if !strings.Contains(page, `<a data-review-link href="#`+reviewAnchor("entry", id)+`" aria-label="Back to the entry`) {
			t.Errorf("%s caller line does not lead back", id)
		}
	}
}

// TestHomeFragments (03.8): ids are unique, every internal link resolves,
// every record and shared place keeps its anchor, the eleventh caller has
// its line, a hostile path is shown literally and nothing is loaded from
// elsewhere.
func TestHomeFragments(t *testing.T) {
	r := homePageReport()
	page := renderSharedHTML(t, r)
	ids := map[string]bool{}
	for _, m := range htmlIDPattern.FindAllStringSubmatch(page, -1) {
		if ids[m[1]] {
			t.Errorf("id %s twice", m[1])
		}
		ids[m[1]] = true
	}
	for _, m := range htmlHrefPattern.FindAllStringSubmatch(page, -1) {
		if !ids[m[1]] {
			t.Errorf("#%s does not resolve", m[1])
		}
	}
	for _, f := range r.Findings {
		if !ids[reviewAnchor("finding", f.ID)] {
			t.Errorf("record %s lost its anchor", f.ID)
		}
	}
	for _, p := range r.SharedCode.Places {
		if sharedRoleWords(p.Role) != "" && !ids[sharedPlaceAnchor(p.ID)] {
			t.Errorf("place %s lost its anchor", p.ID)
		}
	}
	h, _ := analysis.BuildHomes(r)
	notify := h.CardOf(analysis.CardID("fn-notify", ""))
	if notify == nil || len(notify.Entries) != 12 || !ids[callerAnchor(notify.ID, "r10")] || !ids[callerAnchor(notify.ID, "job")] {
		t.Fatal("the eleventh caller has no line")
	}
	if strings.Contains(page, `<script>alert(1)</script>`) || !strings.Contains(page, `/x&#34;&lt;script&gt;alert(1)&lt;/script&gt;`) {
		t.Fatal("a hostile path is not shown literally")
	}
	if regexp.MustCompile(`(src|href)="(https?:)?//`).MatchString(page) || strings.Count(page, `<section class="part shared-code"`) != 1 {
		t.Fatal("a remote resource or a second shared code part")
	}
}

// TestHomeOutputParity (03.10): the standalone page, the saved page and the
// text agree on which records stand on each card.
func TestHomeOutputParity(t *testing.T) {
	cardsOf := func(page string) map[string][]string {
		out := map[string][]string{}
		starts := regexp.MustCompile(`<div class="place" id="[^"]+" data-filter-row data-card-id="([^"]+)"`).FindAllStringSubmatchIndex(page, -1)
		for k, m := range starts {
			end := strings.Index(page, `<section class="part`)
			if k+1 < len(starts) {
				end = starts[k+1][0]
			} else {
				end = strings.Index(page, `<h2 id="server-entries">`)
			}
			id := page[m[2]:m[3]]
			for _, f := range regexp.MustCompile(`<code>(finding-use-\d+)</code>`).FindAllStringSubmatch(page[m[0]:end], -1) {
				out[id] = append(out[id], f[1])
			}
			slices.Sort(out[id])
			out[id] = slices.Compact(out[id])
		}
		return out
	}
	r := homePageReport()
	saved := cardsOf(renderSharedHTML(t, r))
	var standalone bytes.Buffer
	if err := HTML(&standalone, homePageReport()); err != nil {
		t.Fatal(err)
	}
	if got := cardsOf(standalone.String()); fmt.Sprint(got) != fmt.Sprint(saved) || len(saved) != 5 {
		t.Fatalf("standalone %v, saved %v", got, saved)
	}
	h, _ := analysis.BuildHomes(r)
	for _, c := range h.Cards {
		var want []string
		for _, p := range c.Problems {
			for _, i := range h.Problems[p].Records {
				want = append(want, r.Findings[i].ID)
			}
		}
		slices.Sort(want)
		if !slices.Equal(saved[c.ID], want) {
			t.Fatalf("card %s: page %v, homes %v", c.ID, saved[c.ID], want)
		}
	}
}

// TestHomeProtectedCallerPage (03.18): the query with a Confirmed vulnerability and a
// Protected caller counts once in Vulnerable, its problem line names both
// outcomes, each caller keeps its own result; the place whose callers are
// all Protected counts in Protected only, so the filter can hide it.
func TestHomeProtectedCallerPage(t *testing.T) {
	page := renderSharedHTML(t, homePageReport())
	if !strings.Contains(page, `data-label="call(lib/q.js)" data-vulnerable="1" data-exposed="0" data-poor-practice="0" data-review="0" data-protected="0"`) {
		t.Fatalf("the query does not count once in Vulnerable")
	}
	for _, want := range []string{`<span class="pill s-confirmed_vulnerability">Confirmed vulnerability · 1 route</span>`, `<span class="pill s-protected_for_claim">Protected · 1 route</span>`,
		`<span class="pill s-protected_for_claim">Protected</span>`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s", want)
		}
	}
	if !strings.Contains(page, `data-label="call(lib/safe.js)" data-vulnerable="0" data-exposed="0" data-poor-practice="0" data-review="0" data-protected="1"`) {
		t.Fatal("the place whose callers are all Protected is not counted in Protected only")
	}
	if strings.Contains(page, "one repair is enough") || strings.Contains(page, "repair is enough for") {
		t.Fatal("a sentence says one repair is enough")
	}
}

// scriptHarness is a small document for report-sort.js under node: elements
// with tag, classes, data attributes, hidden and children, and the selectors
// the script uses (tag.class[attr], lists, ":scope > ").
const scriptHarness = `
class El {
  constructor(tag, attrs = {}, children = []) {
    this.tagName = tag.toUpperCase(); this.attrs = {}; this.dataset = {}; this.children = []; this.parentElement = null;
    this.hidden = false; this.textContent = ''; this.listeners = {}; this.checked = false; this.disabled = true; this.open = false;
    for (const [k, v] of Object.entries(attrs)) this.setAttribute(k, v);
    for (const c of children) this.append(c);
    const el = this;
    this.classList = { contains: (c) => (el.attrs.class ?? '').split(' ').includes(c) };
  }
  setAttribute(k, v) {
    this.attrs[k] = String(v);
    if (k.startsWith('data-')) this.dataset[k.slice(5).replace(/-([a-z])/g, (_, c) => c.toUpperCase())] = String(v);
    if (k === 'id') this.id = String(v);
    if (k === 'hidden') this.hidden = true;
  }
  append(c) { c.parentElement = this; this.children.push(c); }
  appendChild(c) { const s = c.parentElement.children; s.splice(s.indexOf(c), 1); this.append(c); }
  get nextElementSibling() { const s = this.parentElement?.children ?? []; return s[s.indexOf(this) + 1] ?? null; }
  matches(sel) {
    return sel.split(',').some((one) => {
      one = one.trim();
      if (one === '[hidden]') return this.hidden;
      const m = one.match(/^([a-z]*)((?:\.[\w-]+)*)((?:\[[\w-]+\])*)$/);
      if (!m) throw new Error('selector ' + one);
      if (m[1] && this.tagName !== m[1].toUpperCase()) return false;
      for (const c of m[2].split('.').filter(Boolean)) if (!this.classList.contains(c)) return false;
      for (const a of (m[3].match(/[\w-]+/g) ?? [])) if (!(a in this.attrs)) return false;
      return true;
    });
  }
  querySelectorAll(sel) {
    const out = [];
    if (sel.startsWith(':scope > ')) { const s = sel.slice(9); return this.children.filter((c) => c.matches(s)); }
    const walk = (n) => { for (const c of n.children) { if (c.matches(sel)) out.push(c); walk(c); } };
    walk(this); return out;
  }
  querySelector(sel) { return this.querySelectorAll(sel)[0] ?? null; }
  closest(sel) { for (let n = this; n; n = n.parentElement) if (n.matches && n.matches(sel)) return n; return null; }
  addEventListener(type, fn) { (this.listeners[type] ??= []).push(fn); }
  focus() {} scrollIntoView() {}
}
const record = (id, type, status) => new El('article', { class: 'finding record', id, 'data-record-type': type, 'data-record-status': status });
const group = (id, records, unit = '') => new El('details', { class: 'evgroup', id, 'data-group-unit': unit }, [new El('summary', {}, [new El('span', { 'data-group-count': records.length })]), ...records]);
const problem = (id, groups) => new El('section', { class: 'problem', id }, [new El('div', { class: 'reason', id: id + '-reason' }, groups)]);
const confirmed = record('review-r1', 'finding', 'confirmed_vulnerability');
const protectedRecord = record('review-r2', 'protection', 'protected_for_claim');
const mixed = problem('review-p1', [group('review-g1', [confirmed]), group('review-g2', [protectedRecord])]);
const na = problem('review-p2', [group('review-g3', [record('review-r3', 'analysis', 'not_applicable'), record('review-r4', 'analysis', 'not_applicable')])]);
const partial = problem('review-p3', [group('review-g4', [record('review-r5', 'finding', 'poor_practice'), record('review-r6', 'protection', 'protected_for_claim')])]);
// One origin group whose records give two reasons: two lines, one group.
const split = problem('review-p4', [group('review-g5', [record('review-r7', 'protection', 'protected_for_claim')], 'g9'), group('review-g6', [record('review-r8', 'finding', 'confirmed_vulnerability')], 'g9')]);
const card = new El('div', { class: 'place', 'data-filter-row': '', 'data-vulnerable': 1, 'data-exposed': 0, 'data-poor-practice': 1, 'data-review': 0, 'data-protected': 0, 'data-not-applicable': 1, 'data-gaps': 0, 'data-elsewhere': 0 }, [mixed, na, partial, split]);
const entryItem = new El('article', { class: 'finding', id: 'review-e1', 'data-group-unit': '', 'data-record-type': 'analysis', 'data-record-status': 'needs_review' });
const hide = new El('input', { id: 'hide-protected' });
const show = new El('input', { id: 'show-not-applicable' });
const status = new El('p', { id: 'filter-status' });
const body = new El('body', {}, [hide, show, status, card, entryItem]);
const byId = (n, id) => { if (n.id === id) return n; for (const c of n.children) { const f = byId(c, id); if (f) return f; } return null; };
const listeners = {};
globalThis.document = { documentElement: { style: {} }, getElementById: (id) => byId(body, String(id)), querySelectorAll: (s) => body.querySelectorAll(s), addEventListener: (t, f) => ((listeners[t] ??= []).push(f)) };
globalThis.window = { location: { hash: '' }, addEventListener: (t, f) => ((listeners[t] ??= []).push(f)) };
globalThis.setTimeout = (f) => f();
const out = [];
const state = (label) => out.push(label + ' ' + JSON.stringify({ g1: byId(body, 'review-g1').hidden, g2: byId(body, 'review-g2').hidden, p1: mixed.hidden, p2: na.hidden, g4: byId(body, 'review-g4').hidden,
  count4: byId(body, 'review-g4').querySelector('[data-group-count]').textContent, status: status.textContent }));
`

// TestReportScriptFilters runs report-sort.js on a small document with node.
// Without node it skips on a developer machine and fails under CI (CI set),
// whose test jobs set node up. A filter that hides every record of an origin
// group line or of a problem block hides that line or block too, the line's
// count says how many of its records are shown, a problem whose every record
// is Not applicable is hidden by default, a group whose records stand on two
// lines counts once, shown while one line is, and a link to a hidden record
// turns its filter off and shows it.
func TestReportScriptFilters(t *testing.T) {
	got := runReportScript(t, sortSource+`
state('default');
hide.checked = true; for (const f of hide.listeners.change) f();
state('hide-protected');
window.location.hash = '#review-r2'; for (const f of listeners.hashchange) f();
state('reveal');
`)
	want := []string{
		`default {"g1":false,"g2":false,"p1":false,"p2":true,"g4":false,"count4":"2 records","status":"Showing 5 of 6 displayed groups. Not applicable results are hidden. Whole-report totals include hidden results."}`,
		`hide-protected {"g1":false,"g2":true,"p1":false,"p2":true,"g4":false,"count4":"1 of 2 records shown","status":"Showing 4 of 6 displayed groups. Showing open Vulnerable, Exposed, Poor practice and Review items. Protected and Not applicable results are hidden. Whole-report totals include hidden results."}`,
		`reveal {"g1":false,"g2":false,"p1":false,"p2":true,"g4":false,"count4":"2 records","status":"Showing 5 of 6 displayed groups. Not applicable results are hidden. Whole-report totals include hidden results."}`,
	}
	if !slices.Equal(got, want) {
		t.Fatalf("script states:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// runReportScript runs code under node after the small document, and returns
// the lines it puts in out.
func runReportScript(t *testing.T, code string) []string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("node is not installed, and CI must run this test")
		}
		t.Skip("node is not installed")
	}
	path := filepath.Join(t.TempDir(), "script.js")
	if err := os.WriteFile(path, []byte(scriptHarness+code+"\nconsole.log(out.join('\\n'));\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := exec.Command(node, path).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, got)
	}
	return strings.Split(strings.TrimSpace(string(got)), "\n")
}

// sortTable is a table of the small document with the header buttons of the
// page and one row for each repair outcome and Review, each with a protected
// record, in report order.
const sortTable = `
const keys = ['vulnerable', 'exposed', 'poor-practice', 'review', 'protected', 'not-applicable'];
const row = (id, counts, more = {}) => new El('div', { id, 'data-filter-row': '', 'data-label': id, 'data-gaps': 0, 'data-elsewhere': 0, 'data-behind': 2,
  ...Object.fromEntries(keys.map((k, i) => ['data-' + k, counts[i]])), ...more });
const heads = ['label', 'vulnerable', 'exposed', 'poorPractice', 'review', 'protected', 'notApplicable', 'behind'].map((k) =>
  new El('button', { 'data-sort': k, 'aria-pressed': 'false' }, [new El('span', { class: 'sort-direction' })]));
const table = new El('div', { id: 'rows', 'data-sort-table': 'shared' }, [
  row('both', [1, 1, 0, 0, 0, 0]), row('exposed', [0, 1, 0, 0, 1, 0]), row('vulnerable', [1, 0, 0, 0, 1, 0]),
  row('poor', [0, 0, 12, 0, 1, 0]), row('review', [0, 0, 0, 3, 1, 0]), row('safe', [0, 0, 0, 0, 2, 0]),
  row('gone', [0, 0, 0, 0, 0, 1])]);
const live = new El('p', { id: 'live' });
live.textContent = 'Sorted by repair order.';
const reset = new El('button', { id: 'order', 'aria-pressed': 'true', hidden: '' });
for (const n of [new El('div', { 'data-sort-for': 'rows', 'data-sort-status': 'live', 'data-sort-reset': 'order' }, heads), live, reset, table]) body.append(n);
const shown = () => table.children.filter((r) => !r.hidden).map((r) => r.id).join(' ');
const toggle = (box, on) => { box.checked = on; for (const f of box.listeners.change) f(); };
const sortBy = (k) => { const b = heads.find((x) => x.dataset.sort === k); for (const f of b.listeners.click) f();
  return heads.filter((x) => x.attrs['aria-pressed'] === 'true').map((x) => x.dataset.sort + x.querySelector('.sort-direction').textContent).join() + ' | ' + live.textContent + ' | ' + table.children.map((r) => r.id).join(' '); };
// reportOrder presses the Report order button: its state, the pressed column
// buttons and their arrows, the live text, all rows and the rows shown.
const reportOrder = () => { for (const f of reset.listeners.click ?? []) f();
  return 'pressed=' + reset.attrs['aria-pressed'] + ' hidden=' + reset.hidden + ' | ' + heads.filter((x) => x.attrs['aria-pressed'] === 'true').map((x) => x.dataset.sort).join()
    + '|' + heads.map((x) => x.querySelector('.sort-direction').textContent.trim()).join('') + ' | ' + live.textContent + ' | ' + table.children.map((r) => r.id).join(' ') + ' | ' + shown(); };
`

// TestSortExposureVisible is 350.4: under "Hide protected" a row that holds
// only an exposure, only a poor practice or only a Review result stays, also
// with a protected record beside it, and a row with Protected alone goes.
func TestSortExposureVisible(t *testing.T) {
	got := runReportScript(t, sortTable+sortSource+`
out.push(shown()); toggle(hide, true); out.push(shown()); toggle(show, true); out.push(shown()); toggle(hide, false); out.push(shown());
`)
	want := []string{"both exposed vulnerable poor review safe", "both exposed vulnerable poor review", "both exposed vulnerable poor review gone",
		"both exposed vulnerable poor review safe gone"}
	if !slices.Equal(got, want) {
		t.Fatalf("rows shown:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestExposureSortAndFilters is the script half of 350.24. A column sorts by
// its own number alone, highest first, then lowest first on a second press;
// equal rows keep the order of the report, also after other sorts. The
// pressed state, the arrow and the live text name the column, and a filter
// before or after the sort leaves the order alone.
func TestExposureSortAndFilters(t *testing.T) {
	got := runReportScript(t, sortTable+sortSource+`
for (const k of ['exposed', 'exposed', 'vulnerable', 'poorPractice', 'review', 'label', 'exposed']) out.push(sortBy(k));
toggle(hide, true); out.push(shown()); out.push(sortBy('vulnerable')); out.push(shown());
`)
	want := []string{
		"exposed ↓ | Sorted by Exposed (highest first). Equal rows keep the order of the report. | both exposed vulnerable poor review safe gone",
		"exposed ↑ | Sorted by Exposed (lowest first). Equal rows keep the order of the report. | vulnerable poor review safe gone both exposed",
		"vulnerable ↓ | Sorted by Vulnerable (highest first). Equal rows keep the order of the report. | both vulnerable exposed poor review safe gone",
		"poorPractice ↓ | Sorted by Poor practice (highest first). Equal rows keep the order of the report. | poor both exposed vulnerable review safe gone",
		"review ↓ | Sorted by Review (highest first). Equal rows keep the order of the report. | review both exposed vulnerable poor safe gone",
		"label ↑ | Sorted by place A–Z. | both exposed gone poor review safe vulnerable",
		"exposed ↓ | Sorted by Exposed (highest first). Equal rows keep the order of the report. | both exposed vulnerable poor review safe gone",
		"both exposed vulnerable poor review",
		"vulnerable ↓ | Sorted by Vulnerable (highest first). Equal rows keep the order of the report. | both vulnerable exposed poor review safe gone",
		"both vulnerable exposed poor review",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("sorts:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestSortReportOrder: the Report order button of a table that sorts brings
// its rows back to the order of the report after any sorts. The script shows
// the button, which is hidden without it; it is pressed while the table
// stands in report order and no column is; the live text says so with the
// first sentence of the table; a filter that is on stays on, and the next
// press of a column starts with that column's first direction.
func TestSortReportOrder(t *testing.T) {
	got := runReportScript(t, sortTable+sortSource+`
out.push('pressed=' + reset.attrs['aria-pressed'] + ' hidden=' + reset.hidden);
sortBy('exposed'); sortBy('exposed'); out.push(sortBy('label'));
out.push('pressed=' + reset.attrs['aria-pressed']);
out.push(reportOrder());
out.push(sortBy('exposed'));
toggle(hide, true); sortBy('poorPractice'); out.push(reportOrder());
toggle(show, true); out.push(reportOrder());
`)
	const first = "both exposed vulnerable poor review safe gone"
	want := []string{
		"pressed=true hidden=false",
		"label ↑ | Sorted by place A–Z. | both exposed gone poor review safe vulnerable",
		"pressed=false",
		"pressed=true hidden=false | |↕↕↕↕↕↕↕↕ | Report order. Sorted by repair order. | " + first + " | both exposed vulnerable poor review safe",
		"exposed ↓ | Sorted by Exposed (highest first). Equal rows keep the order of the report. | " + first,
		"pressed=true hidden=false | |↕↕↕↕↕↕↕↕ | Report order. Sorted by repair order. | " + first + " | both exposed vulnerable poor review",
		"pressed=true hidden=false | |↕↕↕↕↕↕↕↕ | Report order. Sorted by repair order. | " + first + " | both exposed vulnerable poor review gone",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("report order:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestHTMLReportOrderButton: every table that sorts names one Report order
// button. It is a button, so the keyboard reaches it; it is hidden until the
// script shows it; it stands beside the live text of the table and outside
// it, so setting the text never removes it; the Settings part, which has no
// sort, has none.
func TestHTMLReportOrderButton(t *testing.T) {
	page := renderSharedHTML(t, homePageReport())
	heads := regexp.MustCompile(`<div class="grid-head" data-sort-for="([^"]+)" data-sort-status="([^"]+)" data-sort-reset="([^"]+)">`).FindAllStringSubmatch(page, -1)
	if len(heads) != 3 || strings.Count(page, "data-sort-for=") != 3 {
		t.Fatalf("%d headers name a Report order button, %d sort", len(heads), strings.Count(page, "data-sort-for="))
	}
	for _, head := range heads {
		line := `<p class="sub"><span id="` + head[2] + `" role="status" aria-live="polite">`
		button := `</span> <button type="button" class="sort-button report-order" id="` + head[3] + `" aria-pressed="true" hidden>Report order</button></p>`
		at := strings.Index(page, line)
		if at < 0 || strings.Count(page, button) != 1 {
			t.Fatalf("table %s: no live text %q with one button %q", head[1], line, button)
		}
		if rest := page[at+len(line):]; !strings.HasPrefix(rest[strings.Index(rest, "<"):], button) {
			t.Errorf("table %s: the button does not follow its live text", head[1])
		}
	}
	if n := strings.Count(page, `class="sort-button report-order"`); n != 3 {
		t.Errorf("%d Report order buttons", n)
	}
}

// TestHTMLSixColumns is 350.4 for the page: the settings, the shared cards,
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

// TestTextSixColumns is 350.6: each count display of the text output names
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

// TestEntryRowsExposureOrder is 350.5 for the entry tables: in the order the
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

// originReport is homePageReport with value origins and evidence on
// notify() line 18: r00 to r04 read the value in routes/a.js, r05 to r10 in
// routes/b.js; every record passes one transfer twice and has the function
// body as context; all have one reason and repair, and r00 holds a saved
// fold of all eleven, whose summary is the only one. r05 has a record whose place has a file and no range.
func originReport() *analysis.AnalysisReport {
	r := homePageReport()
	body := analysis.Evidence{Kind: "function", Text: "function notify(q) {\n  call(q)\n}", SHA256: homeTestDigest, Span: analysis.Span{File: "lib/notify.js", StartLine: 16, EndLine: 19, StartByte: 300, EndByte: 450}}
	transfer := analysis.Evidence{Kind: "assignment", Text: "const v = q.trim()", SHA256: homeTestDigest, Span: analysis.Span{File: "lib/notify.js", StartLine: 17, EndLine: 17, StartByte: 320, EndByte: 338}}
	for i := range r.Uses {
		u := &r.Uses[i]
		if u.Sink.Span.File != "lib/notify.js" || u.Sink.Span.StartLine != 18 || u.EntryID == "job" {
			continue
		}
		file := "routes/a.js"
		if u.EntryID >= "r05" {
			file = "routes/b.js"
		}
		source := analysis.Evidence{Kind: "request_query", Text: "req.query.q", SHA256: homeTestDigest, Span: analysis.Span{File: file, StartLine: 3, EndLine: 3, StartByte: 30, EndByte: 41}}
		u.Dependencies = []analysis.Dependency{{SinkSlot: "arg0", Source: source, Transfers: []analysis.Evidence{transfer, transfer}}, {SinkSlot: "arg1", Source: source, Transfers: []analysis.Evidence{transfer, transfer}}}
		u.Context = []analysis.Evidence{body}
		f := &r.Findings[i]
		f.Title, f.Uncertainty = "SQL query built from request input", "Bind the value as a parameter."
		if i == 0 {
			f.Summary = "Eleven routes build this query from request input."
		} else {
			f.GroupedInto = r.Findings[0].ID
			r.Findings[0].GroupedUseIDs = append(r.Findings[0].GroupedUseIDs, u.ID)
		}
	}
	n := len(r.Uses)
	u := analysis.CandidateUse{ID: fmt.Sprintf("use-%03d", n), EntryID: "r05", InvocationContextID: "ctx-r05", Kind: "sql_query_candidate",
		Sink: analysis.Evidence{Kind: "operation", Text: "call(x)", SHA256: homeTestDigest, Span: analysis.Span{File: "routes/r05.js", StartLine: 9, EndLine: 9}}}
	r.Uses = append(r.Uses, u)
	r.Findings = append(r.Findings, analysis.Finding{ID: "finding-" + u.ID, UseID: u.ID, EntryID: "r05", Status: "needs_review", RecordType: "analysis",
		TypeIDs: []string{"sql-injection"}, Title: "Record " + u.ID, AssessmentState: "completed"})
	r.SharedCode = analysis.SharedCode(r)
	return r
}

// TestHomeGroupLines (03.4, 03.7): on a card the reason and repair of a
// problem's groups are shown once for each distinct text; each origin group
// is a line that names its origin, or "Origin not recorded", in HTML and
// text; each excerpt is shown once on the card and later uses link to it or
// name their place; every record keeps its ID once and its anchor; a saved
// summary written for another group is labelled alike in HTML and text; a
// record kept at its entry names why in both; "Start here" is one problem
// with its location and reach, the same in both.
func TestHomeGroupLines(t *testing.T) {
	r := originReport()
	page := renderSharedHTML(t, r)
	// Text prepares the report as a fresh scan: its own statuses and a
	// fresh fold of the twelve records of line 18 across three groups.
	var text bytes.Buffer
	Text(&text, originReport())
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	notify := h.CardOf(analysis.CardID("fn-notify", ""))
	var line18 *analysis.Problem
	n18 := -1
	for _, p := range notify.Problems {
		if pr := &h.Problems[p]; pr.StartLine == 18 && pr.Type == "sql-injection" {
			line18, n18 = pr, p
		}
	}
	if line18 == nil || len(line18.Groups) != 2 {
		t.Fatalf("line 18 does not have two origin groups: %+v", line18)
	}
	card := page[strings.Index(page, `data-card-id="`+notify.ID+`"`):]
	card = card[:strings.Index(card, `<div class="callers"`)]
	problem := card[strings.Index(card, `id="`+problemAnchor(line18, n18)):]
	problem = problem[:strings.Index(problem, "</section>")]
	for _, want := range []string{`<span class="origin">Value from request query at routes/a.js:3</span>`, `<span class="origin">Value from request query at routes/b.js:3</span>`,
		`<span data-group-count="5">5 records</span> · 5 routes`, `<span data-group-count="6">6 records</span> · 6 routes`} {
		if !strings.Contains(problem, want) {
			t.Errorf("the problem block lacks %s", want)
		}
	}
	if strings.Count(problem, `<div class="reason"`) != 1 || strings.Count(problem, `<details class="evgroup"`) != 2 || strings.Count(problem, "<h4>Fix scope")+strings.Count(problem, "<h4>What remains") != 1 {
		t.Fatalf("the two groups do not share one reason and repair: %d reasons", strings.Count(problem, `<div class="reason"`))
	}
	if !strings.Contains(page, `<span class="origin">Origin not recorded</span>`) {
		t.Error("a group without a recorded origin does not say so")
	}
	for _, want := range []string{`group [needs_review] check= origin="Value from request query at routes/a.js:3" records=5`, `origin="Origin not recorded"`} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("text lacks %s", want)
		}
	}
	// Each excerpt once on the card: the operation, the body and the
	// transfer; later uses link to it or, in one record, name their place.
	for _, text := range []string{"function notify(q) {\n  call(q)\n}", "const v = q.trim()", "req.query.q"} {
		esc := template.HTMLEscapeString(text)
		if n := strings.Count(card, `tabindex="-1">`+esc+`</pre>`); n != 1 && !(text == "req.query.q" && n == 2) {
			t.Errorf("excerpt %q shown %d times on the card", text, n)
		}
	}
	if strings.Count(card, "<pre") != strings.Count(card, `<pre id="review-excerpt-`) || !strings.Contains(card, `· <a data-review-link href="#review-excerpt-`) {
		t.Error("an excerpt on the card is shown without the card's index")
	}
	// One rule for every later use: a place and a link, never a bare place.
	// The second input of every record repeats the path of the first, so its
	// steps link to it; the operation is the card's own line.
	var bare []string
	for _, m := range regexp.MustCompile(`<p class="(?:location|technical)">([^<]*)</p>(?:[^<]|<[^p])`).FindAllStringSubmatch(card, -1) {
		if !strings.HasPrefix(m[1], "Operation ") && !strings.HasPrefix(m[1], "Entry ") {
			bare = append(bare, m[0])
		}
	}
	if len(bare) > 0 || !strings.Contains(card, `<p class="technical">Input</p><p class="location">routes/a.js:3 · <a data-review-link href="#review-excerpt-`) {
		t.Errorf("a later use of an excerpt is not a linked place: %q", bare)
	}
	if strings.Contains(card, "<h4>Observed operation</h4>") || !strings.Contains(card, `<p class="location">Observed operation · lib/notify.js:18 · <a data-review-link href="#review-excerpt-`) {
		t.Error("the observed operation on a card is not a linked place")
	}
	// Every record of a line has the same inputs and context: the line
	// prints them once and no record prints its own. A later record leaves
	// out its blocks that are one value and equal to the group's first
	// record's, here all, with one "same as" line each (11 - 2).
	if n := strings.Count(problem, "data-same-as>Same as the <a"); n != 9 || strings.Count(problem, "<summary>Source &amp; transfer") != 2 || strings.Count(problem, "data-group-common>") != 2 || strings.Count(problem, "<summary>Input origin") != 0 {
		t.Errorf("later records: %d same-as lines, %d source blocks", n, strings.Count(problem, "<summary>Source &amp; transfer"))
	}
	assertRebuilt(t, page, r)
	ids := map[string]int{}
	for _, m := range htmlIDPattern.FindAllStringSubmatch(page, -1) {
		ids[m[1]]++
	}
	for _, m := range htmlHrefPattern.FindAllStringSubmatch(page, -1) {
		if ids[m[1]] != 1 {
			t.Errorf("#%s resolves to %d targets", m[1], ids[m[1]])
		}
	}
	for _, f := range r.Findings {
		if ids[reviewAnchor("finding", f.ID)] != 1 || strings.Count(page, "<code>"+f.ID+"</code>") != 1 {
			t.Errorf("record %s: anchor %d, ID shown %d times", f.ID, ids[reviewAnchor("finding", f.ID)], strings.Count(page, "<code>"+f.ID+"</code>"))
		}
	}
	// The saved summary of the fold of the eleven records counts records
	// that are no longer its group: it stays on its own record, labelled
	// with the note that its counts are not current, as entry rows label it,
	// in HTML and text, and is no reason.
	saved := `<h4 data-saved-text>` + savedTextHead + `</h4><p class="where">` + template.HTMLEscapeString(savedTextNote) + `</p><p>Eleven routes build this query from request input.</p>`
	// Text writes the saved report's records as saved (Text itself
	// prepares a fresh scan).
	var savedText bytes.Buffer
	sr := originReport()
	sh, _ := analysis.BuildHomes(sr)
	sw := newHomeWords(sr, sh)
	(&textWriter{w: &savedText, r: sr, h: sh, words: sw, reg: newRegistered(sw)}).shared()
	if strings.Count(page, "Eleven routes") != 1 || strings.Count(card, saved) != 1 || strings.Count(savedText.String(), "Eleven routes") != 1 ||
		!strings.Contains(savedText.String(), "\n"+savedTextHead+": "+savedTextNote+"\nEleven routes build this query from request input.\nentry=r00 ") {
		t.Error("a saved summary whose counts do not hold is not on its record, labelled as not current")
	}
	// A record kept at its entry says why.
	words := homeNoteWords(analysis.NoteNoRange)
	if !strings.Contains(page, `<p class="where" data-home-note>`+template.HTMLEscapeString(words)+`</p>`) || !strings.Contains(text.String(), "note: "+words+"\n") {
		t.Error("the record without a range does not say why it stays at its entry")
	}
	// Start here: the item of rank 1, the card notify() whose SSRF the
	// function entry alone reaches; the eleven routes behind it are to
	// verify, and the link is the card's own anchor.
	start := startRowsOf(page)
	want := "Repair 1 · 1 Vulnerable, 2 Review · 1 affected entry · 11 additional routes to verify · notify() at lib/notify.js:18, 40"
	if len(start) == 0 || ids[start[0].Anchor] != 1 || start[0].Anchor != cardAnchor(notify.ID) || want != start[0].Words {
		t.Errorf("start here: %v", start)
	}
	// In text every record needs review: the setting group of three
	// members leads the investigation, and nothing is to repair.
	for _, want := range []string{"\nrepair problems: 0 (vulnerable=0 exposed=0 poor-practice=0)\n",
		"\nstart here: Investigate · rank 1 · 4 Review · App-wide settings · application at the scan root\n",
		" members=\"3 entries\" problems=4 vulnerable=0 exposed=0 poor-practice=0 review=4 protected=0 rank=1 impact=none\n"} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("text: want %q", want)
		}
	}
}

// rockReport is homePageReport whose eleven records of notify() line 40,
// one origin group, each give their own reason: three summaries name three
// models; two records have another title and validation; the first record's
// open question is its own; one record has a repair step more.
func rockReport() *analysis.AnalysisReport {
	r := homePageReport()
	for n := range 11 {
		f := &r.Findings[2*n+1]
		f.Title, f.Summary = "Request-chosen property names need review", fmt.Sprintf("The request chooses which properties of Model%d are written.", n%3)
		f.Validation, f.Protection, f.Uncertainty = "Validation is not recorded.", "No protection is recorded.", "Check each caller of notify()."
		f.Recommendations = analysis.Recommendation{Title: "Recommended changes", Actions: []string{"Allow only listed properties."}}
		switch n {
		case 0:
			f.Uncertainty = "The project does not call this function itself."
		case 3, 4:
			f.Title, f.Validation = "Request-field validation needs review", "A call receives request.text() before the sink, and that call is not a proven validator."
		case 6:
			f.Recommendations.Actions = append(f.Recommendations.Actions, "Bound the loop at Mail.php:23.")
		}
	}
	return r
}

// TestHomeOwnReasons (review pass 2): every record of one origin group gives
// its own reason, never its group's first record's. Each distinct text is
// printed once in the problem: a later reason leaves out a part an earlier
// reason prints and links to it; text writes each summary once.
func TestHomeOwnReasons(t *testing.T) {
	r := rockReport()
	page := renderSharedHTML(t, r)
	assertRebuilt(t, page, r)
	h, _ := analysis.BuildHomes(r)
	n40 := -1
	for p := range h.Problems {
		if pr := &h.Problems[p]; pr.StartLine == 40 && pr.Home.Kind == analysis.HomeCard {
			n40 = p
		}
	}
	if n40 < 0 || len(h.Problems[n40].Groups) != 1 {
		t.Fatalf("line 40 is not one origin group")
	}
	problem := page[strings.Index(page, `id="`+problemAnchor(&h.Problems[n40], n40)+`"`):]
	problem = problem[:strings.Index(problem, "</section>")]
	// Model0 to Model2, the title and validation of records 3 and 4, the
	// open question of the first record and the step of record 6: each once.
	for _, want := range []string{"Model0", "Model1", "Model2", "request.text() before the sink", "The project does not call this function itself.", "Bound the loop at Mail.php:23."} {
		if n := strings.Count(problem, want); n != 1 {
			t.Errorf("%q printed %d times in the problem", want, n)
		}
	}
	// Seven distinct reasons, one line each under it; the group's anchor
	// stands on the line of its first record.
	if strings.Count(problem, `<div class="reason"`) != 7 || strings.Count(problem, `<details class="evgroup"`) != 7 || !strings.Contains(problem, `id="`+reviewAnchor("group", reviewAnchor("finding", r.Findings[1].ID))+`"`) {
		t.Errorf("reasons %d, lines %d", strings.Count(problem, `<div class="reason"`), strings.Count(problem, `<details class="evgroup"`))
	}
	// The open question of the first record is in the reason of that record
	// only: no other record links to it.
	reasonOf := func(i int) string {
		art := problem[strings.Index(problem, `id="`+reviewAnchor("finding", r.Findings[i].ID)+`"`):]
		return regexp.MustCompile(`href="#([^"]+)" data-record-reason`).FindStringSubmatch(art[:strings.Index(art, "</article>")])[1]
	}
	for n := 1; n < 11; n++ {
		if reasonOf(2*n+1) == reasonOf(1) {
			t.Errorf("record %d links to the first record's reason", n)
		}
	}
	// Text: each record's own summary, each text once in the problem.
	var text bytes.Buffer
	hw := newHomeWords(r, h)
	tw := &textWriter{w: &text, r: r, h: h, words: hw, reg: newRegistered(hw)}
	tw.groups(&h.Problems[n40])
	for n := range 3 {
		if c := strings.Count(text.String(), fmt.Sprintf("properties of Model%d are written.", n)); c != 1 {
			t.Errorf("text writes the summary of Model%d %d times", n, c)
		}
	}
}

// TestHomePageStart (review pass 2, then 350 P1 and P2): "Start here" names
// the item of rank 1. A problem at a page that includes its file belongs to
// the page's owner entry, whatever entry opens the file directly, and counts
// that one entry; the entry that opens the file directly is still to verify
// there, named apart from the "additional" entries behind an item, of which
// an entry has none (review pass 1 of P2: the words read RankedHome.Direct,
// which the place that ranks the item sets). Text writes the same words.
func TestHomePageStart(t *testing.T) {
	digest := strings.Repeat("d", 64)
	file := func(name string) analysis.Evidence {
		return analysis.Evidence{SHA256: digest, Span: analysis.Span{File: name, StartLine: 1, EndLine: 20, StartByte: 0, EndByte: 500}}
	}
	r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, PresentationVersion: 7,
		Entries: []analysis.EntryPoint{
			testHTTPEntry(analysis.Route{ID: "page", Method: "GET", PathPattern: "/index.php", Registration: analysis.Span{File: "index.php", StartLine: 1}}),
			testHTTPEntry(analysis.Route{ID: "direct", Method: "GET", PathPattern: "/inc/lib.php", Registration: analysis.Span{File: "inc/lib.php", StartLine: 1}}),
		},
		Registrations: []analysis.EntryRegistration{{ID: "reg-page", EntryID: "page", Origin: file("index.php")}, {ID: "reg-direct", EntryID: "direct", Origin: file("inc/lib.php")}},
		Callables:     []analysis.Callable{{ID: "call-page", Definition: file("index.php")}, {ID: "call-direct", Definition: file("inc/lib.php")}},
		DispatchBindings: []analysis.DispatchBinding{{ID: "d-page", EntryID: "page", RegistrationID: "reg-page", CallableID: "call-page", Mechanism: "server_file_mapping"},
			{ID: "d-direct", EntryID: "direct", RegistrationID: "reg-direct", CallableID: "call-direct", Mechanism: "server_file_mapping"}},
	}
	for _, c := range []struct{ entry, status, kind string }{{"direct", "confirmed_vulnerability", "finding"}, {"page", "needs_review", "analysis"}} {
		u := analysis.CandidateUse{ID: "use-" + c.entry, EntryID: c.entry, InvocationContextID: "ctx-" + c.entry, Kind: "sql_query_candidate",
			Sink: analysis.Evidence{Kind: "operation", Text: "query($q)", SHA256: digest, Span: analysis.Span{File: "inc/lib.php", StartLine: 4, EndLine: 4, StartByte: 100, EndByte: 140}}}
		r.Uses = append(r.Uses, u)
		r.Findings = append(r.Findings, analysis.Finding{ID: "finding-" + u.ID, UseID: u.ID, EntryID: c.entry, Status: c.status, RecordType: c.kind,
			TypeIDs: []string{"sql-injection"}, Title: "Query", AssessmentState: "completed"})
	}
	r.SharedCode = analysis.SharedCode(r)
	page := renderSharedHTML(t, r)
	want := "Repair 1 · 1 Vulnerable · 1 affected route · 1 route opening the file directly to verify · GET /index.php"
	start := startRowsOf(page)
	if len(start) != 1 || start[0].Words != want || start[0].Anchor != reviewAnchor("entry", "page") {
		t.Errorf("start here: %v", start)
	}
	// Text writes the same words.
	h, _ := analysis.BuildHomes(r)
	if got := newHomeWords(r, h).startWords(h.First()); got != want {
		t.Errorf("text start here: %q", got)
	}
}

// TestMixedExposureCounts is 350.7 for the page, with the example of section
// 4: entry A holds an exposure and a poor practice and entry B a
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
