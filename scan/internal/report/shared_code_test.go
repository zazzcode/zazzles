package report

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

var updateSharedCodeHTML = flag.Bool("update-shared-code-html", false, "rewrite the shared code section golden")

const sharedDigest = "0000000000000000000000000000000000000000000000000000000000000001"

func sharedEvidence(kind, file string, line, start, end int, text string) analysis.Evidence {
	return analysis.Evidence{Kind: kind, Text: text, SHA256: sharedDigest,
		Span: analysis.Span{File: file, StartLine: line, EndLine: line, StartByte: start, EndByte: end}}
}

// sharedHTMLReport is a saved presentation with 32 entries. Every entry calls
// one query: 30 with a confirmed finding, the folded member among them, and 2
// in Review. Entries 0 and 1 also pass their value through seven helpers and
// share 60 further operations, so the report has more than 50 places and one
// use meets more than five.
func sharedHTMLReport() *analysis.AnalysisReport {
	r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, PresentationVersion: 7, Uses: []analysis.CandidateUse{}}
	for n := range 32 {
		id := fmt.Sprintf("entry-%02d", n)
		r.Entries = append(r.Entries, testHTTPEntry(analysis.Route{ID: id, Method: "GET", PathPattern: fmt.Sprintf("/page/%02d", n)}))
		u := analysis.CandidateUse{ID: fmt.Sprintf("use-%02d", n), EntryID: id, Kind: "sql_query_candidate",
			Sink: sharedEvidence("operation", "lib/db.js", 2, 10, 20, "db.query(text)")}
		dep := analysis.Dependency{Source: sharedEvidence("input_source", "routes/page.js", 1, 0, 5, "req.query.q")}
		if n < 2 {
			for h := range 7 {
				start := 1000 + h*100
				u.Context = append(u.Context, sharedEvidence("helper_definition", "lib/steps.js", 10+h, start, start+90, fmt.Sprintf("function step%d(value) {\n  return value;\n}", h)))
				dep.Transfers = append(dep.Transfers, sharedEvidence("return_value", "lib/steps.js", 11+h, start+20, start+30, "return value;"))
			}
		}
		u.Dependencies = []analysis.Dependency{dep}
		r.Uses = append(r.Uses, u)
		status, kind := "confirmed_vulnerability", "finding"
		if n >= 30 {
			status, kind = "needs_review", "analysis"
		}
		r.Findings = append(r.Findings, analysis.Finding{ID: "finding-" + u.ID, UseID: u.ID, EntryID: id, Status: status, RecordType: kind,
			AssessmentState: "completed", Title: "Query", Recommendations: analysis.Recommendation{Title: "Bind values"}})
	}
	r.Findings[0].GroupedUseIDs = []string{"use-01"}
	r.Findings[1].GroupedInto = r.Findings[0].ID
	for k := range 60 {
		for n := range 2 {
			u := analysis.CandidateUse{ID: fmt.Sprintf("extra-%02d-%d", k, n), EntryID: fmt.Sprintf("entry-%02d", n), Kind: "sql_query_candidate",
				Sink: sharedEvidence("operation", "lib/more.js", 100+k, 5000+k*10, 5005+k*10, fmt.Sprintf("db.run(%d)", k))}
			r.Uses = append(r.Uses, u)
			r.Findings = append(r.Findings, analysis.Finding{ID: "finding-" + u.ID, UseID: u.ID, EntryID: u.EntryID, Status: "needs_review",
				RecordType: "analysis", AssessmentState: "not_run", Title: "Query"})
		}
	}
	r.SharedCode = analysis.SharedCode(r)
	return r
}

