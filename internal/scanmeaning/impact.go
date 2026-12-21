package scanmeaning

// This file owns the order of repair work: which tier a home item stands in,
// how many distinct entries its repair affects (impact_entries), and the one
// comparator that gives every item of a report its repair_rank. The report
// page and the Agent both rank their items here, over the whole report and
// before any selection, paging or filter.

import (
	"cmp"
	"errors"
	"iter"
	"slices"
	"strings"
)

// Kinds of a home item, in their tie-break order.
const (
	HomeSetting = "setting"
	HomeCard    = "card"
	HomeRoute   = "route"
)

var homeKindOrder = map[string]int{HomeSetting: 0, HomeCard: 1, HomeRoute: 2}

// Tier is the kind of work a home item asks for, by its worst outcome.
// Compare tiers only for equality outside this file.
type Tier int

// The three tiers, in the order of work.
const (
	// TierRepair holds items whose worst outcome asks for a repair.
	TierRepair Tier = iota
	// TierInvestigation holds Review items.
	TierInvestigation
	// TierContext holds Protected and Not applicable items.
	TierContext
)

// TierOf is the tier of an item by its worst outcome.
func TierOf(worst Outcome) Tier {
	switch {
	case worst.Repair():
		return TierRepair
	case worst == OutcomeReview:
		return TierInvestigation
	}
	return TierContext
}

// RepairHome is what a reader knows of one home item for its rank: its kind
// and ID, its worst outcome and its impact from ImpactEntries.
type RepairHome struct {
	Kind, ID    string
	Worst       Outcome
	Impact      int
	ImpactKnown bool
}

// ImpactEntries is impact_entries of an item: the distinct entries behind it
// whose own worst outcome there has the item's top priority. entryWorst gives
// each distinct entry once with its own worst outcome at the item. So a
// Vulnerable and an Exposed entry count together and a lower sibling does
// not count. The impact is unknown (null, never zero) for an item without
// repair work, a reach that is not recorded, or no such entry.
func ImpactEntries(worst Outcome, reachKnown bool, entryWorst iter.Seq[Outcome]) (int, bool) {
	if !worst.Repair() || !reachKnown {
		return 0, false
	}
	n := 0
	for o := range entryWorst {
		if Affects(worst, o) {
			n++
		}
	}
	return n, n > 0
}

// Affects reports whether the impact of an item with the given worst
// outcome counts an entry whose own worst outcome there is entry. It is the
// one rule of ImpactEntries, for a reader that names the counted entries.
func Affects(worst, entry Outcome) bool {
	return worst.Repair() && entry.Priority() == worst.Priority()
}

// CompareRepairHomes is the one order of repair work. Repairs come first:
// by priority, where Vulnerable and Exposed tie, then a known impact before
// an unknown one, more affected entries first, then setting, card and route,
// then the ID. Investigation and then context follow by outcome priority,
// kind and ID. Records, problems and the entries behind an item are no key,
// so more records never win.
func CompareRepairHomes(a, b RepairHome) int {
	ta, tb := TierOf(a.Worst), TierOf(b.Worst)
	if c := cmp.Compare(ta, tb); c != 0 {
		return c
	}
	order := cmp.Compare(a.Worst.Priority(), b.Worst.Priority())
	// Two terms below change no result today and are written for the
	// reader. An unknown impact is always 0, so "known before unknown" is
	// also what "more entries first" gives. Outside the repair tier every
	// impact is unknown, so the tier test only says that impact is no key
	// there. A test cannot tell either from its absence.
	if ta == TierRepair {
		order = cmp.Or(order, cmp.Compare(unknownImpact(a), unknownImpact(b)), cmp.Compare(b.Impact, a.Impact))
	}
	return cmp.Or(order, cmp.Compare(kindOrder(a.Kind), kindOrder(b.Kind)), strings.Compare(a.Kind, b.Kind), strings.Compare(a.ID, b.ID))
}

func unknownImpact(h RepairHome) int {
	if h.ImpactKnown {
		return 0
	}
	return 1
}

// kindOrder places a kind this build does not know after the three.
func kindOrder(kind string) int {
	if n, ok := homeKindOrder[kind]; ok {
		return n
	}
	return len(homeKindOrder)
}

// RankRepairHomes gives each home its repair_rank, from 1, over the whole
// list it is given: ranks[i] is the rank of homes[i]. Give it every home of
// the report. A repeated kind and ID is an error.
func RankRepairHomes(homes []RepairHome) ([]int, error) {
	type key struct{ kind, id string }
	seen := make(map[key]bool, len(homes))
	order := make([]int, len(homes))
	for n, h := range homes {
		if seen[key{h.Kind, h.ID}] {
			return nil, errors.New("a home is listed twice: " + h.Kind + " " + h.ID)
		}
		seen[key{h.Kind, h.ID}] = true
		order[n] = n
	}
	slices.SortFunc(order, func(a, b int) int { return CompareRepairHomes(homes[a], homes[b]) })
	ranks := make([]int, len(homes))
	for rank, n := range order {
		ranks[n] = rank + 1
	}
	return ranks, nil
}

// CheckImpact checks impact_entries against the worst outcome and the
// entries of its item: a repair item of recorded reach with one entry or
// more has an impact from 1 through entriesActive, at most entriesTotal;
// every other item has none. Writers and the saved reader call it.
func CheckImpact(worst Outcome, impact, entriesActive, entriesTotal *int) error {
	if !worst.Repair() || entriesTotal == nil || *entriesTotal < 1 {
		if impact != nil {
			return errors.New("an item without repair work or recorded reach has an impact")
		}
		return nil
	}
	switch {
	case impact == nil:
		return errors.New("a repair item of recorded reach has no impact")
	case *impact < 1:
		return errors.New("an impact is below 1")
	case entriesActive == nil || *impact > *entriesActive || *impact > *entriesTotal:
		return errors.New("an impact is above the active entries")
	}
	return nil
}

// Also reports whether a member outcome of a problem is shown beside its
// worst outcome: another outcome of the same priority, which Worst passed
// over only to pick one representative (Exposed beside Vulnerable). It is a
// word beside the worst, never a count.
func Also(worst, member Outcome) bool {
	return member != worst && member.Priority() == worst.Priority()
}
