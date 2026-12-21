package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// impactReport is a report of n routes r00… and the browser entries named,
// with no record yet.
func impactReport(n int, browsers ...string) *analysis.AnalysisReport {
	r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, PresentationVersion: 7,
		Functions: []analysis.EnclosingFunction{{ID: "fn-shared", Name: "shared"}, {ID: "fn-other", Name: "other"}}}
	for k := range n {
		id := fmt.Sprintf("r%02d", k)
		r.Entries = append(r.Entries, testHTTPEntry(analysis.Route{ID: id, Method: "GET", PathPattern: "/" + id,
			Registration: analysis.Span{File: "routes/" + id + ".js", StartLine: 1}}))
	}
	for _, id := range browsers {
		r.Entries = append(r.Entries, analysis.EntryPoint{ID: id, Kind: "browser", Name: "click #" + id,
			Browser:  &analysis.BrowserEntryMetadata{Category: "dom_event", Event: "click", Target: "#" + id},
			Location: analysis.Evidence{Span: analysis.Span{File: "web/" + id + ".js", StartLine: 1}}})
	}
	return r
}

// impactRecord adds one record of an operation at a line of a file, in a
// function or none. Records of one line of one file at several entries are
// one shared place.
func impactRecord(r *analysis.AnalysisReport, entry, file string, line int, fn, status string) {
	u := analysis.CandidateUse{ID: fmt.Sprintf("use-%03d", len(r.Uses)), EntryID: entry, InvocationContextID: "ctx-" + entry, Kind: "sql_query_candidate", FunctionID: fn,
		Sink: analysis.Evidence{Kind: "operation", Text: "run(" + file + ")", SHA256: homeTestDigest,
			Span: analysis.Span{File: file, StartLine: line, EndLine: line, StartByte: 10 * line, EndByte: 10*line + 5}}}
	_, kind, _ := scanmeaning.FinalStatus(status)
	r.Uses = append(r.Uses, u)
	r.Findings = append(r.Findings, analysis.Finding{ID: "finding-" + u.ID, UseID: u.ID, EntryID: entry, Status: status, RecordType: kind,
		TypeIDs: []string{"sql-injection"}, Title: "Record " + u.ID, AssessmentState: "completed"})
}

func routeIDs(from, to int) []string {
	var ids []string
	for k := from; k < to; k++ {
		ids = append(ids, fmt.Sprintf("r%02d", k))
	}
	return ids
}

// tenRoutes is the example of 350.26: ten routes reach one problem of a
// shared function, and route r00 holds two problems of its own. shared is
// the status of the shared problem, local that of the two others.
func tenRoutes(shared, local string) *analysis.AnalysisReport {
	r := impactReport(10)
	for _, id := range routeIDs(0, 10) {
		impactRecord(r, id, "lib/shared.js", 5, "fn-shared", shared)
	}
	impactRecord(r, "r00", "routes/r00.js", 20, "", local)
	impactRecord(r, "r00", "routes/r00.js", 30, "", local)
	r.SharedCode = analysis.SharedCode(r)
	return r
}

