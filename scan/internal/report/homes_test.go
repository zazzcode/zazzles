package report

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

var homeTestDigest = strings.Repeat("c", 64)

// homePageReport is a saved report with every kind of home: 12 routes, a
// function entry and two browser entries with one label; notify() reached
// by 11 routes and the function entry at two lines; a query with a
// Confirmed and a Protected caller; a place every caller of which is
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
		kind := map[string]string{"confirmed_vulnerability": "finding", "poor_practice": "finding", "protected_for_claim": "protection"}[status]
		if kind == "" {
			kind = "analysis"
		}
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
	figurePattern = regexp.MustCompile(`data-figure="([a-z]+)">(\d+)<`)
	rowCounts     = regexp.MustCompile(`data-findings="(\d+)" data-review="(\d+)"`)
)

// partCounts sums the Findings and Review columns of the rows that match a
// row's opening pattern in one part of the page.
func partCounts(t *testing.T, part string, row *regexp.Regexp) int {
	t.Helper()
	sum := 0
	for _, m := range row.FindAllString(part, -1) {
		c := rowCounts.FindStringSubmatch(m)
		if c == nil {
			t.Fatalf("row without counts: %s", m)
		}
		f, _ := strconv.Atoi(c[1])
		r, _ := strconv.Atoi(c[2])
		sum += f + r
	}
	return sum
}

// TestHomeTotalsAddUpPage (03.16): the Findings and Review columns of each
// part sum to its figure, and the figures to the total; the entry with four
// application settings and three shared problems shows 7 elsewhere; the
// parts have one
// eight-column header pattern.
func TestHomeTotalsAddUpPage(t *testing.T) {
	r := homePageReport()
	page := renderSharedHTML(t, r)
	figures := map[string]int{}
	for _, m := range figurePattern.FindAllStringSubmatch(page, -1) {
		figures[m[1]], _ = strconv.Atoi(m[2])
	}
	settings := page[strings.Index(page, `id="settings"`):strings.Index(page, `<section class="part shared-code"`)]
	shared := page[strings.Index(page, `<section class="part shared-code"`):strings.Index(page, "<h2>Server / API entries</h2>")]
	entries := page[strings.Index(page, "<h2>Server / API entries</h2>"):]
	got := map[string]int{
		"settings": partCounts(t, settings, regexp.MustCompile(`<details class="entry setting"[^>]*>`)),
		"shared":   partCounts(t, shared, regexp.MustCompile(`<div class="place"[^>]*>`)),
		"single":   partCounts(t, entries, regexp.MustCompile(`<details class="entry" id="review-entry-[^>]*>`)),
	}
	for part, n := range got {
		if figures[part] != n {
			t.Errorf("%s: figure %d, columns %d", part, figures[part], n)
		}
	}
	if figures["problems"] != figures["settings"]+figures["shared"]+figures["single"] || figures["settings"] != 4 || figures["shared"] != 6 || figures["single"] != 1 {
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
	if strings.Count(page, `<div class="grid-head"`) != 4 || strings.Count(page, ">Shown elsewhere<") != 2 || strings.Count(page, ">Entries behind it<") != 2 {
		t.Fatal("the four tables do not share one header pattern")
	}
}

// TestHomesOutputs (03.7): the figures of the page and the text are equal,
// and the notices of selected entries, selected families and a report
// without function rows appear in both.
func TestHomesOutputs(t *testing.T) {
	r := homePageReport()
	page := renderSharedHTML(t, r)
	var text bytes.Buffer
	Text(&text, homePageReport())
	figures := map[string]string{}
	for _, m := range figurePattern.FindAllStringSubmatch(page, -1) {
		figures[m[1]] = m[2]
	}
	want := fmt.Sprintf("problems to check: %s (settings %s, shared code %s at ", figures["problems"], figures["settings"], figures["shared"])
	if !strings.Contains(text.String(), want) || !strings.Contains(text.String(), ", single entries "+figures["single"]+") ") {
		t.Fatalf("text %q, want %q", firstLine(text.String(), "problems to check:"), want)
	}
	cards := strings.Count(page, `<div class="place" id=`)
	if !strings.Contains(text.String(), fmt.Sprintf(" on %d cards ", cards)) || strings.Count(text.String(), "\nplace ") != cards {
		t.Fatalf("text cards differ from the page's %d", cards)
	}
	own := 0
	for _, m := range regexp.MustCompile(`(?m)^  own: findings=(\d+) review=(\d+)`).FindAllStringSubmatch(text.String(), -1) {
		f, _ := strconv.Atoi(m[1])
		rv, _ := strconv.Atoi(m[2])
		own += f + rv
	}
	if strconv.Itoa(own) != figures["single"] {
		t.Fatalf("text entries own %d, page %s", own, figures["single"])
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
		"<h4>All 12 entries behind this place · 11 routes · 1 function entry</h4>"} {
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

// TestHomeOutputParity (03.10): the regenerated page, the saved page and the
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
				end = strings.Index(page, "<h2>Server / API entries</h2>")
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
	if err := HTMLStandaloneSaved(&standalone, homePageReport()); err != nil {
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

// TestHomeProtectedCallerPage (03.18): the query with a Confirmed and a
// Protected caller counts once in Findings, its problem line names both
// outcomes, each caller keeps its own result; the place whose callers are
// all Protected counts in Protected only, so the filter can hide it.
func TestHomeProtectedCallerPage(t *testing.T) {
	page := renderSharedHTML(t, homePageReport())
	if !strings.Contains(page, `data-label="call(lib/q.js)" data-findings="1" data-review="0" data-protected="0"`) {
		t.Fatalf("the query does not count once in Findings")
	}
	for _, want := range []string{`<span class="pill s-confirmed_vulnerability">Confirmed · 1 route</span>`, `<span class="pill s-protected_for_claim">Protected · 1 route</span>`,
		`<span class="pill s-protected_for_claim">Protected</span>`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s", want)
		}
	}
	if !strings.Contains(page, `data-label="call(lib/safe.js)" data-findings="0" data-review="0" data-protected="1"`) {
		t.Fatal("the place whose callers are all Protected is not counted in Protected only")
	}
	if strings.Contains(page, "one repair is enough") || strings.Contains(page, "repair is enough for") {
		t.Fatal("a sentence says one repair is enough")
	}
}
