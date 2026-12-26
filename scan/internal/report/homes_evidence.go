package report

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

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
// text itself is part of the key, so no key needs a digest. Of a line of names
// (analysis.Evidence.NotShownLine) it is that line: two records can leave out other statements
// at one place.
type excerptKey struct {
	file       string
	start, end int
	text       string
}

func keyOf(e analysis.Evidence) excerptKey {
	return excerptKey{e.Span.File, e.Span.StartByte, e.Span.EndByte, printedText(e)}
}

// printedText is the text that the page prints of an excerpt.
func printedText(e analysis.Evidence) string {
	if line := e.NotShownLine(); line != "" {
		return line
	}
	return e.Text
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
		out.Text, out.NotShown = printedText(e), e.NotShownLine() != ""
	}
	return out
}

func spanWords(s analysis.Span) string { return fmt.Sprintf("%s:%d", s.File, s.StartLine) }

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
	return fmt.Sprintf("%s\x00%s\x00%d\x00%d\x00%s", head, e.Span.File, e.Span.StartByte, e.Span.EndByte, printedText(e))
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
// first use in the card or row, or a link to that use. NotShown says that the text is
// a line of names and no code.
type htmlExcerpt struct {
	Anchor, Head, Class, Text string
	First, NotShown           bool
}
