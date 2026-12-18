package report

// This file binds the home index of a report (analysis.BuildHomes) to the
// words, anchors and records that the HTML and the text show. Both readers
// take their counts, orders and caller lists from one homeWords value.

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// cardCallerLimit is the number of caller lines a card shows before the
// labelled control that shows the rest.
const cardCallerLimit = 10

// homeWords holds the display facts of entries that the home index leaves
// out: labels, kinds and declaration lines.
type homeWords struct {
	r      *analysis.AnalysisReport
	h      *analysis.Homes
	labels map[string]string
	kinds  map[string]string
	decl   map[string]string
	// repeated marks labels that more than one entry has.
	repeated map[string]bool
}

func newHomeWords(r *analysis.AnalysisReport, h *analysis.Homes) *homeWords {
	w := &homeWords{r: r, h: h, labels: map[string]string{}, kinds: map[string]string{}, decl: map[string]string{}, repeated: map[string]bool{}}
	count := map[string]int{}
	for _, e := range r.Entries {
		if _, seen := w.labels[e.ID]; seen {
			continue
		}
		w.labels[e.ID], w.kinds[e.ID] = EntryLabel(e), e.Kind
		w.decl[e.ID] = fmt.Sprintf("%s:%d", e.Location.Span.File, e.Location.Span.StartLine)
		count[w.labels[e.ID]]++
	}
	for label, n := range count {
		if n > 1 {
			w.repeated[label] = true
		}
	}
	return w
}

// label names an entry, with its declaration line when another entry has
// the same label.
func (w *homeWords) label(id string) string {
	l, ok := w.labels[id]
	if !ok {
		return id
	}
	if w.repeated[l] {
		return l + " · " + w.decl[id]
	}
	return l
}