// impactCases are the cases of the design check of 350 P with the item that
// ranks first: its kind, its entry or (for a card or setting) "", its
// impact (-1 for null) and the words of "Start here" ("" for no link).
func impactCases() []struct {
	name   string
	r      *analysis.AnalysisReport
	kind   string
	id     string
	impact int
	words  string
} {
	exposed, vulnerable := "confirmed_data_exposure", "confirmed_vulnerability"
	sameFunction := impactReport(9)
	for _, id := range routeIDs(0, 6) {
		impactRecord(sameFunction, id, "lib/shared.js", 5, "fn-shared", vulnerable)
	}
	for _, id := range routeIDs(3, 9) {
		impactRecord(sameFunction, id, "lib/shared.js", 9, "fn-shared", vulnerable)
	}
	sameFunction.SharedCode = analysis.SharedCode(sameFunction)

	mixed := impactReport(2)
	impactRecord(mixed, "r00", "lib/shared.js", 5, "fn-shared", exposed)
	impactRecord(mixed, "r00", "lib/shared.js", 5, "fn-shared", "poor_practice")
	impactRecord(mixed, "r01", "lib/shared.js", 5, "fn-shared", vulnerable)
	mixed.SharedCode = analysis.SharedCode(mixed)

	// A setting whose application is not listed: its reach is not
	// recorded. It ranks after the route repair of its priority and before
	// every Review.
	unknown := impactReport(3)
	impactRecord(unknown, "r00", "config/app.yml", 1, "", "poor_practice")
	u := &unknown.Uses[len(unknown.Uses)-1]
	u.Kind, u.Configuration = "configuration_candidate", &analysis.ConfigurationFacts{Check: "debug_enabled", Scope: "project"}
	u.SettingScope = &analysis.SettingScope{Kind: analysis.SettingApplication, ApplicationID: "unlisted"}
	unknown.Findings[len(unknown.Findings)-1].TypeIDs = []string{"insecure-configuration"}
	impactRecord(unknown, "r01", "routes/r01.js", 7, "", "poor_practice")
	for _, id := range routeIDs(0, 3) {
		impactRecord(unknown, id, "lib/wide.js", 3, "", "needs_review")
	}
	unknown.SharedCode = analysis.SharedCode(unknown)

	// The same setting with nothing else to repair: it leads, and the link
	// says that its reach is not recorded.
	alone := impactReport(2)
	impactRecord(alone, "r00", "config/app.yml", 1, "", "poor_practice")
	a := &alone.Uses[len(alone.Uses)-1]
	a.Kind, a.Configuration = "configuration_candidate", &analysis.ConfigurationFacts{Check: "debug_enabled", Scope: "project"}
	a.SettingScope = &analysis.SettingScope{Kind: analysis.SettingApplication, ApplicationID: "unlisted"}
	alone.Findings[len(alone.Findings)-1].TypeIDs = []string{"insecure-configuration"}
	for _, id := range routeIDs(0, 2) {
		impactRecord(alone, id, "lib/wide.js", 3, "", "needs_review")
	}
	alone.SharedCode = analysis.SharedCode(alone)

	// One Exposed caller and ten Protected callers of one place, and two
	// Vulnerable callers of another: impact 2 wins the tie of priority.
	one := impactReport(13, "b1")
	impactRecord(one, "r00", "lib/one.js", 4, "", exposed)
	for _, id := range routeIDs(1, 11) {
		impactRecord(one, id, "lib/one.js", 4, "", "protected_for_claim")
	}
	impactRecord(one, "r11", "lib/two.js", 4, "", vulnerable)
	impactRecord(one, "b1", "lib/two.js", 4, "", vulnerable)
	one.SharedCode = analysis.SharedCode(one)

	review := impactReport(4)
	for _, id := range routeIDs(0, 4) {
		impactRecord(review, id, "lib/wide.js", 3, "", "needs_review")
	}
	impactRecord(review, "r00", "routes/r00.js", 9, "", "needs_review")
	review.SharedCode = analysis.SharedCode(review)

	// More distinct entries at equal priority win over the order of kinds:
	// the card of three affected routes before the setting group of two.
	wider := impactReport(3)
	wider.Applications = []analysis.Application{{ID: "app1", Root: ".", EntryIDs: []string{"r00", "r01"}}}
	impactRecord(wider, "r00", "config/app.yml", 1, "", "poor_practice")
	w := &wider.Uses[len(wider.Uses)-1]
	w.Kind, w.Configuration = "configuration_candidate", &analysis.ConfigurationFacts{Check: "debug_enabled", Scope: "project"}
	w.SettingScope = &analysis.SettingScope{Kind: analysis.SettingApplication, ApplicationID: "app1"}
	wider.Findings[len(wider.Findings)-1].TypeIDs = []string{"insecure-configuration"}
	for _, id := range routeIDs(0, 3) {
		impactRecord(wider, id, "lib/wide.js", 3, "", "poor_practice")
	}
	wider.SharedCode = analysis.SharedCode(wider)

	empty := impactReport(2)
	impactRecord(empty, "r00", "lib/safe.js", 3, "", "protected_for_claim")
	impactRecord(empty, "r01", "lib/safe.js", 3, "", "protected_for_claim")
	empty.SharedCode = analysis.SharedCode(empty)

	return []struct {
		name   string
		r      *analysis.AnalysisReport
		kind   string
		id     string
		impact int
		words  string
	}{
		{"ten routes", tenRoutes(exposed, vulnerable), scanmeaning.HomeCard, "", 10, "Repair 1 · 1 Exposed · 10 affected routes · shared() at lib/shared.js:5"},
		{"ten routes reversed", tenRoutes(vulnerable, exposed), scanmeaning.HomeCard, "", 10, "Repair 1 · 1 Vulnerable · 10 affected routes · shared() at lib/shared.js:5"},
		// The impact is the union of the callers of both lines, not the sum.
		{"same function", sameFunction, scanmeaning.HomeCard, "", 9, "Repair 1 · 2 Vulnerable · 9 affected routes · shared() at lib/shared.js:5, 9"},
		{"mixed", mixed, scanmeaning.HomeCard, "", 2, "Repair 1 · 1 Vulnerable · 2 affected routes · shared() at lib/shared.js:5"},
		{"unknown reach", unknown, scanmeaning.HomeRoute, "r01", 1, "Repair 1 · 1 Poor practice · 1 affected route · GET /r01"},
		{"unknown reach alone", alone, scanmeaning.HomeSetting, "", -1, "Repair 1 · 1 Poor practice · reach not recorded · App-wide settings · application not identified"},
		// A browser caller is an entry, not a route.
		{"one affected", one, scanmeaning.HomeCard, "", 2, "Repair 1 · 1 Vulnerable · 2 affected entries · run(lib/two.js) at lib/two.js:4"},
		{"review only", review, scanmeaning.HomeCard, "", -1, "Investigate · rank 1 · 1 Review · run(lib/wide.js) at lib/wide.js:3"},
		{"wider card", wider, scanmeaning.HomeCard, "", 3, "Repair 1 · 1 Poor practice · 3 affected routes · run(lib/wide.js) at lib/wide.js:3"},
		{"empty", empty, "", "", -1, ""},
	}
}

