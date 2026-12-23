package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// sixOutcomeReport has every outcome in every part of the page: a setting
// for each of the first four, a shared operation with one caller for each
// outcome, a browser entry, and an entry with records of its own.
func sixOutcomeReport() *analysis.AnalysisReport {
	r := homePageReport()
	settings := []string{"confirmed_vulnerability", "confirmed_data_exposure", "poor_practice", "needs_review"}
	for i := range r.Findings {
		f := &r.Findings[i]
		if r.Uses[i].Configuration != nil && len(settings) > 0 {
			f.Status = settings[0]
			_, f.RecordType, _ = scanmeaning.FinalStatus(f.Status)
			settings = settings[1:]
		}
	}
	sink := analysis.Evidence{Kind: "operation", Text: "audit(token)", SHA256: homeTestDigest,
		Span: analysis.Span{File: "lib/audit.js", StartLine: 7, EndLine: 7, StartByte: 70, EndByte: 82}}
	for n, status := range scanmeaning.FinalStatuses() {
		id, entry := fmt.Sprintf("use-audit-%d", n), fmt.Sprintf("r%02d", n%8)
		_, kind, _ := scanmeaning.FinalStatus(status)
		r.Uses = append(r.Uses, analysis.CandidateUse{ID: id, EntryID: entry, InvocationContextID: "ctx-" + entry, Kind: "log_sink_candidate", Sink: sink})
		r.Findings = append(r.Findings, analysis.Finding{ID: "finding-" + id, UseID: id, EntryID: entry, Status: status, RecordType: kind,
			TypeIDs: []string{"sensitive-data-logging"}, Title: "Token in the audit log", AssessmentState: "completed"})
	}
	ownRecords(r, "r06", map[string]int{"confirmed_vulnerability": 1, "confirmed_data_exposure": 2, "poor_practice": 1, "needs_review": 1, "protected_for_claim": 1, "not_applicable": 1})
	r.SharedCode = analysis.SharedCode(r)
	return r
}

// shortLabels are the words of an earlier build in one text a person reads:
// "Confirmed" without what is confirmed, and "Not Applicable" in capitals.
// Prose keeps the lower-case word ("a confirmed SSRF").
func shortLabels(text string) []string {
	var out []string
	for rest := text; ; {
		at := strings.Index(rest, "Confirmed")
		if at < 0 {
			break
		}
		rest = rest[at+len("Confirmed"):]
		if !strings.HasPrefix(rest, " vulnerability") && !strings.HasPrefix(rest, " data exposure") {
			out = append(out, "Confirmed"+rest[:min(len(rest), 20)])
		}
	}
	if strings.Contains(text, "Not Applicable") {
		out = append(out, "Not Applicable")
	}
	return out
}

// pageTexts are the texts of a page that a person reads or hears: the text
// between two tags, and the names and titles in attributes. The style and the
// script are no text; the script's own words are read in its tests.
func pageTexts(page string) []string {
	page = regexp.MustCompile(`(?s)<style>.*?</style>|<script>.*?</script>`).ReplaceAllString(page, "")
	var out []string
	for _, m := range regexp.MustCompile(`(?:aria-label|title)="([^"]*)"|>([^<]+)`).FindAllStringSubmatch(page, -1) {
		if text := strings.TrimSpace(html.UnescapeString(m[1] + m[2])); text != "" {
			out = append(out, text)
		}
	}
	return out
}

