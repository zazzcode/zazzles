package report

// This file binds the home index of a report (analysis.BuildHomes) to the
// words, anchors and records that the HTML and the text show. Both readers
// take their counts, orders and caller lists from one homeWords value.

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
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

// cardKind is the Kind column of a card: a registered function when a problem on it lies in
// a registered definition.
func cardKind(c *analysis.Card, registered bool) string {
	if registered {
		return "Registered function"
	}
	if c.FunctionID != "" {
		return "Function"
	}
	return "Code line"
}

// cardPlace is the Place column: the function's name, the line label of a
// function without one, or the first line of the operation's text.
func (w *homeWords) cardPlace(c *analysis.Card) string {
	switch {
	case c.FunctionID == "":
	case analysis.UnnamedFunction(c.FunctionName):
		return c.FunctionName
	default:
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

// startItem is what the page shows of one ranked item: on a row of the
// Start here panel, as the rank label of its card, setting group or entry
// row, and joined (Words) as the one line of text. Head is "Repair 1" for a
// repair, or "Investigate · rank 1"; Counts are its problems by worst
// outcome; Reach names the entries its repair affects and those still to
// verify, or that its reach is not recorded.
type startItem struct {
	Rank          int
	Repair        bool
	Head, Part    string
	Counts        []startCount
	Reach         []string
	Place, Anchor string
}

// startCount is the problems of an item with one worst outcome: "1 Exposed".
type startCount struct{ Status, Words string }

// Words is the line of the item: head, counts, reach and place.
func (s startItem) Words() string { return strings.Join(append(s.parts(), s.Place), " · ") }

// Prefix is the head without its rank number: "Repair " or "Investigate ·
// rank ", read before the number on the panel.
func (s startItem) Prefix() string { return strings.TrimSuffix(s.Head, strconv.Itoa(s.Rank)) }

// Label is the rank label of the item's row: the line without its place.
func (s startItem) Label() string { return strings.Join(s.parts(), " · ") }

func (s startItem) parts() []string {
	counts := make([]string, len(s.Counts))
	for i, c := range s.Counts {
		counts[i] = c.Words
	}
	return append([]string{s.Head, strings.Join(counts, ", ")}, s.Reach...)
}

// startWords name the item of "Start here" (analysis.Homes.First), the
// same in HTML and text.
func (w *homeWords) startWords(it *analysis.RankedHome) string { return w.startItem(it).Words() }

// startItem reads one ranked item: its rank, its problems by worst outcome,
// the entries its repair affects (RankedHome.Affected) and the further
// entries to verify (RankedHome.Others). An entry's problem in a file that
// a page includes counts the page's entry only; the entries that open the
// file directly (RankedHome.Direct) are named apart, still to verify.
func (w *homeWords) startItem(it *analysis.RankedHome) startItem {
	s := startItem{Rank: it.Rank, Repair: scanmeaning.TierOf(it.Worst) == scanmeaning.TierRepair, Head: "Repair " + strconv.Itoa(it.Rank), Place: w.itemPlace(it)}
	if !s.Repair {
		s.Head = "Investigate · rank " + strconv.Itoa(it.Rank)
	}
	switch it.Kind {
	case scanmeaning.HomeSetting:
		s.Part = "Settings"
	case scanmeaning.HomeCard:
		s.Part = "Shared findings"
	default:
		s.Part = "Entry-specific findings"
	}
	counts := map[analysis.Outcome]int{}
	for _, p := range w.itemProblems(it) {
		counts[w.h.Problems[p].Worst]++
	}
	for _, o := range scanmeaning.Outcomes() {
		if n := counts[o]; n > 0 && o.Active() {
			s.Counts = append(s.Counts, startCount{outcomeStatus(o), fmt.Sprintf("%d %s", n, o.Column())})
		}
	}
	switch {
	case it.Impact != nil:
		s.Reach = append(s.Reach, w.affectedWords(it.Affected, "affected"))
		if len(it.Others) > 0 {
			s.Reach = append(s.Reach, w.affectedWords(it.Others, "additional")+" to verify")
		}
		if len(it.Direct) > 0 {
			s.Reach = append(s.Reach, w.affectedWords(it.Direct, "")+" opening the file directly to verify")
		}
	case s.Repair:
		s.Reach = append(s.Reach, "reach not recorded")
	}
	return s
}

// itemProblems are the problems of a ranked item: of its setting group, its
// card, or the entry's own.
func (w *homeWords) itemProblems(it *analysis.RankedHome) []int {
	switch it.Kind {
	case scanmeaning.HomeSetting:
		return w.h.SettingOf(it.ID).Problems
	case scanmeaning.HomeCard:
		return w.h.CardOf(it.ID).Problems
	}
	if e := w.h.Entries[it.ID]; e != nil {
		return e.Problems
	}
	return nil
}

// affectedWords counts entries with an adjective, if any: "10 affected
// routes" when every one is a route, else "3 affected entries".
func (w *homeWords) affectedWords(ids []string, adjective string) string {
	one, many := w.unit(ids)
	if len(ids) == 1 {
		many = one
	}
	return strings.Join(slices.DeleteFunc([]string{strconv.Itoa(len(ids)), adjective, many}, func(s string) bool { return s == "" }), " ")
}

// unit is the word for entries counted together: "route" and "routes" when
// every one is an HTTP entry, else "entry" and "entries". "View N routes"
// and the count of the filter bar both read it.
func (w *homeWords) unit(ids []string) (one, many string) {
	if slices.ContainsFunc(ids, func(id string) bool { return w.kinds[id] != "http" }) {
		return "entry", "entries"
	}
	return "route", "routes"
}

// itemPlace names the place of a ranked item: the card's function and its
// location, the setting group, or the entry.
func (w *homeWords) itemPlace(it *analysis.RankedHome) string {
	switch it.Kind {
	case scanmeaning.HomeSetting:
		return w.settingGroupWords(w.h.SettingOf(it.ID))
	case scanmeaning.HomeCard:
		c := w.h.CardOf(it.ID)
		file, lines := cardLines(c)
		return fmt.Sprintf("%s at %s:%s", w.cardPlace(c), file, lines)
	}
	return w.label(it.ID)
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

// settingAnchor is the anchor of one check of a settings row: its place,
// check and reach. The row of a setting problem keeps the anchors of all its
// checks, the first as its anchor and the others as aliases.
func settingAnchor(u *analysis.CandidateUse, h analysis.SettingHome) string {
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

// startRows is the number of repairs the Start here panel lists.
const startRows = 2

// htmlStart is the Start here panel: the first repairs in rank order, each
// linked by the stable anchor of its card, setting group or entry row, never
// by the position of a row, and one line with the findings of every other
// item by result. With no repair it shows the item of rank 1, an
// investigation; with neither the page has no panel.
type htmlStart struct {
	Items  []startItem
	Rest   string
	Repair bool
}

// start builds the Start here panel from the ranked items
// (analysis.Homes.First and Homes.Repair).
func (b *reviewBuilder) start() *htmlStart {
	h := b.homes
	first := h.First()
	if first == nil {
		return nil
	}
	v := &htmlStart{Repair: scanmeaning.TierOf(first.Worst) == scanmeaning.TierRepair}
	if !v.Repair {
		v.Items = []startItem{b.startRow(first)}
		return v
	}
	var shown analysis.OutcomeCounts
	for i := range h.Repair {
		it := &h.Repair[i]
		if len(v.Items) == startRows || scanmeaning.TierOf(it.Worst) != scanmeaning.TierRepair {
			break
		}
		v.Items = append(v.Items, b.startRow(it))
		for _, p := range b.words.itemProblems(it) {
			shown.Add(h.Problems[p].Worst)
		}
	}
	t := h.Totals
	all := t.Settings.Plus(t.Shared).Plus(t.Entries)
	v.Rest = restWords(all.Vulnerable-shown.Vulnerable, all.Exposed-shown.Exposed, all.PoorPractice-shown.PoorPractice)
	return v
}

// startRow is one row of the panel, with the anchor of its item.
func (b *reviewBuilder) startRow(it *analysis.RankedHome) startItem {
	s := b.words.startItem(it)
	s.Anchor = reviewAnchor("entry", it.ID)
	switch it.Kind {
	case scanmeaning.HomeCard:
		s.Anchor = cardAnchor(it.ID)
	case scanmeaning.HomeSetting:
		s.Anchor = settingGroupAnchor(b.homes.SettingOf(it.ID))
	}
	return s
}

// restWords count the findings the panel does not list, by result: "3 more
// findings · 2 Vulnerable and 1 Poor practice"; "" for none.
func restWords(vulnerable, exposed, poor int) string {
	var parts []string
	for _, c := range []struct {
		n int
		o analysis.Outcome
	}{{vulnerable, analysis.OutcomeConfirmed}, {exposed, analysis.OutcomeExposed}, {poor, analysis.OutcomePoorPractice}} {
		if c.n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", c.n, c.o.Column()))
		}
	}
	n := vulnerable + exposed + poor
	if n == 0 {
		return ""
	}
	list := parts[len(parts)-1]
	if len(parts) > 1 {
		list = strings.Join(parts[:len(parts)-1], ", ") + " and " + list
	}
	return plural(n, "more finding") + " · " + list
}

// rankLabel is the rank label of a card, setting group or entry row: the
// item's line without its place, for a repair only; "" otherwise.
func (w *homeWords) rankLabel(it *analysis.RankedHome) string {
	if it == nil || scanmeaning.TierOf(it.Worst) != scanmeaning.TierRepair {
		return ""
	}
	return w.startItem(it).Label()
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
// recommendations. A saved fold's text is never a reason (design 3:
// labelled original detail only): the fold's first record gives the summary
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

// The list blocks of a record. Each is printed as items: input values,
// controls and gaps of the input facts, inputs, conditional value paths and
// additional context.
const (
	listValues = iota
	listControls
	listGaps
	listInputs
	listConditional
	listContext
	listCount
)

// listItem is one item of a record's list: its printed text (key), its
// occurrence among equal items of the list, from 1, and its position in
// the record's saved list.
type listItem struct {
	key   string
	n, at int
}

// itemID is an item as compared between records: its text and occurrence,
// so that a record with an input twice keeps both.
type itemID struct {
	key string
	n   int
}

func listOf(keys []string, at []int) []listItem {
	seen := map[string]int{}
	out := make([]listItem, len(keys))
	for i, k := range keys {
		seen[k]++
		out[i] = listItem{key: k, n: seen[k], at: i}
		if at != nil {
			out[i].at = at[i]
		}
	}
	return out
}

// recordBlocks are the blocks of evidence a record on a card or settings
// row prints. A block that is one value is the text it prints, the
// record's own finding, use and context IDs aside: those the record always
// shows. A list block is its items.
type recordBlocks struct {
	answers, assessment, resolved, xss, shared, technical string
	observed                                              excerptKey
	present                                               blocksPresent
	// facts says the record has input facts, with factHead its head.
	facts    bool
	factHead string
	lists    [listCount][]listItem
}

type blocksPresent struct{ assessment, resolved, xss, shared, technical bool }

// excerptText is an excerpt item as printed: its head, its place and its
// text.
func excerptText(head string, e analysis.Evidence) string {
	return fmt.Sprintf("%s\x00%s\x00%d\x00%d\x00%s", head, e.Span.File, e.Span.StartByte, e.Span.EndByte, e.Text)
}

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
	k.technical, k.present.technical = key([]any{a.AnswerDetails, u.Check}), len(a.AnswerDetails) > 0 || u.Check != nil
	k.observed = keyOf(u.Sink)
	var lists [listCount][]string
	if facts := u.InputFacts; facts != nil {
		k.facts, k.factHead = true, facts.Acquisition+"\x00"+facts.Framework
		for _, v := range facts.Values {
			lists[listValues] = append(lists[listValues], strings.Join([]string{v.Origin, v.InitialType, v.SinkType, spanWords(v.Source.Span)}, "\x00"))
		}
		for _, e := range facts.Controls {
			lists[listControls] = append(lists[listControls], excerptText(controlHead(e), e))
		}
		for _, g := range facts.Gaps {
			lists[listGaps] = append(lists[listGaps], g.Kind+"\x00"+g.Detail)
		}
	}
	for _, d := range u.Dependencies {
		in := []string{excerptText(spanWords(d.Source.Span), d.Source)}
		for _, t := range d.Transfers {
			in = append(in, excerptText(controlHead(t), t))
		}
		lists[listInputs] = append(lists[listInputs], strings.Join(in, "\x01"))
	}
	for _, e := range conditionalPaths(u) {
		lists[listConditional] = append(lists[listConditional], excerptText(spanWords(e.Span), e))
	}
	var at []int
	for n := range contextPlaces(u) {
		e := u.Context[n]
		lists[listContext] = append(lists[listContext], excerptText(spanWords(e.Span), e))
		at = append(at, n)
	}
	for l := range listCount {
		if l == listContext {
			k.lists[l] = listOf(lists[l], at)
			continue
		}
		k.lists[l] = listOf(lists[l], nil)
	}
	return k
}

// conditionalPaths are the conditional value paths of a use.
func conditionalPaths(u *analysis.CandidateUse) []analysis.Evidence {
	if u.Completeness == nil {
		return nil
	}
	return u.Completeness.Evidence["conditional_value"]
}

// contextPlaces yields the positions of a use's additional context that it
// prints: each place once, and none that the record shows otherwise, its
// operation, an input's source or transfer, a control or a conditional
// path. A record's context list on the page is this list.
func contextPlaces(u *analysis.CandidateUse) func(func(int) bool) {
	return func(yield func(int) bool) {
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
		for _, c := range conditionalPaths(u) {
			shown[keyOf(c)] = true
		}
		for n, c := range u.Context {
			if shown[keyOf(c)] {
				continue
			}
			shown[keyOf(c)] = true
			if !yield(n) {
				return
			}
		}
	}
}

// controlHead is the head of a control or transfer: its kind and place.
func controlHead(e analysis.Evidence) string { return e.Kind + " · " + spanWords(e.Span) }

// lineCommon is what every record on a line of two or more records has:
// for each list, its common items; facts when every record has input facts
// with one head and the line prints that block (common items, or none in
// any record); noInputs when no record has an input.
type lineCommon struct {
	count          int
	facts, noInput bool
	items          [listCount]map[itemID]bool
}

// commonOf is the common part of a line's records, nil for a line of one
// record.
func commonOf(blocks []*recordBlocks) *lineCommon {
	if len(blocks) < 2 {
		return nil
	}
	c := &lineCommon{count: len(blocks), noInput: true}
	for l := range listCount {
		set := map[itemID]bool{}
		for _, it := range blocks[0].lists[l] {
			set[itemID{it.key, it.n}] = true
		}
		for _, k := range blocks[1:] {
			other := map[itemID]bool{}
			for _, it := range k.lists[l] {
				other[itemID{it.key, it.n}] = true
			}
			for id := range set {
				if !other[id] {
					delete(set, id)
				}
			}
		}
		c.items[l] = set
	}
	head, empty := true, true
	for _, k := range blocks {
		head = head && k.facts && k.factHead == blocks[0].factHead
		empty = empty && len(k.lists[listValues])+len(k.lists[listControls])+len(k.lists[listGaps]) == 0
		c.noInput = c.noInput && len(k.lists[listInputs]) == 0
	}
	if !head {
		c.items[listValues], c.items[listControls], c.items[listGaps] = nil, nil, nil
	}
	c.facts = head && (empty || len(c.items[listValues])+len(c.items[listControls])+len(c.items[listGaps]) > 0)
	return c
}

// has reports an item of list l that every record of the line has.
func (c *lineCommon) has(l int, it listItem) bool {
	return c != nil && c.items[l][itemID{it.key, it.n}]
}

// view is what the line prints of its common part, from its first record
// rec, whose items are the common ones: nil when there is nothing.
func (c *lineCommon) view(rec *htmlHomeRecord, k *recordBlocks, x *excerptIndex) *htmlCommon {
	if c == nil {
		return nil
	}
	u := rec.Use
	common := func(l int, it listItem) bool { return c.has(l, it) }
	v := &htmlCommon{Count: c.count, NoInputs: c.noInput}
	if c.facts {
		v.Facts = factsView(u.InputFacts, k, common, true, x)
	}
	for _, it := range k.lists[listInputs] {
		if common(listInputs, it) {
			v.Inputs = append(v.Inputs, inputView(u.Dependencies[it.at], 0, x))
		}
	}
	v.Conditional = excerptItems(conditionalPaths(u), k.lists[listConditional], listConditional, common, x)
	v.Context = excerptItems(u.Context, k.lists[listContext], listContext, common, x)
	if v.Facts == nil && len(v.Inputs) == 0 && !v.NoInputs && len(v.Conditional) == 0 && len(v.Context) == 0 {
		return nil
	}
	return v
}

// factsView is the input facts block with the items keep selects; caveat
// adds the line that facts are not protection.
func factsView(facts *analysis.InputFacts, k *recordBlocks, keep func(int, listItem) bool, caveat bool, x *excerptIndex) *htmlFacts {
	v := &htmlFacts{InputFacts: facts, Caveat: caveat}
	for _, it := range k.lists[listValues] {
		if keep(listValues, it) {
			v.Values = append(v.Values, facts.Values[it.at])
		}
	}
	for _, it := range k.lists[listControls] {
		if keep(listControls, it) {
			e := facts.Controls[it.at]
			v.Controls = append(v.Controls, x.use(e, controlHead(e), "technical"))
		}
	}
	for _, it := range k.lists[listGaps] {
		if keep(listGaps, it) {
			v.Gaps = append(v.Gaps, facts.Gaps[it.at])
		}
	}
	return v
}

// inputView is one input with its source and transfers; number 0 is an
// input of every record of a line, which has no number of its own.
func inputView(d analysis.Dependency, number int, x *excerptIndex) *htmlInput {
	in := &htmlInput{Number: number, Source: x.use(d.Source, spanWords(d.Source.Span), "location")}
	for _, t := range d.Transfers {
		in.Transfers = append(in.Transfers, x.use(t, controlHead(t), "technical"))
	}
	return in
}

// excerptItems are the excerpts of list l that keep selects.
func excerptItems(all []analysis.Evidence, items []listItem, l int, keep func(int, listItem) bool, x *excerptIndex) []htmlExcerpt {
	var out []htmlExcerpt
	for _, it := range items {
		if keep(l, it) {
			e := all[it.at]
			out = append(out, x.use(e, spanWords(e.Span), "location"))
		}
	}
	return out
}

// sameBlocksView names the blocks of a later record that are one value and
// equal to the same block of its group's first record: the record leaves
// them out and links to that record. Lists are never compared with one
// record (lineCommon).
type sameBlocksView struct {
	Answers, Assessment, Resolved, XSS, Shared, Observed, Technical bool
}

func (s sameBlocksView) any() bool { return s.words() != "" }

// words lists the blocks of the record's "same as" line, in page order.
func (s sameBlocksView) words() string {
	var out []string
	for _, b := range []struct {
		same bool
		name string
	}{{s.Answers, "model answer"}, {s.Assessment, "gaps and judgment"}, {s.Resolved, "model-resolved provenance"}, {s.XSS, "rendering"},
		{s.Shared, "shared code links"}, {s.Observed, "observed operation"}, {s.Technical, "decision answers and declared checks"}} {
		if b.same {
			out = append(out, b.name)
		}
	}
	return strings.Join(out, ", ")
}

// SameWords is the text of the record's "same as" line.
func (r *htmlHomeRecord) SameWords() string { return r.Same.words() }

// recordEvidence fills a record's blocks and their excerpts in the order
// the page shows them. first is the blocks of the group's first record, nil
// for that record itself, own the record's, and common what every record
// of its line has. A later record leaves out a block that is one value and
// equal to the first record's (Same). Of each list the record prints the
// items outside the line's common items. Each excerpt is printed in full
// once per card or settings row; every later use names its place and links
// to that print.
func recordEvidence(rec *htmlHomeRecord, first, own *recordBlocks, common *lineCommon, x *excerptIndex) {
	u := rec.Use
	s := &rec.Same
	if first != nil {
		s.Answers = first.answers == own.answers
		s.Assessment = first.present.assessment && first.assessment == own.assessment
		s.Resolved = first.present.resolved && first.resolved == own.resolved
		s.XSS = first.present.xss && first.xss == own.xss
		s.Shared = first.present.shared && first.shared == own.shared
		s.Observed = first.observed == own.observed
		s.Technical = first.present.technical && first.technical == own.technical
	}
	mine := func(l int, it listItem) bool { return !common.has(l, it) }
	if u.InputFacts != nil {
		whole := common == nil || !common.facts
		f := factsView(u.InputFacts, own, mine, whole, x)
		if whole || len(f.Values)+len(f.Controls)+len(f.Gaps) > 0 {
			rec.Facts = f
		}
	}
	if !s.Observed {
		e := x.use(u.Sink, "Observed operation · "+spanWords(u.Sink.Span), "location")
		rec.Observed = &e
	}
	rec.InputCount = len(u.Dependencies)
	for _, it := range own.lists[listInputs] {
		if mine(listInputs, it) {
			rec.Inputs = append(rec.Inputs, inputView(u.Dependencies[it.at], it.at+1, x))
		}
	}
	// The block is printed with an input of its own, or to say that the
	// record has none when its line does not say so.
	rec.ShowSources = len(rec.Inputs) > 0 || len(u.Dependencies) == 0 && (common == nil || !common.noInput)
	rec.TechnicalHead = !s.Technical
	rec.Conditional = excerptItems(conditionalPaths(u), own.lists[listConditional], listConditional, mine, x)
	rec.Context = excerptItems(u.Context, own.lists[listContext], listContext, mine, x)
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
		group := &htmlSettingGroup{Anchor: settingGroupAnchor(g), Kind: g.Home.Kind, Head: b.words.settingGroupWords(g),
			Repair: b.homes.RankOf(scanmeaning.HomeSetting, g.Key)}
		group.RankLabel = b.words.rankLabel(group.Repair)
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
				anchor := settingAnchor(u, homes[u.ID])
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
				// reaches it through its links to problems elsewhere.
				if row := b.rows[c.Use.EntryID]; row != nil && !members[c.Use.EntryID] && !slices.ContainsFunc(row.SettingLinks, func(l reviewLink) bool { return l.Anchor == set.Anchor }) {
					row.SettingLinks = append(row.SettingLinks, reviewLink{Anchor: set.Anchor, Label: boundedReviewText(fmt.Sprintf("%s at %s:%d", set.Check, first.Sink.Span.File, first.Sink.Span.StartLine))})
				}
			}
			slices.SortFunc(set.Carriers, func(a, b reviewLink) int { return strings.Compare(a.Label+a.Anchor, b.Label+b.Anchor) })
			set.Add(pr.Worst)
			set.Mixed = mixedMarks(h, []int{p})
			set.Pills = settingPills(b.r, pr.Records)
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
		defs := b.reg.ofCard(c)
		card := &htmlCard{Anchor: cardAnchor(c.ID), ID: c.ID, Kind: cardKind(c, len(defs) > 0), Place: w.cardPlace(c), File: file, Lines: lines,
			OutcomeCounts: c.Counts, Mixed: mixedMarks(h, c.Problems),
			Behind: w.entriesWords(c.Entries), BehindCount: len(c.Entries), Open: cardOpen(c), ProblemCount: len(c.Problems),
			Active: c.EntriesActive, Repair: b.homes.RankOf(scanmeaning.HomeCard, c.ID)}
		card.RankLabel = w.rankLabel(card.Repair)
		head, rest, _ := strings.Cut(card.Behind, " · ")
		card.CallerHeading = "All " + head + " behind this place"
		if c.FunctionID != "" {
			card.CallerHeading = "All " + head + " that reach this function"
		}
		for _, d := range defs {
			card.Registered = append(card.Registered, joinFacts(b.reg.facts(d, false)))
			for _, n := range b.reg.similar(d, c.Entries) {
				card.Similar = append(card.Similar, b.similarRoutes(n))
			}
		}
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
				hp := b.problem(pr, p, x, own)
				if len(pr.Callers) < len(c.Entries) {
					hp.Affects += fmt.Sprintf(" · reached by %d of the %d", len(pr.Callers), len(c.Entries))
				}
				hop.Problems = append(hop.Problems, hp)
				o, seen := worst[pr.Type]
				if !seen {
					types, o = append(types, pr.Type), analysis.OutcomeNotApplicable
				}
				worst[pr.Type] = scanmeaning.Worst(o, pr.Worst)
			}
			card.Operations = append(card.Operations, hop)
		}
		for _, t := range types {
			card.Categories = append(card.Categories, settingPill{Status: outcomeStatus(worst[t]), Label: typeLabel(t) + " · " + worst[t].Column()})
		}
		kinds := map[string]bool{}
		for _, id := range c.Entries {
			kinds[w.kinds[id]] = true
		}
		mixed := len(kinds) > 1
		for _, id := range c.Entries {
			line := &htmlCardCaller{Anchor: callerAnchor(c.ID, id), Label: w.label(id), EntryAnchor: reviewAnchor("entry", id), worst: analysis.OutcomeNotApplicable, id: id}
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
				line.worst = scanmeaning.Worst(line.worst, caller.Worst)
				line.Results = append(line.Results, htmlCallerResult{Line: pr.StartLine, Type: typeLabel(pr.Type), Words: caller.Worst.Words(),
					Status: outcomeStatus(caller.Worst), Anchor: b.callers[w.recordAt(pr, id)].Anchor})
			}
			card.Callers = append(card.Callers, line)
		}
		slices.SortStableFunc(card.Callers, func(a, b *htmlCardCaller) int {
			return cmp.Or(cmp.Compare(a.worst.Priority(), b.worst.Priority()), strings.Compare(a.Label, b.Label))
		})
		card.Lists = callerLists(card, w)
		card.AffectedAnchor = affectedAnchor(c.ID)
		card.Views, card.FilterDetail = w.routeViews(c, card.Repair)
		for _, l := range card.Lists {
			card.CallersMore += max(len(l.Callers)-cardCallerLimit, 0)
		}
		out = append(out, card)
	}
	return out
}

