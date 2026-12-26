package report

import (
	"bytes"
	"fmt"
	"html/template"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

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

// TestHomeGroupLines: on a card the reason and repair of a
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

// TestHomeOwnReasons: every record of one origin group gives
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
