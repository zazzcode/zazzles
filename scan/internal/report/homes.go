package report

// This file binds the home index of a report (analysis.BuildHomes) to the
// words, anchors and records that the HTML and the text show. Both readers
// take their counts, orders and caller lists from one homeWords value.

import (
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
	if folded := rep.Finding.GroupedUseIDs; len(folded) > 0 {
		var shown []string
		for _, i := range list[1:] {
			shown = append(shown, b.callers[i].Use.ID)
		}
		want := slices.Clone(folded)
		slices.Sort(want)
		slices.Sort(shown)
		item.SavedText = !slices.Equal(want, shown)
	}
	b.counts.DisplayedGroups++
	if rep.Finding.Status == "confirmed_vulnerability" {
		b.counts.ConfirmedGroups++
	}
	return item
}

// groupItems gives one item for each evidence group of a problem.
func (b *reviewBuilder) groupItems(p *analysis.Problem) []htmlItem {
	items := make([]htmlItem, 0, len(p.Groups))
	for _, g := range p.Groups {
		items = append(items, b.item(g.Records))
	}
	return items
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
			set.Items = b.groupItems(pr)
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
			set.Pills = settingPills(set.Items)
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
		for oi, op := range c.Operations {
			hop := &htmlCardOperation{Anchor: sharedPlaceAnchor(op.PlaceID), File: op.File, Line: op.StartLine, Text: b.r.Uses[op.Use].Sink.Text}
			for _, p := range c.Problems {
				pr := &h.Problems[p]
				if pr.Operation != oi {
					continue
				}
				hop.Problems = append(hop.Problems, b.problem(pr, p))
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
func (b *reviewBuilder) problem(p *analysis.Problem, n int) *htmlProblem {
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
	hp.Items = b.groupItems(p)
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
	Anchor, File, Text string
	Line               int
	Problems           []*htmlProblem
}

type htmlProblem struct {
	Anchor, Key, Type, TypeLabel, Worst, WorstWords, Affects string
	Line, Overlap                                            int
	Chips                                                    []htmlChip
	Items                                                    []htmlItem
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
