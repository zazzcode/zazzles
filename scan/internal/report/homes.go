package report

// This file binds the home index of a report (analysis.BuildHomes) to the
// words, anchors and records that the HTML and the text show. Both readers
// take their counts, orders and caller lists from one homeWords value.

import (
	"crypto/sha256"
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
// worst outcome, its type, its place and location, and its reach, the same
// in HTML and text.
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
	}
	return fmt.Sprintf("%s at %s · 1 entry: %s", head, at, w.label(u.EntryID))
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
// the same record, links to it. An excerpt is its file, its byte range and
// the digest of its text. Anchors are numbered in page order (next is the
// page's counter), so they are equal for equal input.
type excerptIndex struct {
	seen map[string]string
	next *int
}

func (b *reviewBuilder) newExcerptIndex() *excerptIndex {
	return &excerptIndex{seen: map[string]string{}, next: &b.excerpts}
}

func excerptKey(e analysis.Evidence) string {
	sum := sha256.Sum256([]byte(e.Text))
	return fmt.Sprintf("%q %d %d %x", e.Span.File, e.Span.StartByte, e.Span.EndByte, sum)
}

func (x *excerptIndex) use(e analysis.Evidence, head, class string) htmlExcerpt {
	key := excerptKey(e)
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

// reasonKey is the text a group gives as its reason and repair: title,
// summary, the two facets, what remains, strategy and recommendations of its
// first record. A saved summary written for another group is no part of it:
// that record shows it, labelled, as its own detail.
func reasonKey(f *analysis.Finding, saved bool) string {
	summary := f.Summary
	if saved {
		summary = ""
	}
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

// problemBody builds what a problem shows on a card or a settings row: the
// reason and repair of each origin group, each distinct text once, in the
// order of its first group, with the groups that give it under it; in each
// group, every record with its own evidence, and each excerpt once in the
// card or row (x). A group's reason and repair are those of its first
// record, which the others share by status, check and origin. Links to the
// places in skip, the card's own lines, are left out.
func (b *reviewBuilder) problemBody(p *analysis.Problem, n int, x *excerptIndex, skip map[string]bool) htmlProblemBody {
	body := htmlProblemBody{Groups: len(p.Groups)}
	scope := problemAnchor(p, n)
	reasons := map[string]*htmlReason{}
	for _, g := range p.Groups {
		first := b.callers[g.Records[0]]
		u := &b.r.Uses[b.homes.Use[g.Records[0]]]
		saved := savedText(b.r, b.homes, g.Records[0], g.Records)
		k := reasonKey(first.Finding, saved)
		rs := reasons[k]
		if rs == nil {
			rs = &htmlReason{Anchor: reviewAnchor("reason", scope+"\x00"+k), Finding: *first.Finding, Summary: !saved}
			reasons[k] = rs
			body.Reasons = append(body.Reasons, rs)
		}
		group := &htmlEvidenceGroup{Status: g.Status, Check: g.Check, Origin: originWords(u), Count: len(g.Records)}
		if len(g.Records) > 1 {
			group.Anchor = reviewAnchor("group", first.Anchor)
		}
		rs.Groups = append(rs.Groups, group)
		var entries []string
		for k, i := range g.Records {
			c := b.callers[i]
			group.Records = append(group.Records, &htmlHomeRecord{reviewCaller: c, SavedText: k == 0 && saved})
			if !slices.Contains(entries, c.Use.EntryID) {
				entries = append(entries, c.Use.EntryID)
			}
			if f := c.Finding; len(f.GroupedUseIDs) > 0 && f.GroupedInto == "" {
				if old := reviewAnchor("group", c.Anchor); old != group.Anchor {
					group.Aliases = append(group.Aliases, old)
				}
			}
		}
		group.Entries = b.words.entriesWords(entries)
		if len(entries) == 1 {
			group.Entries = b.words.label(entries[0])
		}
		b.counts.DisplayedGroups++
		if first.Finding.Status == "confirmed_vulnerability" {
			b.counts.ConfirmedGroups++
		}
	}
	// Excerpts follow the order of the page, so that the first use shows
	// the text.
	for _, rs := range body.Reasons {
		for _, g := range rs.Groups {
			for _, rec := range g.Records {
				b.recordEvidence(rec, g.Records[0], x, skip)
			}
		}
	}
	return body
}

// recordExcerpts lists the excerpts of a use in the order the page shows
// them: input controls, the operation, each input's source and transfers,
// conditional value paths and context.
func recordExcerpts(u *analysis.CandidateUse) []analysis.Evidence {
	var out []analysis.Evidence
	if facts := u.InputFacts; facts != nil {
		out = append(out, facts.Controls...)
	}
	out = append(out, u.Sink)
	for _, d := range u.Dependencies {
		out = append(out, d.Source)
		out = append(out, d.Transfers...)
	}
	if u.Completeness != nil {
		out = append(out, u.Completeness.Evidence["conditional_value"]...)
	}
	return append(out, u.Context...)
}

// recordEvidence fills a record's links to shared places and its excerpts
// in the order the page shows them. Each excerpt is shown in full once per
// card or settings row: its text at its first use, a link to it at the
// first use in a later record. Within one record a later use shows only its
// place, and inputs with the same source and transfers are listed once. A
// record after the first of its group leaves out the excerpts that the
// first record shows and links to it once (SameAs).
func (b *reviewBuilder) recordEvidence(rec *htmlHomeRecord, first *htmlHomeRecord, x *excerptIndex, skip map[string]bool) {
	u := rec.Use
	rec.SharedLinks, rec.SharedMore = capSharedLinks(b.links[u.ID], skip)
	shared := map[string]bool{}
	if first != rec {
		for _, e := range recordExcerpts(first.Use) {
			shared[excerptKey(e)] = true
		}
	}
	omitted := map[string]bool{}
	brief := map[string]bool{}
	use := func(e analysis.Evidence, head, class string) (htmlExcerpt, bool) {
		k := excerptKey(e)
		switch {
		case shared[k]:
			omitted[k] = true
			return htmlExcerpt{}, false
		case brief[k]:
			return htmlExcerpt{Head: head, Class: class, Brief: true}, true
		}
		brief[k] = true
		return x.use(e, head, class), true
	}
	if facts := u.InputFacts; facts != nil {
		for _, c := range facts.Controls {
			if e, ok := use(c, c.Kind+" · "+spanWords(c.Span), "technical"); ok {
				rec.Controls = append(rec.Controls, e)
			}
		}
	}
	if e, ok := use(u.Sink, spanWords(u.Sink.Span), "location"); ok {
		rec.Observed = &e
	}
	rec.InputCount = len(u.Dependencies)
	chains := map[string]*htmlInput{}
	for n, d := range u.Dependencies {
		keys := []string{excerptKey(d.Source)}
		for _, t := range d.Transfers {
			keys = append(keys, excerptKey(t))
		}
		chain := strings.Join(keys, "\x00")
		if in := chains[chain]; in != nil {
			in.Same = append(in.Same, n+1)
			continue
		}
		in := &htmlInput{Number: n + 1}
		chains[chain] = in
		if e, ok := use(d.Source, spanWords(d.Source.Span), "location"); ok {
			in.Source = &e
		}
		for _, t := range d.Transfers {
			if e, ok := use(t, t.Kind+" · "+spanWords(t.Span), "technical"); ok {
				in.Transfers = append(in.Transfers, e)
			}
		}
		if in.Source == nil && len(in.Transfers) == 0 {
			in.Shown = true
		}
		rec.Inputs = append(rec.Inputs, in)
	}
	if u.Completeness != nil {
		for _, c := range u.Completeness.Evidence["conditional_value"] {
			if e, ok := use(c, spanWords(c.Span), "location"); ok {
				rec.Conditional = append(rec.Conditional, e)
			}
		}
	}
	for _, c := range u.Context {
		if e, ok := use(c, spanWords(c.Span), "location"); ok {
			rec.Context = append(rec.Context, e)
		}
	}
	rec.SameFacts = first != rec && u.InputFacts != nil && sameInputFacts(first.Use, u)
	if len(omitted) > 0 || rec.SameFacts {
		rec.SameAs = &reviewLink{Anchor: first.Anchor, Label: boundedReviewText(first.Finding.ID)}
		rec.SameCount = len(omitted)
	}
}

// sameInputFacts reports two records with the same input origin and type
// evidence.
func sameInputFacts(a, b *analysis.CandidateUse) bool {
	x, _ := json.Marshal(a.InputFacts)
	y, _ := json.Marshal(b.InputFacts)
	return string(x) == string(y)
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

// SameWords names the later inputs with the same source and transfers:
// "also the path of input 2", "also the path of inputs 3, 7".
func (in *htmlInput) SameWords() string {
	if len(in.Same) == 0 {
		return ""
	}
	parts := make([]string, len(in.Same))
	for i, n := range in.Same {
		parts[i] = strconv.Itoa(n)
	}
	if len(parts) == 1 {
		return "also the path of input " + parts[0]
	}
	return "also the path of inputs " + strings.Join(parts, ", ")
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
// origin groups whose first record gives it. Summary is false when the
// summary is a saved text written for another group.
type htmlReason struct {
	Anchor  string
	Finding analysis.Finding
	Summary bool
	Groups  []*htmlEvidenceGroup
}

// htmlEvidenceGroup is one origin group as a line: its result, origin,
// check, records and entries, and under it each record.
type htmlEvidenceGroup struct {
	Anchor                         string
	Aliases                        []string
	Status, Check, Origin, Entries string
	Count                          int
	Records                        []*htmlHomeRecord
}

// htmlHomeRecord is one record on a card or a settings row with its own
// evidence. SavedText marks the first record of a group whose saved summary
// was written for other records: it shows that summary, labelled.
type htmlHomeRecord struct {
	*reviewCaller
	SavedText bool
	// SameAs is the first record of the group, when it shows excerpts that
	// this record shares, or its input facts; SameCount counts the excerpts,
	// SameFacts tells that the input facts are the same.
	SameAs      *reviewLink
	SameCount   int
	SameFacts   bool
	InputCount  int
	SharedLinks []htmlSharedLink
	SharedMore  int
	Observed    *htmlExcerpt
	Controls    []htmlExcerpt
	Inputs      []*htmlInput
	Conditional []htmlExcerpt
	Context     []htmlExcerpt
}

// htmlInput is one input of a record: its number, the numbers of later
// inputs with the same source and transfers, and the excerpts of its source
// and transfers that this record shows. Shown is true when the group's
// first record shows them all.
type htmlInput struct {
	Number    int
	Same      []int
	Source    *htmlExcerpt
	Transfers []htmlExcerpt
	Shown     bool
}

// htmlExcerpt is one use of an excerpt: its head line, and the text at its
// first use in the card or row, a link to that use at the first use in a
// record, or nothing more (Brief) when the record or its group's first
// record already shows it.
type htmlExcerpt struct {
	Anchor, Head, Class, Text string
	First, Brief              bool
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
