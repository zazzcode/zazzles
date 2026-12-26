package report

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// This file rebuilds every record on a card or settings row from the page
// alone and compares it with the saved record. A record on
// the page is its own lines, the items its line prints for every record,
// the reason and repair it links to with the parts that reason links to,
// the excerpts its places link to, and its blocks that are one value, or
// the first record's of its group when its "same as" line names them.
// No record may stand for another: what the page gives a
// record must equal what the record holds.

var (
	rbPre       = regexp.MustCompile(`(?s)<(?:pre|p class="where") id="(review-excerpt-\d+)" tabindex="-1"(?: data-not-shown)?>(.*?)</(?:pre|p)>`)
	rbExcerpt   = regexp.MustCompile(`(?s)<p class="(?:location|technical)">([^<]*)(?: · <a data-review-link href="#(review-excerpt-\d+)">shown above</a>)?</p>(?:<(?:pre|p class="where") id="(review-excerpt-\d+)" tabindex="-1"(?: data-not-shown)?>.*?</(?:pre|p)>)?`)
	rbValue     = regexp.MustCompile(`<p>([^<]*) · initial type: <strong>([^<]*)</strong> · type at sink: <strong>([^<]*)</strong> · ([^<]*)</p>`)
	rbPlain     = regexp.MustCompile(`<p>([^<]*)</p>`)
	rbInput     = regexp.MustCompile(`<p class="technical">Input(?: \d+)?</p>`)
	rbArticle   = regexp.MustCompile(`<article class="finding record" id="([^"]+)" tabindex="-1" data-caller-finding="([^"]+)"`)
	rbLine      = regexp.MustCompile(`<details class="evgroup"(?: id="[^"]+")? data-group-unit="([^"]+)"`)
	rbReason    = regexp.MustCompile(`<div class="reason" id="([^"]+)" tabindex="-1">`)
	rbGiven     = regexp.MustCompile(`data-same-as>Given above, the same text: (.*?)\.</p>`)
	rbLink      = regexp.MustCompile(`<a data-review-link href="#([^"]+)">([^<]+)</a>`)
	rbSameAs    = regexp.MustCompile(`data-same-as>Same as the <a data-review-link href="#([^"]+)">`)
	rbCount     = regexp.MustCompile(`<summary>Source &amp; transfer evidence \((\d+) inputs\)</summary>`)
	rbStrategy  = regexp.MustCompile(`<p class="strategy" data-strategy="([^"]*)" data-strategy-established="([^"]*)"[^>]*>(.*?)</p>`)
	rbAlso      = regexp.MustCompile(` · also [^<]* <code>([^<]*)</code>`)
	rbSameWords = regexp.MustCompile(`data-same-as>Same as the <a data-review-link href="#[^"]+">first record of its group</a>: ([^<]*)\.</p>`)
	rbXSS       = regexp.MustCompile(`<p class="technical">Rendering: [^<]*</p>(?:<p>API response candidate: <code>[^<]*</code>\. Producer/field linkage resolved: [^<]*\.</p>)?`)
	rbShared    = regexp.MustCompile(`<p class="shared-links">.*?</p>`)
	rbDeclared  = regexp.MustCompile(`<p>Declared validation: [^<]*</p><p>Declared protection: [^<]*</p>`)
	rbOwnIDs    = regexp.MustCompile(`Invocation context ([^ <]*) · Use ID <code>([^<]*)</code>`)
)

// rbOneValueNames are the blocks of a record that are one value, by the
// names its "same as" line gives them; the observed operation is read with
// the excerpts.
var rbOneValueNames = []string{"model answer", "gaps and judgment", "model-resolved provenance", "rendering", "shared code links", "decision answers and declared checks"}

// rbAssessmentEnds start the parts that follow a record's gaps and
// judgment, in page order.
var rbAssessmentEnds = []string{`<p class="technical">Linked claims `, `<details class="evidence"><summary>Model-resolved provenance · `,
	`<details class="evidence"><summary>Input origin and type evidence · `, `<p class="technical">Rendering: `, `<p class="shared-links">`,
	`<p class="location">Observed operation · `, `<details class="evidence"><summary>Source &amp; transfer evidence (`,
	`<details class="evidence"><summary>Technical record &amp; analysis gaps</summary>`}

// rbOneValue reads the blocks of a record's article that are one value,
// the record's own finding, use and context IDs taken out; a block the
// article does not print is "".
func rbOneValue(art, finding string) map[string]string {
	out := map[string]string{}
	answers := rbBlock(art, `<div class="model-answers"`, "div")
	out["model answer"] = answers
	// Gaps and judgment follow the model answer, or the "same as" line that
	// leaves it out.
	start := strings.Index(art, `<p class="location">Operation `)
	if answers != "" {
		start = strings.Index(art, answers) + len(answers)
	} else if at := strings.Index(art, "data-same-as>Same as the"); at >= 0 {
		start = at + strings.Index(art[at:], "</p>") + len("</p>")
	}
	rest, end := art[start:], len(art)-start
	for _, e := range rbAssessmentEnds {
		if at := strings.Index(rest, e); at >= 0 && at < end {
			end = at
		}
	}
	out["gaps and judgment"] = strings.TrimSpace(rest[:end])
	out["model-resolved provenance"] = rbBlock(art, `<details class="evidence"><summary>Model-resolved provenance · `, "details")
	out["rendering"] = rbXSS.FindString(art)
	out["shared code links"] = rbShared.FindString(art)
	tech := rbBlock(art, `<details class="evidence"><summary>Technical record &amp; analysis gaps</summary>`, "details")
	if at := strings.Index(tech, "<h4>Decision API answers</h4>"); at >= 0 {
		out["decision answers and declared checks"] = tech[at:strings.Index(tech, `<p class="technical">Entry `)]
	}
	out["decision answers and declared checks"] += rbDeclared.FindString(tech)
	ids := []string{finding, ""}
	if m := rbOwnIDs.FindStringSubmatch(tech); m != nil {
		for _, id := range []string{m[2], m[1]} {
			if id != "" {
				ids = append(ids, id, "")
			}
		}
	}
	own := strings.NewReplacer(ids...)
	for name, v := range out {
		out[name] = own.Replace(v)
	}
	return out
}

