package report

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// This file binds the home index of a report (analysis.BuildHomes) to the
// words, anchors and records that the HTML and the text show. Both readers
// take their counts, orders and caller lists from one homeWords value.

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
	case analysis.OutcomeExposed:
		return "confirmed_data_exposure"
	case analysis.OutcomePoorPractice:
		return "poor_practice"
	case analysis.OutcomeReview:
		return "review"
	case analysis.OutcomeProtected:
		return "protected_for_claim"
	case analysis.OutcomeNotApplicable:
		return "not_applicable"
	}
	return ""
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
	for _, o := range scanmeaning.Outcomes() {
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
	// reg holds the registered functions and their words.
	reg *registered
	// links are the shared places of each use.
	links map[string][]htmlSharedLink
	// excerpts numbers the excerpts of cards and settings rows, units their
	// origin groups.
	excerpts, units int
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
	b.counts.Groups.Add(analysis.OutcomeOf(*rep.Finding))
	return item
}

// reasonKey is the reason and repair a record gives: its title, the summary
// given, the two facets, what remains, strategy and recommendations.
func reasonKey(f *analysis.Finding, summary string) string {
	raw, _ := json.Marshal([]any{f.RecordType, !claimApplies(*f), f.Title, summary, f.Validation, f.Protection, f.Uncertainty, f.Strategy, f.Recommendations})
	return string(raw)
}

// savedText reports a saved fold representative whose summary was written
// for other records than the others of the group it is shown with: its
// counts are not current. The summary is still shown, on its own record:
// HTML and text label it alike, with the note that its counts are not
// current (savedTextHead, savedTextNote), on entry rows, cards and
// settings rows.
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
// one rule: no record stands for another, and what is printed once is not
// printed again, it is linked.
//
//   - Reasons: each distinct reason and repair of the problem's records is
//     one block, in the order of its first record, built from that record's
//     own fields (recordReason). Under it stands one line for each origin
//     group with the records that give that reason, so a group whose records
//     give two reasons stands under both.
//   - Lists (input values, controls and gaps, inputs, conditional paths and
//     additional context): a line of two or more records prints once the
//     items that every record on it has (lineCommon); each record, the first
//     included, prints its other items. A record's list is the line's common
//     items and its own.
//   - Blocks that are one value: a later record leaves out a block equal to
//     the same block of its group's first record, IDs aside, and one line
//     links to that record (recordEvidence).
//   - Excerpts: each is printed once in the card or row (x); every later use
//     names its place and links to that print.
//
// Links to the places in skip, the card's own lines, are left out. A group
// is counted once, on the line of its first record.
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
		b.units++
		unit := "g" + strconv.Itoa(b.units)
		lines := map[*htmlReason]*htmlEvidenceGroup{}
		var order []*htmlEvidenceGroup
		var first *htmlHomeRecord
		for _, i := range g.Records {
			c := b.callers[i]
			k, summary, own := recordReason(b.r, i, g.Records, p.Records)
			rs := reasons[k]
			if rs == nil {
				// The reason prints the record's own fields; for a saved
				// fold's first record, the summary recordReason found.
				f := *c.Finding
				f.Summary = summary
				rs = &htmlReason{Anchor: reviewAnchor("reason", scope+"\x00"+k), Finding: f}
				reasons[k] = rs
				body.Reasons = append(body.Reasons, rs)
			}
			line := lines[rs]
			if line == nil {
				line = &htmlEvidenceGroup{Status: g.Status, Check: g.Check, Origin: origin, Unit: unit}
				lines[rs] = line
				order = append(order, line)
				rs.Groups = append(rs.Groups, line)
			}
			// A saved fold's summary stands on its own record, labelled, and
			// says that its counts are not current when they do not hold for
			// the records of its group: the rule of entry rows.
			rec := &htmlHomeRecord{reviewCaller: c, SavedText: own, Stale: own && savedText(b.r, b.homes, i, g.Records), Reason: rs.Anchor}
			if first == nil {
				first, line.Anchor = rec, anchor
				b.counts.DisplayedGroups++
				b.counts.Groups.Add(analysis.OutcomeOf(*c.Finding))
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
		}
	}
	given := map[string]string{}
	for _, rs := range body.Reasons {
		rs.leaveOutGiven(given)
	}
	for _, rec := range body.records() {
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
	// the text: each line's common items, then its records.
	for _, rs := range body.Reasons {
		for _, line := range rs.Groups {
			own := make([]*recordBlocks, len(line.Records))
			for j, rec := range line.Records {
				own[j] = of(rec)
			}
			common := commonOf(own)
			line.Common = common.view(line.Records[0], own[0], x)
			for j, rec := range line.Records {
				var first *recordBlocks
				if rec.first != nil {
					first = of(rec.first)
				}
				recordEvidence(rec, first, own[j], common, x)
				if rec.Same.any() {
					rec.SameAs = &reviewLink{Anchor: rec.first.Anchor}
				}
			}
		}
	}
	return body
}

// foldRepresentative reports the first record of a saved fold: its summary
// carries the fold's aggregate text.
func foldRepresentative(f *analysis.Finding) bool {
	return len(f.GroupedUseIDs) > 0 && f.GroupedInto == ""
}

// recordReason returns the key of the reason record i gives, the summary
// that reason prints, and whether the record is a saved fold's first
// record, whose saved summary is its own labelled text. A record's reason is
// its own title, summary, facets, what remains, strategy and
// recommendations. A saved fold's text is never a reason (labelled
// original detail only): the fold's first record gives the summary
// of another record whose other parts are equal and whose summary its own
// begins with, or none. That record is one of its origin group, or else a
// member of its fold in the problem (a fold whose counts no longer hold has
// its members in other origin groups).
func recordReason(r *analysis.AnalysisReport, i int, group, problem []int) (key, summary string, own bool) {
	f := r.Findings[i]
	if !foldRepresentative(&f) {
		return reasonKey(&f, f.Summary), f.Summary, false
	}
	base := func(j int) bool {
		o := &r.Findings[j]
		return j != i && !foldRepresentative(o) && o.Summary != "" && strings.HasPrefix(f.Summary, o.Summary) && reasonKey(&f, o.Summary) == reasonKey(o, o.Summary)
	}
	for _, j := range group {
		if base(j) {
			return reasonKey(&r.Findings[j], r.Findings[j].Summary), r.Findings[j].Summary, true
		}
	}
	for _, j := range problem {
		if slices.Contains(f.GroupedUseIDs, r.Findings[j].UseID) && base(j) {
			return reasonKey(&r.Findings[j], r.Findings[j].Summary), r.Findings[j].Summary, true
		}
	}
	return reasonKey(&f, ""), "", true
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
// origin group lines of the records that give it. Finding holds the fields
// of the record that gives it first, with the summary recordReason found. A
// part that an earlier reason of the problem prints already, the same text,
// is left out (Same) and linked (Given); the title stays.
type htmlReason struct {
	Anchor  string
	Finding analysis.Finding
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
		{&rs.Same.Summary, "summary", f.Summary, f.Summary != ""},
		{&rs.Same.Validation, "input validation", f.Validation, true},
		{&rs.Same.Protection, "protection at this use", f.Protection, true},
		{&rs.Same.Uncertainty, "what remains", f.RecordType + "\x00" + f.Uncertainty, claimApplies(*f)},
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

type htmlChip struct {
	Status, Words string
	Named         []reviewLink
}