// TestNoShortLabels is 350.10 for what a person reads in the page, the text
// output, the console line and SARIF: no "Confirmed" alone, no "Not
// Applicable", no Findings column, and no column word where a result stands.
// Raw statuses (confirmed_vulnerability) are wire names and stay.
func TestNoShortLabels(t *testing.T) {
	for name, r := range map[string]*analysis.AnalysisReport{"six outcomes": sixOutcomeReport(), "cards capture": readCardsCapture(t)} {
		prepared, err := PrepareSaved(r)
		if err != nil {
			t.Fatal(err)
		}
		var page, text, console bytes.Buffer
		if err := HTMLPrepared(&page, prepared, nil); err != nil {
			t.Fatal(err)
		}
		TextPrepared(&text, prepared)
		SharedCodeConsoleLinePrepared(&console, prepared)
		var sarif bytes.Buffer
		enc := json.NewEncoder(&sarif)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(SARIF(r)); err != nil {
			t.Fatal(err)
		}
		read := map[string][]string{"page": pageTexts(page.String()), "text": strings.Split(text.String(), "\n"),
			"console": strings.Split(console.String(), "\n"), "SARIF": {sarif.String()}, "script": {sortSource}}
		for where, texts := range read {
			for _, s := range texts {
				if short := shortLabels(s); short != nil {
					t.Errorf("%s, %s: %q in %.200q", name, where, short, s)
				}
			}
		}
		for _, head := range regexp.MustCompile(`(?s)<div class="grid-head"[^>]*>(.*?)</div>`).FindAllStringSubmatch(page.String(), -1) {
			if slices.Contains(pageTexts(">"+head[1]), "Findings") {
				t.Errorf("%s: a header has a Findings column: %s", name, head[1])
			}
		}
		if name != "six outcomes" {
			continue
		}
		// Every outcome by its result word on a chip of the shared problem,
		// in a caller's result, in text and in the SARIF message.
		for _, o := range scanmeaning.Outcomes() {
			status := outcomeStatus(o)
			for where, want := range map[string]string{
				"page: chip":     fmt.Sprintf(`<span class="pill s-%s">%s · `, status, o.Words()),
				"page: caller":   fmt.Sprintf(`<span class="pill s-%s">%s</span>`, status, o.Words()),
				"page: summary":  " " + o.Column() + "</span>",
				"text: outcomes": o.Words() + " · ",
				"text: caller":   "Sensitive Data Logging: " + o.Words(),
				"SARIF: members": o.Words() + " on GET /r0",
			} {
				got := map[string]string{"page": page.String(), "text": text.String(), "SARIF": sarif.String()}[strings.Split(where, ":")[0]]
				if !strings.Contains(got, want) {
					t.Errorf("%s lacks %q", where, want)
				}
			}
		}
		for _, o := range scanmeaning.Outcomes() {
			if !strings.Contains(sortSource, "'"+o.Column()+"'") {
				t.Errorf("the script does not name the column %q", o.Column())
			}
		}
		for _, want := range []string{`<span class="pill s-confirmed_vulnerability">Confirmed vulnerability</span> <span class="also">also Exposed</span> Sensitive Data Logging · affects`,
			`<span class="pill s-confirmed_vulnerability">Sensitive Data Logging · Vulnerable</span>`,
			`<span class="badge finding status-confirmed_data_exposure">Confirmed data exposure · static analysis</span>`,
			`<span class="badge status-confirmed_data_exposure">Confirmed data exposure · static analysis</span>`,
			">Exposed: 1 record</span>", "> Show Not applicable results<"} {
			if !strings.Contains(page.String(), want) {
				t.Errorf("the page lacks %q", want)
			}
		}
	}
}

// TestNoteNamesSixResults: the note under the title says what each of the six
// results asks for, in column order, also when no record is Not applicable,
// and what an exposure does not say.
func TestNoteNamesSixResults(t *testing.T) {
	page := renderSharedHTML(t, homePageReport())
	at := strings.Index(page, `<div class="note" id="results-note">`)
	if at < 0 {
		t.Fatal("no note")
	}
	note := page[at : at+strings.Index(page[at:], "</div>")]
	last := 0
	for _, o := range scanmeaning.Outcomes() {
		n := strings.Index(note, "<strong>"+o.Column()+"</strong>:")
		if n <= last {
			t.Errorf("the note does not explain %s in column order", o.Column())
		}
		last = n
	}
	for _, want := range []string{"a confirmed vulnerability", "a confirmed data exposure", "not that production ran the path or that anyone read the data", "No findings reported does not mean an entry is safe."} {
		if !strings.Contains(note, want) {
			t.Errorf("the note lacks %q", want)
		}
	}
}

// rootColors are the color variables of :root.
func rootColors(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, m := range regexp.MustCompile(`(--[a-z-]+):(#[0-9a-f]{6})`).FindAllStringSubmatch(htmlSource, -1) {
		out[m[1]] = m[2]
	}
	return out
}