// savedOneValue renders, for every record on a card or settings row, each
// block that is one value from the record's own data and the run manifest
// the page was rendered with (nil for none), none left out, and reads it as
// rbOneValue reads the page.
func savedOneValue(r *analysis.AnalysisReport, run *analysis.RunManifest) (map[string]map[string]string, error) {
	v, err := BuildReview(r, run)
	if err != nil {
		return nil, err
	}
	var bodies []htmlProblemBody
	for _, c := range v.Cards {
		for _, op := range c.Operations {
			for _, p := range op.Problems {
				bodies = append(bodies, p.Body)
			}
		}
	}
	if v.Settings != nil {
		for _, g := range v.Settings.Groups {
			for _, set := range g.Settings {
				bodies = append(bodies, set.Body)
			}
		}
	}
	out := map[string]map[string]string{}
	for _, body := range bodies {
		for _, rec := range body.records() {
			own := *rec
			own.Same, own.SameAs, own.TechnicalHead, own.SavedText = sameBlocksView{}, nil, true, false
			var b strings.Builder
			if err := htmlReport.ExecuteTemplate(&b, "home-record", &own); err != nil {
				return nil, err
			}
			out[rec.Finding.ID] = rbOneValue(b.String(), rec.Finding.ID)
		}
	}
	return out, nil
}

// rebuiltRecord is what the page gives one record.
type rebuiltRecord struct {
	facts                                     bool
	factHead                                  string
	values, controls, gaps, inputs, cond, ctx []string
	inputCount                                int
	observed                                  string
	reason                                    map[string]string
	savedText                                 *string
	savedNote                                 bool
	unit                                      string
	sameAs                                    string
	sameBlocks                                []string
	blocks                                    map[string]string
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
		if s := rbSameWords.FindStringSubmatch(art); s != nil {
			rec.sameBlocks = strings.Split(html.UnescapeString(s[1]), ", ")
		}
		rec.blocks = rbOneValue(art, page[m[4]:m[5]])
		if r := regexp.MustCompile(`href="#([^"]+)" data-record-reason`).FindStringSubmatch(art); r != nil {
			rec.reason = reasons[r[1]]
		}
		if at := strings.Index(art, `<h4 data-saved-text>`); at >= 0 {
			v := art[at:]
			v = v[strings.Index(v, "</h4>")+len("</h4>"):]
			note := `<p class="where">` + html.EscapeString(savedTextNote) + `</p>`
			rec.savedNote = strings.HasPrefix(v, note)
			v = strings.TrimPrefix(v, note)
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
		first := anchors[rec.sameAs]
		if first == nil {
			continue
		}
		if rec.observed == "" {
			rec.observed = first.observed
		}
		for _, name := range rec.sameBlocks {
			if _, one := first.blocks[name]; one {
				rec.blocks[name] = first.blocks[name]
			}
		}
	}
	return out
}

// assertRebuilt fails t for each difference between the page and the
// saved records.
func assertRebuilt(t *testing.T, page string, r *analysis.AnalysisReport) {
	t.Helper()
	checked, diffs := rebuildDiffs(page, r, nil)
	if checked == 0 {
		t.Error("no record on a card or settings row")
	}
	for _, d := range diffs {
		t.Error(d)
	}
}

// TestHomeRebuiltRecords: every record on a card or a
// settings row, rebuilt from the page alone, equals its saved record, on
// fixtures with list items a later record lacks and a saved fold's first
// record that gives a reason only part of its fold gives, with counts that
// hold and with counts that do not. A group stands once in the counts
// however many reasons its records give.
func TestHomeRebuiltRecords(t *testing.T) {
	for name, r := range map[string]*analysis.AnalysisReport{"origin": originReport(), "reasons": rockReport(), "lists": listsReport(),
		"fold": foldReasonReport(false), "stale fold": foldReasonReport(true), "blocks": blocksReport()} {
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
	// The fold sentence is no reason. It stands on its record, labelled,
	// and with counts that do not hold says so, as entry rows do. Its own
	// first sentence is the reason of its group, or of the members of its
	// fold in other groups.
	for _, stale := range []bool{false, true} {
		r := foldReasonReport(stale)
		page := renderSharedHTML(t, r)
		note := strings.Count(page, `<p class="where">`+html.EscapeString(savedTextNote)+`</p>`)
		if n := strings.Count(page, "This row stands for"); n != 1 || strings.Count(page, `<h4 data-saved-text>`) != 1 || note != map[bool]int{false: 0, true: 1}[stale] {
			t.Errorf("stale %v: the fold sentence is shown %d times, %d with the note", stale, n, note)
		}
		reason := rebuildFromPage(page)[r.Findings[1].ID].reason
		if reason == nil || reason["summary"] != r.Findings[2*9+1].Summary {
			t.Errorf("stale %v: the fold's first record gives the reason %v", stale, reason)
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
