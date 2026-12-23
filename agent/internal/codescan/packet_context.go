package codescan

// This file builds the tables that the items of a packet v2 response share:
// entries, member rows, places, operations, groups, functions, cards,
// settings and the repair order. Selected items and their own facts are
// always kept; what the request did not select is context under fixed
// limits, and every list that was cut says how much it left out. Selection
// never grows: a context row names work, it does not assign it.

import (
	"cmp"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

const (
	maxRosterEntries    = 128
	maxRosterMembers    = 512
	maxContextRelations = 4096
	maxContextEntries   = 1024
)

// packetContext collects the rows of one response. Rosters hold record
// numbers until every row is known; records are in work ID order, so record
// order is member order.
type packetContext struct {
	packetIndex
	homes    *homeIndex
	access   map[string]entryAccessDetail
	selected []int
	isOwn    map[int]bool
	// lines and accessLines are the lines that the request names.
	lines       []int
	accessLines map[string]*accessLine
	// ownEntries are the entries of the selected items and the requested
	// ones; entries and records are every row so far.
	ownEntries map[string]bool
	entries    map[string]bool
	records    map[int]bool
	byUse      map[string]int
	// named counts the references that no limit charges: the entries a place
	// names and the records of the sites.
	named     int
	relations int
	extra     int
	complete  bool
	row       map[int]int
	located   map[location]int
	// triggered is the position of each hold trigger, by its JSON bytes.
	triggered map[string]int
	tables    contextTables
}

// roster is the context taken so far for one function, card, place or other
// list.
type roster struct {
	entries map[string]bool
	members int
}

func newPacketContext(x packetIndex, h *homeIndex, access map[string]entryAccessDetail, s packetSelection) *packetContext {
	p := &packetContext{packetIndex: x, homes: h, access: access, selected: s.records, lines: s.lines, accessLines: s.access, isOwn: map[int]bool{}, ownEntries: map[string]bool{},
		entries: map[string]bool{}, records: map[int]bool{}, byUse: make(map[string]int, len(x.c.items)), complete: s.emptyOmitted == nil || *s.emptyOmitted == 0, located: map[location]int{},
		triggered: map[string]int{}, tables: contextTables{HoldTriggers: []HoldTrigger{}}}
	for n, item := range x.c.items {
		p.byUse[item.UseID] = n
	}
	for _, id := range s.empty {
		p.ownEntries[id] = true
	}
	for _, n := range s.records {
		p.isOwn[n], p.records[n] = true, true
		for _, id := range p.entriesOf(n) {
			p.ownEntries[id] = true
		}
	}
	maps.Copy(p.entries, p.ownEntries)
	return p
}

// entriesOf is the entries a row of a record refers to: its own, and those
// of the page it stands on.
func (p *packetContext) entriesOf(record int) []string {
	out := []string{p.c.items[record].EntryID}
	if home := p.homes.records[record].home; home.item == repairRoute {
		out = append(out, home.id)
		if home.direct != "" {
			out = append(out, home.direct)
		}
	}
	return out
}

// omit returns how many rows a list leaves out, and notes that the context
// is not complete when it leaves out any.
func (p *packetContext) omit(n int) int {
	if n > 0 {
		p.complete = false
	}
	return n
}

// take adds one record to a roster. It is false when the record was left
// out because a limit was reached.
func (p *packetContext) take(r *roster, record int) bool {
	if p.isOwn[record] {
		return true
	}
	fresh := map[string]bool{}
	for _, id := range p.entriesOf(record) {
		if !p.entries[id] {
			fresh[id] = true
		}
	}
	entry := p.c.items[record].EntryID
	if r.members == maxRosterMembers || p.relations == maxContextRelations || p.extra+len(fresh) > maxContextEntries || !r.admit(p, entry) {
		return false
	}
	r.members++
	p.relations++
	p.extra += len(fresh)
	maps.Copy(p.entries, fresh)
	p.records[record] = true
	return true
}

// takeEntry adds an entry without a record to a roster.
func (p *packetContext) takeEntry(r *roster, entry string) bool {
	fresh := 0
	if !p.entries[entry] {
		fresh = 1
	}
	if p.extra+fresh > maxContextEntries || !r.admit(p, entry) {
		return false
	}
	p.extra += fresh
	p.entries[entry] = true
	return true
}

func (r *roster) admit(p *packetContext, entry string) bool {
	if p.ownEntries[entry] || r.entries[entry] {
		return true
	}
	if len(r.entries) == maxRosterEntries {
		return false
	}
	if r.entries == nil {
		r.entries = map[string]bool{}
	}
	r.entries[entry] = true
	return true
}

// takeAll adds the records of a list in work ID order and returns the kept
// ones.
func (p *packetContext) takeAll(r *roster, records []int) []int {
	records = slices.Clone(records)
	slices.Sort(records)
	kept := []int{}
	for _, n := range slices.Compact(records) {
		if p.take(r, n) {
			kept = append(kept, n)
		}
	}
	return kept
}

// fill builds the items and every table of a response.
func (p *packetContext) fill(result *packetResponseV2, b *budget) error {
	t := &p.tables
	t.CardsRecorded, t.FunctionsRecorded = p.homes.recorded, p.c.report.Functions != nil
	items := make([]packetItemV2, len(p.selected))
	for n, record := range p.selected {
		items[n] = p.item(record, result.Packets[n])
		p.omit(items[n].EvidenceOmitted)
	}
	cards := p.selectedCards()
	p.fillCards(cards)
	p.fillPlaces(items)
	p.fillGroups(items)
	sites := p.takeSites()
	p.fillFunctions(cards)
	for n, record := range p.selected {
		linked := p.linked(record)
		items[n].Linked = p.takeAll(&roster{}, linked)
		items[n].LinkedOmitted = p.omit(len(linked) - len(items[n].Linked))
	}
	p.fillSites(items, sites)
	p.fillSettings()
	p.fillMembers()
	for n := range items {
		p.number(items[n].Linked)
	}
	p.fillRepairOrder()
	p.fillCardProblems()
	p.fillEntries()
	p.fillRegistrations(items)
	if t.Locations == nil { // an entry without items can name no location
		t.Locations = []location{}
	}
	t.ContextComplete = p.complete
	result.Items, result.contextTables = items, *t
	return b.add(len(t.Members) + p.relations + p.named + len(t.Entries) + len(t.Locations) + len(t.Protections))
}

// at returns the index of a location in the response's one table.
func (p *packetContext) at(l *location) *int {
	if l == nil {
		return nil
	}
	key := *l
	key.SHA256 = nil
	if l.SHA256 != nil {
		// The digest is compared by its text, not by its pointer.
		key.FileID += "\x00" + *l.SHA256
	}
	n, ok := p.located[key]
	if !ok {
		n = len(p.tables.Locations)
		p.located[key] = n
		p.tables.Locations = append(p.tables.Locations, *l)
	}
	return &n
}

// holds returns packet v1's holds of an item with each trigger as its
// position in the response's one table. Two triggers are one row when all
// their keys are equal; a row gets the next position at its first use.
func (p *packetContext) holds(holds []packetHold) []packetHoldV2 {
	out := make([]packetHoldV2, len(holds))
	for n, h := range holds {
		out[n] = packetHoldV2{Subject: h.Subject, Reason: h.Reason, Triggers: make([]int, len(h.Triggers))}
		for k, trigger := range h.Triggers {
			// A trigger is plain data: only an unsupported type could fail.
			raw, _ := json.Marshal(trigger)
			at, ok := p.triggered[string(raw)]
			if !ok {
				at = len(p.tables.HoldTriggers)
				p.triggered[string(raw)] = at
				p.tables.HoldTriggers = append(p.tables.HoldTriggers, trigger)
			}
			out[n].Triggers[k] = at
		}
	}
	return out
}

// item turns the packet v1 facts of a selected record into its v2 row.
func (p *packetContext) item(record int, v packet) packetItemV2 {
	u, home := p.c.index.uses[v.UseID], p.homes.records[record]
	d := p.c.index.dispatch[p.c.items[record].DispatchBindingID]
	c, o := v.Caller, v.Operation
	out := packetItemV2{WorkID: v.WorkID, FindingID: v.FindingID, UseID: v.UseID, Status: v.Status, Action: v.Action, AssessmentState: v.AssessmentState,
		Kind: v.Kind, TypeIDs: v.TypeIDs, Finding: v.Finding, EntryID: v.Entry.ID, FunctionID: u.FunctionID, Home: home.home,
		ProblemKey: nonempty(p.homes.problems[home.problem].key), packetCheckAnswer: checkAnswer(u.Assessment, home.outcome),
		Caller: packetCallerV2{c.InvocationID, c.DispatchID, c.CallableID, c.Name, c.Language, c.Mechanism, c.Resolution, p.at(c.Definition),
			p.at(evidenceLocation(p.c.index.registrations[d.RegistrationID].Origin))},
		Operation: packetOperationV2{o.Kind, o.APIModelID, o.Name, o.ContractID, o.Context, o.SHA256, p.at(o.Location)},
		Evidence:  make([]packetEvidenceV2, len(v.Evidence)), EvidenceOmitted: v.EvidenceOmitted, Claim: v.Claim, Blockers: make([]packetBlockerV2, len(v.Blockers)),
		Holds: p.holds(v.Holds), Judgment: v.Judgment, StatusFromAssessment: v.StatusFromAssessment, QuestionVersion: v.QuestionVersion,
		ModelAnswersNote: v.ModelAnswersNote, ModelAnswersFrom: v.ModelAnswersFrom, ModelAnswers: v.ModelAnswers,
		Group: packetGroupV2{RepresentedBy: v.Group.RepresentedBy}}
	for n, e := range v.Evidence {
		out.Evidence[n] = packetEvidenceV2{e.Role, e.Kind, e.DependencyIndex, p.at(e.Location)}
	}
	for n, g := range v.Blockers {
		out.Blockers[n] = packetBlockerV2{g.Ledger, g.Index, g.Kind, g.Detail, p.at(g.At)}
	}
	if s := home.setting; s != nil {
		out.SettingScope = &packetSettingScope{s.Kind, nonempty(s.ApplicationID), nonempty(s.Qualifier)}
	}
	return out
}

// selectedCards is the cards that a selected item stands on, or whose
// function holds one, in ID order.
func (p *packetContext) selectedCards() []*savedCard {
	if p.c.report.SharedCode == nil {
		return nil
	}
	wanted, functions := map[string]bool{}, map[string]bool{}
	for _, n := range p.selected {
		if home := p.homes.records[n].home; home.item == repairCard {
			wanted[home.id] = true
		}
		if id := p.c.index.uses[p.c.items[n].UseID].FunctionID; id != nil {
			functions[*id], functions[p.c.index.cards.blocks.block(*id)] = true, true
		}
	}
	var out []*savedCard
	for n := range p.c.report.SharedCode.Cards {
		if card := &p.c.report.SharedCode.Cards[n]; wanted[card.ID] || card.FunctionID != nil && functions[*card.FunctionID] {
			out = append(out, card)
		}
	}
	return out
}

// repairItemOf is the repair item of a card or a setting group.
func (h *homeIndex) repairItemOf(kind, id string) *repairItem {
	return &h.repair[h.items[recordHome{item: kind, id: id}]]
}

// fillCards takes the places of each card under one limit, then lists the
// entries behind the card.
func (p *packetContext) fillCards(cards []*savedCard) {
	if !p.homes.recorded {
		return
	}
	p.tables.Places, p.tables.Cards = []packetPlaceV2{}, []packetCardV2{}
	places := map[string]*savedSharedPlace{}
	for n := range p.c.report.SharedCode.Places {
		places[p.c.report.SharedCode.Places[n].ID] = &p.c.report.SharedCode.Places[n]
	}
	for _, card := range cards {
		r := &roster{}
		listed := map[string]bool{}
		for _, id := range card.PlaceIDs {
			for _, n := range p.place(r, places[id]) {
				if p.homes.records[n].home.id == card.ID {
					listed[p.c.items[n].EntryID] = true
				}
			}
		}
		it := p.homes.repairItemOf(repairCard, card.ID)
		p.tables.Cards = append(p.tables.Cards, packetCardV2{ID: card.ID, FunctionID: card.FunctionID, PlaceIDs: card.PlaceIDs,
			packetReach: p.reach(it, slices.Sorted(maps.Keys(listed))), EntrySources: map[string][]string{},
			CountSources: []string{"roster"}, EntriesBySource: map[string]int{"roster": len(it.entries)}})
	}
}

// place adds the row of one place and returns the records it lists.
func (p *packetContext) place(r *roster, s *savedSharedPlace) []int {
	row := packetPlaceV2{ID: s.ID, Role: s.Role, EvidenceKind: s.EvidenceKind, Title: s.Title, Location: p.at(spanLocation(s.Location, s.SHA256)),
		Entries: []packetPlaceEntry{}, EntriesTotal: len(s.Entries), Outcomes: map[string]int{}, RecordsByOutcome: map[string]int{}, SiblingsWithout: []string{}}
	var records []int
	for _, e := range s.Entries {
		worst := scanmeaning.OutcomeNotApplicable
		for _, use := range e.UseIDs {
			n := p.byUse[use]
			records = append(records, n)
			o := p.homes.records[n].outcome
			worst = scanmeaning.Worst(worst, o)
			row.RecordsByOutcome[o.Key()]++
		}
		if len(e.UseIDs) > 0 {
			row.Outcomes[worst.Key()]++
		}
	}
	row.MembersTotal = len(records)
	row.Members = p.takeAll(r, records)
	row.MembersOmitted = p.omit(row.MembersTotal - len(row.Members))
	listed := map[string]bool{}
	for _, n := range row.Members {
		listed[p.c.items[n].EntryID] = true
	}
	// An entry without a record here is named by its ID alone, as packet v1
	// names it: no other request returns it, so no limit may cut it.
	for _, e := range s.Entries {
		if listed[e.EntryID] || len(e.UseIDs) == 0 {
			row.Entries = append(row.Entries, packetPlaceEntry{e.EntryID, e.InputSourceHere})
		}
	}
	// An entry is left out only with all its records, which the members
	// count, so this count alone never makes the context incomplete.
	row.EntriesOmitted = row.EntriesTotal - len(row.Entries)
	row.SiblingsWithout = append(row.SiblingsWithout, s.SiblingsWithout...)
	p.named += len(row.Entries) + len(row.SiblingsWithout)
	p.tables.Places = append(p.tables.Places, row)
	return row.Members
}

// fillPlaces names the places each selected use is listed at and adds those
// that no card brought.
func (p *packetContext) fillPlaces(items []packetItemV2) {
	if !p.homes.recorded {
		return
	}
	at := make(map[string]int, len(items))
	for n := range items {
		items[n].PlaceIDs = []packetSharedRef{}
		at[items[n].UseID] = n
	}
	seen := map[string]bool{}
	for _, row := range p.tables.Places {
		seen[row.ID] = true
	}
	var missing []*savedSharedPlace
	for k := range p.c.report.SharedCode.Places {
		s := &p.c.report.SharedCode.Places[k]
		for _, e := range s.Entries {
			for _, use := range e.UseIDs {
				n, ok := at[use]
				if !ok {
					continue
				}
				items[n].PlaceIDs = append(items[n].PlaceIDs, packetSharedRef{ID: s.ID, Role: s.Role, InputSourceHere: e.InputSourceHere})
				if !seen[s.ID] {
					seen[s.ID] = true
					missing = append(missing, s)
				}
			}
		}
	}
	byID := func(a, b *savedSharedPlace) int { return strings.Compare(a.ID, b.ID) }
	slices.SortFunc(missing, byID)
	for _, s := range missing {
		p.place(&roster{}, s)
	}
	slices.SortFunc(p.tables.Places, func(a, b packetPlaceV2) int { return strings.Compare(a.ID, b.ID) })
}

// fillGroups lists each group that holds a selected item once, with its
// representative.
func (p *packetContext) fillGroups(items []packetItemV2) {
	p.tables.Groups = []packetRosterV2{}
	seen := map[string]int{}
	for n, record := range p.selected {
		item := p.c.items[record]
		id := item.FindingID
		if item.GroupedInto != nil {
			id = *item.GroupedInto
		}
		representative := p.c.index.findings[id]
		if len(representative.GroupedUseIDs) == 0 {
			continue
		}
		g, ok := seen[id]
		if !ok {
			g = len(p.tables.Groups)
			seen[id] = g
			r := &roster{}
			row := packetRosterV2{MembersTotal: len(representative.GroupedUseIDs)}
			if first := p.byUse[representative.UseID]; p.take(r, first) {
				row.Representative = &first
			} else {
				p.omit(1)
			}
			members := make([]int, 0, len(representative.GroupedUseIDs))
			for _, use := range representative.GroupedUseIDs {
				members = append(members, p.byUse[use])
			}
			row.Members = p.takeAll(r, members)
			row.MembersOmitted = p.omit(row.MembersTotal - len(row.Members))
			p.tables.Groups = append(p.tables.Groups, row)
		}
		items[n].Group.Roster = &g
	}
}

// takeSites takes the first records at the exact operation of each selected
// item, one more than an item of packet v1 shows beside itself, and returns
// the operations in the order of the selection.
func (p *packetContext) takeSites() []sinkKey {
	var sites []sinkKey
	seen := map[sinkKey]bool{}
	for _, record := range p.selected {
		key, ok := operationSite(p.c.index.uses[p.c.items[record].UseID])
		if !ok || seen[key] || len(p.bySite[key]) < 2 {
			continue
		}
		seen[key] = true
		sites = append(sites, key)
		r := &roster{}
		for _, peer := range p.bySite[key][:min(len(p.bySite[key]), maxSameOperation+1)] {
			p.take(r, p.byUse[peer.UseID])
		}
	}
	return sites
}

// fillSites lists each operation once, with every record there that the
// response holds for any reason. It runs after every list has taken its
// records, so a site leaves out only records that stand nowhere. A record has
// one operation, so all sites together are no longer than members.
func (p *packetContext) fillSites(items []packetItemV2, sites []sinkKey) {
	p.tables.Sites = make([]packetSiteV2, len(sites))
	at := make(map[sinkKey]int, len(sites))
	for s, key := range sites {
		at[key] = s
		peers := p.bySite[key]
		row := packetSiteV2{Location: p.at(evidenceLocation(p.c.index.uses[peers[0].UseID].Sink)), Members: []int{}, MembersTotal: len(peers)}
		for _, peer := range peers {
			if n := p.byUse[peer.UseID]; p.records[n] {
				row.Members = append(row.Members, n)
			}
		}
		row.MembersOmitted = p.omit(row.MembersTotal - len(row.Members))
		p.named += len(row.Members)
		p.tables.Sites[s] = row
	}
	for n, record := range p.selected {
		key, _ := operationSite(p.c.index.uses[p.c.items[record].UseID])
		if s, ok := at[key]; ok {
			items[n].Site, items[n].SameOmitted = &s, p.tables.Sites[s].MembersOmitted
		}
	}
}

// fillFunctions lists the function around each selected item and each listed
// card, with the other work inside it: records that are neither on its card
// nor selected. A callback has a row of its own, with the card of the
// function whose block holds it.
func (p *packetContext) fillFunctions(cards []*savedCard) {
	if !p.tables.FunctionsRecorded {
		return
	}
	p.tables.Functions = []packetFunctionV2{}
	wanted := map[string]bool{}
	for _, n := range p.selected {
		wanted[str(p.c.index.uses[p.c.items[n].UseID].FunctionID)] = true
	}
	delete(wanted, "")
	cardOf := map[string]string{}
	for _, card := range cards {
		if card.FunctionID != nil {
			wanted[*card.FunctionID] = true
			cardOf[*card.FunctionID] = card.ID
		}
	}
	others := map[string][]int{}
	for n, item := range p.c.items {
		id := str(p.c.index.uses[item.UseID].FunctionID)
		if wanted[id] && !p.isOwn[n] && p.homes.records[n].home.item != repairCard {
			others[id] = append(others[id], n)
		}
	}
	for _, f := range p.c.report.Functions {
		if !wanted[f.ID] {
			continue
		}
		row := packetFunctionV2{ID: f.ID, Name: f.Name, Location: p.at(spanLocation(f.Span, f.SHA256)), CardID: nonempty(cmp.Or(cardOf[f.ID], cardOf[p.c.index.cards.blocks.block(f.ID)])),
			OtherMembers: p.takeAll(&roster{}, others[f.ID]), OtherTotal: len(others[f.ID])}
		row.OtherOmitted = p.omit(row.OtherTotal - len(row.OtherMembers))
		p.tables.Functions = append(p.tables.Functions, row)
	}
}

// linked is the records a selected item names as linked.
func (p *packetContext) linked(record int) []int {
	var out []int
	for _, id := range p.c.items[record].LinkedFindingIDs {
		out = append(out, p.byUse[p.byFind[id].UseID])
	}
	return out
}