// similarRoutes is one list "Similar routes without it" of a card: ten links, and the
// roster of the object for the rest.
func (b *reviewBuilder) similarRoutes(n neighbors) htmlSimilar {
	out := htmlSimilar{Head: n.words(b.reg), Roster: objectLink(n.object), More: max(len(n.entries)-registeredEntryLimit, 0)}
	for _, id := range n.entries[:len(n.entries)-out.More] {
		link := b.entryLink(id)
		link.Label = b.words.label(id)
		out.Entries = append(out.Entries, link)
	}
	return out
}

// callerLists splits a card's callers in two lists when its impact is
// known: Affected, the entries its repair affects (RankedHome.Affected),
// and Additional entries to verify (RankedHome.Others); no entry stands in
// both. Without an impact one list holds every caller. Each list keeps the
// order of the callers.
func callerLists(card *htmlCard, w *homeWords) []htmlCallerList {
	it := card.Repair
	if it == nil || it.Impact == nil {
		return []htmlCallerList{{Callers: card.Callers}}
	}
	affected := htmlCallerList{Anchor: affectedAnchor(card.ID), Head: "Affected · " + w.entriesWords(it.Affected)}
	verify := htmlCallerList{Anchor: reviewAnchor("verify", card.ID), Head: "Additional entries to verify · " + w.entriesWords(it.Others)}
	for _, c := range card.Callers {
		if slices.Contains(it.Affected, c.id) {
			affected.Callers = append(affected.Callers, c)
		} else {
			verify.Callers = append(verify.Callers, c)
		}
	}
	if len(verify.Callers) == 0 {
		return []htmlCallerList{affected}
	}
	return []htmlCallerList{affected, verify}
}