// contrast is the WCAG contrast of two colors.
func contrast(t *testing.T, a, b string) float64 {
	t.Helper()
	light := func(hex string) float64 {
		sum := 0.0
		for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
			n, err := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
			if err != nil {
				t.Fatal(err)
			}
			c := float64(n) / 255
			if c <= 0.04045 {
				c /= 12.92
			} else {
				c = math.Pow((c+0.055)/1.055, 2.4)
			}
			sum += weight * c
		}
		return sum
	}
	x, y := light(a), light(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// TestExposedStyle: an exposure has chip colors of its own for its badge, its
// type pill and its chips, after the rule that colors every repair badge as
// poor practice, and every chip keeps a contrast of 4.5 to 1.
func TestExposedStyle(t *testing.T) {
	colors := rootColors(t)
	for name, want := range map[string]string{"bg": "#fff0f7", "line": "#e6afce", "ink": "#922060"} {
		if got := colors["--chip-exposed-"+name]; got != want {
			t.Errorf("--chip-exposed-%s is %q, want %q", name, got, want)
		}
	}
	for _, chip := range []string{"confirmed", "exposed", "poor", "review", "protected", "na", "model"} {
		ink, bg := colors["--chip-"+chip+"-ink"], colors["--chip-"+chip+"-bg"]
		if ink == "" || bg == "" {
			t.Errorf("the chip %s has no colors", chip)
			continue
		}
		if c := contrast(t, ink, bg); c < 4.5 {
			t.Errorf("the chip %s has a contrast of %.2f", chip, c)
		}
	}
	rule := strings.Index(htmlSource, ".badge.status-confirmed_data_exposure,.type-pill.confirmed-data-exposure,.pill.s-confirmed_data_exposure{background:var(--chip-exposed-bg);border-color:var(--chip-exposed-line);color:var(--chip-exposed-ink)}")
	if finding, pill := strings.Index(htmlSource, ".badge.finding,"), strings.Index(htmlSource, ".pill{"); rule < 0 || finding < 0 || rule < finding || rule < pill {
		t.Errorf("the exposed rule stands at %d, the repair badge at %d, the pill at %d", rule, finding, pill)
	}
}

// markStyle is the style of an element with the given classes outside print
// and narrow screens: the declarations of every rule whose selector is only
// classes of the element, a rule of more classes over one of fewer, and a
// later rule over an earlier one.
func markStyle(classes ...string) map[string]string {
	sheet := htmlSource[strings.Index(htmlSource, "<style>"):strings.Index(htmlSource, "</style>")]
	sheet = regexp.MustCompile(`@media[^{]*\{(?:[^{}]*\{[^{}]*\})*\}`).ReplaceAllString(sheet, "")
	out, weight := map[string]string{}, map[string]int{}
	for _, rule := range regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`).FindAllStringSubmatch(sheet, -1) {
		for _, selector := range strings.Split(rule[1], ",") {
			selector = strings.TrimSpace(selector)
			if !regexp.MustCompile(`^(\.[A-Za-z0-9_-]+)+$`).MatchString(selector) {
				continue
			}
			names := strings.Split(selector[1:], ".")
			if slices.ContainsFunc(names, func(n string) bool { return !slices.Contains(classes, n) }) {
				continue
			}
			for _, d := range strings.Split(rule[2], ";") {
				if k, v, ok := strings.Cut(d, ":"); ok && len(names) >= weight[k] {
					out[k], weight[k] = v, len(names)
				}
			}
		}
	}
	return out
}

// chipOf is the chip whose colors a mark has, by its background and its ink:
// "exposed" for var(--chip-exposed-bg) with var(--chip-exposed-ink).
func chipOf(style map[string]string) string {
	bg := regexp.MustCompile(`^var\(--chip-([a-z]+)-bg\)$`).FindStringSubmatch(style["background"])
	if bg == nil || style["color"] != "var(--chip-"+bg[1]+"-ink)" || style["border-color"] != "var(--chip-"+bg[1]+"-line)" {
		return fmt.Sprint(style)
	}
	return bg[1]
}

// outcomeChips are the chip colors of each outcome. A Not applicable badge
// and type pill keep the Review colors until the shared styles of the
// detail views; its chip is grey already.
var outcomeChips = map[scanmeaning.Outcome]string{scanmeaning.OutcomeConfirmed: "confirmed", scanmeaning.OutcomeExposed: "exposed",
	scanmeaning.OutcomePoorPractice: "poor", scanmeaning.OutcomeReview: "review", scanmeaning.OutcomeProtected: "protected", scanmeaning.OutcomeNotApplicable: "review"}

// TestMarksWearOutcome: every mark on the page that names a result has the
// colors of that result: the badge of a record and of a group line by the
// words it shows, a chip by its status and a type pill by its word.
func TestMarksWearOutcome(t *testing.T) {
	page := renderSharedHTML(t, sixOutcomeReport())
	byLabel := map[string]scanmeaning.Outcome{}
	for _, status := range scanmeaning.FinalStatuses() {
		byLabel[displayLabel(status)], _, _ = scanmeaning.FinalStatus(status)
	}
	seen := map[string]int{}
	for _, m := range regexp.MustCompile(`<span class="(badge[^"]*)"[^>]*>([^<]*)</span>`).FindAllStringSubmatch(page, -1) {
		o, result := byLabel[html.UnescapeString(m[2])]
		if !result {
			continue
		}
		kind := "group line"
		if strings.Contains(m[1], " finding") || strings.Contains(m[1], " analysis") || strings.Contains(m[1], " protection") {
			kind = "record"
		}
		seen[kind+": "+o.Key()]++
		if got := chipOf(markStyle(strings.Fields(m[1])...)); got != outcomeChips[o] {
			t.Errorf("the badge %q of %q has the colors %s, want %s", m[1], m[2], got, outcomeChips[o])
		}
	}
	for _, m := range regexp.MustCompile(`<span class="(pill s-([a-z_]+))">([^<]*)</span>`).FindAllStringSubmatch(page, -1) {
		for _, o := range scanmeaning.Outcomes() {
			if outcomeStatus(o) != m[2] {
				continue
			}
			seen["chip: "+o.Key()]++
			want := map[bool]string{true: "na", false: outcomeChips[o]}[o == scanmeaning.OutcomeNotApplicable]
			if got := chipOf(markStyle(strings.Fields(m[1])...)); got != want || !strings.Contains(m[3], o.Words()) && !strings.Contains(m[3], o.Column()) {
				t.Errorf("the chip %q of %q has the colors %s, want %s and the word of its result", m[1], m[3], got, want)
			}
		}
	}
	for _, m := range regexp.MustCompile(`<button type="button" class="(type-pill[^"]*)"[^>]*>[^<]*<span class="pill-status">· ([a-z ]+) \(`).FindAllStringSubmatch(page, -1) {
		for _, o := range scanmeaning.Outcomes() {
			if strings.ToLower(o.Column()) != m[2] {
				continue
			}
			seen["type pill: "+o.Key()]++
			if got := chipOf(markStyle(strings.Fields(m[1])...)); got != outcomeChips[o] {
				t.Errorf("the type pill %q of %q has the colors %s, want %s", m[1], m[2], got, outcomeChips[o])
			}
		}
	}
	for _, kind := range []string{"record", "group line", "chip"} {
		for _, o := range scanmeaning.Outcomes() {
			if seen[kind+": "+o.Key()] == 0 {
				t.Errorf("the page has no %s of %s", kind, o.Words())
			}
		}
	}
	if len(seen) < 20 || seen["type pill: vulnerable"] == 0 || seen["type pill: review"] == 0 {
		t.Errorf("the page has only the marks %v", seen)
	}
	// The record of a caller inside a saved fold has the badge of its own
	// result, whatever the result of the record that stands for the fold.
	fold := summaryReport(map[string]int{"confirmed_vulnerability": 1, "confirmed_data_exposure": 1, "poor_practice": 1, "protected_for_claim": 1})
	for _, f := range fold.Findings[1:] {
		fold.Findings[0].GroupedUseIDs = append(fold.Findings[0].GroupedUseIDs, f.UseID)
	}
	for i := range fold.Findings[1:] {
		fold.Findings[i+1].GroupedInto = fold.Findings[0].ID
	}
	page = renderSharedHTML(t, fold)
	for _, f := range fold.Findings {
		o := analysis.OutcomeOf(f)
		m := regexp.MustCompile(`<li id="[^"]*" tabindex="-1" data-caller-finding="` + f.ID + `">\s*<p><strong>Finding ID</strong> <code>` + f.ID + `</code> · <span class="(badge[^"]*)">([^<]*)</span>`).FindStringSubmatch(page)
		if m == nil {
			t.Errorf("the fold does not list the caller %s with a badge", f.ID)
		} else if got := chipOf(markStyle(strings.Fields(m[1])...)); got != outcomeChips[o] || html.UnescapeString(m[2]) != displayLabel(f.Status) {
			t.Errorf("the caller badge %q of %q has the colors %s, want %s", m[1], m[2], got, outcomeChips[o])
		}
	}
}

