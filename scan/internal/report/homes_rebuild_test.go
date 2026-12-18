package report

import (
	"fmt"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// This file rebuilds every record on a card or settings row from the page
// alone and compares it with the saved record (review pass 3). A record on
// the page is its own lines, the items its line prints for every record,
// the reason and repair it links to with the parts that reason links to,
// and the excerpts its places link to. No record may stand for another:
// what the page gives a record must equal what the record holds.

var (
	rbPre      = regexp.MustCompile(`(?s)<pre id="(review-excerpt-\d+)" tabindex="-1">(.*?)</pre>`)
	rbExcerpt  = regexp.MustCompile(`(?s)<p class="(?:location|technical)">([^<]*)(?: · <a data-review-link href="#(review-excerpt-\d+)">shown above</a>)?</p>(?:<pre id="(review-excerpt-\d+)" tabindex="-1">.*?</pre>)?`)
	rbValue    = regexp.MustCompile(`<p>([^<]*) · initial type: <strong>([^<]*)</strong> · type at sink: <strong>([^<]*)</strong> · ([^<]*)</p>`)
	rbPlain    = regexp.MustCompile(`<p>([^<]*)</p>`)
	rbInput    = regexp.MustCompile(`<p class="technical">Input(?: \d+)?</p>`)
	rbArticle  = regexp.MustCompile(`<article class="finding record" id="([^"]+)" tabindex="-1" data-caller-finding="([^"]+)"`)
	rbLine     = regexp.MustCompile(`<details class="evgroup"(?: id="[^"]+")? data-group-unit="([^"]+)"`)
	rbReason   = regexp.MustCompile(`<div class="reason" id="([^"]+)" tabindex="-1">`)
	rbGiven    = regexp.MustCompile(`data-same-as>Given above, the same text: (.*?)\.</p>`)
	rbLink     = regexp.MustCompile(`<a data-review-link href="#([^"]+)">([^<]+)</a>`)
	rbSameAs   = regexp.MustCompile(`data-same-as>Same as the <a data-review-link href="#([^"]+)">`)
	rbCount    = regexp.MustCompile(`<summary>Source &amp; transfer evidence \((\d+) inputs\)</summary>`)
	rbStrategy = regexp.MustCompile(`<p class="strategy" data-strategy="([^"]*)" data-strategy-established="([^"]*)"[^>]*>(.*?)</p>`)
	rbAlso     = regexp.MustCompile(` · also [^<]* <code>([^<]*)</code>`)
)

// rebuiltRecord is what the page gives one record.
type rebuiltRecord struct {
	facts                                     bool
	factHead                                  string
	values, controls, gaps, inputs, cond, ctx []string
	inputCount                                int
	observed                                  string
	reason                                    map[string]string
	savedText                                 *string
	unit                                      string
	sameAs                                    string
}

// rbBlock returns the element that starts at the first match of open in s,
// up to its matching closing tag (tag), or "".
func rbBlock(s, open, tag string) string {
	at := strings.Index(s, open)
	if at < 0 {
		return ""
	}
	depth, i := 0, at
	for i < len(s) {
		o := strings.Index(s[i:], "<"+tag)
		c := strings.Index(s[i:], "</"+tag+">")
		if c < 0 {
			return s[at:]
		}
		if o >= 0 && o < c {
			depth++
			i += o + 1
			continue
		}
		depth--
		i += c + len("</"+tag+">")
		if depth == 0 {
			return s[at:i]
		}
	}
	return s[at:]
}

// rbExcerpts lists the excerpts of s as head and text, the text from the
// excerpt's first print on the page.
func rbExcerpts(s string, texts map[string]string) []string {
	var out []string
	for _, m := range rbExcerpt.FindAllStringSubmatch(s, -1) {
		anchor := m[2] + m[3]
		out = append(out, html.UnescapeString(m[1])+"\x00"+texts[anchor])
	}
	return out
}

// rbLists adds the list blocks of a record or a line's common part to rec.
// A record's own sources block names its number of inputs.
func rbLists(part string, texts map[string]string, rec *rebuiltRecord) {
	if facts := rbBlock(part, `<details class="evidence"><summary>Input origin and type evidence · `, "details"); facts != "" {
		head, body, _ := strings.Cut(strings.TrimPrefix(facts, `<details class="evidence"><summary>Input origin and type evidence · `), "</summary>")
		if !rec.facts {
			rec.facts, rec.factHead = true, html.UnescapeString(head)
		} else if rec.factHead != html.UnescapeString(head) {
			rec.factHead += " | " + html.UnescapeString(head)
		}
		for _, m := range rbValue.FindAllStringSubmatch(body, -1) {
			rec.values = append(rec.values, html.UnescapeString(strings.Join(m[1:], "\x00")))
		}
		rec.controls = append(rec.controls, rbExcerpts(body, texts)...)
		for _, m := range rbPlain.FindAllStringSubmatch(body, -1) {
			if !strings.HasPrefix(m[1], "Source and type facts are separate") {
				rec.gaps = append(rec.gaps, html.UnescapeString(m[1]))
			}
		}
	}
	if sources := rbBlock(part, `<details class="evidence"><summary>Source &amp; transfer evidence (`, "details"); sources != "" {
		for _, in := range rbInput.Split(sources, -1)[1:] {
			rec.inputs = append(rec.inputs, strings.Join(rbExcerpts(in, texts), "\x01"))
		}
		if m := rbCount.FindStringSubmatch(sources); m != nil {
			rec.inputCount, _ = strconv.Atoi(m[1])
		}
	}
	tech := rbBlock(part, `<details class="evidence"><summary>Technical record &amp; analysis gaps</summary>`, "details")
	if tech == "" {
		tech = rbBlock(part, `<details class="evidence"><summary>Conditional paths &amp; source context</summary>`, "details")
	}
	ctx := rbBlock(tech, `<details><summary>Additional source context</summary>`, "details")
	if at := strings.Index(tech, "<h4>Conditional value paths</h4>"); at >= 0 {
		cond := tech[at:]
		if end := strings.Index(cond, "<details>"); end >= 0 {
			cond = cond[:end]
		}
		rec.cond = append(rec.cond, rbExcerpts(cond, texts)...)
	}
	rec.ctx = append(rec.ctx, rbExcerpts(ctx, texts)...)
}

// rbReasonParts reads a reason's head: title, summary, the two facets,
// what remains and the repair, each "" when the head does not print it.
func rbReasonParts(head string) (map[string]string, []string) {
	parts := map[string]string{}
	title := regexp.MustCompile(`<h4 class="reason-title">(.*?)</h4>`).FindStringSubmatch(head)
	if title != nil {
		parts["title"] = html.UnescapeString(title[1])
	}
	rest := head[strings.Index(head, "</h4>")+len("</h4>"):]
	var given []string
	if g := rbGiven.FindStringSubmatch(rest); g != nil && strings.HasPrefix(rest, `<p class="where" data-same-as>`) {
		for _, l := range rbLink.FindAllStringSubmatch(g[1], -1) {
			given = append(given, l[1], l[2])
		}
		rest = rest[strings.Index(rest, "</p>")+len("</p>"):]
	}
	if strings.HasPrefix(rest, "<p>") {
		parts["summary"] = html.UnescapeString(rest[3:strings.Index(rest, "</p>")])
	}
	for name, open := range map[string]string{"input validation": `<div class="facet"><h4>Input validation</h4><p>`, "protection at this use": `<div class="facet"><h4>Protection at this use</h4><p>`, "what remains": `<p class="uncertainty">`} {
		if at := strings.Index(head, open); at >= 0 {
			v := head[at+len(open):]
			parts[name] = html.UnescapeString(v[:strings.Index(v, "</p>")])
		}
	}
	// The repair is what follows what remains, or the facets.
	repair := head
	for _, after := range []string{`<p class="uncertainty">`, `<div class="facets">`} {
		if at := strings.Index(repair, after); at >= 0 {
			repair = repair[at:]
			repair = repair[strings.Index(repair, "</p>")+len("</p>"):]
			if after == `<div class="facets">` {
				repair = repair[strings.Index(repair, "</div></div>")+len("</div></div>"):]
			}
			break
		}
	}
	if strings.Contains(repair, "<h4>") {
		parts["repair"] = html.UnescapeString(repair)
	}
	return parts, given
}

// rbRepair is the repair of a finding as the page reads it: strategy,
// title, steps and example.
func rbRepair(f *analysis.Finding) string {
	var b strings.Builder
	if s := f.Strategy; s != nil && s.Primary != nil && *s.Primary != "" {
		fmt.Fprintf(&b, "strategy %s %v also %v\n", *s.Primary, s.Established, s.Also)
	}
	// The page prints an example's status with the example only.
	status := ""
	if f.Recommendations.Example != "" {
		status = f.Recommendations.ExampleStatus
	}
	fmt.Fprintf(&b, "%s\n%q\n%q %q", f.Recommendations.Title, f.Recommendations.Actions, f.Recommendations.Example, status)
	return b.String()
}

// rbRepairOnPage reads the same from the page's repair part.
func rbRepairOnPage(part string) string {
	var b strings.Builder
	if m := rbStrategy.FindStringSubmatch(part); m != nil {
		var also []string
		for _, a := range rbAlso.FindAllStringSubmatch(m[3], -1) {
			also = append(also, a[1])
		}
		fmt.Fprintf(&b, "strategy %s %s also %v\n", m[1], m[2], also)
		part = part[strings.Index(part, m[0])+len(m[0]):]
	}
	title := regexp.MustCompile(`<h4>(.*?)</h4>`).FindStringSubmatch(part)
	var actions []string
	if ul := rbBlock(part, "<ul>", "ul"); ul != "" {
		for _, li := range regexp.MustCompile(`(?s)<li>(.*?)</li>`).FindAllStringSubmatch(ul, -1) {
			actions = append(actions, html.UnescapeString(li[1]))
		}
	}
	example, status := "", ""
	if m := regexp.MustCompile(`(?s)<summary>Illustrative remediation example · unverified</summary><pre>(.*?)</pre><p class="technical">(.*?)</p>`).FindStringSubmatch(part); m != nil {
		example, status = html.UnescapeString(m[1]), html.UnescapeString(m[2])
	}
	t := ""
	if title != nil {
		t = html.UnescapeString(title[1])
	}
	fmt.Fprintf(&b, "%s\n%q\n%q %q", t, actions, example, status)
	return b.String()
}

// rebuildFromPage reads every record on a card or settings row from page.
func rebuildFromPage(page string) map[string]*rebuiltRecord {
	texts := map[string]string{}
	for _, m := range rbPre.FindAllStringSubmatch(page, -1) {
		texts[m[1]] = html.UnescapeString(m[2])
	}
	// Reasons: their parts, then the parts they link to.
	reasons := map[string]map[string]string{}
	givens := map[string][]string{}
	for _, m := range rbReason.FindAllStringSubmatchIndex(page, -1) {
		rest := page[m[1]:]
		end := strings.Index(rest, `<details class="evgroup"`)
		if a := strings.Index(rest, `<span class="alias"`); a >= 0 && a < end {
			end = a
		}
		reasons[page[m[2]:m[3]]], givens[page[m[2]:m[3]]] = rbReasonParts(rest[:end])
	}
	for id, given := range givens {
		for n := 0; n < len(given); n += 2 {
			if _, own := reasons[id][given[n+1]]; !own {
				reasons[id][given[n+1]] = reasons[given[n]][given[n+1]]
			}
		}
	}
	lines := rbLine.FindAllStringSubmatchIndex(page, -1)
	out := map[string]*rebuiltRecord{}
	articles := rbArticle.FindAllStringSubmatchIndex(page, -1)
	for _, m := range articles {
		art := page[m[0]:]
		art = art[:strings.Index(art, "</article>")]
		rec := &rebuiltRecord{}
		// The line the record stands on, and what it prints for every record.
		var line []int
		for _, l := range lines {
			if l[0] < m[0] {
				line = l
			}
		}
		if line != nil {
			rec.unit = page[line[2]:line[3]]
			head := page[line[1]:]
			head = head[:strings.Index(head, "<article")]
			if at := strings.Index(head, `<div class="common" data-group-common>`); at >= 0 {
				common := head[at:]
				rbLists(common[:strings.Index(common, "</div>")], texts, rec)
			}
		}
		rbLists(art, texts, rec)
		if rec.inputCount == 0 {
			rec.inputCount = len(rec.inputs)
		}
		for _, e := range rbExcerpts(art, texts) {
			if strings.HasPrefix(e, "Observed operation · ") {
				rec.observed = e
			}
		}
		if s := rbSameAs.FindStringSubmatch(art); s != nil {
			rec.sameAs = s[1]
		}
		if r := regexp.MustCompile(`href="#([^"]+)" data-record-reason`).FindStringSubmatch(art); r != nil {
			rec.reason = reasons[r[1]]
		}
		if at := strings.Index(art, `<h4 data-saved-text>`); at >= 0 {
			v := art[at:]
			v = v[strings.Index(v, "<p>")+3:]
			text := html.UnescapeString(v[:strings.Index(v, "</p>")])
			rec.savedText = &text
		}
		out[page[m[4]:m[5]]] = rec
	}
	// A block equal to the group's first record's is read there.
	anchors := map[string]*rebuiltRecord{}
	for _, m := range articles {
		anchors[page[m[2]:m[3]]] = out[page[m[4]:m[5]]]
	}
	for _, rec := range out {
		if rec.observed == "" && rec.sameAs != "" && anchors[rec.sameAs] != nil {
			rec.observed = anchors[rec.sameAs].observed
		}
	}
	return out
}

// savedEvidence is the evidence a saved record holds, as the page prints
// it.
func savedEvidence(u *analysis.CandidateUse) *rebuiltRecord {
	rec := &rebuiltRecord{inputCount: len(u.Dependencies)}
	text := func(head string, e analysis.Evidence) string { return head + "\x00" + e.Text }
	if f := u.InputFacts; f != nil {
		rec.facts, rec.factHead = true, f.Acquisition
		if f.Framework != "" {
			rec.factHead += " / " + f.Framework
		}
		for _, v := range f.Values {
			rec.values = append(rec.values, strings.Join([]string{v.Origin, v.InitialType, v.SinkType, fmt.Sprintf("%s:%d", v.Source.Span.File, v.Source.Span.StartLine)}, "\x00"))
		}
		for _, c := range f.Controls {
			rec.controls = append(rec.controls, text(controlHead(c), c))
		}
		for _, g := range f.Gaps {
			rec.gaps = append(rec.gaps, g.Kind+": "+g.Detail)
		}
	}
	type place struct {
		file       string
		start, end int
		text       string
	}
	at := func(e analysis.Evidence) place { return place{e.Span.File, e.Span.StartByte, e.Span.EndByte, e.Text} }
	shown := map[place]bool{at(u.Sink): true}
	for _, d := range u.Dependencies {
		in := []string{text(spanWords(d.Source.Span), d.Source)}
		shown[at(d.Source)] = true
		for _, t := range d.Transfers {
			in = append(in, text(controlHead(t), t))
			shown[at(t)] = true
		}
		rec.inputs = append(rec.inputs, strings.Join(in, "\x01"))
	}
	if u.InputFacts != nil {
		for _, c := range u.InputFacts.Controls {
			shown[at(c)] = true
		}
	}
	if u.Completeness != nil {
		for _, e := range u.Completeness.Evidence["conditional_value"] {
			rec.cond = append(rec.cond, text(spanWords(e.Span), e))
			shown[at(e)] = true
		}
	}
	// Additional context lists each place once, and no place the record
	// shows otherwise.
	for _, e := range u.Context {
		if !shown[at(e)] {
			shown[at(e)] = true
			rec.ctx = append(rec.ctx, text(spanWords(e.Span), e))
		}
	}
	rec.observed = text("Observed operation · "+spanWords(u.Sink.Span), u.Sink)
	return rec
}

// rebuildDiffs compares every record on a card or settings row of page with
// the saved record of r and returns the differences, with the number of
// records compared.
func rebuildDiffs(page string, r *analysis.AnalysisReport) (int, []string) {
	h, err := analysis.BuildHomes(r)
	if err != nil {
		return 0, []string{err.Error()}
	}
	got := rebuildFromPage(page)
	units := map[string][]int{}
	var diffs []string
	checked := 0
	bag := func(l []string) []string { l = slices.Clone(l); slices.Sort(l); return l }
	for i := range r.Findings {
		f := &r.Findings[i]
		if k := h.Of[i].Kind; k != analysis.HomeCard && k != analysis.HomeSetting {
			continue
		}
		rec := got[f.ID]
		if rec == nil {
			diffs = append(diffs, f.ID+": not on its card or row")
			continue
		}
		checked++
		units[rec.unit] = append(units[rec.unit], i)
		want := savedEvidence(&r.Uses[h.Use[i]])
		for _, c := range []struct {
			name      string
			got, want []string
		}{{"input values", rec.values, want.values}, {"controls", rec.controls, want.controls}, {"gaps", rec.gaps, want.gaps},
			{"inputs", rec.inputs, want.inputs}, {"conditional paths", rec.cond, want.cond}, {"context places", rec.ctx, want.ctx}} {
			if !slices.Equal(bag(c.got), bag(c.want)) {
				diffs = append(diffs, fmt.Sprintf("%s: %s on the page %q, saved %q", f.ID, c.name, bag(c.got), bag(c.want)))
			}
		}
		if rec.facts != want.facts || rec.factHead != want.factHead {
			diffs = append(diffs, fmt.Sprintf("%s: input facts on the page %v %q, saved %v %q", f.ID, rec.facts, rec.factHead, want.facts, want.factHead))
		}
		if rec.inputCount != want.inputCount {
			diffs = append(diffs, fmt.Sprintf("%s: %d inputs on the page, saved %d", f.ID, rec.inputCount, want.inputCount))
		}
		if rec.observed != want.observed {
			diffs = append(diffs, fmt.Sprintf("%s: observed operation on the page %q, saved %q", f.ID, rec.observed, want.observed))
		}
		// The reason and repair it links to are its own.
		if rec.reason == nil {
			diffs = append(diffs, f.ID+": links to no reason")
			continue
		}
		for name, value := range map[string]string{"title": f.Title, "input validation": f.Validation, "protection at this use": f.Protection} {
			if rec.reason[name] != value {
				diffs = append(diffs, fmt.Sprintf("%s: %s on the page %q, saved %q", f.ID, name, rec.reason[name], value))
			}
		}
		if remains := f.Uncertainty; f.Status != "not_applicable" && rec.reason["what remains"] != remains || f.Status == "not_applicable" && rec.reason["what remains"] != "" {
			diffs = append(diffs, fmt.Sprintf("%s: what remains on the page %q, saved %q", f.ID, rec.reason["what remains"], remains))
		}
		if got := rbRepairOnPage(rec.reason["repair"]); got != rbRepair(f) {
			diffs = append(diffs, fmt.Sprintf("%s: repair on the page %q, saved %q", f.ID, got, rbRepair(f)))
		}
		if !foldRepresentative(f) {
			if rec.reason["summary"] != f.Summary {
				diffs = append(diffs, fmt.Sprintf("%s: summary on the page %q, saved %q", f.ID, rec.reason["summary"], f.Summary))
			}
			if rec.savedText != nil {
				diffs = append(diffs, f.ID+": labelled saved text on a record that holds no fold")
			}
		}
	}
	// A saved fold's first record: its reason prints no text of the fold,
	// only the summary of another record of its group that its own begins
	// with, or none; its saved text stands on it, labelled, exactly when its
	// counts hold for the records of its group.
	for _, members := range units {
		for _, i := range members {
			f := &r.Findings[i]
			if !foldRepresentative(f) {
				continue
			}
			rec := got[f.ID]
			if s := rec.reason["summary"]; s != "" && !slices.ContainsFunc(members, func(j int) bool {
				return j != i && !foldRepresentative(&r.Findings[j]) && r.Findings[j].Summary == s && strings.HasPrefix(f.Summary, s)
			}) {
				diffs = append(diffs, fmt.Sprintf("%s: its reason prints %q, not the summary of another record of its group", f.ID, s))
			}
			var others []string
			for _, j := range members {
				if j != i {
					others = append(others, r.Uses[h.Use[j]].ID)
				}
			}
			fold := slices.Clone(f.GroupedUseIDs)
			slices.Sort(fold)
			slices.Sort(others)
			fresh := slices.Equal(fold, others)
			switch {
			case fresh && (rec.savedText == nil || *rec.savedText != f.Summary):
				diffs = append(diffs, f.ID+": its saved text, whose counts hold, is not on the record")
			case !fresh && rec.savedText != nil:
				diffs = append(diffs, f.ID+": its saved text, whose counts do not hold, is on the record")
			}
		}
	}
	return checked, diffs
}

// assertRebuilt fails t for each difference between the page and the
// saved records.
func assertRebuilt(t *testing.T, page string, r *analysis.AnalysisReport) {
	t.Helper()
	checked, diffs := rebuildDiffs(page, r)
	if checked == 0 {
		t.Error("no record on a card or settings row")
	}
	for _, d := range diffs {
		t.Error(d)
	}
}

// TestHomeRebuiltRecords (review pass 3): every record on a card or a
// settings row, rebuilt from the page alone, equals its saved record, on
// the fixtures of the earlier passes and on the forms each pass found: a
// first record with list items a later record lacks, a saved fold's first
// record that gives a reason only part of its fold gives, with counts that
// hold and with counts that do not. A group stands once in the counts
// however many reasons its records give.
func TestHomeRebuiltRecords(t *testing.T) {
	for name, r := range map[string]*analysis.AnalysisReport{"origin": originReport(), "reasons": rockReport(), "lists": listsReport(),
		"fold": foldReasonReport(false), "stale fold": foldReasonReport(true)} {
		t.Run(name, func(t *testing.T) {
			assertRebuilt(t, renderSharedHTML(t, r), r)
		})
	}
	// The first record of line 40 has a control, a gap and a context place
	// that no other record has; the line prints what all have once, and no
	// other record is given what only the first has.
	r := listsReport()
	page := renderSharedHTML(t, r)
	for n := 1; n < 11; n++ {
		art := page[strings.Index(page, `id="`+reviewAnchor("finding", r.Findings[2*n+1].ID)+`"`):]
		art = art[:strings.Index(art, "</article>")]
		if strings.Contains(art, "requireUser(req)") || strings.Contains(art, "Input origin") && n != 2 || strings.Contains(art, "data-same-as") && strings.Contains(art, "input origin") {
			t.Errorf("record %d is given evidence of the first record", n)
		}
	}
	common := page[strings.Index(page, "data-group-common>"):]
	common = common[:strings.Index(common, "</div>")]
	if !strings.Contains(common, "validate(req.body)") || strings.Contains(common, "requireUser(req)") || strings.Contains(common, "audit(req)") {
		t.Errorf("the line does not print exactly the common control: %s", common)
	}
	// The fold sentence is no reason; with counts that hold it stands on its
	// record, labelled, and with counts that do not, nowhere.
	for stale, want := range map[bool]int{false: 1, true: 0} {
		page := renderSharedHTML(t, foldReasonReport(stale))
		if n := strings.Count(page, "This row stands for"); n != want || strings.Count(page, `<h4 data-saved-text>`) != want {
			t.Errorf("stale %v: the fold sentence is shown %d times", stale, n)
		}
	}
	// One origin group: one displayed group, whether its records give one
	// reason or seven.
	counts := regexp.MustCompile(`data-review-count="displayed-groups">(\d+)<`)
	one, seven := counts.FindStringSubmatch(renderSharedHTML(t, homePageReport())), counts.FindStringSubmatch(renderSharedHTML(t, rockReport()))
	if one == nil || seven == nil || one[1] != seven[1] {
		t.Errorf("displayed groups: %v with one reason, %v with seven", one, seven)
	}
}

// listsReport is homePageReport whose eleven records of notify() line 40,
// one origin group with one reason, have input facts: every record the
// control
// validate(req.body); the first record also requireUser(req), a gap and a
// context place of its own; record 2 also audit(req).
func listsReport() *analysis.AnalysisReport {
	r := homePageReport()
	ev := func(kind, text string, line, start int) analysis.Evidence {
		return analysis.Evidence{Kind: kind, Text: text, SHA256: homeTestDigest, Span: analysis.Span{File: "lib/notify.js", StartLine: line, EndLine: line, StartByte: start, EndByte: start + len(text)}}
	}
	validate, user, audit := ev("validation", "validate(req.body)", 30, 700), ev("authorization_context", "requireUser(req)", 31, 730), ev("logging", "audit(req)", 32, 760)
	for n := range 11 {
		r.Findings[2*n+1].Title = "Log line built from request input"
		u := &r.Uses[2*n+1]
		u.InputFacts = &analysis.InputFacts{Version: 1, Acquisition: "http", Framework: "express", Controls: []analysis.Evidence{validate}}
		u.Context = []analysis.Evidence{ev("function", "function notify(q) {}", 16, 300)}
		switch n {
		case 0:
			u.InputFacts.Controls = append(u.InputFacts.Controls, user)
			u.InputFacts.Gaps = []analysis.Gap{{Kind: "unresolved_call", Detail: "requireUser is not resolved"}}
			u.Context = append(u.Context, ev("function", "function requireUser(req) {}", 50, 1200))
		case 2:
			u.InputFacts.Controls = append(u.InputFacts.Controls, audit)
		}
	}
	return r
}

// foldReasonReport is rockReport whose first record of line 40 is a saved
// fold of the ten others: its summary is that of record 9, which gives the
// same reason, followed by the fold's sentence. stale leaves five records
// out of the fold, so its counts no longer hold.
func foldReasonReport(stale bool) *analysis.AnalysisReport {
	r := rockReport()
	first := &r.Findings[1]
	first.Uncertainty = r.Findings[2*9+1].Uncertainty
	first.Summary = r.Findings[2*9+1].Summary + " This row stands for 11 records from 11 entries."
	for n := 1; n < 11; n++ {
		if stale && n > 5 {
			continue
		}
		f := &r.Findings[2*n+1]
		f.GroupedInto = first.ID
		first.GroupedUseIDs = append(first.GroupedUseIDs, f.UseID)
	}
	return r
}
