package report

import (
	"bytes"
	"encoding/json"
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

// TestHTMLSharedCode renders the section of a saved report: placed after the
// totals with both fixed sentences, places in saved order with the 50-place
// and 25-entry limits, links in both directions, folded members linked to
// their caller line, skipped families named, and the lines for an older
// report and another rule version.
func TestHTMLSharedCode(t *testing.T) {
	r := sharedHTMLReport()
	places := r.SharedCode.Places
	if len(places) != 68 {
		t.Fatalf("places: %d", len(places))
	}
	r.SkippedFamilies = []string{"xss"}
	html := renderSharedHTML(t, r)
	totals, section, servers := strings.Index(html, `aria-label="Whole-report totals"`), strings.Index(html, `<section class="shared-code"`), strings.Index(html, "<h2>Server / API entries</h2>")
	if totals < 0 || section < totals || servers < section {
		t.Fatalf("section order: totals %d, shared %d, servers %d", totals, section, servers)
	}
	for _, want := range []string{
		"Several entries reach these places in the code. A repair here can affect all of them. Sharing is a fact; it does not show that one repair is enough. An item can meet several places, and a repair at one place covers only the values that pass through it. Check every entry listed, also those without a finding.",
		"Middleware is not listed in this report. That no middleware is listed proves nothing about an entry.",
		"This run did not judge these analyzer families: <code>xss</code>.",
		"<summary>18 more places</summary>",
		"Entries with a finding (30)", "<summary>Show the other 5</summary>", "Entries without a finding (2)",
		"Only entries with a recorded use are listed, and a wrapper lists the entries that record it, so this is not a complete list of callers. Search the code for other callers before changing a shared place.",
		`<span class="role">Operation</span> at <code>lib/db.js:2</code>: <code>db.query(text)</code>`,
		`<span class="role">Function the input passes through</span> at <code>lib/steps.js:10</code>: <code>function step0(value) {</code>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q", want)
		}
	}
	end := strings.Index(html[section:], "</section>") + section
	more := strings.Index(html[section:end], `<details class="more-places">`) + section
	var order []string
	for _, m := range regexp.MustCompile(`<details class="place" id="([^"]+)"`).FindAllStringSubmatch(html[section:end], -1) {
		order = append(order, m[1])
	}
	if len(order) != len(places) || strings.Count(html[section:more], `<details class="place"`) != 50 {
		t.Fatalf("places shown %d, before the limit %d", len(order), strings.Count(html[section:more], `<details class="place"`))
	}
	for n, p := range places {
		if order[n] != sharedPlaceAnchor(p.ID) {
			t.Fatalf("place %d out of saved order", n)
		}
	}
	ids := map[string]string{}
	for _, m := range htmlIDPattern.FindAllStringSubmatchIndex(html, -1) {
		start := strings.LastIndex(html[:m[0]+1], "<")
		ids[html[m[2]:m[3]]] = html[start : m[0]+1]
	}
	for _, m := range htmlHrefPattern.FindAllStringSubmatch(html, -1) {
		if _, ok := ids[m[1]]; !ok {
			t.Errorf("link #%s does not resolve", m[1])
		}
	}
	member := reviewAnchor("finding", r.Findings[1].ID)
	if !strings.Contains(html[section:end], `href="#`+member+`"`) || !strings.HasPrefix(ids[member], "<li") {
		t.Fatalf("folded member does not link to its caller line: %q", ids[member])
	}
	article := strings.Index(html, `id="`+reviewAnchor("group", reviewAnchor("finding", r.Findings[0].ID))+`"`)
	links := html[article:]
	links = links[strings.Index(links, `<p class="shared-links">`):]
	links = links[:strings.Index(links, "</p>")]
	if strings.Count(links, "<a ") != 5 || !strings.Contains(links, " and 3 more") || !strings.Contains(links, sharedPlaceAnchor(places[0].ID)) {
		t.Fatalf("finding back links: %s", links)
	}

	if strings.Contains(html, `data-shared-code="entry-scope"`) {
		t.Error("an unscoped run says it is scoped")
	}
	r.SelectedScope = &analysis.EntrySelection{Route: "/page/00"}
	if scoped := renderSharedHTML(t, r); !strings.Contains(scoped, "This run analyzed only selected entries. Places are counted only within those entries; shared use by entries outside the selection is not shown.") {
		t.Error("a scoped run does not say so")
	}
	empty := *r
	empty.SharedCode = &analysis.SharedCodeReport{Version: 1, Places: []analysis.SharedPlace{}}
	if scoped := renderSharedHTML(t, &empty); !strings.Contains(scoped, "No shared place is recorded among the selected entries. Places shared with entries outside the selection are not shown.") ||
		strings.Contains(scoped, "No shared place is recorded in this report.") {
		t.Error("a scoped run without places reads as if there were none")
	}
	r.SelectedScope = nil

	r.SharedCode = nil
	older := renderSharedHTML(t, r)
	if strings.Contains(older, `class="shared-code"`) || !strings.Contains(older, "Shared code is not recorded by the build that wrote this report.") {
		t.Fatal("older report line")
	}

	r = sharedHTMLReport()
	r.SharedCode.Version = 2
	r.SharedCode.Places[0].Role = "middleware"
	newer := renderSharedHTML(t, r)
	if !strings.Contains(newer, "These places were recorded by another rule version.") ||
		strings.Contains(newer, `id="`+sharedPlaceAnchor(r.SharedCode.Places[0].ID)+`"`) || strings.Count(newer, `<details class="place"`) != 67 {
		t.Fatal("another rule version")
	}
}

// TestHTMLSharedCodeGolden pins the section of the JavaScript capture.
func TestHTMLSharedCodeGolden(t *testing.T) {
	raw, err := os.ReadFile("../../cli/testdata/shared-code-capture/js/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	saved, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	html := renderSharedHTML(t, saved)
	start := strings.Index(html, `<section class="shared-code"`)
	section := html[start:start+strings.Index(html[start:], "</section>")+len("</section>")] + "\n"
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
// field, and apart from them those with a different listed wrapper; an
// operation inside a function names that function.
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
		{"js", []string{`<span class="role">Operation</span> at <code>lib/store.js:9</code>, in <code>function findByName(name) {</code>`}},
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