// TestPillStatusContrast: the small words of a type pill keep 4.5 to 1 on
// the pill in every tone, with what the rule of the words takes away.
func TestPillStatusContrast(t *testing.T) {
	colors := rootColors(t)
	value := func(v string) string {
		name := regexp.MustCompile(`^var\((--[a-z-]+)\)$`).FindStringSubmatch(v)
		if name == nil || colors[name[1]] == "" {
			t.Fatalf("no color %q", v)
		}
		return colors[name[1]]
	}
	words := markStyle("pill-status")
	opacity := 1.0
	if v, set := words["opacity"]; set {
		var err error
		if opacity, err = strconv.ParseFloat(v, 64); err != nil {
			t.Fatal(err)
		}
	}
	if words["color"] != "" || words["background"] != "" {
		t.Fatalf("the words have colors of their own: %v", words)
	}
	for _, o := range scanmeaning.Outcomes() {
		pill := markStyle("type-pill", pillTone(o))
		ink, bg := value(pill["color"]), value(pill["background"])
		// The ink over the pill at the opacity of the words.
		seen := "#"
		for i := 1; i < 7; i += 2 {
			a, _ := strconv.ParseUint(ink[i:i+2], 16, 8)
			b, _ := strconv.ParseUint(bg[i:i+2], 16, 8)
			seen += fmt.Sprintf("%02x", int(math.Round(opacity*float64(a)+(1-opacity)*float64(b))))
		}
		if c := contrast(t, seen, bg); c < 4.5 {
			t.Errorf("the words of a %s pill have a contrast of %.2f (%s on %s)", pillTone(o), c, seen, bg)
		}
	}
}

