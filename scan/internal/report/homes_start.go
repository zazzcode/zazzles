package report

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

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
