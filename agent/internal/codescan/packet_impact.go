package codescan

// This file writes the part of a packet v2 response that comes from the
// homes of the whole report: who stands behind each setting and card, the
// problems of a card and the repair order. Its totals never shrink when
// context is left out.

import (
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// reach is the full counts of an item with the entries the response lists.
// Its totals are null for a setting whose reach is not recorded.
func (p *packetContext) reach(it *repairItem, listed []string) packetReach {
	out := packetReach{EntryIDs: listed, Kinds: entryKinds(p.c.index, it.entries), Outcomes: it.outcomes}
	if it.known {
		total := len(it.entries)
		out.EntriesTotal, out.EntriesOmitted = &total, p.omit(total-len(listed))
	}
	return out
}

// entryKinds counts entries by kind when they are of more than one.
func entryKinds(i reportIndex, entries []string) map[string]int {
	kinds := map[string]int{}
	for _, id := range entries {
		kinds[i.entries[id].Kind]++
	}
	if len(kinds) < 2 {
		return nil
	}
	return kinds
}

// fillSettings lists the setting group of each selected setting, and the
// application it names, each once.
func (p *packetContext) fillSettings() {
	t := &p.tables
	t.Applications, t.SettingGroups = []packetApplicationV2{}, []packetSettingGroupV2{}
	groups := map[string]bool{}
	for _, n := range p.selected {
		if home := p.homes.records[n].home; home.item == repairSetting {
			groups[home.id] = true
		}
	}
	listed := map[string][]string{}
	for _, id := range slices.Sorted(maps.Keys(groups)) {
		it := p.homes.repairItemOf(repairSetting, id)
		r, entries := &roster{}, []string{}
		for _, entry := range it.entries {
			if p.takeEntry(r, entry) {
				entries = append(entries, entry)
			}
		}
		row := packetSettingGroupV2{ID: id, Kind: it.setting.Kind, ApplicationID: nonempty(it.setting.ApplicationID), Qualifiers: []string{},
			Worst: it.worst.Key(), Records: len(it.records), packetReach: p.reach(it, entries)}
		for _, n := range it.records {
			if q := p.homes.records[n].setting.Qualifier; q != "" {
				row.Qualifiers = append(row.Qualifiers, q)
			}
		}
		slices.Sort(row.Qualifiers)
		row.Qualifiers = slices.Compact(row.Qualifiers)
		t.SettingGroups = append(t.SettingGroups, row)
		if it.setting.Kind == scanmeaning.SettingApplication {
			listed[it.setting.ApplicationID] = entries
		}
	}
	for _, a := range p.c.report.Applications {
		if entries, ok := listed[a.ID]; ok {
			it := p.homes.repairItemOf(repairSetting, scanmeaning.SettingGroupKey(scanmeaning.SettingHome{Kind: scanmeaning.SettingApplication, ApplicationID: a.ID}, ""))
			t.Applications = append(t.Applications, packetApplicationV2{ID: a.ID, Root: a.Root, packetReach: p.reach(it, entries)})
		}
	}
}

// fillMembers writes the one row of every record of the response and turns
// the rosters' record numbers into member numbers.
func (p *packetContext) fillMembers() {
	t := &p.tables
	t.Members = make([]packetMemberV2, 0, len(p.records))
	p.row = make(map[int]int, len(p.records))
	for _, n := range slices.Sorted(maps.Keys(p.records)) {
		item, home := p.c.items[n], p.homes.records[n]
		u := p.c.index.uses[item.UseID]
		p.row[n] = len(t.Members)
		t.Members = append(t.Members, packetMemberV2{WorkID: item.WorkID, FindingID: item.FindingID, UseID: item.UseID, EntryID: item.EntryID,
			Status: item.Status, Kind: item.Kind, Type: home.typ, CallerDefinition: p.at(p.callerDefinition(item)), Operation: p.at(evidenceLocation(u.Sink)),
			Selected: p.isOwn[n], packetCheckAnswer: checkAnswer(u.Assessment, home.outcome),
			StatusFromAssessment: packetAnswers(u.Assessment, item.Status).StatusFromAssessment})
	}
	for _, row := range t.Places {
		p.number(row.Members)
	}
	for _, row := range t.Sites {
		p.number(row.Members)
	}
	for _, row := range t.Functions {
		p.number(row.OtherMembers)
	}
	for _, row := range t.Groups {
		p.number(row.Members)
		if row.Representative != nil {
			*row.Representative = p.row[*row.Representative]
		}
	}
}

func (p *packetContext) number(records []int) {
	for n, record := range records {
		records[n] = p.row[record]
	}
}

// fillRepairOrder lists the item of every record of the response, in the
// order of the whole report.
func (p *packetContext) fillRepairOrder() {
	work := map[int][]string{}
	for _, n := range slices.Sorted(maps.Keys(p.records)) {
		at := p.homes.itemOf(n).rank - 1
		work[at] = append(work[at], p.c.items[n].WorkID)
	}
	p.tables.RepairOrder = []packetRepairV2{}
	for _, at := range slices.Sorted(maps.Keys(work)) {
		it := &p.homes.repair[at]
		row := packetRepairV2{Kind: it.kind, ID: it.id, Rank: it.rank, Worst: it.worst.Key(), CountSources: []string{}, EntriesBySource: map[string]int{},
			FunctionID: nonempty(it.functionID), WorkIDs: work[at], ImpactEntries: it.impact}
		row.EntriesActive, row.EntriesTotal = it.reach()
		if it.known {
			source := "roster"
			if it.kind == repairSetting {
				source = "members"
			}
			row.CountSources, row.EntriesBySource = []string{source}, map[string]int{source: len(it.entries)}
		}
		switch it.kind {
		case repairCard:
			row.PlaceKind = nonempty("shared_function")
			if slices.ContainsFunc(p.cardDefinitions(it.id), func(d int) bool { return p.c.index.cards.registered.definitions[d].registers }) {
				row.PlaceKind = nonempty("registered")
			}
		case repairRoute:
			row.EntryID = &it.id
		}
		p.tables.RepairOrder = append(p.tables.RepairOrder, row)
	}
}

// fillCardProblems lists every problem of each listed card.
func (p *packetContext) fillCardProblems() {
	for n := range p.tables.Cards {
		card := &p.tables.Cards[n]
		card.Problems = []packetCardProblem{}
		for _, at := range p.homes.repairItemOf(repairCard, card.ID).problems {
			problem := &p.homes.problems[at]
			row := packetCardProblem{Key: problem.key, PlaceID: sharedPlaceID("operation", problem.at.Span, problem.at.SHA256), Type: problem.typ,
				StartLine: problem.at.Span.StartLine, Worst: problem.worst.Key(), Outcomes: map[string]int{}, Records: len(problem.records), WorkIDs: []string{}}
			for _, o := range problem.callers {
				row.Outcomes[o.Key()]++
			}
			for _, record := range problem.records {
				if p.records[record] {
					row.WorkIDs = append(row.WorkIDs, p.c.items[record].WorkID)
				}
			}
			card.Problems = append(card.Problems, row)
		}
	}
}

// fillEntries lists every entry the response refers to, with its recorded
// access, and the lines those access facts come from.
func (p *packetContext) fillEntries() {
	registrations := map[string]registration{}
	for _, r := range p.c.report.Registrations {
		if first, ok := registrations[r.EntryID]; p.entries[r.EntryID] && (!ok || r.ID < first.ID) {
			registrations[r.EntryID] = r
		}
	}
	ids := slices.Sorted(maps.Keys(p.entries))
	lines := newProtectionLines()
	p.tables.Entries = make([]packetEntryV2, 0, len(ids))
	for _, id := range ids {
		e := p.c.index.entries[id]
		row := packetEntryV2{descriptorEntry: deriveDescriptorEntry(e, id),
			Registration: p.at(evidenceLocation(registrations[id].Origin)), Access: lines.access(id, e.Access, p.access[id])}
		if e.HTTP != nil && e.HTTP.PrefixUnread != nil {
			row.PrefixUnread = &packetPrefixUnread{Text: prefixUnreadText, Location: p.at(evidenceLocation(*e.HTTP.PrefixUnread))}
		}
		p.tables.Entries = append(p.tables.Entries, row)
	}
	work := map[string][]string{}
	for _, n := range slices.Sorted(maps.Keys(p.records)) {
		work[p.c.items[n].EntryID] = append(work[p.c.items[n].EntryID], p.c.items[n].WorkID)
	}
	p.tables.Protections = lines.rows(work)
	for n := range p.tables.Protections {
		row := &p.tables.Protections[n]
		if line := p.accessLines[row.ID]; line != nil {
			total, omitted := len(line.entries), len(line.entries)-len(row.Entries)
			row.EntriesTotal, row.EntriesOmitted, row.EntriesNotEstablished = &total, &omitted, &line.notEstablished
		}
	}
}