func renderSharedHTML(t *testing.T, r *analysis.AnalysisReport) string {
	t.Helper()
	var out bytes.Buffer
	if err := HTMLSaved(&out, r, nil); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

var (
	htmlIDPattern   = regexp.MustCompile(`\sid="([^"]+)"`)
	htmlHrefPattern = regexp.MustCompile(`href="#([^"]+)"`)
)

// TestHTMLSharedCode renders the part of a saved report: after the figures
// and settings, before the entries, with its fixed sentences. The query that
// 32 entries reach is the first card in repair order, one problem with one
// evidence group per result, its caller list with ten lines shown; the 60
// operations two entries share are cards of their own; the seven functions
// the input passes through are facts, with no record counted. Every link
// resolves, old anchors stay, and a record's links name at most five places.
func TestHTMLSharedCode(t *testing.T) {
	r := sharedHTMLReport()
	places := r.SharedCode.Places
	if len(places) != 68 {
		t.Fatalf("places: %d", len(places))
	}
	r.SkippedFamilies = []string{"xss"}
	html := renderSharedHTML(t, r)
	figures, section, servers := strings.Index(html, `aria-label="Problems to check"`), strings.Index(html, `<section class="part shared-code"`), strings.Index(html, "<h2>Server / API entries</h2>")
	if figures < 0 || section < figures || servers < section {
		t.Fatalf("section order: figures %d, shared %d, servers %d", figures, section, servers)
	}
	part := html[section:servers]
	for _, want := range []string{
		"<h2>Shared code and middleware · 61</h2>",
		"Repair once, check each caller: one repair does not have to be enough for all. Recorded callers only: others may exist. Registered functions and middleware are not recorded in this report.",
		"This report does not record the function around each line: each shared line is a row of its own.",
		"This run did not judge these analyzer families: <code>xss</code>.",
		`<span class="signature">db.query(text)</span><span class="location">lib/db.js:2</span>`,
		"<h4>All 32 routes behind this place</h4>", `<label for="more-`, ">Show 22 more</label>",
		"<summary>Functions an input passes through, wrappers and other shared lines · 7</summary>",
		`<span class="role">Function the input passes through</span> at <code>lib/steps.js:10</code>: <code>function step0(value) {</code>`,
	} {
		if !strings.Contains(part, want) {
			t.Errorf("missing %q", want)
		}
	}
	cards := regexp.MustCompile(`<div class="place" id="([^"]+)"`).FindAllStringSubmatch(part, -1)
	if len(cards) != 61 || !strings.Contains(part[:strings.Index(part, `id="`+cards[1][1]+`"`)], "db.query(text)") {
		t.Fatalf("cards %d, or the query reached by 32 entries is not first", len(cards))
	}
	first := part[strings.Index(part, cards[0][1]):strings.Index(part, cards[1][1])]
	if strings.Count(first, `<section class="problem"`) != 1 || strings.Count(first, `class="evgroup"`) != 2 || strings.Count(first, `<li id="review-caller-`) != 32 {
		t.Fatalf("first card: problems %d, groups %d, callers %d", strings.Count(first, `<section class="problem"`), strings.Count(first, `class="evgroup"`), strings.Count(first, `<li id="review-caller-`))
	}
	if strings.Count(part, `<details class="fact"`) != 7 {
		t.Fatalf("facts %d, want the 7 functions", strings.Count(part, `<details class="fact"`))
	}
	ids := map[string]string{}
	for _, m := range htmlIDPattern.FindAllStringSubmatchIndex(html, -1) {
		start := strings.LastIndex(html[:m[0]+1], "<")
		id := html[m[2]:m[3]]
		if _, dup := ids[id]; dup {
			t.Errorf("id %s is not unique", id)
		}
		ids[id] = html[start : m[0]+1]
	}
	for _, m := range htmlHrefPattern.FindAllStringSubmatch(html, -1) {
		if _, ok := ids[m[1]]; !ok {
			t.Errorf("link #%s does not resolve", m[1])
		}
	}
	for _, p := range places {
		if _, ok := ids[sharedPlaceAnchor(p.ID)]; !ok {
			t.Errorf("place %s lost its anchor", p.ID)
		}
	}
	member := reviewAnchor("finding", r.Findings[1].ID)
	if !strings.HasPrefix(ids[member], `<article class="finding record"`) || !strings.Contains(first, `id="`+member+`"`) {
		t.Fatalf("folded member is not a record of its group on the card: %q", ids[member])
	}
	group := reviewAnchor("group", reviewAnchor("finding", r.Findings[0].ID))
	links := html[strings.Index(html, `id="`+group+`"`):]
	links = links[strings.Index(links, `<p class="shared-links">`):]
	links = links[:strings.Index(links, "</p>")]
	// A record on the card does not link to the card's own line (places[0]).
	if strings.Count(links, "<a ") != 5 || !strings.Contains(links, " and 2 more") || strings.Contains(links, sharedPlaceAnchor(places[0].ID)) || places[0].Role != analysis.SharedRoleOperation {
		t.Fatalf("finding back links: %s", links)
	}

	if strings.Contains(html, `data-shared-code="entry-scope"`) {
		t.Error("an unscoped run says it is scoped")
	}
	r.SelectedScope = &analysis.EntrySelection{Route: "/page/00"}
	if scoped := renderSharedHTML(t, r); !strings.Contains(scoped, "This run analyzed only selected entries. Places are counted only within those entries; shared use by entries outside the selection is not shown.") {
		t.Error("a scoped run does not say so")
	}
	one := sharedHTMLReport()
	one.Uses, one.Findings = one.Uses[:1], one.Findings[:1]
	one.Findings[0].GroupedUseIDs = nil
	one.SharedCode = analysis.SharedCode(one)
	one.SelectedScope = &analysis.EntrySelection{Route: "/page/00"}
	if scoped := renderSharedHTML(t, one); !strings.Contains(scoped, "No shared place among the selected entries. Places shared with entries outside the selection are not shown.") ||
		strings.Contains(scoped, "No place in this report is reached by two or more entries.") {
		t.Error("a scoped run without places reads as if there were none")
	}
	r.SelectedScope = nil

	r.SharedCode = nil
	older := renderSharedHTML(t, r)
	if !strings.Contains(older, `<h2>Shared code and middleware · 61</h2>`) || !strings.Contains(older, "Functions an input passes through and wrappers are not recorded by the build that wrote this report.") {
		t.Fatal("older report: the cards come from the records, the facts are not recorded")
	}

	// A newer rule: its places are facts and its cards are withheld, so every
	// record stays at its entry.
	r = sharedHTMLReport()
	r.SharedCode.Version = 99
	var step int
	for step = range r.SharedCode.Places {
		if r.SharedCode.Places[step].Role == analysis.SharedRoleValueStep {
			break
		}
	}
	r.SharedCode.Places[step].Role = "middleware"
	newer := renderSharedHTML(t, r)
	if !strings.Contains(newer, "These places were recorded by another rule version.") || !strings.Contains(newer, `data-shared-code="newer-rule"`) ||
		!strings.Contains(newer, `<h2>Shared code and middleware · 0</h2>`) ||
		strings.Contains(newer, `id="`+sharedPlaceAnchor(r.SharedCode.Places[step].ID)+`"`) || strings.Count(newer, `<details class="fact"`) != len(r.SharedCode.ListedPlaces())-1 {
		t.Fatalf("another rule version: %d facts", strings.Count(newer, `<details class="fact"`))
	}
}

// TestHTMLSharedCodeGolden pins the section of the JavaScript capture, which
// reads its saved cards. The frozen rule 1 capture of the same fixture gives
// the same section with the notice that its cards are computed for the view.
func TestHTMLSharedCodeGolden(t *testing.T) {
	sectionOf := func(path string) string {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		saved, err := analysis.ReadSaved(raw)
		if err != nil {
			t.Fatal(err)
		}
		html := renderSharedHTML(t, saved)
		start := strings.Index(html, `<section class="part shared-code"`)
		end := strings.Index(html, `<div class="note"><label>`)
		return html[start:end]
	}
	section := sectionOf("../../cli/testdata/shared-code-capture/rule2/js/findings.json")
	const notice = `<p class="sub" data-shared-code="view">Grouped for this view: this report was saved before cards were recorded, so the rows below are computed from its saved findings.</p>`
	if old := sectionOf("../../cli/testdata/shared-code-capture/js/findings.json"); strings.Contains(section, notice) ||
		strings.Count(old, notice) != 1 || strings.Replace(old, notice, "", 1) != section {
		t.Fatal("the rule 1 capture's section differs by more than the view notice")
	}
	const golden = "testdata/shared-code-section.html"
	if *updateSharedCodeHTML {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(section), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil || string(want) != section {
		t.Fatalf("%s differs; run go test ./scan/internal/report -run TestHTMLSharedCodeGolden -update-shared-code-html", golden)
	}
}

// TestSharedCodeChangesNothingElse enriches the same judged report with and
// without the shared code rule: everything but the list is equal, so IDs,
// statuses, judgments, recommendations and strategies do not move. Request
// bytes are pinned by the architecture baseline, which hashes reports and
// SARIF without the list.
func TestSharedCodeChangesNothingElse(t *testing.T) {
	raw, err := os.ReadFile("../../cli/testdata/shared-code-capture/js/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	with, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	without, _ := analysis.ReadSaved(raw)
	without.SharedCode = nil
	Enrich(with)
	enrichFindings(without)
	if with.SharedCode == nil || len(with.SharedCode.Places) == 0 || without.SharedCode != nil {
		t.Fatal("expected the list only from the rule")
	}
	without.SharedCode = with.SharedCode
	a, _ := json.Marshal(with)
	b, _ := json.Marshal(without)
	if !bytes.Equal(a, b) {
		t.Fatal("the shared code rule changed another part of the report")
	}
}

// TestHTMLSharedCodeWrapperSiblings renders the wrapper capture. Each wrapper
// row names the entries in its folders with no listed wrapper, from the saved
// field, and apart from them those with a different listed wrapper; a card
// for an operation inside a function names that function.
func TestHTMLSharedCodeWrapperSiblings(t *testing.T) {
	for _, tc := range []struct {
		capture string
		want    []string
	}{
		{"next", []string{
			`<span class="role">Wrapper</span> at <code>lib/endpoint.js:1</code>: <code>function endpoint(handler) {</code>`,
			`<p data-shared-siblings="1">Entries in the same folder with no listed wrapper (1): <code>POST /api/items</code></p><p data-shared-other-wrappers="1">Entries in the same folder with a different listed wrapper (1): <code>PUT /api/items</code></p>`,
			`<p data-shared-siblings="2">Entries in the same folder with no listed wrapper (2): <code>POST /api/items</code>, <code>POST /api/status</code></p><p data-shared-other-wrappers="1">Entries in the same folder with a different listed wrapper (1): <code>GET /api/items</code></p>`,
		}},
		// The operation inside a function that two entries reach is a card
		// named by that function.
		{"js", []string{`<span class="source">Function</span><span class="signature">findByName()</span><span class="location">lib/store.js:9</span>`}},
	} {
		raw, err := os.ReadFile("../../cli/testdata/shared-code-capture/" + tc.capture + "/findings.json")
		if err != nil {
			t.Fatal(err)
		}
		saved, err := analysis.ReadSaved(raw)
		if err != nil {
			t.Fatal(err)
		}
		html := renderSharedHTML(t, saved)
		for _, want := range tc.want {
			if !strings.Contains(html, want) {
				t.Errorf("%s: missing %s", tc.capture, want)
			}
		}
		if strings.Contains(html, "without this wrapper recorded") {
			t.Errorf("%s: the old sibling wording is still shown", tc.capture)
		}
	}
}

// TestCardRuleCompatibility is the table of what each output does with each
// kind of report, one case a row: where its cards come from and the notice
// of the page and the text.
func TestCardRuleCompatibility(t *testing.T) {
	read := func(name string) *analysis.AnalysisReport {
		raw, err := os.ReadFile("../../cli/testdata/shared-code-capture/" + name + "/findings.json")
		if err != nil {
			t.Fatal(err)
		}
		r, err := analysis.ReadSaved(raw)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	const (
		viewHTML    = `data-shared-code="view"`
		newerHTML   = `data-shared-code="newer-rule"`
		absentHTML  = `data-shared-code="not-recorded"`
		viewText    = "Grouped for this view: this report was saved before cards were recorded."
		newerText   = "Recorded by a newer rule than this build knows: its cards are not shown, and every record stays at its entry."
		noneMessage = "No shared"
	)
	for _, tc := range []struct {
		name, capture string
		edit          func(r *analysis.AnalysisReport)
		source, mode  string
		html, text    []string
		cards         bool
	}{
		{"native rule 2", "rule2/cards", nil, analysis.HomesSaved, PreparedSaved, nil, nil, true},
		{"native rule 2 without places", "rule2/js-route", nil, analysis.HomesSaved, PreparedSaved, []string{noneMessage}, nil, false},
		{"native rule 1", "js", nil, analysis.HomesView, PreparedSaved, []string{viewHTML}, []string{viewText}, true},
		{"native without shared code", "rule2/js", func(r *analysis.AnalysisReport) { r.SharedCode = nil }, analysis.HomesView, PreparedSaved,
			[]string{viewHTML, absentHTML}, []string{viewText}, true},
		{"native newer rule", "rule2/cards", func(r *analysis.AnalysisReport) { r.SharedCode.Version = 99 }, analysis.HomesWithheld, PreparedSaved,
			[]string{newerHTML}, []string{newerText}, false},
		{"converted", "rule2/js", func(r *analysis.AnalysisReport) { r.PresentationVersion = 0; r.SourceSchemaVersion = 3 }, analysis.HomesSaved, PreparedRegenerated,
			nil, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := read(tc.capture)
			if tc.edit != nil {
				tc.edit(r)
			}
			var p *Prepared
			if nativeSaved(r) {
				p, _ = PrepareSaved(r)
			} else {
				p = PrepareRegenerated(r)
			}
			if p.HomesErr != nil || p.Homes.Source != tc.source || p.Mode != tc.mode || (len(p.Homes.Cards) > 0) != tc.cards {
				t.Fatalf("source %s, mode %s, %d cards: %v", p.Homes.Source, p.Mode, len(p.Homes.Cards), p.HomesErr)
			}
			if tc.source == analysis.HomesWithheld && len(p.Homes.Pages) > 0 {
				t.Fatal("a newer rule's pages are shown")
			}
			var page, text bytes.Buffer
			if err := HTMLPrepared(&page, p, nil); err != nil {
				t.Fatal(err)
			}
			TextPrepared(&text, p)
			for _, marker := range []string{viewHTML, newerHTML, absentHTML} {
				if strings.Contains(page.String(), marker) != slices.Contains(tc.html, marker) {
					t.Errorf("page notice %s: %v", marker, !slices.Contains(tc.html, marker))
				}
			}
			if slices.Contains(tc.html, noneMessage) && !strings.Contains(page.String(), noneMessage) {
				t.Error("the page does not say that no shared code was found")
			}
			for _, line := range []string{viewText, newerText} {
				if strings.Contains(text.String(), line) != slices.Contains(tc.text, line) {
					t.Errorf("text notice %q: %v", line, !slices.Contains(tc.text, line))
				}
			}
			// SARIF: the run names where the cards come from; a newer rule
			// gives one result per record and says so; otherwise one result
			// per problem; a converted report says it was regenerated.
			raw, err := json.Marshal(SARIFPrepared(p))
			if err != nil {
				t.Fatal(err)
			}
			sarif := string(raw)
			results := SARIFPrepared(p)["runs"].([]any)[0].(map[string]any)["results"].([]any)
			want := len(p.Homes.Problems)
			if tc.source == analysis.HomesWithheld {
				want = len(r.Findings)
			}
			if len(results) != want || !strings.Contains(sarif, `"cards":"`+tc.source+`"`) ||
				strings.Contains(sarif, sarifWithheldNote) != (tc.source == analysis.HomesWithheld) ||
				strings.Contains(sarif, `"scan.presentationMode":"regenerated"`) != (tc.mode == PreparedRegenerated) {
				t.Errorf("SARIF: %d results, want %d; source %s, mode %s", len(results), want, tc.source, tc.mode)
			}
		})
	}
}