// htmlRouteView is a "View N routes" control of a card: the entries its
// repair affects in one entry table (source-rows, or client-source-rows for
// browser entries), counted apart.
type htmlRouteView struct {
	Table, Words string
}

// routeViews are the "View N routes" controls of a card with a known
// impact, one for each entry table that holds affected entries, and the
// words the filter bar says of it: the types of its problems at its top
// priority, each with the result of its problems.
func (w *homeWords) routeViews(c *analysis.Card, it *analysis.RankedHome) ([]htmlRouteView, string) {
	if it == nil || it.Impact == nil {
		return nil, ""
	}
	var server, browser []string
	for _, id := range it.Affected {
		if w.kinds[id] == "browser" {
			browser = append(browser, id)
		} else {
			server = append(server, id)
		}
	}
	var views []htmlRouteView
	if len(server) > 0 {
		views = append(views, htmlRouteView{"source-rows", w.affectedWords(server, "")})
	}
	if len(browser) > 0 {
		views = append(views, htmlRouteView{"client-source-rows", kindWords("browser", len(browser), false)})
	}
	// Vulnerable and Exposed are one priority and two results: each type
	// stands with its own.
	types := map[analysis.Outcome][]string{}
	for _, p := range c.Problems {
		pr := &w.h.Problems[p]
		if l := typeLabel(pr.Type); scanmeaning.Affects(it.Worst, pr.Worst) && !slices.Contains(types[pr.Worst], l) {
			types[pr.Worst] = append(types[pr.Worst], l)
		}
	}
	var detail []string
	for _, o := range scanmeaning.Outcomes() {
		if len(types[o]) > 0 {
			detail = append(detail, strings.Join(types[o], ", ")+" · "+o.Column())
		}
	}
	return views, strings.Join(detail, "; ")
}

