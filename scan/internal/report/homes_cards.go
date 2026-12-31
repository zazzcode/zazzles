package report

import (
	"cmp"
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

// cards builds the rows of the shared code part in repair order.
func (b *reviewBuilder) cards() []*htmlCard {
	h, w := b.homes, b.words
	out := make([]*htmlCard, 0, len(h.Cards))
	for ci := range h.Cards {
		c := &h.Cards[ci]
		file, lines := cardLines(c)
		defs := b.reg.ofCard(c)
		card := &htmlCard{Anchor: cardAnchor(c.ID), ID: c.ID, Kind: cardKind(c, slices.ContainsFunc(defs, b.reg.registers)), Place: w.cardPlace(c), File: file, Lines: lines,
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
			card.Registered = append(card.Registered, b.reg.facts(d, false))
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
					if hp.Affects != "" {
						hp.Affects += " · "
					}
					hp.Affects += fmt.Sprintf("reached by %d of the %d", len(pr.Callers), len(c.Entries))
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
	// The chips already count each result separately. Some callers
	// need review or have protection, even when one needs a repair.
	if p.Worst == analysis.OutcomePoorPractice {
		hp.TypeLabel += " check"
		hp.Affects = ""
	}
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

// View types of the shared code part.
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
	// the card.
	Registered []factLine
	// Repair is the card's repair rank and impact, and RankLabel its rank
	// label (homeWords.rankLabel).
	Repair    *analysis.RankedHome
	RankLabel string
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