// TestLongIDsWrap: a line of IDs and the closed parts of the page break
// inside a long ID or digest, so that one does not make the page wider than
// a narrow screen. The digest of the list of sensitive field names stands in
// such a part.
func TestLongIDsWrap(t *testing.T) {
	for _, class := range []string{"technical", "scope"} {
		if got := markStyle(class)["overflow-wrap"]; got != "anywhere" {
			t.Errorf("an element of the class %s has overflow-wrap %q", class, got)
		}
	}
	if got := markStyle()["overflow-wrap"]; got != "" {
		t.Errorf("an element without classes has overflow-wrap %q", got)
	}
	r := sixOutcomeReport()
	r.SensitiveFields = &sensitivefields.Summary{SHA256: strings.Repeat("f8be457f", 8)}
	page := renderSharedHTML(t, r)
	if !regexp.MustCompile(`<section class="scope" id="sensitive-fields">.*?<p>[^<]*` + strings.Repeat("f8be457f", 8) + `</p></section>`).MatchString(page) {
		t.Error("the digest of the list of sensitive field names stands outside a part that wraps")
	}
}

// TestPrintOpensClosedParts: print shows what is inside Coverage &
// limitations and Run settings, the lists nested in them included, and the rosters of the
// registered functions when the reader opened that part.
func TestPrintOpensClosedParts(t *testing.T) {
	var open []string
	for _, m := range regexp.MustCompile(`@media print\{([^{}]+)\{content-visibility:visible;block-size:auto\}\}`).FindAllStringSubmatch(htmlSource, -1) {
		open = append(open, strings.Split(m[1], ",")...)
	}
	slices.Sort(open)
	if want := []string{"#coverage details::details-content", "#coverage::details-content", "#registered-functions[open] details::details-content", "#run-settings details::details-content", "#run-settings::details-content"}; !slices.Equal(open, want) {
		t.Errorf("print opens %q, want %q", open, want)
	}
	// Every nested list of the two parts stands inside them.
	r := sixOutcomeReport()
	r.Gaps = []analysis.Gap{{Kind: "parse_failed", Detail: "a file was not read"}}
	var out bytes.Buffer
	if err := HTMLSaved(&out, r, &analysis.RunManifest{Profile: analysis.RunCoverageProfile, Coverage: &analysis.Coverage{}}); err != nil {
		t.Fatal(err)
	}
	page := out.String()
	for _, part := range []struct{ id, nested string }{{"coverage", "<details><summary>Report-level analysis gaps (1)</summary>"}, {"run-settings", "<details><summary>Recorded coverage ("}} {
		body := page[strings.Index(page, `id="`+part.id+`"`):]
		// The part ends at the </details> that closes it.
		depth, end := 1, 0
		for _, m := range regexp.MustCompile(`<details|</details>`).FindAllStringIndex(body, -1) {
			if body[m[0]:m[1]] == "</details>" {
				depth--
			} else {
				depth++
			}
			if depth == 0 {
				end = m[0]
				break
			}
		}
		if !strings.Contains(body[:end], part.nested) {
			t.Errorf("%s does not hold %q", part.id, part.nested)
		}
	}
}

// TestPrintHidesSorting: print leaves out the Report order button and the
// sentence about sorting; on paper neither does anything.
func TestPrintHidesSorting(t *testing.T) {
	at := strings.Index(htmlSource, "@media print{")
	if at < 0 {
		t.Fatal("no print rules")
	}
	rules := htmlSource[at : at+strings.Index(htmlSource[at:], "\n")]
	hidden := regexp.MustCompile(`([^{}]+)\{display:none\}`).FindAllStringSubmatch(rules, -1)
	var selectors []string
	for _, m := range hidden {
		selectors = append(selectors, strings.Split(m[1], ",")...)
	}
	for _, want := range []string{".report-order", ".sort-help"} {
		if !slices.Contains(selectors, want) {
			t.Errorf("print shows %s: %q", want, selectors)
		}
	}
}