// affectedAnchor is the anchor of a card's Affected list: "View N routes"
// leads there without a script.
func affectedAnchor(card string) string { return reviewAnchor("affected", card) }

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
	for _, o := range p.Also {
		hp.Also = append(hp.Also, o.Column())
	}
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
		row.OutcomeCounts = e.Counts
		row.Mixed = mixedMarks(h, e.Problems)
		row.Elsewhere = e.ElsewhereCount
		// Shared findings are the problems elsewhere where this entry's own
		// result asks for a repair, each once (a problem has one home, so it
		// is one item of one line); the other links keep their own result
		// apart, outside that count.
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
				if o.Repair() {
					line.Items = append(line.Items, item)
					row.Shared++
				} else {
					line.Others = append(line.Others, item)
				}
			}
			if len(line.Items) > 0 {
				row.ElsewhereLinks = append(row.ElsewhereLinks, htmlElsewhere{Anchor: line.Anchor, Head: line.Head, Items: line.Items})
			}
			if len(line.Others) > 0 {
				row.OtherLinks = append(row.OtherLinks, htmlElsewhere{Anchor: line.Anchor, Head: line.Head, Items: line.Others})
			}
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
	analysis.OutcomeCounts
	Behind, Open string
	// BehindUnit is Behind without its leading count: "routes", or
	// "entries · 43 routes · 1 function entry".
	BehindUnit                string
	BehindCount, ProblemCount int
	// Mixed are the mixed problems among the counted ones.
	Mixed []mixedMark
	// Active is the number of entries behind the card with an open result.
	Active        int
	Categories    []settingPill
	Operations    []*htmlCardOperation
	Callers       []*htmlCardCaller
	CallerHeading string
	// Lists are the callers in one list, or split into Affected and
	// Additional entries to verify (callerLists); CallersMore counts the
	// lines each list hides until "Show more".
	Lists       []htmlCallerList
	CallersMore int
	// AffectedAnchor is the anchor of the Affected list; Views lead there
	// and, with the script, filter an entry table to the affected entries,
	// which the bar names with FilterDetail.
	AffectedAnchor string
	Views          []htmlRouteView
	FilterDetail   string
	// Registered are the sentences about each registered definition that holds a problem of
	// the card, and Similar its lists of similar routes without it.
	Registered []factLine
	Similar    []htmlSimilar
	// Repair is the card's repair rank and impact, and RankLabel its rank
	// label (homeWords.rankLabel).
	Repair    *analysis.RankedHome
	RankLabel string
}