var startRowPattern = regexp.MustCompile(`<a class="start-row" data-review-link href="#([^"]+)" data-start-rank="(\d+)" title="([^"]+)">`)

// startRow is one row of the Start here panel: its anchor, rank and words.
type startRow struct {
	Anchor string
	Rank   int
	Words  string
}

// startRowsOf reads the rows of the Start here panel of a page.
func startRowsOf(page string) []startRow {
	var out []startRow
	for _, m := range startRowPattern.FindAllStringSubmatch(page, -1) {
		n, _ := strconv.Atoi(m[2])
		out = append(out, startRow{m[1], n, html.UnescapeString(m[3])})
	}
	return out
}

// TestStartHereImpact is 350.29 (T10, T13), the rank part of P1 and the
// page part of P2: on every case the first row of the Start here panel, its
// anchor and the text's line name the item of rank 1, by the item's own
// anchor, never a row's position; the rank and impact on the row of that
// item agree, and a repair's row carries its rank label. The panel lists the
// first two repairs in rank order, or with no repair the investigation of
// rank 1 alone. A browser caller makes "entries".
func TestStartHereImpact(t *testing.T) {
	for _, tc := range impactCases() {
		t.Run(tc.name, func(t *testing.T) {
			h, err := analysis.BuildHomes(tc.r)
			if err != nil {
				t.Fatal(err)
			}
			first := h.First()
			p, err := PrepareSaved(tc.r)
			if err != nil {
				t.Fatal(err)
			}
			var page, text bytes.Buffer
			if err := HTMLPrepared(&page, p, nil); err != nil {
				t.Fatal(err)
			}
			TextPrepared(&text, p)
			rows := startRowsOf(page.String())
			if tc.kind == "" {
				if first != nil || len(rows) != 0 || strings.Contains(page.String(), `id="start-here"`) || strings.Contains(text.String(), "\nstart here:") {
					t.Fatalf("nothing to repair or investigate, yet Start here is %v %v", first, rows)
				}
				return
			}
			repairs := 0
			for _, it := range h.Repair {
				if scanmeaning.TierOf(it.Worst) == scanmeaning.TierRepair {
					repairs++
				}
			}
			if want := min(repairs, 2); len(rows) != max(want, 1) {
				t.Errorf("the panel has %d rows, want %d", len(rows), max(want, 1))
			}
			for n, row := range rows {
				if row.Rank != n+1 || row.Words != newHomeWords(tc.r, h).startWords(&h.Repair[n]) {
					t.Errorf("row %d is %+v", n, row)
				}
			}
			if first == nil || first.Rank != 1 || first.Kind != tc.kind || tc.id != "" && first.ID != tc.id {
				t.Fatalf("rank 1 is %+v, want a %s %s", first, tc.kind, tc.id)
			}
			if impact := -1; first.Impact != nil && *first.Impact != tc.impact || first.Impact == nil && impact != tc.impact {
				t.Errorf("impact %v, want %d", first.Impact, tc.impact)
			}
			anchor := reviewAnchor("entry", first.ID)
			switch first.Kind {
			case scanmeaning.HomeCard:
				anchor = cardAnchor(first.ID)
			case scanmeaning.HomeSetting:
				anchor = settingGroupAnchor(h.SettingOf(first.ID))
			}
			if len(rows) == 0 || rows[0].Anchor != anchor || rows[0].Words != tc.words || !strings.Contains(page.String(), ` id="`+anchor+`"`) {
				t.Errorf("start here %v, want #%s %q", rows, anchor, tc.words)
			}
			// A repair's row says its rank and reach, without its place.
			label := strings.TrimSuffix(tc.words, " · "+newHomeWords(tc.r, h).itemPlace(first))
			if has := strings.Contains(page.String(), `<small class="rank-label">`+template.HTMLEscapeString(label)+`</small>`) ||
				strings.Contains(page.String(), `<p class="repair-line">`+template.HTMLEscapeString(label)+`</p>`); has != strings.HasPrefix(tc.words, "Repair ") {
				t.Errorf("rank label %q shown %v", label, has)
			}
			if !strings.Contains(text.String(), "\nstart here: "+tc.words+"\n") {
				t.Errorf("the text does not start with %q", tc.words)
			}
			// Text says the impact of rank 1: its number, "unknown" for a
			// repair whose reach is not recorded, "none" without repair work.
			impact := "none"
			if tc.impact >= 0 {
				impact = fmt.Sprint(tc.impact)
			} else if strings.HasPrefix(tc.words, "Repair ") {
				impact = "unknown"
			}
			if want := " rank=1 impact=" + impact + "\n"; strings.Count(text.String(), want) != 1 {
				t.Errorf("the text does not say %q once", want)
			}
			// The row of rank 1 carries its rank and impact.
			row := regexp.MustCompile(` id="` + regexp.QuoteMeta(anchor) + `"[^>]*>`).FindString(page.String())
			if !strings.Contains(row, ` data-repair-rank="1"`) || (first.Impact != nil) != strings.Contains(row, fmt.Sprintf(` data-impact-entries="%d"`, tc.impact)) {
				t.Errorf("the row of rank 1 is %s", row)
			}
		})
	}
}