// TestSortHelpNeedsScript: the sentences about sorting and the Report order
// button are hidden until the script runs, because without it no button
// sorts and Report order is not on the page.
func TestSortHelpNeedsScript(t *testing.T) {
	page := renderSharedHTML(t, homePageReport())
	help := regexp.MustCompile(`<span class="sort-help" id="sort-help" hidden>([^<]*)</span>`).FindStringSubmatch(page)
	if help == nil || !strings.Contains(help[1], "Select Entry") || !strings.Contains(help[1], "Report order") {
		t.Fatalf("the sort help: %q", help)
	}
	body := regexp.MustCompile(`(?s)<script>.*?</script>`).ReplaceAllString(page[strings.Index(page, "</style>"):], "")
	rest := regexp.MustCompile(`<button[^>]*>Report order</button>`).ReplaceAllString(strings.Replace(body, help[0], "", 1), "")
	if strings.Contains(rest, "Report order") {
		t.Error("a sentence outside the sort help names Report order")
	}
	got := runReportScript(t, `const help = new El('span', { id: 'sort-help', hidden: '' }); body.append(help);`+sortSource+`
out.push('hidden=' + help.hidden);
`)
	if !slices.Equal(got, []string{"hidden=false"}) {
		t.Errorf("the script leaves the sort help %q", got)
	}
}

// summaryReport has the record counts of 350 section 0 at one entry.
func summaryReport(counts map[string]int) *analysis.AnalysisReport {
	r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, PresentationVersion: 7,
		Entries: []analysis.EntryPoint{testHTTPEntry(analysis.Route{ID: "r00", Method: "GET", PathPattern: "/r00"})}}
	ownRecords(r, "r00", counts)
	r.SharedCode = analysis.SharedCode(r)
	return r
}

