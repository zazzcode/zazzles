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
// the excerpts its places link to, and its blocks that are one value, or
// the first record's of its group when its "same as" line names them
// (review pass 4). No record may stand for another: what the page gives a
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

// savedEvidence is the evidence a saved record holds, as the page prints
// it.
func savedEvidence(u *analysis.CandidateUse) *rebuiltRecord {
	rec := &rebuiltRecord{inputCount: len(u.Dependencies)}
	text := func(head string, e analysis.Evidence) string { return head + "\x00" + printedText(e) }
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
	at := func(e analysis.Evidence) place {
		return place{e.Span.File, e.Span.StartByte, e.Span.EndByte, printedText(e)}
	}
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
// the saved record of r, and the run manifest the page was rendered with
// (nil for none), and returns the differences, with the number of records
// compared.
func rebuildDiffs(page string, r *analysis.AnalysisReport, run *analysis.RunManifest) (int, []string) {
	h, err := analysis.BuildHomes(r)
	if err != nil {
		return 0, []string{err.Error()}
	}
	got := rebuildFromPage(page)
	saved, err := savedOneValue(r, run)
	if err != nil {
		return 0, []string{err.Error()}
	}
	problemOf := map[int][]int{}
	for p := range h.Problems {
		for _, i := range h.Problems[p].Records {
			problemOf[i] = h.Problems[p].Records
		}
	}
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
		// Each block that is one value: its own, or the first record's when
		// its "same as" line names it, equals the block of its own data.
		for _, name := range rbOneValueNames {
			if rec.blocks[name] != saved[f.ID][name] {
				diffs = append(diffs, fmt.Sprintf("%s: %s on the page %q, saved %q", f.ID, name, rec.blocks[name], saved[f.ID][name]))
			}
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
	// only the summary of another record that its own begins with and whose
	// other parts are equal, of its group or a member of its fold in the
	// problem, when there is one; its saved text stands on it, labelled,
	// with the note that its counts are not current exactly when they do not
	// hold for the records of its group.
	for _, members := range units {
		for _, i := range members {
			f := &r.Findings[i]
			if !foldRepresentative(f) {
				continue
			}
			rec := got[f.ID]
			if d := foldReasonDiff(r, i, members, problemOf[i], rec.reason["summary"]); d != "" {
				diffs = append(diffs, d)
			}
			switch stale := foldStale(r, h, i, members); {
			case rec.savedText == nil || *rec.savedText != f.Summary:
				diffs = append(diffs, f.ID+": its saved text is not on the record")
			case rec.savedNote != stale:
				diffs = append(diffs, fmt.Sprintf("%s: its saved text says its counts are not current: %v, they hold: %v", f.ID, rec.savedNote, !stale))
			}
		}
	}
	return checked, diffs
}

// foldStale reports a saved fold's first record i whose fold is not the
// other records of its group.
func foldStale(r *analysis.AnalysisReport, h *analysis.Homes, i int, group []int) bool {
	var others []string
	for _, j := range group {
		if j != i {
			others = append(others, r.Uses[h.Use[j]].ID)
		}
	}
	fold := slices.Clone(r.Findings[i].GroupedUseIDs)
	slices.Sort(fold)
	slices.Sort(others)
	return !slices.Equal(fold, others)
}

// foldReasonDiff checks the summary a saved fold's first record i gives as
// its reason: the summary of a record of its group, or else of a member of
// its fold in the problem, that is no fold's first record, that its own
// summary begins with, and whose other reason parts equal its own; "" when
// there is none. It returns the difference, or "".
func foldReasonDiff(r *analysis.AnalysisReport, i int, group, problem []int, got string) string {
	f := &r.Findings[i]
	var bases []string
	for _, j := range append(slices.Clone(group), problem...) {
		o := &r.Findings[j]
		member := slices.Contains(group, j) || slices.Contains(f.GroupedUseIDs, o.UseID)
		if j != i && member && !foldRepresentative(o) && o.Summary != "" && strings.HasPrefix(f.Summary, o.Summary) && reasonKey(f, o.Summary) == reasonKey(o, o.Summary) {
			bases = append(bases, o.Summary)
		}
	}
	if len(bases) == 0 && got != "" || len(bases) > 0 && !slices.Contains(bases, got) {
		return fmt.Sprintf("%s: its reason prints %q, the record's own summary among others is one of %q", f.ID, got, bases)
	}
	return ""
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

// TestHomeRebuiltRecords (review pass 3): every record on a card or a
// settings row, rebuilt from the page alone, equals its saved record, on
// the fixtures of the earlier passes and on the forms each pass found: a
// first record with list items a later record lacks, a saved fold's first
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

// blocksReport is homePageReport whose eleven records of notify() line 18,
// one origin group with one reason, have input facts and differ from the
// group's first record in one block each: record 4 in the input facts head
// (koa, not express), record 5 in its model answer, record 6 in its gaps
// and judgment, record 7 in its model-resolved provenance, record 8 in its
// rendering, record 9 in its decision answers, and records 2 and 3 in their
// shared code links (a wrapper of entries r02 and r03). The setting
// csrf_disabled is carried by r00 and by r01, whose record has a gap: a
// settings row of two records. At the entry r05 a saved fold of two records
// names a third record, at another home: its counts do not hold there.
func blocksReport() *analysis.AnalysisReport {
	r := homePageReport()
	confidence := 0.75
	for n := range 11 {
		u, f := &r.Uses[2*n], &r.Findings[2*n]
		f.Title = "Query built from request input"
		u.InputFacts = &analysis.InputFacts{Version: 1, Acquisition: "http", Framework: "express"}
		switch n {
		case 4:
			u.InputFacts.Framework = "koa"
		case 5:
			u.Assessment.Status = "completed"
			u.Assessment.Answers = map[string]string{"exposure": "reachable"}
		case 6:
			u.Gaps = []analysis.Gap{{Kind: "unresolved_call", Detail: "q is built by an unresolved call"}}
			u.Assessment.Reason = "the policy of this record"
		case 7:
			f.ModelResolved = &analysis.ModelResolvedMark{Provider: "gemini", Model: "gemini-decision-1", QuestionVersions: []string{"v1"}, Questions: []string{"exposure"}, CitedIDs: []string{"e1"}}
		case 8:
			u.XSS = &analysis.XSSFacts{Type: "reflected", OutputContext: "html", Protection: "none"}
		case 9:
			u.Assessment.AnswerDetails = map[string]analysis.AnswerDetail{"exposure": {Choice: "reachable", Confidence: &confidence}}
		}
	}
	wrapper := analysis.Evidence{Kind: "wrapper_definition", Text: "function wrap(h) {}", SHA256: homeTestDigest, Span: analysis.Span{File: "lib/wrap.js", StartLine: 1, EndLine: 1, StartByte: 0, EndByte: 19}}
	for _, entry := range []string{"r02", "r03"} {
		r.Registrations = append(r.Registrations, analysis.EntryRegistration{ID: "reg-" + entry, EntryID: entry, DerivedFrom: []analysis.Evidence{wrapper}})
	}
	n := len(r.Uses)
	setting := r.Uses[n-4]
	setting.ID, setting.EntryID, setting.InvocationContextID = fmt.Sprintf("use-%03d", n), "r01", "ctx-r01"
	setting.Gaps = []analysis.Gap{{Kind: "unresolved_value", Detail: "the setting is read from the environment"}}
	finding := r.Findings[n-4]
	finding.ID, finding.UseID, finding.EntryID = "finding-"+setting.ID, setting.ID, "r01"
	r.Uses, r.Findings = append(r.Uses, setting), append(r.Findings, finding)
	for i := range r.Uses {
		if r.Uses[i].Sink.Span.File != "routes/r05.js" {
			continue
		}
		member := r.Uses[i]
		member.ID = fmt.Sprintf("use-%03d", len(r.Uses))
		f := r.Findings[i]
		f.ID, f.UseID, f.GroupedInto, f.Summary = "finding-"+member.ID, member.ID, r.Findings[i].ID, "The second query of this route."
		rep := &r.Findings[i]
		rep.Summary, rep.GroupedUseIDs = "This row stands for 3 records.", []string{member.ID, r.Uses[0].ID}
		r.Uses, r.Findings = append(r.Uses, member), append(r.Findings, f)
		break
	}
	r.SharedCode = analysis.SharedCode(r)
	return r
}

// foldReasonReport is rockReport whose first record of line 40 is a saved
// fold of the ten others: its summary is that of record 9, which gives the
// same reason, followed by the fold's sentence. stale gives records 6 to 10
// another value origin, so the fold spans two origin groups and its counts
// no longer hold; record 9 is then in the other group.
func foldReasonReport(stale bool) *analysis.AnalysisReport {
	r := rockReport()
	first := &r.Findings[1]
	first.Uncertainty = r.Findings[2*9+1].Uncertainty
	first.Summary = r.Findings[2*9+1].Summary + " This row stands for 11 records from 11 entries."
	for n := 1; n < 11; n++ {
		f := &r.Findings[2*n+1]
		f.GroupedInto = first.ID
		first.GroupedUseIDs = append(first.GroupedUseIDs, f.UseID)
		if stale && n > 5 {
			source := analysis.Evidence{Kind: "request_body", Text: "req.body.m", SHA256: homeTestDigest, Span: analysis.Span{File: "routes/m.js", StartLine: 5, EndLine: 5, StartByte: 50, EndByte: 60}}
			r.Uses[2*n+1].Dependencies = []analysis.Dependency{{SinkSlot: "arg0", Source: source}}
		}
	}
	return r
}

// The text output, rebuilt record by record (review pass 4): every record
// writes its own values on its own lines, and none is compared with
// another. Only the summary of a reason is written once in a problem and
// named by number.

var (
	txTitle      = regexp.MustCompile(`^([a-z_]+): (.*) \[([a-z_]+)\] id=(\S+)(?: summary=(\d+))?$`)
	txSummary    = regexp.MustCompile(`^summary (\d+):(?: (.*))?$`)
	txGroup      = regexp.MustCompile(`^group \[[a-z_]+\] check=\S* origin=".*" records=(\d+)$`)
	txUse        = regexp.MustCompile(`^entry=(\S*) context=(\S*) (\S*) (.*):(\d+) sources=(\d+) gaps=(\d+) judge=(\S*)$`)
	txAssessment = regexp.MustCompile(`^assessment=(\S*) \((.*)\) blocking=(\d+) linked=(\d+)$`)
	txResolved   = regexp.MustCompile(`^model-resolved=([^/]*)/(.*) versions=(\S*) cited=(.*)$`)
	txCheck      = regexp.MustCompile(`^check=(\S*) finding=(\S*) protection=(\S*) blockers=(\d+)$`)
)

// textRebuilt is what the text gives one record.
type textRebuilt struct {
	recordType, title, status string
	// summary is the numbered summary a record in a problem names, or the
	// summary a record at an entry writes; saved is a saved fold's text,
	// stale its note that the counts are not current.
	summary *string
	saved   *string
	stale   bool
	// values are the record's value lines; group and problem the records
	// of its group and problem part, by finding ID, at an entry none.
	values         []string
	group, problem *[]string
	inProblem      bool
}

// rebuildFromText reads every record of a text report, with the
// differences in its structure: a record written twice, a group whose
// count is not the records under it, a summary named before it is written.
func rebuildFromText(text string) (map[string]*textRebuilt, []string) {
	out := map[string]*textRebuilt{}
	var diffs []string
	lines := strings.Split(text, "\n")
	var problem *[]string
	var group *[]string
	want := 0
	summaries := map[string]string{}
	closeGroup := func() {
		if group != nil && len(*group) != want {
			diffs = append(diffs, fmt.Sprintf("a group of %d records has %d under it: %v", want, len(*group), *group))
		}
		group = nil
	}
	for n := 0; n < len(lines); n++ {
		line := lines[n]
		switch {
		case strings.HasPrefix(line, "problem ") || strings.HasPrefix(line, "setting ") || strings.HasPrefix(line, "settings group ") ||
			strings.HasPrefix(line, "place ") || strings.HasPrefix(line, "caller ") || strings.HasPrefix(line, "entry ") || strings.HasPrefix(line, "check "):
			closeGroup()
			if strings.HasPrefix(line, "problem ") || strings.HasPrefix(line, "setting ") {
				problem, summaries = &[]string{}, map[string]string{}
			} else {
				problem = nil
			}
			continue
		}
		if m := txGroup.FindStringSubmatch(line); m != nil {
			closeGroup()
			group = &[]string{}
			want, _ = strconv.Atoi(m[1])
			continue
		}
		m := txTitle.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		rec := &textRebuilt{recordType: m[1], title: m[2], status: m[3]}
		if out[m[4]] != nil {
			diffs = append(diffs, m[4]+": written twice")
		}
		out[m[4]] = rec
		// The record's lines of text, up to its values.
		var body []string
		for n++; n < len(lines) && !strings.HasPrefix(lines[n], "entry="); n++ {
			body = append(body, lines[n])
		}
		if m[5] != "" {
			if group == nil || problem == nil {
				diffs = append(diffs, m[4]+": a numbered summary outside a group")
				continue
			}
			rec.inProblem = true
			*group, *problem = append(*group, m[4]), append(*problem, m[4])
			rec.group, rec.problem = group, problem
			if len(body) > 0 {
				if s := txSummary.FindStringSubmatch(body[0]); s != nil && s[1] == m[5] {
					text := []string{s[2]}
					for body = body[1:]; len(body) > 0 && !strings.HasPrefix(body[0], savedTextHead); body = body[1:] {
						text = append(text, body[0])
					}
					if _, seen := summaries[m[5]]; seen {
						diffs = append(diffs, fmt.Sprintf("%s: summary %s written again", m[4], m[5]))
					}
					summaries[m[5]] = strings.Join(text, "\n")
				}
			}
			s, ok := summaries[m[5]]
			if !ok {
				diffs = append(diffs, fmt.Sprintf("%s: names summary %s, which its problem does not write before", m[4], m[5]))
			}
			rec.summary = &s
		} else {
			problem = nil
		}
		if len(body) > 0 && strings.HasPrefix(body[0], savedTextHead) {
			rec.stale = body[0] == savedTextHead+": "+savedTextNote
			saved := strings.Join(body[1:], "\n")
			rec.saved = &saved
		} else if !rec.inProblem {
			text := strings.Join(body, "\n")
			rec.summary = &text
		} else if len(body) > 0 {
			diffs = append(diffs, fmt.Sprintf("%s: lines %q that are neither its summary nor its saved text", m[4], body))
		}
		for ; n < len(lines) && lines[n] != "" && (strings.HasPrefix(lines[n], "entry=") || strings.HasPrefix(lines[n], "assessment=") ||
			strings.HasPrefix(lines[n], "sensitive-field-entries=") || strings.HasPrefix(lines[n], "model-resolved=") || strings.HasPrefix(lines[n], "check=")); n++ {
			rec.values = append(rec.values, lines[n])
		}
		n--
	}
	closeGroup()
	return out, diffs
}

// textValueDiffs compares the value lines of a record with the saved record.
func textValueDiffs(f *analysis.Finding, u *analysis.CandidateUse, values []string) []string {
	var diffs []string
	got := map[string][]string{}
	for _, v := range values {
		for name, re := range map[string]*regexp.Regexp{"use": txUse, "assessment": txAssessment, "resolved": txResolved, "check": txCheck} {
			if m := re.FindStringSubmatch(v); m != nil {
				got[name] = m[1:]
			}
		}
		if s, ok := strings.CutPrefix(v, "sensitive-field-entries="); ok {
			got["sensitive"] = strings.Split(s, ",")
		}
	}
	want := map[string][]string{
		"use": {u.EntryID, u.InvocationContextID, u.Kind, u.Sink.Span.File, strconv.Itoa(u.Sink.Span.StartLine), strconv.Itoa(len(u.Dependencies)),
			strconv.Itoa(len(u.Gaps)), u.Assessment.Status},
		"assessment": {f.AssessmentState, assessmentLabel(f.AssessmentState), strconv.Itoa(len(f.BlockingEvidence)), strconv.Itoa(len(f.LinkedUseIDs))},
	}
	if len(u.SensitiveFieldEntries) > 0 {
		want["sensitive"] = u.SensitiveFieldEntries
	}
	if m := f.ModelResolved; m != nil {
		want["resolved"] = []string{m.Provider, m.Model, strings.Join(m.QuestionVersions, ","), strings.Join(m.CitedIDs, "; ")}
	}
	if c := u.Check; c != nil {
		want["check"] = []string{c.ID, u.Assessment.FindingStatus, u.Assessment.Protection, strconv.Itoa(len(u.Assessment.BlockingGaps))}
	}
	for _, name := range []string{"use", "assessment", "sensitive", "resolved", "check"} {
		if !slices.Equal(got[name], want[name]) {
			diffs = append(diffs, fmt.Sprintf("%s: %s in the text %q, saved %q", f.ID, name, got[name], want[name]))
		}
	}
	if len(values) != len(got) {
		diffs = append(diffs, fmt.Sprintf("%s: value lines %q", f.ID, values))
	}
	return diffs
}

// textRebuildDiffs compares every record of a text report with the saved
// record of r, whose records are final, and returns the differences with
// the number of records compared.
func textRebuildDiffs(text string, r *analysis.AnalysisReport) (int, []string) {
	h, err := analysis.BuildHomes(r)
	if err != nil {
		return 0, []string{err.Error()}
	}
	got, diffs := rebuildFromText(text)
	index := map[string]int{}
	for i := range r.Findings {
		index[r.Findings[i].ID] = i
	}
	indices := func(ids []string) []int {
		var out []int
		for _, id := range ids {
			out = append(out, index[id])
		}
		return out
	}
	for id := range got {
		if _, ok := index[id]; !ok {
			diffs = append(diffs, id+": in the text, not saved")
		}
	}
	for i := range r.Findings {
		f, u := &r.Findings[i], &r.Uses[h.Use[i]]
		rec := got[f.ID]
		if rec == nil {
			diffs = append(diffs, f.ID+": not in the text")
			continue
		}
		if rec.recordType != f.RecordType || rec.title != f.Title || rec.status != f.Status {
			diffs = append(diffs, fmt.Sprintf("%s: %s %q [%s] in the text, saved %s %q [%s]", f.ID, rec.recordType, rec.title, rec.status, f.RecordType, f.Title, f.Status))
		}
		diffs = append(diffs, textValueDiffs(f, u, rec.values)...)
		if k := h.Of[i].Kind; rec.inProblem != (k == analysis.HomeCard || k == analysis.HomeSetting) {
			diffs = append(diffs, fmt.Sprintf("%s: in a problem %v, home %s", f.ID, rec.inProblem, k))
		}
		summary := ""
		if rec.summary != nil {
			summary = *rec.summary
		}
		if !foldRepresentative(f) {
			if summary != f.Summary || rec.saved != nil {
				diffs = append(diffs, fmt.Sprintf("%s: summary in the text %q (saved text %v), saved %q", f.ID, summary, rec.saved != nil, f.Summary))
			}
			continue
		}
		// A saved fold's first record: in a problem its numbered summary is
		// its reason's, and its saved text stands on it, labelled; at an
		// entry it writes its saved text as its summary, labelled when its
		// members there are not its fold.
		var group []int
		if rec.inProblem {
			group = indices(*rec.group)
		} else {
			group = []int{i}
			for j := range r.Findings {
				if r.Findings[j].GroupedInto == f.ID && h.Of[j] == h.Of[i] {
					group = append(group, j)
				}
			}
		}
		stale := foldStale(r, h, i, group)
		if !rec.inProblem && rec.saved != nil {
			summary = *rec.saved
		}
		switch {
		case rec.inProblem && (rec.saved == nil || *rec.saved != f.Summary):
			diffs = append(diffs, f.ID+": its saved text is not on the record")
		case !rec.inProblem && (summary != f.Summary || (rec.saved != nil) != stale):
			diffs = append(diffs, fmt.Sprintf("%s: at its entry it writes %q (labelled %v), saved %q", f.ID, summary, rec.saved != nil, f.Summary))
		case rec.stale != stale:
			diffs = append(diffs, fmt.Sprintf("%s: its saved text says its counts are not current: %v, they hold: %v", f.ID, rec.stale, !stale))
		}
		if rec.inProblem {
			if d := foldReasonDiff(r, i, group, indices(*rec.problem), summary); d != "" {
				diffs = append(diffs, d)
			}
		}
	}
	return len(r.Findings), diffs
}

// TestTextRebuiltRecords (review pass 4): every record of the text output,
// rebuilt from the text alone, equals its saved record, on the fixtures of
// the page's rebuild, written as saved and, through Text, as a fresh scan.
// No group writes "with" another record.
func TestTextRebuiltRecords(t *testing.T) {
	for name, r := range map[string]*analysis.AnalysisReport{"origin": originReport(), "reasons": rockReport(), "lists": listsReport(),
		"fold": foldReasonReport(false), "stale fold": foldReasonReport(true), "blocks": blocksReport()} {
		t.Run(name, func(t *testing.T) {
			for _, fresh := range []bool{false, true} {
				var b strings.Builder
				if fresh {
					Text(&b, r)
				} else {
					textSaved(&b, r)
				}
				checked, diffs := textRebuildDiffs(b.String(), r)
				if checked == 0 || strings.Contains(b.String(), " with=") || strings.Contains(b.String(), "\ngrouped ") {
					t.Errorf("fresh %v: %d records; a record written with another", fresh, checked)
				}
				for _, d := range diffs {
					t.Errorf("fresh %v: %s", fresh, d)
				}
			}
		})
	}
	// The stale fold's first record writes its saved text, labelled as not
	// current, and its reason's summary, record 9's, once in the problem.
	r := foldReasonReport(true)
	var b strings.Builder
	textSaved(&b, r)
	text := b.String()
	if !strings.Contains(text, "id="+r.Findings[1].ID+" summary=") || strings.Count(text, r.Findings[2*9+1].Summary+"\n") != 1 ||
		!strings.Contains(text, savedTextHead+": "+savedTextNote+"\n"+r.Findings[1].Summary+"\n") {
		t.Errorf("the stale fold's first record is not written with its own text:\n%s", text)
	}
}

// textSaved writes the text of a report read as saved, without Enrich.
func textSaved(w *strings.Builder, r *analysis.AnalysisReport) {
	p, _ := PrepareSaved(r)
	TextPrepared(w, p)
}