// kindWords names one kind of entry for a count: "route", "browser entry",
// "function entry", or the kind itself. In a mixed list browser entries are
// "browser". Only the words read the kind; no home or count does.
func kindWords(kind string, n int, mixed bool) string {
	one, many := kind+" entry", kind+" entries"
	switch kind {
	case "http":
		one, many = "route", "routes"
	case "browser":
		one, many = "browser entry", "browser entries"
		if mixed {
			one, many = "browser", "browser"
		}
	case analysis.FunctionEntryKind:
		one, many = "function entry", "function entries"
	case "graphql":
		one, many = "GraphQL operation", "GraphQL operations"
	case "grpc":
		one, many = "gRPC method", "gRPC methods"
	}
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

var kindOrder = map[string]int{"http": 0, "graphql": 1, "grpc": 2, "browser": 3, analysis.FunctionEntryKind: 4}

// entriesWords counts entries for people: "42 routes", "2 browser entries",
// or "44 entries · 43 routes · 1 function entry" when the kinds are mixed.
func (w *homeWords) entriesWords(ids []string) string {
	byKind := map[string]int{}
	for _, id := range ids {
		kind := w.kinds[id]
		if kind == "" {
			kind = "unresolved"
		}
		byKind[kind]++
	}
	kinds := make([]string, 0, len(byKind))
	for k := range byKind {
		kinds = append(kinds, k)
	}
	slices.SortFunc(kinds, func(a, b string) int {
		x, okx := kindOrder[a]
		y, oky := kindOrder[b]
		if !okx {
			x = 9
		}
		if !oky {
			y = 9
		}
		if x != y {
			return x - y
		}
		return strings.Compare(a, b)
	})
	if len(kinds) == 1 {
		return kindWords(kinds[0], len(ids), false)
	}
	parts := []string{entryCount(len(ids))}
	for _, k := range kinds {
		parts = append(parts, kindWords(k, byKind[k], true))
	}
	return strings.Join(parts, " · ")
}

// typeLabel names a primary type.
func typeLabel(id string) string {
	if t, ok := findingTypesByID[id]; ok && t.Label != "" {
		return t.Label
	}
	return id
}

// outcomeStatus is the chip class of an outcome.
func outcomeStatus(o analysis.Outcome) string {
	switch o {
	case analysis.OutcomeConfirmed:
		return "confirmed_vulnerability"
	case analysis.OutcomePoorPractice:
		return "poor_practice"
	case analysis.OutcomeReview:
		return "review"
	case analysis.OutcomeProtected:
		return "protected_for_claim"
	}
	return "not_applicable"
}

// cardKind is the Kind column of a card.
func cardKind(c *analysis.Card) string {
	if c.FunctionID != "" {
		return "Function"
	}
	return "Code line"
}

// cardPlace is the Place column: the function's name, or the first line of
// the operation's text.
func (w *homeWords) cardPlace(c *analysis.Card) string {
	if c.FunctionID != "" {
		return c.FunctionName + "()"
	}
	return analysis.SharedTitle(w.r.Uses[c.Operations[0].Use].Sink.Text)
}

// cardLines is the Location column: the file and the lines of its
// operations.
func cardLines(c *analysis.Card) (string, string) {
	var lines []string
	for _, op := range c.Operations {
		if l := strconv.Itoa(op.StartLine); !slices.Contains(lines, l) {
			lines = append(lines, l)
		}
	}
	return c.Operations[0].File, strings.Join(lines, ", ")
}

// cardOpen says how many entries have an open result when fewer than all.
func cardOpen(c *analysis.Card) string {
	if c.EntriesActive == len(c.Entries) {
		return ""
	}
	return fmt.Sprintf("%d with an open result", c.EntriesActive)
}

// outcomeChip is the distinct entries of one outcome on a problem line.
type outcomeChip struct {
	Outcome analysis.Outcome
	Entries []string
}

// problemChips lists, worst first, the distinct entries that have each
// outcome on a problem. An entry with records of two outcomes is in both
// chips; overlap counts how many entries are.
func (w *homeWords) problemChips(p *analysis.Problem) (chips []outcomeChip, overlap int) {
	for o := analysis.OutcomeConfirmed; o <= analysis.OutcomeNotApplicable; o++ {
		var ids []string
		for _, c := range p.Callers {
			if slices.ContainsFunc(c.Records, func(i int) bool { return analysis.OutcomeOf(w.r.Findings[i]) == o }) {
				ids = append(ids, c.EntryID)
			}
		}
		if len(ids) > 0 {
			chips = append(chips, outcomeChip{o, ids})
		}
	}
	for _, c := range p.Callers {
		first := analysis.OutcomeOf(w.r.Findings[c.Records[0]])
		if slices.ContainsFunc(c.Records, func(i int) bool { return analysis.OutcomeOf(w.r.Findings[i]) != first }) {
			overlap++
		}
	}
	return chips, overlap
}

// problemLine is the place of a problem within its card or page: "line 18".
func problemLine(p *analysis.Problem) string { return "line " + strconv.Itoa(p.StartLine) }

// settingGroupWords is the head of a setting group, the same in HTML and text.
func (w *homeWords) settingGroupWords(g *analysis.SettingsGroup) string {
	s := g.Home
	switch s.Kind {
	case analysis.SettingApplication:
		for _, a := range w.r.Applications {
			if a.ID == s.ApplicationID && s.ApplicationID != "" {
				if a.Root == "." {
					return "App-wide settings · application at the scan root"
				}
				return "App-wide settings · application " + boundedReviewText(a.Root)
			}
		}
		return "App-wide settings · application not identified"
	case analysis.SettingGroup:
		if s.Qualifier != "" {
			return "Settings for a scope · " + boundedReviewText(s.Qualifier)
		}
		return "Settings for a scope"
	}
	return "Setting whose scope is not recorded"
}

// startWords name the problem of "Start here" (analysis.Homes.Start): its
// worst outcome, its type, its place and location, and its reach from its
// home, the same in HTML and text: the entries behind a card, the reach of
// a setting, the page that includes the file with the entries that open it
// directly, or the one entry.
func (w *homeWords) startWords(p *analysis.Problem) string {
	u := &w.r.Uses[w.h.Use[p.Records[0]]]
	head := p.Worst.Words() + " · " + typeLabel(p.Type)
	at := spanWords(u.Sink.Span)
	switch p.Home.Kind {
	case analysis.HomeCard:
		c := w.h.CardOf(p.Home.ID)
		entries := make([]string, len(p.Callers))
		for i, caller := range p.Callers {
			entries[i] = caller.EntryID
		}
		return fmt.Sprintf("%s in %s at %s · %s behind it", head, w.cardPlace(c), at, w.entriesWords(entries))
	case analysis.HomeSetting:
		g := w.h.SettingOf(p.Home.ID)
		apps := map[string]analysis.Application{}
		for _, a := range w.r.Applications {
			apps[a.ID] = a
		}
		reach := "reach: " + settingBehind(g.Home, apps, sharedEntryScoped(w.r))
		if reach == "reach: not recorded" {
			reach = "reach not recorded"
		}
		return fmt.Sprintf("%s (%s) at %s · %s", head, strings.Join(w.problemChecks(p), ", "), at, reach)
	case analysis.HomePage:
		// The page that includes the file, and the entries that open it
		// directly, from the problem's callers.
		words := fmt.Sprintf("%s at %s · included by %s", head, at, w.label(p.Home.ID))
		var direct []string
		for _, c := range p.Callers {
			if c.EntryID != p.Home.ID {
				direct = append(direct, w.label(c.EntryID))
			}
		}
		if len(direct) > 0 {
			words += " · also opened directly as " + strings.Join(direct, ", ")
		}
		return words
	}
	return fmt.Sprintf("%s at %s · 1 entry: %s", head, at, w.label(p.Home.ID))
}

// recordAt returns an entry's best record of a problem: the first record
// with the entry's worst outcome.
func (w *homeWords) recordAt(p *analysis.Problem, entry string) int {
	c, ok := p.CallerOf(entry)
	if !ok {
		return -1
	}
	for _, i := range c.Records {
		if analysis.OutcomeOf(w.r.Findings[i]) == c.Worst {
			return i
		}
	}
	return c.Records[0]
}

// elsewhereResult is an entry's own result for a problem shown elsewhere: its
// caller result, or for a setting that holds for it, the setting's result.
func elsewhereResult(p *analysis.Problem, entry string) analysis.Outcome {
	if c, ok := p.CallerOf(entry); ok {
		return c.Worst
	}
	return p.Worst
}

// elsewhereHead names the home of a link from an entry.
func (w *homeWords) elsewhereHead(l analysis.ElsewhereLink) string {
	switch l.Home.Kind {
	case analysis.HomeCard:
		c := w.h.CardOf(l.Home.ID)
		return w.cardPlace(c)
	case analysis.HomePage:
		return "included by " + w.label(l.Home.ID)
	case analysis.HomeSetting:
		return w.settingGroupWords(w.h.SettingOf(l.Home.ID))
	}
	return l.Home.ID
}

// problemWords names a problem in a link line: its line and type for a card
// or page, its check and place for a setting.
func (w *homeWords) problemWords(p *analysis.Problem) string {
	if p.Home.Kind == analysis.HomeSetting {
		u := &w.r.Uses[w.h.Use[p.Records[0]]]
		return fmt.Sprintf("%s at %s:%d", strings.Join(w.problemChecks(p), ", "), u.Sink.Span.File, u.Sink.Span.StartLine)
	}
	return problemLine(p) + " " + typeLabel(p.Type)
}

// problemChecks lists the distinct checks of a setting problem's records.
func (w *homeWords) problemChecks(p *analysis.Problem) []string {
	var out []string
	for _, i := range p.Records {
		if c := w.r.Uses[w.h.Use[i]].Configuration; c != nil && !slices.Contains(out, c.Check) {
			out = append(out, c.Check)
		}
	}
	slices.Sort(out)
	return out
}

// The label of a saved summary written for another group, the same in HTML
// and text.
const (
	savedTextHead = "Saved text of this record"
	savedTextNote = "Written for a group the scanner formed before; its counts are not current. Read the records listed here."
)

// homeNoteWords is the line on a record that the home index keeps at its
// entry for a reason, the same in HTML and text; "" for no note.
func homeNoteWords(kind string) string {
	switch kind {
	case analysis.NoteNoRange:
		return "Kept at this entry: no byte range or file digest is recorded for its place, so the place cannot be shared."
	case analysis.NoteTwoDigests:
		return "Kept at this entry: the file of its place was read in two versions, so the place cannot be shared."
	case analysis.NoteUnknownEntry:
		return "Kept at this entry: the entry is not in this report, so it is not counted behind a shared place."
	}
	return ""
}

// Anchors of the parts that the home index adds.
func cardAnchor(id string) string            { return reviewAnchor("card", id) }
func callerAnchor(card, entry string) string { return reviewAnchor("caller", card+"\x00"+entry) }
func problemAnchor(p *analysis.Problem, n int) string {
	if p.Key == "" {
		return reviewAnchor("problem", fmt.Sprintf("%s\x00%s\x00%d", p.Home.Kind, p.Home.ID, n))
	}
	return reviewAnchor("problem", p.Home.Kind+"\x00"+p.Home.ID+"\x00"+p.Key)
}
func pageAnchor(owner, direct string) string { return reviewAnchor("page", owner+"\x00"+direct) }

// settingGroupAnchor keeps the anchor of an application of step 01.
func settingGroupAnchor(g *analysis.SettingsGroup) string {
	if g.Home.Kind == analysis.SettingApplication {
		return reviewAnchor("application", g.Home.ApplicationID)
	}
	return reviewAnchor("settings-group", g.Key)
}

// legacySettingAnchor is the anchor a settings row had when a row was one
// place, check and reach. The row of a setting problem keeps the anchors of
// all its checks.
func legacySettingAnchor(u *analysis.CandidateUse, h analysis.SettingHome) string {
	return reviewAnchor("setting", fmt.Sprintf("%q %d %d %q %q %q %q %q", u.Sink.Span.File, u.Sink.Span.StartByte, u.Sink.Span.EndByte, u.Sink.SHA256,
		u.Configuration.Check, h.Kind, h.ApplicationID, h.Qualifier))
}

// reviewBuilder builds the items, settings rows, cards and entry links of
// the page from the home index.
type reviewBuilder struct {
	r       *analysis.AnalysisReport
	homes   *analysis.Homes
	callers []*reviewCaller
	words   *homeWords
	labels  *reviewLabels
	rows    map[string]*htmlRow
	counts  *reviewCounts
	// settingRow is the anchor of each setting problem's row.
	settingRow map[int]string
	// links are the shared places of each use.
	links map[string][]htmlSharedLink
	// excerpts numbers the excerpts of cards and settings rows.
	excerpts int
}

// item shows records together under the first: its reason and repair once,
// each record with its own evidence and anchor. A saved fold
// representative keeps the anchor of its old group, and its saved summary,
// written for that group, is marked as such when the records shown differ.
func (b *reviewBuilder) item(list []int) htmlItem {
	rep := b.callers[list[0]]
	item := htmlItem{Finding: *rep.Finding, Use: *rep.Use, Caller: rep, Anchor: rep.Anchor}
	if len(list) > 1 {
		item.Anchor = reviewAnchor("group", rep.Anchor)
		for _, i := range list {
			item.Callers = append(item.Callers, b.callers[i])
		}
	}
	for _, i := range list {
		f := b.callers[i].Finding
		if len(f.GroupedUseIDs) > 0 && f.GroupedInto == "" {
			if old := reviewAnchor("group", b.callers[i].Anchor); old != item.Anchor {
				item.Aliases = append(item.Aliases, old)
			}
		}
	}
	item.SavedText = savedText(b.r, b.homes, list[0], list)
	b.counts.DisplayedGroups++
	if rep.Finding.Status == "confirmed_vulnerability" {
		b.counts.ConfirmedGroups++
	}
	return item
}

// start is the link "Start here": the worst active problem of the page,
// with its location and its reach. It leads to the problem's block on a
// card, its settings row, or at an entry to its first record with the worst
// outcome.
func (b *reviewBuilder) start() *reviewLink {
	p := b.homes.Start()
	if p < 0 {
		return nil
	}
	pr := &b.homes.Problems[p]
	var anchor string
	switch pr.Home.Kind {
	case analysis.HomeCard:
		anchor = problemAnchor(pr, p)
	case analysis.HomeSetting:
		anchor = b.settingRow[p]
	default:
		for _, i := range pr.Records {
			if analysis.OutcomeOf(b.r.Findings[i]) == pr.Worst {
				anchor = b.callers[i].Anchor
				break
			}
		}
	}
	return &reviewLink{Anchor: anchor, Label: b.words.startWords(pr)}
}

// excerptIndex prints each excerpt of one card or one settings row once:
// the first use shows the text, every later use, in another record or in
// the same record, names its place and links to it ("shown above"). An
// excerpt is its file, its byte range and its text (excerptKey). Anchors
// are numbered in page order (next is the page's counter), so they are
// equal for equal input.
type excerptIndex struct {
	seen map[excerptKey]string
	next *int
}

func (b *reviewBuilder) newExcerptIndex() *excerptIndex {
	return &excerptIndex{seen: map[excerptKey]string{}, next: &b.excerpts}
}

// excerptKey identifies an excerpt by its file, byte range and text. The
// text itself is part of the key, so no key needs a digest.
type excerptKey struct {
	file       string
	start, end int
	text       string
}

func keyOf(e analysis.Evidence) excerptKey {
	return excerptKey{e.Span.File, e.Span.StartByte, e.Span.EndByte, e.Text}
}

func (x *excerptIndex) use(e analysis.Evidence, head, class string) htmlExcerpt {
	key := keyOf(e)
	anchor, seen := x.seen[key]
	if !seen {
		*x.next++
		anchor = "review-excerpt-" + strconv.Itoa(*x.next)
		x.seen[key] = anchor
	}
	out := htmlExcerpt{Anchor: anchor, First: !seen, Head: head, Class: class}
	if !seen {
		out.Text = e.Text
	}
	return out
}

func spanWords(s analysis.Span) string { return fmt.Sprintf("%s:%d", s.File, s.StartLine) }

// reasonKey is the reason and repair a record gives: its title, the summary
// given, the two facets, what remains, strategy and recommendations.
func reasonKey(f *analysis.Finding, summary string) string {
	raw, _ := json.Marshal([]any{f.RecordType, f.Status == "not_applicable", f.Title, summary, f.Validation, f.Protection, f.Uncertainty, f.Strategy, f.Recommendations})
	return string(raw)
}

// savedText reports a saved fold representative whose summary was written
// for other records than the others of the group it is shown with: its
// counts are not current. HTML and text label such a summary alike
// (savedTextHead, savedTextNote).
func savedText(r *analysis.AnalysisReport, h *analysis.Homes, i int, group []int) bool {
	f := r.Findings[i]
	if len(f.GroupedUseIDs) == 0 || f.GroupedInto != "" {
		return false
	}
	var shown []string
	for _, j := range group {
		if j != i {
			shown = append(shown, r.Uses[h.Use[j]].ID)
		}
	}
	want := slices.Clone(f.GroupedUseIDs)
	slices.Sort(want)
	slices.Sort(shown)
	return !slices.Equal(want, shown)
}

// originWords describe the value origins of a group from the saved
// dependencies of its records, which share them: "value from request
// input at app.js:12", or "Origin not recorded".
func originWords(u *analysis.CandidateUse) string {
	var parts []string
	for _, d := range u.Dependencies {
		kind := strings.ReplaceAll(d.Source.Kind, "_", " ")
		if kind == "" {
			kind = "source"
		}
		part := boundedReviewText(fmt.Sprintf("%s at %s", kind, spanWords(d.Source.Span)))
		if !slices.Contains(parts, part) {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 {
		return "Origin not recorded"
	}
	slices.Sort(parts)
	return "Value from " + strings.Join(parts, "; ")
}

// problemBody builds what a problem shows on a card or a settings row, by
// one rule: what is printed once is not printed again, it is linked.
//
//   - Reasons: each distinct reason and repair of the problem's records is
//     one block, in the order of its first record. Under it stands one line
//     for each origin group with the records that give that reason, so a
//     group whose records give two reasons stands under both. A record's
//     reason is its own text (recordReason), never its group's.
//   - Records: a later record of a group prints, of each block of its
//     evidence, only what differs from the same block of the group's first
//     record, IDs aside (recordEvidence), and one line links to that record
//     for the rest.
//   - Excerpts: each is printed once in the card or row (x); every later use
//     names its place and links to that print.
//
// Links to the places in skip, the card's own lines, are left out.
func (b *reviewBuilder) problemBody(p *analysis.Problem, n int, x *excerptIndex, skip map[string]bool) htmlProblemBody {
	body := htmlProblemBody{Groups: len(p.Groups)}
	scope := problemAnchor(p, n)
	reasons := map[string]*htmlReason{}
	for _, g := range p.Groups {
		origin := originWords(&b.r.Uses[b.homes.Use[g.Records[0]]])
		anchor := ""
		if len(g.Records) > 1 {
			anchor = reviewAnchor("group", b.callers[g.Records[0]].Anchor)
		}
		lines := map[*htmlReason]*htmlEvidenceGroup{}
		var order []*htmlEvidenceGroup
		var first *htmlHomeRecord
		for _, i := range g.Records {
			c := b.callers[i]
			k, summary, own := b.recordReason(i, g.Records)
			rs := reasons[k]
			if rs == nil {
				rs = &htmlReason{Anchor: reviewAnchor("reason", scope+"\x00"+k), Finding: *c.Finding, Summary: summary}
				reasons[k] = rs
				body.Reasons = append(body.Reasons, rs)
			}
			line := lines[rs]
			if line == nil {
				line = &htmlEvidenceGroup{Status: g.Status, Check: g.Check, Origin: origin}
				lines[rs] = line
				order = append(order, line)
				rs.Groups = append(rs.Groups, line)
			}
			rec := &htmlHomeRecord{reviewCaller: c, SavedText: own, Stale: own && savedText(b.r, b.homes, i, g.Records), Reason: rs.Anchor}
			if first == nil {
				first, line.Anchor = rec, anchor
			} else {
				rec.first = first
			}
			line.Records = append(line.Records, rec)
			if f := c.Finding; len(f.GroupedUseIDs) > 0 && f.GroupedInto == "" {
				if old := reviewAnchor("group", c.Anchor); old != anchor && !slices.Contains(line.Aliases, old) {
					line.Aliases = append(line.Aliases, old)
				}
			}
		}
		for _, line := range order {
			var entries []string
			for _, rec := range line.Records {
				if !slices.Contains(entries, rec.Use.EntryID) {
					entries = append(entries, rec.Use.EntryID)
				}
			}
			line.Count = len(line.Records)
			line.Entries = b.words.entriesWords(entries)
			if len(entries) == 1 {
				line.Entries = b.words.label(entries[0])
			}
			b.counts.DisplayedGroups++
			if line.Records[0].Finding.Status == "confirmed_vulnerability" {
				b.counts.ConfirmedGroups++
			}
		}
	}
	given := map[string]string{}
	for _, rs := range body.Reasons {
		rs.leaveOutGiven(given)
	}
	records := body.records()
	for _, rec := range records {
		rec.SharedLinks, rec.SharedMore = capSharedLinks(b.links[rec.Use.ID], skip)
	}
	blocks := map[*htmlHomeRecord]*recordBlocks{}
	of := func(rec *htmlHomeRecord) *recordBlocks {
		if k := blocks[rec]; k != nil {
			return k
		}
		k := blocksOf(rec)
		blocks[rec] = k
		return k
	}
	// Excerpts follow the order of the page, so that the first use shows
	// the text.
	for _, rec := range records {
		if rec.first == nil {
			recordEvidence(rec, nil, nil, x)
			continue
		}
		first, own := of(rec.first), of(rec)
		recordEvidence(rec, first, own, x)
		if rec.Same.any() {
			rec.SameAs = &reviewLink{Anchor: rec.first.Anchor}
		}
	}
	return body
}

// foldRepresentative reports the first record of a saved fold: its summary
// carries the fold's aggregate text.
func foldRepresentative(f *analysis.Finding) bool {
	return len(f.GroupedUseIDs) > 0 && f.GroupedInto == ""
}

// recordReason returns the key of the reason record i gives, whether the
// reason has a summary, and whether the record shows its own summary. A
// record's reason is its own title, summary, facets, what remains, strategy
// and recommendations. A saved fold's text is no reason (design 3: labelled
// original detail only): its record shows it, labelled, and its reason has
// the summary of another record of its group whose other parts are equal
// and whose summary its own begins with, or none.
func (b *reviewBuilder) recordReason(i int, group []int) (key string, summary, own bool) {
	f := b.r.Findings[i]
	if !foldRepresentative(&f) {
		return reasonKey(&f, f.Summary), f.Summary != "", false
	}
	for _, j := range group {
		o := &b.r.Findings[j]
		if j != i && !foldRepresentative(o) && o.Summary != "" && strings.HasPrefix(f.Summary, o.Summary) && reasonKey(&f, o.Summary) == reasonKey(o, o.Summary) {
			return reasonKey(o, o.Summary), true, true
		}
	}
	return reasonKey(&f, ""), false, true
}

// recordBlocks are the blocks of evidence a record on a card or settings
// row prints, each as the text it prints, the record's own finding, use and
// context IDs aside: those the record always shows. A block that is a list
// keeps its items, so that a later record prints the items the first record
// of its group does not.
type recordBlocks struct {
	answers, assessment, resolved, xss, shared string
	factHead, technical                        string
	values, gaps                               []string
	controls, conditional, context             []itemKey
	observed                                   excerptKey
	inputs                                     [][]itemKey
	present                                    blocksPresent
}

// itemKey is one excerpt item of a list as printed: its head and its
// excerpt.
type itemKey struct {
	head string
	excerptKey
}

type blocksPresent struct{ assessment, resolved, facts, xss, shared, technical bool }

// blocksOf reads the blocks of one record.
func blocksOf(rec *htmlHomeRecord) *recordBlocks {
	c, u := rec.reviewCaller, rec.Use
	var ids []string
	for _, id := range []string{c.Finding.ID, u.ID, u.InvocationContextID} {
		if id != "" {
			ids = append(ids, id, "")
		}
	}
	own := strings.NewReplacer(ids...)
	key := func(v any) string {
		raw, _ := json.Marshal(v)
		return own.Replace(string(raw))
	}
	k := &recordBlocks{}
	answers := c.Answers
	answers.FindingID = ""
	k.answers = key(answers)
	var judgment any
	if j := c.Judgment; j != nil {
		gate, followUp := "", []analysis.JudgmentPathGroup(nil)
		if j.Gate != nil {
			gate = j.Gate.Code
		}
		if j.FollowUp != nil {
			followUp = j.FollowUp.PathGroups
		}
		judgment = []any{j.Outcome, j.Reason, gate, j.PrimaryPathGroups, followUp}
	}
	a := u.Assessment
	k.assessment = key([]any{u.SensitiveFieldEntries, c.GapSections, judgment, a.Reason, a.PathGroups, a.EvidenceOmissions})
	k.present.assessment = len(u.SensitiveFieldEntries) > 0 || len(c.GapSections) > 0 || judgment != nil || a.Reason != "" || len(a.PathGroups) > 0 || len(a.EvidenceOmissions) > 0
	k.resolved, k.present.resolved = key(c.Finding.ModelResolved), c.Finding.ModelResolved != nil
	k.xss, k.present.xss = key(u.XSS), u.XSS != nil
	k.shared, k.present.shared = key([]any{rec.SharedLinks, rec.SharedMore}), len(rec.SharedLinks) > 0
	if facts := u.InputFacts; facts != nil {
		k.present.facts = true
		k.factHead = facts.Acquisition + "\x00" + facts.Framework
		for _, v := range facts.Values {
			k.values = append(k.values, key([]any{v.Origin, v.InitialType, v.SinkType, spanWords(v.Source.Span)}))
		}
		for _, e := range facts.Controls {
			k.controls = append(k.controls, itemKey{controlHead(e), keyOf(e)})
		}
		for _, g := range facts.Gaps {
			k.gaps = append(k.gaps, key([]any{g.Kind, g.Detail}))
		}
	}
	k.observed = keyOf(u.Sink)
	for _, d := range u.Dependencies {
		in := []itemKey{{"", keyOf(d.Source)}}
		for _, t := range d.Transfers {
			in = append(in, itemKey{controlHead(t), keyOf(t)})
		}
		k.inputs = append(k.inputs, in)
	}
	k.technical = key([]any{a.AnswerDetails, u.Check})
	if u.Completeness != nil {
		for _, e := range u.Completeness.Evidence["conditional_value"] {
			k.conditional = append(k.conditional, itemKey{"", keyOf(e)})
		}
	}
	for _, e := range u.Context {
		k.context = append(k.context, itemKey{"", keyOf(e)})
	}
	k.present.technical = len(a.AnswerDetails) > 0 || u.Check != nil || len(k.conditional) > 0 || len(k.context) > 0
	return k
}

// controlHead is the head of a control or transfer: its kind and place.
func controlHead(e analysis.Evidence) string { return e.Kind + " · " + spanWords(e.Span) }

// sameBlocksView names the blocks of a later record that it leaves out
// because they are those of its group's first record: whole, or in part
// for a list whose other items it prints.
type sameBlocksView struct {
	Answers, Assessment, Resolved, Facts, XSS, Shared, Observed, Sources, Technical bool
	// Part names the list blocks of which the record prints only the items
	// the first record does not have.
	FactsPart, SourcesPart, TechnicalPart bool
}

func (s sameBlocksView) any() bool { return s.words() != "" }

// words lists the blocks of the record's "same as" line, in page order.
func (s sameBlocksView) words() string {
	var whole, part []string
	for _, b := range []struct {
		same, part bool
		name       string
	}{{s.Answers, false, "model answer"}, {s.Assessment, false, "gaps and judgment"}, {s.Resolved, false, "model-resolved provenance"},
		{s.Facts, s.FactsPart, "input origin and type evidence"}, {s.XSS, false, "rendering"}, {s.Shared, false, "shared code links"},
		{s.Observed, false, "observed operation"}, {s.Sources, s.SourcesPart, "source and transfer evidence"}, {s.Technical, s.TechnicalPart, "technical record"}} {
		switch {
		case b.same:
			whole = append(whole, b.name)
		case b.part:
			part = append(part, b.name)
		}
	}
	out := strings.Join(whole, ", ")
	if len(part) > 0 {
		if out != "" {
			out += "; "
		}
		out += "in part, " + strings.Join(part, ", ")
	}
	return out
}

// SameWords is the text of the record's "same as" line.
func (r *htmlHomeRecord) SameWords() string { return r.Same.words() }

// newItems returns the items of a list that are not in the first record's
// list, in the record's order.
func newItems[T comparable](items, first []T) (out []int) {
	for n, it := range items {
		if !slices.Contains(first, it) {
			out = append(out, n)
		}
	}
	return out
}

// recordEvidence fills a record's blocks and their excerpts in the order
// the page shows them. first and own are the blocks of the group's first
// record and of this record, nil for the first record itself: a later
// record leaves out a block equal to the first record's, and of a list
// block the items the first record has (Same). Each excerpt is printed in
// full once per card or settings row; every later use, in this record or
// another, names its place and links to that print.
func recordEvidence(rec *htmlHomeRecord, first, own *recordBlocks, x *excerptIndex) {
	u := rec.Use
	later := first != nil
	s := &rec.Same
	if later {
		s.Answers = first.answers == own.answers
		s.Assessment = first.present.assessment && first.assessment == own.assessment
		s.Resolved = first.present.resolved && first.resolved == own.resolved
		s.XSS = first.present.xss && first.xss == own.xss
		s.Shared = first.present.shared && first.shared == own.shared
		s.Observed = first.observed == own.observed
	}
	if facts := u.InputFacts; facts != nil {
		values, controls, gaps := allItems(len(facts.Values)), allItems(len(facts.Controls)), allItems(len(facts.Gaps))
		if later && first.present.facts && first.factHead == own.factHead {
			values, controls, gaps = newItems(own.values, first.values), newItems(own.controls, first.controls), newItems(own.gaps, first.gaps)
			s.Facts = len(values)+len(controls)+len(gaps) == 0
			s.FactsPart = !s.Facts
		}
		if !s.Facts {
			rec.Facts = &htmlFacts{InputFacts: facts, Caveat: !s.FactsPart}
			for _, n := range values {
				rec.Facts.Values = append(rec.Facts.Values, facts.Values[n])
			}
			for _, n := range controls {
				c := facts.Controls[n]
				rec.Facts.Controls = append(rec.Facts.Controls, x.use(c, controlHead(c), "technical"))
			}
			for _, n := range gaps {
				rec.Facts.Gaps = append(rec.Facts.Gaps, facts.Gaps[n])
			}
		}
	}
	if !s.Observed {
		e := x.use(u.Sink, "Observed operation · "+spanWords(u.Sink.Span), "location")
		rec.Observed = &e
	}
	rec.InputCount = len(u.Dependencies)
	inputs := allItems(len(u.Dependencies))
	if later {
		inputs = nil
		for n, in := range own.inputs {
			if !slices.ContainsFunc(first.inputs, func(f []itemKey) bool { return slices.Equal(f, in) }) {
				inputs = append(inputs, n)
			}
		}
		switch {
		case len(inputs) == 0 && len(own.inputs) == len(first.inputs):
			s.Sources = true
		case len(inputs) < len(own.inputs):
			s.SourcesPart = true
		}
	}
	// The block is printed with an input of its own, or to say that the
	// record has none.
	rec.ShowSources = len(inputs) > 0 || len(u.Dependencies) == 0 && !s.Sources
	if rec.ShowSources {
		for _, n := range inputs {
			d := u.Dependencies[n]
			in := &htmlInput{Number: n + 1, Source: x.use(d.Source, spanWords(d.Source.Span), "location")}
			for _, t := range d.Transfers {
				in.Transfers = append(in.Transfers, x.use(t, controlHead(t), "technical"))
			}
			rec.Inputs = append(rec.Inputs, in)
		}
	}
	var conditional []analysis.Evidence
	if u.Completeness != nil {
		conditional = u.Completeness.Evidence["conditional_value"]
	}
	condItems, ctxItems := allItems(len(conditional)), allItems(len(u.Context))
	rec.TechnicalHead = true
	if later && first.present.technical {
		condItems, ctxItems = newItems(own.conditional, first.conditional), newItems(own.context, first.context)
		rec.TechnicalHead = first.technical != own.technical
		s.Technical = !rec.TechnicalHead && len(condItems)+len(ctxItems) == 0
		s.TechnicalPart = !s.Technical && len(condItems)+len(ctxItems) < len(conditional)+len(u.Context)
	}
	for _, n := range condItems {
		rec.Conditional = append(rec.Conditional, x.use(conditional[n], spanWords(conditional[n].Span), "location"))
	}
	// Additional context is what the record does not show otherwise: a
	// place of its operation, inputs, controls or conditional paths is not
	// listed again.
	shown := map[excerptKey]bool{keyOf(u.Sink): true}
	for _, d := range u.Dependencies {
		shown[keyOf(d.Source)] = true
		for _, t := range d.Transfers {
			shown[keyOf(t)] = true
		}
	}
	if u.InputFacts != nil {
		for _, c := range u.InputFacts.Controls {
			shown[keyOf(c)] = true
		}
	}
	for _, c := range conditional {
		shown[keyOf(c)] = true
	}
	for _, n := range ctxItems {
		if c := u.Context[n]; !shown[keyOf(c)] {
			shown[keyOf(c)] = true
			rec.Context = append(rec.Context, x.use(c, spanWords(c.Span), "location"))
		}
	}
}

// allItems lists the positions 0 to n-1.
func allItems(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// settings builds the settings part: its groups in the setting order of
// repair_rank, and in each group one row for each setting problem.
func (b *reviewBuilder) settings(entryScoped bool) *htmlSettings {
	h := b.homes
	b.settingRow = map[int]string{}
	if len(h.Settings) == 0 && !entryScoped {
		return nil
	}
	homes := analysis.PartitionSettings(b.r)
	apps := map[string]analysis.Application{}
	for _, a := range b.r.Applications {
		apps[a.ID] = a
	}
	v := &htmlSettings{EntryScoped: entryScoped}
	for gi := range h.Settings {
		g := &h.Settings[gi]
		group := &htmlSettingGroup{Anchor: settingGroupAnchor(g), Kind: g.Home.Kind, Head: b.words.settingGroupWords(g)}
		if g.Home.Kind == analysis.SettingApplication {
			if a, ok := apps[g.Home.ApplicationID]; ok && g.Home.ApplicationID != "" {
				group.Identified, group.Root, group.Members = true, b.labels.label(a.Root), applicationMembers(len(a.EntryIDs), entryScoped, "")
			}
		}
		members := map[string]bool{}
		for _, id := range g.Members {
			members[id] = true
		}
		for _, p := range g.Problems {
			pr := &h.Problems[p]
			first := &b.r.Uses[h.Use[pr.Records[0]]]
			home := homes[first.ID]
			set := &htmlSetting{Key: pr.Key, Title: b.r.Findings[pr.Records[0]].Title, Checks: b.words.problemChecks(pr), Kind: home.Kind,
				Qualifier: b.labels.label(home.Qualifier), Location: b.labels.location(first.Sink.Span, ""), Recorded: home.Recorded,
				Behind: settingBehind(home, apps, entryScoped), Worst: outcomeStatus(pr.Worst)}
			set.Check = strings.Join(set.Checks, ", ")
			for _, id := range home.EntryIDs {
				set.Members = append(set.Members, b.entryLink(id))
			}
			for _, i := range pr.Records {
				u := &b.r.Uses[h.Use[i]]
				anchor := legacySettingAnchor(u, homes[u.ID])
				if set.Anchor == "" {
					set.Anchor = anchor
				} else if anchor != set.Anchor && !slices.Contains(set.Aliases, anchor) {
					set.Aliases = append(set.Aliases, anchor)
				}
			}
			set.Body = b.problemBody(pr, p, b.newExcerptIndex(), nil)
			for _, i := range pr.Records {
				c := b.callers[i]
				c.Carrier = true
				link := b.entryLink(c.Use.EntryID)
				if !slices.ContainsFunc(set.Carriers, func(l reviewLink) bool { return l.Anchor == link.Anchor }) {
					set.Carriers = append(set.Carriers, link)
				}
				// A carrier that is not a member links to the setting; a member
				// reaches it through "Shown elsewhere".
				if row := b.rows[c.Use.EntryID]; row != nil && !members[c.Use.EntryID] && !slices.ContainsFunc(row.SettingLinks, func(l reviewLink) bool { return l.Anchor == set.Anchor }) {
					row.SettingLinks = append(row.SettingLinks, reviewLink{Anchor: set.Anchor, Label: boundedReviewText(fmt.Sprintf("%s at %s:%d", set.Check, first.Sink.Span.File, first.Sink.Span.StartLine))})
				}
			}
			slices.SortFunc(set.Carriers, func(a, b reviewLink) int { return strings.Compare(a.Label+a.Anchor, b.Label+b.Anchor) })
			var c analysis.OutcomeCounts
			c.Add(pr.Worst)
			set.Findings, set.Review, set.Protected, set.NotApplicable = c.Findings, c.Review, c.Protected, c.NotApplicable
			set.Pills = settingPills(b.r, pr.Records)
			v.Findings += set.Findings
			v.Review += set.Review
			v.Protected += set.Protected
			v.NotApplicable += set.NotApplicable
			v.Derived = v.Derived || !set.Recorded
			switch set.Kind {
			case analysis.SettingApplication:
				v.AppCount++
			case analysis.SettingGroup:
				v.ScopedCount++
			default:
				v.UnrecordedCount++
			}
			b.settingRow[p] = set.Anchor
			group.Settings = append(group.Settings, set)
		}
		v.Groups = append(v.Groups, group)
	}
	v.Total = v.AppCount + v.ScopedCount + v.UnrecordedCount
	return v
}

func (b *reviewBuilder) entryLink(id string) reviewLink {
	if row := b.rows[id]; row != nil {
		return reviewLink{Anchor: row.Anchor, Label: row.EntryLabel.Text}
	}
	return reviewLink{Anchor: reviewAnchor("entry", id), Label: boundedReviewText(id)}
}

// cards builds the rows of the shared code part in repair order.
func (b *reviewBuilder) cards() []*htmlCard {
	h, w := b.homes, b.words
	out := make([]*htmlCard, 0, len(h.Cards))
	for ci := range h.Cards {
		c := &h.Cards[ci]
		file, lines := cardLines(c)
		card := &htmlCard{Anchor: cardAnchor(c.ID), ID: c.ID, Kind: cardKind(c), Place: w.cardPlace(c), File: file, Lines: lines,
			Findings: c.Counts.Findings, Review: c.Counts.Review, Protected: c.Counts.Protected, NotApplicable: c.Counts.NotApplicable,
			Behind: w.entriesWords(c.Entries), BehindCount: len(c.Entries), Open: cardOpen(c), ProblemCount: len(c.Problems),
			Active: c.EntriesActive, Worst: int(c.Worst)}
		head, rest, _ := strings.Cut(card.Behind, " · ")
		card.CallerHeading = "All " + head + " behind this place"
		if rest != "" {
			card.CallerHeading += " · " + rest
		}
		card.BehindUnit = strings.TrimPrefix(card.Behind, strconv.Itoa(card.BehindCount)+" ")
		worst := map[string]analysis.Outcome{}
		var types []string
		// The card's excerpts: each line's text first, then each excerpt of
		// its records once. A record leaves out the links to the card's own
		// lines.
		x := b.newExcerptIndex()
		own := map[string]bool{}
		for _, op := range c.Operations {
			own[sharedPlaceAnchor(op.PlaceID)] = true
		}
		for oi, op := range c.Operations {
			sink := b.r.Uses[op.Use].Sink
			hop := &htmlCardOperation{Anchor: sharedPlaceAnchor(op.PlaceID), File: op.File, Line: op.StartLine, Excerpt: x.use(sink, spanWords(sink.Span), "location")}
			for _, p := range c.Problems {
				pr := &h.Problems[p]
				if pr.Operation != oi {
					continue
				}
				hop.Problems = append(hop.Problems, b.problem(pr, p, x, own))
				if o, seen := worst[pr.Type]; !seen || pr.Worst < o {
					if !seen {
						types = append(types, pr.Type)
					}
					worst[pr.Type] = pr.Worst
				}
			}
			card.Operations = append(card.Operations, hop)
		}
		for _, t := range types {
			card.Categories = append(card.Categories, settingPill{Status: outcomeStatus(worst[t]), Label: typeLabel(t) + " · " + worst[t].Words()})
		}
		kinds := map[string]bool{}
		for _, id := range c.Entries {
			kinds[w.kinds[id]] = true
		}
		mixed := len(kinds) > 1
		for _, id := range c.Entries {
			line := &htmlCardCaller{Anchor: callerAnchor(c.ID, id), Label: w.label(id), EntryAnchor: reviewAnchor("entry", id), worst: analysis.OutcomeNotApplicable}
			if row := b.rows[id]; row != nil {
				line.EntryAnchor = row.Anchor
			}
			if mixed {
				line.Kind = strings.TrimPrefix(kindWords(w.kinds[id], 1, false), "1 ")
			}
			for _, p := range c.Problems {
				pr := &h.Problems[p]
				caller, ok := pr.CallerOf(id)
				if !ok {
					continue
				}
				line.worst = min(line.worst, caller.Worst)
				line.Results = append(line.Results, htmlCallerResult{Line: pr.StartLine, Type: typeLabel(pr.Type), Words: caller.Worst.Words(),
					Status: outcomeStatus(caller.Worst), Anchor: b.callers[w.recordAt(pr, id)].Anchor})
			}
			card.Callers = append(card.Callers, line)
		}
		slices.SortStableFunc(card.Callers, func(a, b *htmlCardCaller) int {
			if a.worst != b.worst {
				return int(a.worst) - int(b.worst)
			}
			return strings.Compare(a.Label, b.Label)
		})
		if len(card.Callers) > cardCallerLimit {
			card.CallersMore = len(card.Callers) - cardCallerLimit
		}
		out = append(out, card)
	}
	return out
}

// problem builds one problem line of a card: worst outcome, type, the
// entries it affects, one chip for each outcome, and its evidence groups.
func (b *reviewBuilder) problem(p *analysis.Problem, n int, x *excerptIndex, own map[string]bool) *htmlProblem {
	w := b.words
	ids := make([]string, 0, len(p.Callers))
	for _, c := range p.Callers {
		ids = append(ids, c.EntryID)
	}
	hp := &htmlProblem{Anchor: problemAnchor(p, n), Key: p.Key, Type: p.Type, TypeLabel: typeLabel(p.Type), Worst: outcomeStatus(p.Worst),
		WorstWords: p.Worst.Words(), Affects: "affects " + w.entriesWords(ids), Line: p.StartLine}
	chips, overlap := w.problemChips(p)
	hp.Overlap = overlap
	for _, c := range chips {
		chip := htmlChip{Status: outcomeStatus(c.Outcome), Words: c.Outcome.Words() + " · " + w.entriesWords(c.Entries)}
		if len(c.Entries) <= 3 {
			for _, id := range c.Entries {
				anchor := ""
				if cl, ok := p.CallerOf(id); ok {
					for _, i := range cl.Records {
						if analysis.OutcomeOf(b.r.Findings[i]) == c.Outcome {
							anchor = b.callers[i].Anchor
							break
						}
					}
				}
				chip.Named = append(chip.Named, reviewLink{Anchor: anchor, Label: w.label(id)})
			}
		}
		hp.Chips = append(hp.Chips, chip)
	}
	hp.Body = b.problemBody(p, n, x, own)
	return hp
}

// entryLinks sets each entry row's own counts, its links to problems shown
// elsewhere, and on a page's row the notes of its included files.
func (b *reviewBuilder) entryLinks() {
	h, w := b.homes, b.words
	for id, e := range h.Entries {
		row := ensureReviewEntry(b.rows, id, b.labels)
		row.Findings, row.Review, row.Protected, row.NotApplicable = e.Counts.Findings, e.Counts.Review, e.Counts.Protected, e.Counts.NotApplicable
		row.Elsewhere = e.ElsewhereCount
		for _, l := range e.Elsewhere {
			line := htmlElsewhere{Head: w.elsewhereHead(l)}
			switch l.Home.Kind {
			case analysis.HomeCard:
				line.Anchor = callerAnchor(l.Home.ID, id)
			case analysis.HomePage:
				line.Anchor = pageAnchor(l.Home.ID, id)
			case analysis.HomeSetting:
				line.Anchor = settingGroupAnchor(h.SettingOf(l.Home.ID))
			}
			for _, p := range l.Problems {
				pr := &h.Problems[p]
				o := elsewhereResult(pr, id)
				item := htmlElsewhereItem{Words: w.problemWords(pr), Result: o.Words(), Status: outcomeStatus(o)}
				switch l.Home.Kind {
				case analysis.HomeSetting:
					item.Anchor = b.settingRow[p]
				case analysis.HomePage:
					item.Anchor = b.callers[w.recordAt(pr, id)].Anchor
				case analysis.HomeCard:
					item.Anchor = problemAnchor(pr, p)
				}
				line.Items = append(line.Items, item)
			}
			row.ElsewhereLinks = append(row.ElsewhereLinks, line)
		}
	}
	// A page's row says which of its included files another entry opens
	// directly, with that entry's own results.
	type pair struct{ owner, direct string }
	notes := map[pair]*htmlPageNote{}
	var order []pair
	for _, pg := range h.Pages {
		k := pair{pg.Owner, pg.Direct}
		note := notes[k]
		if note == nil {
			direct := b.entryLink(pg.Direct)
			note = &htmlPageNote{Anchor: pageAnchor(pg.Owner, pg.Direct), DirectLabel: direct.Label, DirectAnchor: direct.Anchor}
			notes[k] = note
			order = append(order, k)
		}
		note.Places = append(note.Places, fmt.Sprintf("%s:%d", pg.Operation.File, pg.Operation.StartLine))
		for _, p := range pg.Problems {
			pr := &h.Problems[p]
			if c, ok := pr.CallerOf(pg.Direct); ok {
				note.Results = append(note.Results, htmlElsewhereItem{Words: w.problemWords(pr), Result: c.Worst.Words(), Status: outcomeStatus(c.Worst),
					Anchor: b.callers[w.recordAt(pr, pg.Direct)].Anchor})
			}
		}
	}
	for _, k := range order {
		row := ensureReviewEntry(b.rows, k.owner, b.labels)
		row.Pages = append(row.Pages, notes[k])
	}
}

// View types of the shared code part and of the entries' links.
type htmlCard struct {
	Anchor, ID, Kind, Place, File, Lines string
	Findings, Review, Protected          int
	NotApplicable                        int
	Behind, Open                         string
	// BehindUnit is Behind without its leading count: "routes", or
	// "entries · 43 routes · 1 function entry".
	BehindUnit                string
	BehindCount, ProblemCount int
	// Active and Worst are the card's place in repair order, for the sort.
	Active, Worst int
	Categories    []settingPill
	Operations    []*htmlCardOperation
	Callers       []*htmlCardCaller
	CallerHeading string
	CallersMore   int
}

type htmlCardOperation struct {
	Anchor, File string
	Line         int
	Excerpt      htmlExcerpt
	Problems     []*htmlProblem
}

type htmlProblem struct {
	Anchor, Key, Type, TypeLabel, Worst, WorstWords, Affects string
	Line, Overlap                                            int
	Chips                                                    []htmlChip
	Body                                                     htmlProblemBody
}

// htmlProblemBody is what a problem shows on a card or a settings row: each
// distinct reason and repair once, with its origin groups under it.
type htmlProblemBody struct {
	Groups  int
	Reasons []*htmlReason
}

// records lists the records of a body in page order.
func (body htmlProblemBody) records() []*htmlHomeRecord {
	var out []*htmlHomeRecord
	for _, rs := range body.Reasons {
		for _, g := range rs.Groups {
			out = append(out, g.Records...)
		}
	}
	return out
}

// htmlReason is one reason and repair of a problem, printed once, and the
// origin group lines of the records that give it. Summary is false when the
// reason has no summary. A part that an earlier reason of the problem
// prints already, the same text, is left out (Same) and linked (Given);
// the title stays.
type htmlReason struct {
	Anchor  string
	Finding analysis.Finding
	Summary bool
	Same    reasonParts
	Given   []reviewLink
	Groups  []*htmlEvidenceGroup
}

// reasonParts names the parts of a reason: summary, the two facets, what
// remains and the repair.
type reasonParts struct{ Summary, Validation, Protection, Uncertainty, Repair bool }

// leaveOutGiven leaves out the parts of a reason whose text an earlier
// reason of the problem prints, and links to it. given holds, for each part
// and text, the anchor of the reason that prints it.
func (rs *htmlReason) leaveOutGiven(given map[string]string) {
	f := &rs.Finding
	repair, _ := json.Marshal([]any{f.Strategy, f.Recommendations})
	for _, p := range []struct {
		same       *bool
		name, text string
		printed    bool
	}{
		{&rs.Same.Summary, "summary", f.Summary, rs.Summary},
		{&rs.Same.Validation, "input validation", f.Validation, true},
		{&rs.Same.Protection, "protection at this use", f.Protection, true},
		{&rs.Same.Uncertainty, "what remains", f.RecordType + "\x00" + f.Uncertainty, f.Status != "not_applicable"},
		{&rs.Same.Repair, "repair", string(repair), true},
	} {
		if !p.printed {
			continue
		}
		key := p.name + "\x00" + p.text
		if anchor, ok := given[key]; ok {
			*p.same = true
			rs.Given = append(rs.Given, reviewLink{Anchor: anchor, Label: p.name})
			continue
		}
		given[key] = rs.Anchor
	}
}

// htmlEvidenceGroup is one origin group as a line under one reason: its
// result, origin, check, records and entries, and under it each record of
// the group that gives this reason. The line that holds the group's first
// record has the group's anchor.
type htmlEvidenceGroup struct {
	Anchor                         string
	Aliases                        []string
	Status, Check, Origin, Entries string
	Count                          int
	Records                        []*htmlHomeRecord
}

// htmlHomeRecord is one record on a card or a settings row with its own
// evidence. Reason is the anchor of the reason it gives. SavedText marks a
// saved fold's first record: it shows its summary, labelled, and Stale
// says when that summary was written for other records.
type htmlHomeRecord struct {
	*reviewCaller
	SavedText, Stale bool
	Reason           string
	// first is the first record of the group, nil for that record. Same
	// names the blocks equal to that record's, which this record leaves
	// out, and SameAs links to it.
	first         *htmlHomeRecord
	Same          sameBlocksView
	SameAs        *reviewLink
	Facts         *htmlFacts
	ShowSources   bool
	TechnicalHead bool
	InputCount    int
	SharedLinks   []htmlSharedLink
	SharedMore    int
	Observed      *htmlExcerpt
	Inputs        []*htmlInput
	Conditional   []htmlExcerpt
	Context       []htmlExcerpt
}

// htmlFacts is what a record prints of its input origin and type evidence:
// the head, and the values, controls and gaps it prints. Caveat is false
// for a part of the block.
type htmlFacts struct {
	*analysis.InputFacts
	Values   []analysis.InputValueFact
	Controls []htmlExcerpt
	Gaps     []analysis.Gap
	Caveat   bool
}

// htmlInput is one input of a record: its number and the excerpts of its
// source and transfers.
type htmlInput struct {
	Number    int
	Source    htmlExcerpt
	Transfers []htmlExcerpt
}

// htmlExcerpt is one use of an excerpt: its head line, and the text at its
// first use in the card or row, or a link to that use.
type htmlExcerpt struct {
	Anchor, Head, Class, Text string
	First                     bool
}

type htmlChip struct {
	Status, Words string
	Named         []reviewLink
}

type htmlCardCaller struct {
	Anchor, Label, Kind, EntryAnchor string
	Results                          []htmlCallerResult
	worst                            analysis.Outcome
}

type htmlCallerResult struct {
	Line                        int
	Type, Words, Status, Anchor string
}

type htmlElsewhere struct {
	Anchor, Head string
	Items        []htmlElsewhereItem
}

type htmlElsewhereItem struct {
	Words, Result, Status, Anchor string
}

type htmlPageNote struct {
	Anchor, DirectLabel, DirectAnchor string
	Places                            []string
	Results                           []htmlElsewhereItem
}