// TestSummaryLine is 350.8: the line under the figures counts every evidence
// record by its result with all six numbers, zeros included, as the saved
// records do, and the whole-report totals give records and groups of both
// highest results apart. A group counts once, by its representative.
func TestSummaryLine(t *testing.T) {
	line := regexp.MustCompile(`<p class="record-totals" data-record-total="(\d+)">(.*?)</p>`)
	tag := regexp.MustCompile(`<[^>]*>`)
	read := func(r *analysis.AnalysisReport) (string, map[string]string) {
		t.Helper()
		page := renderSharedHTML(t, r)
		m := line.FindStringSubmatch(page)
		if m == nil || strings.Count(page, "data-record-total=") != 1 {
			t.Fatal("not one record line")
		}
		total, sum := mustAtoi(t, m[1]), 0
		counts := regexp.MustCompile(`data-record-count="([a-z_]+)">(\d+) `).FindAllStringSubmatch(m[2], -1)
		for i, o := range scanmeaning.Outcomes() {
			if len(counts) != 6 || counts[i][1] != o.Key() {
				t.Fatalf("the record line counts %q", counts)
			}
			want := 0
			for _, f := range r.Findings {
				if analysis.OutcomeOf(f) == o {
					want++
				}
			}
			if n := mustAtoi(t, counts[i][2]); n != want {
				t.Errorf("%s: %d records on the line, %d saved", o.Key(), n, want)
			}
			sum += want
		}
		if total != sum || total != len(r.Findings) {
			t.Errorf("the line says %d records, its numbers make %d, the report has %d", total, sum, len(r.Findings))
		}
		totals := map[string]string{}
		for _, m := range regexp.MustCompile(`<dt>([^<]+)</dt><dd data-review-count="([^"]+)">(\d+)</dd>`).FindAllStringSubmatch(page, -1) {
			totals[m[2]] = m[1] + " " + m[3]
		}
		// One number has one name: the total beside the groups is the
		// number of the line, under the same words.
		if want := fmt.Sprint("Evidence records ", total); totals["contextual-records"] != want {
			t.Errorf("the total of all records reads %q, want %q", totals["contextual-records"], want)
		}
		return html.UnescapeString(tag.ReplaceAllString(m[2], "")), totals
	}
	check := func(name string, totals map[string]string, vulnerable, vulnerableGroups, exposed, exposedGroups int) {
		t.Helper()
		for key, want := range map[string]string{"confirmed-records": fmt.Sprint("Confirmed vulnerability records ", vulnerable), "confirmed-groups": fmt.Sprint("Confirmed vulnerability groups ", vulnerableGroups),
			"exposure-records": fmt.Sprint("Confirmed data exposure records ", exposed), "exposure-groups": fmt.Sprint("Confirmed data exposure groups ", exposedGroups)} {
			if totals[key] != want {
				t.Errorf("%s: %s reads %q, want %q", name, key, totals[key], want)
			}
		}
	}
	section0 := map[string]int{"confirmed_vulnerability": 3, "confirmed_data_exposure": 2, "poor_practice": 5, "needs_review": 20, "needs_evidence": 5,
		"supported_potential": 3, "protected_for_claim": 8, "not_applicable": 1}
	r := summaryReport(section0)
	text, totals := read(r)
	if want := "47 evidence records · 3 Vulnerable, 2 Exposed, 5 Poor practice, 28 Review, 8 Protected, 1 Not applicable"; text != want {
		t.Errorf("the line reads %q, want %q", text, want)
	}
	check("section 0", totals, 3, 3, 2, 2)

	// One saved fold of a vulnerability and an exposure is one group of its
	// representative, and two records.
	for _, f := range []struct {
		name                string
		owner, member       int
		vulnerable, exposed int
	}{{"a vulnerability stands for the group", 0, 3, 3, 1}, {"an exposure stands for the group", 3, 0, 2, 2}} {
		r := summaryReport(section0)
		r.Findings[f.member].GroupedInto = r.Findings[f.owner].ID
		r.Findings[f.owner].GroupedUseIDs = []string{r.Findings[f.member].UseID}
		_, totals := read(r)
		check(f.name, totals, 3, f.vulnerable, 2, f.exposed)
	}

	// A group inside a shared problem counts like one at an entry: three
	// exposed callers of one shared operation are three records and one
	// group, beside the two vulnerabilities the page has without them.
	shared := homePageReport()
	_, totals = read(shared)
	check("no exposure", totals, 2, 2, 0, 0)
	sink := analysis.Evidence{Kind: "operation", Text: "audit(token)", SHA256: homeTestDigest,
		Span: analysis.Span{File: "lib/audit.js", StartLine: 7, EndLine: 7, StartByte: 70, EndByte: 82}}
	for n := range 3 {
		id, entry := fmt.Sprintf("use-audit-%d", n), fmt.Sprintf("r%02d", n)
		shared.Uses = append(shared.Uses, analysis.CandidateUse{ID: id, EntryID: entry, InvocationContextID: "ctx-" + entry, Kind: "log_sink_candidate", Sink: sink})
		shared.Findings = append(shared.Findings, analysis.Finding{ID: "finding-" + id, UseID: id, EntryID: entry, Status: "confirmed_data_exposure", RecordType: "finding",
			TypeIDs: []string{"sensitive-data-logging"}, Title: "Token in the audit log", AssessmentState: "completed"})
	}
	shared.SharedCode = analysis.SharedCode(shared)
	_, totals = read(shared)
	check("exposed callers of a shared operation", totals, 2, 2, 3, 1)

	text, totals = read(summaryReport(nil))
	if want := "0 evidence records · 0 Vulnerable, 0 Exposed, 0 Poor practice, 0 Review, 0 Protected, 0 Not applicable"; text != want {
		t.Errorf("the empty line reads %q", text)
	}
	check("no record", totals, 0, 0, 0, 0)
	if text, _ = read(summaryReport(map[string]int{"poor_practice": 1})); !strings.HasPrefix(text, "1 evidence record · ") {
		t.Errorf("the line of one record reads %q", text)
	}
	read(sixOutcomeReport())
}

// closedLine is what the closed Coverage & limitations part reads.
func closedLine(t *testing.T, page string) string {
	t.Helper()
	closed := regexp.MustCompile(`<details class="scope" id="coverage"><summary>(.*?)</summary>`).FindStringSubmatch(page)
	if closed == nil {
		t.Fatal("no coverage line")
	}
	return html.UnescapeString(regexp.MustCompile(`<[^>]*>`).ReplaceAllString(closed[1], ""))
}

