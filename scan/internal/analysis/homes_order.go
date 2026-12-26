package analysis

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

var homeKindRank = map[string]int{HomeSetting: 0, HomeCard: 1, HomePage: 2, HomeEntry: 3}

func compareProblems(r *AnalysisReport, a, b *Problem) int {
	return cmp.Or(cmp.Compare(homeKindRank[a.Home.Kind], homeKindRank[b.Home.Kind]), strings.Compare(a.Home.ID, b.Home.ID),
		strings.Compare(a.File, b.File), cmp.Compare(a.StartByte, b.StartByte), cmp.Compare(a.EndByte, b.EndByte),
		strings.Compare(a.Type, b.Type), strings.Compare(a.Key, b.Key), strings.Compare(r.Findings[a.Records[0]].ID, r.Findings[b.Records[0]].ID))
}

func compareOperationKeys(a, b OperationKey) int {
	return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.StartByte, b.StartByte), cmp.Compare(a.EndByte, b.EndByte))
}

func compareOperations(a, b Operation) int {
	return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.StartLine, b.StartLine), cmp.Compare(a.StartByte, b.StartByte), cmp.Compare(a.EndByte, b.EndByte))
}

func operationIndex(ops []Operation, p *Problem) int {
	for i, o := range ops {
		if o.File == p.File && o.StartByte == p.StartByte && o.EndByte == p.EndByte {
			return i
		}
	}
	return -1
}

// rankHomes ranks every setting group, card and entry with problems of its
// own over the whole report (scanmeaning.RankRepairHomes), the same items
// and the same rule as the Agent's repair_order, and puts the settings and
// the cards in that order. An entry's own problems are those of its entry
// home and of the pages it owns.
func rankHomes(h *Homes) error {
	var items []RankedHome
	// add ranks one item. entries are the entries behind it (not recorded
	// when known is false) and own gives each its worst outcome there.
	add := func(kind, id string, worst Outcome, entries []string, known bool, own func(entry string) (Outcome, bool)) error {
		it := RankedHome{Kind: kind, ID: id, Worst: worst}
		if !known {
			items = append(items, it)
			return nil
		}
		total := len(entries)
		it.Total = &total
		outcomes := make([]Outcome, len(entries))
		for n, entry := range entries {
			o, ok := own(entry)
			if !ok {
				return errors.New("an entry behind a " + kind + " has no outcome there")
			}
			outcomes[n] = o
		}
		if n, ok := scanmeaning.ImpactEntries(worst, true, slices.Values(outcomes)); ok {
			it.Impact = &n
			for k, entry := range entries {
				if scanmeaning.Affects(worst, outcomes[k]) {
					it.Affected = append(it.Affected, entry)
				} else {
					it.Others = append(it.Others, entry)
				}
			}
		}
		items = append(items, it)
		return nil
	}
	for _, g := range h.Settings {
		// A setting holds for all of its members alike.
		if err := add(scanmeaning.HomeSetting, g.Key, g.Worst, g.Members, g.MembersKnown, func(string) (Outcome, bool) { return g.Worst, true }); err != nil {
			return err
		}
	}
	for _, c := range h.Cards {
		worst := map[string]Outcome{}
		for _, p := range c.Problems {
			for _, caller := range h.Problems[p].Callers {
				if o, ok := worst[caller.EntryID]; ok {
					caller.Worst = scanmeaning.Worst(o, caller.Worst)
				}
				worst[caller.EntryID] = caller.Worst
			}
		}
		if err := add(scanmeaning.HomeCard, c.ID, c.Worst, c.Entries, true, func(entry string) (Outcome, bool) { o, ok := worst[entry]; return o, ok }); err != nil {
			return err
		}
	}
	own := map[string]Outcome{}
	for _, p := range h.Problems {
		if p.Home.Kind == HomeEntry || p.Home.Kind == HomePage {
			o, ok := own[p.Home.ID]
			if !ok {
				o = OutcomeNotApplicable
			}
			own[p.Home.ID] = scanmeaning.Worst(o, p.Worst)
		}
	}
	for id, worst := range own {
		if err := add(scanmeaning.HomeRoute, id, worst, []string{id}, true, func(string) (Outcome, bool) { return worst, true }); err != nil {
			return err
		}
		if it := &items[len(items)-1]; it.Impact != nil {
			for _, pg := range h.Pages {
				if pg.Owner == id && !slices.Contains(it.Direct, pg.Direct) &&
					slices.ContainsFunc(pg.Problems, func(p int) bool { return scanmeaning.Affects(worst, h.Problems[p].Worst) }) {
					it.Direct = append(it.Direct, pg.Direct)
				}
			}
			slices.Sort(it.Direct)
		}
	}
	homes := make([]scanmeaning.RepairHome, len(items))
	for n, it := range items {
		homes[n] = scanmeaning.RepairHome{Kind: it.Kind, ID: it.ID, Worst: it.Worst, ImpactKnown: it.Impact != nil}
		if it.Impact != nil {
			homes[n].Impact = *it.Impact
		}
	}
	ranks, err := scanmeaning.RankRepairHomes(homes)
	if err != nil {
		return err
	}
	for n := range items {
		items[n].Rank = ranks[n]
	}
	slices.SortFunc(items, func(a, b RankedHome) int { return cmp.Compare(a.Rank, b.Rank) })
	h.Repair = items
	// The settings and the cards take the order of their ranks; no second
	// comparator decides it.
	settings, cards := map[string]SettingsGroup{}, map[string]Card{}
	for _, g := range h.Settings {
		settings[g.Key] = g
	}
	for _, c := range h.Cards {
		cards[c.ID] = c
	}
	h.Settings, h.Cards = h.Settings[:0], h.Cards[:0]
	for _, it := range items {
		switch it.Kind {
		case scanmeaning.HomeSetting:
			h.Settings = append(h.Settings, settings[it.ID])
		case scanmeaning.HomeCard:
			h.Cards = append(h.Cards, cards[it.ID])
		}
	}
	return nil
}

// settingMembers lists the entries a setting group holds for: the members of
// its application, or the listed members of a group. Any other reach has no
// recorded list.
func settingMembers(r *AnalysisReport, s SettingHome) ([]string, bool) {
	switch {
	case s.Kind == SettingApplication && s.ApplicationID != "":
		for _, a := range r.Applications {
			if a.ID == s.ApplicationID {
				return slices.Clone(a.EntryIDs), true
			}
		}
	case s.Kind == SettingGroup && len(s.EntryIDs) > 0:
		ids := slices.Clone(s.EntryIDs)
		slices.Sort(ids)
		return ids, true
	}
	return nil, false
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