// TestRepairImpactOrder holds the rest of each case's sequence: the second
// item of the ten routes, the unknown reach after the known one and before
// Review, and the card with one affected entry after the card with two.
func TestRepairImpactOrder(t *testing.T) {
	cases := map[string][]string{
		"ten routes":          {"card · 10", "route r00 · 1"},
		"ten routes reversed": {"card · 10", "route r00 · 1"},
		"same function":       {"card · 9"},
		"mixed":               {"card · 2"},
		"unknown reach":       {"route r01 · 1", "setting · null", "card · null"},
		"unknown reach alone": {"setting · null", "card · null"},
		"one affected":        {"card · 2", "card · 1"},
		"review only":         {"card · null", "route r00 · null"},
		"wider card":          {"card · 3", "setting · 2"},
		"empty":               {"card · null"},
	}
	for _, tc := range impactCases() {
		h, err := analysis.BuildHomes(tc.r)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for n, it := range h.Repair {
			if it.Rank != n+1 {
				t.Errorf("%s: item %d has the rank %d", tc.name, n, it.Rank)
			}
			words := it.Kind
			if it.Kind == scanmeaning.HomeRoute {
				words += " " + it.ID
			}
			impact := "null"
			if it.Impact != nil {
				impact = fmt.Sprint(*it.Impact)
			}
			got = append(got, words+" · "+impact)
		}
		if want := cases[tc.name]; strings.Join(got, "; ") != strings.Join(want, "; ") {
			t.Errorf("%s: the sequence is %q, want %q", tc.name, got, want)
		}
	}
	// One affected entry of eleven callers: the card names the ten others to
	// verify.
	h, _ := analysis.BuildHomes(impactCases()[6].r)
	r := impactCases()[6].r
	if got := newHomeWords(r, h).startWords(&h.Repair[1]); got != "Repair 2 · 1 Exposed · 1 affected route · 10 additional routes to verify · run(lib/one.js) at lib/one.js:4" {
		t.Errorf("the card of one affected entry: %q", got)
	}
}