// TestCoverageAndRunSettings: the two disclosures stand where the approved
// report has them, each once and without the script: Coverage & limitations
// after the totals and before the work, its closed line naming what limits
// the run; Run settings under Evidence near the end; each links to the other.
func TestCoverageAndRunSettings(t *testing.T) {
	r := sixOutcomeReport()
	r.Limitations = []string{"Dynamic imports are not followed."}
	r.Gaps = []analysis.Gap{{Kind: "parse_failed", Detail: "a file was not read"}}
	r.SkippedFamilies = []string{"sql"}
	page := renderSharedHTML(t, r)
	last := 0
	for _, mark := range []string{`<h1>`, `<div class="stats"`, `<p class="record-totals"`, `<section class="review-counts"`, `<details class="scope" id="coverage">`,
		`<li>Dynamic imports are not followed.</li>`, `href="#run-settings"`, `id="results-note"`, `<section class="start-here" id="start-here"`, `id="settings"`, `id="shared-code"`, `id="source-rows"`, `id="client-source-rows"`,
		`<section id="evidence">`, `<h2>Evidence</h2>`, `<details class="scope" id="run-settings"`, `data-review-run-profile="unavailable"`, `href="#coverage"`, `id="finding-glossary"`, `<footer>`} {
		at := strings.Index(page, mark)
		if at < last || strings.Count(page, mark) != 1 {
			t.Errorf("%s stands %d times, at %d after %d", mark, strings.Count(page, mark), at, last)
		}
		last = max(at, last)
	}
	got := closedLine(t, page)
	if want := fmt.Sprintf("Coverage & limitations · %d entry points · Static analysis only · 1 report-level analysis gap · analyzers not used: sql", len(r.Entries)); got != want {
		t.Errorf("the closed line reads %q, want %q", got, want)
	}
	// The closed line names every limit of the run: a limited test run, uses
	// with gaps, and the only analyzers that ran.
	r = sixOutcomeReport()
	r.Limitations = []string{analysis.LimitedTestRunPrefix + " 3 of 9 requests were sent."}
	r.OnlyFamilies = []string{"sql", "xss"}
	r.Uses[0].Gaps, r.Uses[1].Gaps = []analysis.Gap{{Kind: "branch_exit"}}, []analysis.Gap{{Kind: "branch_exit"}, {Kind: "unsupported_write"}}
	limited := closedLine(t, renderSharedHTML(t, r))
	if want := fmt.Sprintf("Coverage & limitations · %d entry points · Static analysis only · limited test run · 2 uses with gaps · only these analyzers: sql, xss", len(r.Entries)); limited != want {
		t.Errorf("the closed line of a limited run reads %q, want %q", limited, want)
	}
	r.Uses[1].Gaps = nil
	if limited = closedLine(t, renderSharedHTML(t, r)); !strings.Contains(limited, " · 1 use with gaps · ") {
		t.Errorf("the closed line of one use with gaps reads %q", limited)
	}
	if n := strings.Count(page, "Scope &amp; limitations"); n != 0 {
		t.Errorf("the former section stands %d times", n)
	}
	run := &analysis.RunManifest{Profile: analysis.RunCoverageProfile}
	var out bytes.Buffer
	if err := HTMLSaved(&out, summaryReport(nil), run); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `<details class="scope review-run" id="run-settings" data-review-run-profile="coverage"><summary><strong>Run settings</strong> · recorded run provenance · coverage profile</summary>`) {
		t.Error("the run settings do not hold the recorded run")
	}
	// A recorded run links back to Coverage as a page without a run does,
	// once, from inside the run settings.
	recorded := out.String()
	settings := recorded[strings.Index(recorded, `id="run-settings"`):]
	settings = settings[:strings.Index(settings, `id="finding-glossary"`)]
	if strings.Count(recorded, `<a data-review-link href="#coverage">`) != 1 || strings.Count(settings, `<a data-review-link href="#coverage">`) != 1 ||
		strings.Count(recorded, `<a data-review-link href="#run-settings">`) != 1 {
		t.Error("a recorded run does not link each closed part to the other once")
	}
}

// TestDisclosureLinksOpen: a link from one closed part to the other opens the
// part it leads to, each time it is selected.
func TestDisclosureLinksOpen(t *testing.T) {
	page := renderSharedHTML(t, sixOutcomeReport())
	for _, id := range []string{"coverage", "run-settings"} {
		if n := strings.Count(page, `<a data-review-link href="#`+id+`">`); n != 1 {
			t.Errorf("%d links open %s", n, id)
		}
	}
	for _, id := range []string{"coverage", "run-settings"} {
		got := runReportScript(t, `const part = new El('details', { id: '`+id+`' }, [new El('summary', {})]); part.open = false; body.append(part);`+sortSource+`
window.location.hash = '#`+id+`'; for (const f of listeners.hashchange) f();
out.push('open=' + part.open);
`)
		if !slices.Equal(got, []string{"open=true"}) {
			t.Errorf("the link leaves %s %q", id, got)
		}
	}
}