// htmlSimilar is a list of entries beside those whose own lines name a function, a fact of
// the registrations.
type htmlSimilar struct {
	Head    factLine
	Entries []reviewLink
	More    int
	Roster  factPart
}

type htmlCardOperation struct {
	Anchor, File string
	Line         int
	Excerpt      htmlExcerpt
	Problems     []*htmlProblem
}

type htmlProblem struct {
	Anchor, Key, Type, TypeLabel, Worst, WorstWords, Affects string
	// Also are the outcomes shown beside the worst of a mixed problem.
	Also          []string
	Line, Overlap int
	Chips         []htmlChip
	Body          htmlProblemBody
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

// htmlEvidenceGroup is one origin group as a line under one reason: its
// result, origin, check, records and entries, what every record on it has
// (Common), and under it each record of the group that gives this reason.
// The line that holds the group's first record has the group's anchor; all
// lines of a group have its Unit, by which the filter counts it once.
type htmlEvidenceGroup struct {
	Anchor                               string
	Aliases                              []string
	Status, Check, Origin, Entries, Unit string
	Count                                int
	Common                               *htmlCommon
	Records                              []*htmlHomeRecord
}

// htmlCommon is what every record on a line of two or more records has,
// printed once on the line: the input facts head with its common values,
// controls and gaps, the common inputs, or that no record has an input,
// and the common conditional paths and context places.
type htmlCommon struct {
	Count                int
	Facts                *htmlFacts
	Inputs               []*htmlInput
	NoInputs             bool
	Conditional, Context []htmlExcerpt
}

// htmlHomeRecord is one record on a card or a settings row with its own
// evidence. Reason is the anchor of the reason it gives. SavedText marks a
// saved fold's first record: it shows its saved summary, labelled, and
// Stale adds the note that its counts are not current when they do not
// hold for the records of its group.
type htmlHomeRecord struct {
	*reviewCaller
	SavedText bool
	Stale     bool
	Reason    string
	// first is the first record of the group, nil for that record. Same
	// names the blocks that are one value and equal to that record's, which
	// this record leaves out, and SameAs links to it.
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

// htmlFacts is what a record or a line prints of input origin and type
// evidence: the head, and the values, controls and gaps it prints. Caveat
// is false for a record's part of a block its line prints.
type htmlFacts struct {
	*analysis.InputFacts
	Values   []analysis.InputValueFact
	Controls []htmlExcerpt
	Gaps     []analysis.Gap
	Caveat   bool
}

// htmlInput is one input of a record: its number, 0 on a line for an input
// of every record, and the excerpts of its source and transfers.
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
	id                               string
}

// htmlCallerList is one list of a card's callers, with its anchor and head
// when the card's callers stand in two lists.
type htmlCallerList struct {
	Anchor, Head string
	Callers      []*htmlCardCaller
}

type htmlCallerResult struct {
	Line                        int
	Type, Words, Status, Anchor string
}

type htmlElsewhere struct {
	Anchor, Head string
	Items        []htmlElsewhereItem
	// Others are, while a line is built, its items whose result asks for
	// no repair; they move to a line of their own.
	Others []htmlElsewhereItem
}

type htmlElsewhereItem struct {
	Words, Result, Status, Anchor string
}

type htmlPageNote struct {
	Anchor, DirectLabel, DirectAnchor string
	Places                            []string
	Results                           []htmlElsewhereItem
}