// TestSharedImpactOnce is 350.26 for the page and SARIF: the ten-route
// example, both ways round, gives three problems, twelve records, three
// SARIF errors and one link to the shared problem from each route; the card
// ranks first with impact 10 and route r00 second with impact 1.
func TestSharedImpactOnce(t *testing.T) {
	for _, r := range []*analysis.AnalysisReport{tenRoutes("confirmed_data_exposure", "confirmed_vulnerability"), tenRoutes("confirmed_vulnerability", "confirmed_data_exposure")} {
		p, err := PrepareSaved(r)
		if err != nil {
			t.Fatal(err)
		}
		h := p.Homes
		if len(h.Problems) != 3 || len(r.Findings) != 12 || len(h.Cards) != 1 {
			t.Fatalf("%d problems, %d records, %d cards", len(h.Problems), len(r.Findings), len(h.Cards))
		}
		raw, _ := json.Marshal(SARIFPrepared(p))
		var log struct {
			Runs []struct {
				Results []struct{ Level string }
			}
		}
		if err := json.Unmarshal(raw, &log); err != nil {
			t.Fatal(err)
		}
		errors := 0
		for _, res := range log.Runs[0].Results {
			if res.Level == "error" {
				errors++
			}
		}
		if errors != 3 || len(log.Runs[0].Results) != 3 {
			t.Errorf("SARIF has %d results, %d errors", len(log.Runs[0].Results), errors)
		}
		card, route := h.RankOf(scanmeaning.HomeCard, h.Cards[0].ID), h.RankOf(scanmeaning.HomeRoute, "r00")
		if card.Rank != 1 || *card.Impact != 10 || route.Rank != 2 || *route.Impact != 1 || len(h.Repair) != 2 {
			t.Errorf("card %+v, route %+v, %d items", card, route, len(h.Repair))
		}
		var page bytes.Buffer
		if err := HTMLPrepared(&page, p, nil); err != nil {
			t.Fatal(err)
		}
		html := page.String()
		rows := regexp.MustCompile(`<details class="entry" id="[^"]*" data-entry-id="(r\d\d)"`).FindAllStringSubmatchIndex(html, -1)
		if len(rows) != 10 {
			t.Fatalf("%d entry rows", len(rows))
		}
		for n, m := range rows {
			end := len(html)
			if n+1 < len(rows) {
				end = rows[n+1][0]
			}
			row := html[m[0]:end]
			if c := strings.Count(row, `<p class="elsewhere">`); c != 1 || !strings.Contains(row, ` data-elsewhere="1"`) {
				t.Errorf("route %s links %d times to the shared problem", html[m[2]:m[3]], c)
			}
		}
	}
}
