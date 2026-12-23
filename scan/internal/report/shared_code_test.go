package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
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
	figures, section, servers := strings.Index(html, `<div class="stats"`), strings.Index(html, `<section class="part shared-code"`), strings.Index(html, `<h2 id="server-entries">`)
	if figures < 0 || section < figures || servers < section {
		t.Fatalf("section order: figures %d, shared %d, servers %d", figures, section, servers)
	}
	part := html[section:servers]
	for _, want := range []string{
		"<h2>Shared code and middleware · 61</h2>",
		"Repair once, check each caller: one repair does not have to be enough for all. Recorded callers only: others may exist. Registered functions, such as middleware, are listed below the rows with the lines that hand them over. A registration is a fact about a line: it gives no entry to a row, and it does not say that the function runs or protects.",
		"This report does not record the function around each line: each shared line is a row of its own.",
		"This run did not judge these analyzer families: <code>xss</code>.",
		`<span class="signature">db.query(text)<small class="rank-label">Repair 1 · 1 Vulnerable · 30 affected routes · 2 additional routes to verify</small></span><span class="location">lib/db.js:2</span>`,
		`<p class="repair-line">Repair 1 · 1 Vulnerable · 30 affected routes · 2 additional routes to verify</p>`,
		"<h4>All 32 routes behind this place</h4>", `<label for="more-`, ">Show 20 more</label>", `tabindex="-1">Affected · 30 routes</h5>`,
		`tabindex="-1">Additional entries to verify · 2 routes</h5>`,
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
}

// TestHTMLSharedCodeGolden pins the section of the JavaScript capture, which
// reads its saved cards.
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
	section := sectionOf("../../cli/testdata/shared-code-capture/rule3/js/findings.json")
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
	raw, err := os.ReadFile("../../cli/testdata/shared-code-capture/rule3/js/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	// The records are decoded without the saved list and enriched again.
	with, err := analysis.DecodeRunFindings(raw)
	if err != nil {
		t.Fatal(err)
	}
	without, _ := analysis.DecodeRunFindings(raw)
	without.SharedCode = nil
	Enrich(with)
	enrichFindings(without)
	// Enrich writes the check answers from the final statuses before the
	// list; they are no part of the rule.
	analysis.SetProtectionAnswers(without)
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
		raw, err := os.ReadFile("../../cli/testdata/shared-code-capture/rule3/" + tc.capture + "/findings.json")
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

// TestCardOtherRule: a rule 3 report with an empty index is read as written.
// A report of another shared code rule, the cards capture under rule 1, 2
// or 99, is refused by the saved report's reader
// with the one message that names the rule and asks for a rescan. Decoded
// without that reader, the page, the text and SARIF derive nothing from it:
// each gives the same message, and no card, notice or problem key.
func TestCardOtherRule(t *testing.T) {
	read := func(name string, version int) *analysis.AnalysisReport {
		t.Helper()
		raw, err := os.ReadFile("../../cli/testdata/shared-code-capture/" + name + "/findings.json")
		if err != nil {
			t.Fatal(err)
		}
		if version != 0 {
			var doc map[string]any
			if err := json.Unmarshal(raw, &doc); err != nil {
				t.Fatal(err)
			}
			doc["shared_code"].(map[string]any)["version"] = version
			raw, _ = json.Marshal(doc)
		}
		r, err := analysis.ReadSaved(raw)
		if version == 0 {
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			return r
		}
		var other *analysis.OtherRuleError
		if !errors.As(err, &other) {
			t.Fatalf("%s under rule %d: read %v", name, version, err)
		}
		if r, err = analysis.DecodeRunFindings(raw); err != nil {
			t.Fatal(err)
		}
		return r
	}
	empty, err := PrepareSaved(read("rule3/js-route", 0))
	if err != nil || len(empty.Homes.Cards) > 0 || len(empty.Homes.Pages) > 0 {
		t.Fatalf("empty index: %v", err)
	}
	var page bytes.Buffer
	if err := HTMLPrepared(&page, empty, nil); err != nil || !strings.Contains(page.String(), "No shared") {
		t.Fatalf("empty index page: %v", err)
	}
	for _, tc := range []struct {
		name, capture string
		version, want int
	}{
		{"cards capture under rule 1", "rule3/cards", 1, 1},
		{"cards capture under rule 2", "rule3/cards", 2, 2},
		{"cards capture under rule 99", "rule3/cards", 99, 99},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := PrepareSaved(read(tc.capture, tc.version))
			var other *analysis.OtherRuleError
			if !errors.As(err, &other) || other.Version != tc.want || p.Homes != nil {
				t.Fatalf("prepared: %v", err)
			}
			message := err.Error()
			if !strings.Contains(message, fmt.Sprintf("rule %d", tc.want)) || !strings.Contains(message, "rescan") {
				t.Fatalf("message %q", message)
			}
			var page, text bytes.Buffer
			if err := HTMLPrepared(&page, p, nil); err == nil || err.Error() != message || page.Len() > 0 {
				t.Fatalf("page: %v, %d bytes", err, page.Len())
			}
			TextPrepared(&text, p)
			if strings.Count(text.String(), message) != 1 || strings.Contains(text.String(), "problems to check") {
				t.Fatalf("text: %s", text.String())
			}
			raw, err := json.Marshal(SARIFPrepared(p))
			if err != nil {
				t.Fatal(err)
			}
			var log struct {
				Runs []struct {
					Results     []any          `json:"results"`
					Properties  map[string]any `json:"properties"`
					Invocations []struct {
						Successful    bool `json:"executionSuccessful"`
						Notifications []struct {
							Level   string `json:"level"`
							Message struct {
								Text string `json:"text"`
							} `json:"message"`
						} `json:"toolExecutionNotifications"`
					} `json:"invocations"`
				} `json:"runs"`
			}
			if err := json.Unmarshal(raw, &log); err != nil {
				t.Fatal(err)
			}
			run := log.Runs[0]
			if len(run.Results) != 0 || run.Properties != nil || len(run.Invocations) != 1 || run.Invocations[0].Successful ||
				len(run.Invocations[0].Notifications) != 1 || run.Invocations[0].Notifications[0].Level != "error" ||
				run.Invocations[0].Notifications[0].Message.Text != message || strings.Contains(string(raw), "partialFingerprints") {
				t.Fatalf("SARIF: %s", raw)
			}
		})
	}
}
